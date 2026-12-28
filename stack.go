package alias

import (
	"context"
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
	"go.yaml.in/yaml/v4"
)

// stack.go — where a deployment's aliases come from (D-CANDY-12): the machine's local document names the
// deployment, and the `node` store answers the candy nodes of the load its box composes. Nothing here
// reads an image label or shells into a box.

// hostExecutor resolves the plugin-side host executor: in-proc from the call's context for the copy core
// carries, or the host client of the inherited descriptor (D-PROTO-2, D-PROTO-13).
func hostExecutor(ctx context.Context) (*sdk.Executor, error) {
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		return nil, fmt.Errorf("reach the host service: %w", err)
	}
	return exec, nil
}

// readLocalDocument reads the machine's own document through the host `local_document` store (D-PROTO-19).
func readLocalDocument(ctx context.Context, exec *sdk.Executor) ([]byte, error) {
	val, err := exec.Get(ctx, spec.StoreKeyWire{LocalDocument: &struct{}{}})
	if err != nil {
		return nil, fmt.Errorf("read the local document: %w", err)
	}
	if val.LocalDocument == nil {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(string(val.LocalDocument.Content))
	if err != nil {
		return nil, fmt.Errorf("decode the local document: %w", err)
	}
	return data, nil
}

// deploymentKinds are the kind words a local document node names a deployment by.
var deploymentKinds = map[string]bool{"pod": true, "vm": true, "kubernetes": true, "local": true, "agent": true}

// findDeployment finds the node named name in the local document and returns its kind word and body.
func findDeployment(doc []byte, name string) (string, map[string]any, error) {
	nodes := map[string]any{}
	if len(strings.TrimSpace(string(doc))) > 0 {
		if err := yaml.Unmarshal(doc, &nodes); err != nil {
			return "", nil, fmt.Errorf("parse the local document: %w", err)
		}
	}
	raw, ok := nodes[name]
	if !ok {
		return "", nil, fmt.Errorf("%q is no node of the local document", name)
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return "", nil, fmt.Errorf("%q is no deployment of the local document", name)
	}
	for word, body := range m {
		if deploymentKinds[word] {
			b, _ := body.(map[string]any)
			if b == nil {
				b = map[string]any{}
			}
			return word, b, nil
		}
	}
	return "", nil, fmt.Errorf("%q is no deployment of the local document", name)
}

// loadNodes reads the candy, box, source and instance nodes of the call's load through the host `node` store
// (D-PROTO-21): a box's `from:` chain ends at a source or an instance of another kind (D-VAL-2).
func loadNodes(ctx context.Context, exec *sdk.Executor) (map[string]spec.LoadNode, error) {
	val, err := exec.Get(ctx, spec.StoreKeyWire{Node: &spec.NodeKey{Kind: []spec.Word{"candy", "source", "pod", "vm", "kubernetes"}}})
	if err != nil {
		return nil, fmt.Errorf("read the nodes of the load: %w", err)
	}
	if val.Node == nil {
		return map[string]spec.LoadNode{}, nil
	}
	return map[string]spec.LoadNode(*val.Node), nil
}

// stackResolver walks a deployment's stack and merges its `alias:` maps per key (D-CANDY-12) in D-CANDY-2
// stack order.
type stackResolver struct {
	nodes    map[string]spec.LoadNode
	aliases  map[string]string
	seen     map[string]bool // candy and box nodes already walked
	followed map[string]bool // from: targets already followed
}

// deploymentAliases resolves the aliases the stack of deployment declares.
func deploymentAliases(ctx context.Context, exec *sdk.Executor, deployment string) ([]AliasInfo, error) {
	doc, err := readLocalDocument(ctx, exec)
	if err != nil {
		return nil, err
	}
	_, body, err := findDeployment(doc, deployment)
	if err != nil {
		return nil, err
	}
	nodes, err := loadNodes(ctx, exec)
	if err != nil {
		return nil, err
	}
	r := &stackResolver{nodes: nodes, aliases: map[string]string{}, seen: map[string]bool{}, followed: map[string]bool{}}

	// A deployment names its box, source or instance by `from:`, which may be a box, a source, or a pod, vm or
	// kubernetes instance that follows its own `from:` chain (D-VAL-2, D-DEP-9); a local deployment composes its
	// candies by `require:` (D-DOC-4). The reference as written is the node's name in the load: no searching.
	if from, ok := body["from"].(string); ok && from != "" {
		if err := r.follow(from); err != nil {
			return nil, fmt.Errorf("deployment %q: %w", deployment, err)
		}
	}
	for _, ref := range refList(body["require"]) {
		if err := r.walk(ref); err != nil {
			return nil, fmt.Errorf("deployment %q: %w", deployment, err)
		}
	}
	names := make([]string, 0, len(r.aliases))
	for name := range r.aliases {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]AliasInfo, 0, len(names))
	for _, name := range names {
		out = append(out, AliasInfo{Name: name, Command: r.aliases[name]})
	}
	return out, nil
}

// follow resolves a `from:` reference of a deployment or an instance: a candy or box node is walked, a source
// ends the branch with no aliases, and a pod, vm or kubernetes node is an instance that follows its own
// `from:` chain (D-VAL-2, D-DEP-9).
func (r *stackResolver) follow(ref string) error {
	if r.followed[ref] {
		return nil
	}
	n, ok := r.nodes[ref]
	if !ok {
		return fmt.Errorf("the reference %q is not in the load", ref)
	}
	r.followed[ref] = true
	switch n.Kind {
	case "candy":
		return r.walk(ref)
	case "source":
		return nil
	case "pod", "vm", "kubernetes":
		body := map[string]any(n.Body)
		from, _ := body["from"].(string)
		if from == "" {
			return nil
		}
		t := r.target(n, from)
		if t == "" {
			return fmt.Errorf("node %q: its from reference %q is not resolved by the load", ref, from)
		}
		return r.follow(t)
	default:
		return fmt.Errorf("the reference %q is a %s, not a box, source or instance", ref, n.Kind)
	}
}

// walk visits one candy or box node: first its `from:` chain, then the candies it requires, then its inner
// candies, and last its own columns, so every candy enters the stack once, after every candy it requires
// (D-CANDY-2).
func (r *stackResolver) walk(name string) error {
	if r.seen[name] {
		return nil
	}
	n, ok := r.nodes[name]
	if !ok {
		return fmt.Errorf("the candy %q is not in the load", name)
	}
	if n.Kind != "candy" {
		return fmt.Errorf("node %q is a %s, not a candy or box", name, n.Kind)
	}
	r.seen[name] = true
	body := map[string]any(n.Body)
	if from, ok := body["from"].(string); ok && from != "" {
		t := r.target(n, from)
		if t == "" {
			return fmt.Errorf("node %q: its from reference %q is not resolved by the load", name, from)
		}
		if err := r.follow(t); err != nil {
			return err
		}
	}
	for _, ref := range refList(body["require"]) {
		t := r.target(n, ref)
		if t == "" {
			return fmt.Errorf("node %q: the candy %q it requires is not resolved by the load", name, ref)
		}
		if err := r.walk(t); err != nil {
			return err
		}
	}
	for _, inner := range r.inners(name, body) {
		if err := r.walk(inner); err != nil {
			return err
		}
	}
	for alias, command := range aliasMap(body["alias"]) {
		r.aliases[alias] = command
	}
	return nil
}

// target resolves a reference written in n's body to the node's name in the load by the load's own Reference map
// (D-ROLE-8): no search and no fallback.
func (r *stackResolver) target(n spec.LoadNode, written string) string {
	if t, ok := n.Reference[written]; ok && t != "" {
		return string(t)
	}
	return ""
}

// inners are the inner candies of the node that the node store also holds, by their name in the load.
func (r *stackResolver) inners(name string, body map[string]any) []string {
	var out []string
	for key := range body {
		if inner, ok := r.nodes[name+"."+key]; ok && inner.Kind == "candy" {
			out = append(out, name+"."+key)
		}
	}
	sort.Strings(out)
	return out
}

// refList reads a list of references (`require:`), or one reference written alone.
func refList(v any) []string {
	switch t := v.(type) {
	case string:
		if t == "" {
			return nil
		}
		return []string{t}
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// aliasMap reads a node's `alias:` map (D-CANDY-12), each command defaulting to the alias's own name.
func aliasMap(v any) map[string]string {
	out := map[string]string{}
	m, ok := v.(map[string]any)
	if !ok {
		return out
	}
	for name, entry := range m {
		command := name
		if em, ok := entry.(map[string]any); ok {
			if c, ok := em["command"].(string); ok && c != "" {
				command = c
			}
		}
		out[name] = command
	}
	return out
}

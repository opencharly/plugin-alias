package alias

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// TestDeploymentAliasesWalkTheStackInOrder (D-CANDY-12, D-CANDY-2): the aliases of the box's stack merge
// per key in stack order — from chain, required candies, inner candies, own fields — with `command`
// defaulting to the alias's own name.
func TestDeploymentAliasesWalkTheStackInOrder(t *testing.T) {
	ctx := hostContext(t, sampleHost())
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		t.Fatal(err)
	}
	got, err := deploymentAliases(ctx, exec, "web")
	if err != nil {
		t.Fatal(err)
	}
	want := []AliasInfo{
		{Name: "dep-tool", Command: "dt"},
		{Name: "inn", Command: "inn"},
		{Name: "ll", Command: "ll"},
		{Name: "o", Command: "ollama"},
		{Name: "own", Command: "own"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deploymentAliases(web) = %+v, want %+v", got, want)
	}
}

func TestDeploymentAliasesUnknownDeployment(t *testing.T) {
	ctx := hostContext(t, sampleHost())
	exec, _ := sdk.ExecutorForInvoke(ctx, Module)
	if _, err := deploymentAliases(ctx, exec, "nope"); err == nil {
		t.Fatal("an unknown deployment must be an error")
	}
}

// TestInstallWritesTheDeploymentAliases drives the `install` row end to end through the parsed arguments.
func TestInstallWritesTheDeploymentAliases(t *testing.T) {
	ctx := hostContext(t, sampleHost())
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	c := sdk.Command{Directory: "/srv", Stdout: &out, Stderr: &errOut}
	if err := runAlias(ctx, c, aliasArgs{Install: &aliasInstall{Deployment: "web", Dest: dir}}); err != nil {
		t.Fatal(err)
	}
	aliases, err := listAliasScripts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(aliases) != 5 {
		t.Fatalf("installed %d aliases, want 5: %+v", len(aliases), aliases)
	}
	data, err := os.ReadFile(filepath.Join(dir, "o"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "exec charly cmd web ollama \"$@\"\n"; !strings.Contains(string(data), want) {
		t.Fatalf("wrapper o = %q, want it to contain %q", data, want)
	}
	if errOut.Len() == 0 {
		t.Errorf("install printed nothing to stderr")
	}
}

// TestAddWritesOneExplicitAlias checks the deployment lookup for `add` and its refusal for a deployment
// the local document does not have.
func TestAddWritesOneExplicitAlias(t *testing.T) {
	ctx := hostContext(t, sampleHost())
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	c := sdk.Command{Directory: "/srv", Stdout: &out, Stderr: &errOut}
	if err := runAlias(ctx, c, aliasArgs{Add: &aliasAdd{Name: "myalias", Deployment: "web", Command: "myalias", Dest: dir}}); err != nil {
		t.Fatal(err)
	}
	aliases, err := listAliasScripts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(aliases) != 1 || aliases[0] != (AliasInfo{Name: "myalias", Deployment: "web", Command: "myalias"}) {
		t.Fatalf("aliases = %+v", aliases)
	}
	err = runAlias(ctx, c, aliasArgs{Add: &aliasAdd{Name: "x", Deployment: "missing", Command: "x", Dest: dir}})
	if err == nil {
		t.Fatal("add accepted a deployment the local document does not have")
	}
}

// TestAReferenceIsNotSearchedBySuffix proves a reference the load does not name exactly is an error, never a
// suffix match (D-REF-2, C5).
func TestAReferenceIsNotSearchedBySuffix(t *testing.T) {
	host := sampleHost()
	host.doc = []byte("web:\n  pod:\n    description: web\n    from: box\n")
	nodes := spec.NodeSet{}
	for k, n := range host.nodes {
		nodes[k] = n
	}
	nodes["lib.box"] = nodes["mybox"]
	delete(nodes, "mybox")
	host.nodes = nodes
	ctx := hostContext(t, host)
	exec, _ := sdk.ExecutorForInvoke(ctx, Module)
	if _, err := deploymentAliases(ctx, exec, "web"); err == nil {
		t.Fatal("a reference to a node the load does not name exactly was resolved")
	}
}

// TestDeploymentFromASourceHasNoAliases proves a deployment whose from: names a source carries no aliases and
// is not an error (D-VAL-2, D-CANDY-12).
func TestDeploymentFromASourceHasNoAliases(t *testing.T) {
	host := sampleHost()
	host.doc = []byte("web:\n  pod:\n    description: web\n    from: ubuntu-source\n")
	host.nodes = spec.NodeSet{"ubuntu-source": {Identity: "ubuntu-source", Kind: "source", Body: spec.Opaque{}}}
	ctx := hostContext(t, host)
	exec, _ := sdk.ExecutorForInvoke(ctx, Module)
	got, err := deploymentAliases(ctx, exec, "web")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("deploymentAliases(web) = %+v, want none", got)
	}
}

// TestDeploymentFromAnInstanceFollowsItsBox proves a deployment whose from: is an instance of another
// deployment follows that instance's from: chain to its box (D-VAL-2, D-DEP-9).
func TestDeploymentFromAnInstanceFollowsItsBox(t *testing.T) {
	host := sampleHost()
	host.doc = []byte("web:\n  pod:\n    description: web\n    from: base-instance\n")
	nodes := spec.NodeSet{}
	for k, n := range host.nodes {
		nodes[k] = n
	}
	nodes["base-instance"] = spec.LoadNode{Identity: "base-instance", Kind: "pod",
		Reference: map[string]spec.Ref{"mybox": "mybox"}, Body: spec.Opaque{"description": "inst", "from": "mybox"}}
	host.nodes = nodes
	ctx := hostContext(t, host)
	exec, _ := sdk.ExecutorForInvoke(ctx, Module)
	got, err := deploymentAliases(ctx, exec, "web")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("deploymentAliases(web) = %+v, want the five aliases of mybox's stack", got)
	}
}

// TestFromChainEndsAtASource proves a box whose from: chain ends at a source (a node of another kind, absent from
// the candy node set) still installs: the source carries no aliases and ends that branch (D-VAL-2, D-PROTO-21).
func TestFromChainEndsAtASource(t *testing.T) {
	host := sampleHost()
	nodes := spec.NodeSet{}
	for k, n := range host.nodes {
		nodes[k] = n
	}
	base := nodes["base"]
	body := spec.Opaque{}
	for k, v := range base.Body {
		body[k] = v
	}
	body["from"] = "ubuntu-source"
	base.Body = body
	base.Reference = map[string]spec.Ref{"ubuntu-source": "ubuntu-source"}
	nodes["base"] = base
	nodes["ubuntu-source"] = spec.LoadNode{Identity: "ubuntu-source", Kind: "source", Body: spec.Opaque{}}
	host.nodes = nodes
	ctx := hostContext(t, host)
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		t.Fatal(err)
	}
	got, err := deploymentAliases(ctx, exec, "web")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 {
		t.Fatalf("deploymentAliases(web) = %+v, want the five aliases of the box stack", got)
	}
}

package alias

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/climodel"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// servePlugin serves srv on an in-memory gRPC connection, as core does over the plugin socket (D-PROTO-2).
func servePlugin(t *testing.T, srv pb.CharlyServer) pb.CharlyClient {
	t.Helper()
	l := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	pb.RegisterCharlyServer(s, srv)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	conn, err := grpc.NewClient("passthrough:///plugin", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewCharlyClient(conn)
}

// ctxRun carries a call context into a served plugin's Run row, as core's in-proc dispatch threads its executor
// into the call's context.
type ctxRun struct {
	pb.Charly_RunServer
	ctx context.Context
}

func (c ctxRun) Context() context.Context { return c.ctx }

// hostRunServer serves the plugin's rows with the host executor on the context of Run.
type hostRunServer struct {
	pb.CharlyServer
	ctx context.Context
}

func (s hostRunServer) Run(stream pb.Charly_RunServer) error {
	return s.CharlyServer.Run(ctxRun{Charly_RunServer: stream, ctx: s.ctx})
}

// serveAliasWithHost serves the alias server with fake as its host service.
func serveAliasWithHost(t *testing.T, fake *fakeHost) pb.CharlyClient {
	t.Helper()
	return servePlugin(t, hostRunServer{CharlyServer: NewServer(), ctx: hostContext(t, fake)})
}

type runResult struct {
	stdout, stderr string
	exit           int
	err            error
}

// callRun calls the `run` row of the plugin's Charly service with one #RunInput frame, as core does.
func callRun(t *testing.T, client pb.CharlyClient, key, input string) runResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	stream, err := client.Run(ctx)
	if err != nil {
		return runResult{err: err}
	}
	id := strings.Repeat("a", 32)
	header := `{"call_id":"` + id + `","key":"` + key + `","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`
	if err := stream.Send(&pb.TerminalFrame{HeaderJson: []byte(header), CallId: id, InputJson: []byte(input)}); err != nil {
		return runResult{err: err}
	}
	if err := stream.CloseSend(); err != nil {
		return runResult{err: err}
	}
	r := runResult{}
	for {
		frame, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return r
		}
		if err != nil {
			r.err = err
			return r
		}
		var m struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   []byte `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				Status int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &m); err != nil {
			r.err = err
			return r
		}
		switch {
		case m.Chunk != nil && m.Chunk.Stream == "stdout":
			r.stdout += string(m.Chunk.Data)
		case m.Chunk != nil && m.Chunk.Stream == "stderr":
			r.stderr += string(m.Chunk.Data)
		case m.Exit != nil:
			r.exit = m.Exit.Status
		}
	}
}

// TestDescribeNamesModuleAndSubcommand pins D-PROTO-5: describe names the module and the methods per
// key, and nothing else.
func TestDescribeNamesModuleAndSubcommand(t *testing.T) {
	out, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.GetDescribe(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"module": "github.com/opencharly/plugin-alias",
		"method": map[string]any{"subcommand": map[string]any{"alias": []any{"run"}}},
	}
	rawWant, _ := json.Marshal(want)
	rawGot, _ := json.Marshal(got)
	if !bytes.Equal(rawGot, rawWant) {
		t.Fatalf("describe answered %s, want %s", rawGot, rawWant)
	}
}

// TestRunRowListsInstalledAliases drives the real gRPC `run` row of `subcommand:alias` through
// sdk.ServeCommandTable, reading the arguments core parsed from #AliasSubcommand.
func TestRunRowListsInstalledAliases(t *testing.T) {
	client := serveAliasWithHost(t, &fakeHost{})
	dir := t.TempDir()
	if err := writeAliasScript(dir, "ollama", "web", "ollama"); err != nil {
		t.Fatal(err)
	}
	r := callRun(t, client, "subcommand:alias", `{"config":{"list":{"dest":"`+dir+`"}},"directory":"/srv"}`)
	if r.err != nil || r.exit != 0 {
		t.Fatalf("run: err=%v exit=%d stderr=%q", r.err, r.exit, r.stderr)
	}
	if r.stdout != "ollama\tweb\tollama\n" {
		t.Fatalf("stdout = %q", r.stdout)
	}
}

func TestRunRowListJSON(t *testing.T) {
	client := serveAliasWithHost(t, &fakeHost{})
	dir := t.TempDir()
	if err := writeAliasScript(dir, "ollama", "web", "ollama"); err != nil {
		t.Fatal(err)
	}
	r := callRun(t, client, "subcommand:alias", `{"config":{"list":{"dest":"`+dir+`"}},"directory":"/srv","format":"json"}`)
	if r.err != nil || r.exit != 0 {
		t.Fatalf("run: err=%v exit=%d stderr=%q", r.err, r.exit, r.stderr)
	}
	var got []AliasInfo
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("json output %q: %v", r.stdout, err)
	}
	if len(got) != 1 || got[0] != (AliasInfo{Name: "ollama", Deployment: "web", Command: "ollama"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestRunRowRemoveAndUninstall(t *testing.T) {
	client := serveAliasWithHost(t, &fakeHost{})
	dir := t.TempDir()
	if err := writeAliasScript(dir, "ollama", "web", "ollama"); err != nil {
		t.Fatal(err)
	}
	if err := writeAliasScript(dir, "jq", "web", "jq"); err != nil {
		t.Fatal(err)
	}
	if err := writeAliasScript(dir, "other", "db", "psql"); err != nil {
		t.Fatal(err)
	}
	r := callRun(t, client, "subcommand:alias", `{"config":{"remove":{"name":"ollama","dest":"`+dir+`"}},"directory":"/srv"}`)
	if r.err != nil || r.exit != 0 {
		t.Fatalf("remove: err=%v exit=%d stderr=%q", r.err, r.exit, r.stderr)
	}
	r = callRun(t, client, "subcommand:alias", `{"config":{"uninstall":{"deployment":"web","dest":"`+dir+`"}},"directory":"/srv"}`)
	if r.err != nil || r.exit != 0 {
		t.Fatalf("uninstall: err=%v exit=%d stderr=%q", r.err, r.exit, r.stderr)
	}
	aliases, err := listAliasScripts(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(aliases) != 1 || aliases[0].Name != "other" {
		t.Fatalf("remaining aliases = %+v", aliases)
	}
}

// TestRunRowRefusesAnUnknownSubcommand: sdk.ServeCommandTable refuses a config naming no row.
func TestRunRowRefusesAnUnknownSubcommand(t *testing.T) {
	client := serveAliasWithHost(t, &fakeHost{})
	r := callRun(t, client, "subcommand:alias", `{"config":{"nope":{}},"directory":"/srv"}`)
	if r.err == nil {
		t.Fatalf("an unknown subcommand was accepted: %+v", r)
	}
}

// TestRunRowRefusesTwoCommands proves the one-row invariant of sdk.ServeCommandTable: a config naming two
// rows is refused before runAlias is called.
func TestRunRowRefusesTwoCommands(t *testing.T) {
	client := serveAliasWithHost(t, &fakeHost{})
	r := callRun(t, client, "subcommand:alias", `{"config":{"list":{},"remove":{"name":"x"}},"directory":"/srv"}`)
	if r.err == nil {
		t.Fatalf("a config naming two rows was accepted: %+v", r)
	}
}

// fakeHost is the host service core gives a command: answers `get local_document` and `get node`.
type fakeHost struct {
	pb.UnimplementedCharlyServer
	doc       []byte
	nodes     spec.NodeSet
	hostPaths map[spec.HostPath]spec.Directory
}

func (f *fakeHost) Get(_ context.Context, in *pb.GetInput) (*pb.GetOutput, error) {
	var key spec.StoreKeyWire
	if err := json.Unmarshal(in.GetGet(), &key); err != nil {
		return nil, err
	}
	var val spec.StoreValueWire
	switch {
	case key.LocalDocument != nil:
		val.LocalDocument = &spec.LocalDocument{
			Content: spec.Base64(base64.StdEncoding.EncodeToString(f.doc)),
			Read:    spec.Digest("sha256:" + strings.Repeat("0", 64)),
		}
	case key.Node != nil:
		nodes := f.nodes
		val.Node = &nodes
	case key.HostPath != "":
		dir := spec.Directory(key.HostPath)
		if mapped, ok := f.hostPaths[key.HostPath]; ok {
			dir = mapped
		}
		val.HostPath = dir
	default:
		return nil, fmt.Errorf("unexpected store key %s", in.GetGet())
	}
	// Core answers with a value of its definition, and so does this host (D-PROTO-6).
	if err := climodel.ValidateGenerated("#StoreValue", val); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(val)
	if err != nil {
		return nil, err
	}
	return &pb.GetOutput{Get: raw}, nil
}

// hostContext returns a context carrying the in-proc host executor of fake, as core hands a
// compiled-in command (D-PROTO-13).
func hostContext(t *testing.T, fake *fakeHost) context.Context {
	t.Helper()
	client := servePlugin(t, fake)
	exec := sdk.NewInProcExecutor(client, "")
	return sdk.ContextWithExecutor(context.Background(), exec)
}

// loadNode is a node of the load, in the repository of the tests, with the nodes its body names.
func loadNode(name spec.Ref, kind spec.Word, body spec.Opaque, names ...string) spec.LoadNode {
	node := spec.LoadNode{Identity: name, Kind: kind, Repo: "opencharly/example", File: map[string]spec.Digest{},
		Reference: map[string]spec.Ref{}, Body: body}
	for _, name := range names {
		node.Reference[name] = spec.Ref(name)
	}
	return node
}

// sampleHost is a local document with one pod deployment over a box, and the candy nodes of the load.
func sampleHost() *fakeHost {
	doc := []byte("web:\n  pod:\n    description: web\n    from: mybox\n")
	nodes := spec.NodeSet{
		"base": loadNode("base", "candy", spec.Opaque{
			"description": "base", "alias": map[string]any{"ll": map[string]any{}, "o": map[string]any{"command": "llama"}},
		}),
		"dep": loadNode("dep", "candy", spec.Opaque{
			"description": "dep", "alias": map[string]any{"dep-tool": map[string]any{"command": "dt"}},
		}),
		"mybox": loadNode("mybox", "candy", spec.Opaque{
			"description": "mybox", "from": "base", "require": []any{"dep"},
			"alias": map[string]any{"o": map[string]any{"command": "ollama"}, "own": map[string]any{}},
			"inner": map[string]any{"description": "inner"},
		}, "base", "dep"),
		"mybox.inner": loadNode("mybox.inner", "candy", spec.Opaque{
			"description": "inner", "alias": map[string]any{"inn": map[string]any{}},
		}),
	}
	return &fakeHost{doc: doc, nodes: nodes}
}

// closedOutput refuses every write, as the output of a command does whose reader is gone.
type closedOutput struct{}

func (closedOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// TestAnOutputThatRefusesIsAnError proves that no row says it succeeded where its report could not be printed, and
// that `install` and `uninstall` still write and remove every alias.
func TestAnOutputThatRefusesIsAnError(t *testing.T) {
	ctx, dir := hostContext(t, sampleHost()), t.TempDir()
	c := sdk.Command{Stdout: closedOutput{}, Stderr: closedOutput{}}
	for _, row := range []struct {
		name string
		args aliasArgs
		left int
	}{
		{"install", aliasArgs{Install: &aliasInstall{Deployment: "web", Dest: dir}}, 5},
		{"add", aliasArgs{Add: &aliasAdd{Name: "x", Deployment: "web", Command: "x", Dest: dir}}, 6},
		{"list", aliasArgs{List: &aliasList{Dest: dir}}, 6},
		{"remove", aliasArgs{Remove: &aliasRemove{Name: "x", Dest: dir}}, 5},
		{"uninstall", aliasArgs{Uninstall: &aliasUninstall{Deployment: "web", Dest: dir}}, 0},
	} {
		if err := runAlias(ctx, c, row.args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("%s: the error is %v, not the one of its output", row.name, err)
		}
		left, err := listAliasScripts(dir)
		if err != nil || len(left) != row.left {
			t.Errorf("%s leaves %d aliases and %v, want %d", row.name, len(left), err, row.left)
		}
	}
}

// TestTheHostRefusesAnAnswerCoreCannotGive proves that a node of a test which breaks its definition fails that test.
func TestTheHostRefusesAnAnswerCoreCannotGive(t *testing.T) {
	host := &fakeHost{nodes: spec.NodeSet{"base": {Identity: "base", Kind: "candy"}}}
	_, err := host.Get(context.Background(), &pb.GetInput{Get: []byte(`{"node":{}}`)})
	if err == nil || !strings.Contains(err.Error(), "#StoreValue: node.base.") {
		t.Fatalf("the error is %v, want one that names the node", err)
	}
}

// `install` checks every name before it writes one: a later name the user holds installs nothing (D-CANDY-12).
func TestInstallWritesNothingWhereALaterNameIsTaken(t *testing.T) {
	ctx, dir := hostContext(t, sampleHost()), t.TempDir()
	mine := []byte("#!/bin/sh\necho my own program\n")
	if err := os.WriteFile(filepath.Join(dir, "own"), mine, 0755); err != nil {
		t.Fatal(err)
	}
	c := sdk.Command{Stdout: io.Discard, Stderr: io.Discard}
	if err := runAlias(ctx, c, aliasArgs{Install: &aliasInstall{Deployment: "web", Dest: dir}}); err == nil {
		t.Fatal("install replaced a file of the user's")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("the directory holds %v, %v", entries, err)
	}
}

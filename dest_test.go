package alias

import (
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// TestResolveDestUsesTheHostPathStore pins D-PROTO-24: dest is resolved through core's host_path store, never
// from the plugin's environment, and an empty dest is refused (the default belongs to the schema, D-LAW-5).
func TestResolveDestUsesTheHostPathStore(t *testing.T) {
	dir := t.TempDir()
	fake := &fakeHost{hostPaths: map[spec.HostPath]spec.Directory{"~/.local/bin": spec.Directory(dir)}}
	ctx := hostContext(t, fake)
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		t.Fatal(err)
	}
	got, err := resolveDest(ctx, exec, "~/.local/bin")
	if err != nil {
		t.Fatal(err)
	}
	if got != dir {
		t.Errorf("resolveDest(~/.local/bin) = %q, want the host_path store's %q", got, dir)
	}
	if _, err := resolveDest(ctx, exec, ""); err == nil {
		t.Error("an empty dest must be refused: the default belongs to the schema")
	}
}

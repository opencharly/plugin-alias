package alias

import (
	"os"
	"strings"
	"testing"
)

// TestPluginCandyIsAtTheRepositoryRoot pins DESIGN §4.1: the plugin candy sits at the root of its
// repository, its module is the root go.mod, it provides the one `subcommand: alias` word, and no
// second manifest lives in a nested candy directory.
func TestPluginCandyIsAtTheRepositoryRoot(t *testing.T) {
	manifest, err := os.ReadFile("charly.yml")
	if err != nil {
		t.Fatalf("the plugin candy must be charly.yml at the repository root: %v", err)
	}
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(manifest), "module: github.com/opencharly/plugin-alias\n") {
		t.Error("charly.yml must declare `module: github.com/opencharly/plugin-alias`")
	}
	if !strings.Contains(string(manifest), "subcommand: {alias: {}}") {
		t.Error("charly.yml must provide the one `subcommand: {alias: {}}` word")
	}
	if !strings.Contains(string(manifest), "host: {local_document: {}, node: {}}") {
		t.Error("charly.yml must list the host rows the command reads under `need: host:`")
	}
	if !strings.HasPrefix(string(gomod), "module github.com/opencharly/plugin-alias\n") {
		t.Errorf("go.mod must declare the root module, got %q", strings.SplitN(string(gomod), "\n", 2)[0])
	}
	if _, err := os.Stat("candy"); err == nil {
		t.Error("no nested candy/ directory may hold a second manifest: one plugin candy per repository")
	}
	if strings.Contains(string(manifest), "providers:") {
		t.Error("the retired `plugin.providers` declaration must not return: `provide:` is the manifest")
	}
}

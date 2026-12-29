package alias

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAliasScript(t *testing.T) {
	script := generateAliasScript("web", "ollama")

	if !strings.HasPrefix(script, "#!/bin/sh\n") {
		t.Error("script should start with shebang")
	}
	if !strings.Contains(script, aliasMarker) {
		t.Error("script should contain charly-alias marker")
	}
	if !strings.Contains(script, "# deployment: web") {
		t.Error("script should contain deployment metadata")
	}
	if !strings.Contains(script, "# command: ollama") {
		t.Error("script should contain command metadata")
	}
	if !strings.Contains(script, `exec charly cmd web ollama "$@"`) {
		t.Errorf("script should run the command through charly cmd, got:\n%s", script)
	}
	if strings.Contains(script, "charly shell") {
		t.Errorf("script must not run charly shell, got:\n%s", script)
	}
}

func TestWriteAndListAliasScripts(t *testing.T) {
	dir := t.TempDir()

	if err := writeAliasScript(dir, "mycmd", "web", "mycommand"); err != nil {
		t.Fatalf("writeAliasScript() error = %v", err)
	}

	path := filepath.Join(dir, "mycmd")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Mode().Perm() != 0755 {
		t.Errorf("file mode = %o, want 0755", info.Mode().Perm())
	}

	aliases, err := listAliasScripts(dir)
	if err != nil {
		t.Fatalf("listAliasScripts() error = %v", err)
	}
	if len(aliases) != 1 {
		t.Fatalf("listAliasScripts() returned %d aliases, want 1", len(aliases))
	}
	if aliases[0].Name != "mycmd" {
		t.Errorf("alias name = %q, want %q", aliases[0].Name, "mycmd")
	}
	if aliases[0].Deployment != "web" {
		t.Errorf("alias deployment = %q, want %q", aliases[0].Deployment, "web")
	}
	if aliases[0].Command != "mycommand" {
		t.Errorf("alias command = %q, want %q", aliases[0].Command, "mycommand")
	}
}

func TestRemoveAliasScript(t *testing.T) {
	dir := t.TempDir()
	if err := writeAliasScript(dir, "mycmd", "web", "mycommand"); err != nil {
		t.Fatalf("writeAliasScript() error = %v", err)
	}
	if err := removeAliasScript(dir, "mycmd"); err != nil {
		t.Fatalf("removeAliasScript() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "mycmd")); !os.IsNotExist(err) {
		t.Error("file should be removed")
	}
}

func TestRemoveAliasScriptNotCharlyAlias(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notmine")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho hello\n"), 0755); err != nil {
		t.Fatal(err)
	}
	err := removeAliasScript(dir, "notmine")
	if err == nil {
		t.Error("expected error when removing non-charly alias")
	}
	if !strings.Contains(err.Error(), "not a charly alias") {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("file should not be removed")
	}
}

func TestRemoveAliasScriptNotFound(t *testing.T) {
	dir := t.TempDir()
	err := removeAliasScript(dir, "nonexistent")
	if err == nil {
		t.Error("expected error for missing alias")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestListAliasScriptsEmptyDir(t *testing.T) {
	aliases, err := listAliasScripts(t.TempDir())
	if err != nil {
		t.Fatalf("listAliasScripts() error = %v", err)
	}
	if len(aliases) != 0 {
		t.Errorf("expected 0 aliases, got %d", len(aliases))
	}
}

func TestListAliasScriptsNonexistentDir(t *testing.T) {
	aliases, err := listAliasScripts("/nonexistent/path/12345")
	if err != nil {
		t.Fatalf("listAliasScripts() should not error for nonexistent dir, got: %v", err)
	}
	if len(aliases) != 0 {
		t.Errorf("expected 0 aliases, got %d", len(aliases))
	}
}

// The directory of the wrappers is the user's own: what else is in it stops no listing.
func TestListAliasScriptsPassesOverWhatIsNoWrapper(t *testing.T) {
	dir := t.TempDir()
	if err := writeAliasScript(dir, "mine", "app", "run"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a-binary"), []byte("\x7fELF"+strings.Repeat("\x00", 1<<17)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "dangling")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "a-directory")); err != nil {
		t.Fatal(err)
	}
	got, err := listAliasScripts(dir)
	if err != nil || len(got) != 1 || got[0].Name != "mine" {
		t.Fatalf("listAliasScripts() = %+v, %v; want the one wrapper", got, err)
	}
}

// A wrapper replaces nothing but a wrapper of its own deployment (D-CANDY-12).
func TestWriteAliasScriptKeepsWhatIsNotItsOwn(t *testing.T) {
	dir := t.TempDir()
	own := "#!/bin/sh\necho my own program\n"
	if err := os.WriteFile(filepath.Join(dir, "tool"), []byte(own), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tool", "link"} {
		if err := writeAliasScript(dir, name, "web", "run"); err == nil {
			t.Errorf("%s was replaced", name)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "tool")); err != nil || string(b) != own {
		t.Errorf("tool reads %q, %v", b, err)
	}
	if err := writeAliasScript(dir, "w", "web", "run"); err != nil {
		t.Fatal(err)
	}
	if err := writeAliasScript(dir, "w", "web", "serve"); err != nil {
		t.Errorf("a deployment's own wrapper is written again: %v", err)
	}
	if err := writeAliasScript(dir, "w", "other", "run"); err == nil {
		t.Error("another deployment's wrapper was replaced")
	}
}

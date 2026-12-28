package alias

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExpandDestResolvesTheSchemaDefault pins that the default is the schema's (`~/.local/bin`), expanded here,
// and that an empty value has no hidden fallback (D-LAW-5).
func TestExpandDestResolvesTheSchemaDefault(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	got, err := expandDest("~/.local/bin")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".local", "bin"); got != want {
		t.Errorf("expandDest(~/.local/bin) = %q, want %q", got, want)
	}
	if got, err := expandDest("/opt/bin"); err != nil || got != "/opt/bin" {
		t.Errorf("expandDest(/opt/bin) = %q, %v", got, err)
	}
	if _, err := expandDest(""); err == nil {
		t.Error("an empty dest must be refused: the default belongs to the schema")
	}
}

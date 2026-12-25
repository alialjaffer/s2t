package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenEditorBlankEditorFallsBack(t *testing.T) {
	t.Setenv("EDITOR", "   ")
	t.Setenv("VISUAL", "true")
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := openEditor(path); err != nil {
		t.Errorf("openEditor() error = %v, want nil (blank EDITOR should fall back to VISUAL)", err)
	}
}

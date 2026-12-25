package upgrade

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceBinarySwapsNewBinaryIn(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "s2t")
	tmp := filepath.Join(dir, "new")
	os.WriteFile(exe, []byte("old"), 0o755)
	os.WriteFile(tmp, []byte("new"), 0o755)

	if err := replaceBinary(tmp, exe, true); err != nil {
		t.Fatalf("replaceBinary() error = %v", err)
	}
	if got, _ := os.ReadFile(exe); string(got) != "new" {
		t.Errorf("exe = %q, want %q", got, "new")
	}
}

func TestReplaceBinaryRestoresExeWhenSwapFails(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "s2t")
	os.WriteFile(exe, []byte("old"), 0o755)

	if err := replaceBinary(filepath.Join(dir, "missing"), exe, true); err == nil {
		t.Fatal("replaceBinary() error = nil, want error")
	}
	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("no binary left at exe: %v", err)
	}
	if string(got) != "old" {
		t.Errorf("exe = %q, want %q", got, "old")
	}
}

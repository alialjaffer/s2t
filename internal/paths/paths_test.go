package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir() failed: %v", err)
	}

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "bare tilde expands to home", path: "~", want: home},
		{name: "tilde slash expands relative to home", path: "~/.kube/config", want: filepath.Join(home, ".kube/config")},
		{name: "absolute path is unchanged", path: "/etc/kube/config", want: "/etc/kube/config"},
		{name: "empty path is unchanged", path: "", want: ""},
		{name: "tilde without slash is not expanded", path: "~foo/config", want: "~foo/config"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandHome(tt.path)
			if err != nil {
				t.Fatalf("ExpandHome(%q) returned error: %v", tt.path, err)
			}
			if got != tt.want {
				t.Errorf("ExpandHome(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

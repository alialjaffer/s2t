package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// ExpandHome resolves a leading "~" to the current user's home directory.
// exec.Command bypasses the shell, so "~" is never expanded automatically the
// way it would be when kubectl runs directly from a terminal.
func ExpandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, path[2:]), nil
}

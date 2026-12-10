package kube

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestConnArgsKubeconfig pins the behavior the KUBECONFIG-vs---kubeconfig fix
// depends on: an empty kubeconfig (no explicit --kubeconfig override) must
// produce no arguments at all, so the kubectl subprocess inherits KUBECONFIG
// from the environment and merges any colon-separated paths itself, rather
// than being handed a raw multi-path string via --kubeconfig, which kubectl
// treats as a single (nonexistent) file and fails on.
func TestConnArgsKubeconfig(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir() failed: %v", err)
	}

	tests := []struct {
		name       string
		kubeconfig string
		want       []string
	}{
		{
			name:       "empty kubeconfig omits the flag entirely",
			kubeconfig: "",
			want:       nil,
		},
		{
			name:       "explicit path is passed through as --kubeconfig",
			kubeconfig: "/etc/kube/config",
			want:       []string{"--kubeconfig", "/etc/kube/config"},
		},
		{
			name:       "explicit tilde path is expanded before being passed",
			kubeconfig: "~/.kube/config",
			want:       []string{"--kubeconfig", filepath.Join(home, ".kube/config")},
		},
		{
			name:       "explicit multi-path value is passed through unsplit",
			kubeconfig: "/tmp/a:/tmp/b",
			want:       []string{"--kubeconfig", "/tmp/a:/tmp/b"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Conn{Kubeconfig: tt.kubeconfig}.Args()
			if err != nil {
				t.Fatalf("Conn.Args() for %q returned error: %v", tt.kubeconfig, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Conn.Args() for %q = %#v, want %#v", tt.kubeconfig, got, tt.want)
			}
		})
	}
}

// TestFetchResourceJSONArgsOmitKubeconfigWhenUnset guards against a
// regression where an empty --kubeconfig re-appears as a literal argument
// with an empty value, which would override a KUBECONFIG the subprocess
// would otherwise inherit from the environment.
func TestFetchResourceJSONArgsOmitKubeconfigWhenUnset(t *testing.T) {
	kcArgs, err := Conn{}.Args()
	if err != nil {
		t.Fatalf("Conn{}.Args() returned error: %v", err)
	}
	args := append(kcArgs, "get", "secret", "my-secret", "-n", "default", "-o", "json")

	for _, a := range args {
		if a == "--kubeconfig" {
			t.Fatalf("args unexpectedly contain --kubeconfig: %#v", args)
		}
	}

	want := []string{"get", "secret", "my-secret", "-n", "default", "-o", "json"}
	if !reflect.DeepEqual(args, want) {
		t.Errorf("args = %#v, want %#v", args, want)
	}
}

func TestConnArgsContext(t *testing.T) {
	got, err := Conn{Kubeconfig: "/etc/kube/config", Context: "prod"}.Args()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--kubeconfig", "/etc/kube/config", "--context", "prod"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Args() = %#v, want %#v", got, want)
	}

	got, _ = Conn{Context: "prod"}.Args()
	if want := []string{"--context", "prod"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Args() = %#v, want %#v", got, want)
	}
}

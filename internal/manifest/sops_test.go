package manifest

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// installFakeSops writes a shell script named "sops" to a temp dir and puts
// that dir first on PATH, so a test controls exactly what `sops decrypt`
// returns.
func installFakeSops(t *testing.T, body string) {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, sopsBinary), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatalf("writing fake sops: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// fakeSopsReturning installs a fake sops that records its argv and stdin,
// then prints output as its decrypted result. It returns the paths holding
// the recorded argv and stdin.
func fakeSopsReturning(t *testing.T, output string) (argsFile, stdinFile string) {
	t.Helper()

	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args")
	stdinFile = filepath.Join(dir, "stdin")
	outputFile := filepath.Join(dir, "output.json")
	if err := os.WriteFile(outputFile, []byte(output), 0o644); err != nil {
		t.Fatalf("writing fake sops output: %v", err)
	}

	installFakeSops(t, fmt.Sprintf("printf '%%s\\n' \"$@\" > %s\ncat > %s\ncat %s\n", argsFile, stdinFile, outputFile))
	return argsFile, stdinFile
}

func readFileOrFail(t *testing.T, path string) string {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(raw)
}

func TestSopsParser(t *testing.T) {
	tests := []struct {
		name          string
		kind          string
		input         string
		decrypted     string
		wantInputType string
		wantPlain     map[string]string
	}{
		{
			name:          "secret with stringData",
			kind:          KindSecret,
			input:         "stringData:\n    password: ENC[AES256_GCM,data:x,type:str]\n",
			decrypted:     `{"stringData":{"password":"hunter2"}}`,
			wantInputType: "yaml",
			wantPlain:     map[string]string{"password": "hunter2"},
		},
		{
			name:          "secret with base64 data",
			kind:          KindSecret,
			input:         "data:\n    password: ENC[AES256_GCM,data:x,type:str]\n",
			decrypted:     `{"data":{"password":"aHVudGVyMg=="}}`,
			wantInputType: "yaml",
			wantPlain:     map[string]string{"password": "hunter2"},
		},
		{
			name:          "configmap",
			kind:          KindConfigMap,
			input:         "data:\n    LOG_LEVEL: ENC[AES256_GCM,data:x,type:str]\n",
			decrypted:     `{"data":{"LOG_LEVEL":"info"}}`,
			wantInputType: "yaml",
			wantPlain:     map[string]string{"LOG_LEVEL": "info"},
		},
		{
			name:          "json input is detected by its leading brace",
			kind:          KindSecret,
			input:         "  \n{\"data\":{\"password\":\"ENC[AES256_GCM,data:x,type:str]\"}}",
			decrypted:     `{"data":{"password":"aHVudGVyMg=="}}`,
			wantInputType: "json",
			wantPlain:     map[string]string{"password": "hunter2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argsFile, stdinFile := fakeSopsReturning(t, tt.decrypted)

			data, err := (sopsParser{kind: tt.kind}).Parse([]byte(tt.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			wantArgs := "decrypt\n--input-type\n" + tt.wantInputType + "\n--output-type\njson\n/dev/stdin\n"
			if got := readFileOrFail(t, argsFile); got != wantArgs {
				t.Errorf("sops args = %q, want %q", got, wantArgs)
			}
			if got := readFileOrFail(t, stdinFile); got != tt.input {
				t.Errorf("sops stdin = %q, want %q", got, tt.input)
			}

			got := map[string]string{}
			for key, value := range data {
				decoded, err := base64.StdEncoding.DecodeString(value)
				if err != nil {
					t.Fatalf("Parse() returned non-base64 value for %q: %v", key, err)
				}
				got[key] = string(decoded)
			}
			if !reflect.DeepEqual(got, tt.wantPlain) {
				t.Errorf("Parse() decoded = %v, want %v", got, tt.wantPlain)
			}
		})
	}
}

func TestSopsParserReportsStderr(t *testing.T) {
	installFakeSops(t, "printf 'sops metadata not found\\n' >&2\nexit 1\n")

	_, err := (sopsParser{kind: KindSecret}).Parse([]byte("data: {}\n"))
	if err == nil {
		t.Fatal("Parse() succeeded despite sops exiting non-zero, want error")
	}
	if !strings.Contains(err.Error(), "sops metadata not found") {
		t.Errorf("Parse() error = %q, want it to include sops stderr", err)
	}
}

func TestSopsParserMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := (sopsParser{kind: KindSecret}).Parse([]byte("data: {}\n"))
	if err == nil {
		t.Fatal("Parse() succeeded with no sops binary on PATH, want error")
	}
	if !strings.Contains(err.Error(), "sops not found on PATH") {
		t.Errorf("Parse() error = %q, want the install hint", err)
	}
}

func TestSopsParserMalformedOutput(t *testing.T) {
	fakeSopsReturning(t, "this is not json")

	if _, err := (sopsParser{kind: KindSecret}).Parse([]byte("data: {}\n")); err == nil {
		t.Fatal("Parse() succeeded on non-JSON sops output, want error")
	}
}

// TestSopsParserRealSops round-trips a Secret through a real sops age key,
// which is the one thing a fake cannot prove: that the argv and stdin the
// parser builds are accepted by the sops CLI itself.
func TestSopsParserRealSops(t *testing.T) {
	if _, err := exec.LookPath(sopsBinary); err != nil {
		t.Skip("sops not installed")
	}
	if _, err := exec.LookPath("age-keygen"); err != nil {
		t.Skip("age-keygen not installed")
	}

	dir := t.TempDir()
	keyFile := filepath.Join(dir, "key.txt")
	if out, err := exec.Command("age-keygen", "-o", keyFile).CombinedOutput(); err != nil {
		t.Fatalf("age-keygen: %v: %s", err, out)
	}

	var recipient string
	for _, field := range strings.Fields(readFileOrFail(t, keyFile)) {
		if strings.HasPrefix(field, "age1") {
			recipient = field
			break
		}
	}
	if recipient == "" {
		t.Fatal("no age recipient found in generated key file")
	}
	t.Setenv("SOPS_AGE_KEY_FILE", keyFile)

	plain := []byte("apiVersion: v1\nkind: Secret\nmetadata:\n  name: db-creds\nstringData:\n  password: hunter2\n")
	encrypt := exec.Command(sopsBinary, "encrypt", "--input-type", "yaml", "--age", recipient, "/dev/stdin")
	encrypt.Stdin = bytes.NewReader(plain)
	encrypted, err := encrypt.Output()
	if err != nil {
		t.Fatalf("sops encrypt: %v", err)
	}
	if strings.Contains(string(encrypted), "hunter2") {
		t.Fatal("sops encrypt left the plaintext in its output")
	}

	data, err := (sopsParser{kind: KindSecret}).Parse(encrypted)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	decoded, err := base64.StdEncoding.DecodeString(data["password"])
	if err != nil {
		t.Fatalf("Parse() returned non-base64 value: %v", err)
	}
	if string(decoded) != "hunter2" {
		t.Errorf("Parse()[password] = %q, want %q", decoded, "hunter2")
	}
}

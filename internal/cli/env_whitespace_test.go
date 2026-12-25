package cli

import (
	"reflect"
	"testing"

	"github.com/alialjaffer/s2t/internal/manifest"
)

func TestParseEnvFileKeepsTrailingSpace(t *testing.T) {
	got, err := parseEnvFile([]byte("password=s3cret  \n"))
	if err != nil {
		t.Fatalf("parseEnvFile() error = %v", err)
	}
	want := manifest.DecodedData{"password": "s3cret  "}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseEnvFile() = %q, want %q", got["password"], want["password"])
	}
}

func TestParseEnvKeepsLeadingAndTrailingSpace(t *testing.T) {
	got, err := parseEnv([]byte("password= x "))
	if err != nil {
		t.Fatalf("parseEnv() error = %v", err)
	}
	if got["password"] != " x " {
		t.Errorf("parseEnv() value = %q, want %q", got["password"], " x ")
	}
}

func TestEnvEditNoOpWithTrailingSpace(t *testing.T) {
	data := manifest.DecodedData{"pw": "x "}
	rendered, err := renderEditable("env", data)
	if err != nil {
		t.Fatalf("renderEditable() error = %v", err)
	}
	edited, err := parseEnvFile(rendered)
	if err != nil {
		t.Fatalf("parseEnvFile() error = %v", err)
	}
	if patch, changed := changePatch(manifest.KindSecret, data, edited); changed {
		t.Errorf("no-op edit produced patch %#v", patch)
	}
}

func TestParseEnvFileCRLF(t *testing.T) {
	got, err := parseEnvFile([]byte("a=1\r\nb=2\r\n"))
	if err != nil {
		t.Fatalf("parseEnvFile() error = %v", err)
	}
	want := manifest.DecodedData{"a": "1", "b": "2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseEnvFile() = %q, want %q", got, want)
	}
}

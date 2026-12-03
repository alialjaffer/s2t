package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// sopsBinary names the CLI this parser shells out to. Decryption stays in
// that process so the user's own key setup (SOPS_AGE_KEY_FILE, cloud
// credentials, gpg-agent) applies unchanged.
const sopsBinary = "sops"

// sopsParser decrypts a SOPS-encrypted Secret or ConfigMap manifest through
// `sops decrypt`. Like sealedSecretParser, it depends on external key
// material, so it is reachable only through an explicit --format sops, never
// through anyParser's auto-detect chain.
type sopsParser struct{ kind string }

func (p sopsParser) Parse(raw []byte) (SecretData, error) {
	decrypted, err := sopsDecrypt(raw)
	if err != nil {
		return nil, err
	}

	// --output-type json always yields a plain manifest, so the JSON parser
	// applies the usual data/stringData/binaryData rules per kind.
	return jsonParser{kind: p.kind}.Parse(decrypted)
}

// sopsDecrypt pipes raw through `sops decrypt` and returns the decrypted
// JSON. The input type has to be stated explicitly: the manifest arrives on
// stdin, so sops cannot infer it from a file extension.
func sopsDecrypt(raw []byte) ([]byte, error) {
	inputType := "yaml"
	if trimmed := bytes.TrimLeft(raw, " \t\r\n"); len(trimmed) > 0 && trimmed[0] == '{' {
		inputType = "json"
	}

	cmd := exec.Command(sopsBinary, "decrypt", "--input-type", inputType, "--output-type", "json", "/dev/stdin")
	cmd.Stdin = bytes.NewReader(raw)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("%s not found on PATH; install it to use --format sops", sopsBinary)
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%s decrypt failed: %s", sopsBinary, msg)
		}
		return nil, fmt.Errorf("%s decrypt failed: %w", sopsBinary, err)
	}
	return out, nil
}

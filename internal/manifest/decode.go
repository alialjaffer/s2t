package manifest

import (
	"encoding/base64"
	"fmt"
	"io"
	"sort"
)

// DecodedData maps a secret key to its already base64-decoded plaintext value.
type DecodedData map[string]string

// Decode base64-decodes every value in data. Any value that isn't valid
// base64 is passed through as-is, with a warning written to warnOut.
func Decode(warnOut io.Writer, data SecretData) DecodedData {
	decoded := make(DecodedData, len(data))

	for k, v := range data {
		raw, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			fmt.Fprintf(warnOut, "warning: %s is not valid base64, printing raw value\n", k)
			decoded[k] = v
			continue
		}
		decoded[k] = string(raw)
	}

	return decoded
}

// SortedKeys returns data's keys in sorted order. Map iteration order in Go
// is intentionally randomized, so formatters that print line-by-line sort
// first to get stable, reproducible output.
func SortedKeys(data DecodedData) []string {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// MaskPlaceholder replaces every value with a fixed-length placeholder,
// deliberately not preserving the real value's length - a length-preserving
// mask would still leak how long the real secret is.
const MaskPlaceholder = "********"

// MaskValues replaces every value in data with MaskPlaceholder, for sharing
// output (screen-share, chat, CI logs) without leaking the actual secret.
func MaskValues(data DecodedData) DecodedData {
	masked := make(DecodedData, len(data))
	for k := range data {
		masked[k] = MaskPlaceholder
	}
	return masked
}

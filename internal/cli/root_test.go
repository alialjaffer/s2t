package cli

import (
	"testing"

	"github.com/alialjaffer/s2t/internal/kube"
)

func TestCompleteNamesEmptyPrefixWithoutNamespace(t *testing.T) {
	got, _ := completeNames("", kube.Conn{}, "")
	if len(got) != 0 {
		t.Fatalf("expected no completions, got %v", got)
	}
}

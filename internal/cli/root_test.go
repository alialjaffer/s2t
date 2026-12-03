package cli

import "testing"

func TestCompleteNamesEmptyPrefixWithoutNamespace(t *testing.T) {
	got, _ := completeNames("", "", "")
	if len(got) != 0 {
		t.Fatalf("expected no completions, got %v", got)
	}
}

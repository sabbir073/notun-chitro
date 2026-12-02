package ai

import "testing"

func TestSplitText(t *testing.T) {
	parts := SplitText("এক। দুই। তিন।", 6)
	if len(parts) != 3 || parts[0] != "এক।" {
		t.Fatalf("got %q", parts)
	}
	if got := SplitText("abcdefghij", 4); len(got) != 3 {
		t.Fatalf("got %q", got)
	}
}

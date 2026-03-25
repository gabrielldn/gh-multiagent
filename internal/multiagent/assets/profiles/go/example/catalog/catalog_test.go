package catalog

import "testing"

func TestSummarizeMentionsCheckpoints(t *testing.T) {
	service := Service{}

	got := service.Summarize("extension-trail", 3)
	want := "extension-trail requires 3 checkpoints"

	if got != want {
		t.Fatalf("Summarize() = %q, want %q", got, want)
	}
}

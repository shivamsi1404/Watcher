package ingest

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSplitShortTextIsOneChunk(t *testing.T) {
	got := Split("Hello.\n\nWorld.", 500, 50)
	if len(got) != 1 {
		t.Fatalf("got %d chunks, want 1: %q", len(got), got)
	}
}

func TestSplitRespectsSize(t *testing.T) {
	para := strings.Repeat("word ", 40)
	text := strings.Repeat(para+"\n\n", 10)
	max, overlap := 500, 50
	for i, c := range Split(text, max, overlap) {
		if c == "" {
			t.Errorf("chunk %d is empty", i)
		}
		if n := utf8.RuneCountInString(c); n > max+overlap+2 {
			t.Errorf("chunk %d has %d chars, too long", i, n)
		}
	}
}

func TestSplitLongParagraph(t *testing.T) {
	got := Split(strings.Repeat("abc ", 500), 500, 0)
	if len(got) < 4 {
		t.Errorf("expected a long paragraph to be split, got %d chunks", len(got))
	}
}
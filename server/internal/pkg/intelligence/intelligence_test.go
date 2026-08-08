package intelligence

import (
	"testing"
	"time"
)

func blocks() (map[string]Block, []string) {
	return map[string]Block{
		"h1": {ID: "h1", Type: "heading", PlainText: "Neural Networks"},
		"p1": {ID: "p1", Type: "paragraph", PlainText: "A neural network learns weights. It uses backpropagation."},
		"i1": {ID: "i1", Type: "image", PlainText: "[Image: page 3]"},
		"m1": {ID: "m1", Type: "paragraph", PlainText: "gradient descent optimises the loss", IsMath: true},
	}, []string{"h1", "p1", "i1", "m1"}
}

func TestExtractTermsDropsStopWordsAndDedupes(t *testing.T) {
	b, order := blocks()
	terms := ExtractTerms(b, order)

	seen := map[string]int{}
	for _, term := range terms {
		seen[term]++
		if len(term) <= 2 {
			t.Errorf("token %q shorter than 3 chars", term)
		}
		if stopWords[term] {
			t.Errorf("stop word %q survived", term)
		}
	}
	for term, n := range seen {
		if n > 1 {
			t.Errorf("term %q emitted %d times", term, n)
		}
	}

	want := []string{"neural", "networks", "network", "learns", "weights", "backpropagation"}
	for _, w := range want {
		if seen[w] == 0 {
			t.Errorf("expected term %q missing from %v", w, terms)
		}
	}
}

func TestExtractTermsStripsMarkdownAndURLs(t *testing.T) {
	b := map[string]Block{"a": {ID: "a", PlainText: "## Heading\n`inline` [link](https://example.com) $x+y$ tensor"}}
	terms := ExtractTerms(b, []string{"a"})

	for _, term := range terms {
		switch term {
		case "https", "example.com", "inline", "link":
			t.Errorf("markdown/url artefact %q leaked into terms %v", term, terms)
		}
	}

	found := false
	for _, term := range terms {
		if term == "tensor" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'tensor' in %v", terms)
	}
}

func TestEstimateReadingTimeCountsImagesAndMath(t *testing.T) {
	b, order := blocks()
	if got := EstimateReadingTime(b, order); got < 1 {
		t.Fatalf("reading time must be at least 1, got %d", got)
	}

	long := map[string]Block{"p": {ID: "p", Type: "paragraph", PlainText: repeatWords(400)}}
	plain := EstimateReadingTime(long, []string{"p"})
	if plain != 2 {
		t.Errorf("400 words at 200wpm = 2 minutes, got %d", plain)
	}

	mathBlocks := map[string]Block{"p": {ID: "p", Type: "paragraph", PlainText: repeatWords(400), IsMath: true}}
	if withMath := EstimateReadingTime(mathBlocks, []string{"p"}); withMath != 6 {
		t.Errorf("math multiplier should triple to 6, got %d", withMath)
	}
}

func TestDerivePlainTextJoinsInOrder(t *testing.T) {
	b, order := blocks()
	got := DerivePlainText(b, order)
	want := "Neural Networks\nA neural network learns weights. It uses backpropagation.\n[Image: page 3]\ngradient descent optimises the loss"
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

func TestGenerateAutoSummaryTakesFirstSentenceAfterHeading(t *testing.T) {
	b, order := blocks()
	summary := GenerateAutoSummary(b, order, time.Unix(0, 0).UTC())

	if len(summary.Sections) == 0 {
		t.Fatal("expected sections")
	}
	first := summary.Sections[0]
	if first.Heading != "Neural Networks" {
		t.Errorf("heading = %q", first.Heading)
	}
	if first.Summary != "A neural network learns weights." {
		t.Errorf("summary = %q, want first sentence only", first.Summary)
	}
	if summary.TotalWords == 0 {
		t.Error("totalWords not counted")
	}
}

func TestGenerateAutoSummaryFallsBackWhenNoFollowingParagraph(t *testing.T) {
	b := map[string]Block{"h": {ID: "h", Type: "heading", PlainText: "Lonely"}}
	summary := GenerateAutoSummary(b, []string{"h"}, time.Unix(0, 0).UTC())

	if len(summary.Sections) != 1 {
		t.Fatalf("expected 1 section, got %d", len(summary.Sections))
	}
	if summary.Sections[0].Summary != "No description" {
		t.Errorf("summary = %q, want 'No description'", summary.Sections[0].Summary)
	}
}

func repeatWords(n int) string {
	out := ""
	for i := range n {
		if i > 0 {
			out += " "
		}
		out += "word"
	}
	return out
}

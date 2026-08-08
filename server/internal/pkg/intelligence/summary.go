package intelligence

import (
	"math"
	"regexp"
	"strings"
	"time"
)

type Block struct {
	ID             string
	Type           string
	PlainText      string
	StructuredText string
	Content        string
	IsMath         bool
}

func (b Block) text() string {
	if b.PlainText != "" {
		return b.PlainText
	}
	return b.Content
}

func DerivePlainText(blocks map[string]Block, order []string) string {
	parts := make([]string, 0, len(order))
	for _, id := range order {
		if b, ok := blocks[id]; ok && b.PlainText != "" {
			parts = append(parts, b.PlainText)
		}
	}
	return strings.Join(parts, "\n")
}

const wordsPerMinute = 200

func EstimateReadingTime(blocks map[string]Block, order []string) int {
	total := 0.0
	for _, id := range order {
		b, ok := blocks[id]
		if !ok {
			continue
		}
		text := b.text()
		if strings.TrimSpace(text) == "" {
			continue
		}
		if b.Type == "image" {
			total += 0.5
			continue
		}
		words := len(strings.Fields(text))
		multiplier := 1.0
		if b.IsMath {
			multiplier = 3.0
		}
		total += (float64(words) / wordsPerMinute) * multiplier
	}
	return max(1, int(math.Ceil(total)))
}

type SectionSummary struct {
	Heading string `bson:"heading" json:"heading"`
	Summary string `bson:"summary" json:"summary"`
	BlockID string `bson:"blockId" json:"blockId"`
}

type AutoSummary struct {
	Sections    []SectionSummary `bson:"sections" json:"sections"`
	TotalWords  int              `bson:"totalWords" json:"totalWords"`
	GeneratedAt time.Time        `bson:"generatedAt" json:"generatedAt"`
}

var sentenceBoundary = regexp.MustCompile(`[.!?]\s+`)

func GenerateAutoSummary(blocks map[string]Block, order []string, now time.Time) AutoSummary {
	sections := []SectionSummary{}
	totalWords := 0

	for i, id := range order {
		b, ok := blocks[id]
		if !ok {
			continue
		}
		text := b.text()
		if strings.TrimSpace(text) != "" {
			totalWords += len(strings.Fields(text))
		} else {
			continue
		}

		summary := ""
		limit := min(i+5, len(order))
		for j := i + 1; j < limit; j++ {
			next, exists := blocks[order[j]]
			if !exists {
				continue
			}
			nextText := next.text()
			if next.Type == "heading" || next.Type == "image" || strings.TrimSpace(nextText) == "" {
				continue
			}
			first := firstSentence(nextText)
			summary = strings.TrimSpace(truncate(first, 200))
			if len(first) > 200 {
				summary += "..."
			}
			break
		}

		if summary == "" {
			summary = "No description"
		}
		sections = append(sections, SectionSummary{
			Heading: strings.TrimSpace(text),
			Summary: summary,
			BlockID: id,
		})
	}

	return AutoSummary{Sections: sections, TotalWords: totalWords, GeneratedAt: now}
}

func GeneratePlainSummary(blocks map[string]Block, order []string, maxLength int) string {
	parts := []string{}
	for _, id := range order {
		b, ok := blocks[id]
		if !ok || b.Type == "image" {
			continue
		}
		text := strings.TrimSpace(b.text())
		if text == "" {
			continue
		}
		if b.Type == "heading" {
			parts = append([]string{text}, parts...)
		} else {
			parts = append(parts, text)
		}
		if len(strings.Join(parts, " ")) > maxLength {
			break
		}
	}
	return strings.TrimSpace(truncate(strings.Join(parts, " "), maxLength))
}

func firstSentence(text string) string {
	if loc := sentenceBoundary.FindStringIndex(text); loc != nil {
		return text[:loc[0]+1]
	}
	return text
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

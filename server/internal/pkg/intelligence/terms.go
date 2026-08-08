package intelligence

import (
	"regexp"
	"strings"
)

var stopWords = map[string]bool{}

func init() {
	words := []string{
		"a", "an", "the", "and", "or", "but", "if", "in", "on", "at", "to", "for",
		"of", "with", "by", "from", "is", "it", "its", "was", "are", "were", "be",
		"been", "being", "have", "has", "had", "do", "does", "did", "will", "would",
		"could", "should", "may", "might", "shall", "can", "not", "no", "nor",
		"so", "yet", "both", "either", "neither", "than", "that", "this", "these",
		"those", "such", "as", "up", "out", "about", "into", "over", "after", "then",
		"when", "where", "which", "who", "whom", "how", "what", "there", "here",
		"also", "just", "more", "most", "some", "any", "all", "each", "every",
		"few", "i", "we", "you", "he", "she", "they", "me", "us", "him", "her", "them",
		"my", "our", "your", "his", "their", "own", "same",
		"using", "used", "use", "uses", "make", "makes", "making", "allow", "allows",
		"provide", "provides", "providing", "require", "requires", "requiring",
		"include", "includes", "including", "represent", "represents", "enable",
		"enables", "enabling", "reduce", "reduces", "reducing", "manage", "manages",
		"create", "creates", "creating", "help", "helps", "define", "defines",
		"refer", "refers", "called", "known", "based", "related", "given", "found",
		"different", "important", "common", "specific", "various", "general", "large",
		"small", "simple", "complex", "new", "old", "high", "low", "good", "great",
		"many", "much", "often", "usually", "typically", "especially", "particularly",
		"however", "therefore", "thus", "hence", "whereas", "although",
		"valuable", "critical", "essential", "vast", "rich", "manageable", "structured",
		"unstructured", "down", "others", "world", "role", "phase", "amounts", "sequence",
		"phrases", "foundation", "interpretation", "monitor", "concepts", "explanation",
		"expressions", "data-driven",
	}
	for _, w := range words {
		stopWords[w] = true
	}
}

var stripPatterns = []*regexp.Regexp{
	regexp.MustCompile("(?s)```.*?```"),
	regexp.MustCompile("`[^`]+`"),
	regexp.MustCompile(`(?s)\$\$.*?\$\$`),
	regexp.MustCompile(`\$[^$]+\$`),
	regexp.MustCompile(`!\[.*?\]\(.*?\)`),
	regexp.MustCompile(`\[.*?\]\(.*?\)`),
	regexp.MustCompile(`(?m)^\|.*\|$`),
	regexp.MustCompile(`(?m)^#+\s*`),
	regexp.MustCompile(`(?m)^[-*]\s+`),
	regexp.MustCompile(`(?m)^\d+\.\s+`),
	regexp.MustCompile(`[*_~` + "`" + `>#|\\]`),
	regexp.MustCompile(`\[(Image:.*?)\]`),
	regexp.MustCompile(`\[Embedded Image\]`),
	regexp.MustCompile(`https?://\S+`),
	regexp.MustCompile(`[^a-zA-Z0-9\s'-]`),
}

var hasLetter = regexp.MustCompile(`[a-z]`)

func tokenise(raw string) []string {
	text := raw
	for _, p := range stripPatterns {
		text = p.ReplaceAllString(text, " ")
	}

	out := []string{}
	for _, token := range strings.Fields(strings.ToLower(text)) {
		token = strings.Trim(token, "'-")
		if len(token) <= 2 || stopWords[token] || !hasLetter.MatchString(token) {
			continue
		}
		out = append(out, token)
	}
	return out
}

func ExtractTerms(blocks map[string]Block, order []string) []string {
	seen := map[string]bool{}
	terms := []string{}

	for _, id := range order {
		b, ok := blocks[id]
		if !ok {
			continue
		}

		raw := b.PlainText
		if raw == "" {
			raw = b.StructuredText
		}
		if raw == "" {
			raw = b.Content
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}

		for _, term := range tokenise(raw) {
			if !seen[term] {
				seen[term] = true
				terms = append(terms, term)
			}
		}
	}
	return terms
}

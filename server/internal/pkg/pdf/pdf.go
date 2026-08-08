package pdf

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Block struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Content    any            `json:"content"`
	Data       string         `json:"data,omitempty"`
	MimeType   string         `json:"mimeType,omitempty"`
	FontSize   float64        `json:"fontSize,omitempty"`
	Props      map[string]any `json:"props,omitempty"`
	PageNumber int            `json:"pageNumber,omitempty"`
}

func (b Block) Text() string {
	switch v := b.Content.(type) {
	case string:
		return v
	case []any:
		rows := make([]string, 0, len(v))
		for _, row := range v {
			cells, ok := row.([]any)
			if !ok {
				continue
			}
			parts := make([]string, 0, len(cells))
			for _, cell := range cells {
				parts = append(parts, fmt.Sprint(cell))
			}
			rows = append(rows, strings.Join(parts, " | "))
		}
		return strings.Join(rows, "\n")
	}
	return ""
}

func (b Block) IsMath() bool {
	v, ok := b.Props["isMath"].(bool)
	return ok && v
}

func (b Block) Level() int {
	switch v := b.Props["level"].(type) {
	case float64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return 1
}

type Extractor struct {
	python      string
	script      string
	pagesPerRun int
	timeout     time.Duration
}

func NewExtractor(python, script string, pagesPerRun int) *Extractor {
	if pagesPerRun <= 0 {
		pagesPerRun = 20
	}
	return &Extractor{python: python, script: script, pagesPerRun: pagesPerRun, timeout: 2 * time.Minute}
}

func (e *Extractor) Available() bool {
	if _, err := os.Stat(e.script); err != nil {
		return false
	}
	_, err := exec.LookPath(e.python)
	return err == nil
}

func (e *Extractor) Extract(ctx context.Context, data []byte, startPage, endPage int) ([]Block, error) {
	tmp, err := os.CreateTemp("", "studysprout-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("pdf temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("pdf write: %w", err)
	}
	tmp.Close()

	blocks := []Block{}
	for chunkStart := startPage; chunkStart <= endPage; chunkStart += e.pagesPerRun {
		chunkEnd := min(chunkStart+e.pagesPerRun-1, endPage)

		chunk, err := e.run(ctx, tmp.Name(), chunkStart, chunkEnd)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, chunk...)
	}
	return blocks, nil
}

func (e *Extractor) run(ctx context.Context, path string, start, end int) ([]Block, error) {
	runCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, e.python, e.script, path, strconv.Itoa(start), strconv.Itoa(end))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdf extractor pages %d-%d: %w: %s", start, end, err, truncate(stderr.String(), 300))
	}

	output := strings.TrimSpace(stdout.String())
	if output == "" {
		return nil, fmt.Errorf("pdf extractor returned empty output for pages %d-%d", start, end)
	}

	var failure struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(output), &failure) == nil && failure.Error != "" {
		return nil, fmt.Errorf("%s (pages %d-%d)", failure.Error, start, end)
	}

	var blocks []Block
	if err := json.Unmarshal([]byte(output), &blocks); err != nil {
		return nil, fmt.Errorf("pdf extractor decode pages %d-%d: %w", start, end, err)
	}
	return blocks, nil
}

func Fingerprint(data []byte) string {
	sample := data
	if len(sample) > 10000 {
		sample = sample[:10000]
	}
	h := sha256.New()
	h.Write(sample)
	h.Write([]byte(strconv.Itoa(len(data))))
	return hex.EncodeToString(h.Sum(nil))
}

var (
	pageCountRx = regexp.MustCompile(`/Type\s*/Page[^s]`)
	pagesRx     = regexp.MustCompile(`/Count\s+(\d+)`)
)

func CountPages(data []byte) int {
	if matches := pagesRx.FindAllSubmatch(data, -1); len(matches) > 0 {
		highest := 0
		for _, m := range matches {
			if n, err := strconv.Atoi(string(m[1])); err == nil && n > highest {
				highest = n
			}
		}
		if highest > 0 {
			return highest
		}
	}
	return len(pageCountRx.FindAll(data, -1))
}

type TypeResult struct {
	Type       string `json:"type"`
	Confidence string `json:"confidence"`
	Reason     string `json:"reason"`
}

var (
	abstractRx    = regexp.MustCompile(`(?i)\babstract\b`)
	methodologyRx = regexp.MustCompile(`(?i)\b(methodology|methods|materials and methods|experimental)\b`)
	conclusionRx  = regexp.MustCompile(`(?i)\b(conclusion|conclusions|summary)\b`)
	chapterRx     = regexp.MustCompile(`(?i)\bchapter\s+\d+\b`)
)

func DetectType(totalPages int, fullText string, avgCharsPerPage float64) TypeResult {
	if avgCharsPerPage < 400 && totalPages < 200 {
		return TypeResult{"slides", "high", "Low character density suggests slide deck"}
	}

	score := 0
	for _, rx := range []*regexp.Regexp{abstractRx, methodologyRx, conclusionRx} {
		if rx.MatchString(fullText) {
			score++
		}
	}
	if score >= 2 && totalPages < 50 {
		confidence := "medium"
		if score == 3 {
			confidence = "high"
		}
		return TypeResult{"research", confidence, "Abstract/methodology/conclusion structure detected"}
	}

	if totalPages > 50 && chapterRx.MatchString(fullText) {
		return TypeResult{"book", "high", "Multi-chapter structure with many pages"}
	}

	return TypeResult{"notes", "low", "No distinctive structure detected, treating as notes"}
}

type Chunk struct {
	Title  string
	Blocks []Block
}

func SplitIntoTopicChunks(blocks []Block, maxBlocksPerChunk int) []Chunk {
	if maxBlocksPerChunk <= 0 {
		maxBlocksPerChunk = 40
	}

	chunks := []Chunk{}
	current := Chunk{Title: "Untitled Section"}

	flush := func() {
		if len(current.Blocks) > 0 {
			chunks = append(chunks, current)
		}
	}

	for _, block := range blocks {
		isHeading := block.Type == "heading" && block.Level() <= 2
		if isHeading && len(current.Blocks) > 0 {
			flush()
			current = Chunk{Title: firstLine(block.Text())}
		} else if isHeading {
			current.Title = firstLine(block.Text())
		}

		current.Blocks = append(current.Blocks, block)

		if len(current.Blocks) >= maxBlocksPerChunk {
			flush()
			current = Chunk{Title: current.Title + " (cont.)"}
		}
	}
	flush()

	if len(chunks) == 0 && len(blocks) > 0 {
		return []Chunk{{Title: "Untitled Section", Blocks: blocks}}
	}
	return chunks
}

func BuildMarkdown(block Block) string {
	switch block.Type {
	case "image":
		mime := block.MimeType
		if mime == "" {
			mime = "image/png"
		}
		return "data:" + mime + ";base64," + block.Data
	case "table":
		return block.Text()
	case "heading":
		return strings.Repeat("#", block.Level()) + " " + block.Text()
	case "bulletListItem":
		return "* " + block.Text()
	}
	if block.IsMath() {
		return "$$" + block.Text() + "$$"
	}
	return block.Text()
}

func ScriptPath(root, script string) string {
	if filepath.IsAbs(script) {
		return script
	}
	return filepath.Join(root, script)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.IndexByte(s, '\n'); idx != -1 {
		s = s[:idx]
	}
	if s == "" {
		return "Untitled Section"
	}
	if len(s) > 120 {
		return s[:120]
	}
	return s
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n]
}

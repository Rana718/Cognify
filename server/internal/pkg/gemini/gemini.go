package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const baseURL = "https://generativelanguage.googleapis.com/v1beta"

type Client struct {
	apiKey string
	model  string
	http   *http.Client
	log    *slog.Logger
}

func New(apiKey, model string, log *slog.Logger) *Client {
	return &Client{
		apiKey: apiKey,
		model:  model,
		http:   &http.Client{Timeout: 60 * time.Second},
		log:    log,
	}
}

type Part struct {
	Text string `json:"text"`
}

type Content struct {
	Role  string `json:"role,omitempty"`
	Parts []Part `json:"parts"`
}

type Schema struct {
	Type       string             `json:"type"`
	Enum       []string           `json:"enum,omitempty"`
	Format     string             `json:"format,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
	Required   []string           `json:"required,omitempty"`
}

type GenerationConfig struct {
	ResponseMimeType string  `json:"responseMimeType,omitempty"`
	ResponseSchema   *Schema `json:"responseSchema,omitempty"`
	MaxOutputTokens  int     `json:"maxOutputTokens,omitempty"`
}

type Request struct {
	SystemInstruction *Content          `json:"systemInstruction,omitempty"`
	Contents          []Content         `json:"contents"`
	GenerationConfig  *GenerationConfig `json:"generationConfig,omitempty"`
}

type response struct {
	Candidates []struct {
		Content Content `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

func (c *Client) GenerateJSON(ctx context.Context, system, user string, schema *Schema, maxTokens int) ([]byte, error) {
	req := Request{
		Contents: []Content{{Role: "user", Parts: []Part{{Text: user}}}},
		GenerationConfig: &GenerationConfig{
			ResponseMimeType: "application/json",
			ResponseSchema:   schema,
			MaxOutputTokens:  maxTokens,
		},
	}
	if strings.TrimSpace(system) != "" {
		req.SystemInstruction = &Content{Parts: []Part{{Text: system}}}
	}
	return c.generate(ctx, req)
}

func (c *Client) GenerateText(ctx context.Context, prompt string, maxTokens int) (string, error) {
	req := Request{
		Contents: []Content{{Role: "user", Parts: []Part{{Text: prompt}}}},
		GenerationConfig: &GenerationConfig{
			MaxOutputTokens: maxTokens,
		},
	}
	raw, err := c.generate(ctx, req)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (c *Client) generate(ctx context.Context, req Request) ([]byte, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("gemini encode: %w", err)
	}

	endpoint := fmt.Sprintf("%s/models/%s:generateContent?key=%s", baseURL, c.model, c.apiKey)

	var lastErr error
	for attempt := range 3 {
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := c.http.Do(httpReq)
		if err != nil {
			lastErr = err
			sleep := time.Duration(attempt+1) * 500 * time.Millisecond
			if !sleepWithContext(ctx, sleep) {
				return nil, err
			}
			continue
		}

		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			return nil, readErr
		}

		if resp.StatusCode == http.StatusServiceUnavailable && attempt < 2 {
			lastErr = errors.New("gemini overloaded")
			if !sleepWithContext(ctx, time.Duration(attempt+1)*500*time.Millisecond) {
				return nil, ctx.Err()
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("gemini http %d: %s", resp.StatusCode, truncate(string(raw), 300))
			return nil, lastErr
		}

		var decoded response
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return nil, fmt.Errorf("gemini decode: %w", err)
		}
		if decoded.Error != nil {
			return nil, fmt.Errorf("gemini %s: %s", decoded.Error.Status, decoded.Error.Message)
		}
		if len(decoded.Candidates) == 0 || len(decoded.Candidates[0].Content.Parts) == 0 {
			return nil, errors.New("gemini returned no candidates")
		}

		return []byte(strings.TrimSpace(decoded.Candidates[0].Content.Parts[0].Text)), nil
	}
	return nil, lastErr
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

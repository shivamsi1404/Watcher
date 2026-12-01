package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	geminiModel = "gemini-embedding-001"
	geminiURL   = "https://generativelanguage.googleapis.com/v1beta/models/" + geminiModel + ":batchEmbedContents"
	maxBatch    = 50 // Gemini's batchEmbedContents endpoint allows up to 50 texts per request.
)

type Gemini struct {
	apiKey string
	dim    int
	http   *http.Client
}

// NewGemini returns an embedder. dim is the output size (e.g. 768).
func NewGemini(apiKey string, dim int) *Gemini {
	return &Gemini{apiKey: apiKey, dim: dim, http: &http.Client{Timeout: 60 * time.Second}}
}

func (g *Gemini) Model() string { return geminiModel }
func (g *Gemini) Dim() int      { return g.dim }

// Request/response shapes for batchEmbedContents.
type part struct {
	Text string `json:"text"`
}
type content struct {
	Parts []part `json:"parts"`
}
type embedRequest struct {
	Model                string  `json:"model"`
	Content              content `json:"content"`
	TaskType             string  `json:"taskType"`
	OutputDimensionality int     `json:"outputDimensionality,omitempty"`
}
type batchRequest struct {
	Requests []embedRequest `json:"requests"`
}
type batchResponse struct {
	Embeddings []struct {
		Values []float32 `json:"values"`
	} `json:"embeddings"`
}

func (g *Gemini) Embed(ctx context.Context, texts []string, kind Kind) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for start := 0; start < len(texts); start += maxBatch {
		end := min(start+maxBatch, len(texts))
		vecs, err := g.embedBatch(ctx, texts[start:end], kind)
		if err != nil {
			return nil, err
		}
		out = append(out, vecs...)
	}
	return out, nil
}

func (g *Gemini) embedBatch(ctx context.Context, texts []string, kind Kind) ([][]float32, error) {

	// Build the request body.
	reqs := make([]embedRequest, len(texts))
	for i, t := range texts {
		reqs[i] = embedRequest{
			Model:                "models/" + geminiModel,
			Content:              content{Parts: []part{{Text: t}}},
			TaskType:             string(kind),
			OutputDimensionality: g.dim,
		}
	}

	// Marshal the request body to JSON.
	body, err := json.Marshal(batchRequest{Requests: reqs})
	if err != nil {
		return nil, err
	}

	// Send the request with retry logic.
	var respBody []byte
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, geminiURL, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-goog-api-key", g.apiKey)

		resp, err := g.http.Do(req)
		if err != nil {
			return nil, err
		}
		respBody, err = io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusOK {
			break
		}
		if (resp.StatusCode == 429 || resp.StatusCode >= 500) && attempt < 3 {
			select {
			case <-time.After(time.Duration(1<<attempt) * time.Second):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return nil, fmt.Errorf("gemini embed: status %d: %s", resp.StatusCode, respBody)
	}

	// Parse the response body.
	var parsed batchResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("gemini embed: bad response: %w", err)
	}
	if len(parsed.Embeddings) != len(texts) {
		return nil, fmt.Errorf("gemini embed: got %d embeddings for %d texts", len(parsed.Embeddings), len(texts))
	}
	out := make([][]float32, len(texts))
	for i, e := range parsed.Embeddings {
		if len(e.Values) != g.dim {
			return nil, fmt.Errorf("gemini embed: got dim %d, asked for %d", len(e.Values), g.dim)
		}
		out[i] = e.Values
	}
	return out, nil
}

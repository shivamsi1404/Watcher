// Package embed turns text into vectors.
package embed

import "context"

// Kind says what an embedding will be used for. Gemini produces better
// retrieval results when documents and queries are embedded differently.
type Kind string

const (
	Document Kind = "RETRIEVAL_DOCUMENT" // the text you want to search over
	Query    Kind = "RETRIEVAL_QUERY"    // the text you want to search with
)

// Embedder converts texts to vectors. Results are in the same order as texts.
type Embedder interface {
	Embed(ctx context.Context, texts []string, kind Kind) ([][]float32, error)
	Model() string // store this next to your data
	Dim() int      // vector size; must match everywhere
}
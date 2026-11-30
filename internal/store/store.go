// Package store holds embedded chunks and searches them.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/shivamsi1404/Watcher/internal/vec"
)

type Item struct {
	File    string    `json:"file"`
	Index   int       `json:"index"`
	Content string    `json:"content"`
	Hash    string    `json:"hash"`
	Vector  []float32 `json:"vector"`
}

type Result struct {
	Item  Item
	Score float32 // cosine similarity, higher is better
}

type Store interface {
	Add(ctx context.Context, items []Item) error
	Search(ctx context.Context, query []float32, k int) ([]Result, error)
}

// Memory is the brute-force store: it scores every item on every search.
type Memory struct {
	Model string `json:"model"`
	Dim   int    `json:"dim"`
	Items []Item `json:"items"`
}

var _ Store = (*Memory)(nil) // compile-time check that Memory satisfies Store

func NewMemory(model string, dim int) *Memory {
	return &Memory{Model: model, Dim: dim}
}

func (m *Memory) Add(ctx context.Context, items []Item) error {
	for _, it := range items {
		if len(it.Vector) != m.Dim {
			return fmt.Errorf("store: item %s#%d has dim %d, store expects %d", it.File, it.Index, len(it.Vector), m.Dim)
		}
	}
	m.Items = append(m.Items, items...)
	return nil
}

func (m *Memory) Search(ctx context.Context, query []float32, k int) ([]Result, error) {
	if len(query) != m.Dim {
		return nil, fmt.Errorf("store: query has dim %d, store expects %d", len(query), m.Dim)
	}
	results := make([]Result, len(m.Items))
	for i, it := range m.Items {
		results[i] = Result{Item: it, Score: vec.Cosine(query, it.Vector)}
	}
	sort.Slice(results, func(a, b int) bool { return results[a].Score > results[b].Score })
	if k < len(results) {
		results = results[:k]
	}
	return results, nil
}

func (m *Memory) Save(path string) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func Load(path string) (*Memory, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Memory
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &m, nil
}
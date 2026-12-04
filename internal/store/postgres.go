package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

// Postgres is the database-backed Store. Similarity search runs inside
// Postgres using pgvector's cosine distance operator.
type Postgres struct {
	pool  *pgxpool.Pool
	model string
	dim   int
}

var _ Store = (*Postgres)(nil)

func NewPostgres(ctx context.Context, url, model string, dim int) (*Postgres, error) {
	// 1. One plain connection to enable the extension. This must happen
	//    before RegisterTypes, which looks up the vector type in the database.
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	_, err = conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector")
	conn.Close(ctx)
	if err != nil {
		return nil, fmt.Errorf("create extension: %w", err)
	}

	// 2. A pool whose connections all know how to send and receive vectors.
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		return pgxvec.RegisterTypes(ctx, c)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// 3. The table. The size in vector(N) cannot be a $1 parameter, so it is
	//    formatted in; it is an int from our own code, never user input.
	ddl := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS chunks (
		id           bigserial PRIMARY KEY,
		file         text NOT NULL,
		chunk_index  int  NOT NULL,
		content      text NOT NULL,
		content_hash text NOT NULL,
		model        text NOT NULL,
		embedding    vector(%d) NOT NULL,
		UNIQUE (file, chunk_index)
	)`, dim)
	if _, err := pool.Exec(ctx, ddl); err != nil {
		pool.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}
	return &Postgres{pool: pool, model: model, dim: dim}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

// Add upserts items: re-running ingest updates rows instead of duplicating
// them. (Day 5 adds hash-based skipping and deletion of stale chunks.)
func (p *Postgres) Add(ctx context.Context, items []Item) error {
	batch := &pgx.Batch{}
	for _, it := range items {
		if len(it.Vector) != p.dim {
			return fmt.Errorf("store: item %s#%d has dim %d, table expects %d", it.File, it.Index, len(it.Vector), p.dim)
		}
		batch.Queue(`INSERT INTO chunks (file, chunk_index, content, content_hash, model, embedding)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (file, chunk_index) DO UPDATE SET
				content = EXCLUDED.content,
				content_hash = EXCLUDED.content_hash,
				model = EXCLUDED.model,
				embedding = EXCLUDED.embedding`,
			it.File, it.Index, it.Content, it.Hash, p.model, pgvector.NewVector(it.Vector))
	}
	br := p.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range items {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

// Search sorts by cosine DISTANCE (<=>, smaller is closer) and reports
// similarity as 1 - distance so scores match the in-memory store.
func (p *Postgres) Search(ctx context.Context, query []float32, k int) ([]Result, error) {
	if len(query) != p.dim {
		return nil, fmt.Errorf("store: query has dim %d, table expects %d", len(query), p.dim)
	}
	rows, err := p.pool.Query(ctx, `
		SELECT file, chunk_index, content, content_hash, 1 - (embedding <=> $1) AS score
		FROM chunks
		WHERE model = $2
		ORDER BY embedding <=> $1
		LIMIT $3`,
		pgvector.NewVector(query), p.model, k)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Result
	for rows.Next() {
		var it Item
		var score float64
		if err := rows.Scan(&it.File, &it.Index, &it.Content, &it.Hash, &score); err != nil {
			return nil, err
		}
		results = append(results, Result{Item: it, Score: float32(score)})
	}
	return results, rows.Err()
}
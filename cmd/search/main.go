package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/shivamsi1404/Watcher/internal/embed"
	"github.com/shivamsi1404/Watcher/internal/ingest"
	"github.com/shivamsi1404/Watcher/internal/store"
)

const dim = 768 // keep identical everywhere

// Local dev default; override with the DATABASE_URL environment variable.
const defaultDB = "postgres://postgres:postgres@localhost:5433/notes?sslmode=disable"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "ingest":
		runIngest(os.Args[2:])
	case "ask":
		runAsk(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  search ingest [-store memory|postgres] [-notes notes] [-index index.json] [-max 500] [-overlap 50]
  search ask [-store memory|postgres] [-index index.json] [-k 5] "your question"`)
	os.Exit(2)
}

func newEmbedder() embed.Embedder {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		log.Fatal("GEMINI_API_KEY is not set")
	}
	return embed.NewGemini(key, dim)
}

func openPostgres(ctx context.Context, e embed.Embedder) *store.Postgres {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = defaultDB
	}
	pg, err := store.NewPostgres(ctx, url, e.Model(), e.Dim())
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	return pg
}

func runIngest(args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	kind := fs.String("store", "memory", "memory or postgres")
	notes := fs.String("notes", "notes", "folder with .md files")
	index := fs.String("index", "index.json", "index file (memory store only)")
	maxChars := fs.Int("max", 500, "target chunk size in characters")
	overlap := fs.Int("overlap", 50, "overlap between chunks in characters")
	fs.Parse(args)

	chunks, err := ingest.LoadDir(*notes, ingest.Options{
		MaxChars: *maxChars,
		Overlap:  *overlap,
		Skip:     map[string]bool{"me.md": true}, // never send personal files to the API
	})
	if err != nil {
		log.Fatal(err)
	}
	if len(chunks) == 0 {
		log.Fatal("no chunks found; check the -notes folder")
	}
	fmt.Printf("%d chunks from %s, embedding...\n", len(chunks), *notes)

	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	ctx := context.Background()
	e := newEmbedder()
	vecs, err := e.Embed(ctx, texts, embed.Document)
	if err != nil {
		log.Fatal(err)
	}

	items := make([]store.Item, len(chunks))
	for i, c := range chunks {
		items[i] = store.Item{File: c.File, Index: c.Index, Content: c.Content, Hash: c.Hash, Vector: vecs[i]}
	}

	switch *kind {
	case "memory":
		mem := store.NewMemory(e.Model(), e.Dim())
		if err := mem.Add(ctx, items); err != nil {
			log.Fatal(err)
		}
		if err := mem.Save(*index); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("saved %d items to %s\n", len(items), *index)
	case "postgres":
		pg := openPostgres(ctx, e)
		defer pg.Close()
		if err := pg.Add(ctx, items); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("stored %d items in postgres\n", len(items))
	default:
		log.Fatalf("unknown -store %q (use memory or postgres)", *kind)
	}
}

func runAsk(args []string) {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	kind := fs.String("store", "memory", "memory or postgres")
	index := fs.String("index", "index.json", "index file (memory store only)")
	k := fs.Int("k", 5, "number of results")
	fs.Parse(args)

	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		usage()
	}

	ctx := context.Background()
	e := newEmbedder()

	var s store.Store
	switch *kind {
	case "memory":
		mem, err := store.Load(*index)
		if err != nil {
			log.Fatalf("could not load index (run ingest first): %v", err)
		}
		if mem.Model != e.Model() || mem.Dim != e.Dim() {
			log.Fatalf("index was built with %s/%d, but the embedder is %s/%d; re-run ingest",
				mem.Model, mem.Dim, e.Model(), e.Dim())
		}
		s = mem
	case "postgres":
		pg := openPostgres(ctx, e)
		defer pg.Close()
		s = pg
	default:
		log.Fatalf("unknown -store %q (use memory or postgres)", *kind)
	}

	qv, err := e.Embed(ctx, []string{query}, embed.Query)
	if err != nil {
		log.Fatal(err)
	}
	results, err := s.Search(ctx, qv[0], *k)
	if err != nil {
		log.Fatal(err)
	}
	for i, r := range results {
		fmt.Printf("%d. %.3f  %s (chunk %d)\n   %s\n\n", i+1, r.Score, r.Item.File, r.Item.Index, snippet(r.Item.Content, 200))
	}
}

func snippet(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}
// Package ingest reads markdown files and splits them into chunks.
package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type Chunk struct {
	File    string // path relative to the notes folder
	Index   int    // position of the chunk within the file
	Content string
	Hash    string // sha256 of Content (used for skipping unchanged chunks on Day 5)
}

type Options struct {
	MaxChars int             // target chunk size
	Overlap  int             // characters repeated from the previous chunk
	Skip     map[string]bool // file names to never ingest
}

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// LoadDir walks dir, reads every .md file and returns all chunks.
func LoadDir(dir string, opt Options) ([]Chunk, error) {

	// Walk the directory tree rooted at dir, collecting chunks from each markdown file.
	var chunks []Chunk
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip hidden directories, except the root dir itself.
		if d.IsDir() {
			if path != dir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip non-markdown files and files explicitly skipped in the options.
		if filepath.Ext(path) != ".md" || opt.Skip[d.Name()] {
			return nil
		}

		// Read the file and split it into chunks.
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		// Compute the path relative to the root directory, so that the chunk's File field is not an absolute path.
		rel, _ := filepath.Rel(dir, path)
		for i, text := range Split(string(data), opt.MaxChars, opt.Overlap) {
			chunks = append(chunks, Chunk{File: rel, Index: i, Content: text, Hash: Hash(text)})
		}
		return nil
	})

	// Return the collected chunks and any error encountered during the walk.
	return chunks, err
}

// Split cuts text into chunks of about maxChars characters. It works on
// paragraphs (blank-line separated), merges small ones, and starts each new
// chunk with the last `overlap` characters of the previous one.
func Split(text string, maxChars, overlap int) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")

	var paras []string
	for _, p := range strings.Split(text, "\n\n") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		paras = append(paras, splitLong(p, maxChars)...)
	}

	var chunks []string
	var cur string
	for _, p := range paras {
		if cur == "" {
			cur = p
			continue
		}
		if utf8.RuneCountInString(cur)+2+utf8.RuneCountInString(p) <= maxChars {
			cur += "\n\n" + p
			continue
		}
		chunks = append(chunks, cur)
		if t := tail(cur, overlap); t != "" {
			cur = t + "\n\n" + p
		} else {
			cur = p
		}
	}
	if cur != "" {
		chunks = append(chunks, cur)
	}
	return chunks
}

// splitLong breaks one oversized paragraph at spaces.
func splitLong(p string, max int) []string {
	r := []rune(p)
	if len(r) <= max {
		return []string{p}
	}
	var parts []string
	for len(r) > max {
		cut := max
		for i := max; i > max/2; i-- {
			if r[i] == ' ' || r[i] == '\n' {
				cut = i
				break
			}
		}
		parts = append(parts, strings.TrimSpace(string(r[:cut])))
		r = []rune(strings.TrimSpace(string(r[cut:])))
	}
	if len(r) > 0 {
		parts = append(parts, string(r))
	}
	return parts
}

// tail returns roughly the last n characters of s, starting at a word
// boundary. Chunks shorter than n give no overlap.
func tail(s string, n int) string {
	r := []rune(s)
	if n <= 0 || len(r) <= n {
		return ""
	}
	r = r[len(r)-n:]
	for i, c := range r {
		if c == ' ' || c == '\n' {
			r = r[i+1:]
			break
		}
	}
	return string(r)
}


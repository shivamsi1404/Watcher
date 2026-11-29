package ingest 

imporrt (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// chunk represents a piece of a file that has been split for processing.

type chunk struct {
	File string       // the file this chunk came from
	Index int		  // the index of this chunk in the file
	Content string    // the content of this chunk
	Hash string       // the hash of this chunk
}

// Options represents the configuration for chunking files during ingestion.

type Options struct {
	Maxchar int 			// maximum number of characters per chunk
	Overlap int 			// number of characters to overlap between chunks
	Skip map[string]bool    // keys are file paths, values are whether to skip that file
}

// Hash computes a SHA-256 hash of the given string and returns it as a hexadecimal string.

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))  
	return hex.EncodeToString(sum[:])
}



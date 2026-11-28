package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"github.com/shivamsi1404/Watcher/internal/embed"
	"github.com/shivamsi1404/Watcher/internal/vec"
)

func main() {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		log.Fatal("GEMINI_API_KEY is not set")
	}

	var e embed.Embedder = embed.NewGemini(key, 768)

	sentences := []string{
		"How do I reset my password?",    // 0: same topic as 1
		"I forgot my login credentials.", // 1
		"The cat slept on the warm sofa.", // 2: unrelated
		"Bananas are rich in potassium.", // 3: unrelated
	}

	vecs, err := e.Embed(context.Background(), sentences, embed.Document)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("model=%s requested dim=%d actual len=%d\n\n", e.Model(), e.Dim(), len(vecs[0]))

	for i := 0; i < len(vecs); i++ {
		for j := i + 1; j < len(vecs); j++ {
			fmt.Printf("%d vs %d: %.3f\n", i, j, vec.Cosine(vecs[i], vecs[j]))
		}
	}
}
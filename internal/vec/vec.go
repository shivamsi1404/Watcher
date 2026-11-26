// Package vec holds pure vector math helpers with no I/O.
package vec

import "math"

// Cosine returns the cosine similarity of a and b, in the range [-1, 1].
// It returns 0 if either vector has zero length (the angle is undefined).
// It panics if the lengths differ: that means vectors from different
// models or dimensions are being compared, which is a programming bug.
// vector a and b must be of the same length. The cosine similarity is defined as:
// cos(a, b) = (a . b) / (||a|| * ||b||)
// where (a . b) is the dot product of a and b, and ||a|| is the Euclidean norm of a.

func Cosine(a, b []float32) float32 {
	if len(a) != len(b) {
		panic("vec.Cosine: dimension mismatch")
	}

	var dot, normA, normB float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return float32(dot / (math.Sqrt(normA) * math.Sqrt(normB)))
}
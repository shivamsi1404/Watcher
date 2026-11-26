package vec

import (
	"math"
	"testing"
)

func approx(got, want float32) bool {
	return math.Abs(float64(got-want)) < 1e-6
}

func TestCosine(t *testing.T) {
	tests := []struct {
		name string
		a, b []float32
		want float32
	}{
		{"identical", []float32{1, 0}, []float32{1, 0}, 1},
		{"orthogonal", []float32{1, 0}, []float32{0, 1}, 0},
		{"opposite", []float32{1, 0}, []float32{-1, 0}, -1},
		{"same direction, different length", []float32{1, 2, 3}, []float32{2, 4, 6}, 1},
		{"45 degrees", []float32{1, 0}, []float32{1, 1}, float32(math.Sqrt2 / 2)},
		{"zero vector", []float32{0, 0}, []float32{1, 1}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Cosine(tt.a, tt.b); !approx(got, tt.want) {
				t.Errorf("Cosine(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestCosineSymmetric(t *testing.T) {
	a := []float32{0.3, -1.2, 4}
	b := []float32{2, 0.5, -0.7}
	if !approx(Cosine(a, b), Cosine(b, a)) {
		t.Error("Cosine should be symmetric")
	}
}

func TestCosineMismatchPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic on mismatched dimensions")
		}
	}()
	Cosine([]float32{1, 2}, []float32{1, 2, 3})
}
package retriever

import (
	"context"
	"testing"
)

func TestRetrieverQuery(t *testing.T) {
	r := New()
	ctx := context.Background()

	results, err := r.Query(ctx, "年假政策", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least 1 result")
	}
	if len(results) > 3 {
		t.Fatalf("expected at most 3 results, got %d", len(results))
	}

	// Results should contain relevant content
	if results[0] == "" {
		t.Fatal("result content should not be empty")
	}
}

func TestCosineSimilarity(t *testing.T) {
	a := []float64{1, 0, 0}
	b := []float64{0, 1, 0}
	sim := cosineSimilarity(a, b)
	if sim != 0 {
		t.Fatalf("expected 0 similarity for orthogonal vectors, got %f", sim)
	}

	c := []float64{1, 0, 0}
	sim = cosineSimilarity(a, c)
	if sim != 1 {
		t.Fatalf("expected 1 similarity for identical vectors, got %f", sim)
	}
}

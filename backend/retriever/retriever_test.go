package retriever

import (
	"context"
	"testing"
)

func TestRetrieverQuery(t *testing.T) {
	// Path relative to backend/retriever/ (the test's working directory)
	r, err := New("../../docs/knowledge-base.json")
	if err != nil {
		t.Fatalf("failed to create retriever: %v", err)
	}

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

func TestTagsToVector(t *testing.T) {
	vec := tagsToVector([]string{"年假", "休假"})
	if vec[0] != 1.0 {
		t.Fatalf("expected dimension 0 to be 1 for annual-leave tags, got %f", vec[0])
	}
	if vec[1] != 0 {
		t.Fatalf("expected dimension 1 to be 0, got %f", vec[1])
	}
}

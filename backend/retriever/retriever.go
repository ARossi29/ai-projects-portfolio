package retriever

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
)

type Document struct {
	ID      string
	Content string
	Vector  []float64
}

// KnowledgeEntry is the JSON file format (one document per entry).
type KnowledgeEntry struct {
	ID      string   `json:"id"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type Retriever struct {
	documents []Document
}

// New creates a Retriever by loading the knowledge base from a JSON file.
func New(jsonPath string) (*Retriever, error) {
	r := &Retriever{}
	if err := r.LoadFromFile(jsonPath); err != nil {
		return nil, fmt.Errorf("load knowledge base: %w", err)
	}
	return r, nil
}

func (r *Retriever) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	var entries []KnowledgeEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}

	r.documents = make([]Document, 0, len(entries))
	for _, e := range entries {
		r.documents = append(r.documents, Document{
			ID:      e.ID,
			Content: e.Content,
			Vector:  tagsToVector(e.Tags),
		})
	}

	if len(r.documents) == 0 {
		return fmt.Errorf("knowledge base is empty")
	}
	return nil
}

func (r *Retriever) Query(ctx context.Context, question string, topK int) ([]string, error) {
	queryVec := mockEmbed(question)

	var scored []struct {
		doc   Document
		score float64
	}
	for _, doc := range r.documents {
		sim := cosineSimilarity(queryVec, doc.Vector)
		scored = append(scored, struct {
			doc   Document
			score float64
		}{doc, sim})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if topK > len(scored) {
		topK = len(scored)
	}

	results := make([]string, 0, topK)
	for i := 0; i < topK; i++ {
		results = append(results, scored[i].doc.Content)
	}
	return results, nil
}

// ---------- vector helpers ----------

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// tagsToVector converts a list of tags into an 8-dimension mock vector.
// Each known tag dimension is set to 1; unknown tags default to dimension 7.
func tagsToVector(tags []string) []float64 {
	vec := make([]float64, 8)
	tagDim := map[string]int{
		"年假": 0, "休假": 0, "请假": 0,
		"薪资": 1, "工资": 1, "薪酬": 1,
		"入职": 2, "招聘": 2, "面试": 2,
		"社保": 3, "公积金": 3,
		"报销": 4, "发票": 4, "差旅": 4,
		"加班": 5, "调休": 5,
		"培训": 6, "学习": 6, "发展": 6,
		"绩效": 7, "考核": 7, "评估": 7,
	}
	for _, tag := range tags {
		if dim, ok := tagDim[tag]; ok {
			vec[dim] = 1.0
		}
	}
	return vec
}

// mockEmbed generates a mock query vector by scanning the question for keywords.
func mockEmbed(text string) []float64 {
	vec := make([]float64, 8)
	keywords := map[string]int{
		"年假": 0, "请假": 0, "休假": 0,
		"薪资": 1, "工资": 1, "薪酬": 1,
		"入职": 2, "招聘": 2, "面试": 2,
		"社保": 3, "公积金": 3,
		"报销": 4, "发票": 4,
		"加班": 5, "调休": 5,
		"培训": 6, "学习": 6, "发展": 6,
		"绩效": 7, "考核": 7, "评估": 7,
	}
	for word, dim := range keywords {
		if contains(text, word) {
			vec[dim] = 1.0
		}
	}
	return vec
}

func contains(s, substr string) bool {
	runes := []rune(s)
	sub := []rune(substr)
	for i := 0; i <= len(runes)-len(sub); i++ {
		match := true
		for j := range sub {
			if runes[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

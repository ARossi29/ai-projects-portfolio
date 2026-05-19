package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLLMService_Structure_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"choices": [{"message": {"role": "assistant", "content": "{\"type\":\"todo\",\"title\":\"与产品经理开会\",\"detail\":\"明天下午三点讨论新版本需求\",\"tags\":[\"会议\",\"产品\"]}"}}]
		}`))
	}))
	defer ts.Close()

	svc := NewLLMService(LLMConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "deepseek-chat",
		Timeout: 10,
	})

	card, err := svc.Structure("明天下午三点和产品经理开会讨论新版本需求")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if card.Type != "todo" {
		t.Errorf("type = %q, want %q", card.Type, "todo")
	}
	if card.Title != "与产品经理开会" {
		t.Errorf("title = %q, want %q", card.Title, "与产品经理开会")
	}
	if len(card.Tags) != 2 {
		t.Errorf("got %d tags, want 2", len(card.Tags))
	}
}

func TestLLMService_Structure_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices": [{"message": {"role": "assistant", "content": "not json"}}]}`))
	}))
	defer ts.Close()

	svc := NewLLMService(LLMConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "deepseek-chat",
		Timeout: 5,
	})

	_, err := svc.Structure("模糊不清的语音")
	if err == nil {
		t.Fatal("expected error for invalid JSON from LLM")
	}
}

func TestLLMService_Structure_EmptyChoices(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices": []}`))
	}))
	defer ts.Close()

	svc := NewLLMService(LLMConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "deepseek-chat",
		Timeout: 5,
	})

	_, err := svc.Structure("test")
	if err == nil {
		t.Fatal("expected error for empty choices")
	}
}

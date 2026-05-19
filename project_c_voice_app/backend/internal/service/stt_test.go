package service

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestSTTService_Transcribe_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing auth header")
		}
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("model") == "" {
			t.Error("missing model field")
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"text": "明天下午三点开会"}`))
	}))
	defer ts.Close()

	tmpFile, _ := os.CreateTemp("", "test-audio-*.mp3")
	tmpFile.Write([]byte("fake audio data"))
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	svc := NewSTTService(STTConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "whisper-large-v3-turbo",
		Timeout: 10,
	})

	text, err := svc.Transcribe(tmpFile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if text != "明天下午三点开会" {
		t.Errorf("got %q, want %q", text, "明天下午三点开会")
	}
}

func TestSTTService_Transcribe_EmptyText(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"text": ""}`))
	}))
	defer ts.Close()

	tmpFile, _ := os.CreateTemp("", "test-audio-*.mp3")
	tmpFile.Write([]byte("silence"))
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	svc := NewSTTService(STTConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "whisper-large-v3-turbo",
		Timeout: 5,
	})

	_, err := svc.Transcribe(tmpFile.Name())
	if err == nil {
		t.Fatal("expected error for empty text")
	}
}

func TestSTTService_Transcribe_APIError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error": "rate limit"}`))
	}))
	defer ts.Close()

	tmpFile, _ := os.CreateTemp("", "test-audio-*.mp3")
	tmpFile.Write([]byte("data"))
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	svc := NewSTTService(STTConfig{
		APIKey:  "test-key",
		BaseURL: ts.URL,
		Model:   "whisper-large-v3-turbo",
		Timeout: 5,
	})

	_, err := svc.Transcribe(tmpFile.Name())
	if err == nil {
		t.Fatal("expected error for API error status")
	}
}

package handler

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/service"
)

func TestTranscribeHandler_Success(t *testing.T) {
	// Setup: mock STT server
	sttSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"text": "测试语音内容"}`))
	}))
	defer sttSrv.Close()

	// Setup: mock LLM server
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"type\":\"todo\",\"title\":\"测试任务\",\"detail\":\"测试详情\",\"tags\":[\"测试\"]}"}}]}`))
	}))
	defer llmSrv.Close()

	// Setup: real DB
	dir, _ := os.MkdirTemp("", "voice-test-*")
	defer os.RemoveAll(dir)

	db, _ := model.InitDB(filepath.Join(dir, "test.db"))
	store := model.NewCardStore(db)

	stt := service.NewSTTService(service.STTConfig{
		APIKey:  "test", BaseURL: sttSrv.URL, Model: "test", Timeout: 10,
	})
	llm := service.NewLLMService(service.LLMConfig{
		APIKey: "test", BaseURL: llmSrv.URL, Model: "test", Timeout: 10,
	})

	h := NewTranscribeHandler(stt, llm, store, dir)

	// Build multipart request
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("audio", "test.mp3")
	fw.Write([]byte("fake audio content"))
	w.Close()

	req := httptest.NewRequest("POST", "/api/v1/transcribe", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())

	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rr.Code, rr.Body.String())
	}
}

func TestTranscribeHandler_NoAudioFile(t *testing.T) {
	dir, _ := os.MkdirTemp("", "voice-test-*")
	defer os.RemoveAll(dir)

	db, _ := model.InitDB(filepath.Join(dir, "test.db"))
	h := NewTranscribeHandler(nil, nil, model.NewCardStore(db), dir)

	req := httptest.NewRequest("POST", "/api/v1/transcribe", bytes.NewReader([]byte{}))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=test")

	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestTranscribeHandler_UnsupportedFormat(t *testing.T) {
	dir, _ := os.MkdirTemp("", "voice-test-*")
	defer os.RemoveAll(dir)
	db, _ := model.InitDB(filepath.Join(dir, "test.db"))
	h := NewTranscribeHandler(nil, nil, model.NewCardStore(db), dir)

	// Create a file with unsupported extension
	fileContent := "some content"
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("audio", "test.exe")
	io.Copy(part, bytes.NewReader([]byte(fileContent)))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/transcribe", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

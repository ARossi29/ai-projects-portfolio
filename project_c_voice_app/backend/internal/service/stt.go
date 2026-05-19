package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type STTConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout int // seconds
}

type STTService struct {
	cfg    STTConfig
	client *http.Client
}

func NewSTTService(cfg STTConfig) *STTService {
	return &STTService{
		cfg: cfg,
		client: &http.Client{
			Timeout: time.Duration(cfg.Timeout) * time.Second,
		},
	}
}

type TranscriptionResponse struct {
	Text string `json:"text"`
}

func (s *STTService) Transcribe(audioPath string) (string, error) {
	audioFile, err := os.Open(audioPath)
	if err != nil {
		return "", fmt.Errorf("open audio file: %w", err)
	}
	defer audioFile.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	// model field
	if err := w.WriteField("model", s.cfg.Model); err != nil {
		return "", fmt.Errorf("write model field: %w", err)
	}

	// response_format
	if err := w.WriteField("response_format", "json"); err != nil {
		return "", fmt.Errorf("write response_format field: %w", err)
	}

	// audio file
	fw, err := w.CreateFormFile("file", filepath.Base(audioPath))
	if err != nil {
		return "", fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(fw, audioFile); err != nil {
		return "", fmt.Errorf("copy audio to form: %w", err)
	}
	w.Close()

	url := s.cfg.BaseURL + "/v1/audio/transcriptions"
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("stt request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("stt api error status=%d body=%s", resp.StatusCode, string(body))
	}

	var result TranscriptionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse stt response: %w", err)
	}

	if result.Text == "" {
		return "", fmt.Errorf("stt returned empty text")
	}

	return result.Text, nil
}

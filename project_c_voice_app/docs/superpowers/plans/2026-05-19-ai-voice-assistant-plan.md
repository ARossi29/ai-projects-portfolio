# AI 灵感捕手 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a mobile voice-to-text app that records audio, transcribes via Groq Whisper, structures via DeepSeek LLM, and presents as todo/idea cards.

**Architecture:** Two isolated tracks — Track A (Go backend with chi router + SQLite) provides REST APIs; Track B (Uni-app Vue 3) provides mobile UI. Tracks share only the API contract defined in the spec. After initial scaffolding, both tracks can be implemented in parallel.

**Tech Stack:** Go 1.22+ / chi / SQLite / Groq Whisper API / DeepSeek API / Uni-app (Vue 3) / `uni.getRecorderManager`

---

## File Structure Map

```
project_c_voice_app/
├── backend/                          # Track A: Go Backend
│   ├── cmd/server/main.go            # Entry point
│   ├── internal/
│   │   ├── config/config.go          # Env config loading
│   │   ├── model/card.go             # Card struct + DB operations
│   │   ├── service/
│   │   │   ├── stt.go                # Groq Whisper API client
│   │   │   ├── stt_test.go
│   │   │   ├── llm.go                # DeepSeek API client
│   │   │   ├── llm_test.go
│   │   │   └── card.go               # Card business logic
│   │   ├── handler/
│   │   │   ├── transcribe.go         # POST /api/v1/transcribe
│   │   │   ├── transcribe_test.go
│   │   │   └── card.go               # CRUD handlers
│   │   ├── middleware/
│   │   │   ├── cors.go
│   │   │   ├── logger.go
│   │   │   └── recover.go
│   │   └── response/
│   │       └── json.go               # Unified JSON response helpers
│   ├── .env.example
│   ├── go.mod
│   └── go.sum
│
├── frontend/                         # Track B: Uni-app Frontend
│   ├── pages/
│   │   ├── index/index.vue           # Home: record + card list
│   │   └── detail/detail.vue         # Card detail view
│   ├── components/
│   │   ├── record-button.vue         # Hold-to-record button
│   │   └── card-item.vue             # Card list item
│   ├── utils/
│   │   ├── api.js                    # HTTP client wrapper
│   │   └── recorder.js               # Recorder manager wrapper
│   ├── static/                       # Static assets
│   ├── App.vue
│   ├── main.js
│   ├── pages.json
│   ├── manifest.json
│   ├── uni.scss
│   └── package.json
│
├── docs/superpowers/
│   ├── specs/2026-05-19-ai-voice-assistant-design.md
│   └── plans/2026-05-19-ai-voice-assistant-plan.md
│
└── .gitignore
```

---

## Track A: Go 后端 (Track A — Go Backend)

### Task A1: Go project scaffold + config module

**Files:**
- Create: `backend/go.mod`
- Create: `backend/.env.example`
- Create: `backend/internal/config/config.go`
- Create: `backend/cmd/server/main.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go mod init github.com/your-org/voice-app
```

- [ ] **Step 2: Create `.env.example`**

Write `backend/.env.example`:
```env
HTTP_PORT=8080
AUDIO_STORAGE_PATH=./data/audio
DB_PATH=./data/voice_app.db
GROQ_API_KEY=your_groq_api_key
GROQ_BASE_URL=https://api.groq.com/openai
GROQ_MODEL=whisper-large-v3-turbo
DEEPSEEK_API_KEY=your_deepseek_api_key
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-chat
STT_TIMEOUT_SEC=30
LLM_TIMEOUT_SEC=30
```

- [ ] **Step 3: Write config package**

Write `backend/internal/config/config.go`:
```go
package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPPort       string
	AudioDir       string
	DBPath         string
	GroqAPIKey     string
	GroqBaseURL    string
	GroqModel      string
	DeepSeekAPIKey string
	DeepSeekURL    string
	DeepSeekModel  string
	STTTimeout     int
	LLMTimeout     int
}

func Load() *Config {
	return &Config{
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
		AudioDir:       getEnv("AUDIO_STORAGE_PATH", "./data/audio"),
		DBPath:         getEnv("DB_PATH", "./data/voice_app.db"),
		GroqAPIKey:     getEnv("GROQ_API_KEY", ""),
		GroqBaseURL:    getEnv("GROQ_BASE_URL", "https://api.groq.com/openai"),
		GroqModel:      getEnv("GROQ_MODEL", "whisper-large-v3-turbo"),
		DeepSeekAPIKey: getEnv("DEEPSEEK_API_KEY", ""),
		DeepSeekURL:    getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:  getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
		STTTimeout:     getEnvInt("STT_TIMEOUT_SEC", 30),
		LLMTimeout:     getEnvInt("LLM_TIMEOUT_SEC", 30),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
```

- [ ] **Step 4: Write minimal main.go scaffold**

Write `backend/cmd/server/main.go`:
```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/your-org/voice-app/internal/config"
)

func main() {
	// Load .env if exists
	godotenv.Load()

	cfg := config.Load()

	// Ensure storage directories exist
	os.MkdirAll(cfg.AudioDir, 0755)

	addr := ":" + cfg.HTTPPort
	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
```

- [ ] **Step 5: Install dependencies and verify build**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go get github.com/joho/godotenv
go build ./cmd/server/
```

---

### Task A2: Response helpers + Card model

**Files:**
- Create: `backend/internal/response/json.go`
- Create: `backend/internal/model/card.go`

- [ ] **Step 1: Write response helper**

Write `backend/internal/response/json.go`:
```go
package response

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func WriteJSON(w http.ResponseWriter, status int, resp APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

func Success(w http.ResponseWriter, data interface{}) {
	WriteJSON(w, http.StatusOK, APIResponse{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

func Error(w http.ResponseWriter, httpStatus int, code int, msg string) {
	WriteJSON(w, httpStatus, APIResponse{
		Code:    code,
		Message: msg,
		Data:    nil,
	})
}
```

- [ ] **Step 2: Write Card model with DB operations**

Write `backend/internal/model/card.go`:
```go
package model

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Card struct {
	ID        string    `json:"id"`
	RawText   string    `json:"raw_text"`
	CardType  string    `json:"card_type"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Tags      []string  `json:"tags"`
	AudioPath string    `json:"audio_path"`
	Duration  float64   `json:"duration_sec"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCardParams struct {
	RawText   string
	CardType  string
	Title     string
	Detail    string
	Tags      []string
	AudioPath string
	Duration  float64
}

type CardStore struct {
	db *sql.DB
}

func NewCardStore(db *sql.DB) *CardStore {
	return &CardStore{db: db}
}

func (s *CardStore) Create(p CreateCardParams) (*Card, error) {
	id := uuid.New().String()
	tagsJSON, _ := json.Marshal(p.Tags)
	now := time.Now()

	_, err := s.db.Exec(`
		INSERT INTO cards (id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.RawText, p.CardType, p.Title, p.Detail, string(tagsJSON), p.AudioPath, p.Duration, now, now)
	if err != nil {
		return nil, fmt.Errorf("insert card: %w", err)
	}

	return s.GetByID(id)
}

func (s *CardStore) GetByID(id string) (*Card, error) {
	row := s.db.QueryRow(`
		SELECT id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at
		FROM cards WHERE id = ?`, id)

	c := &Card{}
	var tagsJSON string
	err := row.Scan(&c.ID, &c.RawText, &c.CardType, &c.Title, &c.Detail, &tagsJSON, &c.AudioPath, &c.Duration, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("card not found: %s", id)
		}
		return nil, fmt.Errorf("scan card: %w", err)
	}
	json.Unmarshal([]byte(tagsJSON), &c.Tags)
	return c, nil
}

func (s *CardStore) List(page, pageSize int, cardType string) ([]*Card, int, error) {
	countSQL := "SELECT COUNT(*) FROM cards"
	querySQL := "SELECT id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at FROM cards"
	args := []interface{}{}

	if cardType != "" && (cardType == "todo" || cardType == "idea" || cardType == "note") {
		where := " WHERE card_type = ?"
		countSQL += where
		querySQL += where
		args = append(args, cardType)
	}

	var total int
	err := s.db.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count cards: %w", err)
	}

	querySQL += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	offset := (page - 1) * pageSize
	queryArgs := append(args, pageSize, offset)

	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()

	var cards []*Card
	for rows.Next() {
		c := &Card{}
		var tagsJSON string
		if err := rows.Scan(&c.ID, &c.RawText, &c.CardType, &c.Title, &c.Detail, &tagsJSON, &c.AudioPath, &c.Duration, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan card row: %w", err)
		}
		json.Unmarshal([]byte(tagsJSON), &c.Tags)
		cards = append(cards, c)
	}

	return cards, total, nil
}

func (s *CardStore) Update(id, cardType, title, detail string, tags []string) (*Card, error) {
	tagsJSON, _ := json.Marshal(tags)
	now := time.Now()

	res, err := s.db.Exec(`
		UPDATE cards SET card_type=?, title=?, detail=?, tags=?, updated_at=? WHERE id=?`,
		cardType, title, detail, string(tagsJSON), now, id)
	if err != nil {
		return nil, fmt.Errorf("update card: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, fmt.Errorf("card not found: %s", id)
	}
	return s.GetByID(id)
}

func (s *CardStore) Delete(id string) error {
	_, err := s.db.Exec("DELETE FROM cards WHERE id = ?", id)
	return err
}
```

---

### Task A3: Database initialization

**Files:**
- Create: `backend/internal/model/db.go`

- [ ] **Step 1: Write DB initialization with migration**

Write `backend/internal/model/db.go`:
```go
package model

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("migrate db: %w", err)
	}

	return db, nil
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS cards (
			id          TEXT PRIMARY KEY,
			raw_text    TEXT NOT NULL,
			card_type   TEXT NOT NULL DEFAULT 'note',
			title       TEXT NOT NULL DEFAULT '',
			detail      TEXT NOT NULL DEFAULT '',
			tags        TEXT NOT NULL DEFAULT '[]',
			audio_path  TEXT NOT NULL DEFAULT '',
			duration    REAL NOT NULL DEFAULT 0,
			created_at  DATETIME NOT NULL,
			updated_at  DATETIME NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_cards_created_at ON cards(created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_cards_type ON cards(card_type);
	`)
	return err
}
```

- [ ] **Step 2: Install sqlite3 driver and verify build**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go get github.com/mattn/go-sqlite3
go get github.com/google/uuid
go build ./cmd/server/
```

---

### Task A4: STT Service — Groq Whisper client

**Files:**
- Create: `backend/internal/service/stt.go`
- Create: `backend/internal/service/stt_test.go`

- [ ] **Step 1: Write STT service**

Write `backend/internal/service/stt.go`:
```go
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
```

- [ ] **Step 2: Write STT service test (mock HTTP)**

Write `backend/internal/service/stt_test.go`:
```go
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
```

- [ ] **Step 3: Run tests to verify**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go test ./internal/service/ -v -run TestSTTService
```

---

### Task A5: LLM Service — DeepSeek client

**Files:**
- Create: `backend/internal/service/llm.go`
- Create: `backend/internal/service/llm_test.go`

- [ ] **Step 1: Write LLM service**

Write `backend/internal/service/llm.go`:
```go
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type LLMConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout int
}

type LLMService struct {
	cfg    LLMConfig
	client *http.Client
}

func NewLLMService(cfg LLMConfig) *LLMService {
	return &LLMService{
		client: &http.Client{Timeout: time.Duration(cfg.Timeout) * time.Second},
		cfg:    cfg,
	}
}

type StructuredCard struct {
	Type   string   `json:"type"`
	Title  string   `json:"title"`
	Detail string   `json:"detail"`
	Tags   []string `json:"tags"`
}

const systemPrompt = `你是一位专业的生活助理。用户通过语音输入了杂乱的口语文本，请将其提炼为结构化的灵感卡片或待办事项。

要求：
1. 识别用户意图：这是一项"待办事项(todo)"还是一个"灵感想法(idea)"
2. 提取核心标题：一句话概括（不超过 15 字）
3. 补充详情：在标题基础上补充时间、地点、人物等关键信息
4. 提取 1-3 个标签：用于分类检索
5. 如果文本过于模糊无法提炼，type 设为 "note"，title 取原文前 15 字

始终以 JSON 格式输出，不要包含任何其他文本：
{"type": "todo"|"idea"|"note", "title": "摘要标题", "detail": "详情描述", "tags": ["标签1", "标签2"]}`

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func (s *LLMService) Structure(rawText string) (*StructuredCard, error) {
	body := chatRequest{
		Model: s.cfg.Model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: rawText},
		},
	}

	payload, _ := json.Marshal(body)
	url := s.cfg.BaseURL + "/v1/chat/completions"

	req, err := http.NewRequest("POST", url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create llm request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("llm api error status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("parse llm response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("llm returned no choices")
	}

	content := chatResp.Choices[0].Message.Content

	var card StructuredCard
	if err := json.Unmarshal([]byte(content), &card); err != nil {
		return nil, fmt.Errorf("parse structured card from llm output: %w", err)
	}

	// Validate and fill defaults
	if card.Type == "" {
		card.Type = "note"
	}
	if card.Title == "" {
		card.Title = truncate(rawText, 15)
	}
	if card.Tags == nil {
		card.Tags = []string{}
	}

	return &card, nil
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}
```

- [ ] **Step 2: Write LLM service test**

Write `backend/internal/service/llm_test.go`:
```go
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
```

- [ ] **Step 3: Run tests**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go test ./internal/service/ -v -run TestLLMService
```

---

### Task A6: Transcribe handler (POST /api/v1/transcribe)

**Files:**
- Create: `backend/internal/handler/transcribe.go`
- Create: `backend/internal/handler/transcribe_test.go`

- [ ] **Step 1: Write transcribe handler**

Write `backend/internal/handler/transcribe.go`:
```go
package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/response"
	"github.com/your-org/voice-app/internal/service"
)

type TranscribeHandler struct {
	sttSvc    *service.STTService
	llmSvc    *service.LLMService
	cardStore *model.CardStore
	audioDir  string
}

func NewTranscribeHandler(stt *service.STTService, llm *service.LLMService, store *model.CardStore, audioDir string) *TranscribeHandler {
	return &TranscribeHandler{
		sttSvc:    stt,
		llmSvc:    llm,
		cardStore: store,
		audioDir:  audioDir,
	}
}

var allowedExts = map[string]bool{
	".mp3": true,
	".aac": true,
	".m4a": true,
	".wav": true,
}

func (h *TranscribeHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, 40500, "method not allowed")
		return
	}

	// Limit body size to 10MB
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, 40001, "文件大小超过限制或格式错误")
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		response.Error(w, http.StatusBadRequest, 40002, "请上传音频文件")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	if !allowedExts[ext] {
		response.Error(w, http.StatusBadRequest, 40002, fmt.Sprintf("不支持的音频格式: %s", ext))
		return
	}

	// Save audio to disk (date-partitioned)
	dateDir := time.Now().Format("2006-01-02")
	saveDir := filepath.Join(h.audioDir, dateDir)
	os.MkdirAll(saveDir, 0755)

	savePath := filepath.Join(saveDir, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))
	out, err := os.Create(savePath)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存音频文件失败")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存音频文件失败")
		return
	}

	// STT: audio -> raw text
	rawText, err := h.sttSvc.Transcribe(savePath)
	if err != nil {
		response.Error(w, http.StatusBadGateway, 50001, "语音识别失败，请重试")
		return
	}

	// LLM: raw text -> structured card (best-effort)
	card, llmErr := h.llmSvc.Structure(rawText)

	var cardType, title, detail string
	var tags []string
	if llmErr == nil && card != nil {
		cardType = card.Type
		title = card.Title
		detail = card.Detail
		tags = card.Tags
	} else {
		cardType = "note"
		title = rawText
		if len([]rune(rawText)) > 15 {
			title = string([]rune(rawText)[:15])
		}
		tags = []string{}
	}

	// Persist to DB
	created, err := h.cardStore.Create(model.CreateCardParams{
		RawText:   rawText,
		CardType:  cardType,
		Title:     title,
		Detail:    detail,
		Tags:      tags,
		AudioPath: savePath,
		Duration:  0, // frontend can send duration if needed
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存记录失败")
		return
	}

	respData := map[string]interface{}{
		"id":       created.ID,
		"raw_text": created.RawText,
		"card": map[string]interface{}{
			"type":   created.CardType,
			"title":  created.Title,
			"detail": created.Detail,
			"tags":   created.Tags,
		},
		"duration_sec": created.Duration,
		"created_at":   created.CreatedAt.Format(time.RFC3339),
	}

	response.Success(w, respData)
}
```

- [ ] **Step 2: Write transcribe handler test**

Write `backend/internal/handler/transcribe_test.go`:
```go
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
```

- [ ] **Step 3: Run tests**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go test ./internal/handler/ -v -run TestTranscribeHandler
```

---

### Task A7: Card CRUD handlers (GET/PATCH/DELETE /api/v1/cards)

**Files:**
- Create: `backend/internal/handler/card.go`
- Create: `backend/internal/handler/card_test.go`

- [ ] **Step 1: Write card CRUD handler**

Write `backend/internal/handler/card.go`:
```go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/response"
)

type CardHandler struct {
	store *model.CardStore
}

func NewCardHandler(store *model.CardStore) *CardHandler {
	return &CardHandler{store: store}
}

func (h *CardHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// GET /api/v1/cards — list
	// GET /api/v1/cards/{id} — get by ID
	// PATCH /api/v1/cards/{id} — update
	// DELETE /api/v1/cards/{id} — delete

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/cards")
	path = strings.TrimPrefix(path, "/")

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			h.list(w, r)
		} else {
			h.get(w, path)
		}
	case http.MethodPatch:
		h.update(w, r, path)
	case http.MethodDelete:
		h.delete(w, path)
	default:
		response.Error(w, http.StatusMethodNotAllowed, 40500, "method not allowed")
	}
}

type updateCardRequest struct {
	CardType string   `json:"card_type"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
	Tags     []string `json:"tags"`
}

func (h *CardHandler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	cardType := r.URL.Query().Get("type")

	cards, total, err := h.store.List(page, pageSize, cardType)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "获取卡片列表失败")
		return
	}

	response.Success(w, map[string]interface{}{
		"items":     cards,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *CardHandler) get(w http.ResponseWriter, id string) {
	card, err := h.store.GetByID(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在")
		return
	}
	response.Success(w, card)
}

func (h *CardHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var req updateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, 40000, "请求格式错误")
		return
	}

	card, err := h.store.Update(id, req.CardType, req.Title, req.Detail, req.Tags)
	if err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在或更新失败")
		return
	}
	response.Success(w, card)
}

func (h *CardHandler) delete(w http.ResponseWriter, id string) {
	if err := h.store.Delete(id); err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在")
		return
	}
	response.Success(w, map[string]string{"id": id})
}
```

- [ ] **Step 2: Write card handler test**

Write `backend/internal/handler/card_test.go`:
```go
package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/your-org/voice-app/internal/model"
)

func setupCardTest(t *testing.T) (*CardHandler, func()) {
	dir, err := os.MkdirTemp("", "voice-card-test-*")
	if err != nil {
		t.Fatal(err)
	}

	db, err := model.InitDB(filepath.Join(dir, "test.db"))
	if err != nil {
		os.RemoveAll(dir)
		t.Fatal(err)
	}

	store := model.NewCardStore(db)
	handler := NewCardHandler(store)

	return handler, func() { os.RemoveAll(dir) }
}

func TestCardHandler_ListEmpty(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/cards", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	if data["total"].(float64) != 0 {
		t.Errorf("expected total 0, got %v", data["total"])
	}
}

func TestCardHandler_GetNotFound(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/cards/nonexistent", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestCardHandler_DeleteNotFound(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("DELETE", "/api/v1/cards/nonexistent", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestCardHandler_UpdateCard(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	// First create a card via store directly
	store := h.store
	created, _ := store.Create(model.CreateCardParams{
		RawText:  "test",
		CardType: "note",
		Title:    "old title",
		Detail:   "old detail",
		Tags:     []string{"old"},
	})

	body, _ := json.Marshal(map[string]interface{}{
		"card_type": "idea",
		"title":     "new title",
		"detail":    "new detail",
		"tags":      []string{"new"},
	})
	req := httptest.NewRequest("PATCH", "/api/v1/cards/"+created.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}
```

- [ ] **Step 3: Run tests**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go test ./internal/handler/ -v -run TestCardHandler
```

---

### Task A8: Middleware (CORS, Logger, Recovery) + Main wiring

**Files:**
- Create: `backend/internal/middleware/cors.go`
- Create: `backend/internal/middleware/logger.go`
- Create: `backend/internal/middleware/recover.go`
- Modify: `backend/cmd/server/main.go`

- [ ] **Step 1: Write CORS middleware**

Write `backend/internal/middleware/cors.go`:
```go
package middleware

import "net/http"

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
```

- [ ] **Step 2: Write Logger middleware**

Write `backend/internal/middleware/logger.go`:
```go
package middleware

import (
	"log"
	"net/http"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}
```

- [ ] **Step 3: Write Recovery middleware**

Write `backend/internal/middleware/recover.go`:
```go
package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("PANIC: %v\n%s", rec, debug.Stack())
				http.Error(w, `{"code":50003,"message":"内部服务器错误","data":null}`, http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
```

- [ ] **Step 4: Wire everything in main.go**

Replace `backend/cmd/server/main.go`:
```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/your-org/voice-app/internal/config"
	"github.com/your-org/voice-app/internal/handler"
	"github.com/your-org/voice-app/internal/middleware"
	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/service"
)

func main() {
	godotenv.Load()
	cfg := config.Load()

	// Ensure directories
	os.MkdirAll(cfg.AudioDir, 0755)
	os.MkdirAll("./data", 0755)

	// Init DB
	db, err := model.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()

	// Services
	sttSvc := service.NewSTTService(service.STTConfig{
		APIKey:  cfg.GroqAPIKey,
		BaseURL: cfg.GroqBaseURL,
		Model:   cfg.GroqModel,
		Timeout: cfg.STTTimeout,
	})
	llmSvc := service.NewLLMService(service.LLMConfig{
		APIKey:  cfg.DeepSeekAPIKey,
		BaseURL: cfg.DeepSeekURL,
		Model:   cfg.DeepSeekModel,
		Timeout: cfg.LLMTimeout,
	})
	cardStore := model.NewCardStore(db)

	// Handlers
	transcribeH := handler.NewTranscribeHandler(sttSvc, llmSvc, cardStore, cfg.AudioDir)
	cardH := handler.NewCardHandler(cardStore)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recover)

	r.Post("/api/v1/transcribe", transcribeH.Handle)
	r.Get("/api/v1/cards", cardH.Handle)
	r.Get("/api/v1/cards/{id}", cardH.Handle)
	r.Patch("/api/v1/cards/{id}", cardH.Handle)
	r.Delete("/api/v1/cards/{id}", cardH.Handle)

	addr := ":" + cfg.HTTPPort
	log.Printf("AI 灵感捕手 — Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
```

- [ ] **Step 5: Install chi and verify full build**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go get github.com/go-chi/chi/v5
go build ./cmd/server/
```

- [ ] **Step 6: Run all backend tests**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go test ./... -v -count=1
```

---

## Track B: Uni-app 前端 (Track B — Uni-app Frontend)

### Task B1: Uni-app project scaffold

**Files:**
- Create: `frontend/pages.json`
- Create: `frontend/manifest.json`
- Create: `frontend/package.json`
- Create: `frontend/main.js`
- Create: `frontend/App.vue`
- Create: `frontend/uni.scss`
- Create: `frontend/pages/index/index.vue` (minimal)
- Create: `frontend/pages/detail/detail.vue` (minimal)

- [ ] **Step 1: Create package.json**

Write `frontend/package.json`:
```json
{
  "name": "ai-voice-app",
  "version": "1.0.0",
  "description": "AI 灵感捕手 — Voice-to-Text Assistant",
  "private": true,
  "scripts": {
    "dev": "uni-app dev",
    "build": "uni-app build"
  },
  "dependencies": {
    "@dcloudio/uni-ui": "^1.5.0"
  },
  "uni-app": {
    "scripts": {}
  }
}
```

- [ ] **Step 2: Create pages.json**

Write `frontend/pages.json`:
```json
{
  "pages": [
    {
      "path": "pages/index/index",
      "style": {
        "navigationBarTitleText": "AI 灵感捕手"
      }
    },
    {
      "path": "pages/detail/detail",
      "style": {
        "navigationBarTitleText": "卡片详情"
      }
    }
  ],
  "globalStyle": {
    "navigationBarTextStyle": "white",
    "navigationBarTitleText": "AI 灵感捕手",
    "navigationBarBackgroundColor": "#1a1a2e",
    "backgroundColor": "#f5f5f5"
  }
}
```

- [ ] **Step 3: Create manifest.json**

Write `frontend/manifest.json`:
```json
{
  "name": "AI 灵感捕手",
  "appid": "__UNI__AI_VOICE",
  "description": "按住录音，AI 自动提炼为待办事项或灵感卡片",
  "versionName": "1.0.0",
  "versionCode": "100",
  "transformPx": false,
  "app-plus": {
    "usingComponents": true,
    "nvueStyleCompiler": "uni-app",
    "compilerVersion": 3,
    "splashscreen": {
      "alwaysShowBeforeRender": true,
      "waiting": true,
      "autoclose": true,
      "delay": 0
    },
    "modules": {},
    "distribute": {
      "android": {
        "permissions": [
          "<uses-permission android:name=\"android.permission.RECORD_AUDIO\"/>"
        ]
      },
      "ios": {
        "NSMicrophoneUsageDescription": "需要麦克风权限来录制语音"
      }
    }
  },
  "quickapp": {},
  "mp-weixin": {
    "appid": "",
    "setting": {
      "urlCheck": false
    }
  },
  "uniStatistics": {
    "enable": false
  },
  "vueVersion": "3"
}
```

- [ ] **Step 4: Create main.js**

Write `frontend/main.js`:
```js
import App from './App'
import { createSSRApp } from 'vue'

export function createApp() {
  const app = createSSRApp(App)
  return {
    app
  }
}
```

- [ ] **Step 5: Create App.vue**

Write `frontend/App.vue`:
```vue
<script>
export default {
  onLaunch() {
    console.log('AI 灵感捕手 — App launched')
  }
}
</script>

<style>
/* Global styles in uni.scss */
</style>
```

- [ ] **Step 6: Create uni.scss**

Write `frontend/uni.scss`:
```scss
/* Theme variables */
$primary-color: #6c63ff;
$bg-dark: #1a1a2e;
$bg-card: #ffffff;
$text-primary: #2d2d2d;
$text-secondary: #888888;
$danger-color: #ff4757;
$success-color: #2ed573;

page {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background-color: #f5f6fa;
  color: $text-primary;
}
```

- [ ] **Step 7: Create minimal page stubs**

Write `frontend/pages/index/index.vue`:
```vue
<template>
  <view class="page-index">
    <text class="title">AI 灵感捕手</text>
  </view>
</template>

<script>
export default {
  data() {
    return {}
  }
}
</script>

<style scoped>
.page-index {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-height: 100vh;
  padding: 20rpx;
}
.title {
  font-size: 36rpx;
  font-weight: bold;
  margin-top: 40rpx;
}
</style>
```

Write `frontend/pages/detail/detail.vue`:
```vue
<template>
  <view class="page-detail">
    <text>卡片详情</text>
  </view>
</template>

<script>
export default {}
</script>
```

---

### Task B2: Recorder utility — wrap uni.getRecorderManager

**Files:**
- Create: `frontend/utils/recorder.js`

- [ ] **Step 1: Write recorder utility**

Write `frontend/utils/recorder.js`:
```js
const RECORD_MAX_DURATION_SEC = 60
const RECORD_MIN_DURATION_SEC = 1

export const RecorderState = {
  IDLE: 'idle',
  RECORDING: 'recording',
  ERROR: 'error'
}

class RecorderManager {
  constructor() {
    this.state = RecorderState.IDLE
    this._manager = null
    this._timer = null
    this._duration = 0
    this._callbacks = {
      onStart: [],
      onStop: [],
      onError: [],
      onDuration: []
    }
  }

  on(event, fn) {
    if (this._callbacks[event]) {
      this._callbacks[event].push(fn)
    }
  }

  off(event, fn) {
    if (this._callbacks[event]) {
      this._callbacks[event] = this._callbacks[event].filter(f => f !== fn)
    }
  }

  _emit(event, ...args) {
    if (this._callbacks[event]) {
      this._callbacks[event].forEach(fn => fn(...args))
    }
  }

  start() {
    if (this.state === RecorderState.RECORDING) return

    this._manager = uni.getRecorderManager()
    this._duration = 0

    this._manager.onStart(() => {
      this.state = RecorderState.RECORDING
      this._emit('onStart')
      // Start duration tracking
      this._timer = setInterval(() => {
        this._duration++
        this._emit('onDuration', this._duration)
        if (this._duration >= RECORD_MAX_DURATION_SEC) {
          this.stop()
        }
      }, 1000)
    })

    this._manager.onStop(res => {
      clearInterval(this._timer)
      this.state = RecorderState.IDLE

      if (this._duration < RECORD_MIN_DURATION_SEC) {
        this._emit('onError', {
          code: 40003,
          message: '录音时间太短，请长按录制'
        })
        return
      }

      this._emit('onStop', {
        tempFilePath: res.tempFilePath,
        duration: this._duration,
        fileSize: res.fileSize
      })
    })

    this._manager.onError(err => {
      clearInterval(this._timer)
      this.state = RecorderState.IDLE

      if (err.errMsg && err.errMsg.includes('no permission')) {
        this._emit('onError', {
          code: 40101,
          message: '需要麦克风权限才能录音'
        })
      } else {
        this._emit('onError', {
          code: 50003,
          message: '录音失败，请重试'
        })
      }
    })

    this._manager.start({
      format: 'aac',
      sampleRate: 16000,
      numberOfChannels: 1,
      encodeBitRate: 24000
    })
  }

  stop() {
    if (this.state !== RecorderState.RECORDING) return
    try {
      this._manager.stop()
    } catch (e) {
      console.error('Recorder stop error:', e)
    }
  }

  isRecording() {
    return this.state === RecorderState.RECORDING
  }
}

export const recorderManager = new RecorderManager()
```

---

### Task B3: API client — wrap uni.uploadFile and uni.request

**Files:**
- Create: `frontend/utils/api.js`

- [ ] **Step 1: Write API client**

Write `frontend/utils/api.js`:
```js
const BASE_URL = 'http://localhost:8080'
const UPLOAD_TIMEOUT_MS = 30000
const MAX_RETRIES = 2

async function request(method, path, data) {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${BASE_URL}${path}`,
      method,
      data,
      header: { 'Content-Type': 'application/json' },
      success(res) {
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(res.data)
        } else {
          reject({
            code: res.data?.code || 50003,
            message: res.data?.message || '请求失败',
            statusCode: res.statusCode
          })
        }
      },
      fail(err) {
        reject({
          code: 50003,
          message: '网络连接失败，请检查网络',
          detail: err
        })
      }
    })
  })
}

function uploadAudio(tempFilePath, duration, retries = MAX_RETRIES) {
  return new Promise((resolve, reject) => {
    const uploadTask = uni.uploadFile({
      url: `${BASE_URL}/api/v1/transcribe`,
      filePath: tempFilePath,
      name: 'audio',
      formData: {
        duration: String(duration)
      },
      timeout: UPLOAD_TIMEOUT_MS,
      success(res) {
        if (res.statusCode !== 200) {
          reject({
            code: res.data?.code || 50003,
            message: res.data?.message || '上传或处理失败',
            statusCode: res.statusCode
          })
          return
        }
        try {
          const parsed = JSON.parse(res.data)
          if (parsed.code === 0) {
            resolve(parsed.data)
          } else {
            reject({
              code: parsed.code,
              message: parsed.message || '处理失败'
            })
          }
        } catch (e) {
          reject({
            code: 50003,
            message: '服务器响应格式异常'
          })
        }
      },
      fail(err) {
        if (retries > 0) {
          console.log(`Upload failed, retrying... (${MAX_RETRIES - retries + 1}/${MAX_RETRIES})`)
          setTimeout(() => {
            uploadAudio(tempFilePath, duration, retries - 1)
              .then(resolve)
              .catch(reject)
          }, 1000)
        } else {
          reject({
            code: 50003,
            message: '上传失败，请重试'
          })
        }
      }
    })
  })
}

export const api = {
  // Cards
  listCards(page = 1, pageSize = 20, type = '') {
    let path = `/api/v1/cards?page=${page}&page_size=${pageSize}`
    if (type) path += `&type=${type}`
    return request('GET', path)
  },

  getCard(id) {
    return request('GET', `/api/v1/cards/${id}`)
  },

  updateCard(id, data) {
    return request('PATCH', `/api/v1/cards/${id}`, data)
  },

  deleteCard(id) {
    return request('DELETE', `/api/v1/cards/${id}`)
  },

  // Upload & transcribe
  transcribe(tempFilePath, duration) {
    return uploadAudio(tempFilePath, duration)
  }
}
```

---

### Task B4: RecordButton component

**Files:**
- Create: `frontend/components/record-button.vue`

- [ ] **Step 1: Write RecordButton component**

Write `frontend/components/record-button.vue`:
```vue
<template>
  <view class="record-container">
    <view
      class="record-btn"
      :class="{
        recording: state === 'recording',
        uploading: state === 'uploading',
        processing: state === 'processing'
      }"
      @touchstart="onPress"
      @touchend="onRelease"
      @touchcancel="onRelease"
    >
      <view class="ripple" v-if="state === 'recording'"></view>
      <text class="btn-icon">
        {{ state === 'idle' ? '🎤' : state === 'recording' ? '⏺' : '⏳' }}
      </text>
      <text class="btn-text">{{ buttonLabel }}</text>
    </view>

    <text class="duration-hint" v-if="state === 'recording'">
      {{ formatDuration(duration) }}
    </text>
    <text class="hint-text" v-else>{{ hintText }}</text>
  </view>
</template>

<script>
export default {
  props: {
    disabled: {
      type: Boolean,
      default: false
    }
  },

  emits: ['transcribe-result', 'error'],

  data() {
    return {
      state: 'idle', // idle | recording | uploading | processing
      duration: 0
    }
  },

  computed: {
    buttonLabel() {
      const labels = {
        idle: '按住 说话',
        recording: '松开 发送',
        uploading: '上传中...',
        processing: 'AI 提炼中...'
      }
      return labels[this.state] || '按住 说话'
    },

    hintText() {
      const hints = {
        idle: '按住按钮开始录音',
        uploading: '正在上传录音...',
        processing: '正在用 AI 提炼内容...'
      }
      return hints[this.state] || '按住按钮开始录音'
    }
  },

  methods: {
    formatDuration(sec) {
      const m = Math.floor(sec / 60)
      const s = sec % 60
      return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
    },

    onPress() {
      if (this.disabled || this.state !== 'idle') return

      uni.vibrateShort({ type: 'medium' })
      this.state = 'recording'
      this.duration = 0

      const recorder = uni.requireNativePlugin ? null : null

      // Emit start to parent (parent manages actual recording)
      this.$emit('record-start')
    },

    onRelease() {
      if (this.state !== 'recording') return
      this.$emit('record-stop')
    },

    // Called by parent to update state
    setState(newState, payload) {
      this.state = newState
      if (newState === 'idle') {
        this.duration = 0
      }
    },

    setDuration(sec) {
      this.duration = sec
    }
  }
}
</script>

<style scoped>
.record-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40rpx 0;
}

.record-btn {
  width: 180rpx;
  height: 180rpx;
  border-radius: 50%;
  background: linear-gradient(135deg, #6c63ff, #a855f7);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8rpx 30rpx rgba(108, 99, 255, 0.4);
  transition: all 0.2s ease;
  position: relative;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  user-select: none;
}

.record-btn:active {
  transform: scale(0.95);
}

.record-btn.recording {
  background: linear-gradient(135deg, #ff4757, #ff6b81);
  animation: pulse 1.2s ease-in-out infinite;
}

.record-btn.uploading,
.record-btn.processing {
  opacity: 0.8;
}

.btn-icon {
  font-size: 48rpx;
  line-height: 1;
}

.btn-text {
  font-size: 22rpx;
  color: #fff;
  margin-top: 8rpx;
  font-weight: 500;
}

.ripple {
  position: absolute;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  border: 4rpx solid rgba(255, 255, 255, 0.5);
  animation: ripple 1.5s ease-out infinite;
}

.duration-hint {
  font-size: 40rpx;
  font-weight: bold;
  color: #ff4757;
  margin-top: 24rpx;
  font-variant-numeric: tabular-nums;
}

.hint-text {
  font-size: 26rpx;
  color: #888;
  margin-top: 24rpx;
}

@keyframes pulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.05); }
}

@keyframes ripple {
  0% { transform: scale(1); opacity: 1; }
  100% { transform: scale(1.5); opacity: 0; }
}
</style>
```

---

### Task B5: CardItem component

**Files:**
- Create: `frontend/components/card-item.vue`

- [ ] **Step 1: Write CardItem component**

Write `frontend/components/card-item.vue`:
```vue
<template>
  <view class="card-item" @click="$emit('click', card)">
    <view class="card-type-badge" :class="card.card_type">
      <text>{{ typeLabel }}</text>
    </view>

    <view class="card-content">
      <text class="card-title">{{ card.title }}</text>
      <text class="card-detail" v-if="card.detail">{{ card.detail }}</text>

      <view class="card-meta">
        <text class="card-time">{{ formatTime(card.created_at) }}</text>
        <view class="card-tags" v-if="card.tags && card.tags.length">
          <text class="tag" v-for="tag in card.tags" :key="tag">{{ tag }}</text>
        </view>
      </view>
    </view>

    <text class="card-arrow">›</text>
  </view>
</template>

<script>
export default {
  props: {
    card: {
      type: Object,
      required: true
    }
  },

  emits: ['click'],

  computed: {
    typeLabel() {
      const labels = { todo: '待办', idea: '灵感', note: '笔记' }
      return labels[this.card.card_type] || '笔记'
    }
  },

  methods: {
    formatTime(isoStr) {
      if (!isoStr) return ''
      const d = new Date(isoStr)
      const month = String(d.getMonth() + 1).padStart(2, '0')
      const day = String(d.getDate()).padStart(2, '0')
      const hour = String(d.getHours()).padStart(2, '0')
      const min = String(d.getMinutes()).padStart(2, '0')
      return `${month}-${day} ${hour}:${min}`
    }
  }
}
</script>

<style scoped>
.card-item {
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx 28rpx;
  margin: 12rpx 0;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.06);
  transition: transform 0.15s;
}

.card-item:active {
  transform: scale(0.98);
}

.card-type-badge {
  padding: 8rpx 16rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  font-weight: 600;
  color: #fff;
  margin-right: 20rpx;
  flex-shrink: 0;
}

.card-type-badge.todo { background: #6c63ff; }
.card-type-badge.idea { background: #f39c12; }
.card-type-badge.note { background: #95a5a6; }

.card-content {
  flex: 1;
  min-width: 0;
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #2d2d2d;
  display: block;
  line-height: 1.4;
}

.card-detail {
  font-size: 26rpx;
  color: #666;
  margin-top: 8rpx;
  display: block;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-meta {
  display: flex;
  align-items: center;
  margin-top: 12rpx;
  gap: 12rpx;
}

.card-time {
  font-size: 22rpx;
  color: #aaa;
}

.card-tags {
  display: flex;
  gap: 8rpx;
  flex-wrap: wrap;
}

.tag {
  font-size: 20rpx;
  color: #6c63ff;
  background: #f0eeff;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
}

.card-arrow {
  font-size: 36rpx;
  color: #ccc;
  margin-left: 12rpx;
  flex-shrink: 0;
}
</style>
```

---

### Task B6: Home page — record button + card list

**Files:**
- Modify: `frontend/pages/index/index.vue`

- [ ] **Step 1: Write complete home page**

Write `frontend/pages/index/index.vue`:
```vue
<template>
  <view class="page-index">
    <!-- Header -->
    <view class="header">
      <text class="app-title">AI 灵感捕手</text>
      <text class="app-subtitle">按住说话 · AI 提炼</text>
    </view>

    <!-- Record Button -->
    <record-button
      ref="recordBtn"
      :disabled="loading"
      @record-start="onRecordStart"
      @record-stop="onRecordStop"
    />

    <!-- Result toast / error -->
    <view class="result-toast" v-if="resultMessage">
      <text :class="['toast-text', resultType]">{{ resultMessage }}</text>
    </view>

    <!-- Card List -->
    <view class="section-header">
      <text class="section-title">历史记录</text>
      <view class="filter-tabs">
        <text
          v-for="tab in filterTabs"
          :key="tab.value"
          :class="['filter-tab', { active: activeFilter === tab.value }]"
          @click="switchFilter(tab.value)"
        >{{ tab.label }}</text>
      </view>
    </view>

    <view class="card-list" v-if="cards.length > 0">
      <card-item
        v-for="card in cards"
        :key="card.id"
        :card="card"
        @click="goDetail"
      />
    </view>

    <view class="empty-state" v-else-if="!loading">
      <text class="empty-icon">🎙️</text>
      <text class="empty-text">还没有记录</text>
      <text class="empty-hint">按住下方按钮开始第一次录音</text>
    </view>

    <view class="loading-more" v-if="loading && cards.length > 0">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script>
import { recorderManager } from '../../utils/recorder'
import { api } from '../../utils/api'

export default {
  data() {
    return {
      cards: [],
      loading: false,
      activeFilter: '',
      resultMessage: '',
      resultType: 'success',
      page: 1,
      hasMore: true,
      filterTabs: [
        { label: '全部', value: '' },
        { label: '待办', value: 'todo' },
        { label: '灵感', value: 'idea' },
        { label: '笔记', value: 'note' }
      ]
    }
  },

  onLoad() {
    this.loadCards(true)
    this.setupRecorder()
  },

  methods: {
    setupRecorder() {
      recorderManager.on('onStop', (res) => {
        this.uploadAndTranscribe(res.tempFilePath, res.duration)
      })

      recorderManager.on('onError', (err) => {
        this.showResult(err.message, 'error')
        this.$refs.recordBtn?.setState('idle')
      })

      recorderManager.on('onDuration', (sec) => {
        this.$refs.recordBtn?.setDuration(sec)
      })
    },

    onRecordStart() {
      recorderManager.start()
    },

    onRecordStop() {
      recorderManager.stop()
      this.$refs.recordBtn?.setState('uploading')
    },

    async uploadAndTranscribe(tempFilePath, duration) {
      this.loading = true
      this.$refs.recordBtn?.setState('processing')

      try {
        const data = await api.transcribe(tempFilePath, duration)
        this.showResult('AI 提炼完成！', 'success')
        this.$refs.recordBtn?.setState('idle')
        this.loadCards(true)
      } catch (err) {
        this.showResult(err.message || '处理失败，请重试', 'error')
        this.$refs.recordBtn?.setState('idle')
      } finally {
        this.loading = false
      }
    },

    async loadCards(reset = false) {
      if (reset) {
        this.page = 1
        this.hasMore = true
      }
      if (!this.hasMore) return

      this.loading = true
      try {
        const result = await api.listCards(this.page, 20, this.activeFilter)
        const items = result.data?.items || []
        if (reset) {
          this.cards = items
        } else {
          this.cards = this.cards.concat(items)
        }
        this.hasMore = items.length === 20
        this.page++
      } catch (err) {
        console.error('Load cards failed:', err)
      } finally {
        this.loading = false
      }
    },

    switchFilter(type) {
      if (this.activeFilter === type) return
      this.activeFilter = type
      this.loadCards(true)
    },

    goDetail(card) {
      uni.navigateTo({
        url: `/pages/detail/detail?id=${card.id}`
      })
    },

    showResult(msg, type) {
      this.resultMessage = msg
      this.resultType = type
      setTimeout(() => {
        this.resultMessage = ''
      }, 3000)
    }
  }
}
</script>

<style scoped>
.page-index {
  min-height: 100vh;
  padding: 0 30rpx 40rpx;
  background: linear-gradient(180deg, #1a1a2e 0%, #f5f6fa 300rpx);
}

.header {
  text-align: center;
  padding-top: 60rpx;
  padding-bottom: 20rpx;
}

.app-title {
  font-size: 48rpx;
  font-weight: 700;
  color: #fff;
}

.app-subtitle {
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.6);
  margin-top: 8rpx;
}

.result-toast {
  text-align: center;
  margin: 16rpx 0;
}

.toast-text {
  font-size: 28rpx;
  padding: 12rpx 32rpx;
  border-radius: 40rpx;
  display: inline-block;
}

.toast-text.success {
  background: #e8f5e9;
  color: #2e7d32;
}

.toast-text.error {
  background: #fce4ec;
  color: #c62828;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 30rpx 0 16rpx;
}

.section-title {
  font-size: 34rpx;
  font-weight: 700;
  color: #2d2d2d;
}

.filter-tabs {
  display: flex;
  gap: 12rpx;
}

.filter-tab {
  font-size: 24rpx;
  color: #888;
  padding: 4rpx 16rpx;
  border-radius: 20rpx;
  background: #f0f0f0;
}

.filter-tab.active {
  color: #fff;
  background: #6c63ff;
}

.card-list {
  padding-bottom: 40rpx;
}

.empty-state {
  text-align: center;
  padding: 100rpx 0;
}

.empty-icon {
  font-size: 80rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #888;
  margin-top: 20rpx;
  display: block;
}

.empty-hint {
  font-size: 26rpx;
  color: #bbb;
  margin-top: 8rpx;
}

.loading-more {
  text-align: center;
  padding: 20rpx;
  color: #888;
  font-size: 26rpx;
}
</style>
```

---

### Task B7: Detail page

**Files:**
- Modify: `frontend/pages/detail/detail.vue`

- [ ] **Step 1: Write detail page**

Write `frontend/pages/detail/detail.vue`:
```vue
<template>
  <view class="page-detail">
    <view class="detail-card" v-if="card">
      <view class="detail-header">
        <view :class="['type-badge', card.card_type]">
          {{ typeLabel }}
        </view>
        <view class="header-actions">
          <text class="action-btn" @click="startEdit">编辑</text>
          <text class="action-btn delete" @click="confirmDelete">删除</text>
        </view>
      </view>

      <text class="detail-title">{{ card.title }}</text>

      <text class="detail-text" v-if="card.detail">{{ card.detail }}</text>

      <view class="detail-tags" v-if="card.tags && card.tags.length">
        <text class="tag" v-for="tag in card.tags" :key="tag">{{ tag }}</text>
      </view>

      <view class="detail-raw">
        <text class="raw-label">原始语音文字</text>
        <text class="raw-text">{{ card.raw_text }}</text>
      </view>

      <view class="detail-meta">
        <text>录音时长: {{ card.duration_sec }}秒</text>
        <text>创建时间: {{ formatTime(card.created_at) }}</text>
      </view>
    </view>

    <!-- Edit modal -->
    <view class="modal-overlay" v-if="editing" @click="cancelEdit">
      <view class="modal-content" @click.stop>
        <text class="modal-title">编辑卡片</text>

        <view class="form-group">
          <text class="form-label">类型</text>
          <picker :value="editTypeIndex" :range="typeOptions" @change="onTypeChange">
            <text class="picker-value">{{ typeOptions[editTypeIndex] }}</text>
          </picker>
        </view>

        <view class="form-group">
          <text class="form-label">标题</text>
          <input class="form-input" v-model="editTitle" placeholder="输入标题" />
        </view>

        <view class="form-group">
          <text class="form-label">详情</text>
          <textarea class="form-textarea" v-model="editDetail" placeholder="输入详情" />
        </view>

        <view class="form-group">
          <text class="form-label">标签（逗号分隔）</text>
          <input class="form-input" v-model="editTagsStr" placeholder="标签1,标签2" />
        </view>

        <view class="modal-actions">
          <text class="modal-btn cancel" @click="cancelEdit">取消</text>
          <text class="modal-btn save" @click="saveEdit">保存</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script>
import { api } from '../../utils/api'

export default {
  data() {
    return {
      card: null,
      editing: false,
      editTitle: '',
      editDetail: '',
      editTypeIndex: 0,
      editTagsStr: '',
      typeOptions: ['todo', 'idea', 'note']
    }
  },

  computed: {
    typeLabel() {
      const labels = { todo: '待办', idea: '灵感', note: '笔记' }
      return labels[this.card?.card_type] || '笔记'
    }
  },

  onLoad(options) {
    if (options.id) {
      this.loadCard(options.id)
    }
  },

  methods: {
    async loadCard(id) {
      try {
        const result = await api.getCard(id)
        this.card = result.data
      } catch (err) {
        uni.showToast({ title: '加载失败', icon: 'none' })
      }
    },

    formatTime(isoStr) {
      if (!isoStr) return ''
      const d = new Date(isoStr)
      return d.toLocaleString('zh-CN')
    },

    startEdit() {
      if (!this.card) return
      this.editTitle = this.card.title
      this.editDetail = this.card.detail
      this.editTypeIndex = this.typeOptions.indexOf(this.card.card_type)
      if (this.editTypeIndex < 0) this.editTypeIndex = 2
      this.editTagsStr = (this.card.tags || []).join(', ')
      this.editing = true
    },

    cancelEdit() {
      this.editing = false
    },

    onTypeChange(e) {
      this.editTypeIndex = e.detail.value
    },

    async saveEdit() {
      try {
        const tags = this.editTagsStr
          .split(',')
          .map(t => t.trim())
          .filter(Boolean)

        const result = await api.updateCard(this.card.id, {
          card_type: this.typeOptions[this.editTypeIndex],
          title: this.editTitle,
          detail: this.editDetail,
          tags
        })

        this.card = result.data
        this.editing = false
        uni.showToast({ title: '保存成功', icon: 'success' })
      } catch (err) {
        uni.showToast({ title: '保存失败', icon: 'none' })
      }
    },

    confirmDelete() {
      uni.showModal({
        title: '确认删除',
        content: '确定要删除这张卡片吗？',
        success: async (res) => {
          if (res.confirm) {
            try {
              await api.deleteCard(this.card.id)
              uni.showToast({ title: '已删除', icon: 'success' })
              setTimeout(() => uni.navigateBack(), 1000)
            } catch (err) {
              uni.showToast({ title: '删除失败', icon: 'none' })
            }
          }
        }
      })
    }
  }
}
</script>

<style scoped>
.page-detail {
  min-height: 100vh;
  padding: 30rpx;
  background: #f5f6fa;
}

.detail-card {
  background: #fff;
  border-radius: 20rpx;
  padding: 32rpx;
  box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06);
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24rpx;
}

.type-badge {
  padding: 8rpx 20rpx;
  border-radius: 8rpx;
  font-size: 24rpx;
  font-weight: 600;
  color: #fff;
}

.type-badge.todo { background: #6c63ff; }
.type-badge.idea { background: #f39c12; }
.type-badge.note { background: #95a5a6; }

.header-actions {
  display: flex;
  gap: 16rpx;
}

.action-btn {
  font-size: 26rpx;
  color: #6c63ff;
  padding: 8rpx 16rpx;
}

.action-btn.delete { color: #ff4757; }

.detail-title {
  font-size: 40rpx;
  font-weight: 700;
  color: #2d2d2d;
  display: block;
  line-height: 1.4;
}

.detail-text {
  font-size: 30rpx;
  color: #555;
  margin-top: 16rpx;
  display: block;
  line-height: 1.6;
}

.detail-tags {
  display: flex;
  gap: 12rpx;
  margin-top: 20rpx;
  flex-wrap: wrap;
}

.tag {
  font-size: 22rpx;
  color: #6c63ff;
  background: #f0eeff;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
}

.detail-raw {
  margin-top: 32rpx;
  padding: 20rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
}

.raw-label {
  font-size: 24rpx;
  color: #999;
  display: block;
  margin-bottom: 8rpx;
}

.raw-text {
  font-size: 26rpx;
  color: #666;
  line-height: 1.5;
}

.detail-meta {
  margin-top: 24rpx;
  display: flex;
  gap: 24rpx;
  font-size: 22rpx;
  color: #aaa;
}

/* Edit Modal */
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.modal-content {
  background: #fff;
  border-radius: 20rpx;
  padding: 40rpx;
  width: 80%;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-title {
  font-size: 36rpx;
  font-weight: 700;
  margin-bottom: 30rpx;
  display: block;
}

.form-group { margin-bottom: 24rpx; }
.form-label {
  font-size: 26rpx;
  color: #666;
  display: block;
  margin-bottom: 8rpx;
}

.form-input {
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
  width: 100%;
  box-sizing: border-box;
}

.form-textarea {
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
  width: 100%;
  height: 160rpx;
  box-sizing: border-box;
}

.picker-value {
  display: block;
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
}

.modal-actions {
  display: flex;
  gap: 20rpx;
  margin-top: 32rpx;
}

.modal-btn {
  flex: 1;
  text-align: center;
  padding: 20rpx;
  border-radius: 12rpx;
  font-size: 30rpx;
  font-weight: 600;
}

.modal-btn.cancel {
  background: #f0f0f0;
  color: #666;
}

.modal-btn.save {
  background: #6c63ff;
  color: #fff;
}
</style>
```

---

### Task B8: .gitignore + final touches

**Files:**
- Create: `.gitignore`

- [ ] **Step 1: Write .gitignore**

Write `project_c_voice_app/.gitignore`:
```gitignore
# Dependencies
backend/vendor/
frontend/node_modules/
frontend/unpackage/

# Build output
backend/cmd/server/server.exe
backend/cmd/server/server

# Data
backend/data/
*.db

# IDE
.idea/
.vscode/
*.swp
*.swo

# Environment
.env
*.local

# OS
.DS_Store
Thumbs.db
```

- [ ] **Step 2: Final build & test verification**

```bash
cd /c/f/cursor_workspace/AI_project/project_c_voice_app/backend
go build ./cmd/server/
go test ./... -count=1
```

---

## Self-Review Checklist

**1. Spec coverage:**
- ✅ 录音: `uni.getRecorderManager()` → recorder.js (Task B2)
- ✅ 格式 AAC/MP3 @ 16kHz → recorder.js start() config
- ✅ STT (Groq Whisper) → service/stt.go (Task A4)
- ✅ LLM (DeepSeek) → service/llm.go (Task A5)
- ✅ REST POST /api/v1/transcribe → handler/transcribe.go (Task A6)
- ✅ CRUD cards → handler/card.go (Task A7)
- ✅ SQLite 持久化 + 自动迁移 → model/db.go + model/card.go (Task A2-A3)
- ✅ 音频按日期分区存储 → transcribe.go savePath
- ✅ LLM 失败降级只返回 raw_text → transcribe.go Structure() error branch
- ✅ 错误代码表 → response/json.go + handler error calls
- ✅ 前端状态机 (idle/recording/uploading/processing) → record-button.vue + index.vue

**2. Placeholder scan:** No "TBD", "TODO", or incomplete code blocks.

**3. Type consistency:** All struct fields, API response shapes, and DB column types match between tasks.

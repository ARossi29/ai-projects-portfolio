# AI Knowledge Base Q&A — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:dispatching-parallel-agents to implement this plan. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build an enterprise AI Knowledge Base Q&A web app with Vue 3 frontend, Go backend, RAG retrieval, DeepSeek streaming, and Markdown typewriter effect.

**Architecture:** Vue 3 (Vite) → SSE POST → Go (Gin) → Service orchestration → Retriever (cosine similarity) + LLM Client (DeepSeek streaming) → streamed back. Multi-turn conversation via in-memory session.

**Tech Stack:** Vue 3 (Composition API + TypeScript) + Vite, Go + Gin, DeepSeek API, marked + highlight.js

---

## Parallel Execution Map

The plan splits into **two independent tracks** that can run simultaneously, plus a final integration phase:

```
[Backend Track (Go)]          [Frontend Track (Vue 3)]
      │                               │
  Task 1: Foundation            Task 6: Foundation
  Task 2: CORS + main.go        Task 7: ChatMessage + ChatInput
  Task 3: Retriever module      Task 8: useChat + ChatWindow + App
  Task 4: LLM Client module
  Task 5: Chat Service
      │                               │
      └───────────┬───────────────────┘
                  │
           Task 9: Integration
```

**Parallel dispatch strategy:**
- **Subagent A:** Tasks 1 → 2 → 3 → 4 → 5 (sequential within the track)
- **Subagent B:** Tasks 6 → 7 → 8 (sequential within the track)
- **Subagent C (after A+B):** Task 9

Within each track, tasks must run sequentially (each depends on previous), but Track A and Track B have **zero dependencies** on each other.

---

## Track A: Backend (Go + Gin)

### Task 1: Backend Foundation — go.mod, Types, Config

**Files:**
- Create: `backend/go.mod`
- Create: `backend/.env.example`
- Create: `backend/config/config.go`
- Create: `backend/model/types.go`
- Create: `backend/go.sum` (via `go mod tidy`)

- [ ] **Step 1: Initialize Go module and create go.mod**

Run `cd backend && go mod init ai-knowledge-qa`

- [ ] **Step 2: Create `.env.example`**

Write `backend/.env.example`:
```
DEEPSEEK_API_KEY=sk-your-key-here
DEEPSEEK_BASE_URL=https://api.deepseek.com
LISTEN_ADDR=:8080
ALLOWED_ORIGIN=http://localhost:5173
```

- [ ] **Step 3: Create config/config.go**

Write `backend/config/config.go`:
```go
package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	DeepSeekAPIKey string
	DeepSeekBaseURL string
	ListenAddr      string
	AllowedOrigin   string
}

func Load() *Config {
	_ = godotenv.Load() // ignore missing .env
	return &Config{
		DeepSeekAPIKey:  getEnv("DEEPSEEK_API_KEY", ""),
		DeepSeekBaseURL: getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		ListenAddr:      getEnv("LISTEN_ADDR", ":8080"),
		AllowedOrigin:   getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

- [ ] **Step 4: Create model/types.go**

Write `backend/model/types.go`:
```go
package model

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Question  string `json:"question"`
	SessionID string `json:"session_id"`
}

type TokenEvent struct {
	Token string `json:"token"`
}

type ErrorEvent struct {
	Error string `json:"error"`
}

type Session struct {
	ID      string
	History []Message
}
```

- [ ] **Step 5: Install dependencies and generate go.sum**

Run: `cd backend && go get github.com/gin-gonic/gin && go get github.com/joho/godotenv && go mod tidy`

Expected: `go.mod` updated with dependencies, `go.sum` created.

- [ ] **Step 6: Verify build**

Run: `cd backend && go build ./...`
Expected: exits with no errors.

- [ ] **Step 7: Commit**

```bash
git add backend/go.mod backend/go.sum backend/config/config.go backend/model/types.go backend/.env.example
git commit -m "feat(backend): scaffold Go module with config and types"
```

---

### Task 2: CORS Middleware + main.go Entry Point

**Files:**
- Create: `backend/main.go`
- Modify: `backend/go.mod` (already done)

- [ ] **Step 1: Create main.go with CORS middleware and placeholder route**

Write `backend/main.go`:
```go
package main

import (
	"log"
	"ai-knowledge-qa/config"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	r := gin.Default()

	r.Use(corsMiddleware(cfg.AllowedOrigin))

	r.POST("/api/chat", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"}) // placeholder, replaced in Task 5
	})

	log.Printf("Server starting on %s", cfg.ListenAddr)
	r.Run(cfg.ListenAddr)
}

func corsMiddleware(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 2: Verify build**

Run: `cd backend && go build ./...`
Expected: exits with no errors.

- [ ] **Step 3: Commit**

```bash
git add backend/main.go
git commit -m "feat(backend): add CORS middleware and main entry point"
```

---

### Task 3: Retriever Module — Mock Vector + Cosine Similarity

**Files:**
- Create: `backend/retriever/retriever.go`
- Create: `backend/retriever/retriever_test.go`

- [ ] **Step 1: Write failing test**

Write `backend/retriever/retriever_test.go`:
```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./retriever/ -v`
Expected: FAIL with compile error (package not found)

- [ ] **Step 3: Write implementation**

Write `backend/retriever/retriever.go`:
```go
package retriever

import (
	"context"
	"math"
	"sort"
)

type Document struct {
	ID      string
	Content string
	Vector  []float64
}

type Retriever struct {
	documents []Document
}

func New() *Retriever {
	return &Retriever{
		documents: knowledgeBase(),
	}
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

// mockEmbed generates a deterministic mock embedding vector based on word presence.
// Dimension: 8. Simple bag-of-words approach: each known word maps to a dimension index.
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
	for word, idx := range keywords {
		if contains(text, word) {
			vec[idx] = 1.0
		}
	}
	return vec
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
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

// knowledgeBase returns pre-defined enterprise documents with mock vectors.
func knowledgeBase() []Document {
	return []Document{
		{
			ID:      "1",
			Content: "公司年假政策：员工入职满一年后可享受每年5天带薪年假。满十年可享受10天，满二十年可享受15天。年假需提前3个工作日通过HR系统申请。",
			Vector:  []float64{1, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			ID:      "2",
			Content: "薪资发放规定：每月15日发放上月工资。如遇节假日则提前至最近工作日。工资单可通过企业微信查看。",
			Vector:  []float64{0, 1, 0, 0, 0, 0, 0, 0},
		},
		{
			ID:      "3",
			Content: "入职流程：新员工入职当天需携带身份证、学历证明原件到HR部门报到。入职当天签订劳动合同，领取办公设备。新员工试用期为3-6个月。",
			Vector:  []float64{0, 0, 1, 0, 0, 0, 0, 0},
		},
		{
			ID:      "4",
			Content: "社保与公积金：公司为全体员工缴纳五险一金。缴费基数为员工上年度月平均工资。住房公积金缴存比例为个人和公司各12%。",
			Vector:  []float64{0, 0, 0, 1, 0, 0, 0, 0},
		},
		{
			ID:      "5",
			Content: "费用报销流程：报销需在发生日起30天内提交。5000元以下由部门经理审批，5000元以上需总经理审批。发票需为增值税专用发票。",
			Vector:  []float64{0, 0, 0, 0, 1, 0, 0, 0},
		},
		{
			ID:      "6",
			Content: "加班管理规定：工作日加班按1.5倍工资计算，休息日加班按2倍计算，法定节假日加班按3倍计算。加班需提前申请并经主管批准。",
			Vector:  []float64{0, 0, 0, 0, 0, 1, 0, 0},
		},
		{
			ID:      "7",
			Content: "培训发展计划：公司每年为员工提供不少于40小时的培训。包括入职培训、岗位技能培训和管理能力培训。员工可申请外部培训费用报销。",
			Vector:  []float64{0, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			ID:      "8",
			Content: "绩效考核制度：绩效考核每季度进行一次。考核结果分为S/A/B/C四个等级。连续两次C级将进入绩效改进计划。年度优秀员工可获得额外奖金。",
			Vector:  []float64{0, 0, 0, 0, 0, 0, 0, 1},
		},
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test ./retriever/ -v`
Expected: PASS (both TestRetrieverQuery and TestCosineSimilarity)

- [ ] **Step 5: Commit**

```bash
git add backend/retriever/retriever.go backend/retriever/retriever_test.go
git commit -m "feat(backend): add RAG retriever with mock vectors and cosine similarity"
```

---

### Task 4: LLM Client Module — DeepSeek API Streaming

**Files:**
- Create: `backend/llm/deepseek.go`

- [ ] **Step 1: Write failing test**

Write `backend/llm/deepseek_test.go`:
```go
package llm

import (
	"context"
	"testing"
	"ai-knowledge-qa/config"
)

func TestStreamChat_NoAPIKey(t *testing.T) {
	cfg := &config.Config{
		DeepSeekAPIKey:  "",
		DeepSeekBaseURL: "https://api.deepseek.com",
	}
	client := NewDeepSeekClient(cfg)

	messages := []ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	tokenCh, errCh := client.StreamChat(context.Background(), messages)
	
	// Should get an error immediately since no API key
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatal("expected error for empty API key")
		}
	case <-tokenCh:
		t.Fatal("expected error, got token")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd backend && go test ./llm/ -v`
Expected: FAIL (package not found)

- [ ] **Step 3: Write implementation**

Write `backend/llm/deepseek.go`:
```go
package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"ai-knowledge-qa/config"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatStreamResponse struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

func NewDeepSeekClient(cfg *config.Config) *Client {
	return &Client{
		apiKey:  cfg.DeepSeekAPIKey,
		baseURL: cfg.DeepSeekBaseURL,
		http:    &http.Client{},
	}
}

func (c *Client) StreamChat(ctx context.Context, messages []ChatMessage) (<-chan string, <-chan error) {
	tokenCh := make(chan string)
	errCh := make(chan error, 1)

	go func() {
		defer close(tokenCh)
		defer close(errCh)

		if c.apiKey == "" {
			errCh <- fmt.Errorf("DEEPSEEK_API_KEY is not set")
			return
		}

		body := chatRequest{
			Model:    "deepseek-chat",
			Messages: messages,
			Stream:   true,
		}

		bodyBytes, _ := json.Marshal(body)
		req, err := http.NewRequestWithContext(ctx, "POST",
			c.baseURL+"/chat/completions",
			bytes.NewReader(bodyBytes))
		if err != nil {
			errCh <- fmt.Errorf("failed to create request: %w", err)
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.apiKey)

		resp, err := c.http.Do(req)
		if err != nil {
			errCh <- fmt.Errorf("API request failed: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			bodyBytes, _ := io.ReadAll(resp.Body)
			errCh <- fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(bodyBytes))
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}

			var streamResp chatStreamResponse
			if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
				continue
			}

			if len(streamResp.Choices) > 0 {
				token := streamResp.Choices[0].Delta.Content
				if token != "" {
					select {
					case tokenCh <- token:
					case <-ctx.Done():
						return
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			errCh <- fmt.Errorf("stream read error: %w", err)
		}
	}()

	return tokenCh, errCh
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd backend && go test ./llm/ -v`
Expected: PASS (test validates empty API key path)

- [ ] **Step 5: Commit**

```bash
git add backend/llm/deepseek.go backend/llm/deepseek_test.go
git commit -m "feat(backend): add DeepSeek API streaming client"
```

---

### Task 5: Chat Service — Orchestration + Session Management

**Files:**
- Create: `backend/service/chat.go`

- [ ] **Step 1: Write the implementation**

Write `backend/service/chat.go`:
```go
package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"ai-knowledge-qa/config"
	"ai-knowledge-qa/llm"
	"ai-knowledge-qa/model"
	"ai-knowledge-qa/retriever"
)

const maxHistoryRounds = 10

type ChatService struct {
	retriever  *retriever.Retriever
	llmClient  *llm.Client
	sessions   sync.Map
}

func NewChatService(cfg *config.Config) *ChatService {
	return &ChatService{
		retriever: retriever.New(),
		llmClient: llm.NewDeepSeekClient(cfg),
	}
}

func (s *ChatService) Process(ctx context.Context, req model.ChatRequest) (<-chan string, <-chan error) {
	tokenCh := make(chan string)
	errCh := make(chan error, 1)

	go func() {
		defer close(tokenCh)
		defer close(errCh)

		// Get or create session
		session := s.getOrCreateSession(req.SessionID)
		session.History = append(session.History, model.Message{Role: "user", Content: req.Question})

		// RAG retrieval
		contextDocs, err := s.retriever.Query(ctx, req.Question, 3)
		if err != nil {
			errCh <- fmt.Errorf("知识库检索失败: %w", err)
			return
		}

		// Build prompt messages
		messages := s.buildMessages(session.History, contextDocs)

		// Convert to LLM message format
		llmMessages := make([]llm.ChatMessage, len(messages))
		for i, m := range messages {
			llmMessages[i] = llm.ChatMessage{Role: m.Role, Content: m.Content}
		}

		// Call LLM
		deepseekCh, deepseekErrCh := s.llmClient.StreamChat(ctx, llmMessages)

		// Collect full response for history
		var fullResponse strings.Builder

		// Forward tokens
		for token := range deepseekCh {
			fullResponse.WriteString(token)
			select {
			case tokenCh <- token:
			case <-ctx.Done():
				return
			}
		}

		// Check for errors
		if err := <-deepseekErrCh; err != nil {
			errCh <- fmt.Errorf("大模型调用失败: %w", err)
			return
		}

		// Save assistant response to history
		session.History = append(session.History, model.Message{
			Role:    "assistant",
			Content: fullResponse.String(),
		})

		// Trim history to max rounds
		s.trimHistory(session)
	}()

	return tokenCh, errCh
}

func (s *ChatService) buildMessages(history []model.Message, contextDocs []string) []model.Message {
	var messages []model.Message

	// System prompt with RAG context
	systemPrompt := "你是企业知识库助手，请基于以下参考资料回答问题。如果参考资料不足以回答问题，请如实告知。\n\n"
	if len(contextDocs) > 0 {
		systemPrompt += "参考资料：\n"
		for i, doc := range contextDocs {
			systemPrompt += fmt.Sprintf("%d. %s\n", i+1, doc)
		}
	}
	messages = append(messages, model.Message{Role: "system", Content: systemPrompt})

	// Conversation history
	start := 0
	if len(history) > maxHistoryRounds*2 {
		start = len(history) - maxHistoryRounds*2
	}
	messages = append(messages, history[start:]...)

	return messages
}

func (s *ChatService) getOrCreateSession(id string) *model.Session {
	if session, ok := s.sessions.Load(id); ok {
		return session.(*model.Session)
	}
	session := &model.Session{ID: id}
	s.sessions.Store(id, session)
	return session
}

func (s *ChatService) trimHistory(session *model.Session) {
	if len(session.History) > maxHistoryRounds*2+1 {
		// Keep system prompt (first message) + recent history
		kept := make([]model.Message, 0, maxHistoryRounds*2+1)
		kept = append(kept, session.History[0]) // system prompt
		start := len(session.History) - maxHistoryRounds*2
		kept = append(kept, session.History[start:]...)
		session.History = kept
	}
}
```

- [ ] **Step 2: Verify build**

Run: `cd backend && go build ./...`
Expected: exits with no errors.

- [ ] **Step 3: Commit**

```bash
git add backend/service/chat.go
git commit -m "feat(backend): add chat service with RAG orchestration and session management"
```

---

### Task 6: HTTP Handler — SSE Endpoint + Wire Up main.go

**Files:**
- Create: `backend/handler/chat.go`
- Modify: `backend/main.go` (replace placeholder route)

- [ ] **Step 1: Create the SSE handler**

Write `backend/handler/chat.go`:
```go
package handler

import (
	"fmt"
	"io"
	"net/http"
	"ai-knowledge-qa/model"
	"ai-knowledge-qa/service"
	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	svc *service.ChatService
}

func NewChatHandler(svc *service.ChatService) *ChatHandler {
	return &ChatHandler{svc: svc}
}

func (h *ChatHandler) HandleSSE(c *gin.Context) {
	// Parse request body
	var req model.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.Question == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "question is required"})
		return
	}

	ctx := c.Request.Context()

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// Process via service
	tokenCh, errCh := h.svc.Process(ctx, req)

	// Stream tokens
	for {
		select {
		case token, ok := <-tokenCh:
			if !ok {
				// Channel closed normally
				fmt.Fprintf(c.Writer, "event: done\ndata: [DONE]\n\n")
				c.Writer.Flush()
				return
			}
			fmt.Fprintf(c.Writer, "event: token\ndata: {\"token\":%q}\n\n", token)
			c.Writer.Flush()

		case err := <-errCh:
			fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\":%q}\n\n", err.Error())
			c.Writer.Flush()
			return

		case <-ctx.Done():
			return
		}
	}
}
```

- [ ] **Step 2: Update main.go to wire the real handler**

Edit `backend/main.go` (`POST /api/chat` route) — replace the placeholder handler:
```go
package main

import (
	"log"
	"ai-knowledge-qa/config"
	"ai-knowledge-qa/handler"
	"ai-knowledge-qa/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	r := gin.Default()
	r.Use(corsMiddleware(cfg.AllowedOrigin))

	svc := service.NewChatService(cfg)
	chatHandler := handler.NewChatHandler(svc)

	r.POST("/api/chat", chatHandler.HandleSSE)

	log.Printf("Server starting on %s", cfg.ListenAddr)
	r.Run(cfg.ListenAddr)
}

func corsMiddleware(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
```

- [ ] **Step 3: Verify build**

Run: `cd backend && go build ./...`
Expected: exits with no errors.

- [ ] **Step 4: Commit**

```bash
git add backend/handler/chat.go backend/main.go
git commit -m "feat(backend): add SSE streaming handler and wire up main.go"
```

---

## Track B: Frontend (Vue 3 + TypeScript)

### Task 7: Frontend Foundation — Vite + Vue 3 + Dependencies + Config

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/tsconfig.json`
- Create: `frontend/tsconfig.node.json`
- Create: `frontend/index.html`
- Create: `frontend/src/main.ts`
- Create: `frontend/src/style.css`
- Create: `frontend/src/types/index.ts`
- Create: `frontend/env.d.ts`

- [ ] **Step 1: Create package.json**

Write `frontend/package.json`:
```json
{
  "name": "ai-knowledge-qa-frontend",
  "private": true,
  "version": "0.1.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vue-tsc --noEmit && vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.5.0",
    "marked": "^15.0.0",
    "highlight.js": "^11.11.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.2.0",
    "typescript": "~5.7.0",
    "vite": "^6.2.0",
    "vue-tsc": "^2.2.0"
  }
}
```

- [ ] **Step 2: Create vite.config.ts**

Write `frontend/vite.config.ts`:
```typescript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
```

- [ ] **Step 3: Create tsconfig.json**

Write `frontend/tsconfig.json`:
```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "module": "ESNext",
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "preserve",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src/**/*.ts", "src/**/*.tsx", "src/**/*.vue", "env.d.ts"]
}
```

- [ ] **Step 4: Create tsconfig.node.json**

Write `frontend/tsconfig.node.json`:
```json
{
  "compilerOptions": {
    "target": "ES2022",
    "lib": ["ES2023"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true
  },
  "include": ["vite.config.ts"]
}
```

- [ ] **Step 5: Create env.d.ts**

Write `frontend/env.d.ts`:
```typescript
/// <reference types="vite/client" />
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}
```

- [ ] **Step 6: Create index.html**

Write `frontend/index.html`:
```html
<!DOCTYPE html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>AI 知识库问答助手</title>
  </head>
  <body>
    <div id="app"></div>
    <script type="module" src="/src/main.ts"></script>
  </body>
</html>
```

- [ ] **Step 7: Create src/main.ts**

Write `frontend/src/main.ts`:
```typescript
import { createApp } from 'vue'
import App from './App.vue'
import './style.css'

createApp(App).mount('#app')
```

- [ ] **Step 8: Create src/types/index.ts**

Write `frontend/src/types/index.ts`:
```typescript
export interface Message {
  role: 'user' | 'assistant' | 'system'
  content: string
}

export interface ChatRequest {
  question: string
  session_id: string
}
```

- [ ] **Step 9: Create src/style.css**

Write `frontend/src/style.css`:
```css
:root {
  --color-bg: #f5f5f5;
  --color-surface: #ffffff;
  --color-primary: #2563eb;
  --color-primary-hover: #1d4ed8;
  --color-text: #1f2937;
  --color-text-secondary: #6b7280;
  --color-border: #e5e7eb;
  --color-user-bg: #eff6ff;
  --color-assistant-bg: #f9fafb;
  --radius: 12px;
  --max-width: 800px;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: var(--color-bg);
  color: var(--color-text);
  height: 100vh;
}

#app {
  height: 100vh;
  display: flex;
  flex-direction: column;
}
```

- [ ] **Step 10: Install dependencies**

Run: `cd frontend && npm install`
Expected: `node_modules` created, `package-lock.json` generated.

- [ ] **Step 11: Verify dev server starts**

Run: `cd frontend && npx vite --host 0.0.0.0` (run in background, stop after seeing startup message)
Expected: Vite dev server starts on localhost:5173

- [ ] **Step 12: Commit**

```bash
git add frontend/package.json frontend/package-lock.json frontend/vite.config.ts frontend/tsconfig.json frontend/tsconfig.node.json frontend/index.html frontend/env.d.ts frontend/src/main.ts frontend/src/types/index.ts frontend/src/style.css
git commit -m "feat(frontend): scaffold Vue 3 + Vite project with types and styles"
```

---

### Task 8: Frontend Components — ChatMessage + ChatInput

**Files:**
- Create: `frontend/src/components/ChatMessage.vue`
- Create: `frontend/src/components/ChatInput.vue`

- [ ] **Step 1: Create ChatMessage.vue**

Write `frontend/src/components/ChatMessage.vue`:
```vue
<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github.css'

marked.setOptions({
  highlight(code: string, lang: string) {
    const language = hljs.getLanguage(lang) ? lang : ''
    if (language) {
      return hljs.highlight(code, { language }).value
    }
    return hljs.highlightAuto(code).value
  },
})

const props = defineProps<{
  content: string
  role: 'user' | 'assistant'
}>()

const renderedHTML = computed(() => {
  if (!props.content) return ''
  return marked.parse(props.content, { async: false }) as string
})
</script>

<template>
  <div :class="['message', role]">
    <div class="avatar">
      {{ role === 'user' ? 'U' : 'AI' }}
    </div>
    <div class="bubble">
      <div v-if="role === 'user'" class="text-plain">{{ content }}</div>
      <div v-else class="text-markdown" v-html="renderedHTML"></div>
    </div>
  </div>
</template>

<style scoped>
.message {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  max-width: var(--max-width);
  margin-left: auto;
  margin-right: auto;
  width: 100%;
  padding: 0 16px;
}

.message.user {
  flex-direction: row-reverse;
}

.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  flex-shrink: 0;
}

.message.user .avatar {
  background: var(--color-primary);
  color: white;
}

.message.assistant .avatar {
  background: #10b981;
  color: white;
}

.bubble {
  max-width: 75%;
  padding: 12px 16px;
  border-radius: var(--radius);
  line-height: 1.6;
  font-size: 15px;
}

.message.user .bubble {
  background: var(--color-user-bg);
  border-bottom-right-radius: 4px;
}

.message.assistant .bubble {
  background: var(--color-assistant-bg);
  border: 1px solid var(--color-border);
  border-bottom-left-radius: 4px;
}

.text-markdown :deep(pre) {
  background: #1e293b;
  color: #e2e8f0;
  padding: 16px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 8px 0;
  font-size: 14px;
}

.text-markdown :deep(code) {
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 14px;
}

.text-markdown :deep(p code) {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  color: #e11d48;
}

.text-markdown :deep(pre code) {
  background: none;
  padding: 0;
  color: inherit;
}

.text-markdown :deep(h1), .text-markdown :deep(h2), .text-markdown :deep(h3) {
  margin: 16px 0 8px;
}

.text-markdown :deep(p) {
  margin: 8px 0;
}

.text-markdown :deep(ul), .text-markdown :deep(ol) {
  padding-left: 24px;
  margin: 8px 0;
}

.text-markdown :deep(blockquote) {
  border-left: 4px solid var(--color-primary);
  padding-left: 12px;
  color: var(--color-text-secondary);
  margin: 8px 0;
}

.text-markdown :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 8px 0;
}

.text-markdown :deep(th), .text-markdown :deep(td) {
  border: 1px solid var(--color-border);
  padding: 8px 12px;
  text-align: left;
}

.text-markdown :deep(th) {
  background: #f1f5f9;
  font-weight: 600;
}
</style>
```

- [ ] **Step 2: Create ChatInput.vue**

Write `frontend/src/components/ChatInput.vue`:
```vue
<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  disabled: boolean
}>()

const emit = defineEmits<{
  send: [question: string]
}>()

const input = ref('')

function handleSend() {
  const text = input.value.trim()
  if (!text || props.disabled) return
  emit('send', text)
  input.value = ''
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    handleSend()
  }
}
</script>

<template>
  <div class="input-area">
    <div class="input-wrapper">
      <textarea
        v-model="input"
        :disabled="disabled"
        placeholder="输入你的问题..."
        rows="1"
        @keydown="onKeydown"
        @input="$event.target.style.height = 'auto'; $event.target.style.height = $event.target.scrollHeight + 'px'"
      />
      <button
        class="send-btn"
        :disabled="disabled || !input.trim()"
        @click="handleSend"
      >
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M22 2L11 13M22 2l-7 20-4-9-9-4 20-7z"/>
        </svg>
      </button>
    </div>
    <p v-if="disabled" class="hint">AI 正在生成回答...</p>
  </div>
</template>

<style scoped>
.input-area {
  border-top: 1px solid var(--color-border);
  background: var(--color-surface);
  padding: 16px;
}

.input-wrapper {
  max-width: var(--max-width);
  margin: 0 auto;
  display: flex;
  gap: 8px;
  align-items: flex-end;
  background: var(--color-bg);
  border: 1px solid var(--color-border);
  border-radius: var(--radius);
  padding: 8px 12px;
}

.input-wrapper:focus-within {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
}

textarea {
  flex: 1;
  border: none;
  background: transparent;
  font-size: 15px;
  line-height: 1.5;
  resize: none;
  outline: none;
  font-family: inherit;
  color: var(--color-text);
  max-height: 200px;
}

textarea:disabled {
  opacity: 0.6;
}

.send-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: none;
  background: var(--color-primary);
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background 0.2s;
}

.send-btn:hover:not(:disabled) {
  background: var(--color-primary-hover);
}

.send-btn:disabled {
  background: var(--color-border);
  cursor: not-allowed;
}

.hint {
  text-align: center;
  color: var(--color-text-secondary);
  font-size: 13px;
  margin-top: 8px;
}
</style>
```

- [ ] **Step 3: Verify TypeScript**

Run: `cd frontend && npx vue-tsc --noEmit`
Expected: exits with no errors.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/components/ChatMessage.vue frontend/src/components/ChatInput.vue
git commit -m "feat(frontend): add ChatMessage and ChatInput components"
```

---

### Task 9: useChat Composable + ChatWindow + App.vue

**Files:**
- Create: `frontend/src/composables/useChat.ts`
- Create: `frontend/src/components/ChatWindow.vue`
- Create: `frontend/src/App.vue`

- [ ] **Step 1: Create useChat.ts**

Write `frontend/src/composables/useChat.ts`:
```typescript
import { ref } from 'vue'
import type { Message } from '../types'

export function useChat() {
  const messages = ref<Message[]>([])
  const sessionId = ref(crypto.randomUUID())
  const isStreaming = ref(false)

  async function send(question: string) {
    messages.value.push({ role: 'user', content: question })

    const assistantMsg: Message = { role: 'assistant', content: '' }
    messages.value.push(assistantMsg)
    isStreaming.value = true

    try {
      const response = await fetch('/api/chat', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          question,
          session_id: sessionId.value,
        }),
      })

      if (!response.ok) {
        const errData = await response.json().catch(() => ({ error: '请求失败' }))
        assistantMsg.content = `**错误：** ${errData.error || response.statusText}`
        isStreaming.value = false
        return
      }

      const reader = response.body!.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const parts = buffer.split('\n\n')
        buffer = parts.pop() || ''

        for (const part of parts) {
          const lines = part.split('\n')
          let eventType = ''
          let dataLine = ''

          for (const line of lines) {
            if (line.startsWith('event:')) {
              eventType = line.slice(6).trim()
            } else if (line.startsWith('data:')) {
              dataLine = line.slice(5).trim()
            }
          }

          if (eventType === 'token' && dataLine) {
            try {
              const { token } = JSON.parse(dataLine)
              assistantMsg.content += token
            } catch {
              // skip malformed JSON
            }
          } else if (eventType === 'done') {
            isStreaming.value = false
          } else if (eventType === 'error' && dataLine) {
            try {
              const { error } = JSON.parse(dataLine)
              assistantMsg.content = `**错误：** ${error}`
            } catch {
              assistantMsg.content = '**错误：** 服务器返回异常'
            }
            isStreaming.value = false
          }
        }
      }
    } catch (err) {
      assistantMsg.content = `**网络错误：** ${err instanceof Error ? err.message : '连接失败，请检查网络'}`
    } finally {
      isStreaming.value = false
    }
  }

  function newSession() {
    sessionId.value = crypto.randomUUID()
    messages.value = []
  }

  return { messages, isStreaming, send, newSession }
}
```

- [ ] **Step 2: Create ChatWindow.vue**

Write `frontend/src/components/ChatWindow.vue`:
```vue
<script setup lang="ts">
import { nextTick, watch, ref } from 'vue'
import type { Message } from '../types'
import ChatMessage from './ChatMessage.vue'

const props = defineProps<{
  messages: Message[]
  isStreaming: boolean
}>()

const emit = defineEmits<{
  newSession: []
}>()

const bottomRef = ref<HTMLDivElement | null>(null)

watch(
  () => props.messages.length,
  async () => {
    await nextTick()
    bottomRef.value?.scrollIntoView({ behavior: 'smooth' })
  },
  { flush: 'post' }
)
</script>

<template>
  <div class="window">
    <div class="header">
      <h1>AI 知识库</h1>
      <button class="new-btn" :disabled="isStreaming" @click="emit('newSession')">
        新对话
      </button>
    </div>

    <div v-if="messages.length === 0" class="empty">
      <div class="empty-icon">💡</div>
      <h2>有什么可以帮助你的？</h2>
      <p>你可以询问关于公司制度、流程规范等方面的问题</p>
    </div>

    <div v-else class="messages">
      <ChatMessage
        v-for="(msg, i) in messages"
        :key="i"
        :content="msg.content"
        :role="msg.role as 'user' | 'assistant'"
      />
      <div ref="bottomRef" />
    </div>
  </div>
</template>

<style scoped>
.window {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface);
}

.header h1 {
  font-size: 18px;
  font-weight: 700;
}

.new-btn {
  padding: 6px 16px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: var(--color-surface);
  cursor: pointer;
  font-size: 14px;
  color: var(--color-text);
  transition: all 0.2s;
}

.new-btn:hover:not(:disabled) {
  background: var(--color-bg);
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.new-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px 0;
}

.empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--color-text-secondary);
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty h2 {
  font-size: 20px;
  color: var(--color-text);
  margin-bottom: 8px;
}

.empty p {
  font-size: 15px;
}
</style>
```

- [ ] **Step 3: Create App.vue**

Write `frontend/src/App.vue`:
```vue
<script setup lang="ts">
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat'

const { messages, isStreaming, send, newSession } = useChat()
</script>

<template>
  <ChatWindow
    :messages="messages"
    :is-streaming="isStreaming"
    @new-session="newSession"
  />
  <ChatInput
    :disabled="isStreaming"
    @send="send"
  />
</template>
```

- [ ] **Step 4: Verify build**

Run: `cd frontend && npx vue-tsc --noEmit && npx vite build`
Expected: exits with no errors, `frontend/dist/` created.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/composables/useChat.ts frontend/src/components/ChatWindow.vue frontend/src/App.vue
git commit -m "feat(frontend): add useChat SSE composable, ChatWindow, and App shell"
```

---

## Track C: Integration

### Task 10: End-to-End Verification

**Files:** None (verification only)

- [ ] **Step 1: Start the backend**

Run: `cd backend && set DEEPSEEK_API_KEY=sk-your-key && go run .`
Expected: `Server starting on :8080`

- [ ] **Step 2: Start the frontend** (in a separate terminal)

Run: `cd frontend && npx vite --host 0.0.0.0`
Expected: Vite dev server starts on localhost:5173

- [ ] **Step 3: Manual E2E test**

Open `http://localhost:5173` in browser and verify:
1. UI renders: header "AI 知识库", empty state message, input box
2. Type a question (e.g. "公司年假政策是什么？") → click send
3. Verify streaming typewriter effect: text appears token by token
4. Verify RAG context is injected: answer should reference annual leave policy
5. Verify Markdown rendering: if response contains code blocks, they are highlighted
6. Ask a follow-up ("具体怎么申请？") → verify multi-turn context (model remembers previous topic)
7. Click "新对话" → verify messages cleared, new session started
8. Send empty input → verify button is disabled
9. Test error: set invalid API key, restart backend, send question → verify error message displayed

- [ ] **Step 4: Commit any final fixes**

```bash
git add -A
git commit -m "chore: integration fixes after E2E verification"
```

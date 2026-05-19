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

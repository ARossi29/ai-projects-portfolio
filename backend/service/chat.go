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

func NewChatService(cfg *config.Config, r *retriever.Retriever) *ChatService {
	return &ChatService{
		retriever: r,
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

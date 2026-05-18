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

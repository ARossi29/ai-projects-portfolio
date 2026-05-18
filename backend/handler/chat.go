package handler

import (
	"fmt"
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

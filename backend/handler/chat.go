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

	// SSE headers — these disable intermediate buffering at every layer
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")  // nginx / reverse-proxy
	c.Writer.WriteHeader(http.StatusOK)

	// Flush headers immediately so the client sees 200 + SSE content-type
	c.Writer.Flush()

	// Go 1.20+ ResponseController — reliable flush across all http.RW implementations
	rc := http.NewResponseController(c.Writer)

	tokenCh, errCh := h.svc.Process(ctx, req)

	for {
		select {
		case token, ok := <-tokenCh:
			if !ok {
				fmt.Fprintf(c.Writer, "event: done\ndata: [DONE]\n\n")
				flushWithLog(rc)
				return
			}
			fmt.Fprintf(c.Writer, "event: token\ndata: {\"token\":%q}\n\n", token)
			flushWithLog(rc)

		case err := <-errCh:
			fmt.Fprintf(c.Writer, "event: error\ndata: {\"error\":%q}\n\n", err.Error())
			flushWithLog(rc)
			return

		case <-ctx.Done():
			return
		}
	}
}

func flushWithLog(rc *http.ResponseController) {
	if err := rc.Flush(); err != nil {
		// Log but don't abort — client may have disconnected
		fmt.Printf("sse flush error: %v\n", err)
	}
}

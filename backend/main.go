package main

import (
	"log"
	"ai-knowledge-qa/config"
	"ai-knowledge-qa/handler"
	"ai-knowledge-qa/retriever"
	"ai-knowledge-qa/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	r := gin.Default()
	r.Use(corsMiddleware(cfg.AllowedOrigin))

	// Load knowledge base from external JSON file
	rtr, err := retriever.New(cfg.KnowledgeBasePath)
	if err != nil {
		log.Fatalf("failed to load knowledge base: %v", err)
	}

	svc := service.NewChatService(cfg, rtr)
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

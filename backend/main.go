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

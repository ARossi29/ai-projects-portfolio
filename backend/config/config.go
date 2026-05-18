package config

import (
	"os"
	"github.com/joho/godotenv"
)

type Config struct {
	DeepSeekAPIKey    string
	DeepSeekBaseURL   string
	ListenAddr        string
	AllowedOrigin     string
	KnowledgeBasePath string
}

func Load() *Config {
	_ = godotenv.Load() // ignore missing .env
	return &Config{
		DeepSeekAPIKey:    getEnv("DEEPSEEK_API_KEY", ""),
		DeepSeekBaseURL:   getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		ListenAddr:        getEnv("LISTEN_ADDR", ":8080"),
		AllowedOrigin:     getEnv("ALLOWED_ORIGIN", "http://localhost:5173"),
		KnowledgeBasePath: getEnv("KNOWLEDGE_BASE_PATH", "../docs/knowledge-base.json"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

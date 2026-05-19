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

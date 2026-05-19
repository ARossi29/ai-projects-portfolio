package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/your-org/voice-app/internal/config"
	"github.com/your-org/voice-app/internal/handler"
	"github.com/your-org/voice-app/internal/middleware"
	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/service"
)

func main() {
	godotenv.Load()
	cfg := config.Load()

	// Ensure directories
	os.MkdirAll(cfg.AudioDir, 0755)
	os.MkdirAll("./data", 0755)

	// Init DB
	db, err := model.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()

	// Services
	sttSvc := service.NewSTTService(service.STTConfig{
		APIKey:  cfg.GroqAPIKey,
		BaseURL: cfg.GroqBaseURL,
		Model:   cfg.GroqModel,
		Timeout: cfg.STTTimeout,
	})
	llmSvc := service.NewLLMService(service.LLMConfig{
		APIKey:  cfg.DeepSeekAPIKey,
		BaseURL: cfg.DeepSeekURL,
		Model:   cfg.DeepSeekModel,
		Timeout: cfg.LLMTimeout,
	})
	cardStore := model.NewCardStore(db)

	// Handlers
	transcribeH := handler.NewTranscribeHandler(sttSvc, llmSvc, cardStore, cfg.AudioDir)
	cardH := handler.NewCardHandler(cardStore)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recover)

	r.Post("/api/v1/transcribe", transcribeH.Handle)
	r.Get("/api/v1/cards", cardH.Handle)
	r.Get("/api/v1/cards/{id}", cardH.Handle)
	r.Patch("/api/v1/cards/{id}", cardH.Handle)
	r.Delete("/api/v1/cards/{id}", cardH.Handle)

	addr := ":" + cfg.HTTPPort
	log.Printf("AI 灵感捕手 — Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

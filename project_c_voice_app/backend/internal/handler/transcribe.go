package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/response"
	"github.com/your-org/voice-app/internal/service"
)

type TranscribeHandler struct {
	sttSvc    *service.STTService
	llmSvc    *service.LLMService
	cardStore *model.CardStore
	audioDir  string
}

func NewTranscribeHandler(stt *service.STTService, llm *service.LLMService, store *model.CardStore, audioDir string) *TranscribeHandler {
	return &TranscribeHandler{
		sttSvc:    stt,
		llmSvc:    llm,
		cardStore: store,
		audioDir:  audioDir,
	}
}

var allowedExts = map[string]bool{
	".mp3": true,
	".aac": true,
	".m4a": true,
	".wav": true,
}

func (h *TranscribeHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, 40500, "method not allowed")
		return
	}

	// Limit body size to 10MB
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		response.Error(w, http.StatusBadRequest, 40001, "文件大小超过限制或格式错误")
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		response.Error(w, http.StatusBadRequest, 40002, "请上传音频文件")
		return
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	if !allowedExts[ext] {
		response.Error(w, http.StatusBadRequest, 40002, fmt.Sprintf("不支持的音频格式: %s", ext))
		return
	}

	// Save audio to disk (date-partitioned)
	dateDir := time.Now().Format("2006-01-02")
	saveDir := filepath.Join(h.audioDir, dateDir)
	os.MkdirAll(saveDir, 0755)

	savePath := filepath.Join(saveDir, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))
	out, err := os.Create(savePath)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存音频文件失败")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存音频文件失败")
		return
	}

	// STT: audio -> raw text
	rawText, err := h.sttSvc.Transcribe(savePath)
	if err != nil {
		response.Error(w, http.StatusBadGateway, 50001, "语音识别失败，请重试")
		return
	}

	// LLM: raw text -> structured card (best-effort)
	card, llmErr := h.llmSvc.Structure(rawText)

	var cardType, title, detail string
	var tags []string
	if llmErr == nil && card != nil {
		cardType = card.Type
		title = card.Title
		detail = card.Detail
		tags = card.Tags
	} else {
		cardType = "note"
		title = rawText
		if len([]rune(rawText)) > 15 {
			title = string([]rune(rawText)[:15])
		}
		tags = []string{}
	}

	// Persist to DB
	created, err := h.cardStore.Create(model.CreateCardParams{
		RawText:   rawText,
		CardType:  cardType,
		Title:     title,
		Detail:    detail,
		Tags:      tags,
		AudioPath: savePath,
		Duration:  0, // frontend can send duration if needed
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "保存记录失败")
		return
	}

	respData := map[string]interface{}{
		"id":       created.ID,
		"raw_text": created.RawText,
		"card": map[string]interface{}{
			"type":   created.CardType,
			"title":  created.Title,
			"detail": created.Detail,
			"tags":   created.Tags,
		},
		"duration_sec": created.Duration,
		"created_at":   created.CreatedAt.Format(time.RFC3339),
	}

	response.Success(w, respData)
}

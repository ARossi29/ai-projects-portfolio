package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/your-org/voice-app/internal/model"
	"github.com/your-org/voice-app/internal/response"
)

type CardHandler struct {
	store *model.CardStore
}

func NewCardHandler(store *model.CardStore) *CardHandler {
	return &CardHandler{store: store}
}

func (h *CardHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// GET /api/v1/cards — list
	// GET /api/v1/cards/{id} — get by ID
	// PATCH /api/v1/cards/{id} — update
	// DELETE /api/v1/cards/{id} — delete

	path := strings.TrimPrefix(r.URL.Path, "/api/v1/cards")
	path = strings.TrimPrefix(path, "/")

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			h.list(w, r)
		} else {
			h.get(w, path)
		}
	case http.MethodPatch:
		h.update(w, r, path)
	case http.MethodDelete:
		h.delete(w, path)
	default:
		response.Error(w, http.StatusMethodNotAllowed, 40500, "method not allowed")
	}
}

type updateCardRequest struct {
	CardType string   `json:"card_type"`
	Title    string   `json:"title"`
	Detail   string   `json:"detail"`
	Tags     []string `json:"tags"`
}

func (h *CardHandler) list(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	cardType := r.URL.Query().Get("type")

	cards, total, err := h.store.List(page, pageSize, cardType)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 50003, "获取卡片列表失败")
		return
	}

	response.Success(w, map[string]interface{}{
		"items":     cards,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *CardHandler) get(w http.ResponseWriter, id string) {
	card, err := h.store.GetByID(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在")
		return
	}
	response.Success(w, card)
}

func (h *CardHandler) update(w http.ResponseWriter, r *http.Request, id string) {
	var req updateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, 40000, "请求格式错误")
		return
	}

	card, err := h.store.Update(id, req.CardType, req.Title, req.Detail, req.Tags)
	if err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在或更新失败")
		return
	}
	response.Success(w, card)
}

func (h *CardHandler) delete(w http.ResponseWriter, id string) {
	if err := h.store.Delete(id); err != nil {
		response.Error(w, http.StatusNotFound, 40400, "卡片不存在")
		return
	}
	response.Success(w, map[string]string{"id": id})
}

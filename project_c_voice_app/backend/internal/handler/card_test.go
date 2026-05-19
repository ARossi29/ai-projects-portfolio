package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/your-org/voice-app/internal/model"
)

func setupCardTest(t *testing.T) (*CardHandler, func()) {
	dir, err := os.MkdirTemp("", "voice-card-test-*")
	if err != nil {
		t.Fatal(err)
	}

	db, err := model.InitDB(filepath.Join(dir, "test.db"))
	if err != nil {
		os.RemoveAll(dir)
		t.Fatal(err)
	}

	store := model.NewCardStore(db)
	handler := NewCardHandler(store)

	return handler, func() { os.RemoveAll(dir) }
}

func TestCardHandler_ListEmpty(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/cards", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(rr.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	if data["total"].(float64) != 0 {
		t.Errorf("expected total 0, got %v", data["total"])
	}
}

func TestCardHandler_GetNotFound(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/cards/nonexistent", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestCardHandler_DeleteNotFound(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	req := httptest.NewRequest("DELETE", "/api/v1/cards/nonexistent", nil)
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestCardHandler_UpdateCard(t *testing.T) {
	h, cleanup := setupCardTest(t)
	defer cleanup()

	// First create a card via store directly
	store := h.store
	created, _ := store.Create(model.CreateCardParams{
		RawText:  "test",
		CardType: "note",
		Title:    "old title",
		Detail:   "old detail",
		Tags:     []string{"old"},
	})

	body, _ := json.Marshal(map[string]interface{}{
		"card_type": "idea",
		"title":     "new title",
		"detail":    "new detail",
		"tags":      []string{"new"},
	})
	req := httptest.NewRequest("PATCH", "/api/v1/cards/"+created.ID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	h.Handle(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

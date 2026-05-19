package model

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Card struct {
	ID        string    `json:"id"`
	RawText   string    `json:"raw_text"`
	CardType  string    `json:"card_type"`
	Title     string    `json:"title"`
	Detail    string    `json:"detail"`
	Tags      []string  `json:"tags"`
	AudioPath string    `json:"audio_path"`
	Duration  float64   `json:"duration_sec"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateCardParams struct {
	RawText   string
	CardType  string
	Title     string
	Detail    string
	Tags      []string
	AudioPath string
	Duration  float64
}

type CardStore struct {
	db *sql.DB
}

func NewCardStore(db *sql.DB) *CardStore {
	return &CardStore{db: db}
}

func (s *CardStore) Create(p CreateCardParams) (*Card, error) {
	id := uuid.New().String()
	tagsJSON, _ := json.Marshal(p.Tags)
	now := time.Now()

	_, err := s.db.Exec(`
		INSERT INTO cards (id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.RawText, p.CardType, p.Title, p.Detail, string(tagsJSON), p.AudioPath, p.Duration, now, now)
	if err != nil {
		return nil, fmt.Errorf("insert card: %w", err)
	}

	return s.GetByID(id)
}

func (s *CardStore) GetByID(id string) (*Card, error) {
	row := s.db.QueryRow(`
		SELECT id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at
		FROM cards WHERE id = ?`, id)

	c := &Card{}
	var tagsJSON string
	err := row.Scan(&c.ID, &c.RawText, &c.CardType, &c.Title, &c.Detail, &tagsJSON, &c.AudioPath, &c.Duration, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("card not found: %s", id)
		}
		return nil, fmt.Errorf("scan card: %w", err)
	}
	json.Unmarshal([]byte(tagsJSON), &c.Tags)
	return c, nil
}

func (s *CardStore) List(page, pageSize int, cardType string) ([]*Card, int, error) {
	countSQL := "SELECT COUNT(*) FROM cards"
	querySQL := "SELECT id, raw_text, card_type, title, detail, tags, audio_path, duration, created_at, updated_at FROM cards"
	args := []interface{}{}

	if cardType != "" && (cardType == "todo" || cardType == "idea" || cardType == "note") {
		where := " WHERE card_type = ?"
		countSQL += where
		querySQL += where
		args = append(args, cardType)
	}

	var total int
	err := s.db.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count cards: %w", err)
	}

	querySQL += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	offset := (page - 1) * pageSize
	queryArgs := append(args, pageSize, offset)

	rows, err := s.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cards: %w", err)
	}
	defer rows.Close()

	var cards []*Card
	for rows.Next() {
		c := &Card{}
		var tagsJSON string
		if err := rows.Scan(&c.ID, &c.RawText, &c.CardType, &c.Title, &c.Detail, &tagsJSON, &c.AudioPath, &c.Duration, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan card row: %w", err)
		}
		json.Unmarshal([]byte(tagsJSON), &c.Tags)
		cards = append(cards, c)
	}

	return cards, total, nil
}

func (s *CardStore) Update(id, cardType, title, detail string, tags []string) (*Card, error) {
	tagsJSON, _ := json.Marshal(tags)
	now := time.Now()

	res, err := s.db.Exec(`
		UPDATE cards SET card_type=?, title=?, detail=?, tags=?, updated_at=? WHERE id=?`,
		cardType, title, detail, string(tagsJSON), now, id)
	if err != nil {
		return nil, fmt.Errorf("update card: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, fmt.Errorf("card not found: %s", id)
	}
	return s.GetByID(id)
}

func (s *CardStore) Delete(id string) error {
	res, err := s.db.Exec("DELETE FROM cards WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("card not found: %s", id)
	}
	return nil
}

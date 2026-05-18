package model

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Question  string `json:"question"`
	SessionID string `json:"session_id"`
}

type TokenEvent struct {
	Token string `json:"token"`
}

type ErrorEvent struct {
	Error string `json:"error"`
}

type Session struct {
	ID      string
	History []Message
}

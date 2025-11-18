package model

type ChatMessage struct {
	Username  string `jsonn:"username"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

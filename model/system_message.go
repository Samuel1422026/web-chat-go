package model

type SystemMessage struct {
	Type     string `json:"type"`
	Content  string `json:"content"`
	UserList string `json:"userlist"`
}

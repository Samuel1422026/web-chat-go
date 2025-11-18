package model

import (
	"github.com/gorilla/websocket"
	"golang.org/x/net/websocket"
)

type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Username string `json:"username"`
	Send     chan interface{}
}

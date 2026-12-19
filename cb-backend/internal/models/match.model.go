package models

import (
	"time"

	"github.com/gorilla/websocket"
)

type Room struct {
	ID string
	Player_One WaitingPlayer
	Player_Two WaitingPlayer
	Question   Question
	Start_Time time.Time
	Status string
}

type WaitingPlayer struct {
	ID string
	Rating int
	JoinedAt time.Time
	Connection *websocket.Conn
}
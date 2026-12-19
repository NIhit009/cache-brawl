package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"github.com/gorilla/websocket"
)

type queue struct{
	queueType string
}

func (app *application) wsHandler(w http.ResponseWriter, r *http.Request){
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
	   fmt.Println("Error upgrading:", err)
       return
	}
	defer conn.Close()
	user := r.Context().Value("user").(DTO.UserData)
	for {
		var payload queue
		err := conn.ReadJSON(&payload)
		if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("Error reading JSON: %v", err)
            }
            break 
        }

		if payload.queueType == "join_queue" {
			app.service.MatchService.Join(models.WaitingPlayer{
				ID: user.ID,
				Rating: 0,
				JoinedAt: time.Now().UTC(),
				Connection: conn,
			})
		}
		log.Println("Message got:", payload.queueType)
	}
	app.service.MatchService.Leave(user.ID)
}
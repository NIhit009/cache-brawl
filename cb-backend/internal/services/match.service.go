package services

import (
	"cmp"
	"context"
	"log"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/NIhit009/go-battles/internal/helpers"
	"github.com/NIhit009/go-battles/internal/models"
	"github.com/NIhit009/go-battles/internal/store"
)

type MatchMaker struct {
	WaitingPlayers []models.WaitingPlayer
	PlayerMux sync.Mutex
}

type WsResponse struct {
	Message string `json:"message"`
	Data Payload `json:"data"`
}

type Payload struct {
	MatchID string
	// OppUsername string
	OppRating int
	Rating int
	Question *models.Question
}

type MatchService struct{
	store store.Store
	MatchMaker MatchMaker
}

func (m *MatchService) CreateMatch(ctx context.Context) error {
	return nil
}

func (match *MatchService) Join(player models.WaitingPlayer) {
	match.MatchMaker.PlayerMux.Lock()
	match.MatchMaker.WaitingPlayers = append(match.MatchMaker.WaitingPlayers, player)
	match.MatchMaker.PlayerMux.Unlock()
}

func (match *MatchService) MatchMaking() {
	threshold := 50
	match.MatchMaker.PlayerMux.Lock()
	defer match.MatchMaker.PlayerMux.Unlock()
	slices.SortFunc(match.MatchMaker.WaitingPlayers, func(a, b models.WaitingPlayer) int {
		return cmp.Compare(a.Rating, b.Rating)
	})
	i := 0
	j := 1
	for i < len(match.MatchMaker.WaitingPlayers) {
		if j == len(match.MatchMaker.WaitingPlayers) {
			i++
			j = i + 1
			continue
		}
		if math.Abs(float64(match.MatchMaker.WaitingPlayers[j].Rating - match.MatchMaker.WaitingPlayers[i].Rating)) <= float64(threshold) {
			p1 := match.MatchMaker.WaitingPlayers[j]
			p2 := match.MatchMaker.WaitingPlayers[i]
			num := helpers.GetRandom(0, 2)
			question, err := QuestionServices.ChooseQuestion(&QuestionsService{match.store}, context.Background(), num)
			if err != nil {
				log.Println("Could not find the question..")
			}
			room := models.Room{
				Player_One: p1,
				Player_Two: p2,
				Start_Time: time.Now().UTC(),
				Status: "pending",
				Question: *question,
			}
			db_room, err := match.store.Matches.Create(context.Background(), &room)
			if err != nil {
				log.Println("Error occurred while inserting room", err)
				return
			}
			match.MatchMaker.WaitingPlayers = slices.Delete(match.MatchMaker.WaitingPlayers, j, j + 1)
			match.MatchMaker.WaitingPlayers = slices.Delete(match.MatchMaker.WaitingPlayers, i , i + 1)
			p1.Connection.WriteJSON(WsResponse{
				Message: "Match Found..",
				Data: Payload{
					MatchID: db_room.ID,
					OppRating: p2.Rating,
					Rating: p1.Rating,
					Question: &db_room.Question,
				},
			})
			p2.Connection.WriteJSON(WsResponse{
				Message: "Match Found..",
				Data: Payload{
					MatchID: db_room.ID,
					OppRating: p1.Rating,
					Rating: p2.Rating,
					Question: &db_room.Question,
				},
			})
			continue
		}
		j++
	}

}

func (match *MatchService) Leave(id string) {
	match.MatchMaker.PlayerMux.Lock()
	for i, player := range match.MatchMaker.WaitingPlayers {
		if player.ID == id {
			match.MatchMaker.WaitingPlayers = slices.Delete(match.MatchMaker.WaitingPlayers, i, i + 1)
		}
	}
	match.MatchMaker.PlayerMux.Unlock()
}



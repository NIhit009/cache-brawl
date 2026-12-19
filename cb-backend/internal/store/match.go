package store

import (
	"context"
	"errors"
	"log"

	"github.com/NIhit009/go-battles/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MatchStore struct {
	Match *mongo.Collection
}

func (m *MatchStore) Create(ctx context.Context, room *models.Room) ( *models.Room, error) {
	newRoom, err := m.Match.InsertOne(ctx, room)
	if err != nil {
		return nil, err
	}
	log.Println("Match Created Successfully..")
	if oid, ok := newRoom.InsertedID.(primitive.ObjectID); ok {
		id := oid.Hex()
		return &models.Room{
			ID: id,
			Player_One: room.Player_One,
			Player_Two: room.Player_Two,
			Start_Time: room.Start_Time,
			Status: room.Status,
			Question: room.Question,
		}, nil
	}else {
		return nil, errors.New("InsertedId is not a primitive type")
	}
}

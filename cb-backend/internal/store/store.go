package store

import (
	"context"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"go.mongodb.org/mongo-driver/mongo"
)

type Store struct {
	Users Users
	Questions Questions
	Matches Matches
}

type Questions interface {
	Create(context.Context, *DTO.CreateQuestion) (error)
	GetQuestions(context.Context) ([]models.Question, error)
}

type Users interface {
	Create(context.Context,*DTO.User) (*models.User, error)
	GetUserByEmail(context.Context, string) (*models.User, error)
}

type Matches interface {
	Create(context.Context, *models.Room) (*models.Room, error)
}

func NewStore(db *mongo.Client) *Store {
	database := db.Database("test")
	return &Store{
		Users: &UserStore{database.Collection("Users")},
		Questions: &QuestionStore{database.Collection("Questions")},
		Matches: &MatchStore{database.Collection("Match")},
	}
}
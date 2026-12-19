package services

import (
	"context"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"github.com/NIhit009/go-battles/internal/store"
)

type Services struct {
	AuthServices AuthServices
	QuestionService QuestionServices
	MatchService MatchServices
}

type MatchServices interface{
	CreateMatch(context.Context) error
	Join(models.WaitingPlayer)
	MatchMaking()
	Leave(string)
}

type QuestionServices interface{
	CreateQuestion(context.Context, *DTO.CreateQuestion) error
	ChooseQuestion(context.Context, int) (*models.Question, error)
}

type AuthServices interface {
	Login(context.Context, *DTO.Login) (*models.User, error)
	Signup(context.Context, *DTO.User) (*models.User, error)
}



func NewService(store store.Store) *Services {
	return &Services{
		AuthServices: &AuthService{store},
		QuestionService: &QuestionsService{store},
		MatchService: &MatchService{store, MatchMaker{}},
	}
}
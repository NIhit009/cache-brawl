package services

import (
	"context"
	"errors"
	"log"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"github.com/NIhit009/go-battles/internal/store"
)

type QuestionsService struct{
	store store.Store
}

func (q *QuestionsService) CreateQuestion(ctx context.Context, question *DTO.CreateQuestion) error {
	err := q.store.Questions.Create(ctx, question)
	if err != nil {
		return err
	}
	return nil
}

func (q *QuestionsService) ChooseQuestion(ctx context.Context, num int) (*models.Question, error) {
	questions, err := q.store.Questions.GetQuestions(ctx)
	if err != nil {
		return nil, errors.New("Could not get any questions from the database..")
	}
	log.Println(num)
	var newQuestion models.Question
	newQuestion = questions[num]
	return &newQuestion, nil
}
package store

import (
	"context"
	"log"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type QuestionStore struct {
	Question *mongo.Collection
}


func (q *QuestionStore) Create(ctx context.Context, question *DTO.CreateQuestion) error {
	_, err := q.Question.InsertOne(ctx, question)
	if err != nil {
		return err
	}
	log.Println("Question inserted successfully..")
	return nil
}

func (q *QuestionStore) GetQuestions(ctx context.Context) ([]models.Question, error) {
	filter := bson.D{}
	cursor, err := q.Question.Find(ctx, filter)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer cursor.Close(ctx)
	var questions []models.Question
	err = cursor.All(ctx, &questions)
	if err != nil {
		log.Println(err)
		return nil,err
	}
	return questions, nil
}
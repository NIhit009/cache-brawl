package store

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type User struct {
	ID string `bson:"_id,omitempty"`
	Username string `bson:"username"`
	Email string `bson:"email"`
	Password string `bson:"password"`
}

type UserStore struct {
	Users *mongo.Collection
}

func (s *UserStore) Create(ctx context.Context, user *DTO.User) (*models.User, error) {
	newUser, err := s.Users.InsertOne(ctx, user)
	log.Println(newUser)
	if err != nil {
		log.Println("Failed to save user to the database...")
		return nil, err
	}
	fmt.Printf("Inserted a single document with ID: %v\n", newUser.InsertedID)
	if oid, ok := newUser.InsertedID.(primitive.ObjectID); ok {
		id := oid.Hex()
		log.Println(id)
		return &models.User{
		ID: id,
		Username: user.Username,
		Email: user.Email,
	}, nil
	}else {
		log.Println("InsertedID is not a primitive.ObjectID")
		return nil, errors.New("InsertedId is not a primitive type")
	}
}

func (s *UserStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	filterOptions := bson.M{"email" : email}
	var user models.User
	err := s.Users.FindOne(ctx, filterOptions).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, errors.New("Could not find the document..")
		}
		log.Fatal("Failed to execute the command..")
	}
	log.Println(user)
	return &user, nil
}
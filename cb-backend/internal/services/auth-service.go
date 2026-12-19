package services

import (
	"context"
	"errors"
	"log"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/models"
	"github.com/NIhit009/go-battles/internal/store"
)

type AuthService struct {
	store store.Store
}

func (auth *AuthService) Login(ctx context.Context, user *DTO.Login) (*models.User, error) {
	if user.Email == "" || user.Password == "" {
		return nil, errors.New("Cannot have empty fields")
	}
	db_user, err := auth.store.Users.GetUserByEmail(ctx, user.Email)
	if err != nil {
		return nil, err
	}
	if db_user.Email != user.Email || db_user.Password != user.Password {
		return nil, errors.New("Invalid Credientials..")
	}
	log.Println("logged in from the service layer..")
	return db_user, nil
}

func (auth *AuthService) Signup(ctx context.Context, user *DTO.User) (*models.User, error) {
	db_user, _ := auth.store.Users.GetUserByEmail(ctx, user.Email)
	if db_user != nil {
		return nil, errors.New("Cannot create user with same email..")
	}
	newUser, err := auth.store.Users.Create(ctx, user)
	if err != nil {
		log.Println("Error in Service Layer ", err)
		return nil, errors.New("Error while creating a user..")
	}
	return newUser, nil
}
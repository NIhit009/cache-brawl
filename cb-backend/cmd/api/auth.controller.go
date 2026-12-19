package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	dto "github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/helpers"
	"github.com/NIhit009/go-battles/internal/pipelines"
)

type AuthResponse struct {
	Data  any    `json:"data"`
	Token string `json:"token"`
}

func (app *application) loginHanlder(w http.ResponseWriter, r *http.Request) {
	user, ok := pipelines.GetPayload[dto.Login](r)
	if !ok {
		log.Fatal("Validation Pipeline Failed..")
		helpers.ErrorResponse(w, 400, "Some Error Occurred")
		return
	}
	newUser, err := app.service.AuthServices.Login(r.Context(), &user)
	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	token, err := app.middlewares.AuthMiddleware.SignAccessToken(newUser.ID, newUser.Email)
	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadGateway, fmt.Sprintf("Failed to sign token %s", err))
		return
	}

	refreshToken, err := app.middlewares.AuthMiddleware.SignRefreshToken(newUser.ID, newUser.Email)

	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadGateway, fmt.Sprintf("Failed to sign token %s", err))
		return
	}

	expirationTime := time.Now().Add(24 * time.Hour)

	cookie := &http.Cookie{
		Name:     "authCookie",          
		Value:     refreshToken,         
		Expires:  expirationTime,       
		Path:     "/",                 
		HttpOnly: true,                              
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)

	payload := AuthResponse{
		Data:  newUser,
		Token: token,
	}
	helpers.SuccessResponse(w, http.StatusAccepted, "Login Successfull", payload)
}

func (app *application) signupHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := pipelines.GetPayload[dto.User](r)
	if !ok {
		log.Println("Validation Pipeline Failed..")
		helpers.ErrorResponse(w, http.StatusInternalServerError, "Some Error Occured..")
		return
	}
	newUser, err := app.service.AuthServices.Signup(r.Context(), &user)
	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	token, err := app.middlewares.AuthMiddleware.SignAccessToken(newUser.ID, newUser.Email)

	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadGateway, fmt.Sprintf("Failed to sign token %s", err))
		return
	}
	refreshToken, err := app.middlewares.AuthMiddleware.SignRefreshToken(newUser.ID, newUser.Email)

	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadGateway, fmt.Sprintf("Failed to sign token %s", err))
		return
	}

	expirationTime := time.Now().Add(7 * 24 * time.Hour)

	cookie := &http.Cookie{
		Name:     "authCookie",          
		Value:     refreshToken,         
		Expires:  expirationTime,       
		Path:     "/",                 
		HttpOnly: true,                              
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, cookie)

	helpers.SuccessResponse(w, http.StatusAccepted, "Signup Successfullt", AuthResponse{
		Data:  user,
		Token: token,
	})
}

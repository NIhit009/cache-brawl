package main

import (
	"log"
	"net/http"

	"github.com/NIhit009/go-battles/internal/helpers"
)

func (app *application) RefreshToken(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("authCookie")
	if err != nil {
		if err == http.ErrNoCookie {
			http.Error(w, "Token cookie not found", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	tokenString := cookie.Value

	if tokenString == "" {
		http.Error(w, "Token not found", http.StatusUnauthorized)
		return
	}

	payload, err := app.middlewares.AuthMiddleware.VerifyRefreshToken(tokenString)
	if err != nil {
		log.Println(err)
		http.Error(w, "Could not verify refresh token..", http.StatusUnauthorized)
		return
	}
	log.Println(payload["email"])
	email := payload["email"].(string)
	id := payload["id"].(string)

	token, err := app.middlewares.AuthMiddleware.SignAccessToken(id, email)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	helpers.SuccessResponse(w, http.StatusAccepted, "Token Refreshed", token)

}

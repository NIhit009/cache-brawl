package middlewares

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTAuthMiddleware struct {
	key        []byte
	refreshKey []byte
}


func (auth *JWTAuthMiddleware) SignAccessToken(id, email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"email" : email,
			"id" : id,
			"exp": time.Now().Add(time.Minute * 15).Unix(),
		})

	tokenString, err := token.SignedString(auth.key)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (auth *JWTAuthMiddleware) SignRefreshToken(id string, email string) (string, error) {
	duration := 7 * 24 * time.Hour
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"email" : email,
			"id" : id,
			"exp": time.Now().Add(duration).Unix(),
		})

	tokenString, err := token.SignedString(auth.refreshKey)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (auth *JWTAuthMiddleware) VerifyAccessToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		// 	return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		// }
		return auth.key, nil
	})

	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token payload or claims")
}

func (auth *JWTAuthMiddleware) VerifyRefreshToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		// 	return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		// }
		return auth.refreshKey, nil
	})

	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token payload or claims")
}

func (auth *JWTAuthMiddleware) AuthenticationMiddleware(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			log.Println("No authorization header present..")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Missing authorization header")
			return
		}
		tokenString = tokenString[len("Bearer "):]
		if tokenString == "" {
			log.Println("No token found..")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Token not found")
			return
		}

		tokenMap, err := auth.VerifyAccessToken(tokenString)
		if err != nil {
			log.Println("Invalid Token..")
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, "Invalid Token..")
			return
		}
		ctx := context.WithValue(r.Context(), "user", tokenMap)
		handler.ServeHTTP(w, r.WithContext(ctx))
	}
}

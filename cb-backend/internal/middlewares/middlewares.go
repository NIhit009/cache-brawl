package middlewares

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

type Middlewares struct {
	AuthMiddleware AuthMiddleware
}

type AuthMiddleware interface {
	SignAccessToken(string, string) (string, error)
	SignRefreshToken(string, string) (string, error)
	VerifyAccessToken(string) (jwt.MapClaims, error)
	VerifyRefreshToken(string) (jwt.MapClaims, error)
	AuthenticationMiddleware(http.HandlerFunc) http.HandlerFunc
}

func NewMiddleware(key []byte, refreshKey []byte) *Middlewares {
	return &Middlewares{
		AuthMiddleware: &JWTAuthMiddleware{key, refreshKey},
	}
}
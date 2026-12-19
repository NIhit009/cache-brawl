package main

import (
	"log"
	"time"

	"github.com/NIhit009/go-battles/internal/db"
	"github.com/NIhit009/go-battles/internal/helpers"
	"github.com/NIhit009/go-battles/internal/middlewares"
	"github.com/NIhit009/go-battles/internal/services"
	"github.com/NIhit009/go-battles/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
        log.Fatalf("Error loading .env file: %s", err)
    }

	uri := helpers.GetString("MONGO_URI", "mongodb://localhost:27017")
	port := helpers.GetString("PORT", "5000")
	jwt_key := helpers.GetString("JWT_SECRET", "secret-key")
	refresh_key := helpers.GetString("JWT_REFRESH_SECRET", "refresh-key")

	key := []byte(jwt_key)
	refreshKey := []byte(refresh_key)

	db := db.NewDB(uri)
	masterStore := store.NewStore(db)
	masterService := services.NewService(*masterStore)
	masterMiddleware := middlewares.NewMiddleware(key, refreshKey)

	app := application{
		cfg: config{
			addr: ":" + port,
		},
		service: *masterService,
		middlewares: *masterMiddleware,
	}

	ticker := time.NewTicker(1 * time.Second)

	go func () {
		for range ticker.C {
			app.service.MatchService.MatchMaking()
		}
	}()
	err = app.run(app.mount())
	if err != nil {
		log.Fatal("Server could not be started..")
	}
}

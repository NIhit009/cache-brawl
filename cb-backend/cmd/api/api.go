package main

import (
	"log"
	"net/http"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/middlewares"
	"github.com/NIhit009/go-battles/internal/pipelines"
	"github.com/NIhit009/go-battles/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/gorilla/websocket"
)

type application struct {
	cfg config
	service services.Services
	middlewares middlewares.Middlewares
}

type config struct {
	addr string
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func (r *http.Request) bool  {
		return true
	},
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://*", "http://*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "PUT", "OPTIONS"},
		AllowedHeaders: []string{"*"},
		AllowCredentials: false,
		ExposedHeaders: []string{"Link"},
		MaxAge: 300,
	}))
	wsProtection := app.middlewares.AuthMiddleware.AuthenticationMiddleware(app.wsHandler)
	router.Get("/ws", wsProtection)

	router.Route("/v1/api", func(r chi.Router) {
		protectedHealth := app.middlewares.AuthMiddleware.AuthenticationMiddleware(app.checkHealthHandler)
		r.Get("/health", protectedHealth)
		r.Get("/refreshToken", app.RefreshToken)
	})

	router.Route("/v1/api/auth", func(r chi.Router) {
		loginPipeline := pipelines.ValidationPipeline[DTO.Login]()
		signupPipeline := pipelines.ValidationPipeline[DTO.User]()
		r.Post("/login", loginPipeline(http.HandlerFunc(app.loginHanlder)).ServeHTTP)
		r.Post("/signup", signupPipeline(http.HandlerFunc(app.signupHandler)).ServeHTTP)
	})

	router.Route("/v1/api/questions", func(r chi.Router) {
		createQuestionPipeline := pipelines.ValidationPipeline[DTO.CreateQuestion]()
		r.Post("/question", createQuestionPipeline(http.HandlerFunc(app.createQuestionsHandler)).ServeHTTP)
		r.Get("/question", app.chooseQuestionHandler)
	})
	return router
}
func (app *application) run(handler http.Handler) error {
	srv := http.Server{
		Addr: app.cfg.addr,
		Handler: handler,
	}
	log.Println("Server has started at port: ", app.cfg.addr)
	return srv.ListenAndServe()
}
package main

import (
	"net/http"

	"github.com/NIhit009/go-battles/internal/helpers"
)

func (app *application) checkHealthHandler(w http.ResponseWriter, r *http.Request) {
	// w.Write([]byte("Hello, World"))
	helpers.ErrorResponse(w, 400 , "Not hello world")
}
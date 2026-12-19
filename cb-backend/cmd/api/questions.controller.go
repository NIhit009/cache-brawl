package main

import (
	"net/http"

	"github.com/NIhit009/go-battles/internal/DTO"
	"github.com/NIhit009/go-battles/internal/helpers"
	"github.com/NIhit009/go-battles/internal/pipelines"
)

func (app *application) createQuestionsHandler(w http.ResponseWriter, r *http.Request) {
	question, ok := pipelines.GetPayload[DTO.CreateQuestion](r)
	if !ok {
		helpers.ErrorResponse(w, http.StatusBadRequest, "Validation Failed..")
		return
	}
	err := app.service.QuestionService.CreateQuestion(r.Context(), &question)
	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadGateway, err.Error())
		return
	}
	helpers.SuccessResponse(w, http.StatusCreated, "Question created successfully", question)
}

func (app *application) chooseQuestionHandler(w http.ResponseWriter, r *http.Request) {
	num := helpers.GetRandom(0, 2)
	question, err := app.service.QuestionService.ChooseQuestion(r.Context(), num)
	if err != nil {
		helpers.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	helpers.SuccessResponse(w, http.StatusAccepted, "Questions Choosed Successfully..", question)
}
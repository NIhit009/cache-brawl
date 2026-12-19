package pipelines

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New()

	Validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-"{
			return ""
		}
		return name
	})
}

type contextKey string

const payloadContextKey contextKey = "validatedPayload"

func GetPayload[T any](r *http.Request) (T, bool){
	val, ok := r.Context().Value(payloadContextKey).(T)
	return val, ok
}


type FieldError struct {
    Field string `json:"field"` 
    Rule  string `json:"rule"`  
    Param string `json:"param"` 
}

type ValidationErrorResponse struct {
    Error  string       `json:"error"` 
    Fields []FieldError `json:"fields"`
}

func ValidationPipeline[T any]() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler{
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload T

			err := json.NewDecoder(r.Body).Decode(&payload)
			if err != nil {
				msg := "Invalid JSON request Body.."
				if errors.Is(err, io.EOF){
					msg = "Request body cannot be empty.."
				}
				writeJSONError(w, http.StatusBadRequest, ValidationErrorResponse{Error: msg})
				return
			}

			err = Validate.StructCtx(r.Context(), payload)
			if err != nil {
				var valErrs validator.ValidationErrors
				if errors.As(err, &valErrs){
					formattedErrors := make([]FieldError, 0 , len(valErrs))

					for _,valError := range valErrs{
						formattedErrors = append(formattedErrors, FieldError{
							Field: valError.Field(),
							Rule: valError.Tag(),
							Param: valError.Param(),
						})
					}

					writeJSONError(w, http.StatusUnprocessableEntity, ValidationErrorResponse{
						Error: "Validation failed",
						Fields: formattedErrors,
					})

					return
				}
			}
			ctx := context.WithValue(r.Context(), payloadContextKey, payload)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeJSONError(w http.ResponseWriter, statusCode int, resp ValidationErrorResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(resp)
}
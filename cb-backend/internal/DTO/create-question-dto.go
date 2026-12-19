package DTO

type CreateQuestion struct {
	Title string `json:"title" validate:"required"`
	Description string `json:"description" validate:"required"`
	Scenerio string `json:"scenerio" validate:"required"`
	Category string `json:"category" validate:"required,oneof=easy medium hard"`
}
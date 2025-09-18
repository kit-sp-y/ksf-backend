package utils

import (
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type RegisterValidationRequest struct {
	Email       string `validate:"required,email"`
	PhoneNumber string `validate:"required,len=10,numeric"`
	StudentID   string `validate:"required,len=10,numeric"`
}

func ValidateRegisterRequest(req RegisterValidationRequest) error {
	return validate.Struct(req)
}

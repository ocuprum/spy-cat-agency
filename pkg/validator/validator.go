package validator

import (
	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validate *validator.Validate
}

func New() *Validator {
	return &Validator{
		validate: validator.New(),
	}
}

func (v *Validator) ValidateStruct(obj interface{}) error {
	return v.validate.Struct(obj)
}

func (v *Validator) ValidateVariable(field interface{}, tag string) error {
	return v.validate.Var(field, tag)
}

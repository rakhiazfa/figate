package validator

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

func ServiceKeyValidator(fl validator.FieldLevel) bool {
	serviceKey := fl.Field().String()
	regex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

	return regex.MatchString(serviceKey)
}

package api

import (
	"github.com/go-playground/validator/v10"
	"regexp"
	"time"
)

func ValidateMonthYear(fl validator.FieldLevel) bool {
	value, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}

	re := regexp.MustCompile(`^(0[1-9]|1[0-2])-\d{4}$`)
	if !re.MatchString(value) {
		return false
	}

	_, err := time.Parse("01-2006", value)
	return err == nil
}
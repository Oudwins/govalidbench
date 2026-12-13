package stringcheck

import "github.com/go-playground/validator/v10"

var validate = validator.New()

func valid(value *string) bool {
	return validate.Var(*value, "min=3,max=10") == nil
}

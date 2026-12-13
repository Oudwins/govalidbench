package stringcheck

import (
	"reflect"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func valid(value *string) bool {
	return validate.Var(*value, "min=3,max=10") == nil
}

func structCheck(input reflect.Value) (func(), int) {
	ptr := input.Addr().Interface()
	count := 0
	if err := validate.Struct(ptr); err != nil {
		count = len(err.(validator.ValidationErrors))
	}
	return func() { validate.Struct(ptr) }, count
}

package stringcheck

import (
	"reflect"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func structCheck(input reflect.Value) (func(), int) {
	ptr := input.Addr().Interface()
	count := 0
	if err := validate.Struct(ptr); err != nil {
		count = len(err.(validator.ValidationErrors))
	}
	return func() { validate.Struct(ptr) }, count
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool { return validate.Var(v.String, "min=3,max=10") == nil })
	run("slice", func() bool { return validate.Var(v.Slice, "dive,min=2,max=10") == nil })
	run("single", func() bool { return validate.Struct(&v.Single) == nil })
	run("simple", func() bool { return validate.Struct(&v.Simple) == nil })
	run("complex", func() bool { return validate.Struct(&v.Complex) == nil })
	run("rules", func() bool {
		return validate.Var(v.Rules, "min=1,min=2,min=3,min=4,min=5,min=6,min=7,min=8,min=9,min=10") == nil
	})
	if !parallel {
		form := validator.New(validator.WithRequiredStructEnabled())
		run("flat", func() bool { return form.Struct(&v.Flat) == nil })
	}
}

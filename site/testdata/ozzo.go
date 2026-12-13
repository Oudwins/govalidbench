package stringcheck

import (
	"reflect"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func valid(value *string) bool {
	return validation.Validate(value, validation.Length(3, 10)) == nil
}

func structCheck(input reflect.Value) (func(), int) {
	fields := make([]*validation.FieldRules, input.NumField())
	for i := range fields {
		fields[i] = validation.Field(input.Field(i).Addr().Interface(), validation.Length(3, 10))
	}
	ptr := input.Addr().Interface()
	count := 0
	if err := validation.ValidateStruct(ptr, fields...); err != nil {
		count = len(err.(validation.Errors))
	}
	return func() { validation.ValidateStruct(ptr, fields...) }, count
}

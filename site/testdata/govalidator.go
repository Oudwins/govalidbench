package stringcheck

import (
	"reflect"

	"github.com/asaskevich/govalidator"
)

func valid(value *string) bool {
	minOK := govalidator.MinStringLength(*value, "3")
	maxOK := govalidator.MaxStringLength(*value, "10")
	return minOK && maxOK
}

func structCheck(input reflect.Value) (func(), int) {
	ptr := input.Addr().Interface()
	count := 0
	if _, err := govalidator.ValidateStruct(ptr); err != nil {
		count = len(err.(govalidator.Errors))
	}
	return func() { govalidator.ValidateStruct(ptr) }, count
}

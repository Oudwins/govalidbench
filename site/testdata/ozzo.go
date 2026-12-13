package stringcheck

import validation "github.com/go-ozzo/ozzo-validation/v4"

func valid(value *string) bool {
	return validation.Validate(value, validation.Length(3, 10)) == nil
}

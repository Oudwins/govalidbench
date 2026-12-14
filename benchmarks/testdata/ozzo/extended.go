package stringcheck

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

func extendedChecks(depth int) checks {
	optional := validation.Length(3, 0)
	return checks{
		row: func(v *item) bool {
			return validation.ValidateStruct(v,
				validation.Field(&v.SKU, validation.Required, validation.Length(3, 12)),
				validation.Field(&v.Quantity, validation.Required, validation.Min(1), validation.Max(100))) == nil
		},
		optional: func(v *profile) bool {
			return validation.ValidateStruct(v,
				validation.Field(&v.A, optional), validation.Field(&v.B, optional),
				validation.Field(&v.C, optional), validation.Field(&v.D, optional),
				validation.Field(&v.E, optional), validation.Field(&v.F, optional)) == nil
		},
		register: func(v *account) bool {
			return validation.ValidateStruct(v,
				validation.Field(&v.Email, validation.Required, is.Email),
				validation.Field(&v.Password, validation.Required, validation.Length(8, 0)),
				validation.Field(&v.Confirm, validation.Required),
				validation.Field(&v.Nickname, optional)) == nil
		},
	}
}

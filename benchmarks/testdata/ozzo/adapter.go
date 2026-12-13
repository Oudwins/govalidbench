package stringcheck

import (
	"reflect"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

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

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool { return validation.Validate(&v.String, validation.Length(3, 10)) == nil })
	run("slice", func() bool {
		valid := true
		for _, s := range v.Slice {
			valid = validation.Validate(s, validation.Length(2, 10)) == nil && valid
		}
		return valid
	})
	run("single", func() bool {
		return validation.ValidateStruct(&v.Single, validation.Field(&v.Single.Field, validation.Length(3, 10))) == nil
	})
	run("simple", func() bool {
		return validation.ValidateStruct(&v.Simple,
			validation.Field(&v.Simple.String, validation.Length(5, 10)),
			validation.Field(&v.Simple.Int, validation.Min(5), validation.Max(10))) == nil
	})
	s := &v.Complex
	run("complex", func() bool {
		root := validation.ValidateStruct(s,
			validation.Field(&s.Len, validation.Length(10, 10)),
			validation.Field(&s.Min, validation.Required, validation.Length(1, 0)),
			validation.Field(&s.Max, validation.Length(0, 10)),
			validation.Field(&s.MinMax, validation.Length(1, 10)),
			validation.Field(&s.Email, is.Email),
			validation.Field(&s.Url, is.URL),
			validation.Field(&s.Int, validation.Required, validation.Min(3), validation.Max(10)),
			validation.Field(&s.Color, validation.Required, validation.In("red", "green")),
			validation.Field(&s.Sub, validation.Required),
			validation.Field(&s.Anonymous, validation.Required))
		sub := validation.ValidateStruct(s.Sub, validation.Field(&s.Sub.Test, validation.Length(5, 10)))
		anon := validation.ValidateStruct(&s.Anonymous, validation.Field(&s.Anonymous.A, validation.Length(5, 10)))
		return root == nil && sub == nil && anon == nil
	})
	run("rules", func() bool {
		return validation.Validate(&v.Rules,
			validation.Length(1, 0), validation.Length(2, 0), validation.Length(3, 0), validation.Length(4, 0), validation.Length(5, 0),
			validation.Length(6, 0), validation.Length(7, 0), validation.Length(8, 0), validation.Length(9, 0), validation.Length(10, 0)) == nil
	})
	if !parallel {
		run("flat", func() bool { return flat(&v.Flat) == nil })
	}
}

func flat(form *Flat) error {
	return validation.ValidateStruct(form,
		validation.Field(&form.Id, validation.Required, is.UUIDv4),
		validation.Field(&form.Name, validation.Required),
		validation.Field(&form.Email, validation.Required, is.Email),
		validation.Field(&form.Age, validation.Required, validation.Min(18), validation.Max(100)),
		validation.Field(&form.Isbn, validation.Required, is.ISBN10),
		validation.Field(&form.Address, validation.Required),
		validation.Field(&form.City, validation.Required, validation.In("New York", "Los Angeles", "Chicago", "Houston", "Phoenix")),
		validation.Field(&form.State, validation.Required),
		validation.Field(&form.ZipCode, validation.Required),
		validation.Field(&form.Country, validation.Required),
		validation.Field(&form.Website, validation.Required, is.URL),
		validation.Field(&form.CreatedAt, validation.Required),
	)
}

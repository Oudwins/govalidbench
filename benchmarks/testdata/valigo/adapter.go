package stringcheck

import (
	"context"
	"reflect"

	"github.com/insei/valigo"
	"github.com/insei/valigo/rules/num"
	"github.com/insei/valigo/rules/str"
)

var validationContext = context.Background()

func configured[T any](configure func(valigo.Configurator[T], *T)) *valigo.Validator {
	v := valigo.New()
	valigo.Configure(v, configure)
	return v
}

func tagged[T any]() *valigo.Validator {
	return configured(func(b valigo.Configurator[T], _ *T) { b.Tags("validate") })
}

func validateOK(v *valigo.Validator, input any) bool {
	return len(v.ValidateTyped(validationContext, input)) == 0
}

func nonEmpty(_ context.Context, value string) bool {
	return value != ""
}

func configureComplex(b valigo.Configurator[Input], m *Input) {
	c := &m.Complex
	b.Field(&c.Len).As(str.Of).MinRunes(10).MaxRunes(10)
	b.Field(&c.Min).As(str.Of).MinRunes(1)
	b.Field(&c.Max).As(str.Of).MaxRunes(10)
	b.Field(&c.MinMax).As(str.Of).MinRunes(1).MaxRunes(10)
	b.Field(&c.Email).As(str.Of).Email()
	b.Field(&c.Url).As(str.Of).URL()
	b.Field(&c.Int).As(num.Of).Min(3).Max(10)
	b.Field(&c.Color).As(str.Of).AnyOf("red", "green")
	b.Field(&c.Sub.Test).As(str.Of).MinRunes(5).MaxRunes(10)
	b.Field(&c.Anonymous.A).As(str.Of).MinRunes(5).MaxRunes(10)
}

func newComplexValidator() *valigo.Validator {
	return configured(configureComplex)
}

func isbn10(s string) bool {
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += (i + 1) * int(s[i]-'0')
	}
	last := 0
	switch {
	case s[9] == 'X':
		last = 10
	case s[9] >= '0' && s[9] <= '9':
		last = int(s[9] - '0')
	default:
		return false
	}
	return (sum+10*last)%11 == 0
}

var (
	stringValidator = configured(func(b valigo.Configurator[Input], m *Input) {
		b.Field(&m.String).As(str.Of).MinRunes(3).MaxRunes(10)
	})
	sliceValidator = configured(func(b valigo.Configurator[Input], m *Input) {
		b.Slice(&m.Slice).As(str.Slice).Each(func(elem *str.BaseConfigurator) {
			elem.MinRunes(2).MaxRunes(10)
		})
	})
	singleValidator = configured(func(b valigo.Configurator[Input], m *Input) {
		b.Field(&m.Single.Field).As(str.Of).MinRunes(3).MaxRunes(10)
	})
	simpleValidator = configured(func(b valigo.Configurator[Input], m *Input) {
		b.Field(&m.Simple.String).As(str.Of).MinRunes(5).MaxRunes(10)
		b.Field(&m.Simple.Int).As(num.Of).Min(5).Max(10)
	})
	complexValidator = newComplexValidator()
	rulesValidator   = configured(func(b valigo.Configurator[Input], m *Input) {
		b.Field(&m.Rules).As(str.Of).MinRunes(1).MinRunes(2).MinRunes(3).MinRunes(4).MinRunes(5).
			MinRunes(6).MinRunes(7).MinRunes(8).MinRunes(9).MinRunes(10)
	})
	flatValidator = configured(func(b valigo.Configurator[Input], m *Input) {
		f := &m.Flat
		b.Field(&f.Id).As(str.Of).Required().UUID()
		b.Field(&f.Name).As(str.Of).Required()
		b.Field(&f.Email).As(str.Of).Required().Email()
		b.Field(&f.Age).As(num.Of).Required().Min(18).Max(100)
		b.Field(&f.Isbn).Check(isbn10, "Invalid ISBN-10").As(str.Of).Required()
		b.Field(&f.Address).As(str.Of).Required()
		b.Field(&f.City).As(str.Of).Required().AnyOf("New York", "Los Angeles", "Chicago", "Houston", "Phoenix")
		b.Field(&f.State).As(str.Of).Required()
		b.Field(&f.ZipCode).As(str.Of).Required()
		b.Field(&f.Country).As(str.Of).Required()
		b.Field(&f.Website).As(str.Of).Required().URL()
		b.Field(&f.CreatedAt).As(str.Of).Required()
	})
)

func structCheck(input reflect.Value) (func(), int) {
	a := fieldAdapters[input.NumField()]
	ptr := reflect.New(a.typ)
	for i := range input.NumField() {
		ptr.Elem().Field(i).SetString(input.Field(i).String())
	}
	obj := ptr.Interface()
	count := len(a.validator.ValidateTyped(validationContext, obj))
	return func() { a.validator.ValidateTyped(validationContext, obj) }, count
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool { return validateOK(stringValidator, v) })
	run("slice", func() bool { return validateOK(sliceValidator, v) })
	run("single", func() bool { return validateOK(singleValidator, v) })
	run("simple", func() bool { return validateOK(simpleValidator, v) })
	run("complex", func() bool { return validateOK(complexValidator, v) })
	run("rules", func() bool { return validateOK(rulesValidator, v) })
	run("create", func() bool { return validateOK(newComplexValidator(), v) })
	if !parallel {
		run("flat", func() bool { return validateOK(flatValidator, v) })
	}
}

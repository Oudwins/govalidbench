package stringcheck

import (
	"context"

	"github.com/insei/valigo"
	"github.com/insei/valigo/rules/num"
	"github.com/insei/valigo/rules/str"
	"github.com/insei/valigo/shared"
)

func newDepthValidator() *valigo.Validator {
	v := valigo.New()
	valigo.Configure(v, func(b valigo.Configurator[node], m *node) {
		b.Field(&m.Value).As(str.Of).Required().MinRunes(3)
		b.Custom(func(ctx context.Context, _ shared.StructCustomHelper, current *node) []shared.Error {
			if current.Child == nil {
				return nil
			}
			return v.ValidateTyped(ctx, current.Child)
		})
	})
	return v
}

var (
	itemValidator = configured(func(b valigo.Configurator[item], m *item) {
		b.Field(&m.SKU).As(str.Of).Required().MinRunes(3).MaxRunes(12)
		b.Field(&m.Quantity).As(num.Of).Min(1).Max(100)
	})
	collectionValidator = tagged[basket]()
	depthValidator      = newDepthValidator()
	optionalValidator   = configured(func(b valigo.Configurator[profile], m *profile) {
		b.Field(&m.A).As(str.Of).When(nonEmpty).MinRunes(3)
		b.Field(&m.B).As(str.Of).When(nonEmpty).MinRunes(3)
		b.Field(&m.C).As(str.Of).When(nonEmpty).MinRunes(3)
		b.Field(&m.D).As(str.Of).When(nonEmpty).MinRunes(3)
		b.Field(&m.E).As(str.Of).When(nonEmpty).MinRunes(3)
		b.Field(&m.F).As(str.Of).When(nonEmpty).MinRunes(3)
	})
	registrationValidator = configured(func(b valigo.Configurator[account], m *account) {
		b.Field(&m.Email).As(str.Of).Required().Email()
		b.Field(&m.Password).As(str.Of).Required().MinRunes(8)
		b.Field(&m.Confirm).As(str.Of).Required()
		b.Field(&m.Nickname).As(str.Of).When(nonEmpty).MinRunes(3)
	})
	checkoutValidator = tagged[order]()
)

func extendedChecks(_ int) checks {
	return checks{
		row:        func(v *item) bool { return validateOK(itemValidator, v) },
		collection: func(v *basket) bool { return validateOK(collectionValidator, v) },
		depth:      func(v *node) bool { return validateOK(depthValidator, v) },
		optional:   func(v *profile) bool { return validateOK(optionalValidator, v) },
		register:   func(v *account) bool { return validateOK(registrationValidator, v) },
		checkout:   func(v *order) bool { return validateOK(checkoutValidator, v) },
	}
}

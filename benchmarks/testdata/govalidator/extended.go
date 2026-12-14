package stringcheck

import "github.com/asaskevich/govalidator"

func extendedChecks(depth int) checks {
	return checks{
		row:      func(v *item) bool { ok, _ := govalidator.ValidateStruct(v); return ok },
		optional: func(v *profile) bool { ok, _ := govalidator.ValidateStruct(v); return ok },
		register: func(v *account) bool { ok, _ := govalidator.ValidateStruct(v); return ok },
	}
}

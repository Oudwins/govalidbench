package stringcheck

func extendedChecks(depth int) checks {
	return checks{
		row:        func(v *item) bool { return validate.Struct(v) == nil },
		collection: func(v *basket) bool { return validate.Struct(v) == nil },
		depth:      func(v *node) bool { return validate.Struct(v) == nil },
		optional:   func(v *profile) bool { return validate.Struct(v) == nil },
		register:   func(v *account) bool { return validate.Struct(v) == nil },
		checkout:   func(v *order) bool { return validate.Struct(v) == nil },
	}
}

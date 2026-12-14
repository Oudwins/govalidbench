package stringcheck

import (
	"reflect"

	"github.com/asaskevich/govalidator"
)

func structCheck(input reflect.Value) (func(), int) {
	ptr := input.Addr().Interface()
	count := 0
	if _, err := govalidator.ValidateStruct(ptr); err != nil {
		count = len(err.(govalidator.Errors))
	}
	return func() { govalidator.ValidateStruct(ptr) }, count
}

func scenarios(v *Input, parallel bool, run register) {
	run("string", func() bool {
		minOK := govalidator.MinStringLength(v.String, "3")
		maxOK := govalidator.MaxStringLength(v.String, "10")
		return minOK && maxOK
	})
	run("slice", func() bool {
		valid := true
		for _, s := range v.Slice {
			valid = govalidator.MinStringLength(s, "2") && valid
			valid = govalidator.MaxStringLength(s, "10") && valid
		}
		return valid
	})
	run("single", func() bool { ok, _ := govalidator.ValidateStruct(v.Single); return ok })
	run("simple", func() bool { ok, _ := govalidator.ValidateStruct(v.Simple); return ok })
	run("complex", func() bool { ok, _ := govalidator.ValidateStruct(v.Complex); return ok })
	run("rules", func() bool {
		valid := true
		for _, min := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"} {
			valid = govalidator.MinStringLength(v.Rules, min) && valid
		}
		return valid
	})
	if !parallel {
		run("flat", func() bool { ok, _ := govalidator.ValidateStruct(&v.Flat); return ok })
	}
}

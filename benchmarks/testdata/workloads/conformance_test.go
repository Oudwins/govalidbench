package stringcheck

import (
	"strings"
	"testing"
)

// A fixture with several bad fields can hide a missing rule. Change one
// thing at a time, outside the benchmark loop.
func TestConformance(t *testing.T) {
	probe := func(name, rule string, want bool, change func(*Input)) {
		if !selected["serial/"+name+"/valid"] && !selected["serial/"+name+"/invalid"] &&
			!selected["parallel/"+name+"/valid"] && !selected["parallel/"+name+"/invalid"] {
			return
		}
		t.Run(name+"/"+rule, func(t *testing.T) {
			v := inputs.Valid
			change(&v)
			ran := false
			scenarios(&v, false, func(s string, check func() bool) {
				if s != name {
					return
				}
				ran = true
				if got := check(); got != want {
					t.Errorf("accepted = %v, want %v", got, want)
				}
			})
			if !ran {
				t.Fatal("scenario did not run")
			}
		})
	}
	probe("string", "lower", true, func(v *Input) { v.String = "abc" })
	probe("string", "upper", true, func(v *Input) { v.String = strings.Repeat("x", 10) })
	probe("string", "too-long", false, func(v *Input) { v.String = strings.Repeat("x", 11) })
	probe("slice", "last", false, func(v *Input) { v.Slice = []string{"good", "x"} })
	probe("single", "short", false, func(v *Input) { v.Single.Field = "ab" })
	probe("rules", "last", false, func(v *Input) { v.Rules = "123456789" })
	probe("simple", "text", false, func(v *Input) { v.Simple.String = "abcd" })
	probe("simple", "number", false, func(v *Input) { v.Simple.Int = 11 })
	for _, name := range []string{"complex", "create"} {
		probe(name, "empty", false, func(v *Input) { v.Complex.Min = "" })
		probe(name, "number", false, func(v *Input) { v.Complex.Int = 0 })
		probe(name, "color", false, func(v *Input) { v.Complex.Color = "purple" })
		probe(name, "email", false, func(v *Input) { v.Complex.Email = "bad" })
		probe(name, "url", false, func(v *Input) { v.Complex.Url = "bad url" })
		probe(name, "nested", false, func(v *Input) { v.Complex.Sub = &Nested{Test: "abc"} })
		probe(name, "optional", true, func(v *Input) { v.Complex.Sub = nil })
		probe(name, "ignored", true, func(v *Input) { v.Complex.SubIgnore = &Nested{Test: "abc"} })
	}
	for _, name := range []string{"flat", "parse"} {
		probe(name, "isbn", false, func(v *Input) { v.Flat.Isbn = "0198534532" })
		probe(name, "age", false, func(v *Input) { v.Flat.Age = 17 })
		probe(name, "city", false, func(v *Input) { v.Flat.City = "Atlantis" })
		probe(name, "required", false, func(v *Input) { v.Flat.Name = "" })
	}
}

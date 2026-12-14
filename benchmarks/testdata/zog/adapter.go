package stringcheck

import (
	"encoding/json"
	"reflect"
	"regexp"

	z "github.com/Oudwins/zog"
)

func structCheck(input reflect.Value) (func(), int) {
	fields := z.Schema{}
	for i := range input.NumField() {
		fields[input.Type().Field(i).Name] = z.String().Min(3).Max(10)
	}
	form := z.Struct(fields)
	ptr := input.Addr().Interface()
	issues := reflect.ValueOf(form.Validate(ptr))
	count := issues.Len()
	// Older Zog maps include a second reference to the first field error.
	if issues.Kind() == reflect.Map && issues.MapIndex(reflect.ValueOf("$first")).IsValid() {
		count--
	}
	return func() { form.Validate(ptr) }, count
}

func newComplex() *z.StructSchema {
	return z.Struct(
		z.Schema{
			"Len":    z.String().Len(10),
			"Min":    z.String().Required().Min(1),
			"Max":    z.String().Max(10),
			"MinMax": z.String().Min(1).Max(10),
			"Email":  z.String().Email(),
			"Url":    z.String().URL(),
			"Int":    z.Int().Required().GTE(3).LTE(10),
			"Color":  z.String().Required().OneOf([]string{"red", "green"}),
			"Sub": z.Ptr(z.Struct(z.Schema{
				"Test": z.String().Min(5).Max(10),
			})),
			"Anonymous": z.Struct(z.Schema{
				"A": z.String().Min(5).Max(10),
			}),
		},
	)
}

var isbnRegex = regexp.MustCompile(`^(?:[0-9]{9}X|[0-9]{10})$`)

// The schema checks the ten-character format before this checksum.
func isbnChecksum(s string) bool {
	sum := 0
	for i := 0; i < 9; i++ {
		sum += (i + 1) * int(s[i]-'0')
	}
	last := int(s[9] - '0')
	if s[9] == 'X' {
		last = 10
	}
	return (sum+10*last)%11 == 0
}

var cities = []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix"}

var flat = z.Struct(
	z.Schema{
		"id":        z.String().Required().UUID(),
		"name":      z.String().Required().Min(1),
		"email":     z.String().Required().Email(),
		"age":       z.Int().Required().GTE(18).LTE(100),
		"isbn":      z.String().Required().Match(isbnRegex),
		"address":   z.String().Required().Min(1),
		"city":      z.String().Required().OneOf(cities),
		"state":     z.String().Required().Min(1),
		"zipCode":   z.String().Required().Min(1),
		"country":   z.String().Required().Min(1),
		"website":   z.String().Required().URL(),
		"createdAt": z.String().Required().Min(1),
	},
)

func scenarios(v *Input, parallel bool, run register) {
	str := z.String().Min(3).Max(10)
	slice := z.Slice(z.String().Min(2).Max(10))
	single := z.Struct(z.Schema{"field": z.String().Min(3).Max(10)})
	simple := z.Struct(z.Schema{"string": z.String().Min(5).Max(10), "int": z.Int().GTE(5).LTE(10)})
	complex := newComplex()
	rules := z.String().Min(1).Min(2).Min(3).Min(4).Min(5).Min(6).Min(7).Min(8).Min(9).Min(10)
	run("string", func() bool { return listOK(str.Validate(&v.String)) })
	run("slice", func() bool { return objectOK(slice.Validate(&v.Slice)) })
	run("single", func() bool { return objectOK(single.Validate(&v.Single)) })
	run("simple", func() bool { return objectOK(simple.Validate(&v.Simple)) })
	run("complex", func() bool { return objectOK(complex.Validate(&v.Complex)) })
	run("rules", func() bool { return listOK(rules.Validate(&v.Rules)) })
	run("create", func() bool { return objectOK(newComplex().Validate(&v.Complex)) })
	if !parallel {
		run("flat", func() bool { return len(flat.Validate(&v.Flat)) == 0 && isbnChecksum(v.Flat.Isbn) })
		data := map[string]any{}
		if v.Flat != (Flat{}) {
			raw, err := json.Marshal(v.Flat)
			if err != nil {
				panic(err)
			}
			if err = json.Unmarshal(raw, &data); err != nil {
				panic(err)
			}
			data["age"] = v.Flat.Age
		}
		var dest Flat
		run("parse", func() bool { return len(flat.Parse(data, &dest)) == 0 && isbnChecksum(dest.Isbn) })
	}
}

func listOK(issues z.ZogIssueList) bool {
	if len(issues) == 0 {
		return true
	}
	z.Issues.CollectList(issues)
	return false
}

package stringcheck

import (
	"fmt"
	"reflect"
	"testing"
)

func fields(b *testing.B) {
	// Build ordinary Go structs with exactly the requested number of fields.
	sizes := inputs.Sizes
	for _, size := range sizes {
		fields := make([]reflect.StructField, size)
		for i := range fields {
			fields[i] = reflect.StructField{
				Name: fmt.Sprintf("Field%d", i),
				Type: reflect.TypeFor[string](),
				Tag:  `validate:"min=3,max=10" valid:"stringlength(3|10)"`,
			}
		}
		for _, errors := range append([]int{0}, sizes...) {
			if errors > size {
				break
			}
			name := fmt.Sprintf("fields=%d/errors=%d", size, errors)
			if !selected["serial/"+name] {
				continue
			}
			b.Run(name, func(b *testing.B) {
				input := reflect.New(reflect.StructOf(fields)).Elem()
				for i := range fields {
					value := "test"
					if i < errors {
						value = "t"
					}
					input.Field(i).SetString(value)
				}
				check, got := structCheck(input)
				if got != errors {
					b.Fatalf("got %d errors, want %d", got, errors)
				}
				for b.Loop() {
					check()
				}
			})
		}
	}
}

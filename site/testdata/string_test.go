package stringcheck

import (
	"fmt"
	"reflect"
	"testing"
)

func BenchmarkStringLength(b *testing.B) {
	for errors, value := range []string{"test", "t"} {
		b.Run(fmt.Sprintf("String/errors=%d", errors), func(b *testing.B) {
			if valid(&value) != (errors == 0) {
				b.Fatal("unexpected validation result")
			}
			for b.Loop() {
				valid(&value)
			}
		})
	}

	// Build ordinary Go structs with exactly the requested number of fields.
	sizes := []int{1, 5, 10, 25}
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
			b.Run(fmt.Sprintf("fields=%d/errors=%d", size, errors), func(b *testing.B) {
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

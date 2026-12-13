package stringcheck

import (
	"reflect"

	"github.com/Oudwins/zog"
)

var schema = zog.String().Min(3).Max(10)

func valid(value *string) bool {
	return len(schema.Validate(value)) == 0
}

func structCheck(input reflect.Value) (func(), int) {
	fields := zog.Schema{}
	for i := range input.NumField() {
		fields[input.Type().Field(i).Name] = zog.String().Min(3).Max(10)
	}
	form := zog.Struct(fields)
	ptr := input.Addr().Interface()
	issues := reflect.ValueOf(form.Validate(ptr))
	count := issues.Len()
	// Older Zog maps include a second reference to the first field error.
	if issues.Kind() == reflect.Map && issues.MapIndex(reflect.ValueOf("$first")).IsValid() {
		count--
	}
	return func() { form.Validate(ptr) }, count
}

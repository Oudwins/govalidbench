package stringcheck

import "github.com/Oudwins/zog"

var schema = zog.String().Min(3).Max(10)

func valid(value *string) bool {
	return len(schema.Validate(value)) == 0
}

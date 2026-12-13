package stringcheck

import "github.com/asaskevich/govalidator"

func valid(value *string) bool {
	minOK := govalidator.MinStringLength(*value, "3")
	maxOK := govalidator.MaxStringLength(*value, "10")
	return minOK && maxOK
}

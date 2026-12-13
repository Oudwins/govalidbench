package stringcheck

type Single struct {
	Field string `validate:"min=3,max=10" valid:"stringlength(3|10)"`
}

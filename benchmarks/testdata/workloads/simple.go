package stringcheck

type Simple struct {
	String string `validate:"min=5,max=10" valid:"stringlength(5|10)"`
	Int    int    `validate:"min=5,max=10" valid:"range(5|10)"`
}

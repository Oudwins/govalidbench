package stringcheck

type Nested struct {
	Test string `validate:"min=5,max=10" valid:"minstringlength(5),maxstringlength(10)"`
}

type Complex struct {
	BlankTag  string  `validate:""`
	Len       string  `validate:"len=10" valid:"stringlength(10|10)"`
	Min       string  `validate:"min=1" valid:"required,minstringlength(1)"`
	Max       string  `validate:"max=10" valid:"maxstringlength(10)"`
	MinMax    string  `validate:"min=1,max=10" valid:"minstringlength(1),maxstringlength(10)"`
	Email     string  `validate:"email" valid:"email"`
	Url       string  `validate:"url" valid:"url"`
	Int       int     `validate:"gte=3,lte=10" valid:"required,range(3|10)"`
	Color     string  `validate:"oneof=red green" valid:"required,in(red|green)"`
	Sub       *Nested `valid:"optional"`
	SubIgnore *Nested `validate:"-" valid:"-"`
	Anonymous struct {
		A string `validate:"min=5,max=10" valid:"stringlength(5|10)"`
	}
}

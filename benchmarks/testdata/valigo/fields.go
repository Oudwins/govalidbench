package stringcheck

import (
	"reflect"

	"github.com/insei/valigo"
)

type fields1 struct {
	Field0 string `validate:"min=3,max=10"`
}

type fields5 struct {
	Field0 string `validate:"min=3,max=10"`
	Field1 string `validate:"min=3,max=10"`
	Field2 string `validate:"min=3,max=10"`
	Field3 string `validate:"min=3,max=10"`
	Field4 string `validate:"min=3,max=10"`
}

type fields10 struct {
	Field0 string `validate:"min=3,max=10"`
	Field1 string `validate:"min=3,max=10"`
	Field2 string `validate:"min=3,max=10"`
	Field3 string `validate:"min=3,max=10"`
	Field4 string `validate:"min=3,max=10"`
	Field5 string `validate:"min=3,max=10"`
	Field6 string `validate:"min=3,max=10"`
	Field7 string `validate:"min=3,max=10"`
	Field8 string `validate:"min=3,max=10"`
	Field9 string `validate:"min=3,max=10"`
}

type fields25 struct {
	Field0  string `validate:"min=3,max=10"`
	Field1  string `validate:"min=3,max=10"`
	Field2  string `validate:"min=3,max=10"`
	Field3  string `validate:"min=3,max=10"`
	Field4  string `validate:"min=3,max=10"`
	Field5  string `validate:"min=3,max=10"`
	Field6  string `validate:"min=3,max=10"`
	Field7  string `validate:"min=3,max=10"`
	Field8  string `validate:"min=3,max=10"`
	Field9  string `validate:"min=3,max=10"`
	Field10 string `validate:"min=3,max=10"`
	Field11 string `validate:"min=3,max=10"`
	Field12 string `validate:"min=3,max=10"`
	Field13 string `validate:"min=3,max=10"`
	Field14 string `validate:"min=3,max=10"`
	Field15 string `validate:"min=3,max=10"`
	Field16 string `validate:"min=3,max=10"`
	Field17 string `validate:"min=3,max=10"`
	Field18 string `validate:"min=3,max=10"`
	Field19 string `validate:"min=3,max=10"`
	Field20 string `validate:"min=3,max=10"`
	Field21 string `validate:"min=3,max=10"`
	Field22 string `validate:"min=3,max=10"`
	Field23 string `validate:"min=3,max=10"`
	Field24 string `validate:"min=3,max=10"`
}

type fieldAdapter struct {
	typ       reflect.Type
	validator *valigo.Validator
}

var fieldAdapters = map[int]fieldAdapter{
	1:  {reflect.TypeFor[fields1](), tagged[fields1]()},
	5:  {reflect.TypeFor[fields5](), tagged[fields5]()},
	10: {reflect.TypeFor[fields10](), tagged[fields10]()},
	25: {reflect.TypeFor[fields25](), tagged[fields25]()},
}

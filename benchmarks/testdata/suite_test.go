package stringcheck

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

type Single struct {
	Field string `validate:"min=3,max=10" valid:"stringlength(3|10)"`
}

type Simple struct {
	String string `validate:"min=5,max=10" valid:"stringlength(5|10)"`
	Int    int    `validate:"min=5,max=10" valid:"range(5|10)"`
}

type Nested struct {
	Test string `validate:"min=5,max=10" valid:"minstringlength(5),maxstringlength(10)"`
}

type Complex struct {
	BlankTag  string  `validate:""`
	Len       string  `validate:"len=10" valid:"stringlength(10|10)"`
	Min       string  `validate:"min=1" valid:"minstringlength(1)"`
	Max       string  `validate:"max=10" valid:"maxstringlength(10)"`
	MinMax    string  `validate:"min=1,max=10" valid:"minstringlength(1),maxstringlength(10)"`
	Email     string  `validate:"email" valid:"email"`
	Url       string  `validate:"url" valid:"url"`
	Int       int     `validate:"gte=3,lte=10" valid:"range(3|10)"`
	Color     string  `validate:"oneof=red green" valid:"in(red|green)"`
	Sub       *Nested `valid:"optional"`
	SubIgnore *Nested `validate:"-" valid:"-"`
	Anonymous struct {
		A string `validate:"min=5,max=10" valid:"stringlength(5|10)"`
	}
}

type Flat struct {
	Id        string `json:"id" validate:"required,uuid4" valid:"required,uuidv4"`
	Name      string `json:"name" validate:"required" valid:"required"`
	Email     string `json:"email" validate:"required,email" valid:"required,email"`
	Age       int    `json:"age" validate:"required,min=18,max=100" valid:"required,range(18|100)"`
	Isbn      string `json:"isbn" validate:"required,isbn10" valid:"required,isbn10"`
	Address   string `json:"address" validate:"required" valid:"required"`
	City      string `json:"city" validate:"required,oneof='New York' 'Los Angeles' Chicago Houston Phoenix" valid:"required,in(New York|Los Angeles|Chicago|Houston|Phoenix)"`
	State     string `json:"state" validate:"required" valid:"required"`
	ZipCode   string `json:"zipCode" validate:"required" valid:"required"`
	Country   string `json:"country" validate:"required" valid:"required"`
	Website   string `json:"website" validate:"required,url" valid:"required,url"`
	CreatedAt string `json:"createdAt" validate:"required" valid:"required"`
}

type register func(string, func() bool)

type Input struct {
	String  string
	Slice   []string
	Single  Single
	Simple  Simple
	Complex Complex
	Rules   string
	Flat    Flat
}

//go:embed inputs.json
var fixtures []byte

var inputs struct {
	Sizes   []int
	Valid   Input
	Invalid Input
}

func init() {
	if err := json.Unmarshal(fixtures, &inputs); err != nil {
		panic(err)
	}
}

func representative(b *testing.B, parallel bool) {
	for _, outcome := range []string{"valid", "invalid"} {
		input := inputs.Valid
		if outcome == "invalid" {
			input = inputs.Invalid
		}
		run := func(name string, check func() bool) {
			b.Run(name+"/"+outcome, func(b *testing.B) {
				if check() != (outcome == "valid") {
					b.Fatal("unexpected validation result")
				}
				if parallel {
					b.ResetTimer()
					b.RunParallel(func(pb *testing.PB) {
						for pb.Next() {
							check()
						}
					})
				} else {
					for b.Loop() {
						check()
					}
				}
			})
		}
		scenarios(&input, parallel, run)
	}
}

func BenchmarkParallel(b *testing.B) {
	representative(b, true)
}

func BenchmarkSerial(b *testing.B) {
	representative(b, false)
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

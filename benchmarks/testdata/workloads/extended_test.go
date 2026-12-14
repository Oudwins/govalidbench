package stringcheck

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type item struct {
	SKU      string `validate:"required,min=3,max=12" valid:"required,stringlength(3|12)"`
	Quantity int    `validate:"gte=1,lte=100" valid:"required,range(1|100)"`
}

type basket struct {
	Items []item `validate:"dive"`
}

type node struct {
	Value string `validate:"required,min=3"`
	Child *node  `validate:"omitempty"`
}

type profile struct {
	A string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
	B string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
	C string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
	D string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
	E string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
	F string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
}

type account struct {
	Email    string `validate:"required,email" valid:"required,email"`
	Password string `validate:"required,min=8" valid:"required,minstringlength(8)"`
	Confirm  string `validate:"required" valid:"required"`
	Nickname string `validate:"omitempty,min=3" valid:"optional,minstringlength(3)"`
}

type address struct {
	City string `validate:"required,min=2"`
	Zip  string `validate:"required,len=5"`
}

type order struct {
	Shipping address
	Items    []item `validate:"dive"`
	Coupon   string `validate:"omitempty,oneof=SAVE10 SAVE20"`
}

// Only declared capabilities are scheduled. Each adapter prepares its own
// validators once, before conformance checks and the timed loop.
type checks struct {
	row        func(*item) bool
	collection func(*basket) bool
	depth      func(*node) bool
	optional   func(*profile) bool
	parse      func(map[string]any, *item) bool
	register   func(*account) bool
	checkout   func(*order) bool
}

func BenchmarkExtended(b *testing.B) {
	for key := range strings.SplitSeq(os.Getenv("BENCH_EXTENDED"), ",") {
		name, input, ok := strings.Cut(key, "/")
		if !ok {
			continue
		}
		b.Run(key, func(b *testing.B) {
			n, err := strconv.Atoi(input)
			switch name {
			case "depth", "collection":
				if err != nil || n < 1 {
					b.Fatal("expected positive size")
				}
			case "optional":
				if err != nil || n < 0 || n > 100 || n%50 != 0 {
					b.Fatal("expected 0, 50 or 100 percent")
				}
			case "import":
				if err != nil || n < 0 || n > 100 {
					b.Fatal("expected 0 to 100 percent")
				}
			case "coerce", "registration", "checkout":
				if input != "valid" && input != "invalid" {
					b.Fatal("expected valid or invalid input")
				}
			case "collectionMode":
				if input != "first" && input != "all" {
					b.Fatal("expected first or all")
				}
			}
			depth := 1
			if name == "depth" {
				depth = n
			}
			c := extendedChecks(depth)
			good := item{"SKU-123", 2}
			bad := item{"SKU-123", 101}
			switch name {
			case "collection":
				v := basket{Items: slices.Repeat([]item{good}, n)}
				v.Items[n-1] = item{"x", 2}
				if c.collection(&v) {
					b.Fatal("accepted short SKU")
				}
				v.Items[n-1] = bad
				if c.collection(&v) {
					b.Fatal("accepted invalid final item")
				}
				v.Items[n-1] = good
				if !c.collection(&v) {
					b.Fatal("rejected valid collection")
				}
				for b.Loop() {
					c.collection(&v)
				}
			case "depth":
				root := &node{Value: "test"}
				leaf := root
				for i := 1; i < n; i++ {
					leaf.Child = &node{Value: "test"}
					leaf = leaf.Child
				}
				leaf.Value = "x"
				if c.depth(root) {
					b.Fatal("accepted invalid leaf")
				}
				leaf.Value = "test"
				if !c.depth(root) {
					b.Fatal("rejected valid tree")
				}
				for b.Loop() {
					c.depth(root)
				}
			case "optional":
				var v profile
				if n >= 50 {
					v.A, v.C, v.E = "abc", "abc", "abc"
				}
				if n == 100 {
					v.B, v.D, v.F = "abc", "abc", "abc"
				}
				if !c.optional(&v) || c.optional(&profile{F: "x"}) {
					b.Fatal("optional fields must accept missing values and reject short ones")
				}
				for b.Loop() {
					c.optional(&v)
				}
			case "coerce":
				data := map[string]any{"SKU": good.SKU, "Quantity": "2"}
				var dst item
				if !c.parse(data, &dst) || dst != good {
					b.Fatalf("wrong parsed output: %+v", dst)
				}
				data["Quantity"] = "101"
				if c.parse(data, &dst) {
					b.Fatal("accepted out-of-range quantity")
				}
				data["Quantity"] = "two"
				if c.parse(data, &dst) {
					b.Fatal("accepted non-numeric quantity")
				}
				if input == "valid" {
					data["Quantity"] = "2"
				}
				for b.Loop() {
					c.parse(data, &dst)
				}
			case "registration":
				// All adapters use the same digit and confirmation checks.
				validate := func(v *account) bool {
					return c.register(v) && strings.ContainsAny(v.Password, "0123456789") && v.Password == v.Confirm
				}
				v := account{"alice@example.org", "long-pass1", "long-pass1", "Alice"}
				if !validate(&v) {
					b.Fatal("rejected valid registration")
				}
				for _, change := range []func(*account){
					func(a *account) { a.Email = "bad" },
					func(a *account) { a.Password, a.Confirm = "short1", "short1" },
					func(a *account) { a.Password, a.Confirm = "no-digits", "no-digits" },
					func(a *account) { a.Nickname = "x" },
					func(a *account) { a.Confirm = "different" },
				} {
					broken := v
					change(&broken)
					if validate(&broken) {
						b.Fatalf("accepted invalid registration: %+v", broken)
					}
				}
				v.Nickname = ""
				if !validate(&v) {
					b.Fatal("nickname must be optional")
				}
				if input == "invalid" {
					v.Confirm = "different"
				}
				for b.Loop() {
					validate(&v)
				}
			case "checkout":
				v := order{address{"Boston", "02110"}, []item{good, good, good}, "SAVE10"}
				if !c.checkout(&v) {
					b.Fatal("rejected valid order")
				}
				v.Shipping.City = "X"
				if c.checkout(&v) {
					b.Fatal("accepted short city")
				}
				v.Shipping.City = "Boston"
				v.Shipping.Zip = "1"
				if c.checkout(&v) {
					b.Fatal("accepted invalid ZIP length")
				}
				v.Shipping.Zip = "02110"
				v.Coupon = "INVALID"
				if c.checkout(&v) {
					b.Fatal("accepted unknown coupon")
				}
				v.Coupon = "SAVE10"
				v.Items[1] = bad
				if c.checkout(&v) {
					b.Fatal("accepted invalid quantity")
				}
				if input == "valid" {
					v.Items[1] = good
				}
				for b.Loop() {
					c.checkout(&v)
				}
			case "position", "collectionMode", "import":
				size := 25
				var invalid []int
				switch name {
				case "position":
					index, ok := map[string]int{"first": 0, "middle": 12, "last": 24}[input]
					if !ok {
						b.Fatal("unknown error position")
					}
					invalid = []int{index}
				case "collectionMode":
					invalid = []int{2, 7, 12, 17, 22}
				case "import":
					size = 200
					// Spread the invalid rows evenly through the batch.
					for i := 0; i < size*n/100; i++ {
						invalid = append(invalid, i*100/n)
					}
				}
				if !c.row(&good) || c.row(&bad) || c.row(&item{"x", 2}) {
					b.Fatal("incorrect SKU or quantity validation")
				}
				rows := slices.Repeat([]item{good}, size)
				for _, i := range invalid {
					rows[i] = bad
				}
				first := name == "position" || name == "collectionMode" && input == "first"
				scan := func() []int {
					var indexes []int
					for i := range rows {
						if !c.row(&rows[i]) {
							indexes = append(indexes, i)
							if first {
								break
							}
						}
					}
					return indexes
				}
				if first {
					invalid = invalid[:1]
				}
				if got := scan(); !slices.Equal(got, invalid) {
					b.Fatalf("got bad rows %v, want %v", got, invalid)
				}
				for b.Loop() {
					scan()
				}
			default:
				b.Fatal("unknown scenario", name)
			}
		})
	}
}

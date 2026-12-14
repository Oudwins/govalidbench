package stringcheck

import z "github.com/Oudwins/zog"

func extendedChecks(depth int) checks {
	product := z.Struct(z.Schema{
		"SKU":      z.String().Required().Min(3).Max(12),
		"Quantity": z.Int().Required().GTE(1).LTE(100),
	})
	collection := z.Struct(z.Schema{"Items": z.Slice(product)})
	tree := z.Struct(z.Schema{"Value": z.String().Required().Min(3)})
	for i := 1; i < depth; i++ {
		tree = z.Struct(z.Schema{"Value": z.String().Required().Min(3), "Child": z.Ptr(tree)})
	}
	fields := z.Schema{}
	for _, name := range []string{"A", "B", "C", "D", "E", "F"} {
		fields[name] = z.String().Optional().Min(3)
	}
	optional := z.Struct(fields)
	registration := z.Struct(z.Schema{
		"Email":    z.String().Required().Email(),
		"Password": z.String().Required().Min(8),
		"Confirm":  z.String().Required(),
		"Nickname": z.String().Optional().Min(3),
	})
	checkout := z.Struct(z.Schema{
		"Shipping": z.Struct(z.Schema{"City": z.String().Required().Min(2), "Zip": z.String().Required().Len(5)}),
		"Items":    z.Slice(product),
		"Coupon":   z.String().Optional().OneOf([]string{"SAVE10", "SAVE20"}),
	})
	return checks{
		row:        func(v *item) bool { return objectOK(product.Validate(v)) },
		collection: func(v *basket) bool { return objectOK(collection.Validate(v)) },
		depth:      func(v *node) bool { return objectOK(tree.Validate(v)) },
		optional:   func(v *profile) bool { return objectOK(optional.Validate(v)) },
		parse:      func(m map[string]any, v *item) bool { return objectOK(product.Parse(m, v)) },
		register:   func(v *account) bool { return objectOK(registration.Validate(v)) },
		checkout:   func(v *order) bool { return objectOK(checkout.Validate(v)) },
	}
}

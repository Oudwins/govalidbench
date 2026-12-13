package stringcheck

import "testing"

func BenchmarkStringLength(b *testing.B) {
	for _, input := range []struct {
		name, value string
		want        bool
	}{
		{"Valid", "test", true},
		{"Invalid", "t", false},
	} {
		b.Run(input.name, func(b *testing.B) {
			if valid(&input.value) != input.want {
				b.Fatal("unexpected validation result")
			}
			for b.Loop() {
				valid(&input.value)
			}
		})
	}
}

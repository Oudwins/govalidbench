package stringcheck

import (
	_ "embed"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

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

var selected = map[string]bool{}

func init() {
	for key := range strings.SplitSeq(os.Getenv("BENCH_KEYS"), ",") {
		selected[key] = true
	}
	if err := json.Unmarshal(fixtures, &inputs); err != nil {
		panic(err)
	}
}

func representative(b *testing.B, parallel bool) {
	mode := "serial"
	if parallel {
		mode = "parallel"
	}
	for _, outcome := range []string{"valid", "invalid"} {
		input := inputs.Valid
		if outcome == "invalid" {
			input = inputs.Invalid
		}
		run := func(name string, check func() bool) {
			if !selected[mode+"/"+name+"/"+outcome] {
				return
			}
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
	fields(b)
}

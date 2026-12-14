package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"golang.org/x/perf/benchmath"
)

type report struct {
	Started     time.Time           `json:"started"`
	Library     string              `json:"library"`
	Go          string              `json:"go"`
	Adapter     string              `json:"adapter"`
	Label       string              `json:"label,omitempty"`
	Base        string              `json:"base"`
	Baseline    string              `json:"baseline"`
	Candidate   string              `json:"candidate"`
	Profile     string              `json:"profile"`
	Filter      string              `json:"workload,omitempty"`
	Samples     int                 `json:"samples"`
	Duration    int                 `json:"durationMs"`
	Tolerance   float64             `json:"tolerance"`
	Provisional bool                `json:"provisional"`
	Correctness string              `json:"correctness"`
	Verdict     string              `json:"verdict"`
	Error       string              `json:"error,omitempty"`
	Results     []comparison        `json:"results,omitempty"`
	Summary     map[string]*float64 `json:"summary,omitempty"`
	Improved    int                 `json:"improved"`
	Regressed   int                 `json:"regressed"`
	Unchanged   int                 `json:"unchanged"`
}

type comparison struct {
	Workload  string   `json:"workload"`
	Metric    string   `json:"metric"`
	Base      float64  `json:"base"`
	Candidate float64  `json:"candidate"`
	Delta     *float64 `json:"delta_pct"`
	P         float64  `json:"p"`
	Verdict   string   `json:"verdict"`
}

func (l *localRun) compare(o localOptions, r *report) error {
	if err := l.selectCases(o.profile, o.filter); err != nil {
		return err
	}
	r.Samples, r.Duration = l.suite.Samples, l.suite.Duration
	r.Provisional = o.profile == "quick"
	root, err := os.MkdirTemp(l.dirCache, "build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	base := o.base
	if !strings.HasPrefix(base, "bin:") {
		base, r.Base, err = l.archive(root, o.base)
		if err != nil {
			return err
		}
	}
	before, id, err := l.build(root, base)
	if err != nil {
		return fmt.Errorf("baseline: %w", err)
	}
	r.Baseline = id
	after, id, err := l.build(root, l.source)
	if err != nil {
		return fmt.Errorf("candidate: %w", err)
	}
	r.Candidate = id
	if _, err = invoke(goCommand(l.source, r.Go, "test", "-mod=readonly", "./...")); err != nil {
		return fmt.Errorf("candidate tests: %w", err)
	}
	r.Correctness = "passed"

	// Alternate order to spread warm-up and frequency changes over both builds.
	s := l.suite
	s.Samples = 1
	jobs := [2]*job{&before, &after}
	results := [2]map[string][]sample{{}, {}}
	for round := range r.Samples {
		for turn := range 2 {
			i := (round + turn) % 2
			rows, err := jobs[i].timeGo(s)
			if err != nil {
				return err
			}
			for _, w := range l.pending {
				samples := rows[w.Key]
				if len(samples) != 1 || !samples[0].valid(false) {
					return fmt.Errorf("invalid sample for %s", w.Key)
				}
				results[i][w.Key] = append(results[i][w.Key], samples[0])
			}
		}
	}
	r.analyze(l.pending, results[0], results[1])
	return nil
}

var metrics = []struct {
	name  string
	value func(sample) float64
}{
	{"ns/op", func(s sample) float64 { return s.Time }},
	{"B/op", func(s sample) float64 { return float64(*s.Bytes) }},
	{"allocs/op", func(s sample) float64 { return float64(*s.Allocs) }},
}

func delta(base, candidate float64) *float64 {
	if base == 0 && candidate != 0 {
		return nil
	}
	pct := 0.0
	if base != 0 {
		pct = 100 * (candidate - base) / base
	}
	return &pct
}

func distribution(samples []sample, value func(sample) float64) *benchmath.Sample {
	values := make([]float64, len(samples))
	for i, s := range samples {
		values[i] = value(s)
	}
	return benchmath.NewSample(values, &benchmath.DefaultThresholds)
}

func (r *report) analyze(cases []workload, before, after map[string][]sample) {
	r.Verdict = "inconclusive"
	r.Summary = map[string]*float64{}
	// Bonferroni correction across all measured workloads and metrics.
	alpha := 0.05 / float64(len(cases)*len(metrics))
	for _, m := range metrics {
		var sumBase, sumCandidate float64
		for _, w := range cases {
			a, b := distribution(before[w.Key], m.value), distribution(after[w.Key], m.value)
			test := benchmath.AssumeNothing
			x, y := test.Summary(a, 0.95).Center, test.Summary(b, 0.95).Center
			p := test.Compare(a, b).P
			row := comparison{w.Key, m.name, x, y, delta(x, y), p, "unchanged"}
			changed := p < alpha && (row.Delta == nil || math.Abs(*row.Delta) > r.Tolerance)
			switch {
			case r.Baseline != "" && r.Baseline == r.Candidate:
				r.Unchanged++
			case (x == 0 && y > 0 && m.name == "allocs/op") || (changed && y > x):
				row.Verdict = "regressed"
				r.Regressed++
				r.Verdict = "regressed"
			case changed && y < x:
				row.Verdict = "improved"
				r.Improved++
				if r.Regressed == 0 {
					r.Verdict = "improved"
				}
			default:
				r.Unchanged++
			}
			r.Results = append(r.Results, row)
			sumBase += x
			sumCandidate += y
		}
		r.Summary[m.name] = delta(sumBase, sumCandidate)
	}
}

func (r report) print() {
	fmt.Printf("%s · %s · %s · %s\n", r.Library, r.Go, r.Profile, r.Verdict)
	fmt.Printf("Baseline %s\nCandidate %s\n", r.Baseline, r.Candidate)
	for _, v := range r.Results {
		d := "new"
		if v.Delta != nil {
			d = fmt.Sprintf("%+.2f%%", *v.Delta)
		}
		fmt.Printf("%-32s %-10s %10g → %-10g %9s  %s\n", v.Workload, v.Metric, v.Base, v.Candidate, d, v.Verdict)
	}
	if r.Provisional {
		fmt.Println("Provisional. Confirm with standard or full before keeping this change.")
	}
}

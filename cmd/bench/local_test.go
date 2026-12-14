package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLocalSelection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/Oudwins/zog\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		profile, filter string
		count           int
	}{
		{"quick", "", 7}, {"full", "", 73}, {"standard", "parse,serial/complex/valid", 3},
		{"custom", "serial/parse/valid,parse", 2}, {"custom", "", 0}, {"quick", "string,typo", 0},
	} {
		l, err := openLocal(localOptions{source: dir})
		if err != nil {
			t.Fatal(err)
		}
		err = l.selectCases(tc.profile, tc.filter)
		if tc.count == 0 {
			if err == nil {
				t.Errorf("accepted filter %q", tc.filter)
			}
		} else if err != nil || len(l.pending) != tc.count {
			t.Errorf("%s %q: %d cases, %v", tc.profile, tc.filter, len(l.pending), err)
		}
	}
}

func TestLocalComparison(t *testing.T) {
	samples := func(ns float64, allocs int64) map[string][]sample {
		return map[string][]sample{"test": slices.Repeat([]sample{{Time: ns, Bytes: new(int64), Allocs: &allocs}}, 10)}
	}
	for _, tc := range []struct {
		name    string
		time    float64
		allocs  int64
		verdict string
	}{
		{"below tolerance", 98, 0, "inconclusive"},
		{"improvement", 85, 0, "improved"},
		{"allocation overrides speedup", 80, 1, "regressed"},
		{"slower", 125, 0, "regressed"},
	} {
		r := report{Tolerance: 3}
		r.analyze([]workload{{Key: "test"}}, samples(100, 0), samples(tc.time, tc.allocs))
		if r.Verdict != tc.verdict {
			t.Errorf("%s: got %s", tc.name, r.Verdict)
		}
		if tc.allocs > 0 && r.Summary["allocs/op"] != nil {
			t.Error("percent change from zero should be null")
		}
	}
}

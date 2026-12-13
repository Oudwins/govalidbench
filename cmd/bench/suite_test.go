package main

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestAdapterRanges(t *testing.T) {
	t.Chdir("../..")
	var lib library
	if err := load(fixtures+"/zog/library.json", &lib); err != nil {
		t.Fatal(err)
	}
	for version, file := range map[string]string{"v0.21.10": "map.go", "v0.22.0": "list.go"} {
		a, err := lib.resolve(version)
		if err != nil || !slices.Contains(a.Files, file) {
			t.Fatalf("%s: expected %s, got %v (%v)", version, file, a.Files, err)
		}
	}
	if _, err := lib.resolve("v99.0.0"); err == nil {
		t.Fatal("unknown API accepted")
	}
	lib.Adapters = append(lib.Adapters, lib.Adapters[0])
	if _, err := lib.resolve("v0.17.2"); err == nil {
		t.Fatal("ambiguous API accepted")
	}
}

func TestCacheScope(t *testing.T) {
	s := suite{Samples: 1, Duration: 50, CPUs: map[string]int{"serial": 1, "parallel": 4}, Parallel: []string{"complex", "string"}}
	cases := s.workloads(nil)
	files := map[string][]byte{"list.go": []byte("old")}
	a := adapter{Files: []string{"list.go"}}
	inputs := inputs{Valid: map[string]json.RawMessage{"complex": json.RawMessage(`{"int":5}`)}}
	before := map[string]string{}
	for _, w := range cases {
		before[w.Key] = s.fingerprint(w, inputs, files, a, false)
	}
	inputs.Valid["complex"] = json.RawMessage(`{"int":6}`)
	for _, w := range cases {
		changed := s.fingerprint(w, inputs, files, a, false) != before[w.Key]
		if changed != (w.Scenario == "complex" && w.Input == "valid") {
			t.Errorf("wrong invalidation for %s", w.Key)
		}
	}
	files["list.go"] = []byte("new")
	for _, w := range cases {
		if s.fingerprint(w, inputs, files, a, false) == before[w.Key] {
			t.Errorf("stale adapter result for %s", w.Key)
		}
	}
}

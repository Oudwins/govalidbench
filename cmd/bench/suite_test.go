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

func TestCompilerRequirementCache(t *testing.T) {
	path := t.TempDir() + "/release.json"
	r := release{Library: "validator", Module: "example.com/validator", Version: "v1.0.0"}
	env := environment{Go: "go1.24.13"}
	saved := cache{release: r, Environment: env}
	saved.Revision, saved.RequiresGo = "2026-10-29", "go1.26.0"
	if err := save(path, saved); err != nil {
		t.Fatal(err)
	}
	for _, refresh := range []bool{false, true} {
		j := job{path: path, cache: cache{release: r, Environment: env}, adapter: adapter{Capabilities: []string{"string"}}}
		w := workload{Scenario: "string", Key: "serial/string/valid", Mode: "serial"}
		if err := j.plan(suite{}, inputs{}, []workload{w}, options{refresh: refresh}); err != nil {
			t.Fatal(err)
		}
		if refresh && (len(j.pending) != 1 || j.RequiresGo != "") {
			t.Fatal("refresh should retry the unsupported release")
		}
		if !refresh && (len(j.pending) != 0 || j.RequiresGo != saved.RequiresGo) {
			t.Fatal("a cached compiler requirement should skip measurement")
		}
	}
}

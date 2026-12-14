package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
)

const fixtures = "benchmarks/testdata"

type suite struct {
	Libraries  []string       `json:"libraries"`
	Samples    int            `json:"samples"`
	Duration   int            `json:"durationMs"`
	CPUs       map[string]int `json:"gomaxprocs"`
	Parallel   []string       `json:"parallel"`
	SerialOnly []string       `json:"serialOnly"`
	Extended   []struct {
		Scenario string   `json:"scenario"`
		Inputs   []string `json:"inputs"`
	} `json:"extended"`
}
type adapter struct {
	Range        string
	Module       string
	Files        []string
	Capabilities []string
	Assisted     []string
	Unsupported  map[string]string
}
type library struct {
	Module   string
	Versions []string
	Adapters []adapter
}

func (l library) resolve(version string) (adapter, error) {
	v, err := semver.StrictNewVersion(strings.TrimPrefix(version, "v"))
	if err != nil {
		return adapter{}, err
	}
	var matches []adapter
	for _, a := range l.Adapters {
		constraint, err := semver.NewConstraint(a.Range)
		if err != nil {
			return adapter{}, err
		}
		if constraint.Check(v) {
			matches = append(matches, a)
		}
	}
	if len(matches) != 1 {
		return adapter{}, fmt.Errorf("%s matches %d adapters, expected one", version, len(matches))
	}
	a := matches[0]
	if a.Module == "" {
		a.Module = l.Module
	}
	if len(a.Files) == 0 || len(a.Capabilities) == 0 {
		return adapter{}, fmt.Errorf("missing adapter files or capabilities for %s", version)
	}
	return a, nil
}

type workload struct {
	Key      string `json:"key"`
	Mode     string `json:"mode"`
	Scenario string `json:"scenario"`
	Input    string `json:"input,omitempty"`
	Fields   int    `json:"fields,omitempty"`
	Errors   *int   `json:"errors,omitempty"`
	Extended bool   `json:"extended,omitempty"`
}

type inputs struct {
	Sizes          []int
	Valid, Invalid map[string]json.RawMessage
}

func (s suite) workloads(sizes []int) []workload {
	var out []workload
	for _, mode := range []string{"serial", "parallel"} {
		names := s.Parallel
		if mode == "serial" {
			names = slices.Concat(names, s.SerialOnly)
		}
		for _, name := range names {
			for _, input := range []string{"valid", "invalid"} {
				out = append(out, workload{Key: mode + "/" + name + "/" + input, Mode: mode, Scenario: name, Input: input})
			}
		}
	}
	for _, size := range sizes {
		for _, n := range append([]int{0}, sizes...) {
			if n > size {
				break
			}
			out = append(out, workload{Key: fmt.Sprintf("serial/fields=%d/errors=%d", size, n), Mode: "serial", Scenario: "fields", Fields: size, Errors: &n})
		}
	}
	for _, group := range s.Extended {
		for _, input := range group.Inputs {
			out = append(out, workload{Key: "serial/" + group.Scenario + "/" + input, Mode: "serial", Scenario: group.Scenario, Input: input, Extended: true})
		}
	}
	return out
}

// The version list isn't part of a measurement. Hash the files compiled for
// this adapter and only the shared type and input used by this workload.
func (s suite) fingerprint(w workload, data inputs, files map[string][]byte, a adapter, js bool) string {
	name := w.Scenario
	switch name {
	case "parse":
		name = "flat"
	case "create":
		name = "complex"
	case "fields":
		name = "fields_test"
	}
	input := data.Valid[name]
	if w.Input == "invalid" {
		input = data.Invalid[name]
	}
	parts := []any{w, s.Samples, s.Duration, input}
	if w.Extended {
		parts = append(parts, s.CPUs[w.Mode], files["extended_test.go"])
	} else if !js {
		parts = append(parts, s.CPUs[w.Mode], files["suite_test.go"], files[name+".go"])
	}
	for _, file := range a.Files {
		if w.Extended || file != "extended.go" {
			parts = append(parts, files[file])
		}
	}
	return digest(parts)
}

func digest(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))[:24]
}

func load(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func sources(root fs.FS, lib string, a adapter) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range a.Files {
		if filepath.Base(name) != name {
			return nil, fmt.Errorf("invalid adapter filename %s", name)
		}
		b, err := fs.ReadFile(root, "testdata/"+lib+"/"+name)
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	if lib != "zod" {
		shared, err := fs.ReadDir(root, "testdata/workloads")
		if err != nil {
			return nil, err
		}
		for _, entry := range shared {
			name := entry.Name()
			if !strings.HasSuffix(name, ".go") && name != "inputs.json" {
				continue
			}
			b, err := fs.ReadFile(root, "testdata/workloads/"+name)
			if err != nil {
				return nil, err
			}
			files[name] = b
		}
	}
	return files, nil
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type environment struct {
	Go      string `json:"go"`
	OS      string `json:"goos"`
	Arch    string `json:"goarch"`
	CPU     string `json:"cpu"`
	Node    string `json:"node"`
	Workers int    `json:"workers"`
}

type sample struct {
	Iterations int64   `json:"iterations"`
	Time       float64 `json:"ns/op"`
	Bytes      *int64  `json:"B/op,omitempty"`
	Allocs     *int64  `json:"allocs/op,omitempty"`
}

type entry struct {
	Fingerprint string   `json:"fingerprint"`
	Measured    string   `json:"measured"`
	Samples     []sample `json:"samples"`
}

func (e entry) valid(count int, js bool) bool {
	if e.Measured == "" || len(e.Samples) != count {
		return false
	}
	for _, s := range e.Samples {
		if s.Iterations < 1 || s.Time <= 0 {
			return false
		}
		if !js && (s.Bytes == nil || *s.Bytes < 0 || s.Allocs == nil || *s.Allocs < 0) {
			return false
		}
	}
	return true
}

type release struct {
	Library  string `json:"library"`
	Module   string `json:"module,omitempty"`
	Version  string `json:"version"`
	Revision string `json:"revision,omitempty"`
}

type cache struct {
	release
	Environment environment      `json:"environment"`
	Results     map[string]entry `json:"results"`
}

type job struct {
	cache
	adapter      adapter
	files        map[string][]byte
	path         string
	pending      []workload
	fingerprints map[string]string
	dir          string
}

func (j *job) js() bool { return j.Library == "zod" }

func (j *job) plan(s suite, data inputs, workloads []workload, o options) error {
	var saved cache
	if err := load(j.path, &saved); err == nil {
		if saved.Library != j.Library || saved.Version != j.Version || saved.Environment != j.Environment {
			return fmt.Errorf("cache identity mismatch in %s", j.path)
		}
		if saved.Module == j.Module && (j.js() || saved.Revision != "") {
			j.cache = saved
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	j.fingerprints = map[string]string{}
	for _, w := range workloads {
		if !j.supports(w) {
			continue
		}
		hash := s.fingerprint(w, data, j.files, j.adapter, j.js())
		j.fingerprints[w.Key] = hash
		if !o.matches(w) {
			continue
		}
		e := j.Results[w.Key]
		if o.refresh || e.Fingerprint != hash || !e.valid(s.Samples, j.js()) {
			j.pending = append(j.pending, w)
		}
	}
	return nil
}

func save(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".bench-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0644); err != nil {
		f.Close()
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	err = enc.Encode(v)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

type revision struct {
	release
	Capabilities []string            `json:"capabilities"`
	Measured     map[string]string   `json:"measured"`
	Results      map[string][]sample `json:"results"`
}

func export(path string, s suite, env environment, workloads []workload, jobs []*job) error {
	var revisions []revision
	var zod revision
	for _, j := range jobs {
		if len(j.pending) > 0 {
			return fmt.Errorf("%s %s: missing or outdated %s, run npm run measure", j.Library, j.Version, j.pending[0].Key)
		}
		r := revision{j.release, j.adapter.Capabilities, map[string]string{}, map[string][]sample{}}
		for key := range j.fingerprints {
			e := j.Results[key]
			r.Results[key] = e.Samples
			r.Measured[key] = e.Measured
		}
		if j.js() {
			zod = r
		} else {
			revisions = append(revisions, r)
		}
	}
	run := struct {
		environment
		Samples  int            `json:"samples"`
		Duration int            `json:"durationMs"`
		CPUs     map[string]int `json:"gomaxprocs"`
	}{env, s.Samples, s.Duration, s.CPUs}
	return save(path, map[string]any{"run": run, "workloads": workloads, "revisions": revisions, "zod": zod})
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func invoke(cmd *exec.Cmd) ([]byte, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w\n%s%s", cmd, err, stderr.Bytes(), out)
	}
	return out, nil
}

func (j *job) prepare(root string, s suite) error {
	fmt.Println("Preparing", j.Library, j.Version)
	if j.js() {
		_, err := j.zod(s, true)
		return err
	}
	j.dir = filepath.Join(root, j.Library, j.Version)
	if err := os.MkdirAll(j.dir, 0755); err != nil {
		return err
	}
	for name, src := range j.files {
		if err := os.WriteFile(filepath.Join(j.dir, name), src, 0644); err != nil {
			return err
		}
	}
	mod := fmt.Sprintf("module stringcheck\n\ngo 1.26.0\n\nrequire %s %s\n", j.Module, j.Version)
	if err := os.WriteFile(filepath.Join(j.dir, "go.mod"), []byte(mod), 0644); err != nil {
		return err
	}
	goCmd := func(args ...string) ([]byte, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = j.dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
		return invoke(cmd)
	}
	if _, err := goCmd("test", "-c", "-mod=mod", "-o", "suite.test"); err != nil {
		return err
	}
	version, err := goCmd("env", "GOVERSION")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(version)) != j.Environment.Go {
		return fmt.Errorf("runner uses %s but go command uses %s", j.Environment.Go, version)
	}
	meta, err := goCmd("list", "-m", "-json", j.Module)
	if err != nil {
		return err
	}
	var revision struct {
		Version string
		Time    time.Time
	}
	if err = json.Unmarshal(meta, &revision); err != nil {
		return err
	}
	if revision.Version != j.Version || revision.Time.IsZero() {
		return fmt.Errorf("invalid module resolution: %s", meta)
	}
	j.Revision = revision.Time.UTC().Format(time.DateOnly)
	// Check each selected outcome once before the timing phase.
	results, err := j.goBench(".", "1x", 1, 1)
	if err != nil {
		return err
	}
	for _, w := range j.pending {
		if len(results[w.Key]) != 1 {
			return fmt.Errorf("adapter did not run %s", w.Key)
		}
	}
	return nil
}

func (j *job) goBench(pattern, duration string, cpu, count int) (map[string][]sample, error) {
	keys := make([]string, len(j.pending))
	for i, w := range j.pending {
		keys[i] = w.Key
	}
	cmd := exec.Command(filepath.Join(j.dir, "suite.test"), "-test.run=^$", "-test.bench="+pattern, "-test.benchmem",
		"-test.benchtime="+duration, fmt.Sprintf("-test.count=%d", count), fmt.Sprintf("-test.cpu=%d", cpu))
	cmd.Dir = j.dir
	cmd.Env = append(os.Environ(), "BENCH_KEYS="+strings.Join(keys, ","))
	out, err := invoke(cmd)
	if err != nil {
		return nil, err
	}
	return parseOutput(string(out), cpu)
}

func parseOutput(out string, cpu int) (map[string][]sample, error) {
	results := map[string][]sample{}
	for line := range strings.SplitSeq(out, "\n") {
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		var name string
		var bytes, allocs int64
		v := sample{Bytes: &bytes, Allocs: &allocs}
		if _, err := fmt.Sscanf(line, "%s %d %f ns/op %d B/op %d allocs/op", &name, &v.Iterations, &v.Time, &bytes, &allocs); err != nil {
			return nil, fmt.Errorf("invalid benchmark output %q: %w", line, err)
		}
		key := strings.TrimPrefix(name, "Benchmark")
		if cpu > 1 {
			key = strings.TrimSuffix(key, "-"+strconv.Itoa(cpu))
		}
		mode, rest, _ := strings.Cut(key, "/")
		key = strings.ToLower(mode) + "/" + rest
		results[key] = append(results[key], v)
	}
	return results, nil
}

func (j *job) zod(s suite, check bool) (map[string][]sample, error) {
	cmd := exec.Command("node", filepath.Join(fixtures, j.Library, j.adapter.Files[0]))
	data, err := json.Marshal(map[string]any{"workloads": j.pending, "version": j.Version, "run": s, "check": check})
	if err != nil {
		return nil, err
	}
	cmd.Stdin = bytes.NewReader(data)
	out, err := invoke(cmd)
	if err != nil {
		return nil, err
	}
	var results map[string][]sample
	err = json.Unmarshal(out, &results)
	return results, err
}

func (j *job) measure(s suite) error {
	fmt.Printf("Measuring %s %s (%d workloads)\n", j.Library, j.Version, len(j.pending))
	results := map[string][]sample{}
	if j.js() {
		var err error
		results, err = j.zod(s, false)
		if err != nil {
			return err
		}
	} else {
		for _, mode := range []string{"serial", "parallel"} {
			if !slices.ContainsFunc(j.pending, func(w workload) bool { return w.Mode == mode }) {
				continue
			}
			rows, err := j.goBench("(?i)^Benchmark"+mode+"$", fmt.Sprintf("%dms", s.Duration), s.CPUs[mode], s.Samples)
			if err != nil {
				return err
			}
			maps.Copy(results, rows)
		}
	}
	if j.Results == nil {
		j.Results = map[string]entry{}
	}
	for _, w := range j.pending {
		e := entry{j.fingerprints[w.Key], time.Now().UTC().Format(time.DateOnly), results[w.Key]}
		if !e.valid(s.Samples, j.js()) {
			return fmt.Errorf("invalid samples for %s", w.Key)
		}
		j.Results[w.Key] = e
	}
	return save(j.path, j.cache)
}

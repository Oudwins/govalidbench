package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/version"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

func goCommand(dir, compiler string, args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN="+compiler)
	return cmd
}

func (j *job) writeModule() error {
	if err := os.MkdirAll(j.dir, 0755); err != nil {
		return err
	}
	for name, src := range j.files {
		if err := os.WriteFile(filepath.Join(j.dir, name), src, 0644); err != nil {
			return err
		}
	}
	mod := fmt.Sprintf("module stringcheck\n\ngo %s.0\n\nrequire %s %s\n", strings.TrimPrefix(version.Lang(j.Environment.Go), "go"), j.Module, j.Version)
	if err := os.WriteFile(filepath.Join(j.dir, "go.mod"), []byte(mod), 0644); err != nil {
		return err
	}
	return nil
}

// Only a Go module minimum is an unsupported combination. All other
// failures (including toolchain download failures) must remain visible.
var requiresGo = regexp.MustCompile(`requires go >= ([0-9.]+) \(running go `)

func (j *job) prepare(root string, s suite, checkOnly bool) error {
	fmt.Println("Preparing", j.Library, j.Version)
	if j.js() {
		_, err := j.zod(s, true)
		return err
	}
	j.dir = filepath.Join(root, j.Library, j.Version)
	if err := j.writeModule(); err != nil {
		return err
	}
	goCmd := func(args ...string) ([]byte, error) { return invoke(goCommand(j.dir, j.Environment.Go, args...)) }
	meta, err := goCmd("list", "-m", "-mod=mod", "-json", j.Module)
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
	if _, err := goCmd("test", "-c", "-mod=mod", "-o", "suite.test"); err != nil {
		match := requiresGo.FindStringSubmatch(err.Error())
		if match == nil || version.Compare("go"+match[1], j.Environment.Go) <= 0 {
			return err
		}
		j.RequiresGo = "go" + match[1]
		j.Results = nil
		fmt.Printf("Skipping %s %s (requires %s)\n", j.Library, j.Version, j.RequiresGo)
		if checkOnly {
			return nil
		}
		return save(j.path, j.cache)
	}
	return j.preflight()
}

func (j *job) preflight() error {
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

func (j *job) goBench(pattern, duration string, cpu, count int, flags ...string) (map[string][]sample, error) {
	keys := make([]string, len(j.pending))
	var extended []string
	for i, w := range j.pending {
		keys[i] = w.Key
		if w.Extended {
			extended = append(extended, strings.TrimPrefix(w.Key, "serial/"))
		}
	}
	tests := "^$"
	if duration == "1x" {
		tests = "^TestConformance$"
	}
	cmd := exec.Command(filepath.Join(j.dir, "suite.test"), "-test.run="+tests, "-test.bench="+pattern, "-test.benchmem",
		"-test.benchtime="+duration, fmt.Sprintf("-test.count=%d", count), fmt.Sprintf("-test.cpu=%d", cpu))
	cmd.Args = append(cmd.Args, flags...)
	cmd.Dir = j.dir
	cmd.Env = append(os.Environ(), "BENCH_KEYS="+strings.Join(keys, ","), "BENCH_EXTENDED="+strings.Join(extended, ","))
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
		if mode == "Extended" {
			mode = "Serial"
		}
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
	if j.RequiresGo != "" {
		return nil
	}
	fmt.Printf("Measuring %s %s (%d workloads)\n", j.Library, j.Version, len(j.pending))
	results := map[string][]sample{}
	if j.js() {
		var err error
		results, err = j.zod(s, false)
		if err != nil {
			return err
		}
	} else {
		var err error
		results, err = j.timeGo(s)
		if err != nil {
			return err
		}
	}
	if j.Results == nil {
		j.Results = map[string]entry{}
	}
	// Drop measurements for scenarios no longer supported by this adapter.
	for key := range j.Results {
		if _, ok := j.fingerprints[key]; !ok {
			delete(j.Results, key)
		}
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

func (j *job) timeGo(s suite, flags ...string) (map[string][]sample, error) {
	results := map[string][]sample{}
	for _, mode := range []string{"serial", "parallel"} {
		if !slices.ContainsFunc(j.pending, func(w workload) bool { return w.Mode == mode }) {
			continue
		}
		pattern := "^BenchmarkParallel$"
		if mode == "serial" {
			pattern = "^Benchmark(Serial|Extended)$"
		}
		rows, err := j.goBench(pattern, fmt.Sprintf("%dms", s.Duration), s.CPUs[mode], s.Samples, flags...)
		if err != nil {
			return nil, err
		}
		maps.Copy(results, rows)
	}

	return results, nil
}

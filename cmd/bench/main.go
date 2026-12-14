package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
)

type options struct {
	library, version, workload, export, compiler string
	check, refresh, local                        bool
	workers, builders                            int
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "compare", "profile", "history":
			if err := localCommand(os.Args[1], os.Args[2:]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	var o options
	flag.StringVar(&o.compiler, "go", "", "exact benchmark compiler, e.g. 1.24.13 (defaults to the runner's Go version)")
	flag.StringVar(&o.library, "library", "", "one library, e.g. zog")
	flag.StringVar(&o.version, "version", "", "one configured version, e.g. v0.24.0")
	flag.StringVar(&o.workload, "workload", "", "scenario name or exact workload key")
	flag.BoolVar(&o.check, "check", false, "check selected adapters and inputs, including cached cases, without timing or writing results")
	flag.BoolVar(&o.refresh, "refresh", false, "remeasure selected workloads even if cached")
	flag.IntVar(&o.workers, "workers", 1, "versions to time concurrently (uses an isolated cache)")
	flag.IntVar(&o.builders, "build-workers", min(4, runtime.GOMAXPROCS(0)), "concurrent builds and correctness checks")
	flag.StringVar(&o.export, "export", "", "merge the published caches into a JSON file without timing")
	flag.BoolVar(&o.local, "local", false, "export the local environment instead of the published one")
	flag.Parse()
	filtered := o.library != "" || o.version != "" || o.workload != "" || o.refresh || o.check
	if (o.check && o.refresh) || flag.NArg() != 0 || o.workers < 1 || o.builders < 1 || (o.local && o.export == "") ||
		(o.export != "" && (filtered || (!o.local && (o.workers != 1 || o.compiler != "")))) {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (o options) matches(w workload) bool {
	return o.workload == "" || o.workload == w.Scenario || o.workload == w.Key
}

func (j *job) supports(w workload) bool {
	return (!j.js() || w.Mode == "serial") && slices.Contains(j.adapter.Capabilities, w.Scenario)
}

func plan(s suite, env environment, o options) ([]workload, []*job, error) {
	var data inputs
	if err := load(fixtures+"/workloads/inputs.json", &data); err != nil {
		return nil, nil, err
	}
	workloads := s.workloads(data.Sizes)
	var jobs []*job
	seen := map[string]bool{}
	for _, name := range s.Libraries {
		if o.library != "" && name != o.library {
			continue
		}
		var l library
		if err := load(filepath.Join(fixtures, name, "library.json"), &l); err != nil {
			return nil, nil, err
		}
		if name == "zod" {
			var lock struct {
				Packages map[string]struct{ Version string }
			}
			if err := load("package-lock.json", &lock); err != nil {
				return nil, nil, err
			}
			l.Versions = []string{lock.Packages["node_modules/zod"].Version}
		}
		if len(l.Versions) == 0 {
			return nil, nil, fmt.Errorf("no versions configured for %s", name)
		}
		for _, v := range l.Versions {
			if o.version != "" && v != o.version {
				continue
			}
			a, err := l.resolve(v)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", name, err)
			}
			for _, capability := range a.Capabilities {
				if !slices.ContainsFunc(workloads, func(w workload) bool { return w.Scenario == capability }) {
					return nil, nil, fmt.Errorf("%s %s: unknown workload %s", name, v, capability)
				}
			}
			files, err := sources(os.DirFS("benchmarks"), name, a)
			if err != nil {
				return nil, nil, err
			}
			target := env
			if name == "zod" {
				target.Go = ""
			}
			path := filepath.Join("benchmarks/results", digest(target), name, v+".json")
			if seen[path] {
				return nil, nil, fmt.Errorf("duplicate revision %s %s", name, v)
			}
			seen[path] = true
			j := &job{adapter: a, files: files, path: path, cache: cache{release: release{Library: name, Module: a.Module, Version: v}, Environment: target}}
			if !slices.ContainsFunc(workloads, func(w workload) bool {
				return j.supports(w) && o.matches(w)
			}) {
				continue
			}
			if err := j.plan(s, data, workloads, o); err != nil {
				return nil, nil, err
			}
			jobs = append(jobs, j)
		}
	}
	if len(jobs) == 0 {
		return nil, nil, errors.New("no supported versions or workloads match the filters")
	}
	return workloads, jobs, nil
}

func compilerName(requested string) (string, error) {
	if requested == "" {
		requested = runtime.Version()
	}
	name := "go" + strings.TrimPrefix(requested, "go")
	if !regexp.MustCompile(`^go1\.[0-9]+\.[0-9]+$`).MatchString(name) || !version.IsValid(name) || version.Compare(name, "go1.24.0") < 0 {
		return "", fmt.Errorf("expected an exact Go release at least 1.24.0 (benchmark harness uses testing.B.Loop), got %q", requested)
	}
	return name, nil
}

func run(o options) error {
	var s suite
	if err := load("benchmarks/suite.json", &s); err != nil {
		return err
	}
	if s.Samples < 1 || s.Duration < 1 || s.CPUs["serial"] != 1 || s.CPUs["parallel"] < 2 {
		return errors.New("invalid sample count, duration or processor settings")
	}
	if o.export != "" && !o.local {
		var published publication
		if err := load("benchmarks/published.json", &published); err != nil {
			return err
		}
		return export(o.export, s, published)
	}
	var env environment
	meta, err := exec.Command("node", "-p", "JSON.stringify({cpu: require('node:os').cpus()[0].model.trim(), node: process.version})").Output()
	if err != nil {
		return err
	}
	if err := json.Unmarshal(meta, &env); err != nil {
		return err
	}
	env.Go, err = compilerName(o.compiler)
	if err != nil {
		return err
	}
	env.OS, env.Arch, env.Workers = runtime.GOOS, runtime.GOARCH, o.workers
	if o.export != "" {
		return export(o.export, s, publication{env.machine, []string{env.Go}})
	}
	_, jobs, err := plan(s, env, o)
	if err != nil {
		return err
	}
	fmt.Printf("Environment %s (%s, %s, %d timing workers)\n", digest(env), env.CPU, env.Go, o.workers)
	var queue []*job
	for _, j := range jobs {
		if len(j.pending) > 0 {
			queue = append(queue, j)
		}
	}
	if o.check {
		fmt.Printf("Checking %d versions without timing\n", len(queue))
	} else {
		fmt.Printf("%d versions cached, %d to measure\n", len(jobs)-len(queue), len(queue))
	}
	if len(queue) == 0 {
		return nil
	}
	root, err := os.MkdirTemp("", "govalidbench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	if slices.ContainsFunc(queue, func(j *job) bool { return !j.js() }) {
		// Resolve the exact compiler once, outside the runner's own Go module.
		actual, err := invoke(goCommand(root, env.Go, "env", "GOVERSION"))
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(actual)) != env.Go {
			return fmt.Errorf("requested %s, resolved %s", env.Go, actual)
		}
	}
	// Finish all compilation and preflight checks before starting any timing.
	ready, prepErr := parallel(queue, o.builders, func(j *job) error { return j.prepare(root, s, o.check) })
	if o.check {
		return prepErr
	}
	_, measureErr := parallel(ready, o.workers, func(j *job) error { return j.measure(s) })
	return errors.Join(prepErr, measureErr)
}

func parallel(jobs []*job, n int, fn func(*job) error) ([]*job, error) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, min(n, len(jobs)))
	errs := make([]error, len(jobs))
	for i, j := range jobs {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			if err := fn(j); err != nil {
				errs[i] = fmt.Errorf("%s %s: %w", j.Library, j.Version, err)
			}
		})
	}
	wg.Wait()
	var succeeded []*job
	for i, err := range errs {
		if err == nil {
			succeeded = append(succeeded, jobs[i])
		}
	}
	return succeeded, errors.Join(errs...)
}

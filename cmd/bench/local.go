package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/Oudwins/govalidbench/benchmarks"
	"golang.org/x/mod/modfile"
)

type localOptions struct {
	source, base, profile, filter, compiler, adapter, session, label, out string
	tolerance                                                             float64
	json, cpu, memory                                                     bool
}

func localCommand(command string, args []string) error {
	var o localOptions
	f := flag.NewFlagSet(command, flag.ExitOnError)
	f.StringVar(&o.source, "source", ".", "local Go module directory")
	f.StringVar(&o.compiler, "go", "", "exact Go compiler")
	f.StringVar(&o.adapter, "adapter", "", "release to select the adapter (default latest configured)")
	if command != "profile" {
		f.StringVar(&o.session, "session", "default", "local experiment group")
	}
	switch command {
	case "compare":
		f.StringVar(&o.filter, "workload", "", "comma-separated scenarios or exact keys")
		f.StringVar(&o.base, "base", "HEAD", "Git revision or saved binary ID")
		f.StringVar(&o.profile, "profile", "standard", "quick, standard, full or custom")
		f.StringVar(&o.label, "label", "", "experiment description")
		f.Float64Var(&o.tolerance, "tolerance", 3, "minimum meaningful percentage change")
		f.BoolVar(&o.json, "json", false, "write a single comparison JSON object to stdout")
	case "profile":
		f.StringVar(&o.filter, "workload", "", "one scenario (serial) or exact key")
		f.BoolVar(&o.cpu, "cpu", false, "record a CPU profile")
		f.BoolVar(&o.memory, "memory", false, "record a heap profile")
		f.StringVar(&o.out, "out", "", "pprof output path (default in cache)")
	case "history":
		f.StringVar(&o.out, "out", "history.html", "standalone HTML report")
	}
	f.Parse(args)
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", f.Arg(0))
	}
	l, err := openLocal(o)
	if command != "compare" {
		if err != nil {
			return err
		}
		if command == "history" {
			return history(l.logs, o.out)
		}
		return l.profile(o)
	}
	r := report{Started: time.Now().UTC(), Label: o.label, Base: o.base, Profile: o.profile, Filter: o.filter, Correctness: "unverified"}
	if err == nil {
		r.Library, r.Go, r.Adapter, r.Tolerance = l.Library, l.Environment.Go, l.Version, o.tolerance
		err = l.compare(o, &r)
	}
	if err != nil {
		r.Verdict = "failed"
		r.Error = err.Error()
	}
	if l != nil {
		path := filepath.Join(l.logs, r.Started.Format("20060102T150405.000000000")+".json")
		if e := save(path, r); e != nil {
			err = errors.Join(err, e)
			r.Verdict = "failed"
			r.Error = err.Error()
		}
	}
	if o.json {
		if e := json.NewEncoder(os.Stdout).Encode(r); e != nil {
			return e
		}
	} else if err == nil {
		r.print()
	}
	return err
}

type localRun struct {
	job
	suite                  suite
	source, dirCache, logs string
}

func embedded(path string, value any) error {
	data, err := benchmarks.Files.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func openLocal(o localOptions) (*localRun, error) {
	root, err := filepath.Abs(o.source)
	if err != nil {
		return nil, err
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	compiler, err := compilerName(o.compiler)
	if err != nil {
		return nil, err
	}
	if math.IsNaN(o.tolerance) || math.IsInf(o.tolerance, 0) || o.tolerance < 0 {
		return nil, fmt.Errorf("invalid tolerance")
	}
	l := &localRun{source: root}
	if err := embedded("suite.json", &l.suite); err != nil {
		return nil, err
	}
	module := modfile.ModulePath(mod)
	for _, name := range l.suite.Libraries {
		var lib library
		if err := embedded("testdata/"+name+"/library.json", &lib); err != nil {
			return nil, err
		}
		if module == "" || module != lib.Module {
			continue
		}
		v := o.adapter
		if v == "" {
			v = lib.Versions[len(lib.Versions)-1]
		}
		a, err := lib.resolve(v)
		if err != nil {
			return nil, err
		}
		files, err := sources(benchmarks.Files, name, a)
		if err != nil {
			return nil, err
		}
		l.Library, l.Module, l.Version, l.adapter, l.files = name, module, v, a, files
		l.Environment = environment{Go: compiler, machine: machine{OS: runtime.GOOS, Arch: runtime.GOARCH, Workers: 1}}
		cache, err := os.UserCacheDir()
		if err != nil {
			return nil, err
		}
		host, err := os.Hostname()
		if err != nil {
			return nil, err
		}
		l.dirCache = filepath.Join(cache, "govalidbench", name, digest([]any{host, root, l.Environment, v, files, l.suite, os.Getenv("GOFLAGS"), os.Getenv("GOAMD64"), os.Getenv("GOARM64"), os.Getenv("GOEXPERIMENT"), os.Getenv("CGO_ENABLED")}))
		if err := os.MkdirAll(l.dirCache, 0700); err != nil {
			return nil, err
		}
		l.logs = filepath.Join(l.dirCache, "experiments", digest(o.session))
		return l, nil
	}
	return nil, fmt.Errorf("unsupported local Go module %q", module)
}

var quickCases = []string{"serial/string/valid", "serial/fields=10/errors=0", "serial/fields=10/errors=5", "serial/complex/valid", "serial/complex/invalid", "serial/parse/valid", "serial/parse/invalid"}

func (l *localRun) selectCases(profile, filter string) error {
	var data inputs
	if err := embedded("testdata/workloads/inputs.json", &data); err != nil {
		return err
	}
	switch profile {
	case "quick":
		l.suite.Samples, l.suite.Duration = 7, 15
	case "standard":
		l.suite.Samples, l.suite.Duration = 8, 35
	case "full":
	case "custom":
		if filter == "" {
			return fmt.Errorf("custom requires --workload")
		}
	default:
		return fmt.Errorf("unknown profile %q", profile)
	}
	filters := strings.Split(filter, ",")
	matched := map[string]bool{}
	for _, w := range l.suite.workloads(data.Sizes) {
		if !l.supports(w) {
			continue
		}
		include := false
		if filter != "" {
			for _, f := range filters {
				if f == w.Scenario || f == w.Key {
					matched[f] = true
					include = true
				}
			}
		} else {
			switch profile {
			case "quick":
				include = slices.Contains(quickCases, w.Key)
			case "standard":
				include = slices.Contains(quickCases, w.Key) || slices.Contains([]string{"flat", "registration", "checkout", "coerce", "single", "simple"}, w.Scenario) || w.Key == "serial/import/10"
			default:
				include = true
			}
		}
		if include {
			l.pending = append(l.pending, w)
		}
	}
	if filter != "" {
		for _, f := range filters {
			if !matched[f] {
				return fmt.Errorf("unsupported workload %q for %s", f, l.Library)
			}
		}
	}
	return nil
}

func (l *localRun) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = l.source
	out, err := invoke(cmd)
	return strings.TrimSpace(string(out)), err
}

// Extract the pinned tree without touching the user's checkout or index.
func (l *localRun) archive(root, ref string) (string, string, error) {
	sha, err := l.git("rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(root, "base.tar")
	if _, err = l.git("archive", "--format=tar", "--output="+path, sha); err != nil {
		return "", "", err
	}
	dir := filepath.Join(root, "base")
	if err = os.Mkdir(dir, 0700); err != nil {
		return "", "", err
	}
	_, err = invoke(exec.Command("tar", "-xf", path, "-C", dir))
	return dir, sha, err
}

// A saved ID names the actual compiled code, including uncommitted inputs.
// Reuse the executable, never an old timing.
func (l *localRun) build(root, source string) (job, string, error) {
	j := l.job
	if strings.HasPrefix(source, "bin:") {
		id := strings.TrimPrefix(source, "bin:")
		if !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(id) {
			return j, "", fmt.Errorf("invalid binary ID")
		}
		j.dir = filepath.Join(l.dirCache, "binaries", id)
		return j, source, j.preflight()
	}
	mod, err := os.ReadFile(filepath.Join(source, "go.mod"))
	if err != nil {
		return j, "", err
	}
	if modfile.ModulePath(mod) != j.Module {
		return j, "", fmt.Errorf("expected module %s in %s", j.Module, source)
	}
	j.dir, err = os.MkdirTemp(root, "suite-")
	if err != nil {
		return j, "", err
	}
	// Unreleased Zog renamed the result of Struct(Schema) when adding
	// typed shapes. Only the helper's return type differs between trees.
	if j.Library == "zog" {
		src, _ := os.ReadFile(filepath.Join(source, "struct.go"))
		if bytes.Contains(src, []byte("type StructMapSchema struct")) {
			j.files = maps.Clone(j.files)
			j.files["adapter.go"] = bytes.Replace(j.files["adapter.go"], []byte("newComplex() *z.StructSchema"), []byte("newComplex() *z.StructMapSchema"), 1)
		}
	}
	if err = j.writeModule(); err != nil {
		return j, "", err
	}
	if _, err = invoke(goCommand(j.dir, j.Environment.Go, "mod", "edit", "-replace", j.Module+"="+source)); err != nil {
		return j, "", err
	}
	if _, err = invoke(goCommand(j.dir, j.Environment.Go, "test", "-c", "-trimpath", "-mod=mod", "-o", "suite.test")); err != nil {
		return j, "", err
	}
	if err = j.preflight(); err != nil {
		return j, "", err
	}
	binary, err := os.ReadFile(filepath.Join(j.dir, "suite.test"))
	if err != nil {
		return j, "", err
	}
	sum := sha256.Sum256(binary)
	id := hex.EncodeToString(sum[:])
	dest := filepath.Join(l.dirCache, "binaries", id)
	if err = os.MkdirAll(dest, 0700); err != nil {
		return j, "", err
	}
	path := filepath.Join(dest, "suite.test")
	if _, err = os.Stat(path); os.IsNotExist(err) {
		if err = os.Rename(filepath.Join(j.dir, "suite.test"), path); err != nil {
			return j, "", err
		}
	} else if err != nil {
		return j, "", err
	}
	j.dir = dest
	return j, "bin:" + id, nil
}

func (l *localRun) profile(o localOptions) error {
	if o.cpu == o.memory || o.filter == "" || strings.Contains(o.filter, ",") {
		return fmt.Errorf("select --workload and exactly one of --cpu or --memory")
	}
	if err := l.selectCases("custom", o.filter); err != nil {
		return err
	}
	// A scenario name profiles its serial inputs by default.
	if !strings.HasPrefix(o.filter, "parallel/") {
		l.pending = slices.DeleteFunc(l.pending, func(w workload) bool { return w.Mode == "parallel" })
	}
	root, err := os.MkdirTemp(l.dirCache, "build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	j, _, err := l.build(root, l.source)
	if err != nil {
		return err
	}
	kind := "cpu"
	if o.memory {
		kind = "mem"
	}
	out := o.out
	if out == "" {
		out = filepath.Join(j.dir, kind+"-"+time.Now().UTC().Format("20060102T150405.000000000")+".pprof")
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return err
	}
	l.suite.Samples, l.suite.Duration = 1, 1000
	if _, err = j.timeGo(l.suite, "-test."+kind+"profile="+out); err != nil {
		return err
	}
	fmt.Printf("go tool pprof -top %q %q\n", filepath.Join(j.dir, "suite.test"), out)
	return nil
}

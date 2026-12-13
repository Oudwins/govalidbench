# Go validation benchmarks

[Compare versions on GitHub Pages](https://oudwins.github.io/govalidbench/) · [Download JSON](https://oudwins.github.io/govalidbench/results.json)

The comparison starts with the newest measured release of each Go library. Choose a workload and input, then select versions, a baseline and a metric. The history chart and the other charts follow the library checkboxes. Select **Flat form** to compare Zog Validate and Zog Parse side by side.

## Build the website

Use Go 1.26 and Node 24. Run `npm ci` and `npm run build`, then open `dist/index.html`. The build reads the environment in [published.json](benchmarks/published.json), verifies its cached workloads, and merges them into `dist/results.json`. GitHub Actions runs the Go tests and builds the site on PRs. It publishes on pushes to `master`. CI does no performance measurements.

## Measure

The [Go CLI](cmd/bench) runs every configured version with missing or outdated data. `npm run measure` and `make bench` call the same command. Filters work together. Add `--refresh` to replace only the selected measurements, or use it alone to repeat the whole suite.

```sh
go run ./cmd/bench
go run ./cmd/bench --library zog --version v0.24.0
go run ./cmd/bench --workload complex
go run ./cmd/bench --library zog --workload serial/parse/valid --refresh
go run ./cmd/bench --build-workers 4 --workers 1
npm run measure -- --workers 4
```

- **Preparation** uses up to four concurrent jobs by default. Each Go release gets a temporary module with its exact dependency, the shared harness and its selected source files. The runner uses `go test -c`, verifies the resolved revision, then checks the selected outcomes with one iteration. Zod runs in a Node subprocess. All preparation finishes before timing begins. If one release fails to build or validate, the runner still measures and saves the others, reports the failures and exits with an error.
- **Timing** defaults to one version at a time. Use `--workers 4` for faster exploratory runs. Concurrent versions compete for resources, so use one worker on a quiet machine for publication. This flag is independent of Go’s parallel workloads, which use four logical processors within one version.
- **Caching** uses one JSON file per environment, library and version under [benchmarks/results](benchmarks/results). Each workload records a fingerprint, date and samples. A completed version is saved atomically. If interrupted, repeat the command to resume. A fully cached run leaves the files untouched.

The environment contains CPU model, OS, architecture, Go and Node versions, and timing worker count. A different environment gets its own directory. Build concurrency does not affect the cache key. A changed adapter invalidates versions using its files. Changing a shared input invalidates cases using that input, including schema creation for nested structs and parsing for flat forms. A harness-wide change can invalidate all Go workloads.

To inspect a different environment locally, complete the measurements for that environment and use the same worker count when exporting.

```sh
go run ./cmd/bench --workers 4 --local --export dist/results.json
node site/build.js
```

To publish a new environment, copy the `environment` object from one of its per-version files into `benchmarks/published.json`. Run `npm run build` and commit the configuration with the complete set of results. The exporter rejects missing, stale or incompatible samples.

## Add releases and handle API changes

The [suite](benchmarks/suite.json) lists libraries, workloads and timing settings. Add a Go version to its `library.json`, for example [Zog](benchmarks/testdata/zog/library.json), then run `npm run measure` and `npm run build`. The Zod reference uses the version in `package-lock.json`.

Every version must match exactly one semantic version range. A range selects the files compiled together and declares supported scenarios. It can override the library’s `module` for a new Go major version. For example, Zog before v0.22 uses `adapter.go` with `map.go`. From v0.22 the runner selects `list.go` instead. When an API changes, add a range and the source files needed for that API. Keep the old range and the shared benchmark inputs intact.

An unsupported scenario is absent from that release’s results. The site labels unsupported versions, selects the newest compatible release and leaves gaps in history. A missing result for a declared capability fails the build.

## Workloads

The [shared fixtures](benchmarks/testdata/workloads/inputs.json) cover valid and invalid inputs. Serial benchmarks use one logical processor. Parallel benchmarks use Go’s `RunParallel` with four logical processors and report aggregate time per operation.

| Workload | What is measured | Execution |
| --- | --- | --- |
| 1, 5, 10 or 25 fields | Generated structs with 3–10 character rules. The first 0, 1, 5, 10 or 25 fields fail, up to the field count. The runner checks the exact error count. | Serial |
| String | One 3–10 character rule on a standalone string | Serial and parallel |
| Slice | Ten strings, each 2–10 characters, with zero or nine short strings | Serial and parallel |
| Single field | A typed struct with one string. Ozzo builds the field rule per call. The generated field-count cases prepare rules outside the loop. | Serial and parallel |
| Mixed struct | String length and integer range, both 5–10 | Serial and parallel |
| Nested struct | Length, integer, email, URL, color, pointer, ignored and anonymous fields | Serial and parallel |
| Ten rules | Minimum lengths 1 through 10 on one string | Serial and parallel |
| Build schema | Construct the nested Zog schema and validate on each call | Serial and parallel |
| Flat form | A filled or empty 12-field struct. Zog Parse takes a map and writes into a reusable destination. | Serial |

The six shared serial and parallel scenarios also run in JavaScript with Zod `safeParse` in serial mode only. The page shows its median time separately. Go allocation measurements have no direct equivalent in that run.

For named inputs the harness checks pass or fail before timing. Libraries differ in error collection and short-circuiting. Zog returns issues to its pool on the original string, slice, typed struct, ten-rule and schema creation cases. The generated structs and flat forms measure the validation or parsing call without explicit collection.

## Use the data

The site builds from the same JSON it publishes at `results.json`. No browser or Go installation is needed to read it.

- `run` records the machine, runtime versions, target duration in milliseconds, processor settings, worker count and sample count.
- `workloads` describes each key by scenario and execution mode, with either an input label or field and error counts.
- `revisions` contains the Go library, module path, version, module revision date, capabilities and the `measured` dates and `results` keyed by workload. Each sample keeps its iteration count, `ns/op`, `B/op` and `allocs/op` together. Zog-only scenarios are absent for other libraries.
- `zod` contains the JavaScript library version, measurement dates and results with iterations and `ns/op`. Each batch includes 100 calls. A warmup sample is discarded.

For example, read every measured Go version’s serial timings for the valid nested struct with jq.

```sh
jq '.revisions[] | {library, version, ns: [.results["serial/complex/valid"][]["ns/op"]]}' dist/results.json
```

The site computes medians and observed ranges from the samples. Relative values divide the selected median by the baseline median. Revision dates come from Go module metadata. Small differences may be noise.

## Corrections to the original cases

- Zod now uses the success fixtures for success cases. Both runtimes read the same inputs.
- The mixed struct uses the tagged 5–10 range across libraries so both fields in the invalid input fail. The nested color choices are red and green throughout.
- Ozzo checks nested fields against their owning structs and uses explicit required checks where zero values would skip rules. Its ten-rule case now uses all ten minimum lengths with no upper bound. The invalid string is one character long so empty-value handling cannot skip the checks.
- The filled form uses a valid version 4 UUID and an unhyphenated ISBN-10. The city rules accept multiword cities, Ozzo receives individual city choices and govalidator uses its native range and membership tags. The JSON keys match the Zog Parse input.
- Older Zog versions expose the first issue twice. The adapter excludes the alias before recycling issues. Newer versions use the list API.

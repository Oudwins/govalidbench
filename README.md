# Go validation benchmarks

[Compare versions on GitHub Pages](https://oudwins.github.io/govalidbench/) · [Download JSON](https://oudwins.github.io/govalidbench/results.json)

The comparison starts with the newest supported release of each library on Go 1.26.10. Choose a Go compiler above the filters to switch every chart. Inspect a point in **Version history** to compare the same library release across compilers. Choose a workload and input, then select versions, a baseline and a metric. The history chart and the other charts follow the library checkboxes. Select **Flat form** to compare Zog Validate and Zog Parse side by side.

**Standard** starts with 10 valid fields. Try **Error handling** for five errors in the same form, **Complex validation** for a nested struct, **Real-world** for registration or **High volume** for a 200-row import with 10% invalid rows. Each preset selects a serial workload. You can then adjust any filter.

Use **Core** for the original shared comparisons, **Extended** for specific validation behaviors, **Specialized** for schema construction and parsing, and **Real-world** for whole requests and batches. **Shared by all libraries** keeps scenarios measured on at least one compatible version of every Go library for the selected compiler. Zod is a separate reference.

Open **Library support** to compare specific revisions. Native means the adapter delegates the checks to the library. Custom means the adapter adds a rule, iterates through records or collects invalid indexes. A missing benchmark describes our coverage. It does not imply that the library lacks the feature.

## Optimize a local Go library

Build the standalone CLI with Go 1.26 or newer. It embeds the same workload inputs and adapters as the site. Local comparisons need Go, Git and tar. Run only against trusted code because the CLI executes the checkout's tests and both revisions' benchmark code.

```sh
# In GoValidBench
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/govalidbench" ./cmd/bench
export PATH="$HOME/.local/bin:$PATH"

# In the Zog module root, before editing
govalidbench compare --session experiment --profile quick --json --label original
# After an edit
govalidbench compare --session experiment --base HEAD --workload parse,complex --json
govalidbench compare --session experiment --base HEAD --profile full --label final
govalidbench history --session experiment --out /tmp/experiment.html
```

For agent-driven optimization, install [the optimize skill](skills/optimize/SKILL.md) by copying `skills/optimize` into the agent's skills directory. For example, ask “Use $optimize to reduce Zog parsing allocations. Try five changes, preserve the API and report any regressions.”

- The candidate is the module in the current directory, including uncommitted changes. Use `--source /path/to/zog` from elsewhere. The CLI reads the module name from `go.mod` and selects the latest configured adapter. Use `--adapter v0.21.10` for an older API. Both sides need to work with that adapter. Use `--go 1.24.13` to pin the compiler for both.
- The baseline defaults to HEAD. Use any local Git commit, tag or branch, or pass a previous `candidate` ID as `--base bin:…`. Keep the first candidate ID as the original and advance a separate best ID only after confirmation. Keep source checkpoints separately. A cached binary can be measured again but cannot recover source.
- The runner extracts the Git tree and writes module replacements in temporary directories. It runs the selected conformance checks on both binaries and `go test -mod=readonly ./...` in the candidate with `GOWORK=off`. Go ignores dependency-level replace directives in the benchmark module. Keep edits paused during each comparison. Run one comparison at a time.
- Each round remeasures both builds sequentially, alternating which goes first. The CLI stores binaries by content and records each experiment, including failures, under the OS user cache in `govalidbench/<library>`. Keep the same machine, checkout path, compiler, adapter, build settings and CLI for a session. The cache is separate from published measurements. Removing it also removes saved baselines and history. Local reports can include compiler errors and test output.

| Profile | Default selection | Samples per side and target length |
| --- | --- | --- |
| quick | Successful string, 10 fields with 0 or 5 errors, valid and invalid nested struct and parsing where supported | 7 × 15 ms |
| standard (default) | Quick plus flat forms, registration, checkout, coercion, single and mixed structs and 10% invalid bulk import | 8 × 35 ms |
| full | All supported workloads | Suite settings, currently 10 × 50 ms |
| custom | Requires explicit workloads | Suite settings |

`--workload` replaces the profile selection and keeps its timing settings. Use comma-separated scenarios or exact keys such as `serial/parse/valid,parallel/complex/invalid`. Scenario names include serial and parallel when available.

### Interpreting results

`--json` emits a single report. Each result compares medians for one workload and metric. Negative `delta_pct` is better. A change from zero to nonzero produces null. The summary gives the percent change in the sum of medians for each metric, equivalent to one operation per selected workload. Large batches can dominate these totals. The verdict uses individual comparisons.

The runner uses the Mann–Whitney U test from Go's benchstat tooling. A change must exceed `--tolerance` (default 3 percent) with p below 0.05 divided by the number of comparisons. A new nonzero median allocation count from zero always counts as a regression. Identical binaries are inconclusive. A regression overrides improvements. Without either, the verdict is inconclusive. Confirm quick results with longer runs and check the target metric before accepting any change. The CLI exits successfully for completed comparisons, including regressions. Build, test and measurement failures exit nonzero with a failed verdict.

### Profiling and history

```sh
govalidbench profile --workload parse --cpu
govalidbench profile --workload serial/complex/valid --memory
```

Run the printed `go tool pprof` command to inspect hotspots. Profiling measures the current checkout for one second per input. A scenario selects serial inputs. Use an exact key for a parallel case. Profiles default to the local binary cache. Set `--out` for a specific file.

Open the HTML from `history` locally to compare medians by workload and metric, highlight an experiment and inspect the log. Each delta uses that experiment's own baseline. The first baseline shown is the first one measured for the selected workload.

## Build the website

Use Go 1.26 or newer for the runner and Node 24. Run `npm ci` and `npm run build`, then open `dist/index.html`. The build reads the environment in [published.json](benchmarks/published.json), verifies the cached workloads for every listed compiler, and merges them into `dist/results.json`. GitHub Actions runs Go tests and adapter conformance checks and builds the site on PRs. It publishes on pushes to `master`. CI does no performance measurements.

## Check correctness

Run `go run ./cmd/bench --check` after `npm ci` to validate the adapters, including cached versions. Use the same compiler, library, version and workload filters as for measurements. The command runs the selected cases once, skips incompatible compilers, and writes no benchmark data.

```sh
go run ./cmd/bench --check --go 1.24.13
go run ./cmd/bench --check --library zog --workload coerce
```

Each measurement also checks its pending cases before timing. The [conformance tests](benchmarks/testdata/workloads/conformance_test.go) change one field at a time to catch missing rules that a multi-error input can hide. Field-count cases check exact error counts. Batch cases check the indexes of rejected rows. Parsing checks the destination and rejects malformed and out-of-range quantities. The fixtures use ASCII, so the results do not establish agreement on Unicode length or every possible input.

## Measure

The [Go CLI](cmd/bench) runs every configured version with missing or outdated data. `npm run measure` and `make bench` call the same command. Filters work together. Add `--refresh` to replace only the selected measurements, or use it alone to repeat the whole suite.

```sh
go run ./cmd/bench
go run ./cmd/bench --go 1.24.13
go run ./cmd/bench --library zog --version v0.24.0
go run ./cmd/bench --workload complex
go run ./cmd/bench --workload serial/import/10
go run ./cmd/bench --library zog --workload serial/parse/valid --refresh
go run ./cmd/bench --build-workers 4 --workers 1
npm run measure -- --workers 4
```

- **Compiler** defaults to the Go version that built the runner. Use `--go` with an exact release such as `1.24.13` or `go1.26.10`. The benchmark harness uses `testing.B.Loop`, so it requires Go 1.24 or newer. For uncached Go work, the runner pins `GOTOOLCHAIN` to that release. Go downloads it if needed. A module requiring a newer Go version gets a cached `requiresGo` record with no samples. Use `--refresh` to retry. Download errors and other build failures still fail the command.
- **Preparation** uses up to four concurrent jobs by default. Each library release gets a temporary module with its exact dependency, the shared harness and its selected source files. The runner verifies the resolved revision, compiles with `go test -c`, then checks the selected outcomes with one iteration. Zod runs in a Node subprocess. All preparation finishes before timing begins. If one release fails to build or validate, the runner still measures and saves the others, reports the failures and exits with an error.
- **Timing** defaults to one version at a time. Use `--workers 4` for faster exploratory runs. Concurrent versions compete for resources, so use one worker on a quiet machine for publication. This flag is independent of Go’s parallel workloads, which use four logical processors within one version.
- **Caching** uses one JSON file per environment, library and version under [benchmarks/results](benchmarks/results). Each workload records a fingerprint, date and samples. A completed version is saved atomically. If interrupted, repeat the command to resume. A fully cached run leaves the files untouched.

The environment contains CPU model, OS, architecture, Go and Node versions, and timing worker count. A different environment gets its own directory. Zod shares a cache across Go compilers because it only uses Node.js. Build concurrency does not affect the cache key. A changed adapter invalidates versions using its files. Changing a shared input invalidates cases using that input, including schema creation for nested structs and parsing for flat forms. The separate `extended.go` and `extended_test.go` files only invalidate the new serial cases. The core harness and shared adapter helpers can affect multiple workloads.

To inspect a different environment locally, complete the measurements for that environment and use the same compiler and worker count when exporting. A local export includes one compiler.

```sh
go run ./cmd/bench --go 1.24.13 --workers 4 --local --export dist/results.json
node site/build.js
```

To publish another compiler, measure on the same machine with the same settings and add its full name to `compilers` in `benchmarks/published.json`. The first entry sets the default. The other fields must match the cached environment. The site build reads the caches without installing benchmark compilers. Run `npm run build` and commit the configuration with the complete set of results. The exporter rejects missing, stale or incompatible samples.

## Add releases and handle API changes

The [suite](benchmarks/suite.json) lists libraries, workloads and timing settings. Add a library release to its `library.json`, for example [Zog](benchmarks/testdata/zog/library.json), then run `npm run measure -- --go <version>` for each published compiler followed by `npm run build`. The Zod reference uses the version in `package-lock.json`.

Every version must match exactly one semantic version range. A range selects the files compiled together and declares supported scenarios. It can override the library’s `module` for a new Go major version. For example, Zog before v0.22 uses `adapter.go` with `map.go`. From v0.22 the runner selects `list.go` instead. When an API changes, add a range and the source files needed for that API. Keep the old range and the shared benchmark inputs intact.

The [additional serial cases](benchmarks/testdata/workloads/extended_test.go) have named inputs listed under `extended` in the suite. Register the scenario in each participating adapter’s `capabilities`, add it to `assisted` when the adapter performs part of the work, and implement its check in `extended.go`. Use `unsupported` for version-specific exclusions and their reasons.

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

### Additional serial workloads

Each operation includes the entire request or batch. The runner prepares fixtures and reusable schemas outside the timed loop. All products have a 3–12 character SKU and a quantity from 1 to 100. The registration, position, error collection and import benchmarks use shared Go logic in addition to the library calls.

| Scenario | Inputs and work per operation |
| --- | --- |
| `collection` | Validate a basket with 1, 10, 100 or 1,000 products through the library’s nested collection API. |
| `depth` | Validate 1, 3, 6 or 10 linked structs. Each level checks a string. |
| `position` | Stop on the first bad quantity at row 1, 13 or 25 of a 25-row batch. |
| `collectionMode` | Five bad rows in the same 25-row batch. Record the first failing index or all five using the same outer loop. |
| `optional` | Populate 0%, 50% or 100% of six optional strings. Empty strings count as absent. |
| `coerce` | Zog parses a map into a reused typed product. The quantity is the string `2` or `two`. |
| `registration` | Email, eight-character minimum password, confirmation and optional nickname. Shared code checks for a digit and a matching confirmation. The invalid request has a mismatch. |
| `checkout` | Shipping city and ZIP length, three products and a coupon. The invalid order has a bad quantity on item two. |
| `import` | Collect all invalid indexes in 200 rows with 0%, 1%, 10%, 50% or 100% evenly distributed bad quantities. |

## Use the data

The site builds from the same JSON it publishes at `results.json`. No browser or Go installation is needed to read it.

- `run` records the machine, Node version, target duration in milliseconds, processor settings, worker count and sample count.
- `workloads` describes each key by scenario and execution mode, with either an input label or field and error counts.
- `compilers` lists each exact `go` version and its `revisions`. A revision requiring newer Go has a `requiresGo` field and empty results. Each measured revision contains the Go library, module path, version, module revision date, capabilities and the `measured` dates and `results` keyed by workload. Each sample keeps its iteration count, `ns/op`, `B/op` and `allocs/op` together. The optional `assisted` array lists scenarios with custom logic, and `unsupported` maps excluded scenarios to their reasons.
- `zod` contains the JavaScript library version, measurement dates and results with iterations and `ns/op`. Each batch includes 100 calls. A warmup sample is discarded.

For example, read every measured Go version’s serial timings for the valid nested struct with jq.

```sh
jq '.compilers[] | .go as $go | .revisions[] | select(.results["serial/complex/valid"]) | {go: $go, library, version, ns: [.results["serial/complex/valid"][]["ns/op"]]}' dist/results.json
```

The site computes medians and observed ranges from the samples. Relative values divide the selected median by the baseline median. Revision dates come from Go module metadata. Small differences may be noise.

## Corrections to the original cases

- Zod now uses the success fixtures for success cases. Both runtimes read the same inputs.
- The mixed struct uses the tagged 5–10 range across libraries so both fields in the invalid input fail. The nested color choices are red and green throughout.
- Ozzo checks nested fields against their owning structs and uses explicit required checks where zero values would skip rules. Its ten-rule case now uses all ten minimum lengths with no upper bound. The invalid string is one character long so empty-value handling cannot skip the checks.
- The filled form uses a valid version 4 UUID and an unhyphenated ISBN-10. The city rules accept multiword cities, Ozzo receives individual city choices and govalidator uses its native range and membership tags. The JSON keys match the Zog Parse input.
- The Zog adapter verifies the ISBN-10 checksum after the schema checks its format. It enforces nonempty form strings during parsing. The 2020 govalidator revision accepts an empty required name and handles empty optional strings differently. It is excluded from flat forms, registration and optional fields.
- The nested pointer is optional. Ozzo skips its child when absent. The nested minimum, integer and color checks now reject empty or zero input consistently.
- Older Zog versions expose the first issue twice. The adapter excludes the alias before recycling issues. Newer versions use the list API.

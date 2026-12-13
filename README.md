# Go validation benchmarks

[Compare versions on GitHub Pages](https://oudwins.github.io/govalidbench/) · [Download JSON](https://oudwins.github.io/govalidbench/results.json)

The comparison starts with the newest measured release of each Go library. Choose a workload and input, then select versions, a baseline and a metric. The history chart and the other charts follow the library checkboxes. Select **Flat form** to compare Zog Validate and Zog Parse side by side.

## Build or refresh

Use Node 24 and run `npm ci`. To view the checked-in results, run `npm run build` and open `dist/index.html`. GitHub Actions builds the same files for PRs and publishes them on pushes to `master`.

To add versions, edit the [version list](benchmarks/suite.js) and run `npm run measure` (or `make bench`) on a quiet machine with Go 1.26. Run `npm run build` and commit the updated [snapshot](benchmarks/results.json). CI never times benchmarks on shared runners.

### Caching

- `npm run measure` uses the checked-in JSON as its cache. Each complete library and version is reused, including Zod. A missing or incomplete version runs on its own. A full cache hit leaves the file untouched and requires no Go invocation.
- `npm run measure -- --refresh` explicitly remeasures every configured version. Use this after changing the fixtures or timing settings, or when moving to another machine. Without a snapshot the runner also starts from scratch.
- Each version keeps its measurement date. Appending Go results requires matching Go, CPU, OS and architecture metadata. Changed fixture fingerprints or incompatible settings stop the run before the snapshot is replaced.

The [runner](benchmarks/measure.js) creates a temporary Go module per release with the shared [benchmark harness](benchmarks/testdata/suite_test.go) and that library’s adapter. This isolates dependency versions and avoids local replacements. Run the suite through the runner because each temporary module uses one adapter at a time. The [Zod reference](benchmarks/zod.js) uses the installed npm version. The runner replaces the JSON file only after all outcomes, versions and sample counts pass validation.

## Workloads

The [shared fixtures](benchmarks/testdata/inputs.json) cover valid and invalid inputs. Each Go revision runs separately. Serial benchmarks use one logical processor. Parallel benchmarks use Go’s `RunParallel` with four logical processors and report aggregate time per operation.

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

- `run` records the machine, runtime versions, target duration in milliseconds, processor settings, sample count and SHA-256 fixture fingerprint.
- `workloads` describes each key by scenario and execution mode, with either an input label or field and error counts.
- `revisions` contains the Go library, module path, version, module revision date, measurement date and `results` keyed by workload. Each sample keeps its iteration count, `ns/op`, `B/op` and `allocs/op` together. Zog-only scenarios are absent for other libraries.
- `zod` contains the JavaScript library version, measurement date and results with iterations and `ns/op`. Each batch includes 100 calls. A warmup sample is discarded.

For example, read every measured Go version’s serial timings for the valid nested struct with jq.

```sh
jq '.revisions[] | {library, version, ns: [.results["serial/complex/valid"][]["ns/op"]]}' benchmarks/results.json
```

The site computes medians and observed ranges from the samples. Relative values divide the selected median by the baseline median. Revision dates come from Go module metadata. Small differences may be noise.

## Corrections to the original cases

- Zod now uses the success fixtures for success cases. Both runtimes read the same inputs.
- The mixed struct uses the tagged 5–10 range across libraries so both fields in the invalid input fail. The nested color choices are red and green throughout.
- Ozzo checks nested fields against their owning structs and uses explicit required checks where zero values would skip rules. Its ten-rule case now uses all ten minimum lengths with no upper bound. The invalid string is one character long so empty-value handling cannot skip the checks.
- The filled form uses a valid version 4 UUID and an unhyphenated ISBN-10. The city rules accept multiword cities, Ozzo receives individual city choices and govalidator uses its native range and membership tags. The JSON keys match the Zog Parse input.
- Older Zog versions expose the first issue twice. The adapter excludes the alias before recycling issues. Newer versions use the list API.

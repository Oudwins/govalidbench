# Golang Validation Libraries Benchmarks

This repo aims to benchmark the performance of popular validation libraries in Golang. The repo is still quite barebones but we will add more tests and libraries as we go.

## [Compare versions on GitHub Pages](https://oudwins.github.io/govalidbench/)

Run `npm ci && npm run build` with Node 24 and open `dist/index.html` in a browser. The site bundles Observable Plot and the measurements locally. Pull requests build the site. Pushes to `master` publish `dist/` through GitHub Actions.

The [benchmarks](site/testdata) validate a single string or a Go struct with 1, 5, 10 or 25 string fields. Each field requires 3 to 10 characters. The first 0, 1, 5, 10 or 25 fields fail, up to the schema size. Each library must report the expected error count before timing starts. Schema setup and reflection used to construct the fixtures happen outside the timed loop.

The comparison starts with the newest measured revision of each library. Choose a schema, error count and metric, then toggle libraries to filter the charts. History uses module dates or the number of measured revisions before each library’s newest version. The ten graphs below history can be expanded individually. Their captions identify which dimensions vary or stay fixed.

[Raw Go output](site/results.txt) records the machine, toolchain, measurement date and module revision dates. The build computes the median and observed range per workload, metric and revision. The baseline ratio divides the selected median by the baseline median. The older single-run results in `benchs/` use different fixtures and are kept separate.

To refresh results, edit the version list in `site/measure.js` and run `npm run measure` on a quiet machine with Go 1.26. The runner builds each revision in a temporary Go module and replaces the full snapshot only after all benchmarks pass. Run `npm run build` and commit the new results with the version list. CI never measures performance on shared runners.

## Libraries Tested:

- [go-ozzo/ozzo-validation](https://github.com/go-ozzo/ozzo-validation)
- [go-playground/validator](https://github.com/go-playground/validator)
- [asaskevich/govalidator](https://github.com/asaskevich/govalidator)
- [Oudwins/zog](https://github.com/Oudwins/zog)

## Project File Structure

```bash
.
├── packages
│   ├── ozzo
│   ├── validator
│   ├── govalidator
│   └── zog
```

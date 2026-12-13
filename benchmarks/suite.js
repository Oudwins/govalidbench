import { createHash } from 'node:crypto'
import { readFileSync, readdirSync } from 'node:fs'
import { isDeepStrictEqual } from 'node:util'
import inputs from './testdata/inputs.json' with { type: 'json' }

export const libraries = {
  zog: ['github.com/Oudwins/zog', 'v0.17.2', 'v0.18.4', 'v0.19.2', 'v0.20.0', 'v0.21.10', 'v0.22.2', 'v0.23.0', 'v0.24.0'],
  validator: ['github.com/go-playground/validator/v10', 'v10.24.0', 'v10.26.0', 'v10.28.0', 'v10.29.0', 'v10.30.6'],
  ozzo: ['github.com/go-ozzo/ozzo-validation/v4', 'v4.3.0', 'v4.4.0', 'v4.5.0'],
  govalidator: ['github.com/asaskevich/govalidator', 'v0.0.0-20200108200545-475eaeb16496', 'v0.0.0-20230301143203-a9d515a09cc2'],
}

export const metrics = ['ns/op', 'B/op', 'allocs/op']
export const modes = { serial: 1, parallel: 4 }

// Keep the version list outside the fingerprint so adding a release is incremental.
const hash = createHash('sha256')
const files = readdirSync(new URL('testdata/', import.meta.url)).filter(f => f.endsWith('.go') || f === 'inputs.json')
for (const file of [...files.sort().map(f => 'testdata/' + f), 'zod.js']) {
  hash.update(file).update(readFileSync(new URL(file, import.meta.url)))
}
export const settings = { samples: 10, durationMs: 50, gomaxprocs: modes, fixtures: hash.digest('hex') }

export const workloads = []
for (const mode of Object.keys(modes)) {
  const scenarios = ['string', 'slice', 'single', 'simple', 'complex', 'rules', 'create']
  if (mode === 'serial') scenarios.push('flat', 'parse')
  for (const scenario of scenarios) {
    for (const input of ['valid', 'invalid']) {
      workloads.push({ key: `${mode}/${scenario}/${input}`, mode, scenario, input })
    }
  }
}
const { sizes } = inputs
for (const fields of sizes) {
  for (const errors of [0, ...sizes]) {
    if (errors > fields) break
    workloads.push({ key: `serial/fields=${fields}/errors=${errors}`, mode: 'serial', scenario: 'fields', fields, errors })
  }
}

export function supports(library, w) {
  if (w.scenario === 'create' || w.scenario === 'parse') return library === 'zog'
  if (library === 'zod') return w.mode === 'serial' && !w.fields && w.scenario !== 'flat'
  return true
}

export function checkSettings({ run, workloads: measured }) {
  if (!isDeepStrictEqual(measured, workloads) ||
      Object.entries(settings).some(([key, value]) => !isDeepStrictEqual(run[key], value))) {
    throw new Error('Benchmark fixtures or settings changed. Run npm run measure -- --refresh for a new snapshot.')
  }
  if (!run.go || !run.cpu || !run.goos || !run.goarch || !run.node) throw new Error('Invalid run metadata')
}

export function complete(r) {
  if (!r?.measured || !r.version || !r.results || (r.library !== 'zod' && !r.revision)) return false
  const cases = workloads.filter(w => supports(r.library, w))
  const units = r.library === 'zod' ? ['ns/op'] : metrics
  return Object.keys(r.results).length === cases.length && cases.every(({ key }) => {
    const samples = r.results[key]
    return Array.isArray(samples) && samples.length === settings.samples && samples.every(s =>
      Number.isInteger(s?.iterations) && s.iterations > 0 && s['ns/op'] > 0 &&
      units.every(m => Number.isFinite(s[m]) && s[m] >= 0))
  })
}

export function validate(snapshot) {
  checkSettings(snapshot)
  const { revisions, zod } = snapshot
  const expected = new Set()
  for (const [module, ...versions] of Object.values(libraries)) {
    for (const version of versions) expected.add(module + '@' + version)
  }
  for (const r of revisions) {
    if (libraries[r.library]?.[0] !== r.module || !expected.delete(r.module + '@' + r.version)) {
      throw new Error(`Unexpected revision ${r.library} ${r.version}`)
    }
    if (!complete(r)) throw new Error(`Invalid samples for ${r.library} ${r.version}`)
  }
  if (expected.size) throw new Error(`Missing revisions: ${[...expected].join(', ')}`)
  if (zod?.library !== 'zod' || !complete(zod)) throw new Error('Invalid samples for Zod')
}

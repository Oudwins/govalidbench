import { execFileSync } from 'node:child_process'
import { copyFileSync, existsSync, mkdtempSync, readFileSync, renameSync, rmSync, writeFileSync } from 'node:fs'
import { cpus, tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { checkSettings, complete, libraries, modes, settings, validate, workloads } from './suite.js'
import { measureZod, zodVersion } from './zod.js'

const { values: { refresh } } = parseArgs({ options: { refresh: { type: 'boolean' } } })
const path = 'benchmarks/results.json'
const cache = !refresh && existsSync(path) ? JSON.parse(readFileSync(path, 'utf8')) : null
if (cache) checkSettings(cache)
const run = cache?.run ?? { ...settings, node: process.version }
const today = () => new Date().toISOString().slice(0, 10)
const revisions = []
let measured = 0

function recordMachine(key, value) {
  run[key] ??= value
  if (run[key] !== value) {
    throw new Error(`Incompatible ${key}: cached ${run[key]}, current ${value}. Use the original environment or run npm run measure -- --refresh.`)
  }
}

for (const [library, [module, ...versions]] of Object.entries(libraries)) {
  for (const version of versions) {
    const saved = cache?.revisions.find(r => r.library === library && r.module === module && r.version === version)
    if (complete(saved)) {
      revisions.push(saved)
      continue
    }
    console.log('Measuring', library, version)
    measured++
    const cwd = mkdtempSync(join(tmpdir(), 'govalidbench-'))
    const go = (...args) => execFileSync('go', args, {
      cwd, encoding: 'utf8', env: { ...process.env, GOWORK: 'off' },
    })
    try {
      const files = ['suite_test.go', 'inputs.json', `${library}.go`]
      if (library === 'zog') files.push(/^v0\.(1\d|2[01])\./.test(version) ? 'map.go' : 'list.go')
      for (const file of files) copyFileSync(`benchmarks/testdata/${file}`, join(cwd, file))
      writeFileSync(join(cwd, 'go.mod'), `module stringcheck\n\ngo 1.26.0\n\nrequire ${module} ${version}\n`)
      recordMachine('go', go('env', 'GOVERSION').trim())
      const results = {}
      for (const [mode, cpu] of Object.entries(modes)) {
        const output = go('test', '-mod=mod', '-run=^$', `-bench=(?i)^Benchmark${mode}$`, '-benchmem',
          `-benchtime=${run.durationMs}ms`, `-count=${run.samples}`, `-cpu=${cpu}`)
        for (const [, key, value] of output.matchAll(/^(goos|goarch|cpu): (.+)$/gm)) {
          recordMachine(key, value.trim())
        }
        for (const line of output.split('\n').filter(line => line.startsWith('Benchmark'))) {
          const [name, iterations, ns, timeUnit, bytes, byteUnit, allocs, allocUnit] = line.trim().split(/\s+/)
          if (timeUnit !== 'ns/op' || byteUnit !== 'B/op' || allocUnit !== 'allocs/op') throw new Error(line)
          const key = name.replace(/^Benchmark\w+/, mode).replace(/-\d+$/, '')
          results[key] ??= []
          results[key].push({ iterations: Number(iterations), 'ns/op': Number(ns), 'B/op': Number(bytes), 'allocs/op': Number(allocs) })
        }
      }
      const revision = JSON.parse(go('list', '-m', '-json', module))
      if (revision.Version !== version) throw new Error(`Resolved ${revision.Version} instead of ${version}`)
      revisions.push({ library, module, version, revision: revision.Time.slice(0, 10), measured: today(), results })
    } finally {
      rmSync(cwd, { recursive: true, force: true })
    }
  }
}
let zod = cache?.zod
if (zod?.library !== 'zod' || zod.version !== zodVersion || !complete(zod)) {
  if (cache && !measured) recordMachine('cpu', cpus()[0].model.trim())
  console.log('Measuring zod', zodVersion)
  run.node = process.version
  zod = { ...measureZod(run), measured: today() }
  measured++
}

const snapshot = { run, workloads, revisions, zod }
validate(snapshot)
console.log(`Reused ${revisions.length + 1 - measured} versions, measured ${measured}`)
if (measured || revisions.length !== cache.revisions.length) {
  writeFileSync(path + '.tmp', JSON.stringify(snapshot, null, 2).replace(/\{\s+"iterations": [^{}]+?\}/g, row => row.replace(/\s+/g, ' ')) + '\n')
  renameSync(path + '.tmp', path)
}

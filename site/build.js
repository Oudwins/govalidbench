import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { build } from 'esbuild'

const read = file => readFileSync(`site/${file}`, 'utf8')
const [header, ...blocks] = read('results.txt').trim().split(/\n\n/)
const fields = text => Object.fromEntries([...text.matchAll(/^([a-z]+): (.+)$/gm)].map(([, key, value]) => [key, value.trim()]))
const run = fields(header)
const metrics = ['ns/op', 'B/op', 'allocs/op']
const inputs = ['Valid', 'Invalid']

function summarize(values) {
  values.sort((a, b) => a - b)
  const middle = Math.floor(values.length / 2)
  const median = (values[middle] + values[Math.ceil(values.length / 2) - 1]) / 2
  return { median, min: values[0], max: values.at(-1) }
}

const revisions = blocks.map(block => {
  const { library, module, version, revision, go, goos, goarch, cpu } = fields(block)
  const machine = { go, goos, goarch, cpu }
  for (const [key, value] of Object.entries(machine)) {
    run[key] ??= value
    if (!value || run[key] !== value) throw new Error(`Incompatible ${key} for ${library} ${version}`)
  }
  if (!library || !module || !version || !revision || !block.includes('\nPASS\n')) {
    throw new Error(`Incomplete result for ${library} ${version}`)
  }
  const rows = block.split('\n').filter(line => line.startsWith('Benchmark')).map(line => line.trim().split(/\s+/))
  const result = { library, module, version, revision }
  for (const input of inputs) {
    const samples = rows.filter(([name]) => name === `BenchmarkStringLength/${input}`)
    if (!samples.length || samples.length !== Number(run.samples)) throw new Error(`Missing samples for ${library} ${version} ${input}`)
    result[input] = {}
    for (const [i, unit] of metrics.entries()) {
      result[input][unit] = summarize(samples.map(row => {
        const value = Number(row[2 + 2 * i])
        if (!Number.isFinite(value) || row[3 + 2 * i] !== unit) throw new Error(`Invalid ${unit} in ${row}`)
        return value
      }))
    }
  }
  return result
})
if (!revisions.length || new Set(revisions.map(r => r.module + '@' + r.version)).size !== revisions.length) {
  throw new Error('Expected unique module revisions')
}

const bundle = await build({
  entryPoints: ['site/page.js'], bundle: true, minify: true, write: false,
  define: { DATA: JSON.stringify({ run, revisions, metrics, inputs }) },
})
const html = read('index.html')
  .replace('/* styles */', () => read('style.css'))
  .replace('/* script */', () => bundle.outputFiles[0].text)
mkdirSync('dist', { recursive: true })
writeFileSync('dist/index.html', html)
copyFileSync('site/results.txt', 'dist/results.txt')
console.log(`Built ${revisions.length} revisions, ${revisions.length * run.samples * inputs.length} samples`)

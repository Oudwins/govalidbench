import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { build } from 'esbuild'

const read = file => readFileSync(`site/${file}`, 'utf8')
const [header, ...blocks] = read('results.txt').trim().split(/\n\n/)
const fields = text => Object.fromEntries([...text.matchAll(/^([a-z]+): (.+)$/gm)].map(([, key, value]) => [key, value.trim()]))
const run = fields(header)
const metrics = ['ns/op', 'B/op', 'allocs/op']
const workloads = new Map()

function summarize(values) {
  values.sort((a, b) => a - b)
  const middle = Math.floor(values.length / 2)
  const median = (values[middle] + values[Math.ceil(values.length / 2) - 1]) / 2
  return { median, min: values[0], max: values.at(-1), samples: values }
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
  const results = {}
  for (const [key, samples] of Object.entries(Object.groupBy(rows, row => row[0]))) {
    const match = /^BenchmarkStringLength\/(String|fields=(\d+))\/errors=(\d+)$/.exec(key)
    if (!match || samples.length !== Number(run.samples)) throw new Error(`Invalid samples for ${library} ${version} ${key}`)
    const fields = Number(match[2] ?? 0)
    const errors = Number(match[3])
    if (errors > (fields || 1)) throw new Error(`Impossible error count for ${key}`)
    workloads.set(key, { key, fields, errors })
    results[key] = {}
    for (const [i, unit] of metrics.entries()) {
      results[key][unit] = summarize(samples.map(row => {
        const value = Number(row[2 + 2 * i])
        if (!Number.isFinite(value) || row[3 + 2 * i] !== unit) throw new Error(`Invalid ${unit} in ${row}`)
        return value
      }))
    }
  }
  return { library, module, version, revision, results }
})
if (!workloads.size || revisions.some(r => Object.keys(r.results).length !== workloads.size)) {
  throw new Error('Every revision must cover the same workloads')
}
if (!revisions.length || new Set(revisions.map(r => r.module + '@' + r.version)).size !== revisions.length) {
  throw new Error('Expected unique module revisions')
}

const bundle = await build({
  entryPoints: ['site/page.js'], bundle: true, minify: true, write: false,
  define: { DATA: JSON.stringify({ run, revisions, metrics, workloads: [...workloads.values()] }) },
})
const fonts = ['inter', 'newsreader'].map(name => {
  const dir = `node_modules/@fontsource-variable/${name}`
  const data = readFileSync(`${dir}/files/${name}-latin-wght-normal.woff2`, 'base64')
  return `/* ${readFileSync(`${dir}/LICENSE`, 'utf8')} */
@font-face { font-family: ${name}; font-weight: 200 800; font-display: swap; src: url(data:font/woff2;base64,${data}) }`
})
const html = read('index.html')
  .replace('/* styles */', () => [...fonts, read('style.css')].join('\n'))
  .replace('/* script */', () => bundle.outputFiles[0].text)
mkdirSync('dist', { recursive: true })
writeFileSync('dist/index.html', html)
copyFileSync('site/results.txt', 'dist/results.txt')
console.log(`Built ${revisions.length} revisions, ${workloads.size} workloads, ${revisions.length * run.samples * workloads.size} samples`)

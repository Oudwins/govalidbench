import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { metrics, validate } from '../benchmarks/suite.js'
import { build } from 'esbuild'

const read = file => readFileSync(`site/${file}`, 'utf8')
const data = JSON.parse(readFileSync('benchmarks/results.json', 'utf8'))
validate(data)
const { run, revisions, workloads, zod } = data

function summarize(values) {
  values.sort((a, b) => a - b)
  const middle = Math.floor(values.length / 2)
  const median = (values[middle] + values[Math.ceil(values.length / 2) - 1]) / 2
  return { median, min: values[0], max: values.at(-1), samples: values }
}

let count = 0
for (const r of [...revisions, zod]) {
  for (const [key, samples] of Object.entries(r.results)) {
    count += samples.length
    const units = r === zod ? ['ns/op'] : metrics
    r.results[key] = Object.fromEntries(units.map(unit => [unit, summarize(samples.map(s => s[unit]))]))
  }
}

const bundle = await build({
  entryPoints: ['site/page.js'], bundle: true, minify: true, write: false,
  define: { DATA: JSON.stringify({ run, revisions, metrics, workloads, zod }) },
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
copyFileSync('benchmarks/results.json', 'dist/results.json')
console.log(`Built ${revisions.length} Go revisions and Zod, ${workloads.length} workloads, ${count} samples`)

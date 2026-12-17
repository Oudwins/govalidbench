import * as Plot from '@observablehq/plot'
import { drawGallery, scaleLabel, valueAxis } from './graphs.js'

const { run, compilers, metrics, workloads, zod } = DATA
const goLabel = go => go.replace(/^go/, 'Go ')
const get = id => document.getElementById(id)
const format = value => value.toLocaleString('en-US', { maximumFractionDigits: 3 })
const date = value => new Date(value).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' })
const names = { zog: 'Zog', parse: 'Zog Parse', validator: 'validator', valigo: 'valigo', ozzo: 'Ozzo', govalidator: 'govalidator' }
const colors = { zog: '#3262da', parse: '#b03165', validator: '#008369', valigo: '#d6366f', ozzo: '#da651d', govalidator: '#8e51c7' }
const compiler = get('compiler')
const category = get('category')
const shared = get('shared')
const schema = get('schema')
const errors = get('errors')
const mode = get('mode')
const baseline = get('baseline')
const inspector = get('inspect')
const metricLabels = ['Time', 'Memory', 'Allocations']
const headers = [...document.querySelectorAll('#compare thead button')]
let unit = metrics[0]
const axis = get('axis')
const scale = get('scale')
const galleryScale = get('gallery-scale')
for (const menu of [scale, galleryScale]) {
  for (const label of ['Auto', 'Linear', 'Log']) menu.add(new Option(label, label.toLowerCase()))
}
const view = get('view')
const chart = get('chart')
const gallery = get('gallery')
const scenarios = {
  string: ['String', 'One string between 3 and 10 characters.'],
  slice: ['Slice', 'Ten strings between 2 and 10 characters. The invalid input has nine short strings.'],
  single: ['Single field', 'One string in a typed struct. Ozzo builds the field rule on each call.'],
  simple: ['Mixed struct', 'A string of 5 to 10 characters and an integer from 5 to 10.'],
  complex: ['Nested struct', 'Nested fields, length and range checks, an email, a URL and a color choice.'],
  rules: ['Ten rules', 'Ten minimum lengths from 1 to 10 on the same string. Libraries can stop on the first failure.'],
  flat: ['Flat form', 'Zog uses Validate on a 12-field struct. Zog Parse reads the same input from a map.'],
  collection: ['Nested collection', 'Validate an entire basket of products. Each item has a 3–12 character SKU and a quantity from 1 to 100.'],
  depth: ['Nesting depth', 'Validate a chain of nested pointers. Each level contains one string of at least three characters.'],
  position: ['Error position', 'Validate up to 25 products, stopping at the first bad quantity. The error is in row 1, 13 or 25.'],
  collectionMode: ['Error collection', 'Five of 25 rows have invalid quantities. The same Go loop records the first bad row or all five indexes.'],
  optional: ['Optional fields', 'Six optional strings are empty or filled. Nonempty values must contain at least three characters.'],
  coerce: ['Map parsing', 'Zog parses a product into a typed struct. The quantity is “2” for valid input and “two” for invalid input.'],
  registration: ['Registration', 'Check an email, password and optional nickname. Custom rules require a digit and matching confirmation. The invalid input has a mismatched confirmation.'],
  checkout: ['Checkout', 'Validate a shipping address, three products and a discount code. The invalid order exceeds the quantity limit on the second product.'],
  import: ['Bulk import', 'Validate a batch of 200 products and collect every invalid row index. Invalid quantities are spread evenly through the batch.'],
  create: ['Build schema', 'Zog builds the nested schema and validates the input on every call.'],
}
const errorLabel = n => n === 0 ? 'No errors' : n === 1 ? '1 error' : `${n} errors`
const sizes = new Set(workloads.filter(w => w.fields).map(w => w.fields))
const groups = {
  Core: ['fields', 'string', 'slice', 'single', 'simple', 'complex', 'rules', 'flat'],
  Extended: ['collection', 'depth', 'position', 'collectionMode', 'optional'],
  Specialized: ['create', 'coerce'],
  'Real-world': ['registration', 'checkout', 'import'],
}
for (const name of Object.keys(groups)) category.add(new Option(name, name))

function inputLabel({ scenario, input }) {
  if (scenario === 'import') return `${input}% invalid`
  if (scenario === 'optional') return `${input}% filled`
  if (scenario === 'collection') return `${input} item${input === '1' ? '' : 's'}`
  if (scenario === 'depth') return `${input} level${input === '1' ? '' : 's'}`
  if (scenario === 'collectionMode') return input === 'first' ? 'First error' : 'All errors'
  return input[0].toUpperCase() + input.slice(1)
}

const presets = [
  ['Standard', 'serial/fields=10/errors=0'],
  ['Error handling', 'serial/fields=10/errors=5'],
  ['Complex validation', 'serial/complex/valid'],
  ['Real-world', 'serial/registration/valid'],
  ['High volume', 'serial/import/10'],
].map(([name, key]) => {
  const workload = workloads.find(w => w.key === key)
  const button = document.createElement('button')
  const detail = document.createElement('span')
  detail.textContent = workload.fields
    ? `${workload.fields} fields · ${errorLabel(workload.errors)}`
    : `${scenarios[workload.scenario][0]} · ${inputLabel(workload)}`
  button.append(name, detail)
  button.onclick = () => {
    if (category.value && !groups[category.value].includes(workload.scenario)) category.value = ''
    updateWorkloads(workload)
    render()
  }
  get('presets').append(button)
  return { button, workload }
})

function updateWorkloads(preset) {
  const previous = schema.value
  const include = key => !shared.checked || libraries.every(row =>
    row.releases.some(r => r.capabilities.includes(key)))
  for (const option of category.options) {
    option.disabled = !!option.value && !groups[option.value].some(include)
  }
  if (category.selectedOptions[0].disabled) category.value = ''
  schema.replaceChildren()
  for (const [name, keys] of Object.entries(groups)) {
    if (category.value && category.value !== name) continue
    const group = document.createElement('optgroup')
    group.label = name
    for (const key of keys.filter(include)) {
      if (key === 'fields') {
        for (const size of sizes) group.append(new Option(`${size} field${size === 1 ? '' : 's'}`, size))
      } else group.append(new Option(scenarios[key][0], key))
    }
    if (group.children.length) schema.append(group)
  }
  schema.value = preset?.fields ?? preset?.scenario ?? previous
  if (schema.selectedIndex < 0) schema.selectedIndex = 0
  if (preset) mode.value = preset.mode
  if (preset || previous !== schema.value) updateInputs()
  if (preset) errors.value = preset.errors ?? preset.input
}
category.onchange = shared.onchange = () => updateWorkloads()
const buttons = metrics.map((key, i) => {
  const button = document.createElement('button')
  button.textContent = metricLabels[i]
  button.onclick = headers[i].onclick = () => {
    unit = key
    render()
  }
  get('metric').append(button)
  return button
})

function updateInputs() {
  const previous = errors.value === 'invalid' ? 1 : errors.dataset.fields ? Number(errors.value) : 0
  get('description').textContent = scenarios[schema.value]?.[1] ?? 'Each field contains a string between 3 and 10 characters. Invalid fields contain a single character.'
  const available = workloads.filter(w => String(w.fields ?? w.scenario) === schema.value)
  mode.hidden = !available.some(w => w.mode === 'parallel')
  if (mode.hidden) mode.value = 'serial'
  const inputs = available.filter(w => w.mode === mode.value)
  errors.dataset.fields = inputs[0].fields ?? ''
  errors.replaceChildren(...inputs.map(w => w.fields
    ? new Option(errorLabel(w.errors), w.errors)
    : new Option(inputLabel(w), w.input)))
  if (inputs[0].fields) errors.value = Math.min(previous, inputs.at(-1).errors)
  else if (inputs[0].input === 'valid') errors.value = previous ? 'invalid' : 'valid'
  view.options.length = 1
}
schema.onchange = updateInputs

// Show Parse alongside Validate on the same flat-form inputs.
const parseKeys = workloads.filter(w => w.scenario === 'parse')
const forFlatForm = data => Object.fromEntries(parseKeys.map(w => [w.key.replace('/parse/', '/flat/'), data[w.key]]))
const series = {}
for (const { go, revisions } of compilers) {
  compiler.add(new Option(goLabel(go), go))
  const groups = Object.groupBy(revisions, r => r.library)
  groups.parse = groups.zog.map(r => ({
    ...r, library: 'parse', results: forFlatForm(r.results), measured: forFlatForm(r.measured),
  }))
  for (const [key, releases] of Object.entries(groups)) {
    const versions = series[key] ??= new Map()
    for (const r of releases) {
      if (!versions.has(r.version)) versions.set(r.version, { version: r.version, revision: r.revision, byGo: {} })
      versions.get(r.version).byGo[go] = r
    }
  }
}
const rows = Object.entries(series).map(([key, versions]) => {
  const name = names[key] ?? key
  const toggle = document.createElement('label')
  const checkbox = document.createElement('input')
  checkbox.type = 'checkbox'
  checkbox.checked = true
  toggle.style.setProperty('--series', colors[key])
  toggle.append(checkbox, name)
  get('libraries').append(toggle)

  const row = get('row').content.firstElementChild.cloneNode(true)
  const link = row.querySelector('a')
  const select = row.querySelector('select')
  const option = new Option(name, key)
  baseline.add(option)
  row.style.setProperty('--series', colors[key])
  link.textContent = name
  select.ariaLabel = `${name} version`
  const releases = [...versions.values()].sort((a, b) =>
    b.revision.localeCompare(a.revision) || b.version.localeCompare(a.version, 'en', { numeric: true }))
  for (const [back, release] of releases.entries()) {
    const label = release.version.startsWith('v0.0.0-') ? release.version.split('-').at(-1).slice(0, 8) : release.version
    const option = new Option(label, release.version)
    option.title = `${release.version} · ${date(release.revision)}`
    select.add(option)
    Object.assign(release, { back, name, label, date: new Date(release.revision) })
  }
  select.selectedIndex = 0
  get('rows').append(row)
  const item = { key, checkbox, toggle, row, link, select, option, versions: releases, preferred: 0 }
  select.onchange = () => { item.preferred = select.selectedIndex }
  return item
})
const libraries = rows.filter(r => r.key !== 'parse')
const coverage = get('coverage')
for (const row of libraries) {
  const header = document.createElement('th')
  header.scope = 'col'
  const menu = document.createElement('select')
  menu.ariaLabel = `${row.link.textContent} support version`
  for (const r of row.versions) menu.add(new Option(r.label, r.version))
  menu.onchange = drawSupport
  row.support = menu
  header.append(row.link.textContent, menu)
  get('support-versions').append(header)
}

function drawSupport() {
  get('coverage-go').textContent = goLabel(compiler.value)
  const body = get('support-rows')
  body.replaceChildren()
  for (const key of [...Object.values(groups).flat(), 'parse']) {
    const tr = body.insertRow()
    const label = document.createElement('th')
    label.scope = 'row'
    label.textContent = key === 'fields' ? 'Field counts' : key === 'parse' ? 'Flat form · Parse' : scenarios[key][0]
    tr.append(label)
    for (const row of libraries) {
      const r = row.releases[row.support.selectedIndex]
      const cell = tr.insertCell()
      if (r.requiresGo) cell.textContent = `Requires ${goLabel(r.requiresGo)}`
      else if (!r.capabilities.includes(key)) cell.textContent = r.unsupported?.[key] ?? 'No benchmark'
      else {
        cell.textContent = r.assisted?.includes(key) ? 'Custom' : 'Native'
        cell.className = cell.textContent.toLowerCase()
      }
    }
  }
}
get('support').onclick = () => {
  coverage.hidden = !coverage.hidden
  get('support').setAttribute('aria-expanded', !coverage.hidden)
  if (!coverage.hidden) drawSupport()
}

const color = { domain: Object.values(names), range: Object.values(colors) }

function drawHistory(points, metricName, key) {
  const byDate = axis.value === 'date'
  const x = byDate ? 'date' : 'back'
  const width = chart.clientWidth
  const describe = p => `${p.name} ${p.label} · ${date(p.revision)} · Median ${format(p.median)} ${unit} · Range ${format(p.min)}–${format(p.max)}`
  const selected = points.filter(p => p.selected)
  const y = valueAxis(points.flatMap(p => p.samples), scale.value, 8)
  get('period').textContent = `Median ${metricName} (${unit}) · Lower is better · ${scaleLabel[y.type]}`
  get('axis-note').textContent = `${byDate ? 'Dates refer to module revisions.' : '0 is the newest listed version of each library.'} Rings mark compared versions. Whiskers show the sample range.`
  const oldest = Math.max(...points.map(p => p.back))
  const order = Array.from({ length: oldest + 1 }, (_, i) => oldest - i)
  const stride = Math.max(1, Math.ceil(order.length * 26 / (width - 72)))
  const plot = Plot.plot({
    width, height: width < 540 ? 250 : 306, marginLeft: 49, marginRight: 24, marginBottom: 34, color,
    style: { fontSize: '12px', fontFamily: 'inherit', background: 'transparent' },
    ariaLabel: `Median ${unit} and sample range by ${axis.selectedOptions[0].text}`,
    x: byDate
      ? { type: 'utc', label: null, ticks: Math.max(3, width / 105), tickSize: 0, tickPadding: 12 }
      : { type: 'point', domain: order, ticks: order.filter(n => n % stride === 0), label: null, tickSize: 0, tickPadding: 12 },
    y,
    marks: [
      Plot.ruleX(points, { x, y1: 'min', y2: 'max', stroke: 'name', strokeWidth: 3, strokeOpacity: 0.55 }),
      Plot.lineY(points, { x, y: 'median', stroke: 'name', z: 'segment', strokeWidth: 2.5 }),
      Plot.dot(selected, { x, y: 'median', r: 9, stroke: 'name' }),
      Plot.dot(points, { x, y: 'median', r: 5, fill: 'name', stroke: 'white', strokeWidth: 1.5, title: describe }),
    ],
  })
  const dots = plot.querySelectorAll('circle:has(title)')
  const previous = inspector.value
  inspector.replaceChildren(...points.map(p => new Option(`${p.name} ${p.label}`, p.library + '@' + p.version)))
  function inspect(index) {
    const p = points[index]
    inspector.selectedIndex = index
    plot.querySelector('.inspected')?.classList.remove('inspected')
    dots[index].classList.add('inspected')
    get('selection').style.setProperty('--series', colors[p.library])
    get('revision').textContent = `Revision date · ${date(p.revision)}${dates.length > 1 ? ` · Measured ${date(p.measuredAt)}` : ''}`
    get('median').textContent = format(p.median)
    get('unit').textContent = unit
    get('min').textContent = format(p.min)
    get('max').textContent = format(p.max)
    const comparison = get('by-compiler')
    comparison.hidden = compilers.length === 1
    comparison.replaceChildren(`Same release · Median ${unit}`)
    for (const [go, release] of Object.entries(p.byGo)) {
      const row = document.createElement('div')
      const value = document.createElement('strong')
      const result = release.results[key]?.[unit]
      value.textContent = result ? format(result.median) : release.requiresGo ? `Requires ${goLabel(release.requiresGo)}` : 'Unsupported'
      row.append(goLabel(go), value)
      comparison.append(row)
    }
  }
  for (const [index, dot] of dots.entries()) {
    dot.setAttribute('tabindex', '0')
    dot.setAttribute('aria-label', describe(points[index]))
    dot.onpointerenter = dot.onfocus = dot.onclick = () => inspect(index)
  }
  inspector.onchange = () => inspect(inspector.selectedIndex)
  inspector.value = previous
  inspect(inspector.selectedIndex < 0 ? 0 : inspector.selectedIndex)
  chart.replaceChildren(plot)
}

function render() {
  const workload = workloads.find(w => w.mode === mode.value &&
    String(w.fields ?? w.scenario) === schema.value && String(w.errors ?? w.input) === errors.value)
  for (const preset of presets) preset.button.setAttribute('aria-pressed', preset.workload === workload)
  const unsupported = []
  const available = rows.filter(item => {
    const { key, releases, select, preferred } = item
    const first = releases.findIndex(r => r.results[workload.key])
    if (first < 0 && releases.some(r => !r.requiresGo)) {
      if (key !== 'parse' || workload.scenario === 'flat') unsupported.push(names[key] ?? key)
      return false
    }
    const missing = []
    for (const r of releases) {
      const option = select.options[r.back]
      option.disabled = !r.results[workload.key]
      if (r.requiresGo) {
        option.text = `${r.label} · Requires ${goLabel(r.requiresGo)}`
        if (key !== 'parse') unsupported.push(`${r.name} ${r.label} requires ${goLabel(r.requiresGo)}`)
      } else {
        option.text = option.disabled ? `${r.label} · Unsupported` : r.label
        if (option.disabled) {
          const reason = r.unsupported?.[workload.scenario]
          missing.push(reason ? `${r.label} · ${reason}` : r.label)
        }
      }
    }
    if (first < 0) return false
    if (missing.length) unsupported.push(`${names[key] ?? key} (${missing.join(', ')})`)
    select.selectedIndex = select.options[preferred].disabled ? first : preferred
    item.link.href = `https://pkg.go.dev/${releases[select.selectedIndex].module}`
    item.latest = first
    return true
  })
  get('availability').hidden = !unsupported.length
  get('availability').textContent = `Unavailable · ${unsupported.join(', ')}`
  if (available.length && !available.some(r => r.checkbox.checked)) available[0].checkbox.checked = true
  const visible = available.filter(r => r.checkbox.checked)
  for (const row of rows) {
    row.toggle.hidden = !available.includes(row)
    row.row.hidden = row.option.disabled = row.option.hidden = !visible.includes(row)
    row.checkbox.disabled = visible.length === 1 && row.checkbox.checked
  }
  const assisted = visible.filter(row => {
    const r = row.releases[row.select.selectedIndex]
    return r.assisted?.includes(row.key === 'parse' ? 'parse' : workload.scenario)
  })
  get('implementation').hidden = !assisted.length
  get('implementation').textContent = `Includes custom code · ${assisted.map(r => r.link.textContent).join(', ')}`
  const reference = zod.results[workload.key]?.['ns/op']
  get('reference').hidden = !reference
  if (reference) get('reference').textContent = `JavaScript reference · Zod ${zod.version} safeParse · ${format(reference.median)} ns/op (median)`
  for (const panel of document.querySelectorAll('#compare table, #compare .controls, #history, #explore')) {
    panel.hidden = !visible.length
  }
  if (!visible.length) {
    get('comparison').textContent = 'No Go versions support this workload.'
    return
  }
  if (!visible.some(row => row.key === baseline.value)) baseline.value = visible[0].key
  const points = visible.flatMap(({ releases, select }) => releases
    .filter(r => r.results[workload.key])
    .map((r, i) => ({
      ...r, ...r.results[workload.key][unit], selected: r.version === select.value,
      measuredAt: r.measured[workload.key], segment: r.library + (r.back - i),
    })))
  const chosen = points.filter(p => p.selected)
  const base = chosen.find(p => p.library === baseline.value)
  const maxima = metrics.map(m => Math.max(...chosen.map(p => p.results[workload.key][m].median)) || 1)
  const metricName = metricLabels[metrics.indexOf(unit)].toLowerCase()
  buttons.forEach((button, i) => {
    const active = metrics[i] === unit
    button.setAttribute('aria-pressed', active)
    headers[i].parentElement.setAttribute('aria-sort', active ? 'ascending' : 'none')
  })
  get('relative').textContent = 'vs ' + base.name
  const sorted = chosen.toSorted((a, b) => a.median - b.median)
  const focused = document.activeElement
  let position = 1
  for (const [rank, p] of sorted.entries()) {
    const row = visible.find(r => r.key === p.library)
    row.select.title = row.select.selectedOptions[0].title
    if (rank && sorted[rank - 1].median !== p.median) position = rank + 1
    row.row.cells[0].dataset.rank = position
    metrics.forEach((m, i) => {
      const cell = row.row.cells[i + 2]
      const { median } = p.results[workload.key][m]
      cell.classList.toggle('active', m === unit)
      cell.style.setProperty('--size', `${100 * median / maxima[i]}%`)
      cell.textContent = format(median)
    })
    const ratio = row.row.cells[5]
    ratio.dataset.base = base.name
    ratio.textContent = p === base ? 'Base' : base.median ? `${(p.median / base.median).toLocaleString('en-US', { maximumSignificantDigits: 3 })}×` : '—'
    ratio.classList.toggle('base', p === base)
    const current = get('rows').children[rank]
    if (current !== row.row) get('rows').insertBefore(row.row, current)
  }
  if (focused !== document.activeElement) focused.focus({ preventScroll: true })
  get('comparison').textContent = `Ranked by median ${metricName} · Lower is better${base.median ? '' : ' · No ratios for a zero baseline'}`
  get('latest').disabled = available.every(row => row.select.selectedIndex === row.latest)
  drawHistory(points, metricName, workload.key)
  drawGallery({ gallery, view, points, chosen, workloads, workload, unit, color, format, errorLabel, inputLabel, mode: galleryScale.value })
}

get('latest').onclick = () => {
  for (const row of rows) row.preferred = 0
  render()
}
get('about').onclick = event => {
  event.preventDefault()
  get('method').open = true
  get('method').scrollIntoView()
  get('method').querySelector('summary').focus()
}
let dates
function updateCompiler() {
  for (const row of rows) row.releases = row.versions.map(v => ({ ...v, ...v.byGo[compiler.value] }))
  for (const row of libraries) {
    const first = row.releases.findIndex(r => !r.requiresGo)
    row.support.selectedIndex = Math.max(0, first)
  }
  updateWorkloads(schema.value ? undefined : presets[0].workload)
  if (!coverage.hidden) drawSupport()
  const revisions = compilers[compiler.selectedIndex].revisions.filter(r => !r.requiresGo)
  const libraryCount = new Set(revisions.map(r => r.library)).size
  get('scope').textContent = `Compare ${revisions.length} versions of ${libraryCount} Go libraries on shared workloads.`
  dates = [...new Set(revisions.flatMap(r => Object.values(r.measured)))].sort()
  get('measured').textContent = dates.length ? `${dates.length > 1 ? 'Last measured' : 'Measured'} ${date(dates.at(-1))}` : ''
  get('sample-count').textContent = `${goLabel(compiler.value)} · ${run.samples} samples`
  get('environment').textContent = `${goLabel(compiler.value)} on ${run.goos}/${run.goarch}, ${run.cpu}. ${run.workers === 1 ? 'Versions ran one at a time.' : `Up to ${run.workers} versions ran concurrently.`} GOMAXPROCS=${run.gomaxprocs.serial} for serial and ${run.gomaxprocs.parallel} for parallel runs. Node.js ${run.node} for Zod. Each input has ${run.samples} samples targeting ${run.durationMs} ms each.`
}
compiler.onchange = updateCompiler
updateCompiler()
document.addEventListener('change', event => {
  if (event.target !== inspector && !coverage.contains(event.target)) render()
})
render()
let lastWidth = chart.clientWidth
new ResizeObserver(() => {
  if (lastWidth !== chart.clientWidth) {
    lastWidth = chart.clientWidth
    render()
  }
}).observe(chart)

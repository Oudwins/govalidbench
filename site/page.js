import * as Plot from '@observablehq/plot'
import { compact, drawGallery, logTicks } from './graphs.js'

const { run, revisions, metrics, workloads } = DATA
const get = id => document.getElementById(id)
const format = value => value.toLocaleString('en-US', { maximumFractionDigits: 3 })
const date = value => new Date(value).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' })
const names = { zog: 'Zog', validator: 'validator', ozzo: 'Ozzo', govalidator: 'govalidator' }
const colors = { zog: '#3262da', validator: '#008369', ozzo: '#da651d', govalidator: '#8e51c7' }
const schema = get('schema')
const errors = get('errors')
const baseline = get('baseline')
const inspector = get('inspect')
const metricLabels = ['Time', 'Memory', 'Allocations']
const headers = [...document.querySelectorAll('thead button')]
let unit = metrics[0]
const axis = get('axis')
const scale = get('scale')
const view = get('view')
const chart = get('chart')
const gallery = get('gallery')
const sizes = [...new Set(workloads.map(w => w.fields))]
const errorLabel = n => n === 0 ? 'No errors' : n === 1 ? '1 error' : `${n} errors`
for (const size of sizes) schema.add(new Option(size ? `${size} field${size === 1 ? '' : 's'}` : 'String', size))
schema.value = '10'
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

function updateErrors() {
  const previous = Number(errors.value)
  const available = workloads.filter(w => w.fields === Number(schema.value))
  errors.replaceChildren(...available.map(w => new Option(errorLabel(w.errors), w.errors)))
  errors.value = Math.min(previous, available.at(-1).errors)
}
schema.onchange = updateErrors
updateErrors()

const rows = Object.entries(Object.groupBy(revisions, r => r.library)).map(([key, releases]) => {
  const name = names[key]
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
  link.href = `https://pkg.go.dev/${releases[0].module}`
  select.ariaLabel = `${name} version`
  releases.sort((a, b) => b.revision.localeCompare(a.revision))
  for (const [back, release] of releases.entries()) {
    const label = release.version.startsWith('v0.0.0-') ? release.version.split('-').at(-1).slice(0, 8) : release.version
    const option = new Option(label, release.version)
    option.title = `${release.version} · ${date(release.revision)}`
    select.add(option)
    Object.assign(release, { back, name, label, date: new Date(release.revision) })
  }
  select.selectedIndex = 0
  get('rows').append(row)
  return { key, checkbox, row, select, option, releases }
})
const color = { domain: Object.values(names), range: Object.values(colors) }

function drawHistory(points, metricName) {
  const byDate = axis.value === 'date'
  const x = byDate ? 'date' : 'back'
  const width = chart.clientWidth
  const describe = p => `${p.name} ${p.label} · ${date(p.revision)} · Median ${format(p.median)} ${unit} · Range ${format(p.min)}–${format(p.max)}`
  const selected = points.filter(p => p.selected)
  const min = Math.min(...points.map(p => p.min))
  const max = Math.max(1, ...points.map(p => p.max))
  scale.options[0].disabled = min === 0
  if (!min) scale.value = 'linear'
  const log = scale.value === 'log'
  const domain = log ? [min * 0.8, max * 1.25] : [0, max * 1.06]
  get('period').textContent = `Median ${metricName} (${unit}) · Lower is better`
  get('axis-note').textContent = `${byDate ? 'Dates refer to module revisions.' : '0 is the newest measured version of each library.'} Rings mark compared versions. Whiskers show the sample range.${!min ? ' Zero values require a linear scale.' : ''}`
  const order = [...new Set(points.map(p => p.back))].sort((a, b) => b - a)
  const stride = Math.max(1, Math.ceil(order.length * 26 / (width - 72)))
  const plot = Plot.plot({
    width, height: width < 540 ? 250 : 306, marginLeft: 49, marginRight: 24, marginBottom: 34, color,
    style: { fontSize: '12px', fontFamily: 'inherit', background: 'transparent' },
    ariaLabel: `Median ${unit} and sample range by ${axis.selectedOptions[0].text}`,
    x: byDate
      ? { type: 'utc', label: null, ticks: Math.max(3, width / 105), tickSize: 0, tickPadding: 12 }
      : { type: 'point', domain: order, ticks: order.filter(n => n % stride === 0), label: null, tickSize: 0, tickPadding: 12 },
    y: {
      type: scale.value, domain, label: null, grid: true, tickSize: 0, tickPadding: 10,
      ticks: log ? logTicks(domain) : 6, tickFormat: compact,
    },
    marks: [
      Plot.ruleX(points, { x, y1: 'min', y2: 'max', stroke: 'name', strokeWidth: 3, strokeOpacity: 0.55 }),
      Plot.lineY(points, { x, y: 'median', stroke: 'name', strokeWidth: 2.5 }),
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
    get('revision').textContent = `Revision date · ${date(p.revision)}`
    get('median').textContent = format(p.median)
    get('unit').textContent = unit
    get('min').textContent = format(p.min)
    get('max').textContent = format(p.max)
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
  const workload = workloads.find(w => w.fields === Number(schema.value) && w.errors === Number(errors.value))
  const visible = rows.filter(row => row.checkbox.checked)
  for (const row of rows) {
    row.row.hidden = row.option.disabled = !row.checkbox.checked
    row.checkbox.disabled = visible.length === 1 && row.checkbox.checked
  }
  if (!visible.some(row => row.key === baseline.value)) baseline.value = visible[0].key
  const points = visible.flatMap(({ releases, select }) => releases.map(r => ({
    ...r, ...r.results[workload.key][unit], selected: r.version === select.value,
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
  get('latest').disabled = rows.every(row => row.select.selectedIndex === 0)
  drawHistory(points, metricName)
  drawGallery({ gallery, view, points, chosen, workloads, workload, unit, color, format, errorLabel, auto: get('gallery-scale').value === 'auto' })
}

get('latest').onclick = () => {
  for (const row of rows) row.select.selectedIndex = 0
  render()
}
get('about').onclick = event => {
  event.preventDefault()
  get('method').open = true
  get('method').scrollIntoView()
  get('method').querySelector('summary').focus()
}
get('scope').textContent = `Compare ${revisions.length} versions of ${rows.length} libraries on the same validation workload.`
get('measured').textContent = `Measured ${date(run.measured)}`
get('sample-count').textContent = `Median of ${run.samples} samples`
get('environment').textContent = `${run.go} on ${run.goos}/${run.goarch}, ${run.cpu}. GOMAXPROCS=${run.gomaxprocs}, ${run.samples} samples of ${run.benchtime} per input and revision.`
document.addEventListener('change', event => {
  if (event.target !== inspector) render()
})
render()
let lastWidth = chart.clientWidth
new ResizeObserver(() => {
  if (lastWidth !== chart.clientWidth) {
    lastWidth = chart.clientWidth
    render()
  }
}).observe(chart)

import * as Plot from '@observablehq/plot'
import { drawGallery } from './graphs.js'

const { run, revisions, metrics, workloads } = DATA
const get = id => document.getElementById(id)
const format = value => value.toLocaleString('en-US', { maximumFractionDigits: 3 })
const date = value => new Date(value).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' })
const names = { zog: 'Zog', validator: 'validator', ozzo: 'Ozzo', govalidator: 'govalidator' }
const colors = { zog: '#2454c3', validator: '#00776a', ozzo: '#bd4e0d', govalidator: '#8842aa' }
const schema = get('schema')
const errors = get('errors')
const metric = get('metric')
const axis = get('axis')
const scale = get('scale')
const view = get('view')
const chart = get('chart')
const gallery = get('gallery')
const sizes = [...new Set(workloads.map(w => w.fields))]
const errorLabel = n => n === 0 ? 'No errors' : n === 1 ? '1 error' : `${n} errors`
for (const size of sizes) schema.add(new Option(size ? `${size} field${size === 1 ? '' : 's'}` : 'String', size))
schema.value = '10'
for (const [i, unit] of metrics.entries()) metric.add(new Option(['Time', 'Memory', 'Allocations'][i], unit))

function updateErrors() {
  const previous = Number(errors.value)
  const available = workloads.filter(w => w.fields === Number(schema.value))
  errors.replaceChildren(...available.map(w => new Option(errorLabel(w.errors), w.errors)))
  errors.value = Math.min(previous, available.at(-1).errors)
}
schema.onchange = updateErrors
updateErrors()

const rows = Object.entries(Object.groupBy(revisions, r => r.library)).map(([key, releases], index) => {
  const name = names[key]
  const toggle = document.createElement('label')
  const checkbox = document.createElement('input')
  checkbox.type = 'checkbox'
  checkbox.checked = true
  toggle.style.setProperty('--series', colors[key])
  toggle.append(checkbox, name)
  get('libraries').append(toggle)

  const row = get('row').content.firstElementChild.cloneNode(true)
  const [link, select, track, value, ratio, radio] = row.children
  row.style.setProperty('--series', colors[key])
  link.textContent = name
  link.href = `https://pkg.go.dev/${releases[0].module}`
  select.ariaLabel = `${name} version`
  releases.sort((a, b) => b.revision.localeCompare(a.revision))
  for (const [back, release] of releases.entries()) {
    const label = release.version.startsWith('v0.0.0-') ? release.version.split('-').at(-1) : release.version
    const option = new Option(label, release.version)
    option.title = `${release.version} · ${date(release.revision)}`
    select.add(option)
    Object.assign(release, { back, name, label, date: new Date(release.revision) })
  }
  select.selectedIndex = 0
  radio.ariaLabel = `Use ${name} as baseline`
  radio.checked = index === 0
  get('rows').append(row)
  return { checkbox, row, select, track, value, ratio, radio, releases }
})
const color = { domain: Object.values(names), range: Object.values(colors) }

function drawHistory(points, unit) {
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
  get('period').textContent = `${unit} · Lower is better. Dots show medians and whiskers show the min–max range. Rings mark selected versions. ${byDate ? 'Dates are module revisions.' : 'Zero is the latest measured version.'}${!min ? ' Zero values require a linear scale.' : ''}`
  get('selection').textContent = 'Hover, tap or focus a point to inspect its version and measurements.'
  const plot = Plot.plot({
    width, height: 310, marginLeft: 57, marginRight: 28, marginBottom: 38, color,
    style: { fontSize: '12px', background: 'transparent' },
    ariaLabel: `Median ${unit} and sample range by ${axis.selectedOptions[0].text}`,
    x: byDate
      ? { type: 'utc', label: null, ticks: Math.max(3, width / 105), tickSize: 0, tickPadding: 12 }
      : { type: 'point', domain: [...new Set(points.map(p => p.back))].sort((a, b) => b - a), label: null },
    y: {
      type: scale.value, label: null, grid: true, ticks: 6, tickSize: 0, tickPadding: 10,
      domain: log ? [min * 0.8, max * 1.25] : [0, max * 1.06],
      tickFormat: '~s',
    },
    marks: [
      Plot.ruleX(points, { x, y1: 'min', y2: 'max', stroke: 'name', strokeWidth: 3, strokeOpacity: 0.55 }),
      Plot.lineY(points, { x, y: 'median', stroke: 'name', strokeWidth: 2.5 }),
      Plot.dot(selected, { x, y: 'median', r: 9, stroke: 'name' }),
      Plot.dot(points, { x, y: 'median', r: 5, fill: 'name', stroke: 'white', strokeWidth: 1.5, title: describe }),
    ],
  })
  for (const dot of plot.querySelectorAll('circle:has(title)')) {
    dot.setAttribute('tabindex', '0')
    const inspect = () => { get('selection').textContent = dot.textContent }
    dot.onpointerenter = dot.onfocus = dot.onclick = inspect
  }
  chart.replaceChildren(plot)
}

function render() {
  const unit = metric.value
  const workload = workloads.find(w => w.fields === Number(schema.value) && w.errors === Number(errors.value))
  const visible = rows.filter(row => row.checkbox.checked)
  for (const row of rows) {
    row.row.hidden = !row.checkbox.checked
    row.checkbox.disabled = visible.length === 1 && row.checkbox.checked
  }
  if (!visible.some(row => row.radio.checked)) visible[0].radio.checked = true
  const points = visible.flatMap(({ releases, select }) => releases.map(r => ({
    ...r, ...r.results[workload.key][unit], selected: r.version === select.value,
  })))
  const chosen = points.filter(p => p.selected)
  const base = chosen[visible.findIndex(row => row.radio.checked)]
  const max = Math.max(...chosen.map(p => p.median)) || 1
  get('unit').textContent = unit
  for (const [i, row] of visible.entries()) {
    const { median } = chosen[i]
    row.select.title = row.select.selectedOptions[0].title
    row.track.firstElementChild.style.width = `${100 * median / max}%`
    row.value.textContent = format(median)
    row.ratio.textContent = row.radio.checked ? 'Base' : base.median ? `${format(median / base.median)}×` : '—'
  }
  const note = base.median ? `Ratios compare each median with ${base.name}.` : 'Ratios are undefined for a zero baseline.'
  get('comparison').textContent = `Median of ${run.samples} samples. ${note}`
  get('latest').disabled = rows.every(row => row.select.selectedIndex === 0)
  drawHistory(points, unit)
  drawGallery({ gallery, view, points, chosen, workloads, workload, unit, color, format, errorLabel })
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
get('measured').textContent = `Measured ${date(run.measured)} · ${revisions.length} revisions`
get('environment').textContent = `${run.go} on ${run.goos}/${run.goarch}, ${run.cpu}. GOMAXPROCS=${run.gomaxprocs}, ${run.samples} samples of ${run.benchtime} per input and revision.`
document.addEventListener('change', render)
render()
let lastWidth = chart.clientWidth
new ResizeObserver(() => {
  if (lastWidth !== chart.clientWidth) {
    lastWidth = chart.clientWidth
    render()
  }
}).observe(chart)

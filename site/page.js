import * as Plot from '@observablehq/plot'

const { run, revisions, metrics, inputs } = DATA
const get = id => document.getElementById(id)
const format = value => value.toLocaleString('en-US', { maximumFractionDigits: 3 })
const date = value => new Date(value).toLocaleDateString('en-GB', { dateStyle: 'medium', timeZone: 'UTC' })
const name = { zog: 'Zog', validator: 'validator', ozzo: 'Ozzo', govalidator: 'govalidator' }
const label = version => version.startsWith('v0.0.0-') ? version.split('-').at(-1) : version
const groups = Object.groupBy(revisions, r => r.library)
const params = new URLSearchParams(location.hash.slice(1))
const input = get('input')
const metric = get('metric')
const library = get('library')

function options(select, values, labels, initial) {
  for (const [i, value] of values.entries()) select.add(new Option(labels[i], value))
  if (values.includes(initial)) select.value = initial
}

options(input, inputs, ['Valid “test”', 'Invalid “t”'], params.get('input'))
options(metric, metrics, ['Time (ns/op)', 'Memory (B/op)', 'Allocations (allocs/op)'], params.get('metric'))
const libraries = Object.keys(groups)
options(library, libraries, libraries.map(key => name[key]), params.get('history'))
const base = libraries.includes(params.get('base')) ? params.get('base') : libraries[0]
const rows = libraries.map(key => {
  const releases = groups[key].sort((a, b) => a.revision.localeCompare(b.revision))
  const versions = releases.map(r => r.version).reverse()
  const row = get('row').content.firstElementChild.cloneNode(true)
  const [link, select, track, value, ratio, radio] = row.children
  link.textContent = name[key]
  link.href = `https://pkg.go.dev/${releases[0].module}`
  select.ariaLabel = `${name[key]} version`
  options(select, versions, versions.map(label), params.get(key))
  select.onchange = () => { library.value = key }
  radio.ariaLabel = `Use ${name[key]} as baseline`
  radio.checked = key === base
  get('rows').append(row)
  return { key, select, track, value, ratio, radio, releases }
})

function drawHistory() {
  const { releases, select } = rows.find(row => row.key === library.value)
  const points = releases.map(r => ({ ...r[input.value][metric.value], version: label(r.version), date: date(r.revision) }))
  const selected = points.find(p => p.version === label(select.value))
  const range = p => `${format(p.min)}–${format(p.max)}`
  const unit = metric.value
  get('period').textContent = `${points[0].date} – ${points.at(-1).date} · ${unit}`
  get('selection').textContent = `${selected.version} on ${selected.date} · Median ${format(selected.median)} ${unit} · Range ${range(selected)}`
  const chart = get('chart')
  const width = chart.clientWidth
  const rotate = width < points.length * 76
  const top = Math.max(1, ...points.map(p => p.max))
  chart.replaceChildren(Plot.plot({
    width, height: rotate ? 260 : 215, marginLeft: 45, marginRight: 18, marginBottom: rotate ? 68 : 32,
    style: { fontSize: '12px', background: 'transparent' },
    ariaLabel: `${name[library.value]} median and sample range in ${unit} by revision`,
    x: { type: 'point', domain: points.map(p => p.version), label: null, tickRotate: rotate ? -55 : 0, tickSize: 0, tickPadding: 12 },
    y: { label: null, domain: [0, top * 1.06], grid: true, ticks: 5, tickSize: 0, tickPadding: 10 },
    marks: [
      Plot.ruleY([0], { strokeOpacity: 0.3 }),
      Plot.ruleX(points, { x: 'version', y1: 'min', y2: 'max', stroke: 'var(--range)', strokeWidth: 3 }),
      Plot.lineY(points, { x: 'version', y: 'median', stroke: 'var(--blue)', strokeWidth: 2.5 }),
      Plot.dot([selected], { x: 'version', y: 'median', r: 9, stroke: 'var(--blue)' }),
      Plot.dot(points, { x: 'version', y: 'median', r: 5, fill: 'var(--blue)', stroke: 'white', strokeWidth: 1.5,
        title: p => `${p.version} · ${p.date}\n${format(p.median)} ${unit} (${range(p)})` }),
    ],
  }))
  get('values').replaceChildren()
  for (const point of points) {
    const row = get('values').insertRow()
    for (const text of [point.version, point.date, format(point.median), range(point)]) row.insertCell().textContent = text
  }
}

function render() {
  const values = rows.map(({ releases, select }) => {
    const release = releases.find(r => r.version === select.value)
    select.title = `${release.version} · ${date(release.revision)}`
    return release[input.value][metric.value].median
  })
  const index = rows.findIndex(row => row.radio.checked)
  const baseline = values[index]
  const max = Math.max(...values) || 1
  get('unit').textContent = metric.value
  for (const [i, row] of rows.entries()) {
    row.track.firstElementChild.style.width = `${100 * values[i] / max}%`
    row.value.textContent = format(values[i])
    row.ratio.textContent = i === index ? 'Base' : baseline ? `${format(values[i] / baseline)}×` : '—'
  }
  const note = baseline ? `Ratios compare each median with ${name[rows[index].key]}.` : 'Ratios are undefined for a zero baseline.'
  get('comparison').textContent = `Median of ${run.samples} samples. ${note}`
  drawHistory()
}

function update() {
  render()
  const state = new URLSearchParams({ input: input.value, metric: metric.value, history: library.value })
  for (const row of rows) {
    state.set(row.key, row.select.value)
    if (row.radio.checked) state.set('base', row.key)
  }
  history.replaceState(null, '', `#${state}`)
}
document.addEventListener('change', update)
window.addEventListener('hashchange', () => location.reload())
get('share').onclick = async () => {
  try {
    await navigator.clipboard.writeText(location.href)
    get('share').textContent = 'Copied!'
    setTimeout(() => { get('share').textContent = 'Copy link' }, 1800)
  } catch {
    window.prompt('Copy comparison link', location.href)
  }
}
get('about').onclick = event => {
  event.preventDefault()
  get('method').open = true
  get('method').scrollIntoView()
  get('method').querySelector('summary').focus()
}
get('measured').textContent = `Measured ${date(run.measured)} · ${revisions.length} revisions`
get('environment').textContent = `${run.go} on ${run.goos}/${run.goarch}, ${run.cpu}. GOMAXPROCS=${run.gomaxprocs}, ${run.samples} samples of ${run.benchtime} per input and revision.`
window.addEventListener('resize', drawHistory)
update()

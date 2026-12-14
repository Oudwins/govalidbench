import * as Plot from '@observablehq/plot'

const numbers = new Intl.NumberFormat('en-US', { notation: 'compact', maximumSignificantDigits: 3 })
const compact = value => numbers.format(value).replace('K', 'k')
const numeric = { type: 'linear', label: null, grid: true, ticks: 4, tickFormat: compact, tickSize: 0, tickPadding: 8, zero: true }
export const scaleLabel = { linear: 'Linear scale', log: 'Log scale', symlog: 'Symmetric log' }

// Plot's default log grid includes unlabeled minor ticks. Keep only readable steps.
function logTicks([low, high], limit) {
  const decades = Math.log10(high / low)
  const steps = decades * 3 <= limit ? [1, 2, 5] : decades * 2 <= limit ? [1, 3] : [1]
  const ticks = []
  for (let power = Math.floor(Math.log10(low)); power <= Math.ceil(Math.log10(high)); power++) {
    for (const step of steps) {
      const tick = step * 10 ** power
      if (low <= tick && tick <= high) ticks.push(tick)
    }
  }
  return ticks.length >= 2 ? ticks : [low, Math.sqrt(low * high), high]
}

export function valueAxis(values, mode, limit, includeZero = false) {
  const magnitude = values.filter(Boolean).map(Math.abs)
  if (!magnitude.length) return { ...numeric, domain: [0, 1], ticks: [0] }
  const smallest = Math.min(...magnitude)
  const largest = Math.max(...magnitude)
  if (mode === 'linear' || (mode === 'auto' && largest < smallest * 6)) return numeric
  if (!includeZero && Math.min(...values) > 0) {
    const domain = [smallest / 1.16, largest * 1.16]
    return { ...numeric, type: 'log', zero: false, domain, ticks: logTicks(domain, limit) }
  }
  // Bound the number of decades so signed tick labels fit on narrow screens.
  const constant = 10 ** Math.floor(Math.log10(Math.max(smallest, largest / 1000)))
  const min = Math.min(0, ...values)
  const max = Math.max(0, ...values)
  const ticks = [0]
  for (let n = constant * (largest < constant * 5 ? 1 : 5); n <= largest; n *= 10) {
    if (-n >= min) ticks.unshift(-n)
    if (n <= max) ticks.push(n)
  }
  return { ...numeric, type: 'symlog', constant, domain: [min, max], ticks }
}

export function drawGallery({ gallery, view, points, chosen, workloads, workload, unit, color, format, errorLabel, inputLabel, mode }) {
  const { fields, errors, key } = workload
  const metric = (p, w) => p.results[w.key][unit].median
  const title = p => `${p.name} ${p.label}`
  const byName = { domain: chosen.map(p => p.name), label: null, tickSize: 0, tickPadding: 10 }
  const shown = view.value
  const init = view.options.length === 1
  gallery.replaceChildren()
  gallery.classList.toggle('expanded', shown !== 'all')
  let number = 0

  function graph(name, caption, options, direction = 'Lower is better') {
    const id = String(++number)
    if (init) view.add(new Option(name, id))
    if (shown !== 'all' && shown !== id) return
    const panel = document.createElement('figure')
    const heading = document.createElement('h3')
    const note = document.createElement('figcaption')
    heading.textContent = name
    const x = scaleLabel[options.x?.type]
    const y = scaleLabel[options.y?.type]
    const scale = x && y && x !== y ? `${x} (x) · ${y} (y)` : x || y
    note.textContent = [caption, direction, scale].filter(Boolean).join(' · ')
    const expand = document.createElement('button')
    expand.textContent = shown === 'all' ? '↗' : '↙'
    expand.title = shown === 'all' ? `Expand ${name}` : 'Show all charts'
    expand.ariaLabel = expand.title
    expand.onclick = () => {
      view.value = shown === 'all' ? id : 'all'
      view.dispatchEvent(new Event('change', { bubbles: true }))
      const target = gallery.children[view.value === 'all' ? Number(id) - 1 : 0]
      target.querySelector('button').focus({ preventScroll: true })
      target.scrollIntoView({ block: 'center' })
    }
    panel.append(expand, heading, note)
    gallery.append(panel)
    panel.append(Plot.plot({
      width: note.clientWidth, height: shown === 'all' ? 230 : 350,
      marginLeft: 56, marginRight: 24, marginBottom: 36, color,
      style: { fontSize: '12px', fontFamily: 'inherit', background: 'transparent' }, ariaLabel: name, ...options,
    }))
  }

  function axis(data, field, includeZero = false) {
    return valueAxis(data.map(p => p[field]), mode, gallery.clientWidth < 500 ? 4 : 7, includeZero)
  }

  function series(data, x) {
    const ticks = [...new Set(data.map(p => p[x]))]
    return {
      x: { label: null, ticks, tickFormat: String, tickSize: 0, tickPadding: 10 },
      y: axis(data, 'value'),
      marks: [
        Plot.lineY(data, { x, y: 'value', stroke: 'name', z: 'name' }),
        Plot.dot(data, { x, y: 'value', fill: 'name', r: 4.5, stroke: 'white',
          title: p => `${title(p)} · ${p[x]} ${x}\n${format(p.value)} ${unit}` }),
      ],
    }
  }

  function bars(data, suffix) {
    const throughput = suffix === 'ops/s'
    const x = throughput && mode !== 'log' ? numeric : axis(data, 'value', !throughput)
    const describe = p => `${title(p)} · ${format(p.value)} ${suffix}`
    return {
      marginLeft: 92, x, y: byName,
      marks: [
        x.type === 'log' ? null : x.type === 'symlog'
          ? Plot.ruleY(data, { x1: 0, x2: 'value', y: 'name', stroke: 'name', strokeWidth: 2, title: describe })
          : Plot.barX(data, { x: 'value', y: 'name', fill: 'name', insetTop: 5, insetBottom: 5, title: describe }),
        x.type === 'log' ? null : Plot.ruleX([0], { strokeOpacity: 0.45 }),
        Plot.dot(data, { x: 'value', y: 'name', fill: 'name', r: x.type === 'linear' ? 3 : 5, title: describe }),
      ],
    }
  }

  const structs = workloads.filter(w => w.fields > 0)
  const valid = structs.filter(w => w.errors === 0)
  if (fields) {
    const scaling = chosen.flatMap(p => structs.filter(w => w.errors === errors)
      .map(w => ({ ...p, fields: w.fields, value: metric(p, w) })))
    graph('Schema size', `${unit} by field count · ${errorLabel(errors)} · structs only`, series(scaling, 'fields'))

    const failures = chosen.flatMap(p => workloads.filter(w => w.fields === fields)
      .map(w => ({ ...p, errors: w.errors, value: metric(p, w) })))
    graph('Error count', `${unit} by number of errors · ${fields} field${fields === 1 ? '' : 's'}`, series(failures, 'errors'))

    const firstError = chosen.flatMap(p => valid.map(w => ({
      ...p, fields: w.fields, value: metric(p, structs.find(s => s.fields === w.fields && s.errors === 1)) - metric(p, w),
    })))
    graph('First error overhead', `Change in ${unit} from zero to one error by field count`, series(firstError, 'fields'))
  }

  const tradeoffs = points.map(p => ({
    ...p, time: p.results[key]['ns/op'].median, memory: p.results[key]['B/op'].median,
  }))
  graph('Time vs memory', 'All versions', {
    x: { ...axis(tradeoffs, 'time'), label: 'ns/op', labelAnchor: 'right' },
    y: { ...axis(tradeoffs, 'memory'), label: 'B/op', labelAnchor: 'top' },
    marks: [
      Plot.dot(tradeoffs, { x: 'time', y: 'memory', stroke: 'name', r: 5, fill: 'name',
        fillOpacity: p => p.selected ? 1 : 0.15, title: p => `${title(p)}\n${format(p.time)} ns/op · ${format(p.memory)} B/op` }),
    ],
  }, 'Lower left is better')

  graph('Throughput', 'Operations per second from median time',
    bars(tradeoffs.filter(p => p.selected).map(p => ({ ...p, value: 1e9 / p.time })), 'ops/s'), 'Higher is better')

  const samples = chosen.flatMap(p => p.samples.map(value => ({ ...p, value })))
  graph('Sample spread', `Each observation in ${unit} · vertical ticks mark medians`, {
    marginLeft: 92, x: axis(samples, 'value'), y: byName,
    marks: [
      Plot.dot(samples, { x: 'value', y: 'name', fill: 'name', fillOpacity: 0.45, r: 5,
        title: p => `${title(p)} · ${format(p.value)} ${unit}` }),
      Plot.tickX(chosen, { x: 'median', y: 'name', stroke: 'name', strokeWidth: 2, inset: 6 }),
    ],
  })

  if (fields) {
    const perField = chosen.flatMap(p => valid.map(w => ({
      ...p, fields: w.fields, value: metric(p, w) / w.fields,
    })))
    const peak = Math.max(...perField.map(p => p.value)) || 1
    graph('Cost per field', `Median ${unit} divided by field count · no errors`, {
      marginLeft: 88, marginRight: 0, x: { type: 'band', label: null }, y: byName,
      color: { type: 'sqrt', range: ['#f4f6f5', '#21312d'], domain: [0, peak] },
      marks: [
        Plot.cell(perField, { x: 'fields', y: 'name', fill: 'value', inset: 1 }),
        Plot.text(perField, { x: 'fields', y: 'name', text: p => compact(p.value),
          fill: p => p.value > 0.35 * peak ? 'white' : '#101815',
          title: p => `${title(p)} · ${p.fields} fields\n${format(p.value)} ${unit} per field` }),
      ],
    })
  }

  const changes = chosen.flatMap(p => {
    const previous = points.find(other => other.library === p.library && other.back === p.back + 1)
    return previous ? [{ ...p, value: p.median - previous.median }] : []
  })
  graph('Change from previous version', `Change in ${unit} · Requires a result for the immediately preceding version`, bars(changes, unit))

  graph('Best to worst version', `All versions · Median ${unit} · Filled dots mark selected versions`, {
    marginLeft: 92, x: axis(points, 'median'), y: byName,
    marks: [
      Plot.ruleY(chosen.map(p => {
        const values = points.filter(other => other.library === p.library).map(other => other.median)
        return { ...p, low: Math.min(...values), high: Math.max(...values) }
      }), { y: 'name', x1: 'low', x2: 'high', stroke: 'name', strokeOpacity: 0.25, strokeWidth: 8 }),
      Plot.dot(points, { y: 'name', x: 'median', stroke: 'name', r: 4, fill: 'name', fillOpacity: p => p.selected ? 1 : 0,
        title: p => `${title(p)} · ${format(p.median)} ${unit}` }),
    ],
  })

  const pair = fields
    ? workloads.filter(w => w.fields === fields && (w.errors === 0 || w.errors === fields))
    : workloads.filter(w => w.scenario === workload.scenario && w.mode === workload.mode)
  const variants = !fields && pair[0].input !== 'valid'
  const outcomes = fields ? ['All valid', 'All invalid'] : pair.map(w =>
    ['collection', 'depth'].includes(w.scenario) ? w.input : ['optional', 'import'].includes(w.scenario) ? w.input + '%' : inputLabel(w))
  const extremes = chosen.flatMap(p => pair.map((w, i) => ({ ...p, outcome: outcomes[i], value: metric(p, w) })))
  const dimension = { collection: 'item count', depth: 'level count', position: 'error position', collectionMode: 'collection policy', optional: 'share filled', import: 'invalid share' }
  graph(variants ? 'Input comparison' : fields ? 'All valid vs all invalid' : 'Valid vs invalid', `${unit} by ${dimension[workload.scenario] ?? 'input'}`, {
    x: { type: 'point', domain: outcomes, label: null }, y: axis(extremes, 'value'),
    marks: [
      Plot.lineY(extremes, { x: 'outcome', y: 'value', stroke: 'name' }),
      Plot.dot(extremes, { x: 'outcome', y: 'value', fill: 'name', r: 5,
        title: p => `${title(p)} · ${p.outcome}\n${format(p.value)} ${unit}` }),
    ],
  })
}

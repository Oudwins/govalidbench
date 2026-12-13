import * as Plot from '@observablehq/plot'

export function drawGallery({ gallery, view, points, chosen, workloads, workload, unit, color, format, errorLabel }) {
  const { fields, errors, key } = workload
  const metric = (p, w) => p.results[w.key][unit].median
  const title = p => `${p.name} ${p.label}`
  const byName = { domain: chosen.map(p => p.name), label: null, tickSize: 0, tickPadding: 10 }
  const compact = new Intl.NumberFormat('en-US', { notation: 'compact', maximumSignificantDigits: 3 })
  const numeric = { label: null, grid: true, ticks: 4, tickFormat: compact.format, tickSize: 0, tickPadding: 8, zero: true }
  const shown = view.value
  const init = view.options.length === 1
  gallery.replaceChildren()
  gallery.classList.toggle('expanded', shown !== 'all')
  let number = 0

  function graph(name, caption, options) {
    const id = String(++number)
    if (init) view.add(new Option(`${id}. ${name}`, id))
    if (shown !== 'all' && shown !== id) return
    const panel = document.createElement('figure')
    const heading = document.createElement('h3')
    const note = document.createElement('figcaption')
    heading.textContent = `${id}. ${name}`
    note.textContent = caption
    panel.append(heading, note)
    gallery.append(panel)
    panel.append(Plot.plot({
      width: panel.clientWidth, height: shown === 'all' ? 220 : 340,
      marginLeft: 56, marginRight: 24, marginBottom: 36, color,
      style: { fontSize: '12px', background: 'transparent' }, ariaLabel: name, ...options,
    }))
  }

  function series(data, x) {
    const ticks = [...new Set(data.map(p => p[x]))]
    return {
      x: { label: null, ticks, tickFormat: String, tickSize: 0, tickPadding: 10 },
      y: numeric,
      marks: [
        Plot.ruleY([0], { strokeOpacity: 0.35 }),
        Plot.lineY(data, { x, y: 'value', stroke: 'name', z: 'name' }),
        Plot.dot(data, { x, y: 'value', fill: 'name', r: 4.5, stroke: 'white',
          title: p => `${title(p)} · ${p[x]} ${x}\n${format(p.value)} ${unit}` }),
      ],
    }
  }

  function bars(data, suffix) {
    const x = data.some(p => p.value !== 0) ? numeric : { ...numeric, domain: [0, 1], ticks: [0] }
    return {
      marginLeft: 92, x, y: byName,
      marks: [
        Plot.barX(data, { x: 'value', y: 'name', fill: 'name', insetTop: 5, insetBottom: 5,
          title: p => `${title(p)} · ${format(p.value)} ${suffix}` }),
        Plot.ruleX([0], { strokeOpacity: 0.45 }),
        Plot.dot(data, { x: 'value', y: 'name', fill: 'name', r: 3, title: p => `${title(p)} · ${format(p.value)} ${suffix}` }),
      ],
    }
  }

  const structs = workloads.filter(w => w.fields > 0)
  const valid = structs.filter(w => w.errors === 0)
  const scaling = chosen.flatMap(p => structs.filter(w => w.errors === errors)
    .map(w => ({ ...p, fields: w.fields, value: metric(p, w) })))
  graph('Schema size', `${unit} by field count · ${errorLabel(errors)} · structs only`, series(scaling, 'fields'))

  const failures = chosen.flatMap(p => workloads.filter(w => w.fields === fields)
    .map(w => ({ ...p, errors: w.errors, value: metric(p, w) })))
  graph('Error count', `${unit} by number of errors · ${fields ? fields + (fields === 1 ? ' field' : ' fields') : 'single string'}`, series(failures, 'errors'))

  const firstError = chosen.flatMap(p => valid.map(w => ({
    ...p, fields: w.fields, value: metric(p, structs.find(s => s.fields === w.fields && s.errors === 1)) - metric(p, w),
  })))
  graph('First error overhead', `Change in ${unit} from zero to one error by field count`, series(firstError, 'fields'))

  const tradeoffs = points.map(p => ({
    ...p, time: p.results[key]['ns/op'].median, memory: p.results[key]['B/op'].median,
  }))
  graph('Time vs memory', 'Time (ns/op) across, memory (B/op) up · all versions', {
    x: numeric, y: numeric,
    marks: [
      Plot.dot(tradeoffs, { x: 'time', y: 'memory', stroke: 'name', r: 5, fill: 'name',
        fillOpacity: p => p.selected ? 1 : 0.15, title: p => `${title(p)}\n${format(p.time)} ns/op · ${format(p.memory)} B/op` }),
    ],
  })

  graph('Throughput', 'Validations per second from median time · higher is better',
    bars(tradeoffs.filter(p => p.selected).map(p => ({ ...p, value: 1e9 / p.time })), 'ops/s'))

  const samples = chosen.flatMap(p => p.samples.map(value => ({ ...p, value })))
  graph('Sample spread', `Each observation in ${unit} · vertical ticks mark medians`, {
    marginLeft: 92, x: { ...numeric, zero: false }, y: byName,
    marks: [
      Plot.dot(samples, { x: 'value', y: 'name', fill: 'name', fillOpacity: 0.45, r: 5,
        title: p => `${title(p)} · ${format(p.value)} ${unit}` }),
      Plot.tickX(chosen, { x: 'median', y: 'name', stroke: 'name', strokeWidth: 2, inset: 6 }),
    ],
  })

  const perField = chosen.flatMap(p => valid.map(w => ({
    ...p, fields: w.fields, value: metric(p, w) / w.fields,
  })))
  const peak = Math.max(...perField.map(p => p.value)) || 1
  graph('Cost per field', `Median ${unit} divided by field count · no errors`, {
    marginLeft: 88, marginRight: 0, x: { type: 'band', label: null }, y: byName,
    color: { scheme: 'Blues', domain: [0, peak] },
    marks: [
      Plot.cell(perField, { x: 'fields', y: 'name', fill: 'value', inset: 1 }),
      Plot.text(perField, { x: 'fields', y: 'name', text: p => compact.format(p.value),
        fill: p => p.value > 0.6 * peak ? 'white' : '#142b3d',
        title: p => `${title(p)} · ${p.fields} fields\n${format(p.value)} ${unit} per field` }),
    ],
  })

  const changes = chosen.flatMap(p => {
    const previous = points.find(other => other.library === p.library && other.back === p.back + 1)
    return previous ? [{ ...p, value: p.median - previous.median }] : []
  })
  graph('Change from previous version', `Difference in ${unit} · blank if no earlier revision was measured`, bars(changes, unit))

  graph('Best to worst version', `Range of version medians in ${unit} · dots mark selected versions`, {
    marginLeft: 92, x: numeric, y: byName,
    marks: [
      Plot.ruleY(chosen.map(p => {
        const values = points.filter(other => other.library === p.library).map(other => other.median)
        return { ...p, low: Math.min(...values), high: Math.max(...values) }
      }), { y: 'name', x1: 'low', x2: 'high', stroke: 'name', strokeOpacity: 0.25, strokeWidth: 8 }),
      Plot.dot(points, { y: 'name', x: 'median', stroke: 'name', r: 4, fill: 'name', fillOpacity: p => p.selected ? 1 : 0,
        title: p => `${title(p)} · ${format(p.median)} ${unit}` }),
    ],
  })

  const extremes = chosen.flatMap(p => workloads.filter(w => w.fields === fields && (w.errors === 0 || w.errors === (fields || 1)))
    .map(w => ({ ...p, outcome: w.errors ? 'All invalid' : 'All valid', value: metric(p, w) })))
  graph('All valid vs all invalid', `${unit} when every field passes or every field fails`, {
    x: { type: 'point', domain: ['All valid', 'All invalid'], label: null }, y: numeric,
    marks: [
      Plot.lineY(extremes, { x: 'outcome', y: 'value', stroke: 'name' }),
      Plot.dot(extremes, { x: 'outcome', y: 'value', fill: 'name', r: 5,
        title: p => `${title(p)} · ${p.outcome}\n${format(p.value)} ${unit}` }),
    ],
  })
}

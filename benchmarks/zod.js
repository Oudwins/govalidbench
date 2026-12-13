import { z } from 'zod'
import pkg from 'zod/package.json' with { type: 'json' }
import inputs from './testdata/inputs.json' with { type: 'json' }
import { supports, workloads } from './suite.js'

export const zodVersion = pkg.version

const schemas = {
  string: z.string().min(3).max(10),
  slice: z.array(z.string().min(2).max(10)),
  single: z.object({ field: z.string().min(3).max(10) }),
  simple: z.object({ string: z.string().min(5).max(10), int: z.number().gte(5).lte(10) }),
  complex: z.object({
    len: z.string().length(10), min: z.string().min(1), max: z.string().max(10),
    minMax: z.string().min(1).max(10), email: z.string().email(), url: z.string().url(),
    int: z.number().gte(3).lte(10), color: z.enum(['red', 'green']),
    sub: z.object({ test: z.string().min(5).max(10) }).nullable(),
    anonymous: z.object({ a: z.string().min(5).max(10) }),
  }),
  rules: z.string().min(1).min(2).min(3).min(4).min(5).min(6).min(7).min(8).min(9).min(10),
}

export function measureZod(run) {
  const results = {}
  for (const { scenario, input, key } of workloads.filter(w => supports('zod', w))) {
    const parse = () => schemas[scenario].safeParse(inputs[input][scenario])
    if (parse().success !== (input === 'valid')) throw new Error(`Unexpected Zod result for ${key}`)
    function sample() {
      let iterations = 0
      const start = performance.now()
      let elapsed
      do {
        for (let i = 0; i < 100; i++) parse()
        iterations += 100
        elapsed = performance.now() - start
      } while (elapsed < run.durationMs)
      return { iterations, 'ns/op': elapsed * 1e6 / iterations }
    }
    sample() // Warm up before measuring.
    results[key] = Array.from({ length: run.samples }, sample)
  }
  return { library: 'zod', version: zodVersion, results }
}

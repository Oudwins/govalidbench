import { execFileSync } from 'node:child_process'
import { copyFileSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const libraries = {
  zog: ['github.com/Oudwins/zog', 'v0.17.2', 'v0.18.4', 'v0.19.2', 'v0.20.0', 'v0.21.10', 'v0.22.2', 'v0.23.0', 'v0.24.0'],
  validator: ['github.com/go-playground/validator/v10', 'v10.24.0', 'v10.26.0', 'v10.28.0', 'v10.29.0', 'v10.30.6'],
  ozzo: ['github.com/go-ozzo/ozzo-validation/v4', 'v4.3.0', 'v4.4.0', 'v4.5.0'],
  govalidator: ['github.com/asaskevich/govalidator', 'v0.0.0-20200108200545-475eaeb16496', 'v0.0.0-20230301143203-a9d515a09cc2'],
}

const count = 10
const duration = '100ms'
const measured = new Date().toISOString().slice(0, 10)
let results = `measured: ${measured}\nsamples: ${count}\nbenchtime: ${duration}\ngomaxprocs: 1\n`

for (const [library, [module, ...versions]] of Object.entries(libraries)) {
  for (const version of versions) {
    console.log(library, version)
    // Keep each dependency graph independent of the root module's local replacements.
    const cwd = mkdtempSync(join(tmpdir(), 'govalidbench-'))
    const go = (...args) => execFileSync('go', args, {
      cwd, encoding: 'utf8', env: { ...process.env, GOWORK: 'off', GOTOOLCHAIN: 'local', GOMAXPROCS: '1' },
    })
    try {
      for (const file of ['string_test.go', `${library}.go`]) {
        copyFileSync(`site/testdata/${file}`, join(cwd, file))
      }
      writeFileSync(join(cwd, 'go.mod'), `module stringcheck\n\ngo 1.26.0\n\nrequire ${module} ${version}\n`)
      const output = go('test', '-mod=mod', '-run=^$', '-bench=.', '-benchmem', `-benchtime=${duration}`, `-count=${count}`, '-cpu=1')
      const revision = JSON.parse(go('list', '-m', '-json', module))
      if (revision.Version !== version) throw new Error(`Resolved ${revision.Version} instead of ${version}`)
      results += `\nlibrary: ${library}\nmodule: ${module}\nversion: ${version}\nrevision: ${revision.Time.slice(0, 10)}\n`
      results += `go: ${go('env', 'GOVERSION').trim()}\n${output.trimEnd()}\n`
    } finally {
      rmSync(cwd, { recursive: true, force: true })
    }
  }
}
writeFileSync('site/results.txt', results.replace(/ +$/gm, ''))

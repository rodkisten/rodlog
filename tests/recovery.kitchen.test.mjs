import { spawnSync } from 'node:child_process'
import { describe, expect, it } from 'vitest'

const bin = process.env.RODLOG_BIN || 'rodlog'
function run(...args) {
  const result = spawnSync(bin, ['shell', ...args], {
    encoding: 'utf8', timeout: 30000,
  })
  if (result.error) throw result.error
  return result
}
function preview(input) {
  const result = run('recover-preview', input)
  expect(result.status, result.stderr).toBe(0)
  return JSON.parse(result.stdout)
}

describe('Kitchen Sink · multi-step recovery', () => {
  it.each([
    ['got comit', 'git commit'],
    ['gutcommit', 'git commit'],
    ['pmominsatl', 'pnpm install'],
    ['pnpninstal', 'pnpm install'],
    ['git remtoe renmae', 'git remote rename'],
    ['got comit -m "mensagem"', 'git commit -m "mensagem"'],
  ])('%s → %s', (input, expected) => {
    expect(preview(input)).toContain(expected)
    expect(preview(expected)).toEqual([])
  })
  it.each(['git status', 'got comit | cat', 'got comit > out', "'got' comit"])(
    'preserves or rejects %s', input => {
      expect(preview(input)).toEqual([])
    },
  )
  it('validates every Kitchen Sink scenario and summary', () => {
    const result = run('kitchen-sink', '--json')
    const report = JSON.parse(result.stdout)
    expect(report.total).toBeGreaterThanOrEqual(74)
    expect(report.results).toHaveLength(report.total)
    for (const row of report.results) {
      expect(row.got, row.source).toBe(row.want)
      if (row.expected) expect(row.choices, row.source).toContain(row.expected)
      expect(row.passed, row.source).toBe(true)
    }
    expect(report.failed).toBe(0)
    expect(report.passed).toBe(report.total)
    expect(result.status).toBe(0)
  }, 35000)
})

it('exports a versioned overview component', () => {
  const result = run('kitchen-sink', '--overview')
  const overview = JSON.parse(result.stdout)
  expect(overview.type).toBe('overview')
  expect(overview.schema_version).toBe(1)
  expect(overview.summary.total).toBe(overview.results.length)
  expect(overview.summary.passed + overview.summary.failed).toBe(overview.summary.total)
  expect(overview.latency.mean_ms).toBeGreaterThanOrEqual(0)
  expect(overview.status).toBe(overview.summary.failed ? 'failed' : 'passed')
  expect(result.status).toBe(overview.summary.failed ? 1 : 0)
}, 35000)

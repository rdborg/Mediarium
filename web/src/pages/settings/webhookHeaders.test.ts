// Run with: npm test
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { headerProblem, headersJson, rowsFromSaved } from './webhookHeaders.ts'

const row = (name: string, value: string, saved = false) => ({ name, value, saved })

test('saved headers come back as names with blank values', () => {
  assert.deepEqual(rowsFromSaved([{ name: 'Authorization', set: true }]), [row('Authorization', '', true)])
  assert.deepEqual(rowsFromSaved(undefined), [])
})

test('the list is sent as JSON, with empty rows left out', () => {
  assert.equal(headersJson([]), '[]')
  assert.equal(headersJson([row('', '')]), '[]')
  assert.equal(headersJson([row(' X-Api-Key ', 'abc'), row('Authorization', '', true)]), '[{"name":"X-Api-Key","value":"abc"},{"name":"Authorization","value":""}]')
})

test('header problems are found before anything is sent', () => {
  const cases: [ReturnType<typeof row>[], string | null][] = [
    [[], null],
    [[row('Authorization', 'Bearer x')], null],
    [[row('Authorization', '', true)], null],
    [[row('', 'v')], 'noName'],
    [[row('Bad Name', 'v')], 'badName'],
    [[row('Host', 'v')], 'refused'],
    [[row('content-length', 'v')], 'refused'],
    [[row('X-A', '1'), row('x-a', '2')], 'twice'],
    [[row('X-A', '')], 'noValue'],
    [[row('X-A', 'a\nb')], 'lineBreak'],
    [[row('X-A', 'a'.repeat(2049))], 'tooLong'],
    [Array.from({ length: 11 }, (_, i) => row(`X-${i}`, 'v')), 'tooMany'],
  ]
  for (const [rows, want] of cases) assert.equal(headerProblem(rows)?.code ?? null, want, JSON.stringify(rows).slice(0, 80))
})

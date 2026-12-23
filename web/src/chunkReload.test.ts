import assert from 'node:assert/strict'
import { test } from 'node:test'
import { mayReload, RELOAD_GAP_MS } from './chunkReload.ts'

test('the first reload is allowed', () => {
  assert.equal(mayReload(null, 1000), true)
  assert.equal(mayReload(Number.NaN, 1000), true)
})

test('a second reload right after the first is not allowed', () => {
  assert.equal(mayReload(1000, 1000 + 5000), false)
  assert.equal(mayReload(1000, 1000 + RELOAD_GAP_MS), false)
})

test('a reload a while later is allowed again', () => {
  assert.equal(mayReload(1000, 1000 + RELOAD_GAP_MS + 1), true)
})

test('a time in the future (the clock moved back) is allowed', () => {
  assert.equal(mayReload(9000, 1000), true)
})

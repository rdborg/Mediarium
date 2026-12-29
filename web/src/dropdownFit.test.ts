import assert from 'node:assert/strict'
import { test } from 'node:test'
import { listShift } from './dropdownFit.ts'

test('a list that fits stays where it is', () => {
  assert.equal(listShift(20, 300, 375), 0)
  assert.equal(listShift(20, 367, 375), 0)
})

test('a list that sticks out moves left by what sticks out', () => {
  assert.equal(listShift(200, 500, 375), 133)
})

test('a very wide list stops at the left edge', () => {
  assert.equal(listShift(60, 700, 375), 52)
  assert.equal(listShift(4, 700, 375), 0)
})

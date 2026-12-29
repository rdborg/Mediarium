import assert from 'node:assert/strict'
import { test } from 'node:test'
import { addedByOptions, addedByUseful, matchesAddedBy, NOBODY } from './libraryAddedBy.ts'

const sam = { id: 1, name: 'Sam' }
const anna = { id: 2, name: 'Anna' }
const items = [{ addedBy: sam }, { addedBy: anna }, { addedBy: sam }, {}]

test('people are listed by name with their counts, and titles with no person apart', () => {
  assert.deepEqual(addedByOptions(items), { people: [{ ...anna, count: 1 }, { ...sam, count: 2 }], nobody: 1 })
})

test('two people with the same name stay apart', () => {
  assert.deepEqual(addedByOptions([{ addedBy: { id: 9, name: 'Sam' } }, { addedBy: sam }]).people.map((p) => p.id), [1, 9])
})

test('the filter is only useful with a choice to make', () => {
  assert.equal(addedByUseful(addedByOptions([])), false)
  assert.equal(addedByUseful(addedByOptions([{}, {}])), false)
  assert.equal(addedByUseful(addedByOptions([{ addedBy: sam }])), false)
  assert.equal(addedByUseful(addedByOptions([{ addedBy: sam }, {}])), true)
  assert.equal(addedByUseful(addedByOptions([{ addedBy: sam }, { addedBy: anna }])), true)
})

test('the filter matches the person, nobody, or everything', () => {
  assert.deepEqual(items.map((i) => matchesAddedBy(i, '1')), [true, false, true, false])
  assert.deepEqual(items.map((i) => matchesAddedBy(i, NOBODY)), [false, false, false, true])
  assert.deepEqual(items.map((i) => matchesAddedBy(i, '')), [true, true, true, true])
  assert.deepEqual(items.map((i) => matchesAddedBy(i, '99')), [false, false, false, false])
})

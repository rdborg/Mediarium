// Run with: npm test (uses node's built-in test runner, no extra packages).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { resolveWizardStep } from './wizardStep.ts'

test('a saved step is used when it is in range', () => {
  const cases: [string | null, number, number][] = [
    [null, 1, 9],
    ['', 1, 9],
    ['abc', 1, 9],
    ['3.5', 1, 9],
    ['-2', 1, 9],
    ['0', 1, 9],
    ['10', 1, 9],
    ['99999999999999999999', 1, 9],
    ['1', 1, 9],
    ['4', 1, 9],
    [' 7 ', 1, 9],
    ['9', 1, 9],
  ]
  const want = [1, 1, 1, 1, 1, 1, 1, 1, 1, 4, 7, 9]
  cases.forEach(([stored, first, last], i) => assert.equal(resolveWizardStep(stored, first, last), want[i], String(stored)))
})

test('before the account exists the wizard opens on the first step', () => {
  assert.equal(resolveWizardStep('5', 0, 9), 5)
  assert.equal(resolveWizardStep(null, 0, 9), 0)
})

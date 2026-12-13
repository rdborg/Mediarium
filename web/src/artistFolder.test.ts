import assert from 'node:assert/strict'
import { test } from 'node:test'
import { folderNameError, folderPreview } from './artistFolder.ts'

test('folderNameError', () => {
  const cases: [string, 'separator' | 'dots' | null][] = [
    ['', null],
    ['   ', null],
    ['Ankor (Death Metal)', null],
    ['Ankor/USA', 'separator'],
    ['Ankor\\USA', 'separator'],
    ['.', 'dots'],
    ['..', 'dots'],
    [' ... ', null],
  ]
  for (const [input, want] of cases) assert.equal(folderNameError(input), want, JSON.stringify(input))
})

test('folderPreview', () => {
  const cases: [string, string, string, string][] = [
    ['/music/Ankor', 'Ankor (Death Metal)', 'Ankor', '/music/Ankor (Death Metal)'],
    ['/music/Ankor', '', 'Ankor', '/music/Ankor'],
    ['/music/Ankor', '  ', 'Ankor', '/music/Ankor'],
    ['D:\\Music\\Ankor', 'Ankor (USA)', 'Ankor', 'D:\\Music\\Ankor (USA)'],
    ['', 'x', 'Ankor', ''],
  ]
  for (const [path, typed, name, want] of cases) assert.equal(folderPreview(path, typed, name), want)
})

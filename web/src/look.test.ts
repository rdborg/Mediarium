import test from 'node:test'
import assert from 'node:assert/strict'
import { themeColor } from './look.ts'

test('themeColor is black only for the dark look with pure black on', () => {
  assert.equal(themeColor('dark', true), '#000000')
  assert.equal(themeColor(undefined, true), '#000000')
  assert.equal(themeColor('dark', false), '#0b0d18')
  assert.equal(themeColor('light', true), '#0b0d18')
  assert.equal(themeColor('light', false), '#0b0d18')
})

test('the Simple look is off until it is switched on, and is kept in the browser', async () => {
  const store = new Map<string, string>()
  Object.assign(globalThis, {
    localStorage: { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v), removeItem: (k: string) => void store.delete(k) },
  })
  const dataset: Record<string, string> = {}
  Object.assign(globalThis, { document: { documentElement: { dataset }, querySelector: () => null } })
  const { savedSimple, setSimple } = await import('./look.ts')
  assert.equal(savedSimple(), false)
  setSimple(true)
  assert.equal(savedSimple(), true)
  assert.equal(dataset.look, 'simple')
  setSimple(false)
  assert.equal(savedSimple(), false)
  assert.equal(dataset.look, undefined)
})

test('the look for new browsers counts until one is picked here', async () => {
  const store = new Map<string, string>()
  Object.assign(globalThis, {
    localStorage: { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v), removeItem: (k: string) => void store.delete(k) },
    document: {
      documentElement: { dataset: {} },
      querySelector: (q: string) => (q.includes('mediarium-look') ? { getAttribute: () => 'light simple' } : null),
    },
  })
  const { savedSimple, savedTheme, setSimple, setTheme } = await import('./look.ts')
  assert.equal(savedTheme(), 'light')
  assert.equal(savedSimple(), true)
  setTheme('dark')
  setSimple(false)
  assert.equal(savedTheme(), 'dark')
  assert.equal(savedSimple(), false)
})

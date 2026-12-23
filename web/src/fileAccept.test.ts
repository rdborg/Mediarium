// Run with: npm test (uses node's built-in test runner, no extra packages).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { isIOS, nzbTorrentAccept } from './fileAccept.ts'

const iphone = { userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)', platform: 'iPhone', maxTouchPoints: 5 }
const ipad = { userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)', platform: 'MacIntel', maxTouchPoints: 5 }
const mac = { userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)', platform: 'MacIntel', maxTouchPoints: 0 }
const windows = { userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64)', platform: 'Win32', maxTouchPoints: 0 }

test('iPhone and iPad get no file filter', () => {
  assert.equal(isIOS(iphone), true)
  assert.equal(isIOS(ipad), true)
  assert.equal(nzbTorrentAccept(iphone), undefined)
  assert.equal(nzbTorrentAccept(ipad), undefined)
})

test('other devices keep the file filter', () => {
  assert.equal(isIOS(mac), false)
  assert.ok(nzbTorrentAccept(mac)?.includes('.torrent'))
  assert.ok(nzbTorrentAccept(windows)?.includes('.nzb'))
})

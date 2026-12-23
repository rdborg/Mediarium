import assert from 'node:assert/strict'
import { test } from 'node:test'
import { addressForTry, backoffMs, failed, MAX_REVIVALS, MAX_TRIES, mayRestart, GIVE_UP_PAUSE_MS, needsRevival, plainJpeg, START, woke, type Seen } from './imageRetry.ts'

test('a picture gets MAX_TRIES tries, then gives up', () => {
  let s = START
  for (let i = 1; i < MAX_TRIES; i++) {
    s = failed(s)
    assert.equal(s.tries, i)
    assert.equal(s.gaveUp, false)
  }
  s = failed(s)
  assert.equal(s.gaveUp, true)
})

test('every failure makes a new element so a new request is made', () => {
  const a = failed(START)
  const b = failed(a)
  assert.notEqual(a.gen, START.gen)
  assert.notEqual(a.gen, b.gen)
})

test('waking a waiting picture skips to the plain JPEG and never gives up', () => {
  const s = woke(START)
  assert.equal(s.tries, 1)
  assert.equal(s.gaveUp, false)
  assert.notEqual(s.gen, START.gen)
  const late = woke({ tries: MAX_TRIES - 1, gen: 5, gaveUp: false })
  assert.equal(late.tries, MAX_TRIES - 1)
  assert.equal(late.gaveUp, false)
  assert.equal(late.gen, 6)
})

test('waking a picture that gave up starts it again from the first try', () => {
  const s = woke({ tries: MAX_TRIES, gen: 4, gaveUp: true })
  assert.deepEqual(s, { tries: 0, gen: 5, gaveUp: false })
})

test('the first retry is at once, later ones wait longer up to a limit', () => {
  assert.equal(backoffMs(0), 0)
  assert.equal(backoffMs(1), 0)
  assert.equal(backoffMs(2), 1500)
  assert.equal(backoffMs(3), 3000)
  assert.equal(backoffMs(20), 6000)
})

test('the plain JPEG address is only for pictures of this server and is not made twice', () => {
  assert.equal(plainJpeg('/api/img/tmdb/w342/a.jpg'), '/api/img/tmdb/w342/a.jpg?f=jpg')
  assert.equal(plainJpeg('/mediarium/api/img/tmdb/w342/a.jpg?x=1'), '/mediarium/api/img/tmdb/w342/a.jpg?x=1&f=jpg')
  assert.equal(plainJpeg('/api/img/tmdb/w342/a.jpg?f=jpg'), '/api/img/tmdb/w342/a.jpg?f=jpg')
  assert.equal(plainJpeg('https://image.tmdb.org/t/p/w342/a.jpg'), 'https://image.tmdb.org/t/p/w342/a.jpg')
})

test('the first try uses the address as it is, later tries the plain JPEG without any random part', () => {
  const u = '/api/img/tmdb/w342/a.jpg'
  assert.equal(addressForTry(u, 0), u)
  assert.equal(addressForTry(u, 1), u + '?f=jpg')
  assert.equal(addressForTry(u, 2), addressForTry(u, 1))
})

const seen = (o: Partial<Seen> = {}): Seen => ({ hasSrc: true, managed: false, complete: false, naturalWidth: 0, near: true, revived: 0, ...o })

test('the page-wide check starts hanging and broken pictures near the screen', () => {
  assert.equal(needsRevival(seen()), true) // hanging
  assert.equal(needsRevival(seen({ complete: true, naturalWidth: 0 })), true) // broken
})

test('the page-wide check leaves alone shown, far, managed, empty and used-up pictures', () => {
  assert.equal(needsRevival(seen({ complete: true, naturalWidth: 300 })), false)
  assert.equal(needsRevival(seen({ near: false })), false)
  assert.equal(needsRevival(seen({ managed: true })), false)
  assert.equal(needsRevival(seen({ hasSrc: false })), false)
  assert.equal(needsRevival(seen({ revived: MAX_REVIVALS })), false)
})

test('a picture that gave up starts again only after a pause', () => {
  assert.equal(mayRestart(1000, 1000 + 5000), false)
  assert.equal(mayRestart(1000, 1000 + GIVE_UP_PAUSE_MS), true)
  assert.equal(mayRestart(9000, 1000), true)
})

// A picture can hang without ever failing: a phone that wakes an installed app from the background often
// drops the connections it had open, and the picture then neither loads nor fires an error. This file holds
// the plain rules for dealing with that (the hook in components/useImageRetry.ts and the page-wide check in
// imageRevive.ts use them), so they can be tested without a browser.

/** How long a picture near the screen may take before it is tried again, in milliseconds. */
export const WATCHDOG_MS = 9000
/** How many tries a picture gets in all: the usual one, then two as a plain JPEG. */
export const MAX_TRIES = 3

export interface RetryState {
  /** How many tries have failed or stalled so far. */
  tries: number
  /** Changes for every new request, so the page makes a fresh picture element. */
  gen: number
  /** All tries are used: the placeholder shows until the app is woken or the page is reloaded. */
  gaveUp: boolean
}

export const START: RetryState = { tries: 0, gen: 0, gaveUp: false }

/** The state after a try failed (an error) or stalled (the watchdog ran out). */
export function failed(s: RetryState): RetryState {
  const tries = s.tries + 1
  return { tries, gen: s.gen + 1, gaveUp: tries >= MAX_TRIES }
}

/**
 * The state after the app woke up (it came back to the front, the page was restored, the network came back)
 * while the picture was not shown. A picture that gave up starts again from the first try. One that is still
 * waiting skips to the plain JPEG, because the connection that carried the first try may be dead.
 */
export function woke(s: RetryState): RetryState {
  if (s.gaveUp) return { tries: 0, gen: s.gen + 1, gaveUp: false }
  return { tries: Math.min(Math.max(s.tries, 1), MAX_TRIES - 1), gen: s.gen + 1, gaveUp: false }
}

/** A picture that gave up is started again by a wake only when it gave up at least this long ago, in milliseconds. */
export const GIVE_UP_PAUSE_MS = 30_000

/** True when a picture that gave up at `gaveUpAt` (a time in ms) may start again at `now`. */
export function mayRestart(gaveUpAt: number, now: number): boolean {
  return now - gaveUpAt >= GIVE_UP_PAUSE_MS || now < gaveUpAt
}

/** How long to wait before the next try, in milliseconds: the first retry is at once, later ones back off. */
export function backoffMs(tries: number): number {
  if (tries <= 1) return 0
  return Math.min(1500 * 2 ** (tries - 2), 6000)
}

/** The same picture from this server as a plain JPEG (an old phone may not read AVIF). Other addresses stay. */
export function plainJpeg(url: string): string {
  if (!url.includes('/api/img/') || /[?&]f=jpg(&|$)/.test(url)) return url
  return url + (url.includes('?') ? '&' : '?') + 'f=jpg'
}

/** The address for a try: the usual one first, then the plain JPEG. No random part, so the caches still work. */
export function addressForTry(url: string, tries: number): string {
  return tries === 0 ? url : plainJpeg(url)
}

/** What the page-wide check needs to know about one picture. */
export interface Seen {
  hasSrc: boolean
  managed: boolean
  complete: boolean
  naturalWidth: number
  /** The picture is on the screen or close to it. */
  near: boolean
  /** How many times the page-wide check already started it again. */
  revived: number
}

/** Pictures at most this many times are started again by the page-wide check. */
export const MAX_REVIVALS = 3

/** True for a picture that has not shown (hanging or broken), is near the screen and has tries left. */
export function needsRevival(i: Seen): boolean {
  if (!i.hasSrc || i.managed || !i.near || i.revived >= MAX_REVIVALS) return false
  return !i.complete || i.naturalWidth === 0
}

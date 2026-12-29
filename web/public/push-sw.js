// Mediarium's service worker. It shows the notifications the server sends and
// opens the right page when one is tapped, and when the server can't be
// reached it answers a page that was asked for with a short "can't be reached"
// page (offline.html) instead of the browser's own error. It also keeps the
// built scripts and styles (the files under /assets/, whose names change with
// their content) so the app opens fast. It also keeps the finished pictures
// the server sends from /api/img/ (posters, backdrops: the server marks them
// immutable), because a phone empties its own picture cache often. It never
// keeps a page or any other API answer: those come from the server each
// time, so the app never shows stale data. Each build writes its own id and file list below (see
// vite.config.ts), which changes this file and so makes browsers pick up the
// new version.

// When Mediarium is served under a sub-path (URL_BASE, like /mediarium) this
// file is too, and the worker's scope is that path. Addresses of the app's own
// files and pages start with it.
const base = new URL(self.registration.scope).pathname.replace(/\/+$/, '')

const BUILD = 'dev'
const PRECACHE = []
const OFFLINE_CACHE = 'mediarium-offline-v1'
const ASSET_CACHE = 'mediarium-assets-' + BUILD
const ASSET_PREFIX = base + '/assets/'
const OFFLINE_PAGE = base + '/offline.html'
const IMG_CACHE = 'mediarium-img-v1'
const IMG_PREFIX = base + '/api/img/'
const IMG_MAX = 500 // pictures kept; the oldest go first
const IMG_TIDY_EVERY = 40 // pictures saved between clean-ups: listing the cache is slow on a phone
const IMG_WAIT_MS = 400 // how long the phone's storage may take before the picture is fetched instead
let imgSaved = 0
const OFFLINE_FILES = [OFFLINE_PAGE, base + '/offline.js']

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(OFFLINE_CACHE)
      .then((cache) => cache.addAll(OFFLINE_FILES.map((f) => new Request(f, { cache: 'reload' }))))
      .catch(() => undefined) // without the page the browser's own error shows
      .then(() => keepAssets())
      .then(() => self.skipWaiting()),
  )
})
self.addEventListener('activate', (event) =>
  event.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter((n) => (n.startsWith('mediarium-offline-') && n !== OFFLINE_CACHE) || (n.startsWith('mediarium-assets-') && n !== ASSET_CACHE))
            .map((n) => caches.delete(n)),
        ),
      )
      .catch(() => undefined)
      .then(() => self.clients.claim()),
  ),
)

// Saves the scripts and styles the page starts with. One that can't be
// fetched is skipped (it is saved when first used instead).
async function keepAssets() {
  try {
    const cache = await caches.open(ASSET_CACHE)
    await Promise.all(PRECACHE.map((f) => cache.add(base + '/' + f).catch(() => undefined)))
  } catch {
    // saved when first used
  }
}

// A built file: from the saved copy if there is one, else from the network,
// saving it for next time. The names carry a hash of the content, so a saved
// copy is never out of date.
async function asset(req) {
  const cache = await caches.open(ASSET_CACHE)
  const hit = await cache.match(req)
  if (hit) return hit
  const res = await fetch(req)
  if (res.ok && res.type === 'basic') await cache.put(req, res.clone())
  return res
}

// A picture from /api/img/: from the saved copy if there is one, else from the
// network. Only a finished picture is saved (the server marks it immutable;
// the quick JPEG it sends while the AVIF is still being made is not), and only
// when it was answered fine. The cache matches on the Accept header as the
// server's Vary says, so a JPEG is never given to a page that asked for AVIF.
async function picture(event) {
  const req = event.request
  const saved = caches
    .open(IMG_CACHE)
    .then((c) => c.match(req))
    .catch(() => undefined)
  const hit = await Promise.race([saved, new Promise((done) => setTimeout(done, IMG_WAIT_MS))])
  if (hit) return hit
  const res = await fetch(req)
  if (res.status === 200 && res.type === 'basic' && /\bimmutable\b/.test(res.headers.get('Cache-Control') || '')) {
    const copy = res.clone()
    event.waitUntil(
      caches
        .open(IMG_CACHE)
        .then((cache) => cache.put(req, copy).then(() => (imgSaved++ % IMG_TIDY_EVERY === 0 ? tidyPictures(cache) : undefined)))
        .catch(() => undefined),
    )
  }
  return res
}

// Removes the oldest pictures above the limit.
async function tidyPictures(cache) {
  const keys = await cache.keys()
  await Promise.all(keys.slice(0, Math.max(0, keys.length - IMG_MAX)).map((k) => cache.delete(k)))
}

// Makes sure the page for a missing server is saved. It is saved when the
// worker installs; this tries again after a page loaded fine, in case that
// first try failed (a slow start, a flaky connection).
async function keepOfflineFiles() {
  try {
    const cache = await caches.open(OFFLINE_CACHE)
    for (const f of OFFLINE_FILES) {
      if (!(await cache.match(f))) await cache.add(new Request(f, { cache: 'reload' }))
    }
  } catch {
    // tried again after the next page
  }
}

// The saved "can't be reached" page, with its script's address made absolute:
// it is shown at whatever address was asked for, so a relative one would not do.
async function offlinePage() {
  const hit = await caches.match(OFFLINE_PAGE)
  if (!hit) return Response.error()
  const html = (await hit.text()).replace('src="offline.js"', 'src="' + base + '/offline.js"')
  return new Response(html, { status: 200, headers: { 'Content-Type': 'text/html; charset=utf-8' } })
}

// A page the person asked for (a navigation), and the offline page's own
// script, are answered from the network, and from the saved copy only when the
// network failed. Everything else goes straight to the network, as if there
// were no worker.
self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.mode === 'navigate') {
    event.respondWith(
      fetch(req).then((res) => {
        event.waitUntil(keepOfflineFiles())
        return res
      }, offlinePage),
    )
  } else if (new URL(req.url).pathname === base + '/offline.js') {
    event.respondWith(fetch(req).catch(async () => (await caches.match(base + '/offline.js')) || Response.error()))
  } else if (req.method === 'GET' && new URL(req.url).origin === self.location.origin && new URL(req.url).pathname.startsWith(ASSET_PREFIX)) {
    event.respondWith(asset(req))
  } else if (req.method === 'GET' && !req.headers.has('range') && new URL(req.url).origin === self.location.origin && new URL(req.url).pathname.startsWith(IMG_PREFIX) && new URL(req.url).searchParams.get('f') !== 'jpg') {
    // (?f=jpg is a second try after a picture hung: it goes past the worker, straight to the server.)
    event.respondWith(picture(event))
  }
})

self.addEventListener('push', (event) => {
  let data = {}
  try {
    data = event.data ? event.data.json() : {}
  } catch {
    data = { body: event.data ? event.data.text() : '' }
  }
  const title = data.title || 'Mediarium'
  event.waitUntil(
    self.registration.showNotification(title, {
      body: data.body || '',
      icon: base + '/icon-192.png',
      badge: base + '/favicon-48.png',
      tag: data.tag || undefined,
      data: { url: data.url || base + '/' },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const path = (event.notification.data && event.notification.data.url) || base + '/'
  const target = new URL(path, self.location.origin).href
  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((list) => {
      for (const client of list) {
        if (client.url.startsWith(self.location.origin) && 'focus' in client) {
          if ('navigate' in client) client.navigate(target)
          return client.focus()
        }
      }
      return self.clients.openWindow(target)
    }),
  )
})

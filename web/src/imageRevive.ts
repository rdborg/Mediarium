import { mayRestart, needsRevival } from './imageRetry.ts'

// When the app comes back to the front (or the network comes back), pictures that hung or broke while it was
// away are started again. Pictures that look after themselves (PosterCard, data-managed) are left alone; this
// covers every other picture in the app.

const revived = new WeakMap<HTMLImageElement, number>()
const revivedAt = new WeakMap<HTMLImageElement, number>() // when it was last started again
const MAX_PER_WAKE = 24

function near(img: HTMLImageElement): boolean {
  const r = img.getBoundingClientRect()
  if (r.width === 0 && r.height === 0) return false
  const h = window.innerHeight || 800
  return r.bottom > -h * 0.5 && r.top < h * 1.5
}

export function reviveImages(): number {
  let n = 0
  for (const img of Array.from(document.images)) {
    if (n >= MAX_PER_WAKE) break
    const src = img.getAttribute('src')
    const count = revived.get(img) ?? 0
    if (!mayRestart(revivedAt.get(img) ?? 0, Date.now())) continue // a broken one is not started again at every wake
    if (!needsRevival({ hasSrc: !!src, managed: img.dataset.managed === '1', complete: img.complete, naturalWidth: img.naturalWidth, near: near(img), revived: count })) continue
    revived.set(img, count + 1)
    revivedAt.set(img, Date.now())
    delete img.dataset.broken
    img.src = src! // setting the address again makes the browser ask for it again
    n++
  }
  return n
}

export function startImageRevival(): void {
  let timer = 0
  const soon = () => {
    window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      if (document.visibilityState !== 'hidden') reviveImages()
    }, 400)
  }
  document.addEventListener('visibilitychange', () => document.visibilityState === 'visible' && soon())
  window.addEventListener('pageshow', soon)
  window.addEventListener('online', soon)
}

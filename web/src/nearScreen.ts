import { useEffect, useState, type RefObject } from 'react'

// The page scrolls inside its own box (.content), not in the window. An IntersectionObserver without a root only
// counts what that box already shows, so its margin does nothing there. Everything that wants to start a bit
// before it scrolls into view has to watch from the box that scrolls.

/** The nearest ancestor that scrolls up and down, or null for the window. */
export function scrollParent(el: Element | null): HTMLElement | null {
  for (let p = el?.parentElement; p; p = p.parentElement) {
    const oy = getComputedStyle(p).overflowY
    if (oy === 'auto' || oy === 'scroll' || oy === 'overlay') return p
  }
  return null
}

/** How far outside the screen a poster starts to load, in pixels: about two phone screens. */
export const POSTER_MARGIN = 1400

type Watch = { io: IntersectionObserver; calls: Map<Element, () => void> }
const watches = new Map<HTMLElement | null, Watch>()

// Calls `near` once, when el is on the screen or within the margin. A page has hundreds of posters, so they share
// one observer per scrolling box. Returns the way to stop.
function watchOnce(el: Element, near: () => void): () => void {
  const root = scrollParent(el)
  let w = watches.get(root)
  if (!w) {
    const calls = new Map<Element, () => void>()
    const io = new IntersectionObserver(
      (entries) => {
        for (const e of entries) {
          if (!e.isIntersecting) continue
          const call = calls.get(e.target)
          stop(root, e.target)
          call?.()
        }
      },
      { root, rootMargin: `${POSTER_MARGIN}px 0px` },
    )
    w = { io, calls }
    watches.set(root, w)
  }
  w.calls.set(el, near)
  w.io.observe(el)
  return () => stop(root, el)
}

function stop(root: HTMLElement | null, el: Element) {
  const w = watches.get(root)
  if (!w || !w.calls.delete(el)) return
  w.io.unobserve(el)
  if (w.calls.size === 0) {
    w.io.disconnect()
    watches.delete(root)
  }
}

/** True once the element is on the screen or close to it, and it stays true. */
export function useNearScreen(ref: RefObject<Element | null>): boolean {
  const [near, setNear] = useState(() => typeof IntersectionObserver === 'undefined')
  useEffect(() => {
    if (near) return
    if (!ref.current) return setNear(true)
    return watchOnce(ref.current, () => setNear(true))
  }, [near, ref])
  return near
}

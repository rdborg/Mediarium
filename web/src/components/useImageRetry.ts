import { useCallback, useEffect, useRef, useState } from 'react'
import { scrollParent } from '../nearScreen'
import { backoffMs, failed, mayRestart, START, WATCHDOG_MS, woke, type RetryState } from '../imageRetry'

// Keeps a picture honest on a phone. It tries again when the picture fails, and also when it hangs: a
// watchdog runs while the picture is near the screen, and the app waking up (back to the front, page
// restored, network back) starts a stuck picture again. Tries are bounded; the last ones ask for a plain JPEG.
// Spread `img` on the <img> and give it `key`. `tries` is 0 for the usual address; `gaveUp` says to show the placeholder instead.
export function useImageRetry(src: string | undefined) {
  const [st, setSt] = useState<{ src?: string; s: RetryState }>({ src, s: START })
  // A new address (the poster changed) starts again from the first try.
  const s = st.src === src ? st.s : START
  const el = useRef<HTMLImageElement | null>(null)
  const near = useRef(false)
  const loaded = useRef(false)
  const timer = useRef(0) // the watchdog
  const retry = useRef(0) // the wait before the next try, which must outlive the watchdog
  const gaveUpAt = useRef(0)
  const key = `${s.gen}`

  const update = useCallback((f: (s: RetryState) => RetryState) => setSt((c) => ({ src, s: f(c.src === src ? c.s : START) })), [src])
  const stop = () => window.clearTimeout(timer.current)
  const stopAll = () => {
    stop()
    window.clearTimeout(retry.current)
  }
  const fail = useCallback(() => {
    if (loaded.current) return
    stop()
    window.clearTimeout(retry.current)
    const wait = backoffMs(s.tries + 1)
    retry.current = window.setTimeout(() => update(failed), wait)
  }, [s.tries, update])

  // One element per try: watch whether it is near the screen, and run the watchdog while it is.
  useEffect(() => {
    loaded.current = false
    near.current = false
    const img = el.current
    if (!src || s.gaveUp) return
    if (img && img.complete && img.naturalWidth > 0) {
      loaded.current = true
      return
    }
    const arm = () => {
      stop()
      if (document.visibilityState === 'hidden') return
      timer.current = window.setTimeout(() => {
        if (!loaded.current && !(el.current?.complete && el.current.naturalWidth > 0)) fail()
      }, WATCHDOG_MS)
    }
    let io: IntersectionObserver | undefined
    if (img && typeof IntersectionObserver !== 'undefined') {
      io = new IntersectionObserver(
        (entries) => {
          near.current = entries[entries.length - 1].isIntersecting
          if (near.current) arm()
          else stop()
        },
        { root: scrollParent(img), rootMargin: '300px 0px' },
      )
      io.observe(img)
    } else {
      near.current = true
      arm()
    }
    return () => {
      io?.disconnect()
      stopAll()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, src, s.gaveUp])

  // The app waking up: start a stuck picture again, and give a picture that gave up a fresh start.
  useEffect(() => {
    if (!src) return
    const wake = () => {
      if (document.visibilityState === 'hidden' || loaded.current) return
      // A picture that gave up (a real 404, say) is not started again at every wake, only once in a while.
      if (s.gaveUp) {
        if (mayRestart(gaveUpAt.current, Date.now())) update(woke)
      } else if (near.current) update(woke)
    }
    document.addEventListener('visibilitychange', wake)
    window.addEventListener('pageshow', wake)
    window.addEventListener('online', wake)
    return () => {
      document.removeEventListener('visibilitychange', wake)
      window.removeEventListener('pageshow', wake)
      window.removeEventListener('online', wake)
    }
  }, [src, s.gaveUp, update])

  useEffect(() => {
    if (s.gaveUp) gaveUpAt.current = Date.now()
  }, [s.gaveUp])

  useEffect(() => stopAll, [])

  const img = {
    ref: el,
    'data-managed': '1',
    onLoad: () => {
      loaded.current = true
      stopAll()
    },
    onError: fail,
  }
  return { img, key, tries: s.tries, gaveUp: s.gaveUp }
}

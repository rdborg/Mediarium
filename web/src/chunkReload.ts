// A tab that stays open across a server update still asks for the old file names. The server no longer has them,
// so loading a part of the app fails. Reloading once fetches the new page. The reload is only done once in a
// while, so a part that is really broken cannot make the page reload again and again.

const KEY = 'mediarium-chunk-reload'
/** A second reload within this time is not done. */
export const RELOAD_GAP_MS = 60_000

/** True when a reload is allowed: none was done lately (`last` is the time of the previous one, if any). */
export function mayReload(last: number | null, now: number): boolean {
  return last === null || !Number.isFinite(last) || now - last > RELOAD_GAP_MS || now < last
}

/** Reloads the page once when a part of the app cannot be loaded. Returns true when it reloaded. */
export function reloadOnce(reload: () => void = () => window.location.reload()): boolean {
  let last: number | null = null
  try {
    const v = sessionStorage.getItem(KEY)
    last = v === null ? null : Number(v)
  } catch {
    // blocked storage: do not reload, we could not stop a loop
    return false
  }
  const now = Date.now()
  if (!mayReload(last, now)) return false
  try {
    sessionStorage.setItem(KEY, String(now))
  } catch {
    return false
  }
  reload()
  return true
}

/** Vite sends this event when a lazy file fails to load. */
export function startChunkReload(): void {
  window.addEventListener('vite:preloadError', (e) => {
    if (reloadOnce()) e.preventDefault()
  })
}

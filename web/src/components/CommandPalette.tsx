import { lazy, Suspense, useEffect, useState } from 'react'

import LazyBoundary from './LazyBoundary'

const Palette = lazy(() => import('./CommandPaletteWindow'))

// Ctrl+K (Cmd+K on a Mac) anywhere: type a few letters of a page, a settings
// page or something to do, and Enter goes there. Anything else is searched for.
export default function CommandPalette() {
  const [open, setOpen] = useState(false)
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        setOpen((o) => !o)
      }
    }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])
  return open ? (
    <LazyBoundary>
      <Suspense fallback={null}>
        <Palette onClose={() => setOpen(false)} />
      </Suspense>
    </LazyBoundary>
  ) : null
}

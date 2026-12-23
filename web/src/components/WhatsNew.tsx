import { lazy, Suspense, useEffect, useState } from 'react'
import { SEEN_KEY } from '../whatsNewKey.ts'
import LazyBoundary from './LazyBoundary'

// The notes and the window that shows them are fetched only when this browser has not seen the current version
// yet: after an update, once. Every other start skips the code.
const WhatsNewWindow = lazy(() => import('./WhatsNewWindow'))

function seenVersion(): string | null {
  try {
    return localStorage.getItem(SEEN_KEY)
  } catch {
    return null
  }
}

// onDone runs once there is nothing (more) to show, so another window can wait
// for this one instead of opening on top of it.
export default function WhatsNew({ version, onDone }: { version: string; onDone?: () => void }) {
  const [due, setDue] = useState(false)
  useEffect(() => {
    if (!version) return
    if (seenVersion() === version) {
      onDone?.()
      return
    }
    setDue(true)
  }, [version, onDone])
  if (!due) return null
  return (
    <LazyBoundary>
      <Suspense fallback={null}>
        <WhatsNewWindow version={version} onDone={onDone} />
      </Suspense>
    </LazyBoundary>
  )
}

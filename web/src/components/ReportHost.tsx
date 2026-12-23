import { lazy, Suspense, useEffect, useState } from 'react'
import { OPEN_REPORT_EVENT, type ReportKind } from '../report'
import LazyBoundary from './LazyBoundary'

// The window's code is fetched when it is first opened.
const ReportDialog = lazy(() => import('./ReportDialog'))

// Shows the report window when something asks for it (see openReport).
export default function ReportHost() {
  const [kind, setKind] = useState<ReportKind | null>(null)
  useEffect(() => {
    const open = (e: Event) => setKind((e as CustomEvent<ReportKind>).detail === 'idea' ? 'idea' : 'problem')
    window.addEventListener(OPEN_REPORT_EVENT, open)
    return () => window.removeEventListener(OPEN_REPORT_EVENT, open)
  }, [])
  return kind ? (
    <LazyBoundary>
      <Suspense fallback={null}>
        <ReportDialog initialKind={kind} onClose={() => setKind(null)} />
      </Suspense>
    </LazyBoundary>
  ) : null
}

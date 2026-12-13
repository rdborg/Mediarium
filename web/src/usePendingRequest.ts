import { useCallback, useEffect, useState } from 'react'
import { api, type TitleRequest } from './api'
import { findPendingRequest } from './pendingRequest'

// The waiting request for a title that is not in the library yet, so its page
// can say "Requested" instead of offering to ask again.
export function usePendingRequest(kind: 'movie' | 'tv', title: string | undefined, year: number | undefined, enabled: boolean) {
  const [list, setList] = useState<TitleRequest[]>([])
  const load = useCallback(() => {
    if (!enabled) return
    api
      .listRequests()
      .then((r) => setList(r.requests))
      .catch(() => undefined)
  }, [enabled])
  useEffect(load, [load])
  const request = enabled && title ? findPendingRequest(list, kind, title, year) : undefined
  return { request, reload: load }
}

import type { TitleRequest } from './api.ts'

// The waiting request to add this title, if there is one. A request carries the
// title and year as they were when it was sent, so that is what is compared
// (a request without a year matches on the title alone).
export function findPendingRequest(list: ReadonlyArray<TitleRequest>, kind: 'movie' | 'tv', title: string, year?: number): TitleRequest | undefined {
  const name = title.trim().toLowerCase()
  return list.find((r) => r.kind === kind && r.status === 'pending' && (r.action ?? 'add') === 'add' && r.title.trim().toLowerCase() === name && (!r.year || !year || r.year === year))
}

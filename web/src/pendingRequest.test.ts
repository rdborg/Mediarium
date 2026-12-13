import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { TitleRequest } from './api.ts'
import { findPendingRequest } from './pendingRequest.ts'

const req = (o: Partial<TitleRequest>): TitleRequest => ({ id: 1, kind: 'movie', title: 'Dune', year: 2021, status: 'pending', createdAt: '2026-01-01T00:00:00Z', action: 'add', ...o })

test('a waiting request is found by kind, title and year', () => {
  const cases: { name: string; list: TitleRequest[]; kind: 'movie' | 'tv'; title: string; year?: number; want: number | undefined }[] = [
    { name: 'same movie', list: [req({ id: 7 })], kind: 'movie', title: 'Dune', year: 2021, want: 7 },
    { name: 'case and spaces do not matter', list: [req({ id: 7 })], kind: 'movie', title: ' dune ', year: 2021, want: 7 },
    { name: 'another year is another film', list: [req({ id: 7 })], kind: 'movie', title: 'Dune', year: 1984, want: undefined },
    { name: 'no year on the request: the title is enough', list: [req({ id: 7, year: 0 })], kind: 'movie', title: 'Dune', year: 1984, want: 7 },
    { name: 'a show is not a movie', list: [req({ id: 7 })], kind: 'tv', title: 'Dune', year: 2021, want: undefined },
    { name: 'decided requests do not count', list: [req({ id: 7, status: 'approved' }), req({ id: 8, status: 'declined' })], kind: 'movie', title: 'Dune', year: 2021, want: undefined },
    { name: 'a removal request is not a request to add', list: [req({ id: 7, action: 'remove' })], kind: 'movie', title: 'Dune', year: 2021, want: undefined },
    { name: 'nothing waiting', list: [], kind: 'movie', title: 'Dune', year: 2021, want: undefined },
  ]
  for (const c of cases) assert.equal(findPendingRequest(c.list, c.kind, c.title, c.year)?.id, c.want, c.name)
})

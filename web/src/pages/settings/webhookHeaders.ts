// The custom headers of a webhook notification: the rows of the editor, what is
// sent to the server and the checks that run before it is. The server keeps the
// values encrypted and never sends them back, so a saved row only has a name and
// a blank value; a blank value on a saved row means "keep the saved one".

export interface HeaderRow {
  name: string
  value: string
  // True for a row that already exists on the server (its value is not shown).
  saved: boolean
}

export const MAX_HEADERS = 10
export const MAX_HEADER_VALUE = 2048

// Headers Mediarium sets itself or that belong to one connection; the server refuses them too.
const REFUSED = new Set([
  'host', 'content-length', 'transfer-encoding', 'connection', 'content-type', 'keep-alive', 'te', 'trailer', 'upgrade', 'proxy-authenticate', 'proxy-authorization',
])

// The rows to start an editor with, from the names the server lists for a saved target.
export function rowsFromSaved(headers: { name: string; set?: boolean }[] | undefined): HeaderRow[] {
  return (headers ?? []).map((h) => ({ name: h.name, value: '', saved: true }))
}

// The text for config.headers. Rows with no name and no value are left out, so
// an empty list is "[]" and removes the saved ones.
export function headersJson(rows: HeaderRow[]): string {
  return JSON.stringify(rows.filter((r) => r.name.trim() !== '' || r.value !== '').map((r) => ({ name: r.name.trim(), value: r.value })))
}

export type HeaderProblem = { code: 'tooMany' } | { code: 'noName' | 'badName' | 'refused' | 'twice' | 'noValue' | 'lineBreak' | 'tooLong'; name: string }

// The first problem in the rows, or null. A saved row may have a blank value.
export function headerProblem(rows: HeaderRow[]): HeaderProblem | null {
  const used = rows.filter((r) => r.name.trim() !== '' || r.value !== '')
  if (used.length > MAX_HEADERS) return { code: 'tooMany' }
  const seen = new Set<string>()
  for (const r of used) {
    const name = r.name.trim()
    if (name === '') return { code: 'noName', name }
    if (name.length > 100 || !/^[A-Za-z0-9!#$%&'*+\-.^_`|~]+$/.test(name)) return { code: 'badName', name }
    const low = name.toLowerCase()
    if (REFUSED.has(low)) return { code: 'refused', name }
    if (seen.has(low)) return { code: 'twice', name }
    seen.add(low)
    if (r.value === '' && !r.saved) return { code: 'noValue', name }
    if (/[\r\n\0]/.test(r.value)) return { code: 'lineBreak', name }
    if (r.value.length > MAX_HEADER_VALUE) return { code: 'tooLong', name }
  }
  return null
}

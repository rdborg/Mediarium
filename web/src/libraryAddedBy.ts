// The Library's "Added by" filter: the account that added a title.

interface Added {
  addedBy?: { id: number; name: string }
}

// NOBODY is the filter value for titles no account is recorded for: import
// lists, folder scans, and titles from before Mediarium kept this.
export const NOBODY = 'none'

// addedByOptions lists the people who added at least one of the titles, by
// name, with how many each. nobody counts the titles with no person.
export function addedByOptions(items: Added[]): { people: { id: number; name: string; count: number }[]; nobody: number } {
  const people = new Map<number, { id: number; name: string; count: number }>()
  let nobody = 0
  for (const { addedBy } of items) {
    if (!addedBy) {
      nobody++
      continue
    }
    const p = people.get(addedBy.id)
    if (p) p.count++
    else people.set(addedBy.id, { ...addedBy, count: 1 })
  }
  return { people: [...people.values()].sort((a, b) => a.name.localeCompare(b.name) || a.id - b.id), nobody }
}

// addedByUseful reports whether there is anything to choose between.
export function addedByUseful(o: ReturnType<typeof addedByOptions>): boolean {
  return o.people.length > 1 || (o.people.length === 1 && o.nobody > 0)
}

// matchesAddedBy is the filter itself; '' lets everything through.
export function matchesAddedBy(i: Added, wanted: string): boolean {
  if (!wanted) return true
  return wanted === NOBODY ? !i.addedBy : String(i.addedBy?.id) === wanted
}

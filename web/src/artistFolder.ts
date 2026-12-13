// The folder name an administrator may give a music artist (the folder under
// the music folder its albums go into). The server checks and cleans it as
// well; this gives the answer before saving.

// folderNameError returns why a typed folder name cannot be used ('separator'
// or 'dots'), or null. An empty name is fine: the folder is then named after
// the artist.
export function folderNameError(typed: string): 'separator' | 'dots' | null {
  const name = typed.trim()
  if (name === '') return null
  if (/[\\/]/.test(name)) return 'separator'
  if (name === '.' || name === '..') return 'dots'
  return null
}

// folderPreview is the folder new downloads would go to: the music folder
// part of the current path with the typed name (or the artist's name) after it.
export function folderPreview(currentPath: string, typed: string, artistName: string): string {
  const cut = Math.max(currentPath.lastIndexOf('/'), currentPath.lastIndexOf('\\'))
  if (cut < 0) return ''
  return currentPath.slice(0, cut + 1) + (typed.trim() || artistName)
}

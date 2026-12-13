import type { FileInfo } from './api.ts'
import { audioText, langList, videoText } from './fileInfo.ts'
import { formatBytes, qualityText } from './format.ts'
import { plural, t } from './i18n.ts'

// A release picked by hand for a title that already has a file would be turned
// away by the import (the title is set to leave its file alone, or the release
// is not better). So the page asks first, and when the person agrees the grab
// carries `replace: true`. These are the pieces of that question.

// A file the title has now: its name, quality and size.
export interface ReplaceFile {
  name: string
  quality?: string
  sizeBytes?: number
  // What the file holds once it has been read, the group in its release name
  // and its score in the profile; shown in the comparison when known.
  info?: FileInfo
  group?: string
  score?: number
}

// The release that was picked: its name and what the list shows of it.
export interface PickedRelease {
  title: string
  resolution?: string
  source?: string
  sizeBytes?: number
  codec?: string
  group?: string
  language?: string
  // The release's score in the title's profile (left out when it scores nothing),
  // and the server's words on why it counts as an upgrade.
  score?: number
  upgradeNote?: string
  // The reasons the search gave for not picking the release: [kind, text].
  reasons?: { kind: string; text: string }[]
}

// The file name of a path, from either kind of slash.
export function baseName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean)
  return parts.length > 0 ? parts[parts.length - 1] : path
}

interface MovieLike {
  status: string
  filePath?: string
  quality?: string
  sizeBytes?: number
  fileInfo?: FileInfo
  releaseGroup?: string
}

// The details that are only there once the file has been read, as the keys the
// comparison uses (nothing for what is not known).
function fileDetails(x: { fileInfo?: FileInfo; releaseGroup?: string }): Pick<ReplaceFile, 'info' | 'group'> {
  return { ...(x.fileInfo ? { info: x.fileInfo } : {}), ...(x.releaseGroup ? { group: x.releaseGroup } : {}) }
}

// The file a movie has, or null when it has none (nothing to replace).
export function movieFileToReplace(m: MovieLike): ReplaceFile | null {
  if (m.status !== 'downloaded' || !m.filePath) return null
  return { name: baseName(m.filePath), quality: m.quality, sizeBytes: m.sizeBytes, ...fileDetails(m) }
}

interface EpisodeLike {
  season: number
  episode: number
  status: string
  filePath?: string
  quality?: string
  sizeBytes?: number
  fileInfo?: FileInfo
  releaseGroup?: string
}

// What a release covers, as the search list knows it: the season and episodes
// its name says. No episodes with a season means a whole-season pack.
export interface Covered {
  season?: number
  episodes?: number[]
}

// The files of the episodes a picked release covers that already have one.
// A release that names no season is taken for what the search was for: one
// episode, or the whole season.
export function episodeFilesToReplace(eps: EpisodeLike[], release: Covered, target: { season: number; episode?: number } | null): ReplaceFile[] {
  const season = release.season ?? target?.season
  if (season === undefined) return []
  let wanted: number[] | null = null // null = every episode of the season
  if (release.season !== undefined && release.episodes && release.episodes.length > 0) wanted = release.episodes
  else if (release.season === undefined && target?.episode) wanted = [target.episode]
  const out: ReplaceFile[] = []
  for (const e of eps) {
    if (e.season !== season || e.status !== 'downloaded' || !e.filePath) continue
    if (wanted && !wanted.includes(e.episode)) continue
    out.push({ name: baseName(e.filePath), quality: e.quality, sizeBytes: e.sizeBytes, ...fileDetails(e) })
  }
  return out
}

// "Name.mkv (WEBDL-1080p, 4.2 GB)": a file or release with what is known of it.
export function describe(name: string, quality?: string, sizeBytes?: number): string {
  const bits = [quality, sizeBytes && sizeBytes > 0 ? formatBytes(sizeBytes) : ''].filter(Boolean)
  return bits.length > 0 ? `${name} (${bits.join(', ')})` : name
}

export function releaseQuality(r: PickedRelease): string {
  return [r.resolution, r.source].filter(Boolean).join(' ')
}

// One line of the side-by-side comparison of the file you have and the release.
export interface CompareRow {
  key: string
  label: string
  current: string
  next: string
}

const none = '—'

// The lines of the comparison: quality, size, video, resolution, audio,
// languages, score, release group and runtime. A line is left out when neither
// side knows anything for it; a side that does not know shows a dash (a release
// name says nothing about its audio tracks or runtime, for example).
export function compareRows(file: ReplaceFile, release: PickedRelease): CompareRow[] {
  const info = file.info
  const audio = info?.audio ?? []
  const main = audio.find((a) => a.default) ?? audio[0]
  const minutes = info?.duration ? Math.round(info.duration / 60) : 0
  const rows: CompareRow[] = [
    { key: 'quality', label: t('Quality'), current: file.quality ? qualityText(file.quality) : '', next: releaseQuality(release) },
    { key: 'size', label: t('Size'), current: file.sizeBytes ? formatBytes(file.sizeBytes) : '', next: release.sizeBytes ? formatBytes(release.sizeBytes) : '' },
    { key: 'video', label: t('Video'), current: info?.video ? videoText(info.video) : '', next: release.codec ?? '' },
    { key: 'resolution', label: t('Resolution'), current: info?.resolution ?? '', next: release.resolution ?? '' },
    { key: 'audio', label: t('Audio'), current: main ? audioText(main) : '', next: '' },
    { key: 'languages', label: t('Languages'), current: langList(audio.map((a) => a.lang)), next: release.language ?? '' },
    { key: 'score', label: t('Score'), current: file.score !== undefined ? String(file.score) : '', next: release.score !== undefined ? String(release.score) : '' },
    { key: 'group', label: t('Release group'), current: file.group ?? '', next: release.group ?? '' },
    { key: 'runtime', label: t('Runtime'), current: minutes > 0 ? t('{n} min', { n: String(minutes) }) : '', next: '' },
  ]
  return rows.filter((r) => r.current || r.next).map((r) => ({ ...r, current: r.current || none, next: r.next || none }))
}

// Why the release does or does not count as an upgrade, in the server's words:
// the note when it is one, otherwise what the search said against it.
export function upgradeLines(release: PickedRelease): string[] {
  if (release.upgradeNote) return [release.upgradeNote]
  return (release.reasons ?? []).filter((r) => r.kind === 'upgrade').map((r) => r.text)
}

// The words of the question. `title` heads the dialog, `lines` are its paragraphs.
export function replaceQuestion(files: ReplaceFile[], release: PickedRelease): { title: string; lines: string[] } {
  const picked = describe(release.title, releaseQuality(release), release.sizeBytes)
  if (files.length <= 1) {
    const f = files[0]
    return {
      title: t('Replace the file you have?'),
      lines: [
        t('This will replace {old} with {release}.', { old: f ? describe(f.name, f.quality, f.sizeBytes) : '', release: picked }),
        t('The old file goes to the recycle bin. If the recycle bin is off, it is deleted.'),
      ],
    }
  }
  return {
    title: t('Replace the files you have?'),
    lines: [
      plural(
        files.length,
        'This will replace the file of {n} episode that already has one with the files in {release}.',
        'This will replace the files of {n} episodes that already have one with the files in {release}.',
        { release: picked },
      ),
      t('Episodes that have no file yet are filled in as usual.'),
      t('The old files go to the recycle bin. If the recycle bin is off, they are deleted.'),
    ],
  }
}

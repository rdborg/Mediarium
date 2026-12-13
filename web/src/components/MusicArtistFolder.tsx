import { useState } from 'react'
import { api, type MusicArtist } from '../api'
import { folderNameError, folderPreview } from '../artistFolder'
import { t } from '../i18n'
import Collapsible from './Collapsible'
import { useToast } from './Toast'

// On an artist's page (administrators): the name of the artist's folder in the
// music folder. Empty means the folder is named after the artist. Saving it
// moves no file; it decides where new downloads go and which artist a folder
// of that name belongs to when the library is scanned.
export default function MusicArtistFolder({ artist, onArtist }: { artist: MusicArtist; onArtist: (a: MusicArtist) => void }) {
  const toast = useToast()
  const saved = artist.folderName ?? ''
  const [typed, setTyped] = useState(saved)
  const [saving, setSaving] = useState(false)
  const problem = folderNameError(typed)
  const changed = typed.trim() !== saved
  const preview = folderPreview(artist.folderPath ?? '', typed, artist.name)

  async function save() {
    if (problem || !changed) return
    setSaving(true)
    try {
      const next = await api.updateArtist(artist.id, { folderName: typed.trim() })
      onArtist({ ...artist, ...next, albums: artist.albums })
      setTyped(next.folderName ?? '')
      toast.success(t('Folder name saved.'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setSaving(false)
    }
  }

  return (
    <section className="music-artist-folder" aria-label={t('Folder on disk')}>
      <Collapsible id="music-artist-folder" label={t('Folder on disk')} showLabel summary={saved || undefined}>
        <div className="music-folder-body">
          <p className="music-folder-text">{t('Gives this artist a folder of its own, so two artists with the same name do not share one. Leave it empty to use the artist name.')}</p>
          <form
            className="music-folder-row"
            onSubmit={(e) => {
              e.preventDefault()
              void save()
            }}
          >
            <label htmlFor={`artist-folder-${artist.id}`} className="music-filter-label">
              {t('Folder name')}
            </label>
            <input id={`artist-folder-${artist.id}`} value={typed} placeholder={artist.name} maxLength={200} disabled={saving} aria-invalid={problem ? true : undefined} onChange={(e) => setTyped(e.target.value)} />
            <button type="submit" className="btn-sm primary" disabled={saving || !!problem || !changed}>
              {t('Save folder name')}
            </button>
          </form>
          {problem === 'separator' && <p className="music-folder-error">{t("A folder name can't contain a slash or a backslash.")}</p>}
          {problem === 'dots' && <p className="music-folder-error">{t("That isn't a usable folder name.")}</p>}
          {!problem && preview && <p className="music-folder-path">{t('New downloads go to {path}', { path: preview })}</p>}
          <p className="music-folder-text">{t('Files already in your library are not moved. A library scan matches a folder with this name to this artist.')}</p>
        </div>
      </Collapsible>
    </section>
  )
}

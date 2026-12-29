import { useEffect, useState } from 'react'
import { api, type SoulseekState } from '../api'
import Icon from './Icon'
import TipLabel from './TipLabel'
import { useToast } from './Toast'
import { plural, st, t } from '../i18n'

// The orders the sources can be tried in ('' = best quality).
const orders = ['soulseek,usenet,torrent', 'soulseek,torrent,usenet', 'usenet,soulseek,torrent', 'usenet,torrent,soulseek', 'torrent,soulseek,usenet', 'torrent,usenet,soulseek']
const waits = [30, 60, 120, 360, 720, 1440]

// Settings > Downloading > Download rules: Soulseek for music through your
// own slskd (#143). Albums' Choose a release then also lists the folders
// Soulseek users share, and a grab downloads through slskd.
export default function SoulseekCard() {
  const toast = useToast()
  const [state, setState] = useState<SoulseekState | null>(null)
  const [url, setUrl] = useState('')
  const [key, setKey] = useState('')
  const [folder, setFolder] = useState('')
  const [automatic, setAutomatic] = useState(false)
  const [order, setOrder] = useState('')
  const [wait, setWait] = useState(360)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [warning, setWarning] = useState('')

  function show(s: SoulseekState) {
    setState(s)
    setUrl(s.url)
    setFolder(s.folder)
    setAutomatic(s.automatic)
    setOrder(s.sourceOrder)
    setWait(s.queueMinutes)
  }

  useEffect(() => {
    api
      .getSoulseek()
      .then(show)
      .catch(() => undefined)
  }, [])

  async function send(body: Parameters<typeof api.putSoulseek>[0], done: (s: SoulseekState) => string) {
    setBusy(true)
    setError('')
    setWarning('')
    try {
      const s = await api.putSoulseek(body)
      show(s)
      setKey('')
      if (s.warning) {
        setWarning(s.warning)
        toast.error(st(s.warning))
      } else toast.success(done(s))
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const sourceName: Record<string, string> = { soulseek: 'Soulseek', usenet: 'Usenet', torrent: t('Torrents') }
  const orderText = (o: string) => o.split(',').map((x, i) => `${i + 1}. ${sourceName[x] ?? x}`).join('  ')
  const waitText = (m: number) => (m % 60 === 0 ? plural(m / 60, '{n} hour', '{n} hours') : plural(m, '{n} minute', '{n} minutes'))
  const linked = !!state?.url && !!state.hasKey && !!state.folder
  return (
    <fieldset className="group usenet">
      <legend>
        <Icon name="music" size={14} />{' '}
        <TipLabel text={t('For music: Choose a release on an album also lists the folders Soulseek users share, and a download goes through your own slskd. Mediarium never connects to Soulseek itself.')} learnMore="downloads#soulseek-for-music">
          {t('Soulseek through slskd (optional)')}
        </TipLabel>
      </legend>
      <div className="grid-form">
        <label>
          {t('slskd address')}
          <input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="http://192.168.1.10:5030" spellCheck={false} autoComplete="off" disabled={busy} />
        </label>
        <label>
          {state?.hasKey ? t('Replace the API key') : t('slskd API key')}
          <input value={key} onChange={(e) => setKey(e.target.value)} placeholder={state?.hasKey ? t('Leave empty to keep the saved key') : ''} spellCheck={false} autoComplete="off" disabled={busy} />
          <small className="field-hint">{t('A key with the readwrite role, from web > authentication > api_keys in slskd.yml.')}</small>
        </label>
        <label>
          {t('slskd downloads folder')}
          <input value={folder} onChange={(e) => setFolder(e.target.value)} placeholder="/data/slskd/downloads" spellCheck={false} autoComplete="off" disabled={busy} />
          <small className="field-hint">{t('The folder slskd downloads into, as Mediarium sees it. Mount the same folder into both containers.')}</small>
          {folder.trim() === '' && (url.trim() !== '' || state?.hasKey) && (
            <small className="field-hint error-text">{t('Soulseek is skipped on albums until this folder is filled in.')}</small>
          )}
        </label>
        <div>
          <label className="inline-field">
            <input type="checkbox" checked={automatic} disabled={busy} onChange={(e) => setAutomatic(e.target.checked)} />
            {t('Use Soulseek in automatic searches')}
          </label>
          <small className="field-hint">{t('When this is off, Mediarium asks Soulseek only when you press Choose a release. When it is on, it also takes a folder by itself, but only one with the whole album in a quality your profile accepts.')}</small>
        </div>
        {automatic && (
          <label>
            {t('Which source to try first')}
            <select value={order} disabled={busy} onChange={(e) => setOrder(e.target.value)}>
              <option value="">{t('Best quality, from any source')}</option>
              {orders.map((o) => (
                <option key={o} value={o}>
                  {orderText(o)}
                </option>
              ))}
            </select>
            <small className="field-hint">{t('For music only. If a source has nothing your profile accepts, or its downloads fail, Mediarium tries the next one.')}</small>
          </label>
        )}
        <label>
          {t("Longest wait in a user's queue")}
          <select value={wait} disabled={busy} onChange={(e) => setWait(Number(e.target.value))}>
            {[...new Set([...waits, wait])].sort((a, b) => a - b).map((m) => (
              <option key={m} value={m}>
                {waitText(m)}
              </option>
            ))}
          </select>
          <small className="field-hint">{t('After this wait, Mediarium gives up on the user. An automatic search then tries another one, up to three users a day for an album.')}</small>
        </label>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
          <button
            className="primary"
            disabled={busy || url.trim() === '' || (!state?.hasKey && key.trim() === '')}
            onClick={() => void send({ url: url.trim(), apiKey: key.trim(), folder: folder.trim(), automatic, sourceOrder: order, queueMinutes: wait }, (s) => t('slskd {version} connected.', { version: s.version ?? '' }))}
          >
            {busy ? t('Checking…') : t('Save')}
          </button>
          {linked && (
            <button disabled={busy} onClick={() => void send({ remove: true }, () => t('Soulseek is switched off.'))}>
              {t('Remove')}
            </button>
          )}
        </div>
        {error && <p className="error-text">{error}</p>}
        {warning && <p className="error-text">{st(warning)}</p>}
      </div>
    </fieldset>
  )
}

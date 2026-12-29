import { useEffect, useState } from 'react'
import { api, isAdmin } from '../../api'
import { useAuth } from '../../AuthContext'
import Icon from '../../components/Icon'
import { UsageStatsCard } from '../../components/UsageStats'
import PublicAddress from '../../components/PublicAddress'
import ThemeToggle from '../../components/ThemeToggle'
import Switch from '../../components/Switch'
import { useToast } from '../../components/Toast'
import FoldSettings from '../../components/FoldSettings'
import { savedBlack, savedSimple, savedTextSize, setBlack, setSimple, setTextSize, type TextSize } from '../../look'
import { PushCard, UpdatesCard } from '../../components/UpdateCards'
import RollbackCard from '../../components/RollbackCard'
import InstallCard from '../../components/InstallCard'
import { LANGUAGES, chooseLanguage, currentLanguage, locale, t, type Lang } from '../../i18n'

// The language the app itself is shown in (not the audio or subtitle language).
// It is kept per browser; choosing one reloads the page in place so every
// label comes back translated.
function LanguageCard() {
  return (
    <fieldset className="group">
      <legend>
        <Icon name="globe" size={14} /> {t('App language')}
      </legend>
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 14 }}>
        <select aria-label={t('App language')} value={currentLanguage()} onChange={(e) => chooseLanguage(e.target.value as Lang)}>
          {LANGUAGES.map((l) => (
            <option key={l.code} value={l.code}>
              {l.name}
            </option>
          ))}
        </select>
        <span style={{ color: 'var(--text-dim)', textWrap: 'balance' }}>{t('The language the menus and buttons of Mediarium are shown in. It is kept in this browser. Audio and subtitle languages are set elsewhere.')}</span>
      </div>
    </fieldset>
  )
}

// Light or dark, kept per browser.
function LookCard({ admin }: { admin: boolean }) {
  return (
    <fieldset className="group">
      <legend>
        <Icon name="sun" size={14} /> {t('Light or dark')}
      </legend>
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 14 }}>
        <ThemeToggle />
        <span style={{ color: 'var(--text-dim)', textWrap: 'balance' }}>{t('Switches Mediarium between its dark and light look. It is kept in this browser.')}</span>
      </div>
      <LookExtras />
      {admin && <NewBrowserLook />}
    </fieldset>
  )
}

// The look a browser starts with until somebody picks one in it. For administrators.
function NewBrowserLook() {
  const toast = useToast()
  const [look, setLook] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    api.getSettings().then((s) => setLook(s.defaultLook ?? '')).catch(() => undefined)
  }, [])
  if (look === null) return null
  async function save(next: string) {
    const before = look
    setLook(next)
    setBusy(true)
    try {
      await api.putSettings({ defaultLook: next })
      toast.success(t('Saved.'))
    } catch (e) {
      setLook(before)
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }
  return (
    <div style={{ marginTop: 14 }}>
      <label className="inline-field" style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: '6px 12px' }}>
        {t('Look for new browsers')}
        <select style={{ margin: 0 }} value={look} disabled={busy} onChange={(e) => void save(e.target.value)}>
          <option value="">{t('Dark')}</option>
          <option value="light">{t('Light')}</option>
          <option value="simple">{t('Dark, Simple look')}</option>
          <option value="light simple">{t('Light, Simple look')}</option>
        </select>
      </label>
      <p style={{ margin: '6px 0 0', color: 'var(--text-dim)', textWrap: 'balance' }}>{t('Everyone starts with this look, also on the sign-in page. A choice made in a browser stays as it is.').replaceAll('-', '-\u2060')}</p>
    </div>
  )
}

// The foldable and dual-screen layout (fold.ts).
function FoldCard() {
  return <FoldSettings />
}

// Pure black for OLED screens and a bigger text size (V4 B7), kept in this browser like the theme.
function LookExtras() {
  const [black, setBlackState] = useState(savedBlack)
  const [size, setSize] = useState<TextSize>(savedTextSize)
  const [simple, setSimpleState] = useState(savedSimple)
  return (
    <div className="grid-form" style={{ marginTop: 12 }}>
      <Switch
        checked={simple}
        onChange={(on) => {
          setSimple(on)
          setSimpleState(on)
        }}
        label={t('Simple look')}
        description={t('A plain look with no animations, glow, gradients or shaped cards. It works with light and dark.')}
        showState
      />
      <Switch
        checked={black}
        onChange={(on) => {
          setBlack(on)
          setBlackState(on)
        }}
        label={t('Pure black background')}
        description={t('For phones and screens with OLED panels: the dark look with a black background. It has no effect in the light look.')}
        showState
      />
      <label className="inline-field">
        {t('Text size')}
        <select
          value={size}
          onChange={(e) => {
            const v = e.target.value as TextSize
            setTextSize(v)
            setSize(v)
          }}
        >
          <option value="normal">{t('Normal')}</option>
          <option value="large">{t('Large')}</option>
          <option value="larger">{t('Larger')}</option>
        </select>
      </label>
    </div>
  )
}

// Dates and times are shown in the time zone of the browser. The server's own
// time zone (for quiet hours, overnight updates and the like) is the TZ set on the container.
function TimeZoneCard() {
  const zone = (() => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone
    } catch {
      return ''
    }
  })()
  return (
    <fieldset className="group">
      <legend>
        <Icon name="clock" size={14} /> {t('Time zone')}
      </legend>
      <p style={{ margin: 0, color: 'var(--text-dim)' }}>
        {zone ? t('Dates and times are shown in the time zone of this browser: {zone}.', { zone }) : t('Dates and times are shown in the time zone of this browser.')}{' '}
        {t('Hours you set for quiet hours, overnight updates or download times follow the time zone of the server. You set it with TZ in your compose file.')}
      </p>
    </fieldset>
  )
}

// What you accepted when you set Mediarium up.
function LegalCard() {
  const [accepted, setAccepted] = useState<string | null>(null)
  useEffect(() => {
    api.getSettings().then((s) => setAccepted(s.legalAcknowledgedAt ?? '')).catch(() => undefined)
  }, [])
  return (
    <fieldset className="group torrent">
      <legend>
        <Icon name="shield" size={14} /> {t('Legal notice')}
      </legend>
      <p style={{ marginTop: 0 }}>
        {t("Mediarium is an automation and organising tool for content you have the legal right to obtain. It doesn't host, index or supply any content. You alone are responsible for what you download and for following the laws of your country and the terms of your providers.")}
      </p>
      {accepted !== null && (
        <p style={{ margin: 0, color: 'var(--text-dim)' }}>{accepted ? t('You accepted this on {date}.', { date: new Date(accepted).toLocaleDateString(locale()) }) : t('Not yet accepted.')}</p>
      )}
    </fieldset>
  )
}

// Settings > Basics > General: what is about the app as a whole. Everyone sees the
// language and the look; the address of the server, updates and the legal
// notice are for administrators.
export default function GeneralSettings() {
  const { user } = useAuth()
  const admin = isAdmin(user)
  return (
    <div className="settings-stack">
      <LanguageCard />
      <LookCard admin={admin} />
      <FoldCard />
      <TimeZoneCard />
      <InstallCard />
      {admin && <PublicAddress />}
      {admin && <UpdatesCard />}
      {admin && <RollbackCard />}
      {admin && (
        <details className="how-details span-all">
          <summary>{t('Advanced: updates pushed through the API')}</summary>
          <PushCard />
        </details>
      )}
      {admin && <UsageStatsCard />}
      {admin && <LegalCard />}
    </div>
  )
}

import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, isAdmin, type PeopleStats, type PersonRequest, type PersonStats } from '../api'
import { useAuth } from '../AuthContext'
import Icon from '../components/Icon'
import Loading from '../components/Loading'
import { PosterFallback } from '../components/PosterCard'
import { locale, t } from '../i18n'
import '../stats.css'

// My Stats: what Mediarium knows about a person. The requests they made and
// whether each one has arrived, and how many titles they added. An
// administrator also sees everyone, and can open one person (View stats in
// All accounts). Watch history is not part of this yet.

const KIND_LABEL: Record<PersonRequest['kind'], string> = { movie: t('Movie'), tv: t('TV show'), music: t('Artist'), book: t('Book') }
const KIND_ICON: Record<PersonRequest['kind'], 'film' | 'tv' | 'music' | 'book'> = { movie: 'film', tv: 'tv', music: 'music', book: 'book' }

function day(iso: string | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString(locale(), { day: 'numeric', month: 'short', year: 'numeric' })
}

function stateLabel(s: PersonRequest['state']): string {
  switch (s) {
    case 'pending':
      return t('Waiting')
    case 'approved':
      return t('On its way')
    case 'available':
      return t('Available')
    default:
      return t('Declined')
  }
}

const stateClass = { pending: 'st-pending', approved: 'st-searching', available: 'st-mon-on', declined: 'st-failed' } as const

function Count({ label, value, tone }: { label: string; value: number; tone?: string }) {
  return (
    <div className={`card stat-card k-size${tone ? ` ${tone}` : ''}`}>
      <small>{label}</small>
      <strong>{value}</strong>
    </div>
  )
}

// One person's numbers, as cards and the list of what they asked for.
function PersonView({ s }: { s: PersonStats }) {
  const added = s.added.movies + s.added.shows + s.added.music + s.added.books
  return (
    <>
      <div className="stat-cards">
        <Count label={t('Requests')} value={s.requests.total} />
        <Count label={t('Waiting')} value={s.requests.pending} />
        <Count label={t('On its way')} value={s.requests.approved} />
        <Count label={t('Available')} value={s.requests.available} />
        <Count label={t('Declined')} value={s.requests.declined} />
      </div>

      <section className="card">
        <h2>{t('Added by this account')}</h2>
        {added === 0 ? (
          <p className="stat-note">{t('Nothing added by this account yet.')}</p>
        ) : (
          <div className="my-added">
            <span>
              <strong>{s.added.movies}</strong> {t('Movies')}
            </span>
            <span>
              <strong>{s.added.shows}</strong> {t('TV shows')}
            </span>
            <span>
              <strong>{s.added.music}</strong> {t('Artists')}
            </span>
            <span>
              <strong>{s.added.books}</strong> {t('Books')}
            </span>
          </div>
        )}
      </section>

      <section className="card">
        <h2>{t('Requests')}</h2>
        {s.recent.length === 0 ? (
          <p className="stat-note">{t('No requests yet.')}</p>
        ) : (
          <div className="request-list">
            {s.recent.map((r) => (
              <div key={r.id} className={`request-row st-${r.state}`}>
                <div className="qthumb">{r.poster ? <img src={r.poster} alt="" loading="lazy" /> : <PosterFallback />}</div>
                <div className="wmain">
                  <strong>
                    <Icon name={KIND_ICON[r.kind]} size={13} /> {r.title}
                    {r.year ? ` (${r.year})` : ''}
                    {r.fourK && <span className="fourk-tag">4K</span>}
                  </strong>
                  <small>
                    {[KIND_LABEL[r.kind], t('asked {date}', { date: day(r.requestedAt) }), r.availableAt ? t('available {date}', { date: day(r.availableAt) }) : ''].filter(Boolean).join(' · ')}
                    {r.note ? ` · ${r.note}` : ''}
                  </small>
                </div>
                <span className={`state-tag ${stateClass[r.state]}`}>{stateLabel(r.state)}</span>
              </div>
            ))}
          </div>
        )}
      </section>
    </>
  )
}

// Everyone, for administrators.
function Everyone({ all }: { all: PeopleStats }) {
  const sorted = [...all.people].sort((a, b) => b.requests.total - a.requests.total || a.name.localeCompare(b.name))
  return (
    <section className="card">
      <h2>{t('Everyone')}</h2>
      <div className="stat-cards">
        <Count label={t('Requests')} value={all.totals.total} />
        <Count label={t('Waiting')} value={all.totals.pending} />
        <Count label={t('On its way')} value={all.totals.approved} />
        <Count label={t('Available')} value={all.totals.available} />
        <Count label={t('Declined')} value={all.totals.declined} />
      </div>
      <div className="people-table" role="table" aria-label={t('Everyone')}>
        <div className="people-row people-head" role="row">
          <span role="columnheader">{t('Account')}</span>
          <span role="columnheader">{t('Requests')}</span>
          <span role="columnheader">{t('Available')}</span>
          <span role="columnheader">{t('Added')}</span>
          <span role="columnheader" />
        </div>
        {sorted.map((p) => (
          <div key={p.userId} className="people-row" role="row">
            <span role="cell" className="people-name">
              {p.name}
              {p.name !== p.username && <small> {p.username}</small>}
            </span>
            <span role="cell" data-label={t('Requests')}>
              {p.requests.total}
            </span>
            <span role="cell" data-label={t('Available')}>
              {p.requests.available}
            </span>
            <span role="cell" data-label={t('Added')}>
              {p.added.movies + p.added.shows + p.added.music + p.added.books}
            </span>
            <span role="cell">
              <Link className="btn-sm" to={`/settings/my-stats/${p.userId}`}>
                {t('View stats')}
              </Link>
            </span>
          </div>
        ))}
      </div>
    </section>
  )
}

export default function MyStats() {
  const { id } = useParams()
  return <MyStatsFor key={id ?? 'me'} id={id} />
}

function MyStatsFor({ id }: { id?: string }) {
  const admin = isAdmin(useAuth().user)
  const [mine, setMine] = useState<PersonStats | null>(null)
  const [all, setAll] = useState<PeopleStats | null>(null)
  const [error, setError] = useState('')
  const other = id ? Number(id) : 0

  useEffect(() => {
    let live = true
    const load = other > 0 ? api.personStats(other) : api.myStats()
    load.then((s) => live && setMine(s)).catch((e) => live && setError(e instanceof Error ? e.message : String(e)))
    return () => {
      live = false
    }
  }, [other])

  useEffect(() => {
    if (!admin || other > 0) return
    let live = true
    api.peopleStats().then((s) => live && setAll(s)).catch(() => undefined)
    return () => {
      live = false
    }
  }, [admin, other])

  if (error) return <p className="error-text">{error}</p>
  if (!mine) return <Loading height={300} />
  return (
    <div className="stats-page my-stats">
      {other > 0 && (
        <div className="my-stats-who">
          <h2>{t('Stats for {name}', { name: mine.name })}</h2>
          <Link className="btn-sm" to="/settings/my-stats">
            {t('Back to everyone')}
          </Link>
        </div>
      )}
      <PersonView s={mine} />
      {admin && other === 0 && all && <Everyone all={all} />}
    </div>
  )
}

import { useEffect, useState, type ReactNode } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import LoadFailed from '../components/LoadFailed'
import AddDialog from '../components/AddDialog'
import Icon from '../components/Icon'
import TitleHero from '../components/TitleHero'
import { CastCard, PeopleLinks, SeasonsCard, titleLinks } from '../components/TitlePreview'
import { crewWith } from '../people'
import { api, isViewer, type RequestStatus, type TVDetail } from '../api'
import { useAuth } from '../AuthContext'
import { useToast } from '../components/Toast'
import { usePendingRequest } from '../usePendingRequest'
import { dayLabel } from '../releaseDates'
import { AskEpisodeDialog } from '../components/RequestDialogs'
import { useDocumentTitle } from '../documentTitle'
import { t } from '../i18n'

// A TV show that is not in the library yet: full info plus one action.
// Shows you already own go straight to their library page instead.
export default function ShowDetail() {
  const { tmdbId } = useParams<{ tmdbId: string }>()
  const navigate = useNavigate()
  const id = Number(tmdbId)
  const [show, setShow] = useState<TVDetail | null>(null)
  useDocumentTitle(show?.title)
  const [error, setError] = useState('')
  const [adding, setAdding] = useState(false)
  const [askingEpisode, setAskingEpisode] = useState(false)
  // An account that has to ask can ask for one episode instead of the whole show.
  const me = useAuth().user
  const viewer = isViewer(me)
  const toast = useToast()
  const [status, setStatus] = useState<RequestStatus | null>(null)
  useEffect(() => {
    if (viewer) return
    api.requestStatus().then(setStatus).catch(() => setStatus(null))
  }, [viewer])

  const { request: pending, reload: reloadRequest } = usePendingRequest('tv', show?.title, show?.year, !viewer && !!show)
  async function cancelRequest() {
    if (!pending) return
    try {
      await api.deleteRequest(pending.id)
      toast.success(t('Request cancelled.'))
      reloadRequest()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  useEffect(() => {
    api
      .tmdbTVDetail(id)
      .then((d) => {
        if (d.libraryId) navigate(`/series/${d.libraryId}`, { replace: true })
        else setShow(d)
      })
      .catch((e) => setError(e instanceof Error ? e.message : String(e)))
  }, [id, navigate])

  if (error) return <LoadFailed message={error} />
  if (!show) return <div className="skeleton" style={{ height: 380, borderRadius: 22 }} />

  const creators = crewWith(show.crew, 'Creator')
  // The season cards below are the seasons that count, so the fact agrees with them (TMDB's number can include a specials entry).
  const listed = (show.seasonList ?? []).filter((s) => s.number > 0).length
  const seasonCount = listed || show.seasons
  const facts = [
    creators.length ? { label: creators.length > 1 ? t('Creators') : t('Creator'), value: <PeopleLinks people={creators} /> } : null,
    show.firstAirDate ? { label: t('First aired'), value: dayLabel(show.firstAirDate) } : null,
    seasonCount ? { label: t('Seasons'), value: String(seasonCount) } : null,
    show.episodes ? { label: t('Episodes'), value: String(show.episodes) } : null,
    show.networks?.length ? { label: t('Network'), value: show.networks.join(', ') } : null,
    show.studios?.length ? { label: show.studios.length > 1 ? t('Studios') : t('Studio'), value: show.studios.slice(0, 3).join(', ') } : null,
    show.releaseStatus ? { label: t('Status'), value: show.releaseStatus } : null,
  ].filter(Boolean) as { label: string; value: ReactNode }[]

  return (
    <div>
      <TitleHero
        status={
          pending ? (
            <span className="state-tag st-pending" title={t('A request for this show is waiting for an administrator.')}>
              <Icon name="clock" size={13} /> {pending.requestedBy === me?.id ? t('Requested by you · waiting for approval') : t('Requested by {name} · waiting for approval', { name: pending.requester || '?' })}
            </span>
          ) : undefined
        }
        info={{ ...show, kind: 'tv', certification: show.contentRating ?? show.certification, facts, links: titleLinks('tv', show.tmdbId, show.imdbId, show.homepage), tmdbId: show.tmdbId, imdbId: show.imdbId }}
        actions={
          <>
            <button className="primary btn-with-icon big" onClick={() => setAdding(true)} disabled={!!pending}>
              <Icon name="plus" size={18} /> {status?.asksToAdd ? t('Request') : t('Add to library')}
            </button>
            {pending && pending.requestedBy === me?.id && (
              <button className="btn-with-icon big" onClick={() => void cancelRequest()}>
                <Icon name="x" size={18} /> {t('Cancel request')}
              </button>
            )}
            {status?.asksToAdd && (show.seasonList ?? []).length > 0 && (
              <button className="btn-with-icon big" onClick={() => setAskingEpisode(true)}>
                <Icon name="tv" size={18} /> {t('Ask for one episode')}
              </button>
            )}
          </>
        }
      />
      <SeasonsCard seasons={show.seasonList ?? []} />
      <CastCard cast={show.cast ?? []} />
      {askingEpisode && <AskEpisodeDialog tmdbId={show.tmdbId} title={show.title} seasons={show.seasonList ?? []} onClose={() => setAskingEpisode(false)} />}
      {adding && (
        <AddDialog
          target={{ kind: 'tv', tmdbId: show.tmdbId, title: show.title, year: show.year, posterUrl: show.posterUrl, overview: show.overview }}
          onClose={() => {
            setAdding(false)
            reloadRequest()
          }}
          onAdded={(libraryId) => navigate(`/series/${libraryId}`)}
        />
      )}
    </div>
  )
}

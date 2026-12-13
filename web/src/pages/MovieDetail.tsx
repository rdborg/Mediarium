import { useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import LoadFailed from '../components/LoadFailed'
import AddDialog from '../components/AddDialog'
import ActionMenu, { type MenuChoice } from '../components/ActionMenu'
import Icon from '../components/Icon'
import InfoTip from '../components/InfoTip'
import PosterCard from '../components/PosterCard'
import ProfilePicker from '../components/ProfilePicker'
import ReleaseTable from '../components/ReleaseTable'
import GrabBlocked from '../components/GrabBlocked'
import { blockingOf, type BlockingDownload } from '../grabBlocked'
import TitleTags from '../components/Tags'
import WatchedLine from '../components/WatchedLine'
import CollectionCard from '../components/CollectionCard'
import CopiesCard from '../components/CopiesCard'
import TitleRequestActions from '../components/TitleRequestActions'
import FilesPanel from '../components/FilesPanel'
import FileChips from '../components/FileChips'
import ShortFile from '../components/ShortFile'
import { redoAnswerText } from '../shortFile'
import SubtitlesOffNote from '../components/SubtitlesOffNote'
import SubtitlesPanel from '../components/SubtitlesPanel'
import Switch from '../components/Switch'
import TitleHero from '../components/TitleHero'
import { CastCard, PeopleLinks, titleLinks } from '../components/TitlePreview'
import { crewWith } from '../people'
import WatchLinks from '../components/WatchLinks'
import FolderLine from '../components/FolderLine'
import { originText } from '../origin'
import { useOwned } from '../useOwned'
import { usePendingRequest } from '../usePendingRequest'
import LocateDialog from '../components/LocateDialog'
import TitleEvents from '../components/TitleEvents'
import SearchStatus from '../components/SearchStatus'
import { describeState } from '../components/state'
import { useToast } from '../components/Toast'
import ReleaseGroupEdit from '../components/ReleaseGroupEdit'
import { useTorrentsSwitch } from '../useTorrentsSwitch'
import { useAuth } from '../AuthContext'
import { useModules } from '../ModulesContext'
import { formatBytes, qualityText } from '../format'
import { rescanMessage } from '../rescanMessage'
import { movieFileToReplace, replaceQuestion } from '../replaceFile'
import ReplaceCompare from '../components/ReplaceCompare'
import { api, can, isAdmin, isViewer, type RequestStatus, type DiscoverMovie, type MovieDetail as MovieDetailData, type SearchResult } from '../api'
import { useLive } from '../useLive'
import { useConfirm } from '../components/ConfirmProvider'
import { removeOption } from '../diskUsage'
import CustomSearch from '../components/CustomSearch'
import ReleaseNotice from '../components/ReleaseNotice'
import { releaseFacts } from '../releaseDates'
import type { Unanswered } from '../releaseHint'
import type { Searched } from '../searched'
import { useDocumentTitle } from '../documentTitle'
import { plural, t } from '../i18n'

// One page per movie. Not in your library: exactly one main action, "Add to
// library" (the dialog picks quality and where to download, and can start the
// search). In your library: "Find and download now" does the automatic search,
// and "Choose a release" is the manual version for when you want to pick.
export default function MovieDetail() {
  // Another movie (from "Similar movies") starts clean, so nothing of the last one stays on the page.
  return <MoviePage key={useParams<{ tmdbId: string }>().tmdbId} />
}

function MoviePage() {
  const confirm = useConfirm()
  const me = useAuth().user
  const admin = isAdmin(me)
  const { subtitlesOn } = useModules()
  const { tmdbId } = useParams<{ tmdbId: string }>()
  const navigate = useNavigate()
  const id = Number(tmdbId)
  const toast = useToast()
  const { grabError } = useTorrentsSwitch()

  const [movie, setMovie] = useState<MovieDetailData | null>(null)
  useDocumentTitle(movie?.title)
  const [similar, setSimilar] = useState<DiscoverMovie[]>([])
  const [error, setError] = useState('')
  const [adding, setAdding] = useState(false)
  const [locating, setLocating] = useState(false)
  const [monitored, setMonitored] = useState<boolean | null>(null)
  // What the movie's file takes on disk (0 when there is none).
  const [diskBytes, setDiskBytes] = useState(0)
  const [results, setResults] = useState<SearchResult[] | null>(null)
  // The releases list is drawn above the files and settings: bring it into view when a search answers.
  const releasesRef = useRef<HTMLElement>(null)
  const hasResults = results !== null
  useEffect(() => {
    if (hasResults) releasesRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, [hasResults])
  const [answered, setAnswered] = useState<{ sources: number; unanswered: Unanswered[]; warnings?: string[]; searched?: Searched[]; ignoredSamples?: string[]; filtered?: { reason: string; count: number }[] }>({ sources: 0, unanswered: [] })
  const [searching, setSearching] = useState(false)
  const [searchingNow, setSearchingNow] = useState(false)
  const [grabbing, setGrabbing] = useState<string | null>(null)

  const [rescanning, setRescanning] = useState(false)
  async function rescan() {
    if (!movie?.libraryId) return
    setRescanning(true)
    try {
      const found = await api.rescanMovie(movie.libraryId)
      const text = rescanMessage(found, monitored !== false)
      if (found.looked || found.busy) toast.info(text)
      else toast.success(text)
      reload()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setRescanning(false)
    }
  }

  async function deleteFile() {
    if (!movie?.libraryId) return
    const answer = await confirm({
      title: t('Delete the file of {title}?', { title: movie.title }),
      body: <p>{t('The file goes to the recycle bin (or is deleted, if it is switched off). The movie stays in your library and is wanted again, so Mediarium can look for a new release.')}</p>,
      confirmLabel: t('Delete'),
      danger: true,
    })
    if (!answer) return
    try {
      await api.deleteMovieFile(movie.libraryId)
      reload()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  // Let the movie go of its file without deleting it, so the file can be linked to another movie.
  async function unlinkFile() {
    if (!movie?.libraryId) return
    const answer = await confirm({
      title: t('Unlink the file of {name}?', { name: movie.title }),
      body: <p>{t('The file stays where it is on your disk. This movie shows as missing again, and the file can be linked to a different movie. If it is monitored, Mediarium will look for a new release.')}</p>,
      confirmLabel: t('Unlink'),
    })
    if (!answer) return
    try {
      await api.unlinkMovieFile(movie.libraryId)
      toast.success(t('Unlinked. The file is still on your disk.'))
      reload()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  // A file far shorter than the movie should be: delete it and look for another release.
  async function redoShortFile() {
    if (!movie?.libraryId) return
    const answer = await confirm({
      title: t('Delete the file of {title} and search again?', { title: movie.title }),
      body: <p>{t('This file is much shorter than the movie should be, so it is most likely a fake or a cut-off download. It goes to the recycle bin (or is deleted, if that is switched off), the release it came from is blocklisted when Mediarium knows it, and Mediarium searches for another one.')}</p>,
      confirmLabel: t('Delete and search again'),
      danger: true,
    })
    if (!answer) return
    try {
      toast.info(redoAnswerText(await api.redoIncomplete({ movieIds: [movie.libraryId] })))
      reload()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  function reload() {
    api
      .tmdbMovieDetail(id)
      .then((m) => {
        if (m.tmdbId !== id) return // an answer for the movie we just left
        setMovie(m)
        setError('')
      })
      .catch((e) => setError(e instanceof Error ? e.message : String(e)))
    api.tmdbSimilarMovies(id).then(setSimilar).catch(() => undefined)
  }
  useEffect(reload, [id])
  // What the library card says about this movie, with the download queue: Downloading 43%, Pending, Paused, Failed.
  const owned = useOwned()
  // An account that has to ask sees "Request", and a request that is still waiting.
  const viewer = isViewer(me)
  const [reqStatus, setReqStatus] = useState<RequestStatus | null>(null)
  useEffect(() => {
    if (viewer) return
    api.requestStatus().then(setReqStatus).catch(() => setReqStatus(null))
  }, [viewer])
  const asksToAdd = !!reqStatus?.asksToAdd
  const { request: pending, reload: reloadRequest } = usePendingRequest('movie', movie?.title, movie?.year, !viewer && !!movie && !movie.libraryId)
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
  // Only a title in the library changes by itself (a download starts, finishes); the details of one that isn't don't need re-reading.
  useLive(() => api.tmdbMovieDetail(id).then((m) => m.tmdbId === id && setMovie(m)).catch(() => undefined), 5000, !!movie?.libraryId)

  const libraryId = movie?.libraryId
  useEffect(() => {
    if (!libraryId) return
    api
      .getMovie(libraryId)
      .then((m) => {
        setMonitored(m.monitored ?? true)
        setDiskBytes(m.sizeBytes ?? 0)
      })
      .catch(() => undefined)
  }, [libraryId, movie?.filePath])

  async function toggleMonitored(v: boolean) {
    if (!libraryId) return
    try {
      await api.setMovieMonitored(libraryId, v)
      setMonitored(v)
      toast.success(v ? t('Monitored: looking for this movie.') : t('Unmonitored: this movie is left alone.'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  async function searchNow() {
    if (!libraryId) return
    setSearchingNow(true)
    try {
      const res = await api.searchNowMovie(libraryId)
      toast.success(res.message)
      if (res.grabbed > 0) setTimeout(reload, 500)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setSearchingNow(false)
    }
  }

  const [shrinking, setShrinking] = useState(false)
  async function replaceSmaller() {
    if (!libraryId || !movie?.filePath) return
    const size = (await api.getMovie(libraryId).catch(() => null))?.sizeBytes
    const file = movie.filePath.split(/[\\/]/).pop()
    const answer = await confirm({
      title: t('Replace {title} with a smaller version?', { title: movie.title }),
      body: (
        <>
          <p>{t('Mediarium looks for a release that this movie\'s quality profile accepts and that is smaller than the file you have now: {file}{size}.', { file: file ?? '', size: size ? ` (${formatBytes(size)})` : '' })}</p>
          <p>{t('Your current file stays until the new one is downloaded and in your library. If nothing suitable is found, or the download fails, nothing changes.')}</p>
        </>
      ),
      confirmLabel: t('Look for a smaller version'),
    })
    if (!answer) return
    setShrinking(true)
    try {
      const res = await api.replaceMovieSmaller(libraryId)
      toast.success(res.message)
      if (res.grabbed > 0) setTimeout(reload, 500)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setShrinking(false)
    }
  }

  // q is what was typed in the search box; the list stays on screen until its answer comes.
  async function chooseRelease(q?: string) {
    if (!libraryId) return
    setSearching(true)
    if (q === undefined) setResults(null)
    try {
      const a = await api.movieSearch(libraryId, q)
      setAnswered({ sources: a.sources, unanswered: a.unanswered, warnings: a.warnings, searched: a.searched, ignoredSamples: a.ignoredSamples, filtered: a.filtered })
      setResults(a.results)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setSearching(false)
    }
  }

  // A grab that was refused because another download is in the way, with the
  // release that was picked, so it can be repeated once that one is cancelled.
  const [blocked, setBlocked] = useState<{ release: SearchResult; blocking: BlockingDownload; message: string; replace: boolean } | null>(null)

  // replaceFile is what the person already decided about the file the movie
  // has (when the grab is repeated); left out, a movie that has a file asks first.
  async function grab(r: SearchResult, replaceQueueId?: number, replaceFile?: boolean) {
    if (!libraryId) return
    let replace = replaceFile ?? false
    if (replaceFile === undefined) {
      const old = movie ? movieFileToReplace({ status: movie.status ?? '', filePath: movie.filePath, quality: movie.quality, sizeBytes: diskBytes, fileInfo: movie.fileInfo, releaseGroup: movie.releaseGroup }) : null
      if (old) {
        const q = replaceQuestion([old], r)
        const answer = await confirm({
          title: q.title,
          body: (
            <>
              <ReplaceCompare file={{ ...old, score: r.currentScore }} release={r} />
              {q.lines.map((line) => (
                <p key={line} className="confirm-break">
                  {line}
                </p>
              ))}
            </>
          ),
          confirmLabel: t('Replace'),
          cancelLabel: t('Cancel'),
        })
        if (!answer) return
        replace = true
      }
    }
    setGrabbing(r.downloadUrl)
    setBlocked(null)
    try {
      await api.grab(libraryId, { releaseTitle: r.title, downloadUrl: r.downloadUrl, sizeBytes: r.sizeBytes, protocol: r.protocol, replaceQueueId, replace: replace || undefined })
      toast.success(t('Started downloading "{title}". Follow it in Activity.', { title: r.title }))
      setTimeout(reload, 500)
    } catch (e) {
      const blocking = blockingOf(e)
      if (blocking) setBlocked({ release: r, blocking, message: e instanceof Error ? e.message : String(e), replace })
      else grabError(e, () => void grab(r, replaceQueueId, replace))
    } finally {
      setGrabbing(null)
    }
  }

  async function onRemove() {
    if (!movie?.libraryId) return
    const usage = await api.movieDiskUsage(movie.libraryId).catch(() => null)
    const copies = (await api.titleCopies('movie', movie.libraryId).catch(() => null))?.items ?? []
    const answer = await confirm({
      title: t('Remove {title} from your library?', { title: movie.title }),
      body: (
        <p>
          {t('Mediarium stops tracking this movie and cancels anything still downloading for it. You can add it back any time.')}
          {copies.length > 0 && ' ' + plural(copies.length, 'Its second copy ({names}) goes too, with its file if you tick the box.', 'Its second copies ({names}) go too, with their files if you tick the box.', { names: copies.map((c) => c.profileName).join(', ') })}
        </p>
      ),
      confirmLabel: t('Remove'),
      danger: true,
      option: removeOption('movie', usage),
    })
    if (!answer) return
    const deleteFiles = answer.checked
    try {
      await api.deleteMovie(movie.libraryId, deleteFiles)
      toast.success(t('{title} removed.', { title: movie.title }))
      navigate('/library')
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  if (error && !movie) return <LoadFailed message={error} />
  if (!movie) return <div className="skeleton" style={{ height: 380, borderRadius: 22 }} />

  const inLibrary = !!movie.libraryId
  const directors = crewWith(movie.crew, 'Director')
  const writers = crewWith(movie.crew, 'Writer')
  const stateKey = !inLibrary ? null : movie.status === 'downloaded' ? 'downloaded' : movie.status === 'downloading' ? 'downloading' : monitored === false ? 'added' : 'searching'
  const state = stateKey ? (owned.movies.get(movie.tmdbId)?.state ?? describeState(stateKey)) : null
  // The things you do rarely, folded into one menu so Watch and the searches stay in front.
  const hasFile = movie.status === 'downloaded' && !!movie.filePath
  const manageChoices: MenuChoice[] = [
    ...(can(me, 'manage') && hasFile ? [{ id: 'smaller', label: t('Replace with a smaller version'), hint: t('For a movie you moved to a lower quality profile, 4K to 1080p say. Looks for a smaller release the profile accepts, downloads it, and only then removes the big file.') }] : []),
    ...(admin && (hasFile || movie.status === 'missing') ? [{ id: 'rescan', label: t('Rescan files'), hint: movie.filePath ? t('Looks at the file on your disk again: if it was deleted by hand the movie is wanted again, and a renamed file is found.') : t("Looks in the movie's folder for a video file you put there by hand and adds it to the movie.") }] : []),
    ...(admin && hasFile ? [{ id: 'unlink', label: t('Unlink file'), hint: t('Detach this movie from its file and keep the file on your disk') }] : []),
    ...(admin && hasFile ? [{ id: 'delete', label: t('Delete file'), hint: t('Delete the file and keep the movie'), danger: true }] : []),
    ...(admin ? [{ id: 'remove', label: t('Remove'), danger: true }] : []),
  ]
  function onManage(id: string) {
    if (id === 'smaller') void replaceSmaller()
    else if (id === 'rescan') void rescan()
    else if (id === 'unlink') void unlinkFile()
    else if (id === 'delete') void deleteFile()
    else if (id === 'remove') void onRemove()
  }

  return (
    <div>
      <TitleHero
        info={{
          ...movie,
          kind: 'movie',
          facts: [
            ...(directors.length ? [{ label: directors.length > 1 ? t('Directors') : t('Director'), value: <PeopleLinks people={directors} /> }] : []),
            ...(writers.length ? [{ label: writers.length > 1 ? t('Writers') : t('Writer'), value: <PeopleLinks people={writers} /> }] : []),
            ...(movie?.studios?.length ? [{ label: movie.studios.length > 1 ? t('Studios') : t('Studio'), value: movie.studios.slice(0, 3).join(', ') }] : []),
            ...releaseFacts(movie.releaseDates, movie.releaseDate),
            ...(movie.releaseStatus ? [{ label: t('Status'), value: movie.releaseStatus }] : []),
            ...(inLibrary && movie.filePath && diskBytes > 0 ? [{ label: t('Size on disk'), value: formatBytes(diskBytes) }] : []),
          ],
          links: titleLinks('movie', movie.tmdbId, movie.imdbId, movie.homepage),
          tmdbId: movie.tmdbId,
          imdbId: movie.imdbId,
        }}
        status={
          state ? (
            <span className={`state-tag st-${state.key}`} title={state.hint}>
              <Icon name={state.icon} size={13} /> {state.label}
              {movie.quality ? ` · ${qualityText(movie.quality)}` : ''}
            </span>
          ) : pending ? (
            <span className="state-tag st-pending" title={t('A request for this movie is waiting for an administrator.')}>
              <Icon name="clock" size={13} /> {pending.requestedBy === me?.id ? t('Requested by you · waiting for approval') : t('Requested by {name} · waiting for approval', { name: pending.requester || '?' })}
            </span>
          ) : undefined
        }
        actions={
          inLibrary ? (
            <>
              {movie.status === 'downloaded' && <WatchLinks tmdbId={movie.tmdbId} kind="movie" />}
              {can(me, 'manage') && (
                <span className="btn-tip">
                  <button className={movie.status === 'downloaded' ? 'btn-with-icon' : 'primary btn-with-icon'} onClick={searchNow} disabled={searchingNow || movie.status === 'downloading'}>
                    <Icon name="search" size={16} /> {searchingNow ? t('Searching…') : movie.status === 'downloaded' ? t('Look for a better copy') : t('Find and download now')}
                  </button>
                  <InfoTip
                    text={
                      movie.status === 'downloaded'
                        ? t('Searches your indexers right now for a better release than the file you have. It only looks when "Better versions" is on and the file is below the profile\'s cutoff.')
                        : t('Searches your indexers right now and starts the best release for the quality profile, even if the movie is not monitored.')
                    }
                  />
                </span>
              )}
              {can(me, 'releases') && (
                <span className="btn-tip">
                  <button className="btn-with-icon" onClick={() => chooseRelease()} disabled={searching}>
                    <Icon name="list" size={16} /> {searching ? t('Loading…') : t('Choose a release')}
                  </button>
                  <InfoTip text={t('Lists every release your indexers found for this movie, so you can pick one yourself instead of letting Mediarium choose.')} />
                </span>
              )}
              {manageChoices.length > 0 && <ActionMenu label={t('Manage')} icon="sliders" choices={manageChoices} onPick={onManage} disabled={rescanning || shrinking} />}
            </>
          ) : (
            <>
              <button className="primary btn-with-icon big" onClick={() => setAdding(true)} disabled={!!pending}>
                <Icon name="plus" size={18} /> {asksToAdd ? t('Request') : t('Add to library')}
              </button>
              {pending && pending.requestedBy === me?.id && (
                <button className="btn-with-icon big" onClick={() => void cancelRequest()}>
                  <Icon name="x" size={18} /> {t('Cancel request')}
                </button>
              )}
            </>
          )
        }
      >
        {inLibrary && movie.status === 'missing' && movie.libraryId && <SearchStatus kind="movie" id={movie.libraryId} />}
        {inLibrary && (
          <div className="title-controls">
            <Switch checked={monitored ?? true} onChange={toggleMonitored} disabled={!can(me, 'manage')} label={<span className="has-tip">{t('Monitored')}<InfoTip text={t('Mediarium keeps searching and downloads a release when one turns up. Switch it off to leave this movie alone; files you already have stay where they are.')} /></span>} description={monitored ?? true ? (movie.status === 'downloaded' ? t('Keeps looking for a better copy.') : t('Keeps looking until it finds this movie.')) : t('Not looking for this movie. Files you already have stay where they are.')} />
            <ProfilePicker kind="movie" itemId={movie.libraryId!} onMoved={reload}>
              {movie.libraryId && <TitleTags kind="movie" id={movie.libraryId} />}
            </ProfilePicker>
            {movie.filePath && <code className="filepath">{movie.filePath}</code>}
          </div>
        )}
        {inLibrary && movie.status === 'downloaded' && <FileChips info={movie.fileInfo} />}
        {inLibrary && movie.status === 'downloaded' && movie.filePath && movie.libraryId && can(me, 'manage') && (
          <ReleaseGroupEdit
            group={movie.releaseGroup ?? ''}
            save={async (g) => {
              const r = await api.setMovieReleaseGroup(movie.libraryId!, g)
              toast.success(r.renamed ? t('Saved. The file was renamed.') : t('Saved.'))
              reload()
            }}
          />
        )}
        {inLibrary && movie.status === 'downloaded' && <ShortFile note={movie.shortFile} onRedo={admin ? () => void redoShortFile() : undefined} />}
        {inLibrary && admin && movie.folderPath && (
          <FolderLine path={movie.folderPath} kind="movie">
            {movie.libraryId && (
              <button type="button" className="btn-sm btn-with-icon" onClick={() => setLocating(true)}>
                <Icon name="folder" size={14} /> {t('Locate the file')}
              </button>
            )}
          </FolderLine>
        )}
        {inLibrary && admin && originText(movie.origin) && <p className="added-by">{originText(movie.origin)}</p>}
        {locating && movie.libraryId && <LocateDialog kind="movie" id={movie.libraryId} start={movie.folderPath} onClose={() => setLocating(false)} onDone={reload} />}
        {inLibrary && movie.libraryId && <WatchedLine kind="movie" id={movie.libraryId} />}
      </TitleHero>

      <CastCard cast={movie.cast ?? []} />

      {adding && (
        <AddDialog
          target={{ kind: 'movie', tmdbId: movie.tmdbId, title: movie.title, year: movie.year, posterUrl: movie.posterUrl, overview: movie.overview }}
          onClose={() => {
            setAdding(false)
            reloadRequest()
          }}
          onAdded={() => {
            setAdding(false)
            reload()
            reloadRequest()
          }}
        />
      )}

      {results !== null && (
        <section ref={releasesRef} className="card" style={{ marginBottom: 24, scrollMarginTop: 80 }}>
          <h2>{t('Releases')}</h2>
          <CustomSearch busy={searching} onSearch={(q) => chooseRelease(q)} />
          <ReleaseNotice sources={answered.sources} unanswered={answered.unanswered} warnings={answered.warnings} searched={answered.searched} ignoredSamples={answered.ignoredSamples} filtered={answered.filtered} results={results.length} />
          {results.length === 0 && (
            <button className="btn-sm" onClick={() => setResults(null)}>
              {t('Close')}
            </button>
          )}
          {blocked && (
            <GrabBlocked
              message={blocked.message}
              blocking={blocked.blocking}
              busy={grabbing !== null}
              onReplace={() => void grab(blocked.release, blocked.blocking.id, blocked.replace)}
              onDismiss={() => setBlocked(null)}
            />
          )}
          {results.length > 0 && <ReleaseTable results={results} searched={answered.searched} grabbing={grabbing} onGrab={(r) => void grab(r)} onClose={() => setResults(null)} />}
        </section>
      )}

      {movie.libraryId && <TitleRequestActions kind="movie" tmdbId={movie.tmdbId} libraryId={movie.libraryId} title={movie.title} />}
      {movie.libraryId && <CopiesCard kind="movie" id={movie.libraryId} admin={admin} />}

      {movie.libraryId && (
        <section className="card" style={{ marginBottom: 24 }}>
          <h2>{t('What happened')}</h2>
          <TitleEvents kind="movie" id={movie.libraryId} />
        </section>
      )}

      {movie.libraryId && movie.status === 'downloaded' && (
        <>
          <div className={subtitlesOn ? 'half-cols' : undefined} style={{ marginBottom: subtitlesOn ? 24 : 12 }}>
            <section className="card">
              <h2>{t('Files')}</h2>
              <FilesPanel kind="movie" id={movie.libraryId} />
            </section>
            {subtitlesOn && (
              <section className="card">
                <h2>{t('Subtitles')}</h2>
                <SubtitlesPanel kind="movie" id={movie.libraryId} />
              </section>
            )}
          </div>
          {!subtitlesOn && <SubtitlesOffNote />}
        </>
      )}

      {movie.collection && <CollectionCard collection={movie.collection} admin={admin} onChanged={reload} />}

      {similar.length > 0 && (
        <section>
          <div className="rail-head">
            <h2>{t('Similar movies')}</h2>
          </div>
          <div className="poster-grid">
            {similar.map((m) => (
              <PosterCard key={m.tmdbId} to={`/title/${m.tmdbId}`} poster={m.posterUrl} title={m.title} meta={m.year || undefined} genres={m.genres} rating={m.rating} scores={m.scores} kind="movie" />
            ))}
          </div>
        </section>
      )}
    </div>
  )
}

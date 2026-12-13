import { Fragment, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import LoadFailed from '../components/LoadFailed'
import Icon from '../components/Icon'
import InfoTip from '../components/InfoTip'
import ProfilePicker from '../components/ProfilePicker'
import TitleTags from '../components/Tags'
import WatchedLine from '../components/WatchedLine'
import NumberingCard from '../components/NumberingCard'
import SeriesTypePicker from '../components/SeriesTypePicker'
import EpisodeOrderPicker from '../components/EpisodeOrderPicker'
import FileChips from '../components/FileChips'
import ReleaseGroupEdit from '../components/ReleaseGroupEdit'
import ShortFile from '../components/ShortFile'
import { redoAnswerText } from '../shortFile'
import Switch from '../components/Switch'
import MonitorModePicker from '../components/MonitorModePicker'
import TitleHero from '../components/TitleHero'
import WatchLinks from '../components/WatchLinks'
import ActionMenu, { type MenuChoice } from '../components/ActionMenu'
import { seriesState } from '../components/state'
import { useOwned } from '../useOwned'
import { dayLabel } from '../releaseDates'
import FolderLine from '../components/FolderLine'
import { originText } from '../origin'
import LocateDialog from '../components/LocateDialog'
import TitleEvents from '../components/TitleEvents'
import { useToast } from '../components/Toast'
import { useTorrentsSwitch } from '../useTorrentsSwitch'
import { isTorrentsOff } from '../torrentsOff'
import ReleaseTable from '../components/ReleaseTable'
import GrabBlocked from '../components/GrabBlocked'
import { blockingOf, type BlockingDownload } from '../grabBlocked'
import CopiesCard from '../components/CopiesCard'
import TitleRequestActions from '../components/TitleRequestActions'
import FilesPanel from '../components/FilesPanel'
import SubtitlesOffNote from '../components/SubtitlesOffNote'
import SubtitlesPanel from '../components/SubtitlesPanel'
import { useAuth } from '../AuthContext'
import { useModules } from '../ModulesContext'
import { api, can, isAdmin, isViewer, type Episode, type SearchResult, type SeriesDetail as SeriesDetailData, type TVDetail } from '../api'
import { formatBytes, qualityText, withNameTag } from '../format'
import { showStatusLabel } from '../showStatus'
import { offersCompleteSearch } from '../completeSeries'
import { rescanMessage } from '../rescanMessage'
import { CastCard, PeopleLinks, titleLinks } from '../components/TitlePreview'
import { crewWith } from '../people'
import { useLive } from '../useLive'
import { useConfirm } from '../components/ConfirmProvider'
import { removeOption } from '../diskUsage'
import CustomSearch from '../components/CustomSearch'
import ReleaseNotice from '../components/ReleaseNotice'
import type { Filtered } from '../components/SearchesUsed'
import type { Unanswered } from '../releaseHint'
import type { Searched } from '../searched'
import { useDocumentTitle } from '../documentTitle'
import { localDate } from '../bookSeries'
import { entryDay, entryTime, readZonePref, resolveZone } from '../airTime'
import { locale, plural, t } from '../i18n'
import { monitoringSummary, readSeasonsOpen, rememberSeasonsOpen, seasonStartsOpen, seasonStatus, type SeasonsOpen } from '../seriesView'
import { sumBytes } from '../diskTotals'
import { episodeFilesToReplace, replaceQuestion } from '../replaceFile'
import ReplaceCompare from '../components/ReplaceCompare'

// A target for interactive search: one episode, or a whole season (no
// episode set) which only offers season packs.
interface SearchTarget {
  season: number
  episode?: number
  // The list of packs that hold several seasons or the whole series.
  complete?: boolean
  label: string
}

// What an episode's status badge says; the status itself stays the key.
const EP_STATUS: Record<string, string> = {
  missing: t('missing'),
  downloading: t('downloading'),
  downloaded: t('downloaded'),
}

// Series detail: seasons with per-episode status, and Sonarr-style
// interactive search — pick an episode (or a whole season) and choose which
// release to grab.
export default function SeriesDetail() {
  // Another show starts clean, so nothing of the last one (its releases, its messages) stays on the page.
  return <SeriesPage key={useParams().id} />
}

function SeriesPage() {
  const confirm = useConfirm()
  const me = useAuth().user
  const admin = isAdmin(me)
  // What this account may do: a viewer, or a basic account with these switched
  // off, is not shown buttons the server would refuse (as on a movie's page).
  const canManage = can(me, 'manage')
  const canReleases = can(me, 'releases')
  const viewer = isViewer(me)
  const { subtitlesOn } = useModules()
  const { id } = useParams()
  const seriesId = Number(id)
  const navigate = useNavigate()
  const [series, setSeries] = useState<SeriesDetailData | null>(null)
  // What the library card says about this show, with the download queue: Partial 110/212, Downloading 40%.
  const owned = useOwned()
  useDocumentTitle(series?.title)
  const [tv, setTv] = useState<TVDetail | null>(null)
  const [error, setError] = useState('')
  // A refresh that fails while the show is already on screen is not worth an error message.
  const [loadError, setLoadError] = useState('')
  const [message, setMessage] = useState('')
  const [target, setTarget] = useState<SearchTarget | null>(null)
  const [results, setResults] = useState<SearchResult[] | null>(null)
  const [answered, setAnswered] = useState<{ sources: number; unanswered: Unanswered[]; warnings?: string[]; searched?: Searched[]; filtered?: Filtered[] }>({ sources: 0, unanswered: [] })
  const [searching, setSearching] = useState(false)
  const [grabbing, setGrabbing] = useState<string | null>(null)
  const [searchingNow, setSearchingNow] = useState(false)
  const [searchingComplete, setSearchingComplete] = useState(false)
  const [subsOpen, setSubsOpen] = useState<number | null>(null)
  // Which seasons are open (unset: only the one that needs attention), and the
  // "Missing episodes only" switch.
  const [openSeasons, setOpenSeasons] = useState<Record<number, boolean>>({})
  // How the seasons start (all folded, the latest open, all open): this browser's choice.
  const [seasonsMode, setSeasonsMode] = useState<SeasonsOpen>(() => readSeasonsOpen())
  function chooseSeasonsMode(mode: SeasonsOpen) {
    setSeasonsMode(mode)
    rememberSeasonsOpen(mode)
    setOpenSeasons({})
  }
  const [missingOnly, setMissingOnly] = useState(false)
  const toast = useToast()
  const { grabError } = useTorrentsSwitch()

  const load = useCallback(() => {
    api
      .getSeries(seriesId)
      .then((s) => {
        setSeries(s)
        setLoadError('')
      })
      .catch((e) => setLoadError(e instanceof Error ? e.message : String(e)))
  }, [seriesId])
  useEffect(load, [load])
  const tmdbId = series?.tmdbId
  useEffect(() => {
    if (tmdbId) api.tmdbTVDetail(tmdbId).then(setTv).catch(() => undefined)
  }, [tmdbId])

  // Refreshes itself, faster while anything is downloading so statuses update without a reload.
  const anyDownloading = series?.episodes.some((e) => e.status === 'downloading') ?? false
  useLive(load, anyDownloading ? 3000 : 10000)

  const seasons = useMemo(() => {
    const map = new Map<number, Episode[]>()
    for (const e of series?.episodes ?? []) {
      map.set(e.season, [...(map.get(e.season) ?? []), e])
    }
    return [...map.entries()].sort((a, b) => a[0] - b[0])
  }, [series])

  // The releases list sits above the seasons: bring it into view when a search starts.
  const releasesRef = useRef<HTMLElement>(null)
  const searchOpen = target !== null
  useEffect(() => {
    if (searchOpen) releasesRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, [searchOpen, target?.label])

  // Only the answer to the latest search is shown, so a slow earlier one can't land under the wrong episode.
  const searchId = useRef(0)
  async function runSearch(st: SearchTarget, q?: string) {
    const mine = ++searchId.current
    setTarget(st)
    setResults(null)
    setSearching(true)
    setError('')
    setMessage('')
    try {
      const a = await api.seriesSearch(seriesId, st.season, st.episode, q, st.complete)
      if (mine !== searchId.current) return
      setAnswered({ sources: a.sources, unanswered: a.unanswered, warnings: a.warnings, searched: a.searched, filtered: a.filtered })
      setResults(a.results)
    } catch (e) {
      if (mine === searchId.current) setError(e instanceof Error ? e.message : String(e))
    } finally {
      if (mine === searchId.current) setSearching(false)
    }
  }

  // A grab that was refused because another download is in the way, with the
  // release that was picked, so it can be repeated once that one is cancelled.
  const [blocked, setBlocked] = useState<{ release: SearchResult; blocking: BlockingDownload; message: string; replace: boolean } | null>(null)

  // replaceFiles is what the person already decided about the files the
  // episodes have (when the grab is repeated); left out, episodes that have
  // files ask first.
  async function grab(r: SearchResult, replaceQueueId?: number, replaceFiles?: boolean) {
    let replace = replaceFiles ?? false
    if (replaceFiles === undefined) {
      const old = episodeFilesToReplace(series?.episodes ?? [], { season: r.season, episodes: r.episodes }, target)
      if (old.length > 0) {
        const q = replaceQuestion(old, r)
        const answer = await confirm({
          title: q.title,
          body: (
            <>
              {old.length === 1 && <ReplaceCompare file={old[0]} release={r} />}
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
    setError('')
    setBlocked(null)
    try {
      await api.grabSeries(seriesId, {
        releaseTitle: r.title,
        downloadUrl: r.downloadUrl,
        sizeBytes: r.sizeBytes,
        protocol: r.protocol,
        season: target?.season,
        episode: target?.episode,
        replaceQueueId,
        replace: replace || undefined,
      })
      setMessage(t('Started downloading "{title}". Follow it in Activity.', { title: r.title }))
      setTimeout(load, 500)
    } catch (e) {
      const blocking = blockingOf(e)
      if (blocking) setBlocked({ release: r, blocking, message: e instanceof Error ? e.message : String(e), replace })
      else if (isTorrentsOff(e)) grabError(e, () => void grab(r, replaceQueueId, replace))
      else setError(e instanceof Error ? e.message : String(e))
    } finally {
      setGrabbing(null)
    }
  }

  async function toggleSeries(monitored: boolean) {
    try {
      await api.setSeriesMonitored(seriesId, monitored)
      toast.success(monitored ? t('Monitored: looking for missing episodes.') : t('Unmonitored: this show is left alone.'))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  async function toggleSeason(season: number, monitored: boolean) {
    try {
      await api.setSeasonMonitored(seriesId, season, monitored)
      toast.success(monitored ? t('Season {n} monitored.', { n: season }) : t('Season {n} unmonitored.', { n: season }))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  async function toggleEpisode(id: number, monitored: boolean) {
    try {
      await api.setEpisodeMonitored(id, monitored)
      toast.success(monitored ? t('Episode monitored.') : t('Episode unmonitored.'))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  async function searchNow(scope: { season?: number; episode?: number } = {}) {
    setSearchingNow(true)
    setError('')
    setMessage('')
    try {
      const res = await api.searchNowSeries(seriesId, scope)
      setMessage(res.message)
      if (res.grabbed > 0) setTimeout(load, 500)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setSearchingNow(false)
    }
  }

  async function searchComplete() {
    setSearchingComplete(true)
    setError('')
    setMessage('')
    try {
      const res = await api.searchCompleteSeries(seriesId)
      setMessage(res.message)
      if (res.grabbed > 0) setTimeout(load, 500)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setSearchingComplete(false)
    }
  }

  const [refreshing, setRefreshing] = useState(false)
  const [rescanning, setRescanning] = useState(false)
  const [changingFolder, setChangingFolder] = useState(false)
  const [linking, setLinking] = useState<Episode | null>(null)
  async function rescan() {
    setError('')
    setRescanning(true)
    try {
      setMessage(rescanMessage(await api.rescanSeries(seriesId), series?.monitored !== false))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setRescanning(false)
    }
  }

  async function refresh() {
    setError('')
    setRefreshing(true)
    try {
      await api.refreshSeries(seriesId)
      setMessage(t('Episode list refreshed.'))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setRefreshing(false)
    }
  }

  // Delete the files of one episode or a whole season, keeping the show: the
  // episodes are wanted again, so a new release can take their place.
  async function deleteFiles(what: { episode: Episode } | { season: number }) {
    const one = 'episode' in what
    const label = one ? `S${String(what.episode.season).padStart(2, '0')}E${String(what.episode.episode).padStart(2, '0')}` : what.season === 0 ? t('Specials') : t('Season {n}', { n: what.season })
    const answer = await confirm({
      title: one ? t('Delete the file of {name}?', { name: label }) : t('Delete the files of {name}?', { name: label }),
      body: <p>{t('The files go to the recycle bin (or are deleted, if it is switched off). {title} stays in your library and these episodes are wanted again, so Mediarium can look for a new release.', { title: series?.title ?? '' })}</p>,
      confirmLabel: t('Delete'),
      danger: true,
    })
    if (!answer) return
    try {
      const r = one ? await api.deleteEpisodeFile(what.episode.id) : await api.deleteSeasonFiles(seriesId, what.season)
      setMessage(plural(r.episodes, 'Deleted the file. {n} episode is wanted again.', 'Deleted the files. {n} episodes are wanted again.'))
      load()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  // Let an episode go of its file without deleting it, so the file can be linked to another episode.
  async function unlinkFile(e: Episode) {
    const label = `S${String(e.season).padStart(2, '0')}E${String(e.episode).padStart(2, '0')}`
    const answer = await confirm({
      title: t('Unlink the file of {name}?', { name: label }),
      body: <p>{t('The file stays where it is on your disk. This episode shows as missing again, and the file can be linked to a different episode. If {title} is monitored, Mediarium will look for a new release.', { title: series?.title ?? '' })}</p>,
      confirmLabel: t('Unlink'),
    })
    if (!answer) return
    try {
      await api.unlinkEpisodeFile(e.id)
      toast.success(t('Unlinked. The file is still on your disk.'))
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }

  // An episode file far shorter than the episode should be: delete it and look for another release.
  async function redoShortFile(e: Episode) {
    const label = `S${String(e.season).padStart(2, '0')}E${String(e.episode).padStart(2, '0')}`
    const answer = await confirm({
      title: t('Delete the file of {name} and search again?', { name: label }),
      body: <p>{t('This file is much shorter than the episode should be, so it is most likely a fake or a cut-off download. It goes to the recycle bin (or is deleted, if that is switched off), the release it came from is blocklisted when Mediarium knows it, and Mediarium searches for another one.')}</p>,
      confirmLabel: t('Delete and search again'),
      danger: true,
    })
    if (!answer) return
    try {
      setMessage(redoAnswerText(await api.redoIncomplete({ episodeIds: [e.id] })))
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    }
  }

  async function remove() {
    if (!series) return
    const usage = await api.seriesDiskUsage(seriesId).catch(() => null)
    const copies = series.copyOf ? [] : ((await api.titleCopies('series', seriesId).catch(() => null))?.items ?? [])
    const answer = await confirm({
      title: series.copyOf ? t('Remove this second copy of {title}?', { title: series.title }) : t('Remove {title} from your library?', { title: series.title }),
      body: (
        <p>
          {series.copyOf
            ? t('Mediarium stops tracking this copy and cancels anything still downloading for it. The main show isn’t touched.')
            : t('Mediarium stops tracking this show and cancels anything still downloading for it. You can add it back any time.')}
          {copies.length > 0 &&
            ` ${plural(copies.length, 'Its second copy ({names}) goes too, with its files if you tick the box.', 'Its second copies ({names}) go too, with their files if you tick the box.', { names: copies.map((c) => c.profileName).join(', ') })}`}
        </p>
      ),
      confirmLabel: t('Remove'),
      danger: true,
      option: removeOption('show', usage),
    })
    if (!answer) return
    const deleteFiles = answer.checked
    try {
      await api.deleteSeries(seriesId, deleteFiles)
      navigate('/library?kind=tv')
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
  }

  if (!series) return loadError || error ? <LoadFailed message={loadError || error} /> : <div className="skeleton" style={{ height: 380, borderRadius: 22 }} />

  const creators = crewWith(tv?.crew, 'Creator')
  const today = localDate(new Date())
  // An episode has aired once its exact air time has passed; with no exact time, once its date has come.
  const nowMs = Date.now()
  const hasAired = (e: { airDate?: string; airAt?: string }) => (e.airAt && !Number.isNaN(Date.parse(e.airAt)) ? Date.parse(e.airAt) <= nowMs : !!e.airDate && e.airDate <= today)
  const isMissing = (e: { status: string; airDate?: string; airAt?: string }) => e.status === 'missing' && hasAired(e)
  // The next episode still to air, for the facts at the top.
  const next = series.episodes.filter((e) => e.airDate && e.airDate >= today).sort((a, b) => (a.airDate! < b.airDate! ? -1 : 1))[0]
  // With an exact air time the day and hour are the viewer's own; without one, the date as TMDB has it.
  const nextZone = resolveZone(readZonePref())
  const nextEntry = next ? { kind: 'episode', releaseDate: next.airDate!, airAt: next.airAt } : null
  const nextText = next && nextEntry
    ? t('{episode} on {date}', {
        episode: `S${String(next.season).padStart(2, '0')}E${String(next.episode).padStart(2, '0')}`,
        date:
          new Date(entryDay(nextEntry, nextZone) + 'T12:00:00').toLocaleDateString(locale(), { day: 'numeric', month: 'short', year: 'numeric' }) +
          (entryTime(nextEntry, nextZone) ? `, ${entryTime(nextEntry, nextZone)}` : ''),
      })
    : ''
  // Unless the person chose otherwise (seasonsMode), seasons start folded,
  // except the one that needs attention: the latest with missing episodes, or
  // else the latest season.
  const attention = [...seasons].reverse().find(([, eps]) => eps.some((e) => isMissing(e) && e.monitored))?.[0] ?? seasons[seasons.length - 1]?.[0]
  const isOpen = (season: number) => openSeasons[season] ?? seasonStartsOpen(seasonsMode, season, attention)
  const monitoring = monitoringSummary(series.monitored, series.episodes, today)
  const state = owned.shows.get(series.tmdbId)?.state ?? seriesState(series, [])
  const seasonCount = seasons.filter(([s]) => s > 0).length
  // The things you do rarely, folded into one menu so Watch and the search stay in front.
  const manageChoices: MenuChoice[] = [
    ...(canManage && offersCompleteSearch(series.showStatus, seasonCount) ? [{ id: 'complete', label: t('Search for the complete series'), hint: t('Looks for a season pack of every monitored season that has missing episodes. When a season has no pack of its own, it looks for one pack of the whole series (such as Complete Series or S01-S09) that covers them all and fits your quality profile.') }] : []),
    ...(canReleases && seasonCount > 1 ? [{ id: 'whole', label: t('Choose a release for the whole series'), hint: t('Lists the packs that hold several seasons or the whole show (Complete Series, S01-S09), so you can pick one yourself.') }] : []),
    ...(!viewer ? [{ id: 'refresh', label: t('Refresh episodes'), hint: t('Fetches the episode list again, so new episodes, new seasons and changed air dates show up.') }] : []),
    ...(admin ? [{ id: 'rescan', label: t('Rescan files'), hint: t("Looks at the files on your disk again: a file that was deleted by hand makes its episode wanted again, a file that was renamed is found, and a video file you put in the show's folder goes on its episode.") }] : []),
    ...(admin ? [{ id: 'remove', label: t('Remove'), danger: true }] : []),
  ]
  function onManage(choice: string) {
    if (choice === 'complete') void searchComplete()
    else if (choice === 'whole') runSearch({ season: seasons.find(([s]) => s > 0)?.[0] ?? 1, complete: true, label: t('Complete series (packs)') })
    else if (choice === 'refresh') void refresh()
    else if (choice === 'rescan') void rescan()
    else if (choice === 'remove') void remove()
  }
  const diskBytes = sumBytes(series.episodes)
  const shownSeasons = missingOnly ? seasons.filter(([, eps]) => eps.some(isMissing)) : seasons

  // File actions of one episode, kept in its "more" menu so a long season is not a wall of buttons.
  const epChoices = (e: Episode, unaired: boolean): MenuChoice[] => [
    ...(admin && e.status !== 'downloading' && !(unaired && e.status === 'missing') ? [{ id: 'link', label: t('Link a file'), hint: t('Point this episode at a video file you choose') }] : []),
    ...(admin && e.status === 'downloaded' && e.filePath ? [{ id: 'unlink', label: t('Unlink file'), hint: t('Detach this episode from its file and keep the file on your disk') }] : []),
    ...(admin && e.status === 'downloaded' && e.filePath ? [{ id: 'delete', label: t('Delete file'), hint: t('Delete this episode’s file and keep the show'), danger: true }] : []),
  ]
  function onEpisodeMenu(choice: string, e: Episode) {
    if (choice === 'link') setLinking(e)
    else if (choice === 'unlink') void unlinkFile(e)
    else if (choice === 'delete') void deleteFiles({ episode: e })
  }

  return (
    <div>
      {series.copyOf ? (
        <div className="notice notice-info" style={{ marginBottom: 16 }}>
          {t('This is a second copy of the show, kept in another quality in the copies folder. Its episodes are looked for on their own.')}{' '}
          <Link to={`/series/${series.copyOf}`}>{t('Open the main show')}</Link>
        </div>
      ) : null}
      <TitleHero
        info={{
          ...(tv ?? {}),
          kind: 'tv',
          title: withNameTag(series.title, series.nameTag, series.year),
          year: series.year,
          posterUrl: series.posterUrl,
          overview: tv?.overview || series.overview,
          certification: tv?.contentRating,
          links: titleLinks('tv', series.tmdbId, tv?.imdbId, tv?.homepage),
          tmdbId: series.tmdbId,
          imdbId: tv?.imdbId,
          facts: [
            ...(creators.length ? [{ label: creators.length > 1 ? t('Creators') : t('Creator'), value: <PeopleLinks people={creators} /> }] : []),
            ...(series.showStatus ? [{ label: t('Status'), value: showStatusLabel(series.showStatus) }] : []),
            { label: t('Episodes'), value: t('{done} of {total} downloaded', { done: series.downloadedCount, total: series.episodeCount }) },
            ...(diskBytes > 0 ? [{ label: t('Size on disk'), value: formatBytes(diskBytes) }] : []),
            ...(nextText ? [{ label: t('Next episode'), value: nextText }] : []),
            ...(tv?.networks?.length ? [{ label: t('Network'), value: tv.networks.join(', ') }] : []),
            ...(tv?.studios?.length ? [{ label: tv.studios.length > 1 ? t('Studios') : t('Studio'), value: tv.studios.slice(0, 3).join(', ') }] : []),
          ],
        }}
        status={
          <span className={`state-tag st-${state.key}`} title={state.hint}>
            <Icon name={state.icon} size={13} /> {state.label}
          </span>
        }
        actions={
          <>
            {series.downloadedCount > 0 && <WatchLinks tmdbId={series.tmdbId} kind="tv" />}
            {canManage && (
              <span className="btn-tip">
                <button className={series.downloadedCount > 0 ? 'btn-with-icon' : 'primary btn-with-icon'} onClick={() => searchNow()} disabled={searchingNow || searchingComplete}>
                  <Icon name="search" size={16} /> {searchingNow ? t('Searching…') : t('Find missing episodes')}
                </button>
                <InfoTip text={t('Searches your indexers right now for the episodes that are still missing, even if the show is not monitored. To search one season or one episode, use the buttons further down.')} />
              </span>
            )}
            {manageChoices.length > 0 && <ActionMenu label={t('Manage')} icon="sliders" choices={manageChoices} onPick={onManage} disabled={refreshing || rescanning || searchingComplete} />}
          </>
        }
      >
        <div className="title-controls">
          <Switch checked={series.monitored} onChange={toggleSeries} disabled={!canManage} label={<span className="has-tip">{t('Monitored')}<InfoTip text={t('Mediarium keeps searching for the episodes of this show that are monitored and missing. Switch it off to leave the show alone; files you already have stay where they are.')} /></span>} description={[monitoring.text + '.', series.monitored ? t('Keeps looking for missing episodes.') : t('Not looking for missing episodes. Files you already have stay where they are.'), monitoring.detail].filter(Boolean).join(' ')} />
          <ProfilePicker kind="series" itemId={seriesId} onMoved={load}>
            <TitleTags kind="tv" id={seriesId} />
          </ProfilePicker>
          {canManage && <MonitorModePicker id={seriesId} onDone={load} />}
          {canManage && <SeriesTypePicker id={seriesId} value={series.seriesType ?? 'standard'} onChange={(type) => setSeries((cur) => (cur ? { ...cur, seriesType: type } : cur))} />}
          {canManage && series.seriesType !== 'anime' && !series.copyOf && (
            <EpisodeOrderPicker id={seriesId} value={series.episodeOrder ?? 'tmdb'} hasKey={series.thetvdbKey === true} onChanged={(order) => { setSeries((cur) => (cur ? { ...cur, episodeOrder: order } : cur)); load() }} />
          )}
        </div>
        {admin && series.folderPath && (
          <FolderLine path={series.folderPath} kind="series">
            <button type="button" className="btn-sm btn-with-icon" onClick={() => setChangingFolder(true)}>
              <Icon name="folder" size={14} /> {t('Change folder')}
            </button>
          </FolderLine>
        )}
        {admin && originText(series.origin) && <p className="added-by">{originText(series.origin)}</p>}
        {changingFolder && <LocateDialog kind="series" id={seriesId} start={series.folderPath} onClose={() => setChangingFolder(false)} onDone={load} />}
        {linking && (
          <LocateDialog
            kind="episode"
            id={linking.id}
            label={linking.season === 0 ? t('Special {n}', { n: linking.episode }) : `S${String(linking.season).padStart(2, '0')}E${String(linking.episode).padStart(2, '0')}`}
            start={series.folderPath}
            onClose={() => setLinking(null)}
            onDone={load}
          />
        )}
        <WatchedLine kind="tv" id={seriesId} />
      </TitleHero>

      {error && <p className="error-text">{error}</p>}
      {message && <p className="badge downloaded">{message}</p>}

      {target && (
        <section ref={releasesRef} className="card" style={{ marginBottom: 24, scrollMarginTop: 80 }}>
          <h2>{t('Releases for {target}', { target: target.label })}</h2>
          <CustomSearch key={target.label} busy={searching} onSearch={(q) => runSearch(target, q)} />
          {searching && <p>{t('Looking for releases…')}</p>}
          {results !== null && <ReleaseNotice sources={answered.sources} unanswered={answered.unanswered} warnings={answered.warnings} searched={answered.searched} filtered={answered.filtered} results={results.length} />}
          {!searching && (results === null || results.length === 0) && (
            <button className="btn-sm" onClick={() => setTarget(null)}>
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
          {results !== null && results.length > 0 && (
            <ReleaseTable results={results} searched={answered.searched} grabbing={grabbing} onGrab={(r) => void grab(r)} showPackBadge onClose={() => setTarget(null)} />
          )}
        </section>
      )}

      {seasons.length > 0 && (
        <div className="season-bar">
          <div className="chip-row" role="group" aria-label={t('Seasons')}>
            {seasons.map(([season, eps]) => (
              <button
                key={season}
                className={`chip${isOpen(season) ? ' active' : ''}`}
                onClick={() => {
                  setOpenSeasons((o) => ({ ...o, [season]: true }))
                  requestAnimationFrame(() => document.getElementById(`season-${season}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' }))
                }}
              >
                {season === 0 ? t('Specials') : t('Season {n}', { n: season })}
                {eps.some((e) => isMissing(e) && e.monitored) && <span className="dot-missing" aria-label={t('has missing episodes')} />}
              </button>
            ))}
          </div>
          <div className="season-bar-actions">
            <label className="inline-field">
              <input type="checkbox" checked={missingOnly} onChange={(e) => setMissingOnly(e.target.checked)} />
              {t('Missing episodes only')}
              <InfoTip text={t('Shows only the episodes that have aired and are not downloaded yet.')} />
            </label>
            <label className="inline-field">
              {t('Seasons on this page')}
              <select value={seasonsMode} onChange={(e) => chooseSeasonsMode(e.target.value as SeasonsOpen)} aria-label={t('Seasons on this page')}>
                <option value="collapsed">{t('Collapsed')}</option>
                <option value="latest">{t('Latest season open')}</option>
                <option value="all">{t('All open')}</option>
              </select>
              <InfoTip text={t('Which seasons are open when you visit a show. Open all and Close all change the page right now. Your choice is kept in this browser.')} />
            </label>
            <button className="btn-sm" onClick={() => setOpenSeasons(Object.fromEntries(seasons.map(([s]) => [s, true])))}>
              {t('Open all')}
            </button>
            <button className="btn-sm" onClick={() => setOpenSeasons(Object.fromEntries(seasons.map(([s]) => [s, false])))}>
              {t('Close all')}
            </button>
          </div>
        </div>
      )}
      {missingOnly && shownSeasons.length === 0 && <p style={{ color: 'var(--text-dim)' }}>{t('No episodes that have aired are missing.')}</p>}

      {shownSeasons.map(([season, allEps]) => {
        const eps = missingOnly ? allEps.filter(isMissing) : allEps
        const done = allEps.filter((e) => e.status === 'downloaded').length
        const open = missingOnly || isOpen(season)
        const airedCount = allEps.filter(hasAired).length
        const status = seasonStatus(allEps, hasAired)
        return (
          <section key={season} id={`season-${season}`} style={{ marginBottom: open ? 28 : 12, scrollMarginTop: 80 }}>
            <div className="season-head">
              <div className="sh-name">
                <h2>
                  <button className="season-toggle" aria-expanded={open} onClick={() => setOpenSeasons((o) => ({ ...o, [season]: !open }))}>
                    <Icon name={open ? 'chevron-down' : 'chevron-right'} size={18} />
                    {season === 0 ? t('Specials') : t('Season {n}', { n: season })}
                  </button>
                </h2>
                {season === 0 && <InfoTip text={t("Specials aren't looked for until you tick them. Each one is searched on its own, by S00E number and by its title.")} />}
              </div>
              <div className="sh-meter">
                <span className="sh-bar" aria-hidden="true">
                  <span className="sh-aired" style={{ width: `${(airedCount / allEps.length) * 100}%` }} />
                  <span className="sh-done" style={{ width: `${(done / allEps.length) * 100}%` }} />
                </span>
                <span className="sh-count">
                  {done} / {allEps.length}
                </span>
              </div>
              <span className={`badge sh-status ${status.kind === 'complete' ? 'downloaded' : status.kind === 'missing' ? 'missing' : 'st-quiet'}`}>{status.text}</span>
              <div className="sh-tools">
                <span className="sh-size" title={t('Size on disk')}>
                  {allEps.some((e) => e.sizeBytes) ? formatBytes(allEps.reduce((n, e) => n + (e.sizeBytes ?? 0), 0)) : ''}
                </span>
                {season === 0 ? (
                  <span />
                ) : (
                  <label className="tick-label">
                    <input type="checkbox" className="tick" checked={allEps.every((e) => e.monitored)} disabled={!canManage} onChange={(e) => toggleSeason(season, e.target.checked)} />
                    {t('Monitored')}
                  </label>
                )}
                <div className="sh-actions">
                  {season > 0 && canReleases && (
                    <button className="btn-sm" onClick={() => runSearch({ season, label: t('Season {n} (packs)', { n: season }) })} title={t('Lists the releases found for this whole season, season packs included, so you can pick one yourself.')}>
                      {t('Choose a release')}
                    </button>
                  )}
                  {season > 0 && canManage && status.missing > 0 && (
                    <button className="btn-sm" onClick={() => searchNow({ season })} disabled={searchingNow} title={t("Searches your indexers right now for this season's missing episodes and downloads what it finds. The rest of the show is left alone.")}>
                      {t('Find missing')}
                    </button>
                  )}
                  {season > 0 && admin && allEps.some((e) => e.status === 'downloaded' && e.filePath) && (
                    <ActionMenu iconOnly label={t('More')} choices={[{ id: 'delete', label: t('Delete files'), hint: t('Delete the files of this season and keep the show'), danger: true }]} onPick={() => void deleteFiles({ season })} />
                  )}
                </div>
              </div>
            </div>
            {open && <table className="ep-table" style={{ marginTop: 8 }}>
              <thead>
                <tr>
                  <th style={{ width: 32 }}>
                    <span className="sr-only">{t('Monitored')}</span>
                  </th>
                  <th style={{ width: 48 }}>#</th>
                  <th>{t('Title')}</th>
                  <th>{t('Air date')}</th>
                  <th>{t('Status')}</th>
                  <th>{t('Quality')}</th>
                  <th>{t('Size')}</th>
                  <th>
                    <span className="sr-only">{t('Actions')}</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {eps.map((e) => {
                  const unaired = !hasAired(e)
                  return (
                    <Fragment key={e.id}>
                    <tr>
                      <td>
                        <input
                          type="checkbox"
                          className="tick"
                          checked={e.monitored}
                          disabled={!canManage}
                          onChange={(ev) => toggleEpisode(e.id, ev.target.checked)}
                          aria-label={season === 0 ? t('Look for special {n}', { n: e.episode }) : t('Monitor episode {n}', { n: e.episode })}
                        />
                      </td>
                      <td>{e.episode}</td>
                      <td>
                        {e.title || <span style={{ color: 'var(--text-dim)' }}>{t('TBA')}</span>}
                        {e.status === 'downloaded' && <FileChips info={e.fileInfo} className="compact" />}
                        {e.status === 'downloaded' && <ShortFile compact note={e.shortFile} onRedo={admin ? () => void redoShortFile(e) : undefined} />}
                        {e.status === 'downloaded' && e.filePath && canManage && (
                          <ReleaseGroupEdit
                            compact
                            group={e.releaseGroup ?? ''}
                            save={async (g) => {
                              const r = await api.setEpisodeReleaseGroup(e.id, g)
                              toast.success(r.renamed ? t('Saved. The file was renamed.') : t('Saved.'))
                              load()
                            }}
                          />
                        )}
                      </td>
                      <td style={{ color: 'var(--text-dim)' }}>{e.airDate ? dayLabel(e.airDate) : '—'}</td>
                      <td>
                        {e.status === 'missing' && unaired ? (
                          <span className="badge">{t('unaired')}</span>
                        ) : (
                          <span className={`badge ${e.status}`}>{EP_STATUS[e.status] ?? e.status}</span>
                        )}
                      </td>
                      <td>{qualityText(e.quality)}</td>
                      <td style={{ color: 'var(--text-dim)', whiteSpace: 'nowrap' }}>{e.sizeBytes ? formatBytes(e.sizeBytes) : '—'}</td>
                      <td>
                        <div className="ep-actions">
                          {canReleases && (
                            <button
                              className="btn-sm"
                              disabled={unaired && e.status === 'missing'}
                              onClick={() => runSearch({ season, episode: e.episode, label: season === 0 ? t('Special: {title}', { title: e.title || `S00E${String(e.episode).padStart(2, '0')}` }) : `S${String(season).padStart(2, '0')}E${String(e.episode).padStart(2, '0')}` })}
                            >
                              {t('Choose a release')}
                            </button>
                          )}
                          {subtitlesOn && e.status === 'downloaded' && can(me, 'subtitles') && (
                            <button className="btn-sm" onClick={() => setSubsOpen(subsOpen === e.id ? null : e.id)}>
                              {t('Subtitles')}
                            </button>
                          )}
                          {epChoices(e, unaired).length > 0 && (
                            <ActionMenu iconOnly label={t('More')} choices={epChoices(e, unaired)} onPick={(c) => onEpisodeMenu(c, e)} />
                          )}
                        </div>
                      </td>
                    </tr>
                    {subtitlesOn && subsOpen === e.id && (
                      <tr>
                        <td colSpan={8}>
                          <SubtitlesPanel kind="episode" id={e.id} />
                        </td>
                      </tr>
                    )}
                    </Fragment>
                  )
                })}

              </tbody>
            </table>}
          </section>
        )
      })}

      {canManage && <NumberingCard id={seriesId} seriesType={series.seriesType ?? 'standard'} seasons={seasons.map(([s]) => s).filter((s) => s > 0)} monitored={series.monitored} onRescanned={load} />}

      <CastCard cast={tv?.cast ?? []} />

      {!series.copyOf && <TitleRequestActions kind="tv" tmdbId={series.tmdbId} libraryId={series.id} title={series.title} />}
      {!series.copyOf && <CopiesCard kind="series" id={series.id} admin={admin} />}

      <details className="card files-card" style={{ marginBottom: 24 }}>
        <summary>
          <h2 style={{ margin: 0, display: 'inline' }}>{t('What happened')}</h2>
        </summary>
        <div style={{ marginTop: 14 }}>
          <TitleEvents kind="series" id={series.id} />
        </div>
      </details>

      {series.downloadedCount > 0 && (
        <details className="card files-card" style={{ marginBottom: 24 }}>
          <summary>
            <h2 style={{ margin: 0, display: 'inline' }}>{t('Files on disk')}</h2>
          </summary>
          <div style={{ marginTop: 14 }}>
            <FilesPanel kind="series" id={series.id} />
          </div>
        </details>
      )}

      {series.downloadedCount > 0 && !subtitlesOn && <SubtitlesOffNote />}
    </div>
  )
}

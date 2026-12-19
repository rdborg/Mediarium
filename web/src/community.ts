// People whose ideas and bug reports shaped Mediarium, shown on the About
// and credits page and kept in step with docs/community.md and the
// changelog. Newest first within each person; add new people at the end.
import { t } from './i18n.ts'

export interface Helper {
  name: string
  where: 'Reddit' | 'GitHub' | 'In-app report'
  href: string // '' for someone who wrote from inside the app, with no profile to link
  ideas: string[]
}

const reddit = (name: string) => `https://www.reddit.com/user/${name}`
const github = (name: string) => `https://github.com/${name}`

export function helpers(): Helper[] {
  return [
    { name: 'ShuanYu', where: 'Reddit', href: reddit('ShuanYu'), ideas: [t('Different quality profiles for movies and TV, and finding missing episodes one season at a time')] },
    { name: 'troelsdk', where: 'Reddit', href: reddit('troelsdk'), ideas: [t('Finding that the Sonarr-compatible episode list ignored the season asked for')] },
    { name: 'Embyverse', where: 'Reddit', href: reddit('Embyverse'), ideas: [t('Custom formats with TRaSH Guides import'), t('Keeping two qualities of one title')] },
    {
      name: '12_nick_12',
      where: 'Reddit',
      href: reddit('12_nick_12'),
      ideas: [t('Never download season packs'), t('A webhook for media servers without their own support'), t('Connecting apps made for Radarr, Sonarr and Lidarr')],
    },
    { name: 'paulojf', where: 'Reddit', href: reddit('paulojf'), ideas: [t('Real-Debrid and TorBox')] },
    { name: 'evilpig', where: 'Reddit', href: reddit('evilpig'), ideas: [t('Real-Debrid and TorBox')] },
    { name: 'this_for_loona', where: 'Reddit', href: reddit('this_for_loona'), ideas: [t('Sending traffic through a proxy')] },
    { name: 'FilesFromTheVoid', where: 'Reddit', href: reddit('FilesFromTheVoid'), ideas: [t('Keeping quality settings simple, with bad releases skipped out of the box')] },
    { name: 'Wolfspider_79', where: 'Reddit', href: reddit('Wolfspider_79'), ideas: [t('Stop monitoring once a title is complete'), t('A live connection with Seerr')] },
    { name: 'Wiwer', where: 'Reddit', href: reddit('Wiwer'), ideas: [t('Repairing releases posted with random file names'), t('Checking folders can be written before downloading'), t('Searching right away after switching to a higher quality')] },
    { name: 'Dry_Register_5812', where: 'Reddit', href: reddit('Dry_Register_5812'), ideas: [t('Cinema recordings named HDCAMRip slipping past a WEB-DL only profile')] },
    { name: 'goneturbo', where: 'GitHub', href: github('goneturbo'), ideas: [t('WireGuard configs that name the server by host name')] },
    { name: 'Hoopes80', where: 'GitHub', href: github('Hoopes80'), ideas: [t('Clearer errors when importing through Cloudflare'), t('Finding shows with an apostrophe in their name'), t('A Usenet indexer that turns Mediarium away with a Cloudflare page')] },
    { name: 'Big_Dragonfruit9719', where: 'Reddit', href: reddit('Big_Dragonfruit9719'), ideas: [t('Torrents with UDP trackers crashing while the VPN is on')] },
    { name: 'SarSha', where: 'Reddit', href: reddit('SarSha'), ideas: [t('More subtitle sources')] },
    { name: 'userkbmsr-png', where: 'GitHub', href: github('userkbmsr-png'), ideas: [t('Subtitles from subs.ro and other sites, through add-ons')] },
    { name: 'msholly', where: 'GitHub', href: github('msholly'), ideas: [t('Adding a media server by pasting the address from the browser')] },
    { name: 'TryToTilt', where: 'GitHub', href: github('TryToTilt'), ideas: [t('Repairing Usenet releases that come with only PAR2 recovery volumes'), t('A speed schedule, a weekly summary and a page-turn animation in the reader, ideas from their fork')] },
    { name: 'DerGlordon', where: 'Reddit', href: reddit('DerGlordon'), ideas: [t('A custom format condition for the original language of a film or show')] },
    { name: 'bevinduplessis', where: 'GitHub', href: github('bevinduplessis'), ideas: [t("Finding that a SABnzbd job saved as a single file wasn't removed after import")] },
    { name: 'xrandallx1', where: 'GitHub', href: github('xrandallx1'), ideas: [t('Silo as a media server'), t('IPTorrents as a built-in site'), t("Removing a SABnzbd job's files after import"), t("Silo's current API")] },
    { name: 'DFlexy', where: 'GitHub', href: github('DFlexy'), ideas: [t('Mediarium in Brazilian Portuguese'), t('Adding your own indexer definition files'), t('Waiting longer for slow Prowlarr feeds'), t('The import explanations in your language')] },
    { name: 'FACM-PF', where: 'GitHub', href: github('FACM-PF'), ideas: [t('Mediarium in European Portuguese')] },
    { name: 'PauloJf', where: 'GitHub', href: github('PauloJf'), ideas: [t('The WireGuard preshared key and pasting a whole config'), t('qBittorrent-compatible download clients'), t('Sorting and filtering the release lists, trailers in a pop-up, subtitles in the player and more detail on downloads'), t('Kobo sync and an OPDS catalogue for books')] },
    { name: 'joshpennington', where: 'Reddit', href: reddit('joshpennington'), ideas: [t('More than one folder per kind of media')] },
    { name: 'blind0wl', where: 'GitHub', href: github('blind0wl'), ideas: [t('A Download clients tab with what the clients are doing'), t('Choosing when to give up on a stalled torrent'), t('Torrent links from Prowlarr that redirect to a magnet link, written as a pull request'), t('Blocklisting a release Real-Debrid refuses, written as a pull request')] },
    { name: '12nick12', where: 'GitHub', href: github('12nick12'), ideas: [t('Password-protected downloads'), t('Sending a download to the front of the line, picking several downloads at once and starting newer releases first')] },
    { name: 'jdamner', where: 'GitHub', href: github('jdamner'), ideas: [t('Keeping settings in one file for git or a script')] },
    { name: 'anguyen1776', where: 'GitHub', href: github('anguyen1776'), ideas: [t('Different quality profiles for movies and TV, and finding missing episodes one season at a time')] },
    { name: 'varnakube', where: 'GitHub', href: github('varnakube'), ideas: [t('Picking a book by hand when it is not found during an import'), t("Setting a book's cover by hand")] },
    { name: 'SanketBaraiya', where: 'GitHub', href: github('SanketBaraiya'), ideas: [t('Importing anime that is numbered by TheTVDB seasons, such as One Piece'), t('Knaben as a built-in site'), t('Music search by album and song, and Soulseek through slskd'), t('One music search for artists, albums and songs, and adding just one song'), t('Music and channel downloads through yt-dlp'), t('Searching for a pack of the complete series of a show that has ended'), t('Showing the built-in downloaders to phone apps such as nzb360 as SABnzbd and qBittorrent'), t('Indexers that follow a site when it moves to a new address'), t('Unlinking a file from an episode or movie'), t('Keeping an indexer for hand searches only'), t('Waiting for a whole season, then taking the pack')] },
    { name: 'nexus4004', where: 'GitHub', href: github('nexus4004'), ideas: [t("Showing the folder where a title's files go"), t('Pointing a title at a file or folder you renamed'), t('Subtitles in Croatian and Serbian'), t('Filtering the Library by the folder a title is kept in'), t('Rescanning a movie that has no file'), t('Library entries in the left menu'), t('The busy message as a small notice in the corner'), t('Preferring a season pack once a season has ended'), t('Importing your Simkl lists'), t('The total speed and what is left in each download client'), t('The service a subtitle came from, shown in Activity'), t('Usenet releases posted without file names'), t('How much each Usenet provider and indexer delivered'), t("Finding that the calendar's More list was hard to read on greyed days"), t('A history for each import list'), t('Comparing the file you have with a new release before replacing it')] },
    { name: 'cknickl', where: 'GitHub', href: github('cknickl'), ideas: [t("Recognising an archive that was saved under a video's name")] },
    { name: 'rdehuyss', where: 'GitHub', href: github('rdehuyss'), ideas: [t('Letting an assistant pick releases and start downloads through MCP')] },
    { name: 'Jisevind', where: 'GitHub', href: github('Jisevind'), ideas: [t('Keeping the original file names')] },
    { name: 'franciscojnneto', where: 'GitHub', href: github('franciscojnneto'), ideas: [t('Pages for cast and crew')] },
    { name: 'Bayharbourbutcher1', where: 'GitHub', href: github('Bayharbourbutcher1'), ideas: [t('Sending the seeding rules to an outside torrent client'), t('Downloaders that copy SABnzbd, such as AltMount, that would not add')] },
    { name: 'mirisbowring', where: 'GitHub', href: github('mirisbowring'), ideas: [t('Replacing a movie with a smaller version'), t('Searching under another title of a movie or show, such as the German one'), t('Extra categories'), t('The category shown under each book release'), t('Episode by episode meaning one episode at a time'), t('Searching titles with umlauts in both spellings'), t('A search box in Choose a release for your own words'), t('Notices on phones covering the buttons'), t('RSS feeds as import lists, with downloads from them'), t('Filling in shows from TheTVDB when TMDB is missing seasons'), t('Showing where each title and download came from'), t('Blocking a release for one title only'), t('Picking a range of downloads with Shift'), t('A My Stats page with your requests and what you added'), t('A grab limit per indexer'), t('A Download button on files'), t('The Manage menu on a title page covered by the text under it')] },
    { name: 'spamoom', where: 'GitHub', href: github('spamoom'), ideas: [t('Sending indexer traffic through the VPN, with the code to do it')] },
    { name: 'acortespr06', where: 'GitHub', href: github('acortespr06'), ideas: [t('Transmission as a download client')] },
    { name: 'MrBanditt', where: 'GitHub', href: github('MrBanditt'), ideas: [t('Ended and continuing shows, file sizes for episodes and seasons, an age column in the release list, a TMDB link on title pages and sorting titles without “The”')] },
    { name: 'barnetfan', where: 'Reddit', href: reddit('barnetfan'), ideas: [t('Telling apart two artists with the same name when scanning your music folder')] },
    { name: 'thegliffy', where: 'GitHub', href: github('thegliffy'), ideas: [t('Audiobooks that are on Audible but not on Open Library'), t('Books with accents in their names'), t('Running the books that were not found again')] },
    {
      name: 'Apostol6',
      where: 'GitHub',
      href: github('Apostol6'),
      ideas: [t('Toloka.to as a built-in site'), t('Prowlarr feed addresses that end in /api'), t('Sites that write dates in their own way'), t('Torrent sites from Prowlarr added as Usenet'), t('Titles and descriptions in your language')],
    },
    { name: 'Marty-SK', where: 'GitHub', href: github('Marty-SK'), ideas: [t('Seeing whether the VPN really passes traffic, with a Test button')] },
    { name: 'memnos', where: 'GitHub', href: github('memnos'), ideas: [t('Naming new movie and show folders and files in the info language, written as a pull request'), t('Sending UDP trackers and DHT through the built-in VPN, written as a pull request'), t('Hardcover covers in book search, written as a pull request'), t('Showing library titles and posters in the info language, written as a pull request'), t('Asking Google Books for a missing book cover or description, written as a pull request'), t('Keeping a Google Books cover and description that were dropped, written as a pull request'), t('Skipping tracker addresses the torrent client cannot use, written as a pull request')] },
    { name: 'Joshuancsu', where: 'Reddit', href: reddit('Joshuancsu'), ideas: [t('Saying why a torrent was given up')] },
    { name: 'jasonmackie76', where: 'GitHub', href: github('jasonmackie76'), ideas: [t("Choosing where each indexer's torrents go")] },
    { name: 'okuegow', where: 'GitHub', href: github('okuegow'), ideas: [t('An album folder linked to a single with the same name')] },
    { name: 'KpiclhU', where: 'GitHub', href: github('KpiclhU'), ideas: [t('Decypharr not signing in again, with the fix')] },
    { name: 'nikoxp', where: 'GitHub', href: github('nikoxp'), ideas: [t('A Chinese translation of the app')] },
    { name: 'MHMDGSD', where: 'Reddit', href: reddit('MHMDGSD'), ideas: [t('Marking freeleech torrents in the release list, with a Freeleech only filter'), t('A link from each release to its page on the tracker'), t('Choosing once whether adding a title monitors it and starts a search')] },
    { name: 'wivaku', where: 'GitHub', href: github('wivaku'), ideas: [t('Hiding what you already stream on Discover')] },
    { name: 'Speedymr01', where: 'GitHub', href: github('Speedymr01'), ideas: [t('Sorting the downloads on the Activity page'), t('A box of what finished since you last looked'), t('Sorting the downloads by the number of peers')] },
    { name: 'maemohim', where: 'GitHub', href: github('maemohim'), ideas: [t('Persian subtitles')] },
    { name: 'samuelhalff', where: 'GitHub', href: github('samuelhalff'), ideas: [t('A crash when an assistant searches for a show'), t('A crash when a VPN is deactivated')] },
    { name: 'PotentCricket', where: 'GitHub', href: github('PotentCricket'), ideas: [t('Deleting a file from cleanup apps such as Maintainerr')] },
    { name: 'Yshuro', where: 'GitHub', href: github('Yshuro'), ideas: [t('A fix for the crash when an assistant searches for a show, written as a pull request')] },
    { name: 'andyburri', where: 'GitHub', href: github('andyburri'), ideas: [t('A grab with your own numbering that would not start'), t('Custom headers on webhook notifications')] },
    { name: 'balkie31', where: 'GitHub', href: github('balkie31'), ideas: [t('The Arrmatey app opening the show list')] },
    { name: 'JCQuintas', where: 'GitHub', href: github('JCQuintas'), ideas: [t("A clear Watch button on a title's page"), t('Manual searches that keep what the fast indexers found when one is slow'), t('The movie status and episodes airing today on the title pages'), t('A full review of the title pages: the top, the season and episode lists, the panels below and the shared buttons')] },
    { name: 'Salih800', where: 'GitHub', href: github('Salih800'), ideas: [t('Renaming existing files from the release they came from'), t('Naming files from the details read from the file'), t('Reading a season pack named S01 S05 as five seasons'), t('Adding a whole-series pack by hand'), t('Custom format scores deciding between releases of the same quality')] },
    { name: 'sammcf', where: 'GitHub', href: github('sammcf'), ideas: [t('Custom format size conditions that never matched')] },
    { name: 'BB-BenBridges', where: 'GitHub', href: github('BB-BenBridges'), ideas: [t("Steven Lu's popular movies as an import list")] },
    { name: 'richdog66', where: 'GitHub', href: github('richdog66'), ideas: [t('Extra search names that ignored the by-air-date numbering')] },
    { name: 'nar10z', where: 'GitHub', href: github('nar10z'), ideas: [t('Season packs on Russian trackers')] },
    { name: 'brezinajn', where: 'GitHub', href: github('brezinajn'), ideas: [t('The compatible queue lists ignoring the movie and show filters')] },
    { name: 'scarzxx', where: 'GitHub', href: github('scarzxx'), ideas: [t('The indexer Test that found nothing on TreZzoR')] },
    { name: 'koendevries', where: 'GitHub', href: github('koendevries'), ideas: [t('Keeping a few episodes ahead of what you watch')] },
    { name: 'Andrey', where: 'In-app report', href: '', ideas: [t('Searching titles in your own language')] },
    { name: 'CodedNil', where: 'GitHub', href: github('CodedNil'), ideas: [t('Seeding from the library after an import')] },
    { name: 'LunchboxLingo', where: 'In-app report', href: '', ideas: [t("Opening a book's page before adding it")] },
    { name: 'Marco', where: 'In-app report', href: '', ideas: [t('Filing books in a folder per series, under the author'), t('Sorting the book library by series')] },
    { name: 'kryptamine', where: 'GitHub', href: github('kryptamine'), ideas: [t('Fixing the Manage menu on title pages, written as a pull request')] },
    { name: 'knabach-png', where: 'GitHub', href: github('knabach-png'), ideas: [t('NZBIndex asking for an API key it does not need')] },
    { name: 'eduvhc', where: 'GitHub', href: github('eduvhc'), ideas: [t('Making the first administrator from environment variables, written as a pull request')] },
  ]
}

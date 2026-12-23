# Quality profiles

A quality profile decides which releases Mediarium may download for a movie or show, and when it stops looking for something better. (A release is one downloadable copy of a title, for example a 1080p Bluray encode.) Every title uses the **default profile** unless you give it a profile of its own. To change the default, press **Make default for movies** in **Settings > Finding releases > Quality** (or send `defaultProfileId` in `PUT /api/settings`). To change the profile of one title, use its page.

Shows can have a default of their own. Press **Make default for TV** on a profile (or send `defaultTvProfileId` in `PUT /api/settings`). Every show with no profile of its own then uses that profile. Movies keep the movie default. Until you set a TV default, shows use the movie default. **Use the movie default for TV** (or `defaultTvProfileId: 0`) goes back to that. The add-title window, the profile picker of a title and the Library list all show the default that fits the title. You cannot delete a profile that is the default for movies or for TV.

Do you want automatic quality upgrades? Each profile has its own **Keep looking for better versions after it is downloaded** switch and a quality where it stops. Both are on this page (**Settings > Finding releases > Quality**). When Mediarium searches, and what a new title starts with, is under [Automatic searching](#automatic-searching). The settings search (`Ctrl+K`) finds both when you type *automatic quality upgrades*, *upgrade* or *better quality*.

A profile has:

- **Accepted qualities**: the quality tiers it accepts, such as `WEBDL-1080p` or `Bluray-2160p`. A release in any other tier is skipped.
- **Stop upgrading once this quality is reached** (the *cutoff*): when a title has a file at or above this tier, Mediarium stops searching for upgrades.
- Optional **Quality order and groups**: rank the qualities your way, and put several in a group that counts as one rank (see [Quality order and groups](#quality-order-and-groups) below). Without it, Mediarium uses the usual order.
- **Keep looking for better versions after it is downloaded** (shown as *Better versions* in the list, `upgradeAllowed` in the API): Mediarium keeps searching for a better allowed release for a title with a file below the cutoff. When this is off, Mediarium keeps the first acceptable release. A new profile starts with it off. On a new install, the profile that you pick in the setup wizard gets it switched on, unless you switch **Keep looking for better versions** off there.
- Optional **Release restrictions & preferred terms**: words that a release name must contain (at least one of them), words that it must not contain (none of them), and preferred words with a score. Write one term per line. Mediarium matches a term anywhere in the release name. Capital letters do not matter, and dots and dashes count as spaces.
- Optional fallback profiles (**If nothing is found at this quality, also try**): other profiles to try, in order, when this profile accepts nothing that Mediarium found (see below).
- **Skip bad releases** (`skipBadReleases`) is on unless you switch it off. It leaves out releases that are poor to watch at home, so you get good downloads without extra setup. These are whole Blu-ray discs (BDMV, BD50, "COMPLETE BLURAY"), 3D releases (SBS, OU, MVC), upscaled copies, subtitles burned into the picture (HC, HARDSUB, KORSUB) and groups known for poor re-encodes (YIFY/YTS, aXXo and a few others). Between two releases of the same quality, it prefers the fixed release of a group (PROPER, REPACK). When the same release name was uploaded more than once, an automatic search takes the newest upload. A copy on another indexer must be posted at least two hours later to count as a new upload. So Mediarium does not mistake one release on two indexers for a repost. The release lists show every upload. In interactive search (the manual search list), a release that was left out says why, for example "is a 3D release, which "Skip bad releases" leaves out". You can still grab it by hand.
- **Never download season packs** (`noSeasonPacks`): Mediarium skips whole-season releases, so it fetches TV episodes one by one even when a full season is out. Off by default.
- **Custom format score before quality order** (`scoreBeforeSubQuality`): off by default. Inside one quality, or one quality group that you made, Mediarium normally prefers the better built-in quality first (Bluray over WEBDL, for example). It uses the score only when those are equal. With this switch on, the score comes first. The built-in quality then decides only between releases with equal scores, as in Radarr and Sonarr. See [How a release is chosen](#how-a-release-is-chosen).
- Optional **Custom format scores**: a score for each custom format, a minimum score and an upgrade-until score (see [Custom formats](#custom-formats) below). They are hidden until you switch on **Show advanced options**.

![The Quality page with the table of quality profiles and the fallback order for the default profile below it](images/settings-quality.png)

*Settings > Finding releases > Quality: the profiles come first, each with its qualities, where it stops upgrading, and Edit, Make default and Delete. The default profile's fallback order sits below the list.*

![Editing a profile: name, accepted qualities, where to stop upgrading, better versions switch and fallback profiles](images/quality-editor.png)

*Edit on a profile opens this form above the list.*

## Moving a title to a lower profile

When you give a title a lower profile (for example 4K down to 1080p), Mediarium changes what it accepts from then on. It does not touch the file that you already have, and it never searches for a smaller one by itself. A 4K file on a 1080p profile counts as above the cutoff, so Mediarium leaves it alone. Radarr and Sonarr work in the same way.

To shrink a movie you already have, use **Replace with a smaller version** on its page (or on a selection in the Library, see [Selecting many titles](library.md#selecting-many-titles)):

1. Give the movie the profile you want, for example 1080p.
2. Press **Replace with a smaller version**. A question names the file you have and its size.
3. Mediarium searches your indexers for the best release that the current profile of the movie accepts, that is not a higher quality than your file, and that is at least a tenth smaller. If it finds one, it downloads it like any other release.
4. Mediarium removes the old file only after the new file is downloaded and in your library. If it finds nothing suitable, or the download fails, your old file stays and the movie stays downloaded. Mediarium deletes nothing first.

The new file goes through the usual import, so the setting **If a file already exists** (Settings > Library and files > File names and importing) applies to the name of the new file. If the file of the movie changed while the download was running, Mediarium removes nothing. TV shows have no such button yet. If you change the profile, Mediarium looks again for the episodes that are below it, but it leaves a file above the profile alone.

The same thing through the API: `POST /api/movies/{id}/replace-smaller` for one movie, and `POST /api/library/bulk/replace-smaller` with `{"items": [{"kind": "movie", "id": 1}]}` for a selection (administrators, at most 25 at a time).

## The built-in presets

Mediarium comes with five presets. They are loosely based on the recommendations of the [TRaSH Guides](https://trash-guides.info/) (community-written advice on quality settings for Radarr and Sonarr). All five are stored with better versions off, so Mediarium downloads a title once and then leaves it alone. The exception is a new install: the **Keep looking for better versions** switch in the setup wizard is on at first, and it turns the option on for the profile that you pick. The cutoff in the table is where a profile stops if you switch better versions on. The table lists the presets from lowest to best, with Any last.

| Preset | Allowed qualities | Cutoff | Good for |
|---|---|---|---|
| **Cinema recordings** | CAM/TeleSync only | CAM/TeleSync | a film that is still only in cinemas |
| **720p** | HDTV-720p, WEBDL-720p, Bluray-720p | Bluray-720p | small screens, little storage or slow connections |
| **1080p** (default) | HDTV-1080p, WEBDL-1080p, Bluray-1080p | Bluray-1080p | most people |
| **4K & over** | WEBDL-2160p, Bluray-2160p, Remux-2160p | Bluray-2160p | 4K screens with plenty of storage |
| **Any** | every recognised tier, from SDTV and DVD up to Remux-2160p | Bluray-1080p | getting *something* for rare or old titles |

Good to know:

- **Each resolution preset takes only its own resolution.** 1080p never settles for 720p, and 4K & over never settles for 1080p. A title with no release at that resolution waits until one appears. Use **Any** (or your own profile) for titles that may never get one.
- **1080p** does not include **Remux-1080p**. A remux is an untouched copy of the disc video, often 20 to 40 GB per movie. That is several times the size of a Bluray encode, which looks the same on most screens. For remuxes, make your own profile.
- **4K & over** has a Bluray-2160p cutoff. So Mediarium downloads a 4K remux only when it is the best release it found. It does not hunt for it as an upgrade.
- **Any** stops upgrading at Bluray-1080p, so Mediarium does not chase a title all the way to a 4K remux. Mediarium does not accept releases whose name has no recognisable quality.
- **Cinema recordings and screeners** (CAM, HDCAM, TeleSync/TS/HDTS, Telecine/TC, screeners, R5, and the same with Rip on the end, like HDCAMRip or HDTSRip) are their own quality, **CAM/TeleSync**, even when the name also says 1080p. Only the **Cinema recordings** preset accepts them, and it accepts nothing else. So a new film with only such copies waits for a proper release. Some cinema recordings are named like a normal WEB-DL. So Mediarium does not search automatically for a film while it is only in cinemas. It waits for the digital or disc date that TMDB lists, or for 90 days after the cinema date when TMDB lists none (the history of the title says which). This does not apply to films from before the last five months. It does not hold a profile that ticks CAM/TeleSync. **Search now** and picking a release by hand always work. In the release list of a film that is still before its digital or disc release, every release gets a note. The note says that it may be a recording made in a cinema, even though its name says WEB-DL (you cannot trust a name before that date). Tick CAM/TeleSync in your own profile if you want these copies.
- **Cinema recordings** works best as a fallback (see below). A film that is still only in cinemas gets a recording now, and a proper release replaces it as soon as one appears.

The presets are ordinary profiles. You can edit, rename or delete them (except the current default), or make your own from scratch.

**Changing the profile of a title to a higher one.** Suppose the file of a movie or show is not one of the qualities of the new profile and is below its cutoff (a 1080p movie put on **4K & over**). Mediarium takes that as "I want this quality". It switches on looking for better versions for that title and searches at once, even when the profile itself has better versions off. The page says that it is searching. This also happens when you change the profile of many titles at once in the Library. Mediarium keeps a file that is better than the new profile (a 4K file put on 1080p). It never swaps a file for a worse release. `PUT /api/movies/{id}/profile` and `PUT /api/series/{id}/profile` answer `{"searching": true}` when a search started.

**Edit** opens the form right under the profile that you pressed it on, scrolls it into view and puts the cursor in the name. **New profile** opens the form under the list in the same way. On a wide screen the form has two columns. The name, qualities, cutoff and better versions are on the left. The fallback order and the release restrictions are on the right.

A profile needs a name of up to 60 characters, at least one accepted quality, and a cutoff that is one of the accepted qualities. Each restriction box takes at most 50 terms of up to 60 characters. A term cannot contain `|`. Write a preferred term as `term = score`, with a whole-number score between -10,000 and 10,000. The page points out mistakes as you type, and the server refuses the same mistakes.

### How preferred terms add up

Every preferred term that a release name contains adds its score, so the order of the lines does not matter. With `x265-FuN = 100` and `x265 = 50`, a release named `...x265-FuN` matches both terms and scores 150. A release named `...x265.AAC-2BA` matches only the second term and scores 50, whichever line comes first. Mediarium compares the score only after two other things: the language that you prefer and the quality. A release that fits your language better, or has a higher quality, wins whatever its score. A torrent with no seeders comes last. The details row of a release in interactive search tells you which of these decided (see below).

## Anime release groups

For anime, the release group (the team that makes and posts the release) often matters more than the source. Several groups release the same episode within hours. They differ in speed, in how they encode and in which languages they keep. Use the **preferred terms** of a profile to say which group you like. A release whose name contains the term gets its score added. Between releases of the same quality, the higher score wins. Group names in square brackets work as they are, so `SubsPlease` matches `[SubsPlease] Show - 05 (1080p)`.

Under **Release restrictions & preferred terms**, **Add anime groups** adds a few well-known groups to start from, each on its own line:

```
SubsPlease = 40
EMBER = 30
Judas = 30
Erai-raws = 20
Dual Audio = 20
```

The button leaves alone a term that is already in the box (with the score that you gave it), so pressing it twice changes nothing. The numbers are only a start. Change them to suit you, add the groups that you trust, and give a group that you want to avoid a negative score, such as `SomeGroup = -100`. For a list of groups ranked by what they release, see the anime pages of the [TRaSH Guides](https://trash-guides.info/Sonarr/sonarr-setup-quality-profiles-anime/) and [SeaDex](https://releases.moe).

Tips for an anime profile:

- Make a profile of its own (accept the same qualities as the **1080p** preset) and give it to your anime shows from their pages. Then the group scores do not change your other shows.
- Words like `Dual Audio` or `Multi-Subs` work as preferred terms too. To rule something out completely, put it under **Must not contain any of**.
- Anime names often have no `S01E05`. Mediarium matches a show whose type is **Anime** by episode number. [Scene and anime numbering](library.md#scene-and-anime-numbering) finds releases that are named by the part of a season.

## Release size

Two size rules keep fake and oversized releases out. You do not have to set up anything for them:

- **Fakes are skipped.** An automatic search never picks a release that is far too small for the quality it claims (a "1080p Bluray" movie of 40 MB, a 4K remux of 2 GB). The minimums are built in, for each quality, for a whole movie and for each TV episode (a season pack counts as at least three episodes). Mediarium does not hold back a release when the indexer does not report its size.

  Short shows are handled. When the runtime of an episode is known from TMDB and is under 30 minutes, the minimum for one episode shrinks with it (the built-in value times the runtime over 30 minutes, never under 15 MB). A 5-minute episode of WEB-DL 1080p then needs about 25 MB instead of 150 MB. Mediarium checks movies and longer episodes as before. If Mediarium still skips real releases of a show, or you keep small encodes on purpose, switch the check off.
- **Largest download (GB)** in a profile skips anything bigger. Leave it empty for no limit (the default). This helps on a small disk or a slow line. Scripts use `maxSizeGB` on `/api/profiles` (0 = no limit).

You can still pick any release by hand from a title's release list.

The built-in minimum has a switch: **Settings > Finding releases > Quality > Size limits > Built-in minimum size check**. It is on by default. When it is off, automatic searches no longer skip a release for being too small for its quality, and the release list stops showing "smaller than a real ... release is likely to be". The largest size of the profile and the size table are not affected. In the API, `GET` and `PUT /api/quality/min-size-check` with `{"enabled": false}`; the setting is `search.min_size_check`.

### Size limits per quality

**Settings > Finding releases > Quality > Size limits** is a table with a smallest and a largest size for every quality. There is one table for **Movies** and one for **TV**, as Radarr and Sonarr each have their own. They are the two tabs above the table. Each has its own switch, **Reset to defaults** and **Apply TRaSH sizes**. Mediarium judges a movie release by the Movies table, and an episode or season pack by the TV table. You can fold the card away. The line next to its arrow says where the limits are on.

Each table has a smallest and a largest size for every quality. The unit is **megabytes for each minute** of the film or episode, as in the quality definitions of Radarr and Sonarr. A 2-hour film at 4 MB a minute is about 0.5 GB. The right-hand column shows what the numbers mean for a film of 100 minutes.

- The switch **Use these size limits** is off at first. While it is off, the table does nothing.
- Leave **Largest** empty for no upper limit. The defaults are Sonarr's: for example 4 to 130 MB a minute for WEBDL-1080p, 35 or more for a remux, with no upper limit for remuxes and for most 2160p.
- The length of a film comes from TMDB (100 minutes when TMDB cannot say). The length of an episode also comes from TMDB (45 minutes when TMDB cannot say). A release with two episodes counts both. Mediarium checks a season pack only against the smallest size, because it does not know the number of episodes.
- A release that does not say its size always passes.
- Automatic searches skip a release outside its limits. In the release list of a title, the release is marked "too large for WEBDL-1080p: 410.0 MB a minute, the largest is 130 MB a minute". You can still pick it by hand.
- The table, the built-in minimums above and the **Largest download** of a profile all apply. A release must pass every one, so the tightest limit wins. The release list also names a release that is smaller than the built-in minimum or larger than the limit of the profile.
- **Reset to defaults** puts every number back (the switch stays as it is).
- **Apply TRaSH sizes**, next to the switch, fills the table with the sizes that the [TRaSH Guides](https://trash-guides.info/) recommend. On the **Movies** tab, choose the list **Movies**, **Movies, streaming (SQP)**, **Movies, 4K (SQP)** or **Anime movies** (Radarr's lists). On the **TV** tab, choose **Series** or **Anime series** (Sonarr's lists). Mediarium reads the sizes from GitHub in the same way as the custom formats (and keeps them for six hours). If GitHub is not reachable, you get a clear message. The card then names each quality that changed ("WEBDL-1080p 4 to 130 -> 12.5 and up"). Nothing is saved until you press **Save**. How the numbers carry over:
  - TRaSH gives a smallest, a preferred and a largest size for each quality, in MB a minute. The smallest and largest go into the table. The preferred size has no place here, so Mediarium leaves it out.
  - A largest size at the end of the TRaSH scale (1000 or more, which is how TRaSH writes "no limit") becomes an empty **Largest**.
  - WEBRip counts as WEBDL, and "Bluray-1080p Remux" counts as Remux-1080p. Mediarium has no row for some qualities (Bluray-480p, Bluray-576p). It names them and skips them.
  - A quality for which TRaSH gives no size (for example CAM/TeleSync) keeps its numbers.
  - A list changes only the table of its own tab. So the movie sizes never change the TV checks, and the TV sizes never change the movie checks. The switch **Use these size limits** stays as it is. If it is off, the card says so.

Scripts: `GET /api/quality/size-limits/trash/{list}` answers what a TRaSH list would put in the table (`radarr-movie`, `radarr-sqp-streaming`, `radarr-sqp-uhd`, `radarr-anime`, `sonarr-series` or `sonarr-anime`) without saving anything, as `{rows: [{quality, min, max}], skipped: [...]}`. The answer also says which table it is for (`kind`: `movie` for Radarr's lists, `tv` for Sonarr's). `GET /api/quality/size-limits`, `PUT /api/quality/size-limits` with `{"enabled": true, "rows": [{"quality": "WEBDL-1080p", "min": 4, "max": 130}]}` and `POST /api/quality/size-limits/reset` all take `?kind=movie` (the default) or `?kind=tv`. The saved tables are the settings `quality.size_limits` (movies) and `quality.size_limits_tv`. Before 3.3 there was one table for both: on upgrade the TV table starts as a copy of the table you had, so no check changes until you edit one of them.

**Duplicate**, next to a profile, opens a copy of it ("1080p copy"). Change it and save it as a new profile.

## Automatic searching

The **Automation** card in **Settings > Finding releases > Automatic searching** has one main switch, **Search and download automatically** (`automation.enabled`, or `automationEnabled` in `PUT /api/settings`). When it is off, Mediarium does not search by itself for missing titles, new releases or upgrades. **Search now** and grabbing a release by hand still work.

Under the switch are two numbers:

- **Look for missing items every … hours** is how often Mediarium searches for everything that is missing or could be upgraded. Use whole hours from 1 to 168. The default is 6 (`automation.hunt_interval_hours`, or `huntIntervalHours` in `PUT /api/settings`).
- **Check for new releases every … minutes** is how often Mediarium reads the newest releases of each indexer and matches them against what you are waiting for. Use 5 to 1440 minutes. The default is 15 (`automation.release_check_minutes`, or `releaseCheckMinutes`).

Mediarium uses a new number from the next wait on. You do not need to restart. Mediarium refuses a number outside these limits and keeps the old one.

The **When you add a title** card on the same page sets what the add dialog starts with: **Monitor new titles by default**, **Start searching when a title is added** and **Keep looking for better versions on new titles**. The last one also decides what a title gets when an import list or a script adds it and does not say (`library.add_keep_better`, or `addKeepBetter` in `PUT /api/settings`). A title swaps its file only when the quality profile has better versions on as well. A title that is already in your library keeps its own choice. The switch starts on for an install that was set up with the wizard. It starts off for an install that was set up before the option existed, so an update changes nothing for you.

![The Automatic searching page: the Automation card on the left and the When you add a title card on the right, with the switches for monitoring new titles, searching when a title is added and keeping looking for better versions](images/settings-automatic-searching.png)

Each scheduled search handles a limited number of titles. So a big library does not use up the searches of an indexer for the day in one go. The limits are 50 movies, 25 show searches, 25 albums and 10 books. The next run continues where this one stopped (movies, books and albums), or starts with the shows that were searched longest ago. So every title gets its turn. Inside a show, the episodes that were not searched yet (or were searched longest ago) come first. A show with more missing episodes than one run can search gets through all of them over a few runs. A film whose name brings more releases than a search reads ("Dune", "Halloween") is searched again with its year. So its own releases are not lost among those of other films with the same name. The check for new releases still looks at everything. When every indexer is paused or at its daily limit, Mediarium skips a scheduled search and writes nothing to the activity of the titles.

When a torrent indexer says that a release has no seeders, Mediarium picks it only when nothing alive is left. Between two otherwise equal torrents, it takes the one with more seeders. If the indexer does not say how many seeders a release has, Mediarium treats the release as normal.

**Quiet for a while** is under the numbers. Choose **1 hour**, **4 hours** or **Until morning** (8:00 in the time of your browser). Mediarium then holds the heavy background work: the searches, library and show refreshes, the subtitle sweep, picture fetching, and list and watchlist checks. So a small server is not busy while a film plays or a game runs. A search that comes due during the quiet time is not lost. It waits and runs when the quiet time is over. Downloads that run or wait, imports, backups and anything that you start yourself continue. **Back to normal** ends the quiet time. Mediarium keeps it in `automation.quiet_until`, so a restart does not end it early. Scripts use `GET` and `PUT /api/automation/quiet` (`{"minutes": 60}`, `0` to end it, 4320 at most).

Two switches, both off at first, decide what happens to monitoring once something is in:

- **Stop monitoring a movie once it's downloaded** (`library.unmonitor_downloaded`, or `unmonitorDownloaded`). Mediarium no longer searches for the movie, not even for a better version. So it does not fetch a file again that you delete. Switch monitoring back on from the page of the movie.
- **Stop monitoring a show once it has ended and every episode is in** (`library.unmonitor_finished_shows`, or `unmonitorFinished`). When TMDB lists a show as ended or cancelled, Mediarium stops monitoring it when every monitored episode (specials aside) is downloaded. Mediarium checks this when it refreshes the details of the show, which happens daily, and at once after each import. A show that is still running stays monitored, so new episodes keep coming.

Activity notes each title that stops being monitored this way.

### Season packs once a season has ended

**Wait until a title is out before searching** (`search.hold_unreleased`, or `holdUnreleased`; on by default) keeps automatic searches away from a title that has not come out. This covers a movie before its release date, an episode before it has aired, and a film that is only in cinemas until its digital or disc release. The history of the title says what it is waiting for ("Waiting for S02E05 to air on 14 Nov" or "Waiting for the release on 20 Dec"). It says this once, not at every run. When the switch is off, automatic searches also look for a movie before its date and for an episode with a future air date. Use that only if your indexers post things early. A search by hand (Search now, Choose a release) always looks, whatever the setting says.

While a season is still airing, Mediarium fetches its episodes one by one as they come out. **Prefer season packs once a season has ended** (`library.season_packs`, or `seasonPacks`; off at first) changes what happens after the finale. When every episode of a season has aired, and the last one aired at least two days ago, the search looks for a season pack of that season before it goes back to single episodes. It does this when:

- some of the season's monitored episodes are still missing, or
- the episodes you have are below the profile's cutoff and better versions are switched on, so a better pack would be an upgrade.

Mediarium takes a pack only when it has the same quality as the episodes that are already there, or a better one. It never takes a pack that is worse than the best file you have for the season, and a pack never replaces a better file with a worse one. Everything else works as for any search: the blocklist, the indexer limits, the size limits, the audio language rules and a profile that never downloads season packs all still apply. If the pack fills the missing episodes and is better than the files that you had, Mediarium replaces the old files in the way that any upgrade does, after the new ones are in place.

Mediarium leaves a season alone in these cases: one of its episodes is downloading already (that may be the pack itself), a season pack was taken for it before, or it was searched for less than a week ago. Mediarium remembers a search that finds no pack, and looks at the season again a week later. After six searches in a row that found nothing, Mediarium leaves the season alone until an episode is added to it, you change the season pack setting (in Settings or on the show), or 60 days have passed since the last search. Meanwhile, Mediarium fetches the missing episodes one by one as usual. Activity notes each search with "Season 2 has ended: looking for a season pack".

A season with nothing in it yet (every episode has aired and none is downloaded) follows the same choice. With packs preferred, the search looks for one pack of the whole season first. With **Episode by episode**, whether it is the default or the choice of the show, Mediarium fetches that season one episode at a time, and an automatic search takes no pack.

A show can choose for itself under **Season packs** on its page. **Default** follows the switch above. **Prefer packs once a season has ended**, **Episode by episode** and **Wait for the whole season, then take the pack** decide for that show. Searches that you start by hand, and the RSS check, never wait for or look for a pack in this way.

With **Wait for the whole season, then take the pack**, Mediarium does not grab the episodes of a season one by one as they air. It holds them back and says so in the history of the show. When the last episode has aired, it looks for the season pack. If no pack turns up, Mediarium fetches the episodes one by one as usual. A search that you start by hand still looks at once. Mediarium never holds a season with a single episode, specials, or a season whose first episode aired more than 200 days ago (some seasons never get a date for the last episode).

## Wait for a better protocol

The **Wait for a better protocol** card in **Settings > Finding releases > Automatic searching** works like a delay profile in Radarr and Sonarr. The searches that Mediarium starts can hold back a release for some minutes. This gives a copy from the protocol that you like better (Usenet or torrent) time to appear. For example: you prefer Usenet and wait 120 minutes for torrents. A torrent that was posted 30 minutes ago then waits another 90 minutes. If a Usenet copy turns up meanwhile, Mediarium takes that one.

- **Preferred protocol**: between two equally good releases, this one wins. Usenet is the default.
- **Wait for Usenet releases** and **Wait for torrent releases**, in minutes (0 to 43,200, which is 30 days). 0 means no wait. With both at 0 (the default), Mediarium delays nothing.
- **Don't wait for the best quality**: Mediarium takes at once a release of the preferred protocol that has the best quality that the profile of the title allows.
- The wait counts from the time that the indexer says the release was posted. If the indexer does not say, it counts from the time that Mediarium first saw the release. Mediarium never holds a release that is already older than the wait (a search for an old film).
- Only searches that Mediarium starts by itself wait: the regular search for missing titles, the check for new releases and upgrades. Mediarium never delays **Search now**, a search when you add a title, or a release that you pick yourself. The search after you add a show, change its profile or blocklist one of its releases looks only for episodes that are monitored. So adding a show with "future episodes only" does not fetch the old ones.
- A held release shows on the **Wanted** page and on the page of the title as "Waiting for a better protocol until 14:20". The activity log of the title has a line for it too. About a minute after the wait ends, Mediarium searches that title again and takes the best release there is. That follow-up search counts as an automatic one. So it also waits while the limit of 10 automatic downloads an hour is reached, and Mediarium keeps it for later when every indexer is paused. Mediarium forgets a title that you remove, or that gets a release grabbed or downloaded. A title that is already downloaded holds back only releases that would be a real upgrade.

Scripts: `GET` and `PUT /api/search/delay` with `{"preferredProtocol": "usenet", "usenetMinutes": 0, "torrentMinutes": 120, "bypassIfHighestQuality": true}`, and `GET /api/search/waiting` for what is held now. The profile is the setting `search.delay_profile`. It applies to movies and shows; music and books are not delayed.

## Audio language

**Settings > Finding releases > Quality > Audio language** lists the languages that you want to hear, best first (`quality.language`, or `qualityLanguage` in `PUT /api/settings`: names separated by commas, such as `Spanish,English`). English is the starting value. It applies to every profile. The switch under the list, **Only take releases in these languages**, is `quality.language_only` (`qualityLanguageOnly` in `GET` and `PUT /api/settings`, `true` or `false`, off by default; the settings file has it too).

With more than one language, Mediarium takes a release when it suits any of them. A release that suits an earlier language wins over one that suits only a later language. A release with two or more audio tracks counts when one of its languages is on your list.

How a release with several audio languages ranks depends on how many languages you listed. With **one** language, a release that names only that language wins over a multi-language one (`MULTi`, `DUAL` or `DL`). With **several** languages, such as `German,English`, a multi-language release that has the first language wins over a plain release in that language. The reason is that it also has the other languages that you want. A German scene release tagged `DL` (dual language), such as `German.DL.1080p` or `German.BDRip.DL`, counts as German plus the original language, wherever `DL` is in the name. `WEB-DL` is a source, not a language tag. In this case, when Mediarium explains why another release won, it says "The best match names your languages better."

If you do not want that order, turn on **Extra languages don't change the ranking** under the list (`quality.language_ignore_extra`, or `qualityLanguageIgnoreExtra` in `GET` and `PUT /api/settings`, `true` or `false`, off by default). Then only the language of your list that a release has counts, and the first one is best. A release in German only, a `German.DL` release and a `MULTi.GERMAN.ENG` release are equal for the language. So the quality, the cached option and your preferred terms decide between them, in that order. The releases that Mediarium takes do not change. A release must still be in one of your languages.

Add **Original language of the title** to the list. Mediarium then puts the own language of each film or show there (Japanese for an anime, Korean for a Korean drama), as TMDB lists it. If TMDB does not give the original language of a title, Mediarium uses only the other languages on your list.
Mediarium reads the language tags in a release name (`ITA`, `ITALIAN`, `GER`, `GERMAN`, `FR`, `FRENCH`, `TRUEFRENCH`, `VFF`, `ESP`, `SPANISH`, `RUS`, `ENG`, `HRV` and `CROATIAN`, `SRB` and `SERBIAN`, `BOSNIAN`, `SLOVENIAN`, `BUL` and `BULGARIAN`, `MULTi`, `DUAL`, `German.DL` and more). It reads tags only after the title, so it does not take a film called "The Italian Job" for an Italian release. It takes a release with no language tag to be English. Subtitle tags such as `VOSTFR` and `SUBBED` do not change the audio language.

| The release is | With English wanted, automatic search and RSS |
|---|---|
| untagged, or `ENG` | **Taken first.** |
| the wanted language and another, such as `iTA-ENG`, or `MULTi` naming the wanted language | Taken only when there's no plain release. |
| `MULTi` or `DUAL` with no language named, or `German.DL` | Taken only when there's nothing better than that, after `iTA-ENG`. |
| clearly one other language, such as `ITALIAN`, `GERMAN` or `TRUEFRENCH` | **Never taken.** It counts as not acceptable, like a quality the profile doesn't allow. |

When Mediarium ranks acceptable releases, the language comes before the quality. So it chooses a plain English 1080p WEB-DL over an `iTA-ENG` Bluray. Upgrades follow the same rule, and a fallback profile judges the language in the same way. If you pick Italian, Mediarium takes releases tagged `ITA` first. Plain untagged releases (taken to be English) come after them. Mediarium still skips releases that are only in another language.

### Only take releases in these languages

Suppose English is not the language that you want. The table above still lets three kinds of release through as a last choice: an untagged release, a release tagged English only, and a `MULTi` or `DUAL` release with no language named. So someone who wants German can still get an English release when no German one turns up. The switch **Only take releases in these languages** (under the list of languages) closes that gap. It is off by default, so nothing changes until you turn it on.

With it on, a release has to say it is in one of your languages:

| The release is | German wanted, switch on |
|---|---|
| tagged `GERMAN`, or `German.DL` | Taken, and ranked as before. |
| `MULTi` naming German, such as `MULTi.GERMAN.ENG` | Taken. |
| untagged (taken to be English) | **Never taken.** Taken as before when English is also on your list. |
| tagged `ENG` only | **Never taken**, unless English is on your list. |
| `MULTi` or `DUAL` that doesn't name German | **Never taken.** |
| clearly another language, such as `ITALIAN` | **Never taken**, as before. |

With English on your list (for example `German,English`), Mediarium takes untagged and `ENG` releases, because they count as English. It still skips a bare `MULTi` or `DUAL` release, because it does not say which languages it has. **Original language of the title** works as before. The own language of the title counts as a wanted language. If the original language of a title is not known, Mediarium uses only the other languages on your list. If the list is empty or has only an unknown original language, Mediarium accepts every release, as it does without the switch.

The switch applies everywhere that Mediarium judges the language: automatic and scheduled searches, the RSS sync, IRC announces, upgrades, and the fallback profiles, for movies and shows. In the release list, a release that Mediarium skips is marked with the reason in plain words ("Untagged release, taken to be English, not German"; "Multi-language release that doesn't name German"). **Grab** still works, because you can always pick a release by hand.

A film made in another language (a Korean or a French film, for example) usually has its own language as the audio. Put **Original language of the title** on the list, below the language that you like for everything else. Then Mediarium finds those films in their own language.
A release tagged `HDRip` (or `HD-Rip`) is a re-encode of a TV capture or some other source that is not a clean web or disc copy. It counts as an HDTV quality (HDTV-1080p, HDTV-720p). So a profile that allows only WEB-DL or Bluray leaves it out. Mediarium reads a name that says `HDRip` and also `WEB-DL` or `BluRay` as the web or disc copy.

You can sort the release list (**Choose a release** or **Find and download**) by clicking a column name. Click once for the natural order (biggest, best or highest first, A to Z for names). Click again to reverse it. Click a third time to go back to the order that Mediarium gave. Above the list, **Find in these releases** narrows it by words in the name. **Any indexer** and **Any quality** narrow it by indexer and resolution. The indexer list has every indexer that was asked, with the number of releases that it gave. An indexer with nothing is greyed out, and an indexer that did not answer has a warning sign. **Close** puts the card away. The subtitle search results sort in the same way (release, source, rating, fit).

In the release list of a title, a **Language** column shows what each release says ("Italian + English", "Multi"). A release that automation would skip for its language is marked with the reason ("Italian audio, not English"). **Grab** still works, because you can always pick a release by hand. The release list in `GET /api/movies/{id}/search`, `GET /api/series/{id}/search` and `GET /api/search` has `language` and `languageFit` (`ok`, `mixed` or `other`) for each release.

### Releases named in your language

A film or show that was made or released in another country is often posted under its local title. A German release of "The Lord of the Rings: The Fellowship of the Ring" has a name like `Der Herr der Ringe 2001 German ...`, and a search for the English title never finds it. So when your audio language list names a language besides English, Mediarium also searches each title under the names that TMDB lists for that language and country. It also searches the original name of the title (when it is written in Latin letters, or is in a language on your list).

You can also ask for these titles without changing your audio language. In **Settings > Finding releases > Quality > Also search titles in**, add one or more languages (for example Russian). Mediarium uses them in the same way as the audio languages in the list below. But they do not change which releases Mediarium accepts or how it ranks them (`search.languages`, or `searchLanguages` in `GET` and `PUT /api/settings`: names or two-letter codes separated by commas, such as `Russian,German`; empty by default, up to six). The names come from the translations and alternative titles of TMDB for that language and its countries. If you want Mediarium to take Russian-language releases too, add Russian to the audio language list as well.

- Mediarium keeps at most four other titles for each movie or show. It leaves out any that are the same as the English title when you ignore capital letters, punctuation, accents and a leading "The". It also leaves out names that are too short to tell apart from other things. In Latin letters, a name needs four letters ("Es" and "Eis" do not count).
- **The searches** (**Search now** and the release list of a movie or show) ask your indexers for the English title first, and then once for each other title. They show the releases together, each listed once. The automatic search is easier on your indexers. It tries the other titles only when the English title found nothing that it would take, and it tries at most two of them. Mediarium searches a show under at most two other titles for each season or episode, and the automatic search does this only when the main title found nothing for it. These extra searches use the same spacing as every other search, a second and a half apart on one indexer. So they do not cause "too many requests". Mediarium leaves out of the rest an indexer that has just said so.
- **The matching** takes a release as the movie or show when its name is the English title or one of the own other titles of that title. The year and season rules stay as they were. For a movie that has a year, a release that is named by another title must show that year too (Mediarium takes a release with no year in its name for the English title only). Only the other titles of the title that is being searched count. A German title that happens to be the English title of another film does not pull in the releases of that film. For a movie, a release also counts when it shows the year of the movie and its name is the title of the movie with the name of a maker in front. An example is `Tim.Burtons.The.Nightmare.Before.Christmas.1993` for The Nightmare Before Christmas. The word next to the title must be a possessive such as Burtons or Disneys.
- For a title with umlauts or a sharp s (`Sams im Glück`), Mediarium also keeps the spelling that writes them out (`Sams im Glueck`: ä, ö, ü become ae, oe, ue and ß becomes ss), right after it. Release groups use both, and an indexer does not always treat them as the same. The extra spelling is one more of the other titles, so it counts in the same limits. The own name of the title gets it too, first in line and whatever languages you want. This matters when the info language makes that name German. A release written either way already matched.
- In the release list, a release that Mediarium found under one of the other titles says "Matched on the title ..." under its name.
- Mediarium reads the titles from TMDB when it searches a movie or show for the first time after you choose a language (audio, or under **Also search titles in**). It can also do this in the background, a few at a time. It reads them again when a show is refreshed, and after 30 days. If you change either list of languages, Mediarium picks the titles again. With only English wanted and nothing under **Also search titles in**, Mediarium keeps no other titles and searches nothing extra.

Over the API, `GET /api/movies/{id}/search` and `GET /api/series/{id}/search` give `matchedTitle` for a release named by one of the other titles.

## How a release is chosen

When Mediarium picks one release from several (an automatic search, the **Best match** in interactive search, and the "why" lines), it compares them in this order. The first step where two releases differ decides.

1. A torrent with no seeders at all goes last.
2. Your preferred audio language.
3. The quality rank in your profile: your own order if you made one, otherwise the built-in order. All the qualities of a quality group have the same rank.
4. The built-in quality order inside that rank (Bluray over WEBDL over HDTV).
5. A cached release, only when you allowed a lower score for a cached release.
6. The score: custom formats and preferred terms added up.
7. Settled by: a re-upload of the same name, indexer priority, protocol, cached copy, seeders, and last the release that was found first.
8. The smallest file, only when the profile has **Prefer the smallest file** on (see below). A release with no size from the indexer never beats one that has a size.

### Prefer the smallest file

**Prefer the smallest file** (`preferSmallest`) is off by default. When it is on, Mediarium takes the smallest file among releases that the profile ranks as equal. It is the last rule, after every rule above. So a better quality, language, score, indexer priority, protocol or seeder count always wins over a smaller file. Releases that are equal in all of these are told apart by size. With the switch off, nothing changes: the release that was found first stays. The switch is in the profile editor, and in the API as `preferSmallest` on `GET/POST/PUT /api/profiles`. Interactive search also uses it in the lines "Where it ranks" and "Why it was not the best match".

Switch on **Custom format score before quality order** (`scoreBeforeSubQuality`) on a profile, and steps 4 and 6 swap. Inside one quality rank, the higher score wins, and the built-in quality decides only between equal scores. A better quality rank (step 3) always wins, whatever the score. So `WEBDL-1080p x265` with a score of 100 beats `Bluray-1080p x264` with a score of 0 only when both are in the same group. Upgrades work as before. Mediarium replaces a file with a release of a higher quality rank. It also replaces a file with a release that has a higher score, when the profile has an upgrade-until score.

## Why this release?

In **Choose a release** (the search list of a movie, show or season), the arrow next to a release, or **Show why** above the list, opens the details of each release. Under **Why this release?**, a list shows line by line what Mediarium checked against the profile of the title, and whether the release passed:

- **Quality**: which quality the name reads as, and whether the profile accepts it. A line also says when that quality reaches the cutoff. Then Mediarium does not search for anything better after the download.
- **The profile's word rules**, when it has any (must contain, must not contain).
- **Language**, **size** (the largest size of the profile, the built-in minimum and the size tables), **seeders** against the minimum of the indexer, and the day it was posted. A release whose size the indexer does not give passes the size check.
- Anything else that makes an automatic search leave it out: the blocklist, a Usenet post older than the retention, an upgrade that is no upgrade.

Next to it, **Why this score** shows each custom format and preferred term with its points, and the total. **Where it ranks** says why the release is above the next one that an automatic search could take. It names the first thing in which the two differ (seeders, language, quality, score, a later post of the same name, indexer priority, protocol, or just being found first). **Why it was not the best match** says the same from the other side. Mediarium works out these lines with the same code that the automatic search uses to choose, so they cannot disagree with what it does. In the API they are the `checks` and `reasons` of each result of `GET /api/movies/{id}/search` and `GET /api/series/{id}/search`.

## Try this profile

**Settings > Finding releases > Quality > Try this profile** runs a release name through a profile without searching for anything. Paste a name such as `Some.Movie.2020.1080p.WEB-DL.x265-GROUP`. Pick a profile and whether it is for a movie or a show. You can also give a size in GB and one of your indexers (Mediarium then uses its minimum seeders and priority). **Try it** shows:

- how the name reads: quality, source, resolution, codec, audio, HDR, group, languages, year, season and episodes;
- the score: each custom format and preferred term it matched, with its points, and the total;
- the same checks as **Why this release?**, and the verdict: *Would be taken* or *Would be skipped*, with the reasons.

It only reads your settings. It searches, grabs and saves nothing. Use it to see what a new profile or custom format would do to a name that you know, before it decides a real download. It is for administrators only. In the API it is `POST /api/quality-profiles/simulate` with `title`, `profileId`, `kind` (`movie` or `tv`) and optionally `sizeMB`, `indexer`, `protocol` and `seeders`.

## Quality order and groups

By default, Mediarium ranks qualities in one fixed order, from the worst to the best: SDTV, DVD, the 720p ones, the 1080p ones and so on, with Remux at the top of each resolution. That is fine for most people. If you want a different order, a profile can have its own **quality order**, like the quality list in Radarr and Sonarr.

Open a profile with **Edit** (this part is under **Show advanced options**, see [Getting formats](#getting-formats)) and unfold **Quality order and groups**. It is folded away until you want it, and its head tells you what is in it ("14 qualities, 3 groups"). Press **Customise order and groups**. The plain list of tick boxes then becomes a list of the qualities, with the best at the top:

- **Accept** a quality with its tick box. Qualities you leave out sit under the accepted ones. The number in front of an accepted row is its rank.
- **Move** a row by dragging its handle, with the up and down arrows at the end of the row, or from the keyboard: focus the handle and press the up or down arrow key. The arrows work by touch too.
- **Group** qualities so they count as one rank. Tick **Pick** on two or more accepted rows and press **Group selected**. Give the group a name (it starts with the qualities in it). The qualities of a group are equal. None is an upgrade over another. So Mediarium does not replace a file from the group with another file of the same group. When Mediarium must choose between them, it still takes the better one by the usual order, and then by score. **Ungroup** breaks a group up again. The small cross on a quality in a group takes out only that quality.
- **Use TRaSH layout** puts the qualities back in the usual order and names the web qualities WEB 2160p, WEB 1080p and so on, as in the TRaSH guides. Mediarium does not tell WEBRip from WEB-DL. They are already one quality, `WEBDL-1080p` and so on, so there is nothing to combine. **Treat web and TV as equal** goes one step further. It makes one group of the web quality and the HDTV quality of each resolution.
- **Reset to default order** drops the custom order and goes back to the plain list. The qualities you accepted stay accepted.

The cutoff ("Stop upgrading once this quality is reached") then picks a row of the list: a quality, or a whole group. Mediarium stops searching for upgrades for a title with a file in that row or in any row above it. Everything else uses the same order: which release an automatic search picks, which release the search list marks as the best match (and why another one is not), whether a release is an upgrade, which titles show as below the cutoff, and the wait of the delay profile for the best quality.

Mediarium does not accept a release in a quality that the order does not list. A file that you already have in a quality that the order does not list counts as just above the listed quality that comes next below it in the usual order. So Mediarium still leaves a 4K file on a 1080p profile alone.

A profile without a custom order works as it always did. When you import a profile from the TRaSH Guides, Mediarium sets a custom order only when the profile of the guide groups qualities or ranks them differently from the usual order.

Over the API, `qualityOrder` in `GET/POST /api/quality-profiles` and `PUT /api/quality-profiles/{id}` is the list, best first: each item is `{"tiers": ["Bluray-1080p"]}` for one quality or `{"name": "WEB 1080p", "tiers": ["WEBDL-1080p", "HDTV-1080p"]}` for a group. When it is set it decides `allowed` (every quality in the list), and `cutoff` has to be one of them. `[]` goes back to the usual order, and an update that leaves `qualityOrder` out keeps the saved one. The Radarr and Sonarr compatible `/qualityprofile` answers show a group the way those apps do: an item with a `name`, an `id` (from 1001) and its qualities in `items`, with `cutoff` set to the group's id when the cutoff is a group. The MCP tool `profiles_list` lists the order as `quality_order`, a group as "Name: quality + quality". In the [config file](config-file.md), `qualityOrder` is a field of `qualityProfiles`.

## Fallback profiles

A profile can name other profiles to fall back on, in order. Every profile starts with none, and you choose them for each profile. In the API this is `fallback` in `GET/POST /api/quality-profiles` and `PUT /api/quality-profiles/{id}`: an ordered list of profile ids. Mediarium ignores ids that do not exist, and the own id of the profile. An update that leaves out `fallback` keeps the saved list. When you delete a profile, Mediarium removes it from every fallback list.

An automatic search (the scheduled search, the new-releases check, **Search now**, the search after you add a title, the retry after a bad release) may find releases for a title with **nothing downloaded yet**. Then:

1. Mediarium judges the results against the own profile of the title first. If any result is acceptable, it grabs the best of those, as always.
2. Only if none is acceptable does Mediarium judge the same results against each fallback profile, in order. It grabs the best release of the first fallback that accepts anything. Each fallback uses its own allowed qualities and release restrictions. Mediarium does not follow the own fallbacks of a fallback.

The title keeps its own profile. A file that came from a fallback has a quality outside the profile of the title, but one of its fallbacks allows it. Mediarium always searches for a replacement for such a file, even when upgrades are off. Any release that the own profile of the title accepts replaces it, whatever the cutoff. Upgrades for a file that the own profile of the title already accepts never use a fallback.

For example, a **1080p** profile with **Cinema recordings** as its fallback downloads a TeleSync copy of a film that's still only in cinemas, then replaces it with the first 1080p release.

The activity list says when Mediarium used a fallback ("nothing matched the "1080p" profile, so ... was downloaded with the fallback profile "Cinema recordings". It will be replaced when a "1080p" release appears."). In the release list of the interactive search of a title, each result has `acceptedBy` (`{profileId, profileName, fallback}`, left out when no profile accepts it). A release that only a fallback accepts is explained as "allowed only as a fallback (...)".

## Custom formats

The **Custom formats** card, the **Size limits** card and the **Music** card on the Quality page are folded away until you open them (use the arrow at the right of the bar). So the page does not get long. Each card shows a short summary while folded ("5 formats", "On for movies"). Mediarium remembers in your browser which ones you opened. The Custom formats card opens by itself when you import or change a format in it.

A custom format finds something in a release name: HDR, Dolby Vision, a codec, a streaming service, a release group, a remux, an edition. Each quality profile gives a score to the formats that it cares about. The **format score** of a release is the total of the scores of every format that it matches. Formats work as they do in Radarr and Sonarr. Formats from either app, and from the [TRaSH Guides](https://trash-guides.info/), work unchanged, including their patterns.

![The Custom formats card on the Quality page, with a list of formats such as HDR, x265 (HD) and Remux Tier 01, each marked for movies or TV, with how many conditions it has and which profiles score it](images/custom-formats.png)

What the score does:

- Between releases of the same quality, the higher score wins. Preferred terms still count, and Mediarium adds them to the score. The order is the same in automatic searches and when Mediarium picks a release for an upgrade. First comes the language. Then comes the quality (a higher quality always beats a higher score). Then comes the score. Only then do the usual tie-breaks apply (Usenet before torrents, a cached torrent, more seeders).
- Mediarium skips a release that scores below the **Minimum score** of the profile. With the TRaSH scores, a big negative score (often -10000) keeps a release out completely.
- With **Keep looking for better versions** on, Mediarium replaces a file whose release scores below the **Upgrade until score** of the profile. It replaces it with a release of the same or better quality that scores higher. 0 means that scores never cause an upgrade. Mediarium remembers the release that each file came from. A file that was imported earlier has no known release, so Mediarium never replaces it for its score alone.

### Getting formats

Custom formats are an advanced option. Most people do not need them, because the quality and **Skip bad releases** already give good downloads. To see them, switch on **Show advanced options** in the **Advanced options** card at the bottom of Settings > Finding releases > Quality (`ui.show_advanced`, or `showAdvanced` in `PUT /api/settings`). Until you set it, it is on when you already have custom formats. Switching it off only hides them. Formats that a profile scores keep counting.

The **Custom formats** card then has four tabs:

- **Your formats** lists what you have, whether each format is for movies or TV, how many conditions it has and which profiles score it. **Rename** and **Delete** are here. When you delete a format, Mediarium also takes its score out of every profile.
- **From the TRaSH Guides** reads the guides' formats and ready-made profiles from GitHub (kept for six hours). Pick **Movies (Radarr)** or **TV (Sonarr)**. Then either:
  - **Create profile** on a ready-made profile. This makes a new quality profile with its qualities, cutoff, formats, scores, minimum score and upgrade-until score. A name you already use gets "(2)" added. Your own profiles are never changed.
  - Tick formats and press **Add**. Under **Give them TRaSH's default score in** the profile your movies (or, for TV, your shows) use by default is already chosen, so the formats arrive with the score the guides give them. Every format shows that score in the list; a format you already have that scores 0 (or something else) in the chosen profile although the guides score it is marked with the profile's score (for example "0 in 1080p"). Choose **Don't score them** to add the formats without a score: they then count in no profile until you give them one. A format the guides score 0 is added to the profile with a score of 0: it shows in the profile's **Custom format scores** list, counts for nothing, and is there for you to raise. A format the profile already has is never added a second time: it is skipped and keeps the score it has (the format itself is still refreshed from the guides, which the message calls "updated"). Tick **Replace the score if the profile already has the format** to give it the guides' score instead. When it is done, the message says per profile what happened, for example "1080p: 3 added, Already in the profile (skipped): 2." (`POST /api/trash-guides/{app}/formats` takes `replaceScores` and answers with `profile`: `{profileId, name, added, alreadyThere, replaced, removed}`.)
  Importing a format again updates it. Qualities Mediarium doesn't have (Raw-HD, BR-DISK) are left out, and WEBRip and WEBDL count as one quality.
- **Paste JSON** takes one format or a list, as written by the **Export** button of a Radarr or Sonarr custom format, their API or a TRaSH file. A format with the same name replaces the one that you have.
- **Test a release** shows which formats a release name matches and its quality. If you choose a profile, it also shows the score and whether that profile would take the release.

Then open a profile with **Edit** and set the scores under **Custom format scores**. Interactive search shows the score of each release in a **Score** column, with a small arrow after it. The number is the whole score that the pick uses. It adds up the formats that the release matched, the preferred terms that it matched and, for a PROPER or REPACK while **Skip bad releases** is on, its small bonus. It is the same as the total at the bottom of the details row, and the column sorts by it. A profile that has preferred terms but no custom formats gets the column too. The arrow opens a details row under the release. It works with the keyboard and by touch, with no hovering. The row shows each format and each preferred term that the release matched, with the score that your profile gives it (+100, -50). It also shows the total, the minimum score of the profile and the score where upgrades stop. In plain words, it also gives every reason why an automatic search would skip the release or rank it lower: a quality or language that the profile does not take, a size outside the limits, a score under the minimum, a release that is already blocklisted, fewer seeders than the minimum of the indexer, or a file that you already have that is as good. Suppose nothing speaks against a release, but Mediarium did not take it. Then it also gets **Why it was not the best match**, which names the step that decided. The step can be your preferred language, a higher quality (for example Bluray-1080p against WEBDL-1080p), a cached release that your settings put first, a higher score (with the matched terms and formats of both releases, for example "350 against 150"), or a torrent with no seeders. Between two equal releases, it can be the priority of the indexer, the protocol, a cached copy or the number of seeders. **Show why** above the list opens the details of every release at once, and Mediarium remembers that choice in your browser. You can still grab any release by hand. In the API, a release of the interactive search (`GET /api/movies/{id}/search`, `/api/series/{id}/search`) carries `score` (the whole score, left out when the profile scores nothing), `fixScore` (the PROPER/REPACK bonus), `formatScore` (the formats' part), `formats` (a list of `{name, score}`), `terms` (the preferred terms it matched, a list of `{term, score}`), `minScore`, `upgradeUntil` and `reasons` (a list of `{kind, text}`; the kind `notBest` is the explanation of why another release was the best match, not a reason to skip this one). When the title's profile scores formats, the list starts with the **Best match** (the release an automatic search would take from this list, not one the list marks as skipped) and then goes by score, highest first; the other columns can be clicked to sort as before, and a third click on a column goes back to this order.

### Giving many formats a score at once

- **In the Custom formats card**, tick formats in **Your formats** (the box in the header ticks all), press **Add to profiles...**, tick one or more profiles and choose **TRaSH's score for each** or **The same score for all** with a score you type. A format the profile already has is skipped and keeps its score, unless you tick **Replace the score if the profile already has the format**; a typed 0 takes the format out of the profile. The message lists each profile on its own: how many formats were added, how many were already there (skipped), how many scores were replaced and how many formats were taken out (`POST /api/custom-formats/assign` takes `replaceScores` and answers with `changes`, one `{profileId, name, added, alreadyThere, replaced, removed}` per profile). Formats that came from the guides get the score the guides give them now (read from GitHub, or the last one Mediarium saw if GitHub can't be reached), a score of 0 included: the format is added with 0. A format that didn't come from the guides is left alone and named afterwards.
- **On a profile's edit form**, under **Custom format scores** (folded away at first, with the number of formats scored next to it; it opens by itself when you add formats or when a score has a mistake), **Add formats** opens a list of the formats the profile doesn't score yet. Tick some, choose TRaSH's score or one typed score, and they appear in the form with their scores. Formats the profile already scores are not in that list (when there are none left, it says every custom format is already in the profile), so none can be added twice. Nothing is saved until you press **Save profile**.
- **A score of 0 is a score.** A format in the list with 0 stays in the profile (and in `formatScores` in the API); it changes no release's score. Only an empty box leaves a format out. To take a format out of the profile, press the bin button at the end of its row (**Remove ... from this profile**), then **Save profile**.

Scores given from the Custom formats card (an import into a profile, or **Add to profiles...**) are saved straight away and show up in the profile's form, also when the form is already open: it picks up the new scores and keeps anything you typed in it.

### Keeping the TRaSH formats up to date

The TRaSH Guides change now and then. A pattern is fixed, a new release group is added, or a score moves. Mediarium remembers which formats came from the guides (through the TRaSH tab or an earlier import) and what score the guides gave them. At the top of the Custom formats card:

- **Update from TRaSH** reads the guides and first shows what would change ("3 formats changed: ..."), with the profiles whose score would follow. Press **Update** to apply it.
- **Keep TRaSH formats up to date** (off by default) does the same by itself. Next to the switch, **Check** lets you choose **Every day** (the default) or **Every week**. Mediarium reads GitHub once in each period. If that fails, it tries again a few hours later. The switch appears only when you have formats from the guides.

Every check, from the button or from the switch, leaves a result in three places: a box on the card ("Checked the TRaSH Guides: 3 formats updated, 12 already up to date, 2 profile scores changed", or "nothing to update"), a line in Activity, and a line in the server log (so `docker logs` shows it too). Under the switch, the card says when the guides were **last checked**. While the switch is on, it also says about when the **next check** is due. If GitHub cannot be reached, the box says so.

To hear about it without opening the page, tick **TRaSH Guides sync applied** on a [notification](notifications.md#trash-guides-sync-applied). It sends one message when a check changed something, from the switch or from the button. It also sends a message when a check failed. A check that changed nothing is quiet, unless you tick **Also tell me when nothing changed** under the event. Mediarium does not update the size limits by itself (**Apply TRaSH sizes** is a button that you press and save), so they are not part of it.

What an update changes: the conditions of the formats that came from the guides. It also changes the score of a profile for such a format, but **only when that score is still the one that TRaSH gave last time**. A score that you changed yourself stays as you set it. Mediarium never changes formats that you pasted or made yourself, and it never changes the name of a format. A format that the guides no longer list stays as it is. A profile that you made with **Create profile** from a TRaSH profile that uses a score set other than the default keeps its own scores, because they are not the default ones. Formats that were added before Mediarium remembered the TRaSH score get their conditions updated. Mediarium changes no score for them until the guides change a score again.

A **size** condition (minimum and maximum in GB, as in Radarr and Sonarr) matches a release whose size, as the indexer gives it, is inside the range. It counts in the release list, in the automatic pick and in the minimum custom format score. A release whose size the indexer does not tell matches no size condition. The profile simulator takes the size that you type in. The built-in size limits per minute are separate and unchanged.

A language condition set to **Original** (the "Original" of Radarr and Sonarr, used by several TRaSH formats) means the language that the film or show was made in, as TMDB lists it. It matches a release in that language. Its "not" form (negate) matches a release in another language. When TMDB does not give the original language, neither form matches. Mediarium understands these conditions: release title, release group, edition, source, resolution, quality modifier, language, release type (single episode, multi-episode, season pack) and size. Indexers do not pass on indexer flags (such as freeleech), so a condition on them never matches, and the format says so.

### Using Recyclarr

[Recyclarr](https://recyclarr.dev) (MIT licence) is a tool that copies the TRaSH Guides into Radarr and Sonarr. A YAML file (a plain-text settings file) controls it. Mediarium answers the same requests, so you can point Recyclarr at Mediarium as if it were Radarr (for movies) and Sonarr (for TV). Quality profiles, custom formats with their scores, quality sizes and the naming formats then arrive in the pages of Mediarium, and the next sync updates them. It was tested with Recyclarr 8.8.

1. Make the key in **Settings > Media servers and apps > Other apps**. It must be the key of an administrator, and not read-only, because Recyclarr writes.
2. Add Mediarium to your Recyclarr file as a Radarr instance and a Sonarr instance. The address is the address of Mediarium with `/radarr` or `/sonarr` at the end (see [Connecting apps made for Radarr and Sonarr](other-apps.md)):

```yaml
radarr:
  movies:
    base_url: http://192.168.1.20:8264/radarr
    api_key: YOUR_MEDIARIUM_KEY
    delete_old_custom_formats: true
    quality_definition:
      type: movie
    media_naming:
      folder: plex-tmdb
      movie:
        rename: true
        standard: plex-tmdb
    quality_profiles:
      - trash_id: d1d67249d3890e49bc12e275d989a7e9   # HD Bluray + WEB
        reset_unmatched_scores:
          enabled: true
    custom_formats:
      - trash_ids:
          - ed27ebfef2f323e964fb1f61391bcb35        # HD Bluray Tier 01
          - c20f169ef63c5f40c2def54abaf4438e        # WEB Tier 01
        assign_scores_to:
          - trash_id: d1d67249d3890e49bc12e275d989a7e9

sonarr:
  shows:
    base_url: http://192.168.1.20:8264/sonarr
    api_key: YOUR_MEDIARIUM_KEY
    quality_definition:
      type: series
    quality_profiles:
      - trash_id: 72dae194fc92bf828f32cde7744e51a1   # WEB-1080p
    custom_formats:
      - trash_ids:
          - e6258996055b9fbab7e9cb2f75819294        # WEB Tier 01
        assign_scores_to:
          - trash_id: 72dae194fc92bf828f32cde7744e51a1
```

3. Run `recyclarr sync`. Run it again to see that nothing changes.

What happens to each part:

- **Quality profiles** (from the guides, or your own with `qualities`, groups, `upgrade` and `min_format_score`) become profiles on this page. They have the allowed qualities, their order and groups, the cutoff, the minimum score, the upgrade-until score and the score of each format. Mediarium updates a profile with the same name and does not make a second one. WEBRip counts as WEBDL, as everywhere in Mediarium, so a group of both is one quality. Mediarium accepts Raw-HD, BR-DISK and other qualities that it has no use for, and leaves them out. It gives back the cutoff, the language and the minimum upgrade score as Recyclarr sent them (Mediarium has no use for the last two). If you change a profile here after a sync, it shows what you changed, not what Recyclarr sent, until the next sync.
- **Custom formats** are stored with all their conditions in the Custom formats card, where **Your formats** shows them like any other. A format belongs to Radarr or to Sonarr. So a name that both guides use (HDR, x265 (HD)) is two formats, one for `/radarr` and one for `/sonarr`. **Update from TRaSH** never changes them. With `delete_old_custom_formats: true`, Mediarium deletes a format that you take out of the Recyclarr file, and its score leaves every profile.
- **Quality definitions** go to the [size table](#size-limits-per-quality): `movie` to the movie table, and `series` or `anime` to the table for shows. When Recyclarr sends sizes, that table switches on. The largest size at the end of the slider (2000 for movies, 1000 for shows) means no limit. Mediarium keeps the preferred size and shows it back. Nothing here uses it.
- **Media naming** sets the Custom naming style of Settings > Library and files > Folders. Mediarium takes the movie and show file formats and folder formats from the guides as they are, including `{Episode CleanTitle:90}`. It uses the anime format when the anime module is on. It takes the daily episode format, the season folder, whether to rename and a few more, and shows them back, but they change nothing. Mediarium refuses a format without the title in it (the `original` choice of the guides, `{Original Title}` alone), and gives the reason.
- **Media management** (propers and repacks): Mediarium takes it and shows it back. It does nothing more.

Mediarium leaves these out, and never gives an error: indexer flags (it stores a condition on one, but the condition never matches, and the Custom formats card says so), the second name of a quality, and the other settings that Recyclarr does not sync here. Lidarr is not synced. The `--preview` option of Recyclarr only reads, and it works as well.

### For scripts

| Endpoint | What it does |
|---|---|
| `GET /api/custom-formats` | Lists the formats with their conditions and the profiles that score them. |
| `POST /api/custom-formats` | `{json, app}` imports pasted JSON; `app` is `radarr` or `sonarr`. |
| `PUT /api/custom-formats/{id}` | `{name}` renames a format. |
| `DELETE /api/custom-formats/{id}` | Deletes a format and its scores. |
| `POST /api/custom-formats/test` | `{title, profileId}` tests a release name. |
| `GET /api/trash-guides/{app}` | The TRaSH formats and profiles for `radarr` or `sonarr`. |
| `POST /api/trash-guides/{app}/formats` | `{trashIds, profileId}` imports formats, scored in the profile when one is given. |
| `POST /api/custom-formats/assign` | `{formatIds, profileIds, mode, score}` gives formats a score in several profiles. `mode` is `trash` (each format's TRaSH score) or `score` (the typed `score` for all; 0 removes the format from the profile). Answers `{profiles, scored, unscored}`. |
| `POST /api/custom-formats/default-scores` | `{formatIds}` answers the TRaSH score of each format the guides score. |
| `GET /api/custom-formats/trash-update` | Lists what an update from the guides would change, without changing anything. |
| `POST /api/custom-formats/trash-update` | Updates the formats that came from the guides and answers what changed. |
| `POST /api/trash-guides/{app}/profiles` | `{trashId}` creates a profile from a TRaSH one. |

In `POST /api/quality-profiles` and `PUT /api/quality-profiles/{id}` the scores are `formatScores` (a list of `{formatId, score}`), with `minFormatScore`, `cutoffFormatScore` and `noSeasonPacks`. An update that leaves any of them out keeps the saved value. Search results carry `formatScore` and `formats` when the title's profile scores formats, and `best: true` on the one release an automatic search would take. The automatic update is `trashFormatsAuto` in `PUT /api/settings` (`formats.trash_auto_update`), and how often it runs is `trashFormatsEveryDays`, 1 (every day) or 7 (every week), stored as `formats.trash_every_days`. `GET /api/custom-formats/trash-update/status` answers `{last, next}`: what the last check found and about when the next one is due.

## Music profiles

With the music module on, **Settings > Finding releases > Quality** ends with a **Music** section. It lists the music profiles. For each profile it shows the formats that it takes (MP3-192 up to FLAC 24bit, worst to best), the format where it stops upgrading (highlighted), what it falls back to, and how many artists use it. Administrators can create, edit and delete music profiles there, drag the fallback order, and choose the default for artists without a profile of their own. The rules are the ones above: a unique name, at least one quality, and a cutoff among the accepted qualities. You cannot delete a profile that is the default or in use. The built-in default is **Lossy (MP3 320)**, which falls back to **Lossless (FLAC)**. Choose the profile of an artist when you add the artist, or later on the page of the artist. See [music.md](./music.md#quality).

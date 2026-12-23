# Subtitles

Mediarium can save subtitles next to your movies and episodes. This page explains where subtitles come from, what the daily limits are and how you control them.

## The switch

Turn subtitles on in **Settings > Library and files > Subtitles**, with **Subtitles for my movies and shows**. When it is off, Mediarium does not fetch subtitles. It also hides the parts of the app that deal with them: the Wanted page has no Subtitles tab, and title pages have no subtitle tools. Mediarium keeps your account, key and language choices for when you turn it on again.

Mediarium always imports subtitles that come inside a download, and always lists them in the files of a title.

For scripts: the switch is the setting `subtitles.enabled` (`subtitlesEnabled` in `GET`/`PUT /api/settings`). While it is off, `/api/subtitles/*`, `/api/movies/{id}/subtitles*` and `/api/episodes/{id}/subtitles*` answer `409` with "Subtitles are switched off".

## Which languages

**Languages to keep**, under **Languages** in **Settings > Library and files > Subtitles**, offers English, Spanish, French, German, Italian, Portuguese (Portugal and Brazil), Dutch, Swedish, Danish, Finnish, Norwegian, Polish, Czech, Slovak, Slovenian, Hungarian, Romanian, Bulgarian, Croatian, Serbian, Bosnian, Ukrainian, Greek, Turkish, Russian, Arabic, Hebrew, Japanese, Korean, Chinese (Simplified and Traditional), Hindi, Persian, Indonesian, Thai, Vietnamese and Catalan. They use the language codes that OpenSubtitles uses (`hr`, `sr`, `bs`, `sl` and so on). OpenSubtitles has only one Serbian code: its Latin and Cyrillic subtitles are both `sr`. Mediarium keeps the file it gets and reads it in the right alphabet. Scripts can send any code of two or three letters (regions like `pt-BR` and `zh-CN` are fine), up to 50 languages in `subtitleLanguages`.

## Where subtitles come from

1. **The release itself.** When Mediarium imports a movie or episode, it copies the subtitle files from the finished download (`.srt`, `.ass`, `.ssa`, `.sub` with `.idx`, and `.sup`) next to the video. It names them as Plex, Jellyfin and Kodi expect: `Movie (2020).en.srt`, `Movie (2020).fr.srt`. This is free and uses none of your daily allowance.
2. **Inside the video.** Many MKV and MP4 files have their own subtitle tracks. Mediarium reads the track list of the file. It reads only the headers, not the video, so it is quick even on a network share. A language that is already in the file counts as done. See [Subtitles inside the video](#subtitles-inside-the-video).
3. **OpenSubtitles, SubDL and add-ons.** For languages that are still missing, Mediarium downloads the subtitle that fits your file best (release group, source, codec) from the sources that you switched on. See [Choosing your sources](#choosing-your-sources).

## Choosing your sources

The **Subtitle sources** card, under the main switch on the Subtitles page, lists the three kinds of source. Each has its own switch:

| Source | What it is | Limits | Needs |
|---|---|---|---|
| **OpenSubtitles** | The biggest subtitle site | about 5 downloads a day, about 20 with a free account | a free API key (official builds include a shared one) |
| **SubDL** | A second site | about 2,000 searches and a few hundred downloads a day | a free API key |
| **Add-ons** | Sites Mediarium has no built-in support for, reached through [Stremio add-ons](#subtitle-add-ons) | each site's own | at least one add-on added |

Mediarium searches every source that is switched on. The best fit for your video file wins, whichever site it comes from. Each row also shows the state of that source: **On**, **Switched off**, **Needs a key** or **On, but the daily limit is reached today**. You enter the key (and, for OpenSubtitles, your account) inside the row. You add and remove add-ons in the **Subtitle add-ons** card below it. The **Use add-ons** switch turns all add-ons on or off together.

Mediarium never asks a source that is switched off. This is true for the automatic download, for a search that you start by hand, for **Get subtitles** and **Search for missing subtitles now**, and for the monthly swap for an exact-file subtitle. What the source would have used does not count towards any limit. The dashboard notice talks only about the limits of the sources that are on. You cannot switch on a source without a key until you save the key. A source that you switched off stays off, also when you replace its key, until you switch it on again.

Some ways to use it:

- **Only SubDL.** Save a SubDL key and switch OpenSubtitles off. (If your build has no OpenSubtitles key and you never added one, it is off already.) Mediarium gets everything from SubDL, and the OpenSubtitles daily limit does not matter. Mediarium cannot find subtitles made for your exact file this way, because only OpenSubtitles can match the file. So the monthly swap does nothing.
- **Only OpenSubtitles.** Leave SubDL without a key, or switch it off.
- **Only add-ons.** Add your add-on, then switch OpenSubtitles and SubDL off. This helps for a language that one site covers better, such as subs.ro for Romanian.
- **Several together.** Leave them all on. When one runs out of downloads for the day, automatic downloading continues with the others.

If you switch every source off, the page says **No subtitle source is switched on**. The dashboard shows the same. The subtitle search and download buttons stay greyed out, with that reason, until you switch one source on.

For scripts: the switches are `openSubtitlesEnabled`, `subdlEnabled` and `subtitleAddonsEnabled` in `GET`/`PUT /api/settings` (stored as `subtitles.opensubtitles_enabled`, `subtitles.subdl_enabled` and `subtitles.addons_enabled`; on unless set to `0`). `GET /api/settings` also lists `subtitleSources`, one entry per source with `id`, `enabled`, `ready` and `state` (`on`, `off`, `needs_key` or `limit`). Switching a source on that has no key answers `400`. `GET /api/subtitles/quota` carries `hasSource` (at least one source is on) and `hasKey` (OpenSubtitles is on, so its limit applies).

## Normal, SDH and forced subtitles

A subtitle comes in three kinds:

- **Normal** is the plain dialogue.
- **SDH** (subtitles for the deaf and hard of hearing) is the dialogue plus descriptions of sounds, like "[door slams]". Some sites call it "hearing impaired".
- **Forced** holds only the lines that are spoken in a different language than the rest of the film, such as a few words of a foreign language. Players show it even when you have subtitles off. OpenSubtitles calls it "foreign parts only".

Pick what you want for each language in **Settings > Library and files > Subtitles**, under **Which kind of subtitle**. It lists the languages that you picked above it:

| Choice | What Mediarium looks for |
|---|---|
| **Normal or SDH** (the default) | one full subtitle, normal or SDH, whichever fits your video best |
| **Normal only** | one full subtitle that is not SDH |
| **SDH only** | one full subtitle for the hard of hearing |
| **Forced only** | only a forced track, no full subtitle |
| **... plus a forced track** | the full subtitle you chose, and a forced track next to it |

In the default, Mediarium never takes a forced track for the full subtitle, even when its release name fits your file best. It saves a subtitle that its source marks as SDH with `.sdh` in the name. Subtitles that Mediarium saved earlier keep their names.

**File names.** Mediarium saves a subtitle next to the video as `Movie (2020).en.srt`, an SDH one as `Movie (2020).en.sdh.srt` and a forced one as `Movie (2020).en.forced.srt`. Plex reads `.forced` and `.sdh` (SDH needs Plex Media Server 1.20.3 or newer). Jellyfin reads `.forced` and `.sdh` in recent versions. Emby reads both too (`.sdh` from Emby Server 4.8). An older server shows the file as a plain subtitle. Mediarium reads the names of files that are already next to a video in the same way. `.forced` and `.foreign` mark a forced track. `.sdh`, `.hi` and `.cc` mark one for the hard of hearing. A file with none of them is a normal subtitle.

**What counts as already there.** A forced file fills only a forced track, never the full subtitle. An SDH file does not meet **Normal only**. A plain file does not meet **SDH only**. Either one meets **Normal or SDH**. Subtitle tracks inside the video count in the same way. Mediarium uses the flags of the file (forced, hearing impaired), or the name of the track when it says *forced* or *SDH*. MP4 tracks have no such flags, so they count as normal. The Wanted page lists a missing forced track as, for example, "English (forced)".

**How each source says what a subtitle is.** OpenSubtitles marks every subtitle as hearing impaired, foreign parts only, or both. Mediarium asks for these marks in the search when your choice needs them. For the default, it asks for nothing extra. It also checks the answer, so it picks the right kind from every source. SubDL marks hearing impaired subtitles. Mediarium recognises a forced one by the word *forced* (or *foreign parts*) in its name or in the comment of the uploader. Subtitle add-ons have no flags in the Stremio protocol, so only those words count. With **Forced only** or **SDH only**, an add-on may find nothing. Mediarium takes a subtitle that is marked both hearing impaired and foreign parts only as SDH, because uploaders often tick both by mistake. A name that starts with the word *forced* counts as part of a title. "Not forced" and "non-SDH" count as neither.

**By hand.** In the subtitle box of a movie or episode, the list marks each result **SDH** or **forced**. Mediarium saves what you download with the matching name. A language that wants a forced track also gets a button, for example **Search English forced**, that lists only forced tracks.

**Swapping for a better one.** The month-long swap for a subtitle made for your exact file (see below) keeps the kind. A forced track is swapped only for a forced one. Under **Normal or SDH**, either kind may replace the other, and Mediarium removes the file it replaces, so you do not end up with both. Mediarium leaves alone a file with the other name that is already there.

Scripts: `GET`/`PUT /api/settings` carry `subtitleProfiles`, an object of language code to `{"full": "either" | "normal" | "sdh" | "none", "forced": true | false}` (`none` always wants the forced track; a language that is not listed has the default; `{}` puts every language back to it). It is stored as `subtitles.profiles`. `GET /api/movies/{id}/subtitles/status` also lists `slots` (`language`, `kind` `full` or `forced`, `present`, `embedded`). `GET /api/movies/{id}/subtitles?lang=en&variant=forced` lists only forced tracks; every result carries `variant` (`sdh`, `forced` or empty), and the download request takes the same `variant`. `/api/subtitles/wanted` names a missing forced track `en.forced`.

## Subtitles inside the video

Subtitle tracks inside an MKV (also WebM) or MP4 (also M4V and MOV) count as there, so nothing is downloaded for a language the video already has. A title's subtitle box shows them as **✓ in the video**.

- A track marked *forced* (only the foreign-language lines), or named "Forced", doesn't count as a full subtitle; it counts only for a [forced track](#normal-sdh-and-forced-subtitles). A track flagged as for the hard of hearing, or named "SDH", counts as an SDH subtitle.
- A track with no language set does not count for any language. An MKV track with no language element at all is English, as the Matroska rules say.
- Picture-based tracks (PGS from Blu-rays, VobSub from DVDs) count as well. If your player cannot show them, switch this off.
- Mediarium ignores QuickTime "text" tracks in MOV files, because they are usually chapter names.

Switch this off with **Count subtitles already inside the video file** under **Languages** in **Settings > Library and files > Subtitles** (stored as `subtitles.count_embedded`; `subtitleCountEmbedded` in `PUT /api/settings`). `GET /api/movies/{id}/subtitles/status` lists the languages found inside the video in `embedded`.

## SubDL

[SubDL](https://subdl.com) is a second place to find subtitles. It is optional and needs a free API key. Create an account at subdl.com and copy the key from your account panel. Then open **API key** in the **SubDL** row of the **Subtitle sources** card in **Settings > Library and files > Subtitles**, and paste the key (stored encrypted as `subtitles.subdl_api_key`; `subdlApiKey` in `PUT /api/settings`; test it with `POST /api/settings/test-service` and `{"service": "subdl"}`).

While SubDL is switched on (it is on as soon as you save a key), every search asks it, together with the other sources that are on. The best fit for your file wins, whichever site it is from. SubDL has no file hash, so "made for this exact file" comes only from OpenSubtitles. A SubDL subtitle can later be swapped for one of those if [upgrades](#subtitles-made-for-your-exact-file) are on. When the OpenSubtitles daily limit is used up, automatic downloads continue with SubDL and the add-ons. A short "too many requests" answer from OpenSubtitles is not the daily limit. Mediarium waits the few seconds that it asks for and tries again. You can also use SubDL without OpenSubtitles: switch OpenSubtitles off, or leave it without a key.

SubDL allows about 2,000 searches a day on a free key and a few hundred downloads a day from one address. Its downloads are zip files. Mediarium takes the SRT out (for an episode, the file named for that episode) and saves only that. When you choose a subtitle by hand, the list says which site each one is from. Scripts: results from SubDL carry `"source": "subdl"` and a `link`; download one with `{"source": "subdl", "link": "...", "language": "en"}`.

**How a title is looked up.** Mediarium first asks OpenSubtitles and SubDL with the TMDB id, which names the title exactly. Neither site has every title under that id. When a site finds nothing, Mediarium asks again with the IMDb id, and then with the title and year. It uses the first answer that has subtitles. It reads up to three pages of results. Suppose a site cannot be reached or refuses the request, and the other sources have nothing. Then the search shows that error instead of "No subtitles found". So you can tell a failed search from an empty one. Mediarium does not remember a failed search, so the next search asks again.

When a lookup returns nothing usable, for any reason, Mediarium tries the next one. For example, if SubDL answers with other languages only, the title lookup goes on. Mediarium accepts any spelling of a language that a site uses ("EN", "en", "english"). It never leaves out a result because its release name differs from your file. Instead, it ranks the list by fit. A subtitle for the hard of hearing stays in the list, just below an equally good plain one. SubDL gets one lookup per call (the id or the title, never both together). If every lookup finds nothing, Mediarium asks SubDL once more with as few filters as possible, and checks the language itself.

**When a search finds nothing.** Under "No subtitles found" there is a collapsed **Details** line. For each site and each lookup, it lists what Mediarium asked and what came back. For example: "SubDL: by TMDB id 661: 0 results, the site answered normally" or "SubDL: by title "The Sixth Sense (1999)": 2 found, all dropped: wrong language (found: FR, DE)". It never shows a key. If you report a missing subtitle, paste these lines. The same lines go to the log. Scripts: `GET /api/movies/{id}/subtitles` and the episode version answer `{"results": [...], "diagnostics": [{"source", "lookup", "value", "bare", "count", "found", "note", "detail"}]}` (they used to answer the list alone).

**The list.** Each result shows the site it came from. For an add-on, this is the name of the add-on. Rating is empty when the source gives nothing to base it on. Add-ons and SubDL have no rating. Fit says how well the release name of the subtitle matches your video (release group, source, resolution, codec). Higher is better. Mediarium names your library file, so its name usually says nothing about the release. So Fit also compares with the name of the release that the file was downloaded as, and with the quality stored for the file (such as Bluray-1080p, which counts for source and resolution). It takes the best of these. A file that Mediarium imported from an existing library has no release name. For that file, Fit has only the stored quality, and stays empty when that matches nothing.

## Subtitle add-ons

For a site that Mediarium does not support by itself, such as [subs.ro](https://subs.ro) or a Hebrew or Arabic subtitle site, you can add an **add-on**. An add-on is a small web service that follows the Stremio add-on protocol (Stremio is a media app with a public add-on format). Mediarium asks the add-on for the subtitles of one title, and the add-on answers with links. Many sites have an add-on, so this one feature covers them all.

To add one, open **Settings > Library and files > Subtitles**, find the **Subtitle add-ons** card, paste the address of the add-on and press **Add add-on**. The address ends in `/manifest.json`. An address that starts with `stremio://` works too. Mediarium reads the manifest first and accepts only add-ons that offer subtitles. **Test** on a row checks that the add-on still answers. **Remove** takes it out. You can add up to eight.

For subs.ro, create a free account on subs.ro, get your API key from subs.ro/api, install its Stremio add-on from the add-on's page with that key, and paste the address it gives you (it contains the key).

Mediarium searches add-ons together with the other sources that are switched on, in automatic downloads and in the list that you pick from by hand. In that list, each result says which site it is from. Mediarium asks add-ons with the IMDb id of the title (read from TMDB), plus the file name and size when there is a file. It leaves out anything in a language that you did not pick. Downloads can be SRT, WebVTT (converted to SRT) or a zip (for an episode, the file named for that episode). Some subtitles use an older Windows code page (a text encoding). This is common for Romanian, Polish, Greek and Hebrew. Mediarium converts them to UTF-8, so players show the letters correctly. The same is true for Chinese (GBK, or Big5 for Traditional), Japanese (Shift-JIS), Korean (EUC-KR) and Thai. For a language where Mediarium knows no older code page, it saves the file as it came. It keeps a UTF-8 file with a single damaged byte as UTF-8.

The address can hold your own key for the site. So Mediarium stores the list encrypted (`subtitles.addons`) and shows only the host. It seals download links in search results with the key of the server, so Mediarium can fetch only links that an add-on really offered. For scripts: an administrator can list them with `GET /api/subtitles/addons` and add one with `POST /api/subtitles/addons` with `{"url": "..."}`, `DELETE /api/subtitles/addons/{id}` and `POST /api/subtitles/addons/{id}/test`. Results carry `"source": "addon"` and a `link` to pass back as it is.

## Hebrew subtitles

Hebrew has two big subtitle sites, Wizdom and Ktuvit. OpenSubtitles and SubDL do not have everything that they have. Here is how to use both.

**Wizdom (built in).** [Wizdom](https://wizdom.xyz) has a public API that needs no key and no account, so Mediarium can ask it directly. It is off until you switch it on. Open **Settings > Library and files > Subtitles**, find the **Wizdom (Hebrew)** card and turn on **Look for Hebrew subtitles on Wizdom**. **Test** checks that the site answers. You also need Hebrew among your subtitle languages.

- Mediarium asks Wizdom only when the language that it searches for is Hebrew. For every other language, it leaves Wizdom out.
- Mediarium searches it together with your other sources, in automatic downloads and in the list that you pick from by hand. There, the result says it is from Wizdom. Mediarium looks up the title by its IMDb id (read from TMDB). Then it picks the best fit for your file by release name, as with the other sources. Wizdom has no file hash, so "made for this exact file" comes only from OpenSubtitles.
- Its downloads are zip files. Mediarium takes the SRT out (for an episode, the file named for that episode). Many Hebrew files use the old Windows Hebrew code page (windows-1255). Mediarium converts those to UTF-8, so players show the letters. It leaves a file that is already UTF-8 as it is. It does not change the text, including the marks that make it read right to left.
- You can use Wizdom without an OpenSubtitles or SubDL key.
- Mediarium sends one search per title and one request per download. It names itself in the User-Agent (`Mediarium`). Wizdom publishes no terms of use and no rate limit, so please do not run huge sweeps against it. If the site is down, a search comes back empty or with an error for that source, and the other sources continue.

**Ktuvit (through an add-on).** [Ktuvit](https://www.ktuvit.me) is not built in. It has no public API (a way for programs to talk to it). Its search is a web page. The download needs a signed-in account, and the sign-in needs a scrambled (hashed) form of your password. A built-in version would have to read its pages with your login, and that breaks whenever the site changes. The site also says nothing about automated use. Use an add-on instead (see [Subtitle add-ons](#subtitle-add-ons)):

1. Open the add-on directory at [stremio-addons.net](https://stremio-addons.net) and search for "Hebrew". Community add-ons for Hebrew subtitles include *Hebrew Subs Multi* (it searches Wizdom, OpenSubtitles, SubDL and a few other sites, and Ktuvit as an option) and *ktuvit-stremio* (Ktuvit only). Other people run them, and they come and go. Check that the one you pick is still updated.
2. On the page of the add-on, copy its address (the install link, or the one that ends in `/manifest.json`; `stremio://` addresses work too). Some add-ons first ask you to enter your own Ktuvit sign-in on a setup page. Then they give you an address that has the sign-in in it.
3. In **Settings > Library and files > Subtitles**, paste it into the **Subtitle add-ons** card and press **Add add-on**.

Mediarium matches add-on subtitles by IMDb id and converts them from windows-1255 to UTF-8 in the same way. If you use an add-on that already includes Wizdom, you can leave the **Wizdom** switch off.

For scripts: the switch is the setting `subtitles.wizdom` (`subtitleWizdom` in `GET`/`PUT /api/settings`), and `POST /api/settings/test-service` with `{"service": "wizdom"}` tests it. Results from Wizdom carry `"source": "wizdom"` and a `link` (the subtitle's number on Wizdom); download one with `{"source": "wizdom", "link": "67081", "language": "he"}`.

## Subtitles that come with a release

- Mediarium reads the language from the file name or its folder: `English.srt`, `2_English.srt`, `Subs/French/track.srt`, `movie.en.srt`, `movie.pt-BR.srt`, `Deutsch.srt`. ISO codes (`en`, `eng`, `fre`, `fra`) and language names (`English`, `Português`) both work. It ignores a language in the middle of a release name (`Movie.2020.FRENCH.1080p`), because that usually describes the audio.
- Mediarium imports every language that it recognises, wanted or not. Only the languages that you picked count as done. So a French file does not stop an English subtitle from being offered.
- Mediarium keeps a `forced` file (foreign-language lines only) as `Movie.en.forced.srt`. It does not count as a full subtitle. Mediarium keeps an `sdh` (hearing-impaired) file as `Movie.en.sdh.srt`. It counts as a full subtitle, unless you chose [**Normal only**](#normal-sdh-and-forced-subtitles) for that language.
- In a season pack, a subtitle goes to the episode named in its file name or folder (`S01E02`). Mediarium skips a subtitle that names no episode, and does not guess. In a single-episode or movie download, the subtitles belong to that video.
- Mediarium ignores sample clips. It never overwrites existing files, and it does not change or delete anything in the download folder.
- Activity records it, for example: `Movie imported with 2 subtitle file(s): en, fr`. When Mediarium downloads a subtitle, it logs the service, for example `Downloaded en subtitle for Heat from SubDL`. So you can see over time which service gives you the most.

## Getting subtitles from OpenSubtitles

Nothing uses your small daily allowance unless you ask for it or tick the automatic option.

- The dashboard shows "N downloaded titles have no subtitles yet" with a **Get subtitles** button. The button opens the Subtitles tab of the Wanted page. The second line mentions the daily limit of OpenSubtitles only while OpenSubtitles is switched on. With only SubDL or add-ons on, there is no count.
- There you can fetch subtitles for the titles that you select, or for everything that is missing. One request works for about a minute. It stops at the daily limit and tells you how many are still waiting, so you can run it again later.
- A manual request also tries again for titles that OpenSubtitles had nothing for lately. The automatic sweep waits three days before it asks again.

To let Mediarium do this for you, tick **Download after each import, and look again every few hours for anything missing** under **Languages** on the Subtitles page. Then press **Save languages**. Mediarium fetches subtitles after each import and sweeps every six hours, always within the daily limit. **Search for missing subtitles now** starts a sweep at once. It needs at least one [source](#choosing-your-sources) switched on.

## Subtitles made for your exact file

When Mediarium searches, it also sends a fingerprint of the video file (the OpenSubtitles file hash, worked out from the first and last 64 KB). Someone may have timed a subtitle against that exact file. The search list marks it **made for this file**, and Mediarium always picks it first, because it is in sync.

Often there is no such subtitle yet, and Mediarium picks the one whose release name fits best. With automatic downloading on, the box **For a month after, swap a subtitle for one made for that exact video file if one turns up** (on by default) makes Mediarium look again every three days for a month. When one appears, it replaces the earlier pick, and Mediarium writes the swap to Activity. It changes only subtitles that it picked itself. It leaves alone a subtitle that you chose by hand, moved in time or edited, and a subtitle next to a video that was replaced. A run swaps at most five subtitles. It keeps a few of the day's downloads free for new imports.

## Daily limits and the free account

OpenSubtitles allows about **5** downloads per 24 hours per internet address without an account, and about **20** with a free OpenSubtitles.com account (VIP accounts get more). Mediarium also keeps requests under 5 per second. These limits belong to OpenSubtitles, so they count only while it is [switched on](#choosing-your-sources).

Mediarium counts what it has used. It also remembers the figures that OpenSubtitles reports with each download (how many are left and when the limit resets), even after a restart. `GET /api/subtitles/quota` returns them, with how many titles and subtitle files are still wanted. When you want more than the day allows, it says so, for example: "42 subtitles wanted, 3 downloads left today. At 5 a day that takes 9 days. A free OpenSubtitles account raises it to about 20 a day."

To add your account, open **Key and account** in the **OpenSubtitles** row of the **Subtitle sources** card. Enter your OpenSubtitles.com username and password under **Your OpenSubtitles.com account (optional)** and press **Save account**. **Test login** checks it. Mediarium stores the password encrypted.

## Shared keys

Official builds include an OpenSubtitles key (and a Trakt key) that everyone shares. When a shared key reaches its limit, the dashboard says so and suggests your own free key. Enter yours in the **OpenSubtitles** row of the **Subtitle sources** card, under **Reaching a limit? Use my own free key**. (The Trakt key is on **Import lists**.) **Switch back to the shared key** in the same row undoes it. `GET /api/usage` shows the requests made and the limits reached per service in the last 24 hours.

## Subtitles in the player

The player on the **Files** card of a title offers the subtitle files that are saved next to the video (named like `Film (2024).en.srt` or `Show - S01E01.fr.srt`, SRT or VTT) in its own subtitle menu (CC). The first one is on. The browser converts SRT files to WebVTT, because browsers read only that. The browser also shows subtitles inside the video file, when it can play that container. The player does not offer other formats, such as `.ass`. The format of the video still decides whether the browser can play it at all.

## Fixing a subtitle that is out of time

On the page of a movie or show, open **Files**. Each `.srt` or `.vtt` subtitle has a **Timing** button:

- **Move by ... seconds**, then **Earlier** or **Later**, shifts every line by that much. Tenths of a second work, for example 1.5.
- **Line up with** another subtitle of the same title that is in time (for example the English one that came with the release). Mediarium compares when the lines start and finds the best offset. It also fixes a subtitle made for another frame rate (25 against 23.976 frames a second), which drifts further out as the film goes on. If the two subtitles do not fit together well (fewer than 40% of the lines match, for example subtitles for another cut of the film), Mediarium changes nothing and says so.
- **Put the original back** undoes all of it. The first time that you change a subtitle, Mediarium keeps the original next to it as `<name>.srt.bak`.

Only the times change. The text, styling and numbering stay as they are. Accounts need the **Subtitles** permission. Scripts: `POST /api/subtitles/timing` with `kind` (`movie` or `series`), `id`, `file` (relative to the title's folder) and one of `shiftMs`, `reference` or `undo: true`.

## Marking a title "no subtitles wanted"

Some titles do not need subtitles, such as a film that you watch in the original language. Select such a title on the Subtitles tab (**Upcoming > Wanted > Subtitles**) and press **Not needed** (administrators only). The title then stays out of the list, the dashboard offer, the automatic sweep and **Get all**. To undo this, tick **Show titles marked as not needed**, select the title and press **Put back on the list**. Over the API: `POST /api/subtitles/dismiss` and `DELETE /api/subtitles/dismiss` with `{"items":[{"kind":"movie","id":1}]}` (`kind` is `movie` or `episode`).

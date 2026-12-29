# Changelog

All notable user-facing changes to Mediarium are recorded here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
version numbers follow [Semantic Versioning](https://semver.org/). Each
release has its own dated section. Changes that aren't released yet collect
under [Unreleased]. How releases are cut: [docs/RELEASING.md](docs/RELEASING.md).

## [Unreleased]

## [4.2.3] - 2026-12-29

### Added
- **Soulseek in automatic music searches (suggestion from thepixlpirate, GitHub #264).** Switch it on under **Settings > Downloading > Download rules > Soulseek through slskd**. It is off by default. You can choose which source Mediarium tries first: Soulseek, Usenet or torrents. It takes only a folder that has the whole album in a quality your profile accepts. If a user can't send the files, it tries up to two more users and then your other sources. See [Soulseek in automatic searches](docs/downloads.md#soulseek-in-automatic-searches).
- **You choose how long a download may wait in a Soulseek user's queue.** It was always 6 hours. You can now pick from 30 minutes to 24 hours.
- **An "Added by" filter in the Library (suggestion from CodedNil, GitHub #226).** Administrators can show only the movies or shows that one person added. The list names each person with how many titles they added. **No account recorded** shows the titles that came from import lists, folder scans or older versions. The filter appears when there is more than one choice. See [Your library](docs/library.md#who-added-a-title).
- **A look for new browsers (idea from HenryMBaldwin, GitHub discussion #267).** Administrators can pick it under **Settings > Basics > General > Light or dark**: dark or light, with or without the Simple look. Everyone starts with it, also on the sign-in page. A look that somebody picked in a browser stays as it is.
- **The docs mention a provider for OpenTofu and Terraform (pull request from eduvhc, GitHub #265).** It is made and kept by a user, not by this project. See [OpenTofu and Terraform](docs/config-file.md#opentofu-and-terraform).
- **H.266 (VVC) video is recognised.** Mediarium reads `x266`, `H.266` and `VVC` in release names, and it finds the codec in MKV and MP4 files. It shows in the file details, the Library's codec filter and file names.
- **Redux and Encore are read as editions of a movie.** They count only after the title and the year, so a movie that is called "Encore" keeps its name.

### Fixed
- **A fault at your Usenet provider is no longer shown as a wrong password.** Some providers answer "400 DENIED" to a sign-in when their servers have trouble. Mediarium said that the username and password were refused or that the subscription had ended. It now says that the news server isn't available right now.
- **Anime folders can be changed while Anime is switched off (reported by soulchainer, cause found by wesleysmyth, GitHub discussion #269).** Mediarium keeps using these folders, so it warned when one was missing, but no page showed them. The fields now stay under **Settings > Basics > Media types** as long as a folder is set. The Dashboard and the warnings call them the anime folders, not "Movies folder 3".
- **A long folder path no longer sticks out of its card on the Dashboard.** The path is cut short; hold the pointer over it to see all of it.
- **Archives inside archives are unpacked (sample case reported by nightraveth, GitHub #270).** Some Usenet releases are an archive that holds more archives. Mediarium unpacked only the outer one, found no video and blocked the release. It now unpacks up to three levels when nothing but archives came out. A sample clip next to the archives no longer gets the release blocked.
- **A Soulseek download that only waits no longer holds up your other downloads.** With one download at a time, a user with a long queue could block everything for hours. The waiting download now lets the next one start.
- **Mediarium cleans up in slskd when it gives up on a user.** The files that still waited stayed in slskd's queue and could download later for nothing. Another user with the same folder is also no longer blocked together with the one that failed.
- **One "Download failed" message, not one for every broken release.** When a release is broken, Mediarium tries another one. Each broken release sent its own message, even when a later one worked. The message now comes only when no other release takes over. Activity still lists every failure.
- **Posters on an iPhone no longer stay empty until you turn the phone.** Each movie card used several drawing layers around its picture, and an iPhone could leave the picture out. On touch screens a card now uses one simple shape, and the picture is drawn together with the card. The ticket looks the same, without the soft shadow behind it.
- **No empty strip under the bottom bar when you open the app on an iPhone.** The app on the home screen could open too short, and only turning the phone fixed it. The page now asks for the whole screen at the start.
- **The side strip of a foldable iPhone held sideways is no longer empty.** The profile and theme buttons were meant to be there, but the iPhone cut them off. The strip is now a panel under the clock with your profile, the theme and the tool buttons (players, help, report a problem, GitHub, support). The search field in the header is wider too.
- **Posters load before you reach them.** They start about two screens early. Discover no longer asks for all of its posters at once, so the ones on the screen come first.
- **The installed app spends less time on its saved pictures.** It cleans up its saved pictures now and then, not after each one. A second try for a picture that hung goes straight to the server.
- **A tap no longer tilts a movie card on a touch screen.**
- **The search icon in the top bar is sharp again.** The blurred glass of the search field covered it.
- **An open list stays on the screen on a phone.** A list with a long name in it, such as a folder path, could stick out on the right and make the whole page slide sideways. It now moves to the left to fit.
- **The Simple look is now plain on the last setup step and on Media types.** The last step still had a glow, a coloured strip and a rounded card, and the Media types cards still had shaped corners and shading.

## [4.2.2] - 2026-12-23

### Added
- **"Prefer the smallest file" on a quality profile (suggestion from SanketBaraiya, GitHub #223).** It is off by default. When you switch it on, Mediarium takes the smallest file among releases that are equal in every other way. It is the last rule of the ranking, so quality, language, score, indexer priority, protocol and seeders still decide first. Find it in the profile editor. See [Quality profiles](docs/quality-profiles.md#prefer-the-smallest-file).
- **tofa media server (suggestion from nexus4004, GitHub #202).** Pick **tofa** under **Settings > Media servers and apps > Media servers**, enter the address you open tofa at and an API key with full access (made in the API section of tofa's admin area). After each import Mediarium asks tofa to scan just the new folder, **Refresh now** scans every library, and **Test** lists the libraries. If tofa refuses a scan, the message shows tofa's own words. A key limited to read only cannot start scans. See [Media servers](docs/media-servers.md#tofa).

### Changed
- **"Symlinks may point into" is also on the Usenet card.** Downloaders that pretend to be SABnzbd and hand over symlinks into a mounted drive (AltMount, NzbDav, AIOStreams, Decypharr) can now be set up without a torrent client. It is the same setting as on the Torrents card, so changing it in one place changes it in both (GitHub #234). See [Symlinks from a Usenet downloader](docs/downloads.md#symlinks-from-a-usenet-downloader).
- **The app opens faster.** The three fonts are now WOFF2 files, about 20 percent smaller to download (198 KB down to 155 KB). The sign-in page, the command window (Ctrl+K), the report window, the "What's new" note and the now-playing panel load only when they are first used, so the main script is 9 percent smaller for everyone who is signed in.
- **Clearer first steps.** An empty Activity page and an empty Calendar now have a link to search for a movie or show. The "Add a download provider" hint on the dashboard says a torrent indexer works too. The setup wizard explains the Library paths step without Docker words first, and the VPN step says it can be skipped. A failed dashboard load has a **Try again** button.
- **Help for a folder that cannot be written to.** A failed download whose reason is "permission denied" or "read-only" now explains what happened and where to look, instead of the general message.
- **The Dashboard opens faster on a big library.** The sizes of your files are now read 16 at a time instead of one by one, and they are worked out at start instead of when you first open the Dashboard. The recently added list no longer works out the state of every show to show a dozen. The numbers on the page are the same.
- **One word for a movie in the app.** A few screens and messages said "film" (for example in the Calendar filter and in collection and list messages). They now say "movie", and the delete and recycle bin questions say "permanently" instead of "for good". All languages are updated.
- **Plainer and corrected documentation.** Many pages are shorter and easier to read. Several wrong menu names, button names, defaults and limits are fixed (for example the seed ratio and seed time limits, the Torrents page name, and where the scripts and Address of Mediarium settings are). The FEATURES list now covers 4.1.5 to 4.2.1. New short sections cover pausing downloads while someone is watching, the artwork address, and the Other routes.
- **More names on the credits list.** The About page and `docs/community.md` now also thank theshadillac, WassawRoki, shinjuku712, yannicschuller, dxtrlws, lazy-adams and Deemer15 on GitHub, and neoblitz on Reddit, for ideas and reports that earlier releases already used.
- **Shorter messages for a number that is out of range.** A box that needs a number now says what to type, for example Use a whole number from 1 to 168, in every language. The old wording repeated the word number.
- **Shorter hints in Settings.** Long hint paragraphs (Audio language, Also search titles in, Anime numbering, TVmaze air times, UDP trackers and DHT, Reject programs, Skip duplicates, TheTVDB, Tell people when their request is answered, IRC announce, anime release groups, torrent seeding limits, Size limits, Sign in through your reverse proxy and Cloud backups) are now short sentences with the main point first. Extra detail moved into the small info button next to the text. The meaning did not change, in every language.

### Security
- **A Usenet release can no longer make Mediarium remove torrents from your download client.** Please update if you use the built-in Usenet downloader and qBittorrent, Transmission or a similar client with **Remove from the client after import** switched on. That option is off by default. A specially made release could use it to remove other torrents and their files. Mediarium now refuses such a release, and it only removes a torrent that it sent to the client itself. Reported privately by Adam Palmer (CWA Security, adam-palmer1 on GitHub).

### Fixed
- **Videos unpacked without a file extension are found (reported and fixed by leestow, GitHub #261, #262).** Some Usenet releases hold a video with a random name and no extension. The built-in downloader now reads the file header, adds `.mkv`, `.mp4` or `.mov` to a copy, and imports it as usual. The original name stays for repair and retries.
- **You can pick a .torrent file on an iPhone or iPad (reported by thepixlpirate, GitHub #263).** iOS does not know the .torrent type and grayed those files out. The file pickers on iOS now show every file. Mediarium checks the file after you pick it.
- **The setup wizard opens on the step you were on after a reload.** Before, a reload sent you back to the first step. What you saved stays saved. This browser remembers only the step.
- **The missing TMDB key notice on Discover shows one link.** A member who is not an administrator sees plain text that tells them to ask the administrator.
- **An indexer that crashes on every search is paused like any other failing indexer.** Before, the crash was not counted, so the indexer was asked again and again.
- **One unreadable subfolder no longer fails an import from a download client.** Mediarium skips that folder and links the files it can read. The import still fails when nothing can be read.
- **A torrent client that sends one odd value no longer hides all its torrents.** Some programs that copy the qBittorrent API send a number as text, or a whole number with a fraction. Mediarium now reads each torrent on its own and fixes the odd field. Before, one such torrent made the whole list unreadable, and a healthy download could fail after three minutes.
- **SABnzbd copies that send numbers as text (or text as numbers) work.** The job list is read even when a size, a percent or a date has the other type. Before, Mediarium said the address did not answer like the downloader.
- **NZBGet jobs that it deletes for missing articles count as a bad release.** They were treated as deleted by hand, so the release was not blocklisted and could be picked again. Now it is blocklisted and Mediarium looks for another release.
- **Releases with no download link are left out of search results.** An automatic search could pick one, and the grab then failed.
- **An age limit now also holds in Search.** A basic account with an age limit could pick a release in Search for a movie or show above its limit that was not in the library yet, and that added the title. It is now refused like any other add, with the message that names the rating.
- **Adding an album to an artist needs the same rights as any other add.** An account with the Search now and monitoring permission could add an album even when the Music type was off for it or **Add titles themselves** was off. Both are now needed, as they already were for **Add it by hand**.
- **An API key can no longer read your secret calendar or Kobo address.** The key is told that the address is on, and the page you are signed in to still shows it. Both addresses keep working after a key is revoked, so only a signed-in browser may read them.
- **Settings pages tidied after a review of every page.** Every on/off switch on the settings pages now shows **On** or **Off** next to it (several, such as the torrent options and the monitoring switches, did not). A long folder path in a switch hint no longer runs out of its card (Backup). The **Save** button under a drop-down is no longer pressed against it (Usenet, Debrid and download client cards), and the Save button on the torrent client settings is no longer stretched across the card. Labels over a drop-down in a form start at the left edge instead of being centred. On Quality, the release name box in **Try this profile** uses the full width, and the size limits fold-away has a name (**Limits per quality**) instead of only the word Off. On the VPN page, **Or choose the file** is now a real button that can be used with the keyboard. The Channel archiver warning is one sentence, and the Name box on your profile has a shorter hint. All languages are updated.
- **Release names are read better.** `10bit` and `Hi10P` are no longer part of the title (`Show.Name.10bit.1080p` was read as the show `Show Name 10bit`). A site name in front, such as `www.example.org - Show.Name.S01E02`, is left out of the title. A pack written as `S01.S02.S03` now covers the last season.
- **A file that takes its name from the release is named cleaner.** A site name in front (`www.example.org - `) and runs of spaces are no longer copied into the file name.
- **"Remove from SABnzbd after import" no longer deletes the files behind symlinks.** When a finished Usenet job holds symlinks into a mounted drive, only the job is removed from the downloader. Its files and folder stay, because the library's links still need them, as already happened with torrents. Real files are removed as before (GitHub #234).
- **The watched-status message names the right menu.** When no Plex, Jellyfin or Emby server is switched on, the message now says **Settings > Media servers and apps > Media servers** (it said "Connections").
- **A poster that does not exist no longer tries again every time you switch back to the app.** It now waits at least 30 seconds before it tries again. A poster that is still loading is no longer left without its next try when you scroll it out of view.
- **An old tab left open across an update no longer shows "Something went wrong".** When a part of the app (sign-in, Ctrl+K, report, "What's new", the player panel) cannot be loaded, the page now reloads once, and a failed small window just stays closed.
- **Release type buttons on Discover no longer break inside a word on a phone.** Albums and Singles were split as "Album" and "s".
- **The help icon on the Wanted page stays beside the tabs on a phone.** It used to drop to a line of its own.
- **The calendar filters have more space between them.** The tick box and the Films list no longer read as one sentence.
- **Posters that hang on a phone now load.** On an iPhone, an installed app that woke from the background could leave posters loading for ever, because the phone dropped the connections without any error. A poster that does not load within 9 seconds near the screen is now asked for again (as a plain JPEG, up to three tries). Posters also start again when the app comes back to the front or the network returns, and other pictures that hung or broke are started again then too. The app also keeps finished posters in its own store (up to 500), so a phone that empties its picture cache does not need to download them again.
- **Small phone fixes.** Fields smaller than 16 pixels no longer zoom the page on iPhone when you tap them (tags, indexer priority, naming, import folder, IRC and the VPN config box). Round icon buttons no longer stay highlighted after a tap, and taps no longer flash grey.
- **A `MEDIARIUM_ADMIN_API_KEY` saved with a trailing space or line break now works.** A key kept in a `.env` file with Windows line endings could never match what a client sends, because a header loses the spaces and line breaks around its value. The key is now trimmed, and a key with a line break inside it is refused with a message in the log.
- **A second repack or proper (`REPACK2`, `PROPER2`) counts as a fix.** It was not recognised, so it did not win over the first release.
- **A notification can now be set up for requests.** The notification form had no **Requests** choice, so a notification made in the app never told you about new requests, problem reports or removal requests. It is now in the list and ticked for new notifications.
- **Empty folders and bad intervals are refused with a clear message.** Saving the movies, TV or downloads folder empty used to say Saved while the old folder stayed. It now asks you to pick a folder. The messages for the two automation intervals now say what to enter, for example Use a whole number of hours from 1 to 168.
- **The Folders page checks your folders when you save.** If a folder is missing or Mediarium cannot write to it, the message says so at once and names the folder, and the note under the field updates without a reload. The Save button now sits under the library folders, close to the fields, and again under the second copies.
- **Small layout fixes in Settings.** The **No lists yet** note on Import lists sits inside its card. The Linked services description no longer names ListenBrainz while Music is off. The note that Ebooks are switched off (on the e-reader card) uses the normal note style, not the red error style. The new API key row lines up the name box, the button and the Read-only choice. The username and password boxes in Move from other apps (NZBGet) are full width. The side menu shows page names such as **Other apps** and **Your profile** without cutting off the last letters. The empty gap under **Client settings** on the Torrents page is gone.
- **The keyboard focus ring is easier to see in the light theme.** On the side menu, the help icons and the Activity counters the ring was a faint tint. It is now a solid colour that stands out from the page. Tab, textarea, summary and menu items use the same ring.
- **Screen readers hear the highlighted choice in drop-down lists and action menus.** The arrow keys already moved the highlight, but it was not announced.
- **The account menu works with the keyboard.** Down arrow opens it, the arrow keys, Home and End move between the items, and Escape closes it and puts the focus back on the avatar. The avatar button is named after you instead of "M".
- **After you open a page from a card or link, the keyboard focus stays on the page.** It used to fall back to the top of the document, so the next Tab started at the skip link.
- **The user guide window keeps the keyboard inside it.** Tab used to move on to the page behind the window. It now goes round the controls of the window, like other windows.
- **Escape closes the "+N more" list on the Calendar.** The focus goes back to the button that opened it.
- **Escape closes two more windows.** The "This account can only look" notice closes with Escape. The question about anonymous numbers treats Escape as "Ask me later", never as Yes or No.
- **Escape closes the Tags list in Library select mode.** The focus goes back to the Tags button.

## [4.2.1] - 2026-12-19

### Added
- **Simple look.** A new switch under Settings > Basics > General > Light or dark. It makes the app plainer: no animations, glow, gradients or background pictures, flat posters instead of ticket, TV and record shapes, calm greys with one blue accent, the system font and smaller corners. It works with light and dark, and it is kept in each browser.
- **Set up without a browser.** `MEDIARIUM_ADMIN_USERNAME` and `MEDIARIUM_ADMIN_PASSWORD` make the first administrator at the first start, and `MEDIARIUM_ADMIN_API_KEY` gives that account an API key you choose. All three also work as `NAME_FILE`. They do nothing once an account exists. ([Setting up without a browser](docs/INSTALL.md#setting-up-without-a-browser)). Pull request from eduvhc, GitHub #256.

### Fixed
- **The Manage menu on a title page is no longer see-through.** The overview and the facts under it were drawn on top of the open menu, so their text showed through its choices. (Reported by mirisbowring, GitHub #253. Fix from kryptamine, GitHub PR #255)
- **NZBIndex no longer asks for an API key.** The add form said no account is needed, but still required a key. The key field is now optional for NZBIndex. (Reported by knabach-png, GitHub #254)
- **A release Real-Debrid refuses as infringing is blocklisted.** Real-Debrid answers some releases with "infringing file" (HTTP 451). Mediarium treated this like a setup problem, so the next search grabbed the same release again, often many times in a row, and used up the grab limit. Now the release goes on the blocklist and the next search picks another one. (Pull request from blind0wl, GitHub PR #260)

## [4.2.0] - 2026-12-13

### Added
- **Rolling window for a show.** A new **Keep ahead** choice on a show's page (Off, 1, 2, 3, 5, 10 or 20 episodes) keeps only the next episodes after the last one you watched, and stops looking for the rest. It moves forward as you watch. Nothing is ever deleted, and episodes that already have a file are never changed. It needs "What's been watched" switched on; without watch data it does nothing and says why. (Idea from koendevries, GitHub #245)
- **Search for titles in your own language.** New list under Settings > Finding releases > Quality > "Also search titles in". Pick languages (for example Russian) and Mediarium also searches your indexers for the titles TMDB lists in them, and takes releases named that way, for movies and shows, in automatic and manual search. At most four extra titles per movie or show. It does not change your audio language. Off by default. (Idea from Andrey, in-app report form)
- **Custom format score before quality order.** A new switch on each quality profile (off by default). Inside one quality or quality group, the higher score now wins first and the usual order (Bluray over WEB-DL) only settles equal scores, like in Radarr and Sonarr. A better quality group still always wins. Setting `scoreBeforeSubQuality` in the API and in the config file. (Idea from Salih800, GitHub #224)
- **Compare before you replace.** When you pick a release for a title that already has a file, the "Replace the file you have?" question now shows the file you have next to the new release: quality, size, video, resolution, audio, languages, score, release group and runtime, and a line on why it counts as an upgrade. (Idea from nexus4004, GitHub #236)
- **Keep seeding from your library (built-in torrent client, off by default).** If a torrent is imported as a copy (library on another drive, so no hardlink), Mediarium can now point the torrent at the file in your library and delete the extra copy in the downloads folder, so the data is on disk once and seeding carries on under the same ratio and time rules. Every piece is checked against the torrent first, and nothing is deleted if anything doesn't match. If you later move, replace, edit or delete a library file, the torrent stops seeding and nothing in your library is touched. Switch it on under Settings > Downloading > Torrents. Hardlink imports already needed no extra space, and the docs now explain that setup for the built-in client, qBittorrent and Transmission (Seed from the library, in the Downloading docs). (Idea from CodedNil, GitHub #248)
- **A Manage menu on title pages.** The rarely used buttons (Replace with a smaller version, Rescan files, Unlink file, Delete file, Remove on a movie; the complete-series search, Refresh episodes, Rescan files, Remove on a show) are folded into one Manage menu with a short line under each. Watch, the search and Choose a release stay in front, right under the name and chips instead of at the bottom of the hero. (Idea from JCQuintas, GitHub #228)
- **Requests show on the title's page.** An account that has to ask sees Request instead of Add to library. After asking, the page says "Requested by you · waiting for approval" and the button becomes Cancel request. (Idea from JCQuintas, GitHub #228)
- **One status word per season.** Each season is one row with a progress bar and Complete, Missing 4, Airing, Not aired yet or Not monitored. Amber is only for monitored episodes that have aired and are not downloaded, and Find missing only shows then. (Idea from JCQuintas, GitHub #229)
- **Artwork and previews fold into one row in Files.** The many small pictures (artwork, preview frames) no longer fill the list. (Idea from JCQuintas, GitHub #231)

### Changed
- **The show's tag matches its card in the Library.** It says Partial 110/212, Downloading 40%, Pending and so on; the "Monitoring: ..." line moved under the Monitored switch. (Idea from JCQuintas, GitHub #228)
- **Season and episode file actions are in a "..." menu.** Delete files on a season, and Link a file, Unlink file and Delete file on an episode, no longer repeat as buttons on every line. Episodes that have not aired no longer offer Link a file. (Idea from JCQuintas, GitHub #229, #230)
- **Episode air dates and "First aired" are written in your language** like the dates on a movie's page. (Idea from JCQuintas, GitHub #232)
- **The cast is listed once.** The "Starring" line in the hero is gone; the Cast card stays. A downloaded movie's Monitored switch says "Keeps looking for a better copy." (Idea from JCQuintas, GitHub #228)
- **The Second copies card and the subtitle allowance only show when they matter.** The card waits until a folder for second copies is set, and the daily subtitle allowance only shows when a subtitle is missing or you searched for one. (Idea from JCQuintas, GitHub #231)
- **A show page that is loading shows the same skeleton as a movie page.** (Idea from JCQuintas, GitHub #232)

### Fixed
- **An RSS list set to "Movies only" no longer downloads shows.** With **Also download from this feed** on, the download step did not look at the list's Movies or Shows choice, so season packs and episodes for shows in your library were fetched from a movies-only feed. The choice now applies to downloads too, and to titles the list had noted before you changed it. (Reported by mirisbowring on GitHub, #250)
- **Two music artists with the same name can now have their own folders.** On an artist's page, administrators can set a folder name (for example `Ankor (Death Metal)`) under "Folder on disk". New downloads go into that folder, and a library scan attaches a folder of that name to the right artist. When you add a second artist with a name that is already in your library, and MusicBrainz gives a note to tell them apart, its folder starts as `Name (note)`. Nothing is moved by saving the name. (Reported from the in-app report form, 13 Dec 2026)
- **A magnet with a tracker the torrent client cannot use no longer fails the download.** Some sites put a whole PHP list of trackers into one `tr` value, or add a tracker with an address type the client does not speak (such as `wss://`). That used to crash the download with `unknown scheme`, and the next one in the queue looked stuck behind it. The real tracker addresses are now picked out of such a list, and one that cannot be used is left out, so the torrent still starts. Written by memnos on GitHub as a pull request (#251).
- **Text on a bright backdrop was hard to read.** The backdrop is now darker behind the text. The genre text on the paper cards is a little darker too, so it passes the contrast check. (Idea from JCQuintas, GitHub #228, #231)
- **Help buttons ("i") were too small to press.** The visible dot is the same, the area you can press is at least 24 px (44 px on touch). Season toggles and episode tick boxes are bigger as well, and the season name is a real heading again. (Idea from JCQuintas, GitHub #229, #232)
- **The tag next to the title was cut off on phones** ("Downloaded · Bluray-1080p"). It wraps now. (Idea from JCQuintas, GitHub #228)
- **A show not in your library could list one season more than its cards.** The Seasons fact now counts the cards. (Idea from JCQuintas, GitHub #228)

## [4.1.5] - 2026-12-12

### Added
- **Backups now include your custom indexer definitions and the album covers you uploaded.** They go into the backup zip and are put back by a restore (up to 200 MB; the folders they replace are kept in the `before-restore` folder). Backups made earlier restore as before and leave those folders alone. The `scripts` folder is still not part of a backup, on purpose: copy it by hand.

### Changed
- **Books in the add panel open their page.** The cover and title of a search result now link to the book's page, so you can read about a book before adding it. (Idea from LunchboxLingo, website form.)
- **Plainer documentation.** Rewrote the documentation in plainer English.
- **A little faster to open.** The two main fonts now start loading with the page instead of after the styles, and the server lets the browser keep them for a week. Pages that refresh themselves while something runs (import lists, other items, the quiet-for-a-while card) now stop while the tab is in the background.
- **Activity page and Downloads list answer faster on a big install.** The Activity page (and its search box) no longer reads through every per-title history line to find the lines it shows: with 100,000 lines of history it went from about 95 ms to 1 ms, and a search from several seconds to a couple of milliseconds. The Downloads list now remembers what it read from each release name, so the page that refreshes every few seconds costs a sixth of what it did (about 50 ms down to 9 ms for 400 downloads).

### Fixed
- **Security scan findings in the libraries Mediarium is built with.** The build now uses Go 1.26.12, `golang.org/x/net` v0.64.0, `golang.org/x/crypto` v0.60.0 and `github.com/beevik/etree` v1.7.1. The scan had reported excess work and memory use in the web stack (GO-2026-7052, GO-2026-7051, GO-2026-7049, GO-2026-7039, GO-2026-7037) and crashes or injection while reading ebook XML (GO-2026-6817, GO-2026-6816, GO-2026-6815, GO-2026-6814). The suggested bump came with memnos's pull request on GitHub (#251).
- **"Coming up" on the dashboard is in date order.** Episodes whose air time moves them to another day on your clock could sit out of order in the list. The list is now sorted by the day shown. (Reported through the website form.)
- **The image picks up the zlib 1.4 security fix.** The final image now runs `apk upgrade`, so Alpine fixes that are newer than the base image tag are included (CVE-2026-4738). Thanks to the person who reported it privately through GitHub.
- **A code-scanning warning in the notification settings** (a size calculation CodeQL flagged) is gone.
- **The notification settings are translated.**
- **The "passkeys aren't switched on" note on the Security page is translated.** It showed in English in every other language.
- **Discover no longer shows empty Movies and TV shows headings before a TMDB key is added.** The note about adding the key is all that shows.
- **Removing a book with its files no longer leaves a download running.** A running download of the book is now cancelled first (as for movies, shows and albums), and the book's files are only deleted after both formats have passed the safety check, so a refusal can no longer come after the ebook is already gone. The same order now applies to an Other item.
- **Removing an artist with its files also takes an album that finished importing at that moment.** The album folders are looked up again after the downloads are cancelled.
- **An album on several discs, numbered straight through (CD2 starting at 13), is matched on import** even when the file names differ from the track titles.
- **A Prowlarr indexer that could not be removed is tried again at the next sync,** instead of being forgotten and left behind. Unlinking Prowlarr now waits for a sync in progress.
- **Movies carry `movieFileId`,** as Radarr's own list does.
- **Book and Other downloads now send the "Added" notification.** Movies, shows and albums already told your notification targets when a release was sent to download. Books, audiobooks and Other items never did, so a target set to "Added" stayed silent for them.
- **A show or film called "Sample" is no longer skipped on import.** A file with the word "sample" in its name was always taken for a release sample. Now it is only skipped when it is small (or sits in a Sample folder).
- **Wrong sign-in tries no longer write what was typed into the log.** If the name typed does not belong to an account (a password typed into the name box, say), the log keeps only its length and a short fingerprint.
- **Book series addresses with ".." are refused.**
- **Removing a title no longer half-works.** When removing a movie or show together with its files was refused (its files sit outside your library folder), its second copies had already been removed by then. The check now comes first, so a refused removal leaves everything as it was. The same goes for a second copy whose own file is refused: the other copies stay too.

## [4.1.4] - 2026-12-06

### Added
- **A Download button on files (#237, thanks to mirisbowring on GitHub).** In the **Files** list of a movie, show or album, a video, song or picture now has a **Download** button next to **Play** that saves the file on your device. See [Add a download by hand](docs/activity.md#add-a-download-by-hand) for the other direction.

- **Wait for the whole season, then take the pack (#240, thanks to SanketBaraiya on GitHub).** On a show's page, **Season packs** has a new choice, **Wait for the whole season, then take the pack**. Mediarium doesn't grab that show's episodes one by one while the season airs. It says so in the show's history, and when the last episode has aired it looks for the season pack. If none turns up, the episodes are fetched one by one as before. A search you start by hand still looks right away. See [Quality profiles](docs/quality-profiles.md).

- **Custom headers on webhook notifications (#243, thanks to andyburri on GitHub).** The **Webhook** notification method has a **Headers** list, so a service that wants `Authorization: Bearer ...` or an `X-Api-Key` can be reached. The values are stored encrypted, never shown again and kept out of the test log. See [Notifications](docs/notifications.md).

### Changed
- **Add a download by hand: add it anyway (in-app report).** When the release name says another season than the one you chose (a show whose seasons are called parts, like Lupin on Netflix, or numbered differently from the movie database), the message now has an **Add it anyway** button. Before, the download could not be added at all.

### Fixed
- **Posters that did not show on an iPhone.** When a poster fails to load, the page now tries once more with a plain JPEG from this server before it gives up, and the server forgets a failed picture after 15 seconds instead of a minute.
- **A daily show's extra search names are now searched by air date (#241, thanks to richdog66 on GitHub).** An extra search name used S01E01 even for a show set to Daily (by air date). Every name the show goes by now gets the by-air-date search too.
- **Season packs on Russian and Ukrainian trackers (#246, thanks to nar10z on GitHub).** Season searches also ask those indexers for "Title Сезон 3", and releases named «Сезон 3», «Сезон: 3» or «3 сезон» are recognised as season packs instead of being turned away as the wrong title.
- **The queue lists of the Radarr/Sonarr/Lidarr-compatible API ignored the id filters (#244, thanks to brezinajn on GitHub).** `movieIds`, `seriesIds`, `episodeIds`, `artistIds` and `albumIds` (and the single `movieId`/`seriesId` on `queue/details`) now narrow the list, so apps such as Silo no longer show progress for things that are not downloading.
- **TreZzoR and similar indexers: the Test said nothing useful (#247, thanks to scarzxx on GitHub).** The Test only looked at movie and TV categories and now tries without a category filter before it gives up. When it still finds nothing it says what it searched and suggests a real search.

### Security
- Updated the DTLS library to pion/dtls 3.1.14, which fixes a client-authentication bypass (two GitHub advisories, one rated critical), on top of the handshake and record-checking fixes of 3.1.13.
- Updated React Router to 7.18.7, which fixes two advisories (denial of service and prototype pollution) in code the app does not use.

## [4.1.3] - 2026-11-30

### Added
- **My Stats (#213, thanks to mirisbowring on GitHub), first step.** **Settings > People and access > My Stats** shows every account what it asked for and whether each request is waiting, on its way or available, what it added itself, and the list of its requests. Administrators also see everyone's numbers on the same page, and **View stats** on each account in **All accounts** opens that person's page. Watch history and Tracearr come in a later step. See [Accounts](docs/accounts.md#my-stats).
- **Steven Lu's popular movies as an import list (#221, thanks to BB-BenBridges on GitHub).** Under **Settings > Library and files > Import lists**, **Steven Lu's popular movies** is a new source, the same list Radarr has built in. There is nothing to paste: pick it, choose a quality profile and a folder, and the popular movies are added a few at a time like from any other list. See [Import lists](docs/lists.md).
- **Add a whole-series pack by hand (#219, thanks to Salih800 on GitHub).** In **Add a download by hand**, the season list for a show now starts with **Every season (the whole series)**. Use it for a pack that holds all the seasons, even when its name doesn't say so. See [Activity](docs/activity.md#add-a-download-by-hand).
- **Sort the book library by series (idea from Marco, in-app report).** The **Sort** menu on the Ebooks and Audiobooks library has a new **Series** choice. The books of a series sit together in reading order, and books without a series come after them. See [Books](docs/books.md#series).

- **A grab limit per indexer (#235, thanks to mirisbowring on GitHub).** Some indexers allow unlimited searches but only a number of downloads a day. Edit the indexer and fill in **Grabs per day**: once that many releases were grabbed from it today (UTC), automatic searches, the check for new releases and IRC announces leave it alone until midnight and use the other indexers. Releases you pick by hand are never refused. The card shows "12 of 200 grabs today". See [Indexers](docs/indexers.md#daily-limits).
- **Keep an indexer for hand searches only (#225, thanks to SanketBaraiya on GitHub).** Edit an indexer and tick **Only use when I search by hand**: automatic searches, the check for new releases and IRC announces then leave it alone, and only **Choose a release** asks it. See [Indexers](docs/indexers.md#daily-limits).

### Fixed
- **More fields for Arrmatey and other apps (#215, thanks to balkie31 on GitHub).** A Radarr-style movie file now has `qualityCutoffNotMet`, and a Lidarr-style artist and album have `ratings`, which those apps require to open the movie or music list.
- **Size conditions of custom formats never matched (#222, thanks to sammcf on GitHub).** The score of a release was worked out from its name only, so a format with a Size condition always scored 0. The size the indexer gives is now used in the release list, in the automatic pick, in the minimum format score and in the profile simulator. See [Quality profiles](docs/quality-profiles.md).
- **An episode that airs later today was flagged missing (#230, thanks to JCQuintas on GitHub).** The show page compared dates only, so the episode due this evening already had the amber missing badge, its season the missing dot and a **Find missing** button. It now counts an episode as aired once its exact air time has passed (the end of the day when there is no time), and shows it as unaired until then.
- **A movie's page ignored the download queue (#228, thanks to JCQuintas on GitHub).** The status at the top said "Waiting for a release" for a movie that was queued, paused or failed, while its card in the library said so. The page now shows the same status as the card, with the percentage while it downloads.
- **A release grabbed with your own numbering could not start (#233, thanks to andyburri on GitHub).** With **Custom numbering and names** set (library season 1 is release season 8), the grab was accepted and shown as S01E06, but when the queue started the download it read the name as season 8 again, found no such season and failed with "Those episodes are already in your library." The queue now reads the name through the show's own numbering, the same as the grab does.
- **SABnzbd look-alikes such as AltMount could not be added (#234, thanks to Bayharbourbutcher1 on GitHub).** Some of them only answer under `/sabnzbd/api`, and Mediarium cut `/sabnzbd` off the address you typed, so it asked in the wrong place and said "That address answered, but not like SABnzbd." If the plain address gets no answer, it now tries the one with `/sabnzbd` as you typed it, and remembers which worked. See [Downloads](docs/downloads.md#sabnzbd-and-nzbget).

## [4.1.2] - 2026-11-24

### Added
- **A green box of what finished since you last looked (#216, thanks to Speedymr01 on GitHub).** At the top of the **Activity** page, downloads that finished after you last had the page open are listed once in a green box. With more than one, it shows the newest and **Show all** opens the rest. **Got it**, or leaving the page, marks them as seen. It remembers per browser.
- **An In folder filter in the Library (#214, thanks to nexus4004 on GitHub).** With more than one movie or TV library folder, the Library filters have an **In folder** choice that lists each folder with how many titles are in it and shows only those. Titles with no folder of their own count under the main folder.
- **Sort the downloads by the number of peers (#199, thanks to Speedymr01 on GitHub).** The **Sort** menu on the Activity page has a new **Most peers first** choice. Only torrents in the built-in client have a peer count, so other downloads go last.
- **Change the release group of a file by hand (in-app report).** On a movie's page, and under each downloaded episode, a small **Release group** line shows the group Mediarium found with an **Edit** button. Type the right group (or leave it empty to remove it) and save: the stored release name changes and, unless **Keep the original file names** is on, the file and its subtitles are renamed to match your naming setting. If the rename can't be done nothing is changed. Needs the manage permission.
- **File new books by series (idea from Marco, in-app report).** Under **Settings > Library and files**, **How new books are filed** has a second choice, **Author, then series, then book**. New ebooks then go in `Author/Series/01. Title (Year).epub`, new audiobooks in `Author/Series/Title (Year)/`, and a book with no series straight under its author. The number is the book's place in its series, with two digits; a novella such as 2.5 or a book with no number gets none. The default stays `Author/Title (Year)/`, books you already have are never moved, and importing an existing library reads both layouts, including `Author/Series/01. Title.epub` (the series and number are added to the book)

### Changed
- **"Watch in Plex / Jellyfin / Emby" is now the main button on a title's page (#217, thanks to JCQuintas on GitHub).** It was plain text at the end of the row and easy to miss. It is now a filled button at the start of the row, with a screen reader note that it opens in a new tab. When the title is already downloaded, **Look for a better copy** and **Find missing episodes** are outlined so there is one main action.

### Fixed
- **Choose a release no longer fails when one indexer is slow (#218, thanks to JCQuintas on GitHub).** The list of releases for a movie or a show now has one shared time limit of 25 seconds for all its searches, like the one for books. When it runs out, the releases the quick indexers already found are shown and the slow indexer is listed as not answering, instead of the whole page failing after 30 seconds. The message for a read that takes too long also no longer blames the indexers or has the typo "Your indexers is".
- **A pack written `S01 S05` is now read as five seasons (#219, thanks to Salih800 on GitHub).** A release title with a space or a dot between the seasons (`Show S01 S05`, `Show.S01.S05`) counted only the first season, so only its episodes were claimed and the others stayed missing during the download. It now claims every season it covers, as `S01-S05` does. Adding a whole-series pack by hand without picking a season is still to come.
- **A file name showed the audio channels twice, like `[DD5.1 5.1]` (in-app report).** A release named `DDP5.1` is read as `DD5.1`, and with a format that also writes `{Mediainfo AudioChannels}` the layout appeared twice. When the format writes the layout apart and the file's own details are known, the codec is now written as the file's name for it (`EAC3`, `AC3`), the way Radarr does, so the TRaSH format gives `[EAC3 5.1]`. A format without `{Mediainfo AudioChannels}` keeps `DD5.1` as before.
- **The naming preview lost a closing bracket with the TRaSH format (in-app report).** The sample release had no channel layout, so the second optional group of `[{Mediainfo AudioCodec}{ Mediainfo AudioChannels]}` vanished and took the `]` with it. The movie sample now has 5.1 and the episode sample 2.0, so the preview matches what a real import writes.
- **Arrmatey and other Sonarr v4 apps could not open the show list (#215, thanks to balkie31 on GitHub).** Shows in the Sonarr-style API were missing the `originalLanguage` field those apps require, so browsing failed with a missing field error. Shows now carry it, in the library and in a lookup.

## [4.1.1] - 2026-11-22

### Added
- **Shift-click picks a range of downloads (#212, thanks to mirisbowring on GitHub).** On the Activity page, tick one download, hold **Shift** and tick another further down, and every download in between is picked too (or unpicked, when you are unticking). It works within one list, such as the failed ones, so **Blocklist & search again** on a long list of errors is a few clicks.
- **Cleanup apps can delete a file (#211, thanks to PotentCricket on GitHub).** Maintainerr and similar apps remove a watched season or film by deleting its files. Mediarium now answers `DELETE /episodefile/{id}`, `DELETE /episodefile/bulk`, `DELETE /moviefile/{id}` and `DELETE /moviefile/bulk` the way Sonarr and Radarr do. The file goes to the recycle bin when it is on, and the episode or movie is wanted again, the same as deleting the file in Mediarium itself.
- **Unlink a file from an episode or movie (#205, thanks to SanketBaraiya on GitHub).** The opposite of **Link a file**. On a show's page, an episode with a file has an **Unlink file** button, and a movie's page has the same button next to **Delete file**. It asks first, then the episode or movie lets go of its file and shows as missing again. The file itself stays where it is on your disk, so you can link it to a different episode or movie, for example a special that was named like a regular episode. Only administrators see the button. The history records it, and what Mediarium had noted about that file for the title (downloaded subtitles) is forgotten.
- **You can sort the downloads on the Activity page.** A **Sort** menu above the lists orders the rows by speed, percent complete, name, size, time left or date added, and a button beside it reverses the order. **Default order** stays the order you know and is what you get until you choose. The choice is remembered in this browser. Thanks to [@Speedymr01](https://github.com/Speedymr01) for asking in [#199](https://github.com/rdborg/Mediarium/issues/199). See [Sorting the queue](docs/activity.md#sorting-the-queue).
- **A limit on the size of a release, and a free-space reserve that holds back grabs.** Under **Settings > Downloading > Download rules** there is a new **Skip releases bigger than** choice (off by default). A bigger release is left out of automatic searches whatever its quality profile says, and an interactive search still lists it with the reason, so you can grab it by hand. The existing **Keep at least ... free** amount now also applies to the release itself: one that would take the download disk below it is skipped the same way (and shown with the reason), and a download that is started anyway is refused before it fetches anything. Asked for on GitHub, #197. [docs/downloads.md](docs/downloads.md#speed-and-space).
- **Keep a release that was turned away for being too short.** A German dub that runs 12 minutes where the original runs 25 was refused and blocklisted. The failed download in Activity and its entry in the Blocklist tab now have a **Keep anyway** button: Mediarium remembers the release, takes it off the blocklist and no longer turns it away for its length. On the Activity button the release is downloaded again straight away; from the Blocklist tab you grab it again yourself. Asked for by the reporter of GitHub #198. [docs/downloads.md](docs/downloads.md#checks-on-releases).
- **An Other library for things that are not movies, shows, music or books (#200, thanks to JoshuaNCSU on GitHub).** Switch it on under **Settings > Basics > Media types** (it is also in the setup wizard, and offered to administrators after the update). Items are made by name and are never looked up on TMDB or TVDB. Add one by name, or from an NZB, a torrent, an address or a magnet link (the item is named after the release unless you type a name), or import files you already have. Each item gets a folder of its own under the new **Other folder** (`OTHER_DIR`, `/other` by default) and the files keep their original names. Downloads show up in Activity, history and the blocklist like any other, and your media servers are told when files arrive. See [other.md](docs/other.md).
- **Files can be named with what Mediarium reads from the file itself.** `{MediaInfo AudioChannels}` (`5.1`), `{MediaInfo VideoBitDepth}` (`10`) and `{MediaInfo SubtitleLanguages}` (`English+German`) now write the real values instead of nothing, and `{MediaInfo VideoCodec}`, `{MediaInfo AudioCodec}`, `{MediaInfo VideoDynamicRangeType}` and `{MediaInfo AudioLanguages}` take the file's own values when they differ from the release name, so `[Judas] Show - 05.mkv` or a bare `Movie (2026).mkv` still gets `HEVC 10bit 5.1`. The file is read when it is imported and when you use **Rename existing files**; a file that can't be read, or a format with no media info token, is named as before. Names that already agreed with the file don't change. Asked for by [@Salih800](https://github.com/Salih800) in [#209](https://github.com/rdborg/Mediarium/issues/209). See [Naming](docs/library.md#file-names).

### Changed
- **New singles and EPs always get their type in the folder name.** A single is now imported into `Artist/Title [Single] (2020)` and an EP into `Title [EP] (2020)`, where before the tag only appeared when another release of the same name and year was in the way. Albums are named as before. Only new imports are named this way: folders you already have keep their names, and the music scan still reads the tag as the release type, not as part of the title. See [Where files go](docs/music.md#where-files-go).

### Fixed
- **Deactivating a VPN no longer crashes Mediarium while torrents use it for DHT (#210, thanks to samuelhalff on GitHub).** With **UDP trackers and DHT go through the VPN** switched on, pressing Deactivate closed the tunnel under the DHT service, and the library behind it answered by stopping the whole app, so the container restarted. The DHT service is now closed first, and the app carries on. Torrents that were running through that connection still stop with "the VPN connection changed", as before; press **Retry** on them.
- **An assistant can search for a show again.** The MCP tool `search_now` crashed when it was given `series_ids` and confirmed, because the call carried no request body at all. A request without a body is now treated like an empty one everywhere, so a show (and a movie or episode) is searched as asked. Thanks to [@samuelhalff](https://github.com/samuelhalff) for the report in [#206](https://github.com/rdborg/Mediarium/issues/206) and to [@Yshuro](https://github.com/Yshuro) for the pull request in [#207](https://github.com/rdborg/Mediarium/pull/207).
- **Rename existing files names a file from the release it came from.** It used to read the file's current name, so a name that only had the resolution could never get the source, audio codec, video codec, edition or release group back, and every rename lost a little more. It now reads the release Mediarium stored when the file arrived and uses the current file name only when no release is stored. Thanks to [@Salih800](https://github.com/Salih800) for [#208](https://github.com/rdborg/Mediarium/issues/208). See [Renaming existing files](docs/library.md#renaming-existing-files).
- **A show that follows only new episodes is no longer downloaded from season one.** Several things could do it: **Find missing episodes** on the whole show, and Search now on shows in the Library or Wanted, ignored the monitoring of the old episodes; a refresh that found old episodes TMDB had added or renumbered switched them on; and a season pack or a pack of the complete series would bring in episodes you had stopped monitoring. Searching a whole show now looks only at what is monitored (and says so when nothing is), packs are only taken when every episode in them is wanted, new old episodes from a refresh stay unmonitored, and a season pack posted before the show first aired is skipped, like the single episodes already were. Reported by Hoopes80 on GitHub, #121 and #158. See [Only monitoring new episodes](docs/library.md#only-monitoring-new-episodes-of-a-show-you-already-have).
- **An indexer follows its site when the site moves to a new address.** A site such as YTS that changed domain left indexers saved with the old address failing, even after the definitions were updated. When the definition now lists the saved address as an old one, the indexer uses the definition's current first address; an address you typed yourself is not touched. Reported by SanketBaraiya on GitHub, #204. See [Indexers](docs/indexers.md).
- **Persian is offered as a subtitle language.** It is in the list under **Settings > Library and files > Subtitles** (code `fa`, which OpenSubtitles and SubDL both use), and Persian or Farsi in a subtitle file name, in a folder name or on a video track is recognised as well. Asked for by maemohim on GitHub, #203. See [Subtitles](docs/subtitles.md).
- **Removing an item from the Other library now stops a download that is still running for it.** Before, the download carried on and put its files into the folder of an item that was gone.
- **Renaming an Other item no longer splits its files over two folders.** The folder keeps its name, and files added later go into it.
- **Importing files into an Other item refuses a whole library or downloads folder,** so one wrong path cannot move a whole library.
- **Members no longer see where the server keeps the Other library.** They see the item names, files and sizes, not the folder paths.
- **Removing an Other item that could not be removed now says why** instead of doing nothing.
- **A single or EP imported with `[Single]` or `[EP]` in its folder name keeps that folder** when more files for it arrive later, instead of starting a second folder without the tag.
- **Keep anyway now works for release names with capital letters like É or Ö,** and the free-space message for a release that is too big is clearer.
- **A season pack is judged by its whole size** against the largest release you allow and the free space you keep, not by the size of one season.
- **No more errors in the browser console from the search box on a server without a TMDB key,** while the page was still finding out whether a key is set.
- **The Grab button in a release list no longer breaks into two lines.** On a wide screen the button was squeezed until it read "Gr" over "ab".
- **A failed download in Activity keeps its message readable on a tablet.** The Retry, Keep anyway and Blocklist buttons sat beside it and squeezed the message into a thin column. They now go on their own line below it.
- **A long tick-box label in Settings stays next to its box on a phone.** The box used to sit alone on a line above the text, as with Resume interrupted downloads after a restart.
- **A switched-off type no longer pushes its Off badge onto a second line on the Dashboard.** Audiobooks, with the longest name, now fits on one line next to its badge.
- **The Library filter chips are easier to read in the light theme.** The little icons and the counts on Downloaded, Downloading and Failed were too pale on a white background.

## [4.1.0] - 2026-11-18

### Added
- **Recyclarr can sync the TRaSH Guides straight into Mediarium.** Add Mediarium to your Recyclarr file as a Radarr instance (`/radarr`) and a Sonarr instance (`/sonarr`) with an administrator's API key, and `recyclarr sync` puts the guides' quality profiles, custom formats and their scores, quality sizes and naming formats where you can see and edit them: the Quality profiles page, the Custom formats card, the size table and the Custom naming style. A second sync changes nothing and makes no copies. It was tried with Recyclarr 8.8 against a test copy; a sample file is in [docs/quality-profiles.md](docs/quality-profiles.md#using-recyclarr).
- **Naming formats can cut a name to a length.** `{Episode CleanTitle:90}` is at most 90 characters, as in Sonarr and Radarr, and the show names the TRaSH Guides use (`{Series CleanTitleWithoutYear} {(Series Year)}`) work as they are.
- **An assistant's `find_releases` says which releases are freeleech or at a discount.** Each release has `freeleech` and, for any discount, `discount_percent`, so an assistant can prefer them on a private tracker. [docs/mcp.md](docs/mcp.md#let-an-assistant-start-downloads).
- **Extra languages don't change the ranking.** A new switch under **Settings > Finding releases > Quality > Audio language**, off by default so nothing changes unless you turn it on. With several languages in your list, a multi-language release was placed above a plain release in your language, which pushed aside releases that match your preferred terms. With the switch on, the other languages a release carries are ignored: only which language of your list it has counts (the first one best), and then the quality and your preferred terms decide. `qualityLanguageIgnoreExtra` in `GET` and `PUT /api/settings`. Reported by mirisbowring on GitHub, #91.

### Changed
- **A custom format name is now unique for each app, not for the whole list.** The TRaSH Guides use many of the same names in the Radarr and the Sonarr guide (HDR, x265 (HD), BR-DISK), with different conditions, so each app now has its own. Nothing you have is changed. The Custom formats card shows both when both exist.
- **A new install now keeps looking for better versions.** The setup wizard's Quality & naming step has a **Keep looking for better versions** switch, on at first: it turns better versions on for the quality profile you pick and makes new titles start with it ticked, so *Look for a better copy* and the quality cutoff do something out of the box (they used to need two switches in two places, and a title added from an import list never took part). The same choice is now under **Settings > Finding releases > Automatic searching > When you add a title**, and the add dialog starts from it until you tick or untick the box yourself (it then remembers your choice in that browser). Nothing changes for an install that already exists: its profiles, its titles and the box in the add dialog stay as they are. Switch it off in the wizard, or later under Automatic searching, to keep the first good download of everything.
- **`add_movie`, `add_series` and `search_now` over MCP now need the downloads switch.** Adding a title or searching for it starts a search that downloads by itself, so these three were a way past **Let assistants pick releases and start downloads** while `find_releases` and `grab_release` were behind it. They are now behind the same switch, off by default: they are no longer listed for an assistant and a call is refused with a plain message that nothing was added, searched for or downloaded. Turn the switch on under Settings > Media servers and apps > Other apps if you use them. Everything else that changes something (profiles, preferred terms, retrying a failed download) is unchanged. [docs/mcp.md](docs/mcp.md#let-an-assistant-start-downloads).
- **Big libraries load faster.** The Library lists asked the database for the info language once for every film and show (thousands of small reads on a big library). Settings that are not secrets are now remembered after the first read and refreshed the moment they are saved. On a test library of 5,000 films the film list took about 1.75 seconds to build after a change and now takes about 0.1 second.
- **Wanted opens quicker on a big library.** The list looked up every show again for each episode (and the grouped view for each show). It now takes what it needs from the same read: the episode list on 800 shows went from about 104 ms to 46 ms.
- **The blocklist answers faster when it is long.** Asking for the whole blocklist (not a page) looked up the title of every entry one by one. The titles are now read together. Removing a film, show, album or book is also quicker with a long blocklist, because the blocklist, playlists, reading progress and the queue now have the indexes that removal needs.
- **The page loads less code at start.** The made-up data of demo mode and the two add dialogs of the search box (artist and book) are now fetched only when they are used, which takes about 20 KB (compressed) off what every page load downloads (207 KB instead of 227 KB of scripts). The app also stops redrawing everything each minute when the list of switched-on media types has not changed, and coming back to a tab asks the server once instead of twice.
- **Messages, hints and the docs name the settings pages the way the menu does now.** Many error messages, hints, help texts and docs pages still sent you to places that no longer exist (*Settings > Library > Folders*, *Settings > Info, lists and subtitles*, *Settings > Account & Access*, *Settings > Accounts*, *Settings > Profiles*) or wrote "Library and files and files". They now give the full path as the menu shows it, for example *Settings > Library and files > Folders*, *Settings > Finding releases > Quality*, *Settings > Basics > Media types*, *Settings > People and access > All accounts* or *Settings > Media servers and apps > Notifications*, in every language. This covers turning on passkeys, reports and 4K requests, linking Plex, making an API key, setting up Soulseek, the message on the search page when there is no TMDB key, the footer of notification emails sent without a link, the setup step for quality and file names (quality is under *Finding releases > Quality*, file names under *Library and files > File names and importing*) and the docs for the settings file, TVmaze air times, TheTVDB, OMDb scores, artwork, ListenBrainz, the recycle bin and the support copy.
- The screenshots in the docs show the current menus and pages (the Settings groups, Library, Discover, Upcoming, books, the import pages and the quality profile editor) instead of the old ones, with the Usenet and Torrents pages as two pictures. They all use the demo account, made-up titles and no version number.
- The README, the contributing notes and the bug report forms say where **Copy for support** really is (Settings > System > Logs and errors), and the docs list a row for Recyclarr.
- **The Docker image is built with Go 1.27.4.** The 1.27.2 it was built with has known security problems in the web server part of Go (a request could crash the server, and a certificate check could be wrong).
- **The environment variable list in the documentation now includes `APP_PORT` and `UMASK`**, and the image size and the compose file notes (ebooks and audiobooks now work) are correct.
- Wording: "user name" is now "username" everywhere in the app, like the sign-in form.
- **Less chatter, a little faster in other languages.** The app's own files are now fetched at the same time as the language file, not after it (on a slow connection in German about 10% sooner). The same question is no longer asked twice when a page opens (problems, update check, import status), and the import banner asks every 20 seconds instead of every 3 when no import is running: 20 requests a minute became 3 on an idle dashboard.

### Fixed
- **A Usenet release or a torrent that is bigger than the free space is now refused before it starts.** Before, it ran until the disk was full and failed then. It now says what the release needs and how much is free, and the download is tried again by itself later, like any full-disk problem.
- **A Usenet article that arrives short or empty is now asked again from your next server.** An article with no checksum of its own that held fewer bytes than its header said was accepted as it was, and left a hole for PAR2 to find.
- **A Soulseek download no longer waits for ever when only some of the songs came.** If the rest stayed in the other user's queue, or slskd lost them (a restart), the download sat there with no end. Songs slskd no longer lists are now asked for again, and a release that gets nothing for hours is given up on like one that never started.
- **Real-Debrid season packs keep their folders.** Real-Debrid names each file by its bare name, so two files with the same name in different folders (an English.srt in every episode's folder) wrote over each other. They now keep the paths of the torrent.
- **A debrid download that stopped half way starts over cleanly when the part on disk is bigger than the file or the service refuses to carry on**, instead of failing and asking you to press Retry. Errors from Real-Debrid, TorBox and Premiumize now say plainly when the service is asking you to slow down or is having trouble, and a TorBox plan limit is no longer shown as a wrong API key.
- **An MDBList list with movies and shows together is read to the end.** A full page of movies and shows was taken for the last page, so lists over 200 titles lost the rest.
- **The path mapping of a download client ignores spaces around the two folders**, and a path from the client that climbs out of its folder with `..` is no longer mapped into a folder it was not meant for.
- A magnet link with spaces or a line break around it is now recognised when the torrent is looked up in your download client.
- **A background job with no interval at all can no longer run in a loop that never rests.** It now waits a minute.
- **Emptying the recycle bin by age carries on past one entry it cannot delete** (a file in use, a permission), so the older ones behind it are no longer kept for ever.
- **More release names are read right.** A copy written `Blu-Ray` or `Blu.Ray` was not taken for a Bluray, so a 1080p Blu-Ray release was ranked as a WEB-DL. The same went for `WEB.DL`, `WEB-Rip`, `BDRemux`, AV1, `DoVi`, `HDR10Plus` and a size written `1920x1080`. Show names with the season spelled out (`Season 5 Episode 14`, `Staffel 5`, `Saison 2`), episode numbers of four digits (`S01E1085`), dated daily shows with the year last (`15.03.2024`), anime batches written `(01-12)`, `Complete.S01-S08` packs and `Multi-Subs` are understood too.
- **A name with a single letter before the year, like `WALL.E.2008`, and a name that reads "Web" before a bracketed year, like `Charlotte's Web (2006)`, keep their whole title.** A release such as `Show - 366.720p` is no longer taken for episode 366.5 of something.
- **Other titles with an apostrophe or dots now match a release that leaves them out**, so `Le.Fabuleux.Destin.dAmelie.Poulain` finds the film named "Le Fabuleux Destin d'Amélie Poulain". A release named `Love.Island.US` now matches a show called "Love Island USA".
- **The automatic pick no longer depends on which indexer answered first.** When the same release name sat on two indexers some hours apart and a third release was equal in quality, the pick could change from one search to the next. It now gives the same release every time.
- **Music: `Artist - 2013 - Album`, scene names with `WEBFLAC` and a bare `320` between dashes** are read right. **Books:** releases that carry a series note such as `(Dune Chronicles #1)`, a `50th Anniversary Edition` or `.fb2` match their book, and `Dune 02 - Dune Messiah` no longer counts as the book Dune.
- **Look for a better copy** on a movie that is set to leave what you have alone now says that (Better versions is off for this movie) instead of "Nothing suitable was found right now". Movies start with that setting, so it was the usual reason nothing happened.
- **A title with no file of its own no longer downloads the same release again and again.** When a finished download was kept as a decision because a file was already at its place (a movie or show you removed with its files left on the disk and then added again, or a file copied there by hand), the title stayed wanted with no file, so every later search fetched the release once more. The file that is there is now linked to the movie or episode and the history says so.
- **Adding an NZB or a torrent by hand without a release name now gets the quality right.** A file called `m2.nzb` used to be named "m2" and show an Unknown quality. Mediarium now reads the names of the files inside the NZB (or the biggest file in a torrent) when the file name says nothing, and uses the one that tells more about the release. A name you type still wins.
- **If a file already exists** now says in its help text, and in the choice itself, that **Ask me each time** only waits for you with movies. For shows and season packs Mediarium keeps the file you have, like Skip. The docs say the same.
- A download that fails because one article is gone now says "1 article couldn't be found" instead of "1 articles".
- Unpacking a .7z archive no longer fails with `Cannot set file attribute ... Operation not permitted` on a download folder that does not let programs set file attributes (a network share, a NAS or an NTFS/exFAT mount). 7z writes the file first and then fails on the attributes; when that is the only complaint, the file is now used. Any other 7z error still fails the unpack. Reported by JoshuaNCSU on GitHub, #189.
- **A half-finished copy no longer stays in your library for good.** If Mediarium was stopped or the power went while a file was being copied into the library (another drive or a network share), the half-copied temporary file stayed behind, and every retry added another one. The next import of that title now clears the ones nothing has written to for an hour. The same goes for the temporary file of a hand-picked replacement.
- **Disk and file problems read as sentences.** A full or read-only database, a file another program is holding open and a drive that reports a read or write error now say what to do instead of showing the database's own words. When Mediarium can't start because the port is taken, the config folder can't be written or the disk is full, the log says what to do about it too.
- **A very large page number or limit in the Radarr, Sonarr and SABnzbd style APIs, and on the music Discover page, no longer breaks the request.** It is now just a page past the end.
- A crash in one background job or one bad line from an IRC announce server now ends that job or that connection only, not the whole program. A huge Retry-After from an indexer is capped at the longest pause instead of overflowing.
- **Updating a library with a long blocklist no longer sits for minutes.** One of the update steps (the one from 4.0.x that ties old album and book blocklist entries to their title) looked through every download and every history line again for each entry, so a blocklist of 20,000 entries with a few years of history took far longer than a restart should. It now uses small temporary indexes and takes under a second on that size, with exactly the same result.
- **An update that can't be applied says so in plain words.** When one step of an update fails, Mediarium stops instead of running on a half-updated database, and now says which step it was, that the step was undone, that nothing is lost, and where the copy it saved before the update is.
- **Home Assistant and other dashboards that read SABnzbd's queue now get its status word** (Downloading, Paused or Idle) next to the speed and the size, as SABnzbd sends it.
- **Apps that send the API key as `Authorization: Bearer <key>` now work with the Radarr, Sonarr and Lidarr style API**, as they do with the real apps. The key still also works as the `X-Api-Key` header or `?apikey=`.
- **Two albums of one very long name no longer share a folder.** A long album title was cut at the end to fit the file system's limit, which took the year with it, so two editions of one long-titled album ended up in the same folder. The title is now shortened and the year kept.
- **Two bands with the same name, or an album and a single of the same name and year, no longer fight over one folder.** The second one failed to import because "the files already exist". It now gets a folder of its own: the band's disambiguation or the start of its id after the name, and "[Single]" or "[EP]" after the title. Folders that already exist keep their names.
- **Indexer replies that were not clean XML no longer lose the whole page of results.** A reply compressed without saying so, in Latin-1 or windows-1252, with a stray byte or a control character in a title, with a bare `&`, or cut off part way is now read (what arrived whole is kept). An empty reply, a JSON error or a line of plain text from a proxy now says what it was instead of "EOF". A Torznab item that lists several categories (2000 and 2040) keeps all of them.
- **Books: two works of the same title, author and year no longer share a folder**, and Open Library, Google Books and MusicBrainz say what is wrong in plain words. A busy service, one that asks for fewer requests, one down for maintenance that sends a web page, and a Google Books request limit (which used to read as "your key was refused") each get their own sentence, and Open Library's answers are read up to a size limit.
- **A media server address that lands on a login page or a default web page no longer passes the test as an empty server.** Silo and Audiobookshelf accepted any web page as an answer, so a wrong address or a proxy's sign-in page showed "connected" with no libraries. They now say the address does not look like that server. The same goes for an slskd address that answers with a web page.
- **A notification sent to an address that redirects to a login page is no longer reported as delivered.** When the service answers a message with a redirect that turns it into a plain page request, Mediarium now says nothing was delivered and why.
- **Books follow "Start searching when a title is added".** Adding a book always started a search, whatever Settings > Finding releases > Automatic searching said. The book dialog now has **Start searching for it now**, ticked or not by that setting like the movie, show and album dialogs, and the quick **Add** on the Books page follows the setting too.
- **Searching without a TMDB key says so.** Without a TMDB API key, every search in the top box and on the Search page sent a request for movies and shows that was bound to fail, even when you were on the Books or Music tab. Mediarium now knows there is no key (`tmdbKey` in `GET /api/modules`), does not send it, and says where an administrator adds the key. Books and music search is not held up.
- **A failed release is still blocked when its id is missing later.** A release that failed was blocklisted under the id its indexer gave it (its guid). When the same upload came back without an id, for example from another kind of search or after the indexer left it out, the entry did not match and the release was tried again. The entry now also keeps the indexer and size (or the info hash of a magnet link), and a release without an id is matched by them wherever the blocklist is checked: searches, the release lists, grabs and the reason shown in Activity. A copy with an id of its own that differs is still told apart by it. [docs/activity.md](docs/activity.md).
- **A paused indexer is checked again by itself, and says so on its card.** An indexer that failed three times in a row is left out of searches for 5 minutes up to 6 hours, and only the next search after that asked it again, so one whose key was refused for a while could stay out for hours while its Test button worked. About every half hour a paused indexer now gets the small connection check (one request, not a search), and when it answers the pause is lifted. An indexer that said you made too many requests is left to cool down as before. The card also shows a **Paused** tag next to the name, with the reason when you hover it, next to the "Paused until ..." line. Reported by SanketBaraiya and mirisbowring on GitHub, #131.
- The page name in the top bar is no longer cut short on a laptop screen ("File names and import..."): the search box gives way first. The side menu stops showing a few letters of the page you are on next to Settings.
- Red badges and counters (for example the Required badge in setup) are readable in the dark theme: the text is dark on the light red instead of white.
- Hints and notes no longer leave one lonely word on their last line; they wrap in even lines.
- On a phone each episode is a small card instead of a table that scrolled sideways.
- The "That page doesn't exist" page has proper buttons, names itself in the browser tab, and back links above lists are easy to tap on a phone.
- The About page listed one contributor twice; their ideas now sit under one entry.
- On a phone, ebook, audiobook and music cards no longer hide their title behind the row of buttons; the buttons sit over the bottom of the cover.
- On the dashboard, a film with a cinema date and a digital date (listed twice in the coming-up list) no longer makes two entries share one key, which could drop or repeat a line.
- In the light theme the white-on-colour labels (the eBook ribbon, Read buttons, the Ended ribbon) are readable.
- **Chinese no longer scrolls sideways on a phone.** The help line under a Settings page title (and any label with a help button) was kept on one line, and a Chinese sentence has no spaces to break at, so Quality, Folders, File names, Download rules and a few more pages ran wider than the screen. Only the last character now stays with the button.
- The year next to a title stays readable on a phone (it was 8 px).
- Backup dates, the statistics bars and the page names on the Settings overview no longer get cut off on a narrow screen, in German and Russian as well.
- The Audiobooks tab name next to Library in the side menu is no longer cut short.
- Activity: the Blocklist tab showed nothing but an error in demo mode; it shows two sample entries now.
- A title or artist page that cannot load now offers **Try again**, the library and, when the TMDB key is missing, a link to the page where it goes, instead of a lone line of red text.
- Discover on a new install without a TMDB key said nothing under Movies and TV shows. It now says a key is needed and where to put it, and a list that could not be read offers Try again.
- The quality profiles table no longer breaks "Stops upgrading at" and the quality names in the middle of a word on a wide screen.
- The setup steps no longer break a button in the middle of a word on a phone (for example "Back" and "Skip for now" in Russian): the buttons wrap as whole buttons.
- Demo mode: an artist page no longer asks the server for a discography that the demo does not have.
- **Screen readers and keyboards.** A box inside a label that also holds an info button ("Videos per check (i)", "Priority (i)") had no name for a screen reader, because the button came first; the label now points at the box. Two headings that skipped a level on the Requests and Linked services pages are fixed. A notice's text now stays on screen longer when it is longer, and stays while a button inside it has focus.
- **Phones.** Small toggles (the details rows), links in lists, credits and the dashboard now have a 40 px target without moving anything. The count on the bottom bar is readable in the light theme, and the NEW tag in the logs in the dark theme. Cards that rise in as a list loads now stay still when your system asks for less motion. In high-contrast mode the switches, the chosen tab and chip, and the focus ring are drawn with system colours instead of disappearing.


## [4.0.9] - 2026-11-17

### Added
- **Add a download by hand now works for albums, ebooks and audiobooks too.** The box on Activity (**Add a download by hand**) only offered movies and shows. It now also has **Album** (pick the artist, then the album) and **Book** (pick the book, then Ebook or Audiobook), and an administrator also finds the button on an album card and on a book's format panel, with the title already chosen. The NZB, torrent or magnet link you give is checked and imported like any other album or book download, and the album or format is marked as downloaded. Follow-up to #193 by mirisbowring on GitHub.
- **Your streaming services follow your account.** The services you pick under Discover > Streaming services and the **Hide titles on my services** switch are now kept with your account instead of in one browser, so they are the same on your phone, your TV and every other browser, and each person on the server has their own. A pick an older version remembered in this browser is moved to your account the first time you open Discover. With sign-in switched off the browser keeps it, as before. `GET` and `PUT /api/auth/discover-services`. Asked for by wivaku on GitHub, Discussion #186.
- **Files that are an archive, not a video, are found.** A release that was never unpacked can end up in the library under a video's name, for example RAR volumes saved as `Show - S01E01.mkv`: no player can open them, and the length check passed them by because their length can't be read. Mediarium now recognises RAR, ZIP and 7z archives by their first bytes. In the Library they are listed under **Looks incomplete** with a **Not a video (RAR archive)** chip, and **Delete this file and search again** deletes them, blocklists the release as *not a video file* and searches again. A new download like that is refused before it is imported, and the next release is tried. Files already in the library are read again once, so they show up after the update. See [docs/library.md](docs/library.md#files-that-look-incomplete).

### Changed
- **The Settings menu is grouped in the order you set things up.** The sidebar now has seven groups: **Basics** (General, Media types), **Library and files** (Folders, File names and importing, Movie and show info, Import lists, Subtitles), **Finding releases** (Indexers & Search, Quality, Automatic searching), **Downloading**, **Media servers and apps**, **People and access** and **System**. Hover a page to see what it is for. Every address still works. Opening **Settings** (also from the profile menu and on a phone) now shows an overview instead of jumping to General: all groups side by side, each page with a line about what is on it, and a reminder that `Ctrl+K` or the search bar finds a setting by a few words. The pages in the docs use the new names.
- **Automatic quality upgrades are easier to find.** The settings search now answers to *automatic quality upgrades*, *upgrades*, *better quality* and *replace with better*, and the Quality and Automatic searching pages point at each other: a profile decides whether to keep looking for better versions and where to stop, and Automatic searching decides when to search and what a new title starts with. Asked for through the idea form.
- When a name is uploaded more than once (another size, a copy that lost its password, an old bad upload), a failed download now only blocklists that upload: the one the indexer gave the same id (guid), or when it gave none the same indexer and the same size, or the same info hash for a magnet link. So a second copy with the same name and size from the same indexer is no longer blocked together with the one that failed. Downloads now keep that id. Before, every release with that name was blocked, good ones too. Entries you already have still block every release with that name. Automatic searches also take the newest upload of equal ones; the release lists show all of them. Suggested by mirisbowring on GitHub, #195.
- **Hiding streaming services keeps the same list.** With the switch on, Trending this week and Popular were turned into a different list (another order, other titles). They now stay TMDB's own charts in their own order: the titles on your services are taken out and the gaps are filled from the titles that follow. Mediarium checks where each title can be watched in your country (once per title, remembered for a few hours) and reads at most four pages of the chart for one page of the list. A title whose services cannot be read stays in the list. Reported by wivaku on GitHub, Discussion #186.
- **Where a title came from, now for music and books too.** Administrators see the "Added by ..." line on an artist's page and a book's page, and under album and book downloads in Activity, as for movies and shows: *Added by Anna (manual)*, *Added by Anna via automated search*, *Added by Mediarium via automated search*, after a request, from a library folder scan or by an app using the API. A new album of an artist you follow, or a new book of an author or book series you follow, says *Added by Mediarium via a followed artist, author or series*. On an artist's page an album only has its own line when it came in another way than the artist. Artists, albums and books from before this have no line. The API has `origin` on `GET /api/music/artists/{id}`, `GET /api/music/albums/{id}` and `GET /api/books/{id}` (administrators). Follow-up to #191 by mirisbowring on GitHub.
- **Searches used** under the release list of a show (a season, an episode or the whole series) and of a book now also says how many releases were left out or marked as skipped and why, like it already did for albums. For a show that is releases of another show, season or episode and, in the list for the whole series, releases that are not a pack of several seasons; for a book, releases of another book and releases only in the other format. Movies, shows and books also count each reason an automatic search would skip a release in the list now (the profile, the blocklist, too few seeders, another language). Follow-up to #193 by mirisbowring on GitHub.
- Soulseek is also asked for an album with German umlauts written out ("Lichterkinder Weihnacht auch fuer Dich" next to "für Dich") when the artist or title has any, like the indexers already were, because many shared folders are named without umlauts. It is one extra try at most, right after the first. Follow-up to #193 by mirisbowring on GitHub.
- **Remove in Long wanted can delete the files too.** The remove question now has the same **Also delete the files from the disk** box as the Library, off by default, so a title's folder and any half-downloaded leftovers can go with it. Suggested by mirisbowring on GitHub, #168.

### Fixed
- A download that Mediarium kept out because you already have the file ("If a file already exists" set to keep it) could show as finished for a moment without saying which file was kept. The file it kept is now saved before the download is marked finished.
- A release is now listed once per indexer in the release lists. Before, an indexer behind Prowlarr that ignores the page number could show the same release two or three times, and the same release found by more than one of the searches (by id, by name, with umlauts) could show twice when the download link differed a little. Releases of one indexer with the same id, info hash or download link are merged, the first is kept, and reading more pages stops when a page brings nothing new. Reported by MHMDGSD on GitHub, #188.
- In Add a download by hand, the first title in a list looked chosen but was not: clicking it did nothing, so the Ebook/Audiobook choice never showed. Clicking it now chooses it.
- Unpacking a RAR, ZIP or 7z no longer fails with `chmod ...: operation not permitted` on a download folder that can't change permissions (a network share, some NAS boxes, NTFS and exFAT mounts). The file is left with the permissions the share gives it and the unpack carries on; a full disk or another real write error still fails it. Reported by JoshuaNCSU on GitHub, #189.
- **Silo works with current builds again.** **Test** failed with "410 Gone" because current Silo builds (such as build 2210) retired their `/api/v1` API and moved to `/api/v2`. Mediarium now uses the new API (the build info, the library list and the scans, with the same administrator API key) and falls back to the old one for older Silo builds, remembering which one your server answers on. **Watch in Silo** uses a lookup that has no confirmed equivalent in the new API yet, so on a current build it finds nothing and the button is not shown. Reported by xrandallx1 on GitHub, #194.
- On a phone, the Blocklist in Activity no longer cuts off its buttons at the edge of the screen: each entry is a small card with its buttons underneath.
- The by-hand dialog (Search > Can't find it? Add it by hand) lets every box use the whole width, so a lone Title box is not left half empty.
- The "Searches used" list no longer shows a stray ".:" after a reason such as "It is the only release an automatic search would take".
- In the side menu, "Settings" is no longer cut short ("Settin...") when the page you are on is named beside it; the page name is shortened instead.
- The cover you give an album added by hand is now deleted from the `music-own-covers` folder when its artist is removed from the library. Before, the picture stayed there for good. And Add it by hand only offers a cover picture to people who may change covers (the Search now and monitoring permission), so nobody else gets a "cover could not be saved" message after adding a book or album. Follow-up to #193 by mirisbowring on GitHub.
- An automatic search for an album now checks the blocklist again at the moment it starts the download, as searches for movies and shows already did. A release you blocklisted for that album (or for every title) while the search was running is no longer taken. Follow-up to #192 by mirisbowring on GitHub.
- The Activity line for a release you blocklisted for one title only, "by you (only for this title)", is now translated like the other lines of the feed. Before, that part stayed in English. Follow-up to #192 by mirisbowring on GitHub.
- The "Added by" line of a download could name the wrong source when two searches ran for the same title at once (for example an import list's search and a person's Search now, or two people), and the scheduled search, the RSS check or an IRC announce that grabbed a title while one of those was running was credited to that person or list. Each search now keeps its own source, for movies, shows, albums and books.
- **Downloads it started** in an import list's history went back to zero when you renamed the list, and two lists with the same name shared one count. Each list now counts its own downloads, whatever its name. Downloads from before this update are matched by name where only one list has that name.
- An album or book release that was blocklisted automatically after a failed download can now be switched to **Only for this title** in the Blocklist tab. Before, the switch answered with an error and the release stayed blocked everywhere. Entries from earlier versions are tied to their album or book when you update, as long as the download or the album's "Blocklisted" event is still there. A release you blocked yourself for a download that belonged to no title stays blocked everywhere.
- Switching a show between TMDB and TheTVDB episode order now also moves its downloads, watched state and delayed releases to the new episode numbers. Before, a download in progress could still point at the old number and be imported as the wrong episode.
- When one indexer of a film search timed out early, the other indexers were no longer asked by IMDb id either. The id is now looked up on its own, so a slow indexer can't take it away from the rest.
- Scene releases of artists with a dash in the name, such as `AC-DC Back in Black-FLAC-2005`, Jay-Z or Blink-182, were skipped as "another artist" because the name was cut at its first dash. When searching for an album the artist's own name is now tried too.
- How a title came into the library (the import list's name or the person who added it) is now only sent to administrators. Members and viewers got it in the movie and show lists and pages, although the app only shows it to administrators.
- Adding an album by hand to an artist that is already in the library now needs the **Search now and monitoring** permission, the same as adding an album from the artist's page. A new artist still only needs the right to add music.
- The link to a release's page in interactive search is checked more strictly, so an indexer address written in an unusual way can no longer slip a key past the check. Such an address now gets no link.
- When several administrators let an AI assistant pick releases, one of them running many searches could make another's pending download confirmations stop working. The limit on remembered releases and codes now counts for each account on its own.
- Updated the Go cryptography library (golang.org/x/crypto) to 0.59.0 for the advisory GO-2026-5932 in its old OpenPGP package. Mediarium never used that package, so nothing was exposed; the update keeps security scanners from flagging it.
- The Episode order choice on a show's page said "needs a key" for every account that isn't an administrator, even with a TheTVDB key saved. It now knows whether a key is saved for everyone who may change it. `GET /api/series/{id}` has a new `thetvdbKey` field for this.
- When a release search for an album failed, the error replaced the whole list, including the **Search for other words** box. The box and the last results now stay, with the error above them, and an older search that answers late can no longer overwrite a newer one.
- An artist added by hand no longer shows a **More about this artist** link to MusicBrainz, which led to a page that doesn't exist.
- The Blocklist tab no longer pushes the page sideways on a phone: the "Blocked for" text can wrap and the buttons stack under each other on narrow screens.
- A blocklist entry for one title whose title has since been removed now reads "Only for a removed title" instead of "Only for" with nothing after it, also in the button's tooltip.
- **Add it by hand** only offers books to accounts that may add books, and albums to accounts that may add music. Its **Start searching for it now** box now starts from your **When you add a title** setting, like the other add dialogs.
- In a collection's add box, a monitoring or search choice you made before the profiles finished loading is no longer switched back to the default.
- A book category such as "Books - DE / Ebook" is now read as German. Before, a language code only counted in brackets ("EBook (DE)"), so releases filed under an indexer category like that were taken for any language and a wrong one could be grabbed first. A code in capitals between dashes or slashes counts now; "IT" still needs brackets, since "Books - IT" is often about computers. Reported by mirisbowring on GitHub, #128.

## [4.0.8] - 2026-11-15

### Added
- The release list for an album (Choose release in Music) has a **Search for other words** box now, the same as movies and shows. Type your own words, for example the name a release was posted under, and every answer is shown. Soulseek is not asked for words you type. Suggested by mirisbowring on GitHub, #193.
- Every release search can show the searches it used. Under the "Searched 8 indexers" line there is a **Searches used** part you can open: it lists, for each indexer, the words and categories that were sent and how many releases came back, and how many releases were left out or marked as skipped and why. Suggested by mirisbowring on GitHub, #193.
- **Add a book, an audiobook or an album by hand.** When the databases don't have it or keep finding the wrong one, the Books and Music tabs of Search have a new **Can't find it? Add it by hand** button. Type the title, the author or artist, and optionally the year, an ID of your own, a description (books) and a cover picture. The entry is searched for, downloaded and imported like a matched one; an album's tracklist is made from its files, since the music database has none. Nothing is ever looked up for it again, so a refresh of a series, an artist or an audiobook's details can't change what you typed. For scripts there is `POST /api/books/manual`, `POST /api/music/manual` and `POST /api/music/albums/{id}/cover` (mirisbowring, #193).
- **Let an AI assistant pick a release and download it, after you confirm.** The MCP address has two new tools, `find_releases` (lists the releases of a movie, season or episode in your library) and `grab_release`. A download takes two calls: the first only answers with what would be downloaded and a one-time code, and only a second call with that code starts it. The code works once, only for that release, and runs out after 5 minutes. It is off to begin with: switch on **Let assistants pick releases and start downloads** under Settings > Other apps (it can only be switched on while you are signed in, not with an API key). With it off the tools aren't listed and are refused, and a read-only key never gets them. The assistant never sees the download address. Stored as `mcp.downloads`. Idea from rdehuyss on GitHub (#97). See docs/mcp.md.
- **See where a title or a download came from.** Administrators now get a small line on a movie's page, a show's page and under each download in Activity that says how it got there: *Added by Anna (manual)*, *Added by Anna via automated search*, *Added by Mediarium via list Trending*, *Added by Mediarium via automated search*, *via the RSS check*, *via an IRC announce channel*, or after a request, a Plex watchlist, a library folder scan or an app using the API. Titles and downloads from before this have no line. It adds `origin` to movies, shows and `GET /api/queue` (administrators only for downloads). Idea from mirisbowring on GitHub (#191).
- **A History for each import list.** **History** under a list shows how many titles it added, how many of those have a file now, how many downloads it started, when it last added something, what it skipped and why, and the titles it added with their dates, so you can tell which lists and feeds are worth keeping. The titles are kept when you start the list over. `GET /api/import-lists/{id}/history`. Idea from nexus4004 on GitHub (#190).
- **Blocklist a release for one title only.** The blocklist used to be global, so a release you blocked because it was the wrong film (same name, different year) was blocked for the right one too. When you blocklist a download in Activity there is now a tick box, **Only block it for this title**, on by default (unticked for a download that failed, which is most often a broken file): the release stays blocked for that movie, show, album or book and every other title can still use it. Untick it for a broken file that nobody should download. The Blocklist tab shows what each entry is blocked for and has a button to switch an entry between one title and everywhere, next to Remove. Entries you already have stay as they were, blocked everywhere. Automatic searches, interactive search, the RSS sync, upgrade searches and the IRC announce check all follow the choice. For scripts, `POST /api/queue/{id}/blocklist` and the bulk call take an optional `scope` (`item` or `all`; without it the release is blocked everywhere, as before), `GET /api/blocklist` shows `scope`, `itemKind`, `itemId` and `itemTitle`, and `PUT /api/blocklist/{id}/scope` switches an entry. Thanks to mirisbowring on GitHub for the idea (#192).
- **Freeleech torrents are marked in the release list.** When a tracker says a torrent is free to download (or half price), the release list shows a **Freeleech** (or **50% off**) label with an explanation on hover, and a **Freeleech only** button next to the other filters shows just those. It reads the download volume factor that Torznab indexers and the IPTorrents and Toloka definitions report (u/MHMDGSD (website form)).
- **Choose once whether adding a title monitors it and searches for it.** Settings > Finding releases > Automatic searching has a new **When you add a title** card with two switches, **Monitor new titles by default** and **Start searching when a title is added**. They set what the add dialog starts with for films, shows (and the collection add) and artists. Both are on at first, so nothing changes until you switch them off, and each title can still be changed in the dialog. Requests and import lists keep their own settings. Stored as `library.add_monitored` and `library.add_search_now` (`addMonitored` and `addSearchNow` in `PUT /api/settings`). Idea from u/MHMDGSD on Reddit (website form).
- **Hide what you already stream.** Discover has a new **Streaming services** section under the filters: pick Netflix, Prime Video, Disney+, Max (HBO), Apple TV+, Paramount+, Hulu or Peacock, and switch on **Hide titles on my services** to leave out everything you can already watch on them in your country. It is off to begin with. Thanks to wivaku (Discussion #186) for the idea.
- Title pages now list the **studios** behind a movie or show next to the network.
- A Newznab or Torznab indexer that lists IMDb or TheMovieDB ids for film searches in its capabilities is now asked for a film by id as well as by name, like shows already were, and the two answers are merged. The IMDb id is looked up once from TMDB. The extra request counts against the indexer's daily limit (VanCityGuy, #181).
- A show can follow TheTVDB's episode order. On the show's page, next to Episode numbering, the new Episode order choice switches its regular seasons from the movie database's list to TheTVDB's, which counts each double-length episode as two (The Office season 4 is 14 episodes on TMDB and 19 on TheTVDB, so files such as `S04E03-E04` were left out of an import). It needs a saved TheTVDB key, is off by default and is never switched automatically. Files and monitoring stay on their episodes, matched by air date and title, an episode with a file is never deleted, and a season where a file can't be matched with confidence is left as it was. An import that leaves files out now says the show can be switched to TheTVDB order (SanketBaraiya, #184).
- **Open a release on its tracker.** In interactive search every release now has a small arrow after its name that opens the release's page on the indexer or tracker in a new tab, like Sonarr and Radarr. It works for Usenet and torrent results (not Soulseek). Only plain web pages are offered: an address that carries an API key, passkey or login, or that is the download link, is never shown, so no key reaches your browser. Thanks to u/MHMDGSD (website form) for the idea.

### Fixed
- A music release written as `Artist-Album Name-16BIT-44-KHZ-WEB-FLAC-2024-GROUP`, with spaces inside the names and only dashes between the fields, is now read as artist and album. Before, the whole name counted as the album and the release was skipped as "another artist". Reported by mirisbowring on GitHub, #193.
- Albums with German umlauts are also searched written out. "Lichterkinder Weihnacht auch für Dich" is now also sent as "Lichterkinder Weihnacht auch fuer Dich", because scene releases are named without umlauts. Matching already treated ä, ö, ü and ß and their spellings (ae, oe, ue, ss) as the same in both directions, and now has tests for Björk, Mötley Crüe, Die Ärzte and this album. Reported by mirisbowring on GitHub, #193.
- A big download from TorBox (or Real-Debrid or Premiumize) no longer starts again from zero when its link runs out after a few hours. Mediarium keeps the part it has, asks the service for a fresh link to the same file and carries on from where it stopped, and the queue says so ("The link ran out, asked TorBox for a new one and carried on from 3.2 GB"). A dropped connection half way is handled the same way, and a server that ignores the resume request still gets the file from the start. It gives up after three fresh links in a row that get no further (#185, SanketBaraiya).
- When 7-Zip failed to unpack a download, the queue only showed 7-Zip's start-up banner and cut off the actual reason. It now shows the lines that say why (for example "Can't allocate required memory" or a write error), so a failure like "exit status 2" can be traced (#189, JoshuaNCSU).

## [4.0.7] - 2026-11-13

### Added
- The release list for an album shows, for each Soulseek user, whether they have a free upload slot or how many files wait in their queue, and their upload speed, so you can pick a quick one (#182).

### Fixed
- Finishing a Plex or Jellyfin/Emby Quick Connect sign-in needs a signed-in session now, not an API key (a read-only key could finish one an admin had started).
- A Google Books cover was the blank "image not available" picture when Google only had a small thumbnail. Mediarium asked for a larger size, and Google answers that with a blank page when it has no larger scan. The thumbnail Google actually returned is kept. A book page whose search result had no description now asks for that one volume, which is where the description often is. A replaced cover is served from a new address, so a browser that saved the blank picture does not keep showing it for a month. Written by memnos on GitHub as a pull request (#183).
- A Soulseek download where one song fails is no longer dropped for another release: that song is asked for again from the same user, up to twice, and only then is the release given up on (#143).
- Activity showed "Season 1" for a pack that holds several seasons or the whole show. It now reads "Seasons 1-9" or "Complete series", taken from the release name (#176, SanketBaraiya).

## [4.0.6] - 2026-11-12

### Added
- A Newznab or Torznab indexer that takes a show's IMDb or TheTVDB id is now asked by id as well as by name, for a season or an episode. A search for "The Girlfriend S01" used to find other shows with a similar name and miss the real season pack; asked by id it finds it. Indexers that do not list the id are searched the way they were. The answers of both searches are merged (#181, VanCityGuy).

### Fixed
- A show that came back as a new version of an older one (Scrubs 2026 and Scrubs 2001) kept downloading the old show's episodes, because a release name without a year looks the same for both. The automatic search now skips a release the indexer lists as posted before the episode first aired (#158, Hoopes80).

## [4.0.5] - 2026-11-11

### Added
- **Choose a release for the whole series** on a show page with more than one season: lists the packs that hold several seasons or the whole show (Complete Series, S01-S09), so you can pick one yourself instead of leaving it to the automatic search (#176, SanketBaraiya).
- The **Add** dialog for an album has a **Songs on this album** list, so you can see the tracks before you add it (#143, SanketBaraiya).
- The release list for an album has a **Quality** filter (FLAC, MP3 320 ...), like the Indexer filter (#143, SanketBaraiya).

### Security
- Built with Go 1.26.11, which fixes a crash in the web server of the Go standard library (GO-2026-6859, a race when a request body is limited in size).

### Fixed
- Soulseek searches ended after a few hundredths of a second and found next to nothing. Mediarium asked slskd to search for 10 milliseconds instead of 10 seconds. Searches now run for the time Mediarium waits (about 20 seconds each) (#143, balkie31).
- A download failed at the first missing article when the NZB's post subjects did not put the file names in quotes (for example `Name.part1.rar (1/0)`). Mediarium then did not see the PAR2 files in the release, so it believed nothing could be repaired. It now reads the file name from such subjects too. Programs and scripts named that way are now also caught by the check for unsafe releases (#178, mirisbowring).
- Deleting a season's or an episode's files no longer leaves a folder full of `.nfo` files behind. When a season or show folder holds nothing but metadata, artwork or subtitle files after its last video is gone (season.nfo, tvshow.nfo, an episode .nfo named a little differently from its video), those files and the empty folders are removed too. A folder with a video, a text note or another season is left alone (#180, SanketBaraiya).

## [4.0.4] - 2026-11-10

### Changed
- On a show page the per-season and per-episode buttons are now called **Choose a release**, like on movies and albums (they were called Search season and Search, and people did not find them).
- Soulseek searches ask slskd for the cleaned words (no punctuation, no bracketed "Deluxe Edition" tail) and, when that finds nothing, ask again with fewer words, up to three tries. Before, `AC/DC` or a title with a bracket often found nothing in 2-3 seconds (#143, balkie31).

### Fixed
- Searching for a song written with dots, like S.T.A.Y., found unrelated songs. The dots of an acronym are now dropped before asking the music database (#143, SanketBaraiya).

### Added
- Usenet providers month by month. On **Settings > System > Statistics** a new card lists what each Usenet provider delivered in every calendar month (6, 12 or 24 months) with a total, so you can see whether a yearly plan or a block account is worth renewing. The counts are now kept for about two years instead of 90 days. Counting started with 4.0, so earlier months are empty. Script: `GET /api/stats/usenet-months` (#167, nexus4004).

## [4.0.3] - 2026-11-09

### Added
- One music search. The Music tab on the search page now has a single box, and its results are one list with artists, albums and songs mixed, best match first. Each card says what it is (Artist, Album or Song), and the buttons **All**, **Artists**, **Albums** and **Songs** above the list show just one kind. A line like "Gul Anuv Jain" (a song and its artist) finds the song, and a film name such as "Interstellar" puts the film's soundtrack on top. If one of the three searches cannot run, the other two still show, with a note. See [docs/music.md](docs/music.md#one-search-for-music). Thanks to SanketBaraiya (GitHub #143).
- Add just one song. A song in the list has **Add only this song** and **Add the whole album**. Mediarium works in albums, so the whole album is added and downloaded, but only that song is wanted: the other tracks are not imported into your library and do not count as missing. The Tracks tab on the album says which tracks are not wanted, each can be switched on again with one click, and **Want the whole album** brings the rest back. Albums you already have, and every other album you add, are unchanged. Thanks to SanketBaraiya (GitHub #143).

### Fixed
- Music search ranks better. The words you type may be in any order, in either the title or the artist, a letter or two off, with other capitals or accents, and still find the right thing. An exact name comes before longer ones, studio albums and soundtracks before singles, compilations, live albums and bootlegs (unless you type "live"), and artists that merely look alike come last. The same words typed again give the same list, an older answer that arrives late no longer replaces a newer one, and a search that fails once is tried again before it gives up. Thanks to SanketBaraiya (GitHub #143).
- A download client and a debrid service can now be set up at the same time. Saving the debrid service used to turn your download client off (and saving a client turned debrid off), so you could not send public trackers to debrid and private ones to your own qBittorrent. Each torrent indexer's **Where torrents go** choice now really sends its torrents to the download client or to debrid, and indexers left on the usual way still use the download client first. Thanks to jasonmackie76 (GitHub #166).
- **Choose a release** on an album now always says what happened with Soulseek. The table behind "Searched ..." has a **Soulseek (slskd)** row: how many folders it found, that it found nothing, that Soulseek is not set up (and what is missing), that music is switched off, that slskd did not answer (with why), or that slskd is not connected to the Soulseek network (with its state). It also shows how long it took. Every Soulseek search, and every time it is skipped, now leaves a line in Settings > System > Logs. The search stays visible in slskd's Searches page for an hour instead of being deleted at once. Thanks to balkie31 (GitHub #143).
- The Soulseek settings card tests more: **Save and test** now tells you when slskd answers but is not logged in to the Soulseek network, and when the downloads folder is empty (Soulseek is skipped on albums until it is filled in). The card shows a warning under the empty folder.
- On a phone the tabs on an album (Tracks, Releases, What happened, Files) no longer break "What happened" in the middle of the word. They stay on one line, with a smaller font, and the strip scrolls sideways if it is ever too narrow.

## [4.0.2] - 2026-11-08

### Security
- The torrent library is updated to a version that fixes a flaw in how it reads bencoded data (GO-2026-6894), used when reading magnet links and torrent files.

### Fixed
- On a phone, pressing Escape after closing the menu left the keyboard focus nowhere. It goes back to the button that opened it.
- Settings > General no longer scrolls sideways on a phone in German, French, Polish and Russian: the line under Install as an app wraps in balanced lines instead of running off the screen.

## [4.0.1] - 2026-11-08

### Fixed
- The image with the Cloudflare helper (the `-full` tags) did not start, and the program was not a fully self-contained file any more: the new picture library looked for a system library at run time. It is built without that now, so every image and archive is one static file again. If you use `latest-full` or a `-full` tag, 4.0.1 is the first one of 4.0 for it; the standard image and the archives of 4.0.0 worked.

## [4.0.0] - 2026-11-08

### Upgrading

Nothing to do. Your settings, libraries and API keys carry over, and the database is upgraded by itself the first time 4.0 starts (a copy is kept in /config first). If you don't like 4.0, Settings > General > Going back after an update puts the program and the database back as they were. This is a new major number because of how much is new, not because anything you set up stops working.

### Added
- Simplified Chinese (简体中文) is now a language of the app: choose it under Settings > General > App language, or it is picked when your browser asks for Chinese (any Chinese setting gets it for now; Traditional follows later). It was translated by machine and read through for wording, so treat it as a first version: if a phrase reads wrong, tell me on GitHub (#175, nikoxp, who offered to read it through).

- A layout for foldable and dual-screen phones (Settings > General > Foldable and dual-screen). The installed app is now drawn under the system strip at the top of the screen, so the black bar is gone on every phone. On a foldable that is open (a near-square screen with a strip for the clock, signal and battery), the header sits in that strip beside those icons, and with the phone held sideways the profile and theme buttons move into a strip down the side under them and the tool buttons move to the bottom of the menu, so the title and search keep their room. It switches itself on (Automatic), or you set it On or Off. The same card shows what your screen reports (size, safe area) and has two sliders for the space kept free for the system icons, so you can tune it to your phone. See [foldable-phones.md](docs/foldable-phones.md). The closed outer screen is recognised too, its bottom bar starts at the left edge (a foldable iPhone reports a wide side area there that does not exist upright), the layout is worked out again for a couple of seconds after turning or folding, and the strips are a little slimmer.
- Requests can now be for a single episode: a person who has to ask gets **Ask for one episode** on a show's page, with a season and an episode to pick. The request reads "Show S02E05". Approving it adds the show with only that episode wanted (or just makes that episode wanted when the show is in the library already) and searches for it at once. See [the Accounts page](docs/accounts.md#requests).
- Age limits per account (Settings > Account & Access > Requests and reports > Age limits): the highest rating a person may ask for or add, from all ages up to R and TV-MA. US, UK and several European ratings, and plain ages like 12 or 16, are put on one scale, so PG-13 and TV-14 count the same. A title above the limit is refused with a plain message; a title with no rating is allowed unless you tick **Also refuse titles with no rating** for that person. The rating is read from TMDB when someone asks, nothing new is stored.
- Removal requests: accounts that are not administrators have **Ask to remove** (with an optional reason) on every movie and show in the library. It shows in Activity > Requests for administrators with a **Removal** tag. **Remove** uses the same safe delete as the Remove button and keeps the files unless you tick that box; **Decline** keeps the title and tells the person. Removal requests don't count against the request limit.
- A settings file with a check first (Settings > System > Settings file): **Download settings file** writes everything that is not a secret as one YAML file (settings, indexers, Usenet and media servers, quality profiles, notification channels), sorted so a diff in version control shows only what changed, with `<secret>` where a password is saved. **Check this file** reads a file you choose and shows what would be added, changed or stay the same, and why a file can't be used (a typo, the wrong kind of value, a bad address, a file from a newer Mediarium), without writing anything. **Apply** then saves a copy of the database first and makes the changes through the same rules as the Settings pages; if one is refused, everything already done is put back. **Replace what the file lists** also removes what the file doesn't mention. A switch, off by default, applies `mediarium-config.yaml` from the config folder at start when it changed since last time, and never stops Mediarium starting. `app config` takes the same files (and now also covers notification channels). See `docs/config-as-code.md`.
- On a tablet (a screen about 768 to 1180 pixels wide, upright or on its side, split view included) the Library keeps its list on the left and shows the open film, show, artist or book on the right. Picking another one only swaps the right side, the open one is outlined, the address still points at it so refresh and Back work, and Esc closes the right side. Phones and computer screens are unchanged. See [the Library page](docs/library.md).
- Posters, backdrops and pictures of actors now load through Mediarium: your server fetches each one from TMDB once, makes it the size the page needs, keeps a copy (up to 1 GB, oldest first out) and sends it, as AVIF to browsers that read it and JPEG to the rest. Your browsers no longer contact TMDB, and a phone gets a small picture instead of a big one. **Settings > Info, lists and subtitles > Artwork from TMDB** has a switch to go back to loading straight from TMDB. See [docs/artwork.md](docs/artwork.md).
- Type-ahead search in Ctrl+K: the films, shows, books, artists and albums in your library show up as you type, from a full-text index kept up to date by the database (the start of any word is enough, accents and punctuation don't matter, translated titles count). It stays fast with a library of hundreds of thousands of items, and falls back to a plain search if the index can't be read. The index is filled when you update and again at start if it is ever empty.
- Several tabs now share one live connection to the server, so a few open tabs no longer use up the six connections a browser allows (which made the app freeze). One tab holds it and passes what it hears to the others; a tab hidden for five minutes lets go of it. The server allows 8 live connections per account and 24 per address and answers more with 429 and `Retry-After`, sends a keep-alive every 20 seconds, and frees a slot as soon as a browser goes away. The Queue tab refreshes at once when a grab, import or failure happens.
- Channel archiver, off by default (Settings > Media types): follow YouTube channels and playlists and keep their videos, or just the audio (mp3 or m4a), in a folder of your own. It runs a yt-dlp that **you** supply (Mediarium never includes, downloads or updates it): give its path, press **Test**, tick the warning about YouTube's terms and switch it on. New videos are looked for on a timer (12 hours at first), one channel at a time, and downloaded one by one with a pause, up to a limit per check, as `channel/title [id].ext` with the info file beside it. Other websites have to be added by name first; there is no cookies setting. It is offered in the setup wizard and in What's new. See docs/archiver.md (#143, SanketBaraiya).
- Library lifecycle, off by default (Settings > Media types): rules for what nobody watches (the cleanup rules' three rules) that first run as a **dry run** listing what would go, and only act after you switch on **Act for real** with those same rules. Titles that match go on a **Leaving soon** shelf on Home with the days left and a **Keep** button, and their files are removed (into the recycle bin when it is on) only after the days you set, with every removal written to Activity. It is offered in the setup wizard and in What's new, and replaces the daily cleanup while it is on. See docs/lifecycle.md.
- Installing Mediarium as an app is easier: **Settings > General > Install as an app** has an **Install app** button in Chrome, Edge and on Android, and the steps to follow in Safari on an iPhone, iPad or Mac (it is hidden once Mediarium runs as an app). The background program now also keeps the program's own scripts and styles so the app opens faster (never your data), and after an update a notice says **A new version is ready** with a **Reload** button.
- "Why this release?" in Choose a release: under each release a list of what was checked against the profile (quality, word rules, language, size, seeders, age) with a tick or a cross, and where it ranks, with the first thing that puts it above the next release. It is worked out with the same code the automatic search uses, so it always agrees with it.
- "Try this profile" (Settings > Library > Quality): paste a release name, pick a profile and see how the name reads, how it scores, and whether an automatic search would take it or skip it, with the reasons. Nothing is searched or saved.
- Automatic searches wait until a title is out: a movie is not searched for before its release date and an episode not before it airs, and the title's history now says what it is waiting for. A switch (Settings > Library > Quality > Automation, "Wait until a title is out before searching", on by default) lets the searches look early. Search now always looks.
- In a container with a memory limit (`mem_limit`, `--memory`), Mediarium now keeps its memory use under about 85% of that limit by itself, so small NAS and Raspberry Pi containers are less likely to be killed for running out of memory. Set `GOMEMLIMIT` to choose another value. Nothing changes without a limit.
- Soulseek for music through your own slskd (Settings > Downloading > Download rules): an album's Choose a release also lists the folders Soulseek users share, and picking one downloads through slskd and imports the album, leaving slskd's copy to share (#143, SanketBaraiya).
- A pure black background for OLED screens and a bigger text size (Large, Larger), under Settings > General > Light or dark, kept in each browser. With pure black on, the phone's status strip and the browser bar turn black too.
- Calendar: on a tablet the month lists each day's releases as short text lines with the episode or the kind of release, instead of posters without names; a **Films** choice shows every release, only cinema releases or only digital ones; a film out in cinemas and digitally on the same day is marked **Cinema and digital** (discussion #170, wivaku).
- Wanted > Long wanted: the films and shows still missing long after they came out (6 months to 5 years), with where each came from (an import list, a request, who added it), to keep, stop monitoring or remove in one go. Titles moved over from Radarr and Sonarr now keep the date they were added there (#168, mirisbowring).
- IMDb, Rotten Tomatoes and Metacritic scores on film and show pages, and the Rotten Tomatoes score on Discover cards, with a free OMDb key of your own (Settings > Info, lists and subtitles). Scores are kept for a week, and Discover only uses part of the key's 1,000 daily lookups (#169, cknic).
- Releases can be checked: the archives and Docker images carry a signed build attestation (`gh attestation verify`), the images are signed with cosign, and each release has an SBOM (`mediarium-<version>.spdx.json`), the list of everything the program is built from. How to check: docs/RELEASING.md.
- On a phone the main pages are in a bar along the bottom (Home, Discover, Library, Activity and More for the menu), pop-ups rise from the bottom edge, and the Back button closes a pop-up or the menu instead of leaving the page.
- Anime films can have a folder of their own (Settings > Media types > The anime library > Anime films folder): a new film TMDB lists as animation made in Japanese goes there unless you pick another folder.
- A download that failed because of something on your computer (a folder Mediarium can't write to, a full disk, a network share that dropped away) is tried again by itself after 10 minutes, 30 minutes and 2 hours, from the files it already has. Activity also notes a running download that hasn't moved for half an hour, in every client.
- Going back after an update (Settings > General): the copy of the database made before an update changed it can be put back with one button, together with the program from before when the update was installed from inside the app. The database in use is kept aside, never deleted.
- Press Ctrl+K (Cmd+K on a Mac) to go to any page or settings page by typing a few letters of its name, pause or resume all downloads, or search for what you typed.
- After an update, the What's new window offers administrators each new feature that starts off: **Switch on** (or **Set it up**), **Not now** or **Never**. The same list is under Settings > Media types, where a Never can be taken back, and the setup wizard offers each one too.
- The anime library, off by default (Settings > Media types > Anime, part of TV): anime shows get their own Library tab, their own folder and default quality profile for shows added from then on, and their own episode file names, which can use the new `{Absolute:000}` token (the episode number counted from the first episode). It is offered in the setup wizard (idea sent through the website).
- TheTVDB as a second source for shows, off by default: with your own TheTVDB key, a show whose TMDB page is missing seasons or episodes (Formula 1 has one episode on TMDB) is filled in from TheTVDB when it's added or refreshed. Only where the two count episodes the same way, never for specials or anime. TMDB stays the source for everything else (discussion #161, mirisbowring).
- Import lists can read an RSS or Atom feed: an indexer's feed, a tracker's, or a site that posts new releases. Each entry is matched by its IMDb, TMDB or TheTVDB id, or by its name. With **Also download wanted releases from this feed** on, a release in the feed is downloaded when it's for a title in your library that is missing, or better than the file it has, under its quality profile (#160, mirisbowring).
- Link a running Prowlarr (Settings > Indexers & Search): every indexer it has is added as Prowlarr's own feed for it, also the ones Mediarium can't read, and kept in step every six hours, while the settings you made on Mediarium's side stay (#134, mx4k).
- Music search by album title or by song: **Songs** finds the albums a song is on, so a soundtrack can be found by a song from the film, and **Add** can take just that album, also when it isn't one of the artist's own (#143, SanketBaraiya).
- Books follow the languages you want: a book release's language comes from its name or, when the name says nothing, from the indexer category it was filed under ("EBook (DE)"). A release in a wanted language goes first, and Mediarium never takes one clearly in another language by itself (#128, mirisbowring).
- Health warns when `/config` is on a network share (NFS, SMB, Ceph), also when the database still manages its faster mode there, and the support report says which kind of share `/config` and the downloads folder are on.
- The database refreshes its query statistics after each start and every six hours (`PRAGMA optimize`), so lists stay quick on a big library.
- Statistics: how much each Usenet provider delivered (and how many articles it didn't have), and the size of what was grabbed from each indexer, over the last 30 days (#167, nexus4004).
- Each torrent indexer can choose where its torrents go: the download client, the debrid service or the built-in client, instead of the usual order. A private tracker can seed from qBittorrent while public indexers go to debrid. If the place picked isn't set up, the usual order is used. The setting is under **Where torrents go** on the indexer's card (#166, jasonmackie76).
- Phone apps such as nzb360 can now show what the built-in downloaders are doing. Mediarium answers like SABnzbd at `/sabnzbd` and like qBittorrent at `/qbittorrent`, with speed, time left, the queue and the history, pause, resume, remove, and adding an NZB, a torrent file or a magnet link. It is off until you switch it on (**Settings > Connections > Other apps > Phone apps for downloads**), signs in with an administrator's API key only, and adding needs a release name that matches a movie or show in your library. What works and what doesn't is in [download-apps.md](docs/download-apps.md) (GitHub discussion #177, SanketBaraiya).
- **Search for the complete series** on a show's page, for a show that has ended (also offered on a running show with more than one season). It looks for a season pack of every monitored season that has missing episodes. When a season has no pack of its own, it searches for one pack of the whole series ("Complete Series", "S01-S09", "Seasons 1-9", "Complete Collection") that covers all the seasons that are wanted and fits the quality profile, and takes that instead. The profile's size limit is applied per season for such a pack, the blocklist, sources and size table apply as usual, and a profile that never downloads season packs is respected. The show's history says what was searched, what was taken and, when nothing was, why. A pack of several seasons is imported season by season, and the downloads it covers can't be started a second time. Release names with "Seasons 1-9", "Seasons 1 to 9", "Complete Series", "Complete Collection" and "All Seasons" are now understood. See [the Library page](docs/library.md#search-for-the-complete-series). Idea from SanketBaraiya on GitHub, #176.

### Fixed

- A show from outside the English-speaking world that no indexer has (a French series, say) now says so when a search finds nothing, in its history and under Find missing episodes: many indexers list mostly English releases, so try one that carries releases from there, or search by hand with the original title or a word such as FRENCH or MULTI.
- Downloads through the built-in VPN keep up better over a distant VPN server: the tunnel's TCP uses CUBIC (as Linux does) instead of Reno, with larger buffers, so a lost packet costs less speed (discussion #126, Marty-SK).
- On a phone, Activity's two "by hand" buttons and the calendar's view buttons (Month, Posters, Backdrops, Agenda) stay on one line instead of breaking a word in two.

## [3.9.4] - 2026-11-05

In short: torrents from Torznab and Prowlarr indexers no longer fail when their magnet link has stray spaces or a capital letter.

### Fixed

- A magnet link from a Torznab or Prowlarr indexer that came with spaces around it, or with a capital letter in "Magnet:", was fetched as a web address and failed with "couldn't get the torrent". It is now recognised as a magnet link and sent to the torrent client. Reported by theshadillac on GitHub.

## [3.9.3] - 2026-11-03

In short: Decypharr works again, book search can use Google Books for missing covers and descriptions, old SABnzbd and NZBGet jobs are cleaned up, library titles and posters can follow the info language, and a few calendar and search fixes.

### Added

- Book search also asks **Hardcover** when a token is saved under Settings > Info, lists and subtitles. A book Open Library has no cover for shows Hardcover's picture, and a book only Hardcover knows can be opened and added. Without a token, search stays on Open Library. Written by memnos on GitHub as a pull request (#162, #171).
- Book search asks **Google Books** after Open Library and Hardcover, with no API key. It fills in a missing cover or description, and a book neither of the others lists can be opened and added with Google's title, author, year, description and cover. The picture is saved on this server. A key under Settings > Info, lists and subtitles is optional, for when you reach Google's limit. The answer, including "no cover" and a failed lookup, is remembered for a few minutes. Written by memnos on GitHub as a pull request (#174).

### Fixed

- A download client that copies the qBittorrent API, such as Decypharr, answers 401 where qBittorrent answers 403 to a call with no session, so Mediarium never signed in again and the list of downloads failed with "refused the user name or password" although the Test button passed. A 401 now signs in again like a 403 does. Reported, with the fix, by KpiclhU on GitHub (#173).
- With SABnzbd and **Remove from the downloader after import** on, a job saved as a single file (SABnzbd then reports the file, not a folder) was never deleted from the completed folder, and the clean-up skipped it too. The file is now removed (its folder too when it has one of its own), only inside the completed folder you mapped; the hard link in your library stays. Reported by xrandallx1 (#165) and bevinduplessis on GitHub.
- Calendar, posters view: the **+N more** list of a greyed day (outside the month) was dimmed with the day and could lie behind the days after it. It is now solid and on top. Reported by nexus4004 on GitHub (#172); if your list still looks cut off, a screenshot would help.
- A title whose own name has umlauts (with German as the info language, `Sams im Glück`) is now also searched written out (`Sams im Glueck`), first among its other titles and also when English is the only language you want. Before, only its other titles got that spelling, so the automatic search and Choose a release found nothing on indexers that don't treat the two as the same (#148, mirisbowring).
- With SABnzbd or NZBGet, the clean-up now also clears out the jobs Mediarium sent there. Failed jobs go two days after they failed, finished ones too when **Remove from the downloader after import** is on, with their folder in the completed folder. Jobs in other categories, and jobs a download still needs (one you can still retry), stay. Before, failed and some finished jobs piled up in the downloader's history. Reported by u/troelsdk on Reddit.

### Changed

- A movie or show already in the library is shown in the language chosen for movie and show info (Settings > Info, lists and subtitles): the title and the poster in the Library, on the Dashboard, in Activity (a download and the waiting list), on the calendar, in reports, requests, statistics and notifications, and the description on the title's own page. The translated title, poster and description are saved, and a background job fills them in (right after a title is added or refreshed, then the rest of the library a few dozen at a time). A description saved before this change is fetched again. Lists never ask TMDB while they answer: until a translation is saved, the English title and poster are shown, and so is the description. On a show's page the description TMDB already returns for that page (the same request as the tagline) is shown straight away, in the chosen language. Changing the info language starts that job again for the new language. Discover, search and the title page already ask TMDB directly. The English title stays saved for indexer searches. Where TMDB has no translation, poster or description in that language, the English one is kept. An episode's own name and description, and a line already written in the activity history, stay as they are. Written by memnos on GitHub as a pull request (#155).
- The note under a title that is waiting for a release (Activity) is translated with the language of the app. It was left in English.

## [3.9.2] - 2026-11-01

In short: no more false "too many connections" emails from Mediarium's own checks, SABnzbd and NZBGet leftovers are cleaned up after import, albums no longer get linked to a single of the same name, and a long list of search, naming and download fixes.

### Fixed

- "Usenet server is not working: this login has too many connections open" no longer comes from Mediarium's own checks. The check that runs every half hour (and the Test button) opened one more connection into a login that downloads had already filled, so a provider with a fixed limit (100 on many plans) refused it and sent a notification, even though nothing was wrong. While downloads hold connections to a login, the check now counts that as working, and it keeps away for half a minute after a connection closed. The first refusals while downloading are waited out quietly; Health and the problem log only mention it when it keeps going.
- Usenet connections: a limit the provider made Mediarium lower after a few refusals (for example after a restart, while the provider still counted the old connections) used to stay lowered until the next restart. It is now tried again after five minutes, doubling up to the number you set. The connection probe (Find the right number) now counts its connections in the same limit, so a download that starts meanwhile waits instead of being refused. A refusal that says "unknown user" or "invalid username" is no longer read as "too many connections". A download that is cancelled no longer waits for a slow server greeting or login, and a server that is removed while a connection is being opened no longer keeps one open.
- SABnzbd and NZBGet jobs: with **Remove from the downloader after import** on and the path mapping set, the job's folder in the completed folder is now deleted as well. Both programs only delete the files of a job that is still in their working folder, so every imported release used to stay behind (#165, xrandallx1). Nothing is deleted without the path mapping.
- Stopping or pausing a download that is being repaired with PAR2 now stops the repair at once instead of waiting for it (it could take hours).
- A torrent waiting in line in qBittorrent (its limit of active downloads is full) or being checked is no longer counted as stalled, so it is not deleted and blocklisted after six hours.
- Music import: an album and a single with the same name and year (AC/DC "Back in Black", Roxette "Joyride") no longer end up with the album's folder linked to the single. The album wins, or the single when the folder holds only one or two tracks. A rescan of the music folder moves the folder over to the album and puts the single back to wanted (#163, okuegow).
- Films and shows: a release of an episode ("Fargo.S01E01...") is no longer taken for the film of the same name, and a release named "S01E01-S01E03" now counts as three episodes.
- Release names: "Charlotte's.Web.2006" and "The.Dark.Web.2021" keep "Web" in the title, "HDR10+" before a dot is read as HDR10+, and 1080i, 576p and UHD are read as 1080p, standard definition and 2160p.
- Music names: artists and albums in Cyrillic, Greek or Japanese are matched by their own letters (they used to shrink to nothing and match each other), "Dvořák" matches "Dvorak" and "Die Ärzte" matches "Die Aerzte", and "Nevermind (Instrumental)" or "(Live)" is no longer taken for the studio album.
- RSS sync counts all the pages it reads against an indexer's daily limit, so a limited indexer is no longer read three times as often as intended.
- A case-only rename (a new naming setting that only changes capitals) no longer fails on a disk that ignores case.
- Activity: two quick actions on different downloads no longer free each other's buttons early, an old failed refresh can't show an error after a newer one worked, a History group with nothing in the latest lines says so instead of "No activity yet", the time left is translated, "59 min ago" no longer rounds up to "60", a failed migration status check says so, and a limit being typed for a torrent is kept when the download changes state.
- Book covers: a client asking for made-up cover numbers can no longer grow memory without end or hammer Open Library. The sign-in limits of the MCP (OAuth) endpoints now treat one IPv6 network as one address.
- Scheduled TV search: a show with more than 25 missing episodes only ever had its first 25 searched, run after run. Each run now goes on with the episodes not searched for yet.
- A film with a common name ("Dune", "Halloween") could have more releases than a search reads, and the right film's releases were sometimes never seen. When an indexer fills every page, the title is searched again with its year.
- An indexer that says "too many requests" or "daily limit reached" on the second or third page of a search is now paused or marked as used up, as on the first page. It used to be asked again straight away.
- A file with two or more episodes (S01E01E02) is named for all of them ("S01E01-E02 - Pilot + Second"), as Plex, Jellyfin and Sonarr expect, instead of for the first one only. **Rename files** offers the new name for those already in the library (#101, 12nick12).
- Subtitles: OpenSubtitles' short "too many requests" (a limit per second) was taken for the daily limit and stopped the subtitle run. Mediarium now waits the few seconds it asks for and tries again.
- Import a file by hand: a title that already had a file under another name kept both on disk, and the old one was no longer known to Mediarium. The old one is now removed once the new one is in, as with an upgrade.
- A folder or release named with a span of years ("Friends (1994-2004)", "James Bond Collection (1962-2021)") was read as the title "Friends (1994" from 2004. It now reads as "Friends" from 1994, so library import finds the right show.
- SABnzbd and NZBGet: **Retry** on a download that failed for the downloader's own reasons (a full disk) sent the release a second time and left the failed job there too. The failed job is now removed first.
- **Pause all** and pausing or stopping several downloads at once waited for each one to wind down in turn (up to ten seconds each), which held up every other pause, resume and stop for minutes on a long list. They now wind down together.
- Anime: a batch named by episode numbers that holds a whole season ("Show - 01-12" for a twelve-episode season) now counts as that season's pack, so the season pack search can take it.
- Passkey sign-in: a flood of sign-in starts from many networks could push out a real person's sign-in that was waiting. Each network now holds a few at most, and a full list makes room from the busiest network.
- On a phone, the "deleted" and "saved" notices no longer sit on top of the buttons at the bottom of the screen and block the next tap. They show at the top and a tap goes through them (#164, mirisbowring).

## [3.9.1] - 2026-10-31

In short: UDP trackers and DHT can go through the built-in VPN, Choose a release has a search box for your own words and reads up to 1,000 releases, Activity can blocklist picked downloads, and several name and warning fixes.

### Added

- UDP trackers and DHT can now run through the built-in VPN (Settings > Downloading > VPN and proxy, off by default; offered in the setup wizard and in What's new). They use a socket inside the tunnel, tracker and DHT names are looked up through the VPN's DNS, and if a name or the socket fails nothing is sent from your home address. Torrents that list only UDP trackers no longer sit at 0% with the VPN on. Written by memnos as a pull request, #151 (#154)

- Choose a release has a **Search for other words** box for movies, seasons and episodes. Type your own words (for example the title a release was posted under), see every answer and grab one; it is still imported as the movie or episode you opened. An empty box brings back the usual list. Idea from mirisbowring on GitHub (#159)

- Activity: the bar for picked downloads has a **Blocklist** button (retry and remove were already there), and **Pick problems** picks every failed and stopped download at once, also from the **Failed** heading (in-app suggestion)

### Fixed

- Choose a release now reads up to ten pages (1,000 releases) from a Newznab indexer, not three, so a title with very many releases is no longer cut off at 300 and older releases (such as a favourite group's) show up. Searches Mediarium starts by itself still stop at 300 (#152, reported by mirisbowring)
- A Usenet release posted without file names in its subjects, which came down as file_1.bin, file_2.bin and failed with "No video in a download", is now saved under the name inside each article, so unpacking can find the archives (#156, reported by nexus4004)
- A release that held programs or scripts, a download too short to be real, and a download with no video in it are now shown as a warning on Health and in the problem list, not as an error, and no longer send an error message. They are everyday Usenet and Mediarium already tries another release (suggested through the in-app feedback form)
- A torrent from Prowlarr or Jackett whose download link redirects to a magnet link is now added instead of failing with "unsupported protocol scheme magnet". Written by blind0wl as a pull request, #157
- The umlaut spellings ("Sams im Glueck" next to "Sams im Glück") now also apply to titles that were already in the library, not only to titles whose other names were fetched after the update (#148, reported by mirisbowring)
- A release name with broken letters from an indexer ("Sams im GlÃ¼ck" for "Sams im Glück") is read as the right letters again, so it can match the title (#148, reported by mirisbowring)

## [3.9.0] - 2026-10-30

In short: new movie and show folders can use the info language, the release list no longer stops at 60 results, season packs follow your setting again, and Missing Movies in nzb360 skips unreleased titles. Client totals in Activity, the subtitle source and umlaut spellings in searches are new.

### Fixed

- nzb360's Missing Movies card no longer lists monitored movies that have not been released yet, which can't be downloaded (#94, reported by Bayharbourbutcher1)
- Choose a release could show fewer releases than the indexer's own website, for example 60 of more than 120 for a popular film (#152, reported by mirisbowring). Newznab and Torznab indexers are now asked for 100 releases a page and read on, up to 300, when they say there are more. The extra pages count against the indexer's daily limit.
- A show set to **Episode by episode** under Season packs was still fetched as a season pack when none of the season's episodes were in the library yet (#147, reported by mirisbowring). That setting, the default one and the show's own, now decides: episode by episode means one episode at a time. If you want a pack for a season that has nothing in it yet, switch on **Prefer season packs once a season has ended** in Settings or on the show. This changes what happens for shows that were left on the default.
- A release list could keep showing a row the quality, indexer or word filter had removed (a 720p release under a 1080p filter, #146). It happened when two results in the list pointed to the same download, and each row now has its own identity.

### Added

- A German (or other) title with umlauts is also searched with them written out, "Sams im Glueck" next to "Sams im Glück", because release groups use both spellings. The title names are picked again by the usual background job, so existing titles get the extra spelling the next time they are refreshed. Suggested by mirisbowring, #148. Folder and file names are not changed by this.
- Each download client in Activity shows, next to its number of downloads, the speed it is downloading at and how much is left. Suggested by nexus4004, #149.
- The Activity line of a downloaded subtitle says which service it came from (OpenSubtitles, SubDL, Wizdom or an add-on), so you can see which one is worth keeping. Suggested by nexus4004, #150. Lines from before this version stay as they were.
- The release list of a book shows the category number the indexer filed each release in, under the name. It helps to tell a German release from an English one when the indexer has a category for each. Suggested by mirisbowring, #128.

### Changed

- New movie and show folders and file names can use the title in the language chosen for movie and show info (Settings > Info, lists and subtitles), the same title shown on the title page. It is off until you switch on **Name new movie and show folders in this language** in that card (the install wizard has it too). A German library then gets `Die Matrix (1999)` instead of `The Matrix (1999)`, for the folder and for the file. Plex and Jellyfin match by folder name, so check your library after switching it on. Written by memnos on GitHub, #144. Where TMDB has no translation, the English title is used. A title that already has files keeps its folder, so changing the language never moves anything. The titles searched for on indexers stay in English. With **Keep the original file names** on, a file keeps the name it came with.

### Security

- Updated the `go-jose` library to 4.1.6, which fixes the advisories for sign-in token handling (GHSA-mgcc-cww5-fp2q and others).

## [3.8.2] - 2026-10-29

In short: a security update to the libraries Mediarium uses to read ebook files. Nothing else changed.

### Security

- Updated `golang.org/x/net` and the Go libraries that go with it (GO-2026-6860). The flaw was in the HTML reader Mediarium uses when it converts a Kindle ebook, so it could only be reached by importing a deliberately broken book file.

## [3.8.1] - 2026-10-28

In short: a Back to top button, extra categories for each indexer, a VPN test and last-handshake time, torrents that say why they failed, and fixes for the nzb360 episode list, Chrome scrolling and imports on Windows drives.

### Added

- A **Back to top** button, bottom right, shows once you have scrolled about a screen down a long page and takes you smoothly back up to the filters (straight up if you have reduced motion on). It stays clear of the music bar and the phone's home bar, and never shows on a short page. Idea from mirisbowring on GitHub, #142.
- An **Extra categories** part on every Newznab and Torznab indexer (Edit), with a box for movies, TV, music, books and audiobooks. Type the category numbers your indexer files releases under besides the standard ones, for example `105000` for TV or `7120` for German ebooks, and they are searched together with the standard categories, so those releases are found too. **Show the categories this indexer lists** suggests the numbers the indexer itself reports. Also in the settings file (`extraCategories`) and the API. The language of a release still comes from its name, not from the category. Reported by mirisbowring on GitHub, #129, #128.
- The VPN page now shows **when the VPN server last answered** (the last handshake) and how much the tunnel has carried since it connected, so a connection that says "connected" but moves nothing no longer looks fine. If the server hasn't answered after a short wait, the connection says **No handshake yet** in a warning colour. A new **Test** button on the connection makes a small real request through the tunnel and tells you whether traffic really flows (with the public address it came from and the handshake age) or, in plain words, why it doesn't, for example that the server did not answer and the key may have expired. For PIA it adds: run their script again and load the new file. Asked for by Marty-SK on GitHub, discussion #126.
- A torrent that is given up now says why. Instead of only "no one sent the torrent's details", Activity shows how many of its trackers answered, how many peers were found and how many connected, whether the VPN was on and connected, a proxy was used, or the VPN was off, and what to try next ("try the same torrent with the VPN off" is only suggested when a VPN really was on; a link with no trackers says that DHT is off while the VPN is on). Reported by u/Joshuancsu on Reddit.
- **Detailed logging** now also writes what the torrent engine learned about a torrent: which trackers answered or failed (only the tracker's host, never the key in its address), how many peers were found and connected, and how far a magnet link got. A waiting magnet link writes one line a minute and a downloading torrent one line every five minutes, so the log doesn't fill up.

### Fixed

- An import that is refused the file it just downloaded ("permission denied" on a Windows drive in Docker Desktop, where a virus scanner or another program can hold a new file for a few seconds) now waits and tries again a few times before it fails. The message also mentions that cause. Reported by nexus4004 on Reddit.
- Apps such as nzb360 that ask the Sonarr-compatible API for episodes by id alone (without a show) now get them instead of an error, so rows that were empty in their history fill in. Found from the log lines sent by Bayharbourbutcher1 on GitHub, #94.
- Scrolling a big library is lighter on Chrome. The slow decorations (the light along the menu's edge and the shapes drifting behind the page) now stand still while the page is moving, the faint blurred shapes are drawn once instead of on every frame, and cards that appear while you scroll a very long list no longer fade in one by one. Reported by mirisbowring on GitHub, #52. If Chrome still feels slow on your machine, tell me what you see.

## [3.8.0] - 2026-10-27

In short: big libraries load much faster, music covers are small thumbnails, a title's files can move with its folder, a hand-picked release can replace a file, a Viewer group for single sign-on, and clearer help when torrents are off.

### Added

- Changing **Keep it in** on a movie or show that has files now asks whether to **move the files to the new folder** or **leave them where they are**. The window shows from and to, how many files, how big, and whether it is the same drive (instant) or another drive (a copy). Moving stays inside your library folders, never overwrites a file, copies and checks every file before the old one is deleted, undoes everything if something goes wrong, warns about files linked to a download, and writes a line to Activity for each title. The bulk "Move to folder" takes up to 50 titles at a time. Idea from nexus4004 on GitHub, #137.
- A **Viewer group** for single sign-on (OIDC) and a **Viewer group filter** for LDAP, next to the Administrator group. Someone in the viewer group becomes a Viewer, the admin group wins if both match, and everyone else gets the default role. A role you set by hand is left alone. Idea from mirisbowring on GitHub, #138.
- When torrents are switched off, a release list that holds torrent releases says so at the top, with a **Switch on torrents** button for administrators (and "Ask an administrator" for everyone else). The same button is on the message after grabbing a torrent anyway and on a failed download in Activity. Thanks to a problem report sent from inside the app.
- Torrent sites that fail now say why. When FlareSolverr isn't running, the card says "Start FlareSolverr, or set its address". A site that answers "gone" (HTTP 404 or 410) says so. The "No indexer is set up" warning only shows when none has been added. Thanks to a problem report sent from inside the app.
- Activity writes a "renamed" line when a download's file name was replaced and says why.
- A release you pick by hand under Choose a release can now replace the file a title already has. Mediarium asks first ("This will replace <old file> with <release>"), only that title is affected, the old file goes to the recycle bin, and the new file is only swapped in when it is complete. Automatic searches still respect "Leave what I have alone". Reported by Jisevind on GitHub, #140.
- The release list no longer marks a release as the best match when the import would turn it away (a title set to leave what you have alone, or a file whose quality can't be told), and says so on the release. A same-quality release with a higher custom-format score is accepted at the import when the search called it an upgrade. Reported by Jisevind on GitHub, #140.
- A download that was kept now shows which file it kept and what became of the downloaded files (deleted, still seeding, or still in your download client). Reported by Jisevind on GitHub, #140.

### Changed

- Music: the artist and album grids load small thumbnails (a few KB, kept on disk) instead of full covers, with browser caching, and the artist grid only draws the cards near the screen. Several requests for the same cover share one download, only four run at once, an artist without a cover is remembered for a few hours, and the cover cache holds 20,000 covers instead of 4,000. Reported by mirisbowring on GitHub, #52.
- A show's page, Discover and the download queue are lighter and faster, especially on big libraries. The show page no longer reads every show on each refresh, Discover marks what you own from one small answer, new database indexes speed up album and queue lookups, and big answers (a show with many episodes, artist and album pages) are sent compressed. Reported by mirisbowring on GitHub, #52.
- Pages ask for less in the background: the Library only refreshes the tab you are on, the number next to Activity comes from a tiny request, the file-details counter stops once every file is read, and Activity, the Dashboard and a show's page slow down when nothing is downloading.
- After a start, the background jobs begin one after another over the first minutes instead of all at the same second, so Mediarium answers sooner on slow disks.
- With **Keep the original file names** on, a movie or a single episode whose file inside has a random name (an obfuscated post) is now saved under the release name, and the naming preset only steps in when the release name looks random too. Season packs keep using the preset. Reported by Jisevind on GitHub, #139.
- With Detailed logging on, the Radarr, Sonarr and Lidarr-style answers in the log now show what the app asked for (sort, page and filters, never the API key), so an empty card in a phone app can be matched to its request.

### Fixed

- Music: on an artist page the album list now agrees with the type chips and "More filters". Albums in your library that the filter would hide and that have no downloaded files are left out of the list, with a line "N in your library are hidden by this filter" and a Show them button. Albums with files stay, and nothing is deleted or unmonitored. Reported by u/troelsdk on Reddit.
- Choose a release for a movie no longer says "your indexers have nothing" when they did send releases that were left out because the title or year is not the movie's. It now says so and names a few of them. Reported by Hoopes80 on GitHub, #121.
- Three tests that failed now and then under load are reliable, and a small data race in the download client's poll timer is fixed.

## [3.7.4] - 2026-10-26

In short: a big library loads faster, a music import waits for MusicBrainz instead of failing, a Detailed logging switch, a Quality profile filter, folders for new titles, and a Reddit community.

### Added

- Settings > Library > Folders has **New movies go to** and **New shows go to** when a kind has more than one folder: the main folder, one of the extra folders, or the folder with the most room (free space is looked at each time a title is added, so two drives fill up side by side). The Add dialog starts on that folder. Titles from a Plex watchlist, an import list, a request, a followed collection, a grabbed release and the Radarr/Sonarr compatible API (which now honours `rootFolderPath`) go there too. Changing the rule later moves nothing. The Dashboard shows a card for every movie and TV folder, with "new titles go here" on the one in use. Contributed by WassawRoki on GitHub, #135.
- The Library has a **Quality profile** filter on the Movies and TV tabs, with the number of titles per profile, and Quality profile is a sort choice (and the Profile heading in the list view sorts). Idea from mirisbowring on GitHub, #130.
- The window for adding a movie has a tick box **Add the other films of this collection too** for movies that belong to a collection. It adds them with the same profile, folder and monitoring as the movie. Idea from SanketBaraiya on GitHub, #132.
- Settings > Logs has a **Detailed logging** switch (off by default) that writes more to the log, for finding a problem with help. It applies at once and is kept after a restart.
- Mediarium has a community on Reddit, r/Mediarium, linked from the README, the docs, the website and the menu in the app. Idea from xrandallx1 on GitHub, discussion #133.

### Changed

- A music import that cannot reach MusicBrainz (it answers "busy" or too many requests during its long overload) no longer fails the album. The lookups try again after 2, 5, 15 and 45 seconds and 2 minutes, then the album waits ("MusicBrainz is busy. Mediarium will try again later."), keeps its files, and the import is tried again every 15 minutes for up to a day without downloading anything again. **Retry now** and **Retry** repeat only the import. Idea from u/troelsdk on Reddit.
- The very large movie and show lists load faster. The file details they show (codecs, languages, short files) are no longer rebuilt on every load while files are being read, and the database keeps them in a form the lists read without opening each file's full details. The first start after this release adds an index and fills one column for every scanned file, which takes a few seconds on a very large library. Reported by mirisbowring on GitHub, #52.

### Fixed

- The Radarr "Missing Movies" card in the nzb360 app was empty when the missing movies were still waiting for a release. Monitored movies without a file are listed whether or not they are out yet. Reported by Bayharbourbutcher1 on GitHub, #94.
- The Server card's storage total counted only one drive on Docker Desktop, where every shared folder reports the same filesystem id. Contributed by WassawRoki on GitHub, #135.
- The docs say the nzb360 dashboard looks back 30 days (they said one week), and a new section answers whether "All episodes" downloads what you already have (it does not). Asked by mirisbowring on GitHub, #136.

## [3.7.3] - 2026-10-25

In short: movie releases named with the maker in front of the title are found again, the nzb360 dashboard looks back 30 days, and the episode table fits a tablet.

### Fixed

- A movie release named with the maker in front of the title, such as `Tim.Burtons.The.Nightmare.Before.Christmas.1993`, was dropped from the release list and from automatic searches because the name did not equal the movie's title. It is now taken for that movie when the year is the same and the maker's name ends in an "s" (Tim Burtons, Disneys). Names like "Bad Boys for Life" still don't match "Bad Boys". Reported by Hoopes80 on GitHub, #121.
- The nzb360 dashboard cards look back 30 days instead of 7 for movies and episodes that came in without a Mediarium download, and a movie whose file arrived after the movie was added is dated by its file. Reported by Bayharbourbutcher1 on GitHub, #94.
- On a show's page the episode table scrolled sideways on a tablet in some languages. Its buttons now wrap and the cells are a little narrower.

## [3.7.2] - 2026-10-24

In short: files that are far too short are turned away, a release search shows which indexers it asked, a show can have its own numbering, music filters for the artist pages, and more fixes for the nzb360 dashboard.

### Added

- Choose a release now starts with a short line saying how many indexers were searched and what each did ("Searched 8 indexers: 2 had releases, 5 had nothing for this title, 1 did not answer."). A button opens a table with every indexer, its type, what it found (or why it did not answer or was skipped) and how long it took. The Any indexer list has every indexer that was asked, with the number of releases next to each. Thanks to SanketBaraiya on GitHub, #122.
- A show's page has a new **Custom numbering and names** section. When the files and releases number a show differently from TMDB (a show listed as season 1 that releases call season 15, or a season that TMDB splits), you can add rules: library season, release season, an episode offset and an optional first and last episode. "This show's releases use season N" makes the common rule in one click, and **Save and rescan** stores the rules and runs Rescan files. The rules are used when files and releases are matched to episodes, for season packs and in Import a file by hand. You can also add extra search names for a show.
- A **Link a file** button on each episode row (administrators) points the episode at a video file in your library folders and marks it downloaded. Nothing is moved or renamed.
- Music: a new "Music: what to show" card under Settings > Quality. Pick which release types the artist pages list (albums, EPs, singles) and which kinds to hide (live, remix, compilation, soundtrack, demo and more), with a one-click "Official studio releases only" preset. Following an artist only adds what passes. The defaults are what it always did, so nothing changes until you change it. Idea from u/troelsdk on Reddit.
- Music: an optional "Hide bootleg-only releases" switch (off by default). It leaves out release groups whose releases are all bootlegs, promotions or pseudo-releases. Each group is checked once in the background and the answer is kept. Reported by u/troelsdk on Reddit.
- Music: each artist page has "Show: Albums EPs Singles" chips, a "More filters" section and "Use the library setting". A line such as "3 hidden: 2 live, 1 bootleg" says what is left out, with "Show them" and "Add to library". Albums already in the library are never removed by a filter change. Idea from u/troelsdk on Reddit.
- The Library has a "Looks incomplete" filter chip, a movie's page and an episode's row say "Only 1 min long", and administrators can press "Delete this file and search again" there, or in the Library's select bar for the selected titles. Each deletion asks first and blocklists the release when it is known.

### Changed

- Seeding limits: an empty box now means unlimited and 0 means don't seed, for the seed ratio limit and the seed time limit (global and per indexer). An upload limit of 0 switches uploading off while downloads carry on. Anything you had set to 0 before is changed to empty when you update, so nothing behaves differently. Private trackers may ban accounts that don't seed, so the page says so. Thanks to wivaku on GitHub, discussion #123.
- The Library and Settings menus on the left open only when you click them, and opening one closes the other. Being on a page inside a group no longer opens it.
- Choose a release for a movie, a show or an album no longer asks sites that list no movies, no TV or no music. They show as skipped in the table.

### Fixed

- A download whose video is far shorter than its episode or movie (a fake, a sample or a cut-off file, for example a one-minute "2160p episode" of 121 MB) is no longer imported as a success. Mediarium reads the length of the video before filing it, and when it is under half of the runtime TMDB gives, the download fails with a plain reason, the release is blocklisted and the next one is tried. In a season pack only the short files are left out. A file whose length can't be read is imported as before. Switch: Settings > Library > File names and importing > "Check that the video is as long as the episode or movie" (on by default). Thanks to a problem report sent from inside the app.
- The nzb360 dashboard cards for Radarr and Sonarr: some history ids were bigger than a 32-bit number, which made the movie card's history and the History tab unreadable to the app. They now fit. "Recently downloaded" keeps to the last week for items that came in without a Mediarium download, and missing movies, recommended movies, Radarr's /credit and the poster, fanart and banner pictures are answered. Reported by Bayharbourbutcher1 on GitHub, #94.
- The calendar's Today button no longer sits between the month arrows. Reported by Bayharbourbutcher1 on GitHub, #119.
- Adding a download by hand now accepts magnet links that have spaces in the name. Contributed by shinjuku712 on GitHub, #124.
- The torrents on/off switch could not be clicked once torrents were off, because the card was blurred over it. It now stays clickable.
- The table of searched indexers fits a phone.

## [3.7.1] - 2026-10-23

In short: Premiumize as a third debrid service, a Music tab in the search results, a Retry button for picked downloads, and fixes for the calendar views, the Simkl Client ID test, the nzb360 dashboard and a lost library marker file.

### Added

- Activity's bar for picked downloads has a **Retry** button, next to To the front, Pause, Resume, Stop and Remove. It retries the picked downloads that failed or were stopped and leaves the others alone. Contributed by WassawRoki on GitHub, #118.
- Premiumize as a third debrid service next to Real-Debrid and TorBox (Settings > Downloading > Torrents > Debrid service). Paste the API key from premiumize.me/account, press Test to see your customer number, when premium ends and how much of the monthly fair-use limit is used. Torrents Premiumize already has are read at once; others become a transfer and the files are brought home like with the other services. Releases Premiumize has cached get the same "Cached" tag and ranking as TorBox. Thanks to Hoopes80 on GitHub, #120.
- The search results page has a Music tab next to Movies and shows, Books and Releases when music is on. It finds artists the same way the search box does, shows how many it found, and lets you add one from the card (thanks to mirisbowring on GitHub, #112).

### Fixed

- Picking more than 200 downloads in Activity made every action in the bar fail with "Pick at most 200 downloads at a time". The page now sends a bigger pick in batches of 200, and "To the front" keeps the order of the whole pick. Contributed by WassawRoki on GitHub, #118.
- The calendar's Month, Posters, Backdrops and Agenda tabs now each show something different on a phone. Month is a small grid with a dot for each release and the picked day's list underneath, Posters and Backdrops give each day its own block of posters or wide stills, and Agenda is the plain list. The choice is remembered in the browser. Reported by Bayharbourbutcher1 on GitHub, #119.
- The Test button next to the Simkl Client ID answered "This client_id is an OAuth 2.0 app: use POST /oauth2/device instead of /oauth/pin" for apps that sign in fine. It now asks the same way Connect does (the newer way first, the older PIN way for older apps) and says "Simkl accepted this Client ID." without starting a sign-in. When Simkl turns a Client ID test or a sign-in start down, a warning line (with only the first four characters of the Client ID) is written to the log. Reported by Bayharbourbutcher1 on GitHub, #115.
- The nzb360 app's "From Radarr: Recently Downloaded" card showed "No results found". The history now answers every way an app can ask for imports: the event type as a number, a name, a list or repeated, imports as both `downloadFolderImported` (3) and `movieFolderImported` (6) for Radarr, every line with its movie and poster, sorting by title or date, `movieIds` and big pages. A movie that is in the library with a file but never came through a Mediarium download gets one import line, so it shows up too. What the app asks the history for is written to the log at debug level. Reported by Bayharbourbutcher1 on GitHub, #94.
- A library folder that lost its `.mediarium-root` file (a new drive or volume at the same path, a moved library) refused every import with no way to fix it from the app. Administrators now get **This is the right folder: create the marker** on the failed import and next to the folder in Settings > Library > Folders, with a warning that explains the risk, a stronger one (and a tick to say the drive is connected) when titles are recorded under the folder but none of their folders is there, and **Retry the failed imports** afterwards. It is written to Activity. A network folder that cannot be read for a moment is no longer reported as having lost its file. Reported by Hoopes80 on GitHub, #121 and #45.
- On a phone, long release and file names without spaces ran off the right edge of a download's row in Activity (the error text, the Details box, the history steps). They now wrap, and the Details box lines up. Reported by Hoopes80 on GitHub, #121 and #45.

## [3.7.0] - 2026-10-22

In short: the calendar shows episodes on the day and hour they air in your own time zone.

### Added

- The calendar now shows an episode on the day and hour it airs in your own time zone. Mediarium asks TVmaze for the exact air time of each episode; a show that airs Monday 9 pm in the US now sits on Tuesday morning for someone in the UK. Episodes TVmaze has no time for stay on their date, as before. Idea from wivaku on GitHub, discussion #99.
- New under the calendar: "Show times in" lets you read the calendar in this device's time zone (the default), UTC or another zone. It is kept in the browser only.
- The calendar feed (.ics) writes timed events (in UTC) for episodes with a known time, and all-day events for the rest.
- An episode whose date has come but whose air time is still hours away is no longer counted as missing or searched for.
- New switch Settings > Metadata > Air times > "Look up air times on TVmaze" (on by default). Off means TVmaze is never contacted.
- The Sonarr-style API now sends the exact air time in `airDateUtc` and the TVmaze id in `tvMazeId` when known.

## [3.6.1] - 2026-10-22

In short: Simkl's Test connection works for accounts whose account call is refused, and a notification hint reads clearer.

### Fixed

- The Simkl *Test connection* button no longer says "Simkl rejected the client ID" for an account that is connected and whose lists sync fine. When Simkl refuses the account-name call, it checks the sign-in with the same call the list sync uses. Reported by nexus4004 on GitHub, #115.
- The hint under the *TRaSH Guides sync applied* notification no longer says nothing is sent when nothing changed (the box below it does the opposite). Pointed out by Bayharbourbutcher1 on GitHub, #109.

## [3.6.0] - 2026-10-22

In short: Simkl sign-in works with new Simkl apps, you can cancel a running download right from the release list, and the statistics no longer disappear when you clear finished downloads.

### Added

- Radarr and Sonarr apps such as nzb360 can now browse folders: Mediarium answers `/filesystem` (with `includeFiles`), `/filesystem/type` and `/filesystem/mediafiles` for your library folders and the downloads folder, `/ping`, `/log/file`, removing several queue entries at once (`DELETE /queue/bulk`) and `POST /queue/grab/{id}`. Anything outside those folders is left out. Thanks to Bayharbourbutcher1 on GitHub, #94.
- New option *Also tell me when nothing changed* under the *TRaSH Guides sync applied* notification: you then also get "TRaSH Guides checked: nothing needed updating", and a check that failed always sends "TRaSH Guides check failed: ...". Thanks to Bayharbourbutcher1 on GitHub, #109.
- When a release in the interactive list is refused because that movie or episode is already downloading, the message now shows the running download (progress and size) and a *Cancel it and grab this one* button, with a question first. It stops that download, deletes its partial files and grabs the release you picked in one step. Thanks to nexus4004 on GitHub, #116.
- The Simkl card shows the sign-in code in big letters with a Copy button, an "Open Simkl and enter this code" button, a countdown, and "Connected as <name>" when it is done. If you decline or the code runs out it says so and offers "Start again".
- If Simkl gives a refresh token, Mediarium keeps it (encrypted) and renews the sign-in when it runs out, so lists keep working.

### Fixed

- Connecting a Simkl account with an app made today ("This client_id is an OAuth 2.0 app: use POST /oauth2/device instead of /oauth/pin"). Mediarium now signs in with Simkl's OAuth 2.0 device code sign-in and falls back to the older PIN sign-in by itself for older apps. Thanks to Bayharbourbutcher1 and nexus4004 on GitHub, #115.
- The download numbers on the Statistics page and the dashboard (totals, the months, the Usenet share) are now counted as downloads happen and no longer disappear when you clear finished downloads from Activity or the history runs out. They are filled once from what the history held. New *Reset statistics* button on the Statistics page (administrators, with a question). Thanks to SanketBaraiya on GitHub, #117.

## [3.5.0] - 2026-10-22

In short: shows that ended are marked as ended, the show page tells what is monitored and how much space it uses, Simkl sign-in is fixed, and the assistant search is more robust.

### Added

- A show's page now says what is being monitored, in a small tag by the name: Monitoring: all episodes, new episodes only, only episodes that haven't aired yet, season 2 only, some episodes, or Not monitoring. The Monitored switch adds the count ("Episodes monitored: 12 of 40"). Thanks to Bayharbourbutcher1 on GitHub, #114.
- Size on disk on a show's and a movie's page, the size of each season, and the total of the Movies or Shows tab at the end of the Library's status chips (Shown: x of y when a filter is on). Thanks to Bayharbourbutcher1 on GitHub, #114.
- Seasons on this page (Collapsed, Latest season open, All open) on a show's page, kept in this browser; Open all and Close all were already there. Thanks to Bayharbourbutcher1 on GitHub, #114.
- The assistant search (`library_search`) also matches genres and the description, and has a `genre` argument (Action, Sci-Fi...). An empty search says "No titles matched" and how many titles the library holds. Thanks to mirisbowring on GitHub, #97.
- Notification event **TRaSH Guides sync applied**, off until you tick it. It sends one message when the automatic or manual TRaSH update changed custom formats (names, then "and N more") and profile scores, and nothing when nothing changed. Thanks to Bayharbourbutcher1 on GitHub, #109.

### Fixed

- Shows that had ended were not marked as ended in the Library. The status is now read from TMDB for every show, also the ones that are not monitored, once a day for running shows and once a week for finished ones. Thanks to SanketBaraiya on GitHub, #113.
- A show set to "Only episodes that haven't aired yet" now has its Monitored switch on (also through the Sonarr style API), ticking an episode or a season on a switched-off show switches the show on, and shows that were left off after that choice are switched back on when Mediarium starts. A show you switched off yourself is left alone. Thanks to Bayharbourbutcher1 on GitHub, #114.
- Asking the assistant for titles through MCP (library_search) no longer comes back as an empty "error communicating with the MCP server". Every failure is now a normal answer with a plain explanation, the search no longer scans the disks for subtitle files or reads every file's size unless the question needs it, and the searches accept movie/movies/film, tv/series/shows and the like. Thanks to mirisbowring on GitHub, #97.
- Connecting a Simkl account. The sign-in now sends the redirect address the guide tells you to enter (`urn:ietf:wg:oauth:2.0:oob`) and the app name and version Simkl asks for, and when Simkl refuses (for example with status 400) the card shows Simkl's own words and what to check. The badge on the Simkl key card says "Client ID saved" instead of "Connected", and the account card has a **Test connection** button that shows your Simkl name. Thanks to Bayharbourbutcher1 on GitHub, #115 (and nexus4004 on GitHub, #115).

## [3.4.0] - 2026-10-22

In short: Home Assistant can sign in to MCP, Discover has language and rating filters, richer notifications, import from any folder, and a number of fixes found by users.

### Added

- Apps like nzb360 that ask Radarr for recommended movies on their home screen now get an answer: what is trending on TMDB without the movies you already have (up to 20, refreshed hourly). Several settings pages those apps load (naming, media management, download client and indexer options, delay profiles, exclusions, backups, auto tagging) are answered too, so they no longer end up as unanswered requests in the log. Thanks to Bayharbourbutcher1 on GitHub, #94.
- Library filters have a new **Missing subtitles** choice next to Missing audio: pick a language and see the titles that have no subtitles in it, neither inside the video nor as a subtitle file next to it (like Movie.nl.srt). Subtitle files next to the video now also count for the existing Subtitle language filter. The assistant tool library_search has a matching missing_subtitle_language. Thanks to nexus4004 on GitHub, #89.
- The "Torrenting without a VPN" notice on the dashboard has a button **My download client is already behind a VPN** that hides it for good (administrators; the same option is under Settings > VPN, where switching it off shows the notice again). The notice is also left out when the built-in torrent client is off and torrents go to an external client. Thanks to Bayharbourbutcher1 on GitHub, #108.
- The "download started" and "ready to watch" messages now say the custom format score, the custom formats it matched (the top five), the release group and the indexer, whenever they are known. Webhooks get the same as `customFormatScore`, `customFormats`, `releaseGroup`, `indexer` and `size`, and a custom JSON body can use `{{customFormatScore}}`, `{{customFormats}}`, `{{releaseGroup}}`, `{{indexer}}`, `{{size}}` and `{{sizeText}}`. (Bayharbourbutcher1 on GitHub, #109)
- Two new events, **Download client down** and **Download client back**, for the torrent client and the Usenet downloader you connected and for the built-in Usenet downloader. One message per outage, off until you tick them. (Bayharbourbutcher1 on GitHub, #109)
- Import a file by hand now looks in any folder you choose (type it or pick it), not only the downloads folder, and a file can come in as a hardlink, a copy or a move. Incomplete download folders (like qBittorrent's `incomplete`), samples and unfinished files are left out unless you turn on Show incomplete downloads. (lazy-adams on GitHub, #110)
- The search results page has a Books tab, next to Movies and shows and Releases, when ebooks or audiobooks are on. It shows the same books as the search box, with the same Add button and the number found. (Deemer15 on GitHub, #112)
- Discover (Movies and TV shows tabs) has a **More filters** row: **Original language** (English, Korean, Japanese and the other common ones first, then every other language, named in your own language), **Lowest rating** (6+, 7+, 8+; titles with very few votes are left out) and **Runtime** (under 90, 90 to 120, over 120 minutes; for shows, per episode). The heading says what is filtered, for example "Shows in Korean from 2020 to 2026, rated 7+", and the choices stay in the address so a reload or a shared link shows the same list. Thanks to an idea sent from inside the app.
- Discover: **Hide owned** now keeps reading further pages until the grid is full of titles you don't have, instead of leaving holes where your titles were.
- MCP assistants that look for a sign-in by themselves, such as Home Assistant, can now connect. Mediarium answers the standard OAuth discovery addresses (`/.well-known/oauth-protected-resource`, `/.well-known/oauth-authorization-server`), lets an app register itself, and shows an Allow page where an administrator signs in and approves. API keys keep working as before. Thanks to mirisbowring on GitHub, #97.
- Under Settings > Other apps, the MCP card lists connected apps (name, account, access, when connected, last used) with a Revoke button, and a form to register a client for apps that ask for a client ID and secret (for example Home Assistant's application credentials).

### Changed

- The 401 from the MCP address now says where the sign-in information is (`WWW-Authenticate: Bearer resource_metadata=...`).

### Fixed

- Pressing Pause on a download that runs in an external torrent client (qBittorrent, Transmission and the others) now pauses the torrent in the client too; before, only Mediarium stopped watching and the client carried on. Resume starts it again. A torrent you pause in the client yourself is left alone and is no longer mistaken for a stalled download. Thanks to Bayharbourbutcher1 on GitHub, #108.
- Searching for the releases of a book no longer asks movie and TV sites, and the second, title-only search leaves out indexers that already failed. The search stops after 25 seconds and shows what the quick indexers found instead of failing, and the list says which indexers were left out. (Deemer15 on GitHub, #111)
- Unknown `/.well-known/...` and other discovery addresses answered the web page's HTML, which made some MCP clients stop with a JSON error. They now answer a JSON 404.

## [3.3.0] - 2026-10-21

In short: connect AI assistants to your library, use SABnzbd or NZBGet for Usenet, see what is inside your video files, order and group qualities, and rescan music albums.

### Added

- Ask your library questions from a chat program or a voice assistant. Mediarium now has an MCP address (`/mcp`) that programs supporting MCP, and Home Assistant's voice assistant, can use to answer things like "which movies are not FuN releases?", "how many movies are over 15 GB?" or "which downloads failed?". It is off until you switch on Let AI assistants connect (MCP) under Settings > Other apps, and it only works with an administrator's API key. A read-only key can only ask questions. Adding titles, switching a profile, retrying a failed download and adding a preferred term are shown first and only happen after a yes. Idea from mirisbowring on GitHub, #97. See docs/mcp.md.
- Usenet releases can now go to SABnzbd or NZBGet instead of the built-in downloader. Settings > Downloading > Usenet > "Use SABnzbd or NZBGet": pick the downloader, enter its address and API key (SABnzbd) or login (NZBGet), a category (plus one per movies, TV, music and books) and a priority, press Test, then switch on "Send Usenet releases to ...". The built-in downloader stays the default. Progress, pause, resume and remove show under Activity > Download clients, a release the downloader gives up on is blocklisted and the next one is tried, and finished files are imported from the downloader's folder (with path mapping) without being moved or deleted. Thanks to xrandallx1 on GitHub, #92.
- Music: a **Rescan album folder** button on an album (administrators) re-reads the audio files in the album's folder, matches them to the tracks by tags, track numbers and titles, and updates which tracks have a file, the album's quality and its status. It works for albums already in your library, which the import scan skips, and for an album that has no folder recorded yet (it looks in the folder Mediarium would use, or one of the artist's folders with the album's name). If the album is still incomplete and monitored it says so, lists the missing tracks and offers **Search for missing tracks**. Idea from u/troelsdk on Reddit.
- Music: **Delete file** in an album's Files tab (administrators) removes one file from the album folder after you confirm (recycle bin when it is on). The track loses its link and the album's status and quality are worked out again; with no audio left the album is wanted again so a better release can be searched. Only files inside the album's folder, inside the music folder, can be deleted. Idea from u/troelsdk on Reddit.
- Music: **Search for missing tracks** (and "Look for better") now also works for a downloaded album with tracks missing, and takes any release the profile accepts, not only an upgrade. Idea from u/troelsdk on Reddit.
- Quality profiles can have their own quality order and groups, like the quality list in Radarr and Sonarr. In a profile's editor (under Show advanced options) unfold "Quality order and groups" and press "Customise order and groups": drag the qualities, use the arrows (or the arrow keys on a row's handle) to rank them your way, and tick "Pick" on several to put them in a group that counts as one rank. The cutoff can be a whole group. "Use TRaSH layout", "Treat web and TV as equal" and "Reset to default order" help you start. Automatic search, the best match in the search list, upgrades, the "below cutoff" lists and the delay profile all follow the order. Profiles without a custom order behave exactly as before. Importing a TRaSH Guides profile sets the order when the guide groups or ranks qualities differently. The Radarr/Sonarr compatible quality profile answers show groups the way those apps do. Thanks to Bayharbourbutcher1 on GitHub, #87.
- Mediarium now reads what is inside your video files: the video codec, picture size, 8 or 10 bit, SDR, HDR10, HDR10+, Dolby Vision or HLG, every audio track (codec, channels, language, Atmos when the track says so) and every subtitle track. A movie's page and each downloaded episode show it as a short line of chips (`HEVC 10-bit HDR10`, `2160p`, `TrueHD 7.1 Atmos`, `EN, DE audio`, `EN, NL subs`). It reads only the headers of MKV, WebM, MP4, M4V and MOV files, needs no extra program, and goes through your existing library slowly in the background. Thanks to nexus4004 (GitHub) for the idea (#89).
- New Library filters: video codec, HDR, resolution, audio language, audio codec, subtitle language, and "missing audio" for a language (for example 4K films with no German track). They are kept in the address like the other filters.
- The Radarr and Sonarr style API now fills `mediaInfo` on movie and episode files (`videoCodec`, `videoBitDepth`, `videoDynamicRangeType`, `audioCodec`, `audioChannels`, `audioLanguages`, `subtitles`, `resolution`, `runTime`), and the assistant (MCP) `library_search` tool can filter by `audio_language` and `video_codec`.
- WebP covers. A book cover that is a WebP picture (in an EPUB, from Open Library, from the Cover Art Archive, as comic pages or uploaded) is now read and kept as a JPEG instead of being refused. A `cover.webp` or `folder.webp` in an album folder is kept and shown too. (No issue found for this, so no credit line.)

### Changed

- The search box popup keeps settings out of the way. The All tab shows at most three settings matches (a "Show all" row opens the rest) and they come after the titles unless what you typed is a setting's name; All | Media | Settings tabs appear when settings match, and the last tab you picked is remembered in this browser. Thanks to mirisbowring on GitHub, #93.
- Mediarium now requires Go 1.26.10 to build, after a security scan reported a certificate-handling problem in 1.26.9 (the Docker images were already built with a newer Go).

### Fixed

- Book search: Open Library answered "422" for text its search syntax can't read (an unclosed bracket or quote, a lone colon). Mediarium now retries with just the words, and when Open Library still refuses it says "Open Library couldn't read that search. Try fewer or simpler words." The search box in the header showed an empty list in that case; it now shows the message.
- Interactive search: the **Score** column showed only the custom-format part of the score. It now shows the whole score the pick uses (formats + preferred terms + the small bonus of a PROPER/REPACK), equal to the total in the "Why this score" row, and sorting by Score uses it. A profile with preferred terms but no custom formats now gets the column too.
- Checking a site that needs FlareSolverr no longer shows "the check timed out" while FlareSolverr is still solving the Cloudflare challenge. The background check gave up after 30 seconds, the Test button waited 100; both now wait up to 100 seconds when FlareSolverr is set up, searches up to 150. The Test button says "Solving the Cloudflare check, this can take up to a minute" while it waits, and a real timeout now names FlareSolverr, how long it waited and what to try. Thanks to Bayharbourbutcher1 on GitHub, #86.

## [3.2.20] - 2026-10-21

In short: phone apps get a real history, notifications mention subtitles, optional automatic single sign-on, up to 500 downloads at once, and several fixes.

### Added

- Apps like nzb360 now get a real history from Mediarium, so their "Recently downloaded" cards fill up instead of saying "No results found". Each download shows as grabbed, and as imported or failed once it ends. Also answered: history since a date, history of one movie or show, episode and movie files, the calendar with the episode file, parsing a release name, and empty lists for rename and manual import. Thanks to Bayharbourbutcher1 on GitHub, #94.
- The "ready to watch" notification now says where the subtitles stand: "Already there (en, nl)", "None yet, searching for en" and so on. It appears in every channel (Discord, Telegram, email, push, webhook) and only while subtitles are switched on. Webhooks get a new `subtitles` field, and custom webhook bodies get `{{subtitles}}`. (SanketBaraiya on GitHub, #106)
- New setting "Sign in automatically with" (Settings > Account & Access > All accounts). With single sign-on chosen, visitors who are not signed in go straight to the provider and come back to the page they asked for. Open the address with `?no-redirect=1` (or `?disable-auth-redirect`) for the normal sign-in page. Off by default. (mirisbowring on GitHub, #105)
- A switch "Built-in minimum size check" (Settings > Library > Quality > Size limits). On by default. Off, automatic searches no longer skip a release for being too small for its quality, and the release list stops showing "smaller than a real ... release is likely to be". Reported from inside the app (Mediarium reference 20261020-200637-1fa7f504).
- **Downloads at the same time** is a number box from 1 to 500 instead of five buttons, so a download client such as qBittorrent can run as many torrents at once as it did for Radarr and Sonarr. It saves by itself a moment after you stop typing. The built-in Usenet and torrent downloaders keep their own limit (Usenet: your provider's connections, 5 to 50; torrents: 20), the rest wait in line. Thanks to WassawRoki on GitHub, #102.

### Changed

- The built-in minimum for a TV episode now shrinks with the episode length when TMDB says it is under 30 minutes (table value times runtime over 30, never under 15 MB), so real releases of short shows (a 5 minute WEB-DL 1080p episode needs about 25 MB instead of 150 MB) are no longer skipped. Movies and normal episodes are unchanged.
- Development: vite 8.3.5 (Dependabot, #103).

### Fixed

- Adding custom formats that a quality profile already has no longer re-scores them silently. They are skipped and keep their score, and the message says per profile how many were added and how many were already there. A new box, "Replace the score if the profile already has the format", gives them the new score on purpose. The Add formats list in a profile says when every format is already in it. Thanks to Bayharbourbutcher1 on GitHub, #87.
- The "More" menu on a torrent card in Activity > Download clients no longer opens behind the next card. An open menu now sits above the cards around it, and it scrolls into view when it opens near the bottom of the window. Thanks to nexus4004 on GitHub, #107.

## [3.2.19] - 2026-10-20

In short: nzb360 and other phone apps show scores, naming has folder formats and TRaSH presets that save, size limits are separate for movies and TV, and long cards fold away.

### Added

- Separate Movie folder and Show folder formats under Settings > Library > File names and importing > Custom, with ready-made choices (Mediarium default, TRaSH recommended, and TMDb id versions for Plex, Emby and Jellyfin) and a live preview. They only name the folder of a new title; a movie or show that already has files keeps its folder. (Bayharbourbutcher1 on GitHub, #95)
- Release lists in apps like nzb360 now show what Radarr and Sonarr show: the custom formats a release matches and their score, the quality revision (repack or proper), the edition, seeders and leechers, and the reasons an automatic search would skip it. The best match is listed first. Reported by Bayharbourbutcher1 on GitHub, #94.
- The apps' "cutoff unmet" list, saved filters, custom format list and the settings lists they load at start (tags in detail, display and host settings, notifications, import lists, remote path mappings, updates, tasks, log, metadata) now get a proper answer instead of "not found". Releases pushed from other tools are answered with a clear refusal. Reported by Bayharbourbutcher1 on GitHub, #94.

### Changed

- Size limits are now separate for Movies and TV, each with its own tab, switch and Apply TRaSH sizes. Radarr's TRaSH lists fill the Movies table and Sonarr's the TV table. On upgrade the TV table starts as a copy of your current table, so no check changes. (Bayharbourbutcher1 on GitHub, #95)
- The Custom formats card, the Size limits card and the Music card on the Quality page are folded away until opened, with a short summary and your choice remembered. Custom format scores in the profile editor are folded too, and open by themselves when you add formats or a score has a mistake. (Bayharbourbutcher1 on GitHub, #95)

### Fixed

- The TRaSH file name formats (Plex, Emby, Jellyfin with TMDb id) no longer fail to save with "at most 200 characters". A format can now be up to 500 characters. (Bayharbourbutcher1 on GitHub, #95)

## [3.2.17] - 2026-10-20

In short: phone apps can search for releases, the search box finds settings, and more TRaSH help.

### Added

- Each row in a profile's Custom format scores list has a bin button that takes the format out of the profile. (Bayharbourbutcher1 on GitHub, #87)
- New file name choices under Settings > File names and importing > Custom > Start from: "TRaSH recommended", plus Plex, Emby and Jellyfin versions with the TMDb id. Nothing existing changes. (Bayharbourbutcher1 on GitHub, #95)
- "Apply TRaSH sizes" on the Size limits card fills the table with the sizes the TRaSH Guides recommend (movies, streaming and 4K SQP, anime, series, anime series). It shows what changed first and saves nothing until you press Save. (Bayharbourbutcher1 on GitHub, #95)
- Phone apps built for Radarr and Sonarr (nzb360 and others) can now run an interactive release search: pick a movie, episode or season, see what your indexers have, and tap one to download it (Bayharbourbutcher1 on GitHub, #94).
- Radarr and Sonarr apps also get the list of your indexers and a download client entry, and a request Mediarium does not answer is written to the log with its address instead of failing without a trace (Bayharbourbutcher1 on GitHub, #94).
- The search box at the top also finds settings. Type "folders" or "temp folder" and a Settings group shows the page or the setting; picking one opens the page, scrolls to the card and lights it up for a moment (mirisbowring on GitHub, #93).

### Fixed

- Importing TRaSH custom formats that score 0 now adds them to the quality profile with a score of 0 instead of skipping them, from the TRaSH tab, "Add to profiles" and "Add formats" on a profile. They show in the profile's Custom format scores list. A 0 changes no release's score. (Bayharbourbutcher1 on GitHub, #87)

## [3.2.16] - 2026-10-20

In short: Usenet downloads with a split 7z archive are unpacked.

### Fixed

- Usenet downloads where the video is inside a 7z archive cut into pieces (`name.7z.001`, `.002`, ...) are now unpacked. Before, only a plain `.7z` was recognised, so these ended as "No video in a download". Reported by xrandallx1 on GitHub (#92) and u/troelsdk on Reddit.

## [3.2.15] - 2026-10-20

In short: multi-language releases rank better when you list several languages, and the TRaSH update tells you what it did.

### Fixed

- A German release with `DL` after the source (`German.BDRip.DL`) is now read as dual language, the same as `German.DL.AC3`, so both rank the same. Reported by mirisbowring on GitHub, #91.
- Formats imported from the TRaSH tab, or added with "Add to profiles...", now show up in a profile's edit form that is already open, instead of leaving it out of date (and saving it would drop the new scores). The form picks up the new scores and keeps anything you typed. Reported by Bayharbourbutcher1 on GitHub, #87.

### Changed

- When you list several audio languages (for example German, English), a multi-language release that has the first one now ranks above a plain release in that language, because it also carries the others. With one language nothing changes. Reported by mirisbowring on GitHub, #91.

### Added

- "Update from TRaSH" now leaves a result on the Custom formats card ("Checked the TRaSH Guides: 3 formats updated, 12 already up to date, 2 profile scores changed", or nothing to update). The same line goes to Activity and the server log, for the automatic check too. Suggested by Bayharbourbutcher1 on GitHub, #87.
- Under the "Keep TRaSH formats up to date" switch the card shows when the guides were last checked and about when the next check is, and you can choose every day or every week. Suggested by Bayharbourbutcher1 on GitHub, #87.

## [3.2.14] - 2026-10-19

In short: the search list says why a release was not the best match.

### Changed
- The details row under a release in interactive search now says why a release that was not rejected was not the best match: your preferred language, a higher quality, a cached release, a higher score (with the matched terms and formats of both releases), a torrent with no seeders, or, between two equal releases, the indexer's priority, the protocol or the seeders. Thanks to mirisbowring on GitHub, #91.
- The details row also lists the preferred terms a release matched, with their scores, next to the custom formats. Thanks to mirisbowring on GitHub, #91.

## [3.2.13] - 2026-10-19

In short: subtitle results get a Fit even when your video file's name says nothing about its release.

### Changed
- In the subtitle list, Fit now also compares each result with the name of the release that was downloaded for the video (Mediarium remembers it) and with the stored quality, and takes the best score, so a movie that came from a YTS release can match a YTS subtitle even though the file is named `Title (Year).mp4`. Rating stays empty for SubDL, which sends none. The same comparison is used when Mediarium picks a subtitle by itself (asked for by SanketBaraiya on GitHub, #83).

## [3.2.12] - 2026-10-19

In short: the address of a site on your own network could not be edited yet.

### Fixed
- The address of a site on your own network (BitMagnet, for example) stayed a fixed choice of its two listed links, with no Address field when editing. The site list your server had saved came from an older version and didn't say which sites run on your network; it is worked out when the list is read now, so the field is there without pressing Update list (reported by userkbmsr-png on GitHub, #90).

## [3.2.11] - 2026-10-19

In short: see why a release got its score, and use your own address for a site on your network.

### Added
- A site from the list that runs on your own network, such as BitMagnet (Local DHT), can now be pointed at your own server. When you add it (or edit it later) there is an Address field filled in with the example address, and you can type something like http://192.168.1.10:3333. Test then asks that server, and a refused connection on a 127.0.0.1 address now explains that inside Docker 127.0.0.1 is the Mediarium container itself. Sites on the public internet keep to the addresses in their definition. Thanks to userkbmsr-png on GitHub, #90.
- The search list can now say why a release got its score. A small arrow after the score opens a row under the release with each matched custom format and its score in the chosen profile, the total, the profile's minimum score and the score upgrades stop at, and every reason an automatic search would skip it (quality or language not taken, size outside the limits, score under the minimum, blocklisted, too few seeders, a file you already have that is as good). It works by touch and keyboard, no hovering. "Show why" above the list opens all of them, and your choice is remembered. Asked for by Bayharbourbutcher1 on GitHub, #87.

## [3.2.10] - 2026-10-19

In short: SubDL subtitles that were found but still thrown away, and a cropped arrow on the indexer card.

### Fixed
- SubDL subtitles were still thrown away as having "no usable download link": SubDL's link carries more after the file name (a query or a fragment), which Mediarium counted as an invalid path. Only the path is used now, and the Details line says when there was more after it (reported by SanketBaraiya on GitHub, #83).
- The little arrow that opens the reason of a failed test on an indexer card was cropped. It has room now (SanketBaraiya on GitHub, #80).

## [3.2.9] - 2026-10-19

In short: a minimum number of seeders per torrent indexer, and tidier indexer cards.

### Changed
- The indexer cards in a row are the same height with the buttons at the bottom, and each card shows its test result and limits in at most two short lines with the full text on hover (a failure opens its reason when you tap it). Nothing is hidden: a passed test older than a day is just shown dimmer. Asked for by SanketBaraiya on GitHub, #80.

### Added
- A **Minimum seeders** box on every torrent indexer card. Releases from that indexer with fewer seeders than the number are skipped by the automatic searches, the check for new releases, upgrades and season packs, so downloads stall less often. 0 turns it off (the default). Releases your debrid service already has cached, and releases that don't say how many seeders they have, are never skipped. In a search by hand every release is still listed; the ones under the minimum get a "Below minimum seeders" label and you can still grab them. Also in the settings file (`minSeeders`) and the API, and a minimum set in Prowlarr comes along when you import. Thanks to Bayharbourbutcher1 on GitHub, #88.

## [3.2.8] - 2026-10-19

In short: custom formats from the TRaSH Guides are easier to score, add and keep up to date.

### Added
- Custom formats added from the TRaSH Guides are now scored with TRaSH's default score in your default profile unless you choose "Don't score them", and the list shows the score each format will get before you press Add. Thanks to Bayharbourbutcher1 on GitHub (#87).
- You can tick several custom formats and add them to one or more profiles in one go (with TRaSH's score for each, or one score you type), and the profile edit form has an "Add formats" button for the same. Thanks to Bayharbourbutcher1 on GitHub (#87).
- New "Keep TRaSH formats up to date" switch (off by default) and an "Update from TRaSH" button that shows what would change first. Conditions of TRaSH formats follow the guides, and a profile's score follows only while you haven't changed it yourself. Thanks to Bayharbourbutcher1 on GitHub (#87).
- In the release list of a manual search, the release an automatic search would take is marked "Best match" and put first, followed by the others from the highest custom format score down. Automatic searches already took the highest score within the same quality. Thanks to Bayharbourbutcher1 on GitHub (#87).

## [3.2.7] - 2026-10-19

In short: a fix for tools like Maintainerr that act on a season, SubDL subtitles that were found but thrown away, and the indexer card icon.

### Fixed
- The Sonarr-compatible episode list ignored `seasonNumber`, so a tool that asked for one season (Maintainerr, for example) got every season of the show and could act on episodes that were never meant, such as unmonitoring season 7 because of a rule about season 1. It now answers with only the season asked for (also `episodeIds` and `episodeFileId`). If your episodes were unmonitored like this, open the show and choose which episodes to monitor again (reported by u/troelsdk on Reddit).
- SubDL subtitles were found and then all thrown away as having "no usable download link" because Mediarium only knew one shape of SubDL's download path. Any plain path under /subtitle/ is accepted now, and when a link is still turned down the Details line shows what it looked like (reported by SanketBaraiya on GitHub, #83).
- The icon on an indexer card (the magnet or server symbol) sat in the top-left corner of a square box with sharp corners. It is now a rounded tile with the symbol centred (SanketBaraiya on GitHub, #80).

## [3.2.6] - 2026-10-19

In short: a tidier Indexers & Search page, and a way to see why a subtitle search finds nothing.
- Every section of the Indexers & Search page is one full-width card, and your indexers sit in up to three columns, with no card overlapping another at any width.
- When a subtitle search finds nothing, a Details line shows what each site was asked and what it answered, and SubDL is asked in more forgiving ways.

### Fixed
- On Settings > Indexers & Search the "Your indexers" card no longer overlaps the "Add an indexer" card at medium widths. Every section is one full-width card, stacked (reported by SanketBaraiya on GitHub, #80).
- SubDL lookups are more forgiving: if every lookup finds nothing it is repeated with fewer filters, the language is accepted in any spelling, full download links are accepted, and hearing-impaired results are ranked lower instead of dropped (SanketBaraiya on GitHub, #83).

### Changed
- The indexer list is a grid of up to three columns (two on medium screens, one on a phone). On a wide screen the add card shows the search and filters beside the list of sites (SanketBaraiya on GitHub, #80).
- When a subtitle search finds nothing, a collapsed Details line under the result lists, for each site and lookup, what was asked and what came back (never keys). The search answer of the movie and episode subtitle endpoints is now an object with `results` and `diagnostics` instead of a bare list.

## [3.2.5] - 2026-10-19

In short: release dates for your own country, and the Indexers & Search page fixed.
- A new setting picks the country for a movie's release dates, and a date is never taken from some other country any more.
- The Add an indexer card no longer slides over the sections below it when you scroll.

### Added
- **Country for release dates** under Settings > Info, lists and subtitles. Pick your own country (India, say, while reading in English); left on "Same as the info language" it works as before. Asked for by SanketBaraiya on GitHub, #82.

### Changed
- A movie's cinema and digital dates now come from your country, then from the US (shown with "(US)"), and otherwise say "Not announced". They are never taken from some other country any more, so no more stray (BR) or (IN). The calendar follows the same rule and re-reads its saved dates when you change the country (SanketBaraiya on GitHub, #82).

### Fixed
- On Settings > Indexers & Search the "Add an indexer" card no longer sticks to the screen or scrolls inside itself, so it can't slide over "Cloudflare sites" and "IRC announce" any more. The page scrolls as one again (reported by SanketBaraiya on GitHub, #80).

## [3.2.4] - 2026-10-19

In short: fixes for outside torrent clients, from your reports.
- An indexer's seeding rules now reach qBittorrent (they never did), and the Category box stays empty when you clear it.
- Stopping or removing a download also removes the torrent Mediarium sent to qBittorrent or Transmission, unless it has finished (a switch in the download client card).

### Added
- **When I stop or remove a download, remove it from the client too** in the download client card (on by default). Stopping a download, removing it from the list, removing its movie or show, or pressing Blocklist & search again now also removes the torrent Mediarium sent, with what it downloaded, from qBittorrent or Transmission. A finished torrent, an imported download and a torrent that was in the client before Mediarium sent it are left alone (Blocklist & search again also removes a finished one). If the client is down or has lost the torrent, the download is removed from Mediarium anyway. Asked for by Bayharbourbutcher1 on GitHub, #85.

### Fixed
- The Category field in the download client card no longer refills with "mediarium" after you clear it. If you fill in a category for some kinds and leave the main one empty, the other kinds are now added with no category (the `mediarium-qN` tag still lets Mediarium find its torrents). Only when everything is empty is "mediarium" used. Reported by Bayharbourbutcher1 on GitHub, #79.
- An indexer's seeding rules never reached the download client. Mediarium didn't remember which indexer a release came from, so only the global limit was ever sent. It now records the indexer when a release is grabbed (from a search, the feed check or a scheduled search) and sends that indexer's ratio and time to qBittorrent when the torrent is added. Reported by Bayharbourbutcher1 on GitHub, #79.

## [3.2.3] - 2026-10-18

In short: release dates on the movie page, and fixes for second copies and for subtitles.
- A movie's page shows when it is in cinemas and when it comes out digitally, and the calendar shows both days.
- A release that may not replace your file is no longer imported next to it under another name (this left second copies with TRaSH-style names).
- The subtitle search asks each site by TMDB id, IMDb id and title, reads more pages, and shows an error instead of "No subtitles found".

### Fixed
- A release that is not allowed to replace the file you have is no longer imported next to it when its file name differs (for example with TRaSH-style names). Before, a worse release, or any release for a title set to keep its file, landed beside the good file and became the one Mediarium pointed at, leaving two copies. It is now turned away with "Kept the file you already have." (reported by dxtrlws on GitHub, #84)
- A file whose quality is not stored is now read from its name, including bracketed names like `[Bluray-1080p]` and `[Remux-2160p]`; a file whose quality cannot be told is never counted as worse than a new release.
- When a new version replaces a file under another name, the old file goes to the recycle bin (when it is on) together with the subtitles and other files named after it, instead of being deleted and leaving them behind. Choosing "Overwrite" on a parked "Ask me each time" conflict now also removes the old file that had another name.
- Searching for subtitles could say "no subtitles" for well-known titles that OpenSubtitles and SubDL do have. Both sites are now asked by TMDB id first, then by IMDb id, then by title and year, and up to three pages of results are read. A site that fails to answer is now shown as an error instead of "No subtitles found", and a failed search is no longer remembered for days (reported by SanketBaraiya on GitHub, #83).
- Subtitle results from an add-on show the add-on's own name in the From column, and Rating and Fit are left empty when there is nothing to base them on, instead of a dash or 0.

### Added
- A movie's page now shows when it is in cinemas and when it comes out digitally (with how long until then when it is still ahead), for your country, and the calendar shows a monitored movie on both days, marked Cinema and Digital. The calendar learns the digital dates a few movies at a time in the background, so right after the update it shows only the cinema dates. Thanks to SanketBaraiya on GitHub, #82.

## [3.2.2] - 2026-10-18

In short: a tidier indexer page and a round of fixes from a full check of the 3.2 changes.
- The indexer list is sorted by priority, in two columns, and the Add card stays in view.
- The problem report form tells you when a newer version is out, and an indexer error that an update fixed says so.
- Members no longer see server folder paths, a disconnected library folder is better protected, and settings save all or nothing.
- Fixes for rescan, same-name shows, season packs and resuming downloads after a restart.

### Changed
- The indexer list is sorted by priority (lowest number first) and shown as compact cards in two columns, the Add card stays in view while you scroll, and a filter box appears when you have more than eight indexers. Asked for by SanketBaraiya on GitHub, #80.

### Added
- The problem report form tells you when a newer version is out (it says which version you are on and which is newest, and that many problems are fixed by updating) before you send it, and says to leave an email or GitHub name if you would like an answer.
- An indexer that shows a known error from an older version says which version fixed it and to update and press Try again.

### Fixed
- Shows with the same name: a show you are searching for (monitored) now always gets the releases without a country tag before one you are not searching for. The American-first rule only decides between shows that are all monitored (or all unmonitored).
- Rescan files on a show: when the show's folder also holds files of other shows, a file is only given to this show when the title in its name is the show's. Files named for another show stay where they are and are listed as not matched.
- Rescan files on a show: a smaller file for two episodes that you added by hand is no longer dropped as a copy of a bigger file that an episode already has.
- Season packs: a season that keeps finding no pack is searched for six times (once a week) and then left alone until an episode is added to it, you change the season pack setting, or 60 days have passed.
- Pause while streaming: the list of paused downloads can no longer lose entries when the restart resume and the stream check change it at the same time.
- Settings > Downloading: the download client card keeps what you typed when it reloads because another card changed, and says so when its settings can't be loaded.
- Members no longer see server folder paths in the downloads list (failed-import messages, conflict paths) or the second-copies folder.
- Imports into a library folder that sits inside another library folder are now checked against that inner folder's own marker.
- Season packs and the resume-interrupted option are now saved together with the rest of a settings update, so a failed save no longer leaves them half-changed.
- When a restart interrupted downloads that could not carry on by themselves, Activity now says so and that they stay paused.
- A settings file that names an indexer priority with an old word ("preferred", "normal", "last resort") or a number in quotes no longer shows a change on every check.
- Simkl connect: the "waiting for the code" wait is no longer cut short when the client ID box changes, and it stops if you leave the page.
- Person page: moving from one person to another can no longer show the previous person's details.
- Settings > Indexers: a leftover filter word can no longer hide a short indexer list.

## [3.2.1] - 2026-10-18

In short: new indexers and lists, and fixes for what you reported after 3.2.0.
- Indexer priority is a number from 1 to 50 like Prowlarr, Knaben is a built-in site, and Simkl lists can be imported (Simkl is new and has not been tried with a real account yet).
- Anime numbered by TheTVDB seasons (One Piece, Jujutsu Kaisen) is placed on the right episodes, and Mazepa is selectable again.
- The e-reader catalogue loads much faster on big libraries.
- Better on a desktop with wide fonts, and a few more fixes below.

### Added
- **Simkl lists**: import your own Simkl lists (Plan to watch, Watching, Completed, On hold, Dropped; movies, shows and anime). Connect your Simkl account with a short code at simkl.com/pin under Settings > Info, lists and subtitles > Import lists, then add a Simkl list. An idea from nexus4004 on GitHub, through the idea form.
- **Knaben** is a built-in torrent site now: add it from Settings > Indexers & Search > Torrent > Pick a site from the list. It's public, needs no login, and works with the VPN switch like the other sites. Asked for by SanketBaraiya on GitHub, #73.
- **Indexer priority is a number from 1 to 50** (like Prowlarr; lower is tried first, 25 by default) instead of Preferred, Normal and Last resort. Existing indexers keep their order (Preferred became 10, Normal 25, Last resort 40), the Prowlarr import carries its numbers over, and the settings file and the API still accept the three old words. Thanks to SanketBaraiya on GitHub, #80.

### Fixed
- A title with a `+` or a `%` in it (`C++ Primer`) is no longer changed when Sonarr or Radarr style tools look it up through Mediarium: the search term was decoded twice.
- Names with `&` are handled better: a folder named with an HTML-escaped `&amp;` still matches its title, a search for a title like `Law & Order` no longer misses releases because of the `&`, and the Library, Wanted and Bookshelf search boxes treat `&` and "and" as the same and ignore accents (reported by franciscojnneto on GitHub, #81; if folders with `&` still don't show up for you, send me one example).
- Anime files named by TheTVDB season (One Piece) were placed three episodes too late because TheTVDB starts the season earlier than the movie database does. Placement now checks the episode titles in the file names, and places a file by its title when the title matches exactly one episode. The import note lists the files that were left out (reported by SanketBaraiya on GitHub, #69).
- A site marked "Not supported yet" in the site list is checked again after an update, so one that an update made possible (like Mazepa) no longer stays grey until you press Update list (reported by Apostol6 on GitHub, #16).
- The e-reader catalogue (OPDS) and the Kobo sync no longer load and sort the whole book list for every request. Built pages are kept in memory and rebuilt only when a book is added, removed or changed; saving a reading place does not count. Pages also carry an ETag, so an app that sends If-None-Match gets a 304.
- On a phone, long button labels and hints in Settings (Russian, German, French, Polish) now wrap instead of pushing the page wider than the screen.

## [3.2.0] - 2026-10-18

In short: a feature release, built mostly from your reports and ideas.
- Click an actor, director or writer to see their page, and add their other work from there.
- Big downloads unpack much faster (a 75 GB movie took hours on an Unraid share), with progress shown in Activity.
- New options: a temporary download folder on a fast disk, a category per kind of download and seeding limits for qBittorrent and Transmission, prefer season packs, only watch episodes that haven't aired yet, and resume downloads after a restart.
- Anime named by TheTVDB seasons (One Piece, Jujutsu Kaisen) is placed on the right episodes, and YTS, The Pirate Bay, nekoBT and Mazepa work again.
- Safer: an unmounted library drive is never written into, settings save all or nothing, and `app reset-key` helps when the key file is lost.
- Better on a phone and in long languages, with about fifty more server messages translated.

### Added
- **Shows with the same name are kept apart** (Shameless US and UK, The Office, Top Gear, Doctor Who 1963 and 2005): Mediarium now remembers the country each show comes from. A release tagged `US`, `UK`, `AU` and so on (`Shameless.UK.S02E03`, `Shameless (US) S01E01`) only goes to a show from that country, and when two shows share a name, a release without a tag goes to the American one (or the one you added first), not to both. Lists, search results and the import review show "Shameless (UK)" when two shows have the same name, and a folder called `Shameless (UK)` is matched to the UK show when you import a library. The country is read on the next refresh of each show.
- **Sign out browsers that sit unused** (optional): Settings > Account & Access > Security has a new choice for administrators, 1 to 7 days. A browser not used for that long is signed out and the sign-in page says why. Off by default. API keys, calendar feeds and e-reader passwords are not affected.
- `app reset-key`: for when `secret.key` is lost. It lists every saved password and key that can't be read, asks you to type yes (or `--yes`), keeps a copy of the database and the old key, clears only those (the things they belong to are switched off or removed until you enter them again), makes a new `secret.key` when there is none that works, and prints what has to be entered again. It never prints a secret. The startup message for a missing `secret.key` now points to it.
- **Resume after a restart**: downloads that were running when Mediarium stopped (an update, a restart, a crash) now carry on by themselves, a few seconds apart, once the VPN is up. Anything you paused stays paused. The switch is under Settings > Downloading > Download rules and is on by default.
- **Prefer season packs** (an idea from nexus4004 on GitHub, through the idea form): an optional switch under Settings > Quality > Automation, and a choice on each show. Once a season has ended, Mediarium looks for the season pack and takes it only if its quality is the same or better than the episodes you have; until then episodes are grabbed one by one as before. Off by default.
- **Temporary download folder** (an idea from mirisbowring on GitHub, #76): an optional setting under Settings > Downloading > Download rules that keeps the half-finished download, repair and unpack work on another disk (a fast cache drive, for example), while the finished files still go to your library. Empty by default, so nothing changes. A download keeps the folder it started in if you change the setting later. If the folders are on different drives the file is copied across and checked.
- **Rescan files** on a show now also looks in the show's folder and adds video files you put there by hand to the right episodes (season and episode, the number from the first episode for anime, or the air date for daily shows). Nothing is moved, renamed or downloaded, and the message says how many it found. Files it can't match are listed by name instead of guessed. The button now shows on shows that have no files yet too.
- A new show added by an import whose files are named by air date (talk shows, news) now switches itself to the Daily numbering type. A show already in your library, or one whose type you set yourself, keeps its type.
- A show that is already in your library can now be switched to **Only episodes that haven't aired yet** (or all, or none) on its page, with a count of what stops being monitored first. Nothing is deleted. Thanks to Bayharbourbutcher1 on GitHub, #77.
- An outside download client (qBittorrent, Transmission) can now get a category of its own for movies, shows, music and books, next to the single category. An empty one uses the single category as before. Thanks to Bayharbourbutcher1 on GitHub, #79.
- The seeding limits (global, or the per-indexer seeding rules) are now sent to an external torrent client when a torrent is added, so qBittorrent seeds for the time or ratio you set instead of you setting it by hand. Transmission gets the ratio only (it has no total seeding time). What the client does at the limit (pause, stop, remove) is set in the client itself. Thanks to Bayharbourbutcher1 on GitHub, #79.
- **People pages** (asked for by franciscojnneto on GitHub, discussion #72): cast, directors, writers and show creators on a movie or show page are now links to a person page with their photo, biography and the movies and TV shows they worked on, which you can add to your library like any Discover title.

### Fixed
- Anime files that Sonarr names by TheTVDB season and episode (`One Piece - S22E41 - Title.mkv`, Jujutsu Kaisen's seasons 1 to 3) are now placed on the right episodes when you import an existing library, move from Sonarr or import by hand, even when the name has no absolute number; the import note says how many were placed this way. Reported by SanketBaraiya on GitHub, #69.
- YTS and The Pirate Bay (and other sites that save a suggested API address with the form) were refused again after 3.1.3 with "the site definition wants to connect to ...". The address a site suggests itself is no longer taken for a login, so they work again (reported by SanketBaraiya on GitHub, #73).
- A library folder on a network drive that isn't connected is no longer written into. Before it imports, moves or renames anything under a library folder, Mediarium checks the folder is there, and a folder that was known to be the real one (it keeps a small hidden `.mediarium-root` file) but has lost that file is treated as a disconnected drive: the import fails with a plain message, nothing lands on the machine's own disk, and the dashboard's Health list names the folder. A folder that never got the file keeps working as before.
- Saving settings is now all or nothing: every value is checked first and then stored together in one database transaction, keys and passwords included. A save that is refused or fails part way no longer leaves half the changes behind.
- Members no longer see where the server keeps the library: the folder choice in the Add dialog lists the folders by name (movies, kids) instead of by path, and a title's folder is shown the same way. Administrators still see the full paths.
- A saved Usenet password, VPN key, media server token or notification password that can't be read (a `secret.key` that doesn't belong to the database) no longer makes its whole list fail or quietly turn into an empty value. The one that can't be read is marked on its Settings page and named on Health, it isn't used, everything else keeps working, and saving something else never overwrites it with an empty value. The log names them at start (never their values).
- A blank OpenSubtitles password next to an unchanged user name keeps the saved one exactly as stored, even when it can't be read.
- Regular new-release checks (RSS) no longer use up an indexer's daily request limit before your searches: they take about a third of it, and the indexer card says how often it checks.
- Releases whose title contains a number that looks like a year (Blade Runner 2049, 1917, 2012, Wonder Woman 1984 with its release year) are read with the right title and year, and a year in an episode title (an Olympics special from 2012) no longer confuses the show's name or year.
- Searches read each release name once instead of many times, which saves work on big runs.
- Mazepa and other sites whose definition cleans titles with many filters are no longer refused as "not supported yet" (reported by Apostol6 on GitHub, #16).
- Many more messages from the server (cloud backups, directory and single sign-on, subtitles, add-ons, indexers, importing, moving files, restart and update notes) are now translated.
- On a phone, the Size limits table in Settings > Quality fits the screen, and the release name hint in Add a download by hand is no longer cut off.
- What's new now names the version you are running and lists the changes of 3.1.2 and 3.1.3.
- The calendar's month arrows, the theme button in the menu and the Browse more links are bigger to tap on a phone.
- On a phone, the episode list of a show no longer lets the whole page slide sideways.
- Long button labels (Russian, German, Polish, French) now wrap inside the settings cards instead of running off the screen or widening the page.
- The message about the one-time setup code on the sign-up page is now translated.
- The avatar button in the header is big enough to tap comfortably on a phone.
- Unpacking a big RAR download is much faster on network shares and on file systems that run in a separate program, such as Unraid user shares (a 75 GB movie took hours there; reported by mirisbowring on GitHub, #76). The Activity page now shows how much has been unpacked, and pausing or stopping a download also stops its unpacking.
- Indexers that answer with a normal RSS feed, like nekoBT, no longer fail with "XML syntax error ... unexpected end element </link>". The feed's link elements were read as HTML and broke the parse (reported by SanketBaraiya on GitHub, #73).
- A request whose body was cut off or refused before it was fully sent (for example an oversized program update) was only answered after the upload time limit ran out, and the connection stayed open. It is now answered at once and the connection is closed.

## [3.1.3] - 2026-10-17

In short: a big round of fixes from a full review and from testing Mediarium with real libraries.
- Titles with accents or in other alphabets (Pokémon, Amélie, Japanese, Russian, Greek) are now found, matched and imported correctly.
- Password-protected RAR releases now open with their password, and a release whose link gives a login page is no longer grabbed again and again.
- Big libraries are much faster: the dashboard, Wanted (now in pages) and the Library tabs load in a fraction of the time.
- Security: the setup code can't be skipped any more, sign-in limits hold however fast the guesses come, and a site entry can't be pointed at your home network.
- Indexers with a daily request limit are no longer used up by Mediarium's own checks, and a learned limit can't lock an indexer out for good.
- Keep the original file names if you like, locate a renamed file, change a show's folder, set your own book cover, see the folder of a title's files, and see and sign out your other devices.
- Clearer messages in every language, a calmer layout on wide and small screens, and many smaller fixes listed below.

### Added
- Account changes (new accounts, role changes, turning accounts off or on, password resets, deleting accounts) and API keys made or removed are written to the log and the Activity page for administrators.
- **Signed-in devices**: Settings > Account & Access > Security has a "Signed-in devices" list and a "Sign out all other devices" button.
- **Keep the original file names** (asked for by Jisevind on GitHub, #75): a new switch under Settings > Library > File names and importing. Files keep the name they came with, while folders are still named after the movie or show; a file with a random name is named by the preset instead. Custom naming also gets the tokens `{Original Filename}` and `{Original Title}`.

### Fixed
- An indexer that once reported a small daily limit (or a wrong one) could stay held back for good. A limit is now forgotten after a week, dropped when a search works past it, and nonsense numbers or waits longer than 48 hours are ignored.
- The connection check of an indexer is no longer hidden for hours after a real search failed, or by an out-of-date daily limit.
- Security: a site list entry that needs no login can no longer be pointed at your own network through a web name that secretly points to it; any filled-in text or password setting now counts as a sign-in for this.
- Change folder and Locate the folder no longer take files that belong to a movie or to another show, or links that lead out of your library. Change folder waits while the show is downloading and uses the bigger file when two files are the same episode.
- Only administrators are shown the folder of a title's files.
- Stopping Mediarium now keeps to one time limit for all steps, so the database closes before Docker's 10 seconds are over.
- When secret.key is missing, the start-up message now says how to start fresh, and more kinds of saved secrets (VPN connections, notification secrets, media server tokens) are recognised.
- Movies and shows with accents in their name (Pokémon, Amélie, Élite) and titles in other alphabets (Japanese, Russian, Greek) are now found and matched; before, they were never matched to their releases.
- A release no longer gets taken for a title with no letters it can compare, so a Russian or Japanese release can't be downloaded for a different film from the same year.
- A TV episode with a word like French, Dutch, Greek or Dual in its title is no longer refused as a foreign-language release.
- The scheduled search for shows starts with the shows searched longest ago, and the book and movie searches carry on where the last run stopped, so a long list no longer keeps the same titles at the front forever. The movie search takes 50 movies a run.
- Adding a show with "future episodes only" or "none", changing its profile, or blocklisting one of its releases no longer searches for old episodes you didn't monitor.
- Torrents the indexer says have no seeders are only picked when nothing else is available, and more seeders win between equal releases.
- "Quiet for a while" no longer skips the searches that were due; they run when the quiet time is over.
- Picking a release from the search bar no longer adds a different film or show when TMDB has no title that matches; you get "couldn't find a match" instead.
- When every indexer is paused or at its daily limit, titles no longer get a "no releases found" note.
- Prowlarr and Jackett behind a reverse proxy folder now get the longer wait for slow feeds.
- The default quality profile keeps its custom formats when no default is chosen.
- a torrent whose import failed (for example a folder that wasn't writable) kept seeding and then couldn't be retried; it now stops, so Retry works.
- removing a download that was waiting for a decision about a file that already exists left its movie stuck on "downloading" until the next restart.
- audiobooks that come in several folders with the same file names (CD1, CD2) lost files on import; every part is kept now.
- archives inside the folder of a torrent or debrid download weren't unpacked, and the release was blocklisted for having no video.
- torrents that were already running when a VPN was connected, or the kill switch was switched on, kept sending from your home address; they are now stopped within about a minute and can be retried through the VPN.
- picking a season pack when only one episode was missing imported the biggest file instead of the missing episode.
- a full or read-only disk, or PAR2 running out of time, no longer puts a good release on the blocklist; the same for an error reported by qBittorrent or Transmission, whose torrent now stays where it is.
- Real-Debrid and TorBox downloads fetched every file, samples and notes included, without checking that the disk had room.
- choosing to keep the existing file removed the torrent from your own torrent client; it stays now.
- one failed connection to the main Usenet server sent that connection to the backup server for the rest of the download.
- the progress file of a Usenet download could get ahead of the data on disk after a power cut.
- a release can no longer plant the files the app keeps its notes in (this could make Mediarium remove an unrelated torrent from your own client).
- A saved indexer key that can't be read (usually after copying only `app.db` to a new install) now only switches off that indexer, and Health names it, instead of silently stopping every automatic search and saying "No indexer is set up".
- At start, Mediarium now says plainly when `secret.key` does not belong to the database.
- Saving settings with one wrong value now saves nothing, instead of keeping the values that came before it.
- Before an update changes the database, a copy of it is saved next to it as `pre-migration-<number>-<date>-<time>.db` (the newest two are kept), so restoring an older backup never replaces the copy from the real update.
- An older version started on a database that a newer version already changed now warns about it in the log and on Health.
- Half-written backups and locked cloud copies left behind when the container was stopped are cleaned up at the next start.
- The temporary copy of the database made for a backup is no longer readable by other users on the machine.
- Recycle bin folders left by a removal that was cut short now show up in the list and are cleaned up after the usual days instead of using disk space for ever.
- Several people opening the dashboard right after a restart no longer start several library scans at once.
- Databases on storage that can't use the faster journal now sync fully, which protects them better against a power cut.
- The Docker start script now says when `/config` can't be written and rejects a `PUID` or `PGID` that isn't a number.
- The example compose files now keep Docker's log file for Mediarium to three files of 10 MB.
- Importing a library whose folders are named in Japanese, Chinese, Russian, Greek or another non-Latin script no longer lumps every title of one year into a single entry, so none of your films or episodes are dropped.
- Cleanup no longer removes a movie as "never watched" unless one of your Plex, Jellyfin or Emby servers actually lists it, and a server that answers with no libraries (for example Plex before its drive is mounted) is no longer taken as nobody having watched anything.
- The Statistics page loads quickly on a big library, and the statistics snapshot no longer reads every file again each time.
- A Plex watchlist of an account that was turned off (or is read-only) no longer adds titles.
- One person searching the music database in a burst can no longer hold up everyone else's music lookups.
- The Subtitles wanted page is much quicker on a big library.
- Episodes that TMDB removes or renumbers no longer stay behind as missing; episodes you already have are never removed.
- Other people's accounts see a file's name instead of its full folder path on movies, episodes and music.
- The calendar no longer lists every old movie release, and the Backdrops pictures are fetched for the nearest dates first.
- Subtitles from add-ons in Chinese, Japanese, Korean and Thai are converted to UTF-8 correctly instead of showing garbled text.
- A subtitle add-on can no longer make Mediarium read files from other machines on your home network.
- An add-on on the same address as Mediarium can no longer be shown inside a frame; it opens in a new tab.
- Music and book folders that are links to other folders are now scanned, and one unreadable music folder no longer stops the whole scan.
- Notifications go to all your targets at the same time, a service that says "slow down" gets the message again a moment later, and messages held back during quiet hours go out one by one.
- "Remove these now" in the cleanup rules removes exactly the titles shown in the preview.
- A bad TMDB key no longer produces one failed request and one log line for every show on each refresh.
- Looking up which movie or show owns a file is faster on big libraries.
- Book release matching and Kavita/Audiobookshelf lookups now work for titles in non-Latin scripts.
- sign-in limits could be passed by sending many guesses at once; now the five tries per address and 25 per account count however fast they arrive.
- on a new Docker install, anyone reaching the sign-up page through Docker's port forwarding could skip the setup code by sending a made-up address; the code is now always asked for on those visits (a visit from the same computer too). It is in the log: `docker logs mediarium`.
- if Mediarium could not read whether an account has two-step sign-in, a right password signed in without the code; it now refuses and asks to try again.
- turning an account off now also stops its Plex watchlist from adding titles and stops request messages going to it.
- people who are not administrators no longer see folder paths on the server in the Activity page and in a title's history, only file names.
- a flood of single sign-on or passkey sign-in starts can no longer lock real sign-ins out.
- typing a name like `code:1` as a user name can no longer lock another account's two-step or password check.
- Accounts that are not administrators no longer see the folder and tag controls on a title's page unless they may manage the library, and the "Download from" default now shows the right choice for them.
- Typing a tag that starts with an existing tag (for example "Kids movies" when "Kids" exists) no longer adds the shorter tag half way through.
- On phones and tablets the closed menu can no longer be reached with the Tab key or a screen reader, and the open menu closes with Escape and keeps the keyboard inside it.
- The Copy buttons for the two-step recovery codes and the share dialog now work when Mediarium is opened over plain http.
- The "site definitions" link in the indexer picker opens the community list instead of a not-found page.
- Years and port numbers no longer show a thousands separator (2,020 or 52,100).
- Playing music no longer slows down artist and album pages with many tracks.
- Tab, filter and view buttons now tell screen readers which one is chosen.
- The search box's arrow keys follow the order the results are shown in, and screen readers hear the highlighted result.
- A refresh of the file list no longer stops a video that is playing if the refresh fails once.
- The migration page keeps updating after one slow answer.
- Search for all missing albums on an artist asks first for long lists and carries on if one search fails.
- The Activity page no longer fetches the history and blocklist every 3 seconds while you are on another tab.
- Activity messages, download errors and blocklist reasons are translated in every case.
- Messages pop-ups stay while you point at them.
- Opening a shared Activity link to a tab you cannot see now shows the queue.
- The red line under a form's button ("A field above needs fixing before you can ...") is now a proper sentence in every language, instead of a broken one in Italian, Dutch, Russian, Ukrainian, Polish and Portuguese (Portugal).
- The dashboard's "Needs your attention" messages (missing TMDB key, no indexer, folder problems and so on) are shown in your language once translated.
- The "Edit profile" form under Settings > Quality is no longer right-aligned.
- The version badge in the sidebar no longer hides the last menu items on a short screen.
- "What's new" opens at the top on a phone, even after skipping several versions.
- The memory line in the dashboard's server card wraps instead of being cut off on a phone.
- Activity now says it cannot reach the server, with a Try again button, instead of showing zeros and "Nothing is downloading".
- The "slow to answer" message no longer shows twice at the same time.
- Several settings fields now have a name for screen readers.
- The music playlists page and the bookshelf no longer ask the server while music or books are switched off.
- Typing wrong passwords to confirm a change (turning off two-step sign-in, adding a passkey, linking single sign-on) no longer stops the administrator from signing in from the same address.
- Choosing keep or replace on a download that has already gone from the list now says so instead of showing a server error.
- A connection that starts sending a request and then goes silent is now closed after a minute instead of being held open; backup, cover and NZB uploads still get up to half an hour.
- with a proxy on a port from 40700 to 40799, connection problems were always reported as a wrong user name or password; the real reason is shown now.
- Connecting to a VPN server whose address is IPv6 from a Docker container without IPv6 now says so straight away and what to do about it, and a server name that has both IPv4 and IPv6 addresses uses IPv4 (and tries IPv6 if IPv4 doesn't answer) instead of hanging.
- The release list and other wide tables no longer squeeze short columns so that "Age" breaks into two lines or sizes like "12.1 GB" wrap. The release name takes the remaining room, and the table scrolls inside its own box only when the window is really too narrow (reported by SanketBaraiya on GitHub, #74).
- Folder names no longer overlap the free-space text in the Folders list of the Dashboard's server card (reported by SanketBaraiya on GitHub, #74).
- The Dashboard's Connected folders now lists only the media types that are switched on, with one line naming the ones that are off.
- Scrollbars now match the app's look, the sidebar menu scrolls above the version badge so it never covers an entry, and long page names in the top bar end in an ellipsis instead of running under the search box.
- Password-protected RAR downloads now open with the password from the NZB or the `{{password}}` after the release name. Before, every encrypted RAR was refused, even with the right password. A wrong password now says so instead of just "password protected".
- When an indexer answers a download link with a sign-in or maintenance page, Mediarium no longer grabs that release again on every automatic search. It leaves the release alone on that indexer for six hours, the Activity row says so, and you get the "failed" notification once instead of every time.
- With "If a file already exists" set to keep the existing file (or Skip in Activity), the download now ends as "Kept the file you already have." instead of Failed, and no "Download failed" notification is sent.
- Downloads waiting because the disk is nearly full now say so on their Activity row.
- The disk-full message during a download no longer starts with a technical article id.
- Testing a news server with a self-signed SSL certificate now explains the problem in plain words.
- "Blocklist & search again" keeps the reason the release was bad and adds that you blocklisted it, instead of replacing the reason.
- A download interrupted by a restart, and one you resume, now leave a line in the title's history.
- The harmless "database is closed" warning when Mediarium stops during a download is gone.
- Logs and errors files an indexer's sign-in or maintenance page as its own problem with matching advice, instead of "A download failed".
- The "file already exists" help and its link now point to Settings > Library > File names and importing, where the setting is.
- The API reference now lists the routes for adding movies, shows, books and artists, following authors and book series, and Retry.
- The API key box in the add-indexer form has its own label for screen readers.
- Big TV libraries: the Dashboard no longer takes seconds or fails with "Mediarium is busy right now", and its database queries stop when a request gives up.
- Big TV libraries: Wanted and Activity load the wanted list a page at a time, one line per show, instead of every missing episode at once (93 MB in one report). Scripts that call `GET /api/wanted` without paging get the same full list as before.
- Big TV libraries: the Library reads only the tab you have open, and the TV list answers quickly when you open it again.
- Look for missing episodes on a big TV import no longer blocks other saves for half a minute.
- A problem that happens while the database is busy is saved a few seconds later instead of being lost.
- Music import: a damaged or zero-filled audio file no longer stalls the scan for hours. Its tags are given up on after a few seconds, it's matched by its name, and the album says so. You can stop a scan, and it shows again when you come back to the page.
- Library import: Check match rows now start on the film with the folder's year (and the film's original title counts), and adult titles never come first.
- Library import: daily shows named by air date (`Show - 2024-01-15 - Guest.mkv`) are no longer skipped. Each file goes on the episode that aired that day, in the TV import and in Change folder.
- Books import: importing audiobooks no longer clears the ebook import's list, so Find it myself stays available for the ebooks that weren't found (and the other way round).
- Books import: `Author - 1984.epub` and titles with accents or apostrophes such as `L'Étranger` are found on Open Library, and Find it myself has separate title and author boxes and lists that author's books first.
- Translations: the import report's notes, the Change folder message, the area names and problem texts in Settings > Logs, and the dashboard's folder cards (folder names, counts, file sizes) now follow the chosen language.
- Library import: the TV report no longer counts shows that were already in your library as added.
- Library import: two folders of the same film in one import are reported as the same film with the copy that's in use, a second copy next to it is named, and a release by a group called OTHER is no longer dropped as an extra.
- Import banners no longer stack up after several imports: only the newest finished one of each kind shows.
- Locate the file and Look in a different folder read the new file's quality instead of keeping the old one's.
- The Monitored switch, the dashboard greeting and the Rescan message no longer contradict what's on screen for titles that aren't monitored or have things to fix.
- After an update, What's new now opens first and the question about anonymous usage numbers waits until it is closed, instead of both opening on top of each other.
- After restoring a backup from Settings, the sign-in page now says the backup was restored.
- Members and viewers no longer get "not allowed" errors in the browser console from the dashboard asking for settings and server numbers only administrators can see.
- A notification that can't be delivered is now logged as a warning that names the notification and its type.
- If secret.key is missing, the start-up message now names the folder Mediarium is actually using instead of always saying /config.

## [3.1.2] - 2026-10-16

### Added
- **Daily limits for indexers** (reported by anguyen1776 on GitHub, #61): Mediarium now learns an indexer's daily limit from its "Request limit reached" answer, stops automatic searches two requests before it, shows "12 of 25 requests today" on the indexer's card and uses the indexer again after midnight (UTC). A search you start yourself still asks the indexer and warns you. A new optional **Requests per day** setting on each indexer (also `requestsPerDay` in the settings file) is there for a limit you know.

### Fixed
- Free indexers with a daily request cap (such as Drunken Slug and Althub) are no longer used up by Mediarium's own connection checks: the check no longer runs a search, skips an indexer that has just answered a real search, and asks at most every 6 hours (reported by anguyen1776 on GitHub, #61).

## [3.1.1] - 2026-10-16

### Added
- **More subtitle languages** (asked for by nexus4004 on GitHub, through the website idea form): Croatian, Serbian, Bosnian, Slovenian, Slovak, Bulgarian, Ukrainian, Catalan, Indonesian, Thai, Vietnamese and Hindi. A Serbian subtitle is read correctly whether it is written in Latin or Cyrillic letters. You can also choose Croatian, Serbian, Bosnian, Slovenian or Bulgarian as an audio language, and releases tagged for them are recognised.
- **Rescan files on a movie that has no file** (asked for by nexus4004 on GitHub, through the website idea form): if you put the video in the movie's folder yourself, Rescan files finds it and adds it, and tells you which file it found or which folder it looked in.
- **Library in the left menu** (asked for by nexus4004 on GitHub, through the website idea form): Movies, TV shows, Music, Ebooks and Audiobooks are listed under Library, so you can open a tab directly. Only the kinds that are switched on are listed.
- **Change cover for books** (asked for by varnakube on GitHub, #68): a book with no cover, or the wrong one, can get a cover of your own from its page. Upload a picture, paste a link, or pick the cover of another edition when Open Library has one. **Remove my cover** brings the automatic one back.
- **Only take releases in these languages** (reported by mirisbowring on GitHub, #67): a new switch under Settings > Library > Quality > Audio language, off by default. With it on, releases with no language in the name, releases tagged English only, and MULTi or DUAL releases that don't name one of your languages are skipped, so someone who wants only German no longer gets an English release as a last choice.
- **Search under other titles** (asked for by mirisbowring on GitHub, #67): if you want audio in another language than English (German, Italian, French, Spanish and so on), Mediarium also searches your indexers under the title's other names from TMDB, such as "Der Herr der Ringe", and recognises a release named by one of them. The release list says which title it was found under. Nothing changes when English is the only language you want.
- **Folder for its files** (asked for by nexus4004 on GitHub, #71): a movie's and a show's page now show the full folder where its files are, or will go, with a Copy button, so you can find it to put files there by hand. Under Docker it is the path inside the container, and the hint says so.
- **Locate the file / Change folder** (reported by dxtrlws on GitHub, #71): if you renamed or moved a movie's file, **Locate the file** on the movie page lets you pick it from your library folders. If you renamed a show's folder, **Change folder** on the show page reads the episodes in the new folder and tells you how many it found and how many are still missing. Nothing is moved, renamed or deleted.

### Fixed
- When Mediarium was slow to answer, a bar kept appearing and disappearing at the top and pushed the page down. It is now a small notice in the bottom right corner that only shows after the slowness has lasted a few seconds, stays while it lasts, and goes away by itself. (Reported by nexus4004 on GitHub, through the website idea form.)
- **Anime numbered by TheTVDB seasons** (reported by SanketBaraiya on GitHub, #69): anime that Sonarr numbers by TheTVDB seasons (such as One Piece, `S23E10 - 1100`) is now imported from an existing library, from a Sonarr move and by hand. The file is placed by the episode number counted from the first episode in its name, and a file that can't be placed says why and what to do. Import the folder again to pick up files that were left out before.
- If the encryption key file (secret.key) is missing but the database already has saved passwords or keys, Mediarium now stops with a clear message telling you to put your old secret.key back, instead of writing a new key that cannot open anything. A saved TMDB, OpenSubtitles or Trakt key it cannot read no longer stops the app from starting.
- Book covers under "Other editions" now show up when Mediarium is served under a sub-path (URL_BASE).
- The calendar's backdrops and the other-language titles no longer get stuck behind titles that TMDB has removed or keeps failing on.
- Stopping or restarting Mediarium now stops downloads and the built-in torrent client cleanly and never waits longer than a few seconds on background jobs, so downloads that were running come back as interrupted rather than failed.
- If saving the first-run legal acknowledgement failed right after creating the admin account, setup now carries on instead of getting stuck on "An admin account already exists".
- After closing a confirmation or notice dialog, keyboard focus goes back to the button that opened it.
- Restore errors on the Backup page are now translated.
- An APP_PORT that is not a valid port is now reported in the log, and `app config` finds the port from APP_PORT_FILE. URL_BASE can no longer start with help, apps, opds or kobo.
- In the release list, the "Matched on the title" line wraps on narrow screens, and the age tooltip uses the app language. Screen readers announce error messages as alerts, and each other-edition cover button has its own label.
- Two manual book matches of the same file at the same moment no longer leave the book pointing at a file that is not there, and Rescan files on a movie only takes a folder whose year fits the movie.
- Fixed the YTS site failing its Test with a message about "movies-api.accel.li": public sites where you have entered no login, cookie or key can now search on another public address, while sites with a login or key still only talk to their own addresses (reported by SanketBaraiya on GitHub, #73).

## [3.1.0] - 2026-10-14

### Added
- **The settings file now holds your lists too** (asked for by jdamner on GitHub, #43): indexers, Usenet servers, media servers and quality profiles can be in the YAML file, each item matched by its name. A missing one is added, a different one is changed, and one that is not in the file is left alone. `config export` writes them, `config diff` and `config apply` use them. Passwords and keys stay `${NAME}` from the environment.
- **Speed schedule** (inspired by TryToTilt's fork on GitHub): Settings > Downloading > Download rules has a new box where you add lines of "on these days, from this hour to that hour, limit to this speed". The first line that fits the moment sets the limit, so downloads can be slow on weekday evenings and unlimited at night.
- **Weekly summary** (an idea from TryToTilt's fork on GitHub): once a week Mediarium can send one short message with what arrived, what failed and what is still missing, to the notification targets that have **Weekly summary** ticked. It is off until you pick a day under Settings > Notifications, and **Send one now** shows what it looks like.
- **"Start newer releases first"** (asked for by 12nick12 on GitHub, #49): a switch under Downloads at the same time. With it on, among the downloads Mediarium finds by itself, the newest movie or episode starts first. Downloads you add by hand, or move to the front, still go first.
- **Run the books that were not found again** (asked for by thegliffy on GitHub, #42): after a books import, a button on the import card looks again only at the books that were not found, without reading the folders again, for when Open Library or Audible did not answer the first time.
- **Password-protected ZIP downloads** (a follow-up to the password support for RAR and 7z, asked for by 12nick12 on GitHub, #44): a ZIP with a password in the NZB or after the release name (`{{password}}`) is now opened with the same password. Without the password, or with a wrong one, the download fails as "password protected" like before.
- **Page-turn animation in the ebook reader** (an idea from TryToTilt's fork on GitHub): under **Aa** you can choose how a page turn looks (slide, fade or none) and how fast it is. It is off by itself when your device is set to reduce motion.
- **Backdrops view in the calendar** (an idea from TryToTilt's fork on GitHub): next to Posters, each release can be a wide still with the title's logo over it. The pictures are fetched from TMDB in the background, a few at a time, and a title shows its poster until its picture is there.
- **Quiet for a while** (an idea from TryToTilt's fork on GitHub): three buttons under the automation numbers (1 hour, 4 hours, until morning) hold the heavy background work, the searches, refreshes, subtitle sweep and picture fetching, so a small server isn't busy while something plays. Downloads, imports and backups carry on.
- **Add-ons**: Settings > Connections > Add-ons keeps links to other programs you run next to Mediarium (a channel guide, a dashboard). They show in the players menu and open in a new tab or inside Mediarium. Mediarium doesn't run them or load their code; give one a read-only API key if it should read your library.
- **A better installed app and tablet layouts**: the app has shortcuts (long-press the icon for Activity, Calendar, Library and Discover), a proper icon for round and squircle masks, and a "Mediarium can't be reached" page (in your language) with a Try again button when the server is down, instead of the browser's own error. Tablets get a narrower menu in landscape, a wider menu drawer in portrait and bigger touch targets; foldables open flat keep clear of the hinge. See [Using it as an app](docs/INSTALL.md#using-it-as-an-app-on-a-phone-tablet-or-computer).
- **Comics**: `.cbz`, `.cbr` and `.cb7` files go in the ebooks folder like any book, are named from their `ComicInfo.xml` (series, number, writer, year), open in the reader page by page (one page or two, fit to the page or the width, left to right or right to left for manga, with the page-turn animation) and keep your place. See [Comics](docs/books.md#comics).
- **More screen languages**: Italian, Dutch, Polish, Russian and Ukrainian, next to Spanish, German, French and the two Portuguese. Polish, Russian and Ukrainian get their own plural forms (2 to 4 differs from 5 or more).
- **Messages from the server in your language**: error messages, the notes in the Activity list and the results of checks now appear in the screen language (about a thousand sentences, in all eleven languages), where before they were always English. A sentence Mediarium has no translation for is shown as it came.
- **Send indexer traffic through the VPN** (asked for and written by spamoom on GitHub, #63 and pull request #62): a new switch under the kill switch in Settings > Downloading > VPN and proxy. Searches, RSS, release downloads, IRC announces and debrid then go through the built-in VPN, and wait while it isn't connected instead of going without it. Indexers on your own network still connect directly. Off by default. See `docs/vpn.md`.
- **Separate default quality profile for TV** (asked for by anguyen1776 on GitHub, #60, and a Reddit user): under Settings > Library > Quality, **Make default for TV** gives shows a default of their own while movies keep theirs. Nothing changes until you set one. The library import and the migration lists also tag each title as Movie or TV, and each season on a show's page has a **Find missing** button that searches only that season's missing episodes.
- **Find it myself for books** (asked for by varnakube on GitHub, #64): each book a books import could not find now has a button to search Open Library by hand and pick the right one, with an optional **Rename the file to match**.
- **Replace with a smaller version** (asked about by mirisbowring on GitHub, discussion #65): if you moved a movie to a lower quality profile (4K to 1080p, say), press it on the movie's page, or use **Replace with smaller** in Library > Select. Mediarium finds a smaller release your profile accepts and only removes the big file once the new one is in your library.

### Fixed
- **Indexers saying "too many requests"** (reported by anguyen1776 on GitHub, #61): the automatic search for missing movies and episodes asked every indexer for every title one right after the other, hundreds of requests in a minute with a big library, which Newznab indexers answer with "too many requests" and a pause. Searches on one indexer are now spaced at least a second and a half apart (six seconds for an indexer that has already complained), and a search by hand still starts at once when the indexer hasn't been asked just before. A big library takes longer to go through, never gets the indexer paused.
- Opening Mediarium by the server's public IP address now always asks for the setup code before the first account is made, also when Docker or Podman hand the visit on from a private address.
- Deleting an account, switching off someone's two-step sign-in, and making an e-reader password, Kobo address or calendar feed now need you signed in on the web page; an API key can't do them.
- Wrong tries at your own password when adding a passkey, linking single sign-on or changing two-step sign-in now count per account as well as per address.
- With password sign-in turned off and directory sign-in on, the sign-in form no longer shows which user names have an account here.
- Single sign-on only links a first sign-in by email to an address an administrator set on the account, never one a person typed on their own profile. If you use this, save those addresses again under Edit.
- A new password set by an administrator now also revokes that person's API keys, e-reader password, Kobo address and calendar feed.
- Changing the Not interested list now needs the right to add that kind of title yourself.
- `reset-password` accepts the user name in any letter case and works with a piped-in password.
- Many identical requests sent at once by one person now make just one request, and can't get past the request limit.
- The torrent engine's own log lines are now cleaned of passkeys and other secrets like the rest of the log.
- Cloud backup settings no longer reuse the saved key, password or passphrase when you point them at another storage address or bucket; you type them again.
- An unlocked copy of a passphrase-protected backup left behind by a crash during a restore is now removed at start-up.
- The encryption key file is now written safely on first start, so a crash can't leave half a key.
- Picking a release no longer reads the whole download history while other grabs wait.
- Searching Activity for text with % or _ now finds exactly that text.
- One person can no longer use up the problem-report limit for everyone; administrators can always send theirs.
- Reset my ID no longer sends a second usage message on the same day.
- Push notifications no longer cut a letter in half, and very long titles are shortened.
- Indexers: a broken or hostile site definition can no longer crash Mediarium or tie up a search for minutes. Rows, templates, regular expressions and nested pages are now kept within limits, and a crash in one indexer's search only costs that indexer's results.
- Indexers: when searches for one indexer are already lined up for more than 10 minutes, a new search skips that indexer instead of waiting for hours, and cancelled searches no longer hold back the ones after them.
- Indexers: a site from the definition list only gets your login or key at the address you chose (or its own domain), not at other addresses the definition lists. Links and redirects from a site on the internet can't point Mediarium at your own machine or home network.
- Indexers: very large Newznab/Torznab replies are read item by item and stop at 5,000 releases. Dates far in the future and impossible sizes are ignored, and a site reply over 16 MB now shows an error instead of quietly giving fewer results.
- Torrents: a magnet link nobody shares now gives up after 10 minutes and the next release is tried, instead of holding a download place for good.
- Torrents: a full disk or a VPN change no longer gets a good release blocklisted as "no one is sharing it"; the download stops at once with the real reason.
- Usenet: an indexer's "request limit reached" answer, or a login or maintenance page, no longer blocklists the release you grabbed.
- Usenet: with a single Usenet server, one connection that drops no longer fails the whole download while the other connections work.
- Usenet: an article that arrives damaged is fetched from your next server instead of being saved as it is.
- Activity: pausing or stopping a download that had just finished no longer turns it into a paused or stopped one that downloads again.
- Activity: Blocklist & search again on a paused download, or one waiting for your decision, now frees the title and deletes the partial files.
- Activity: choosing to keep the existing file on a conflict leaves the movie as downloaded instead of missing (which made it download again and again).
- Library: a download never replaces a file that belongs to another movie or episode (such as a remake with the same title and year), and two files of one season pack can't overwrite each other.
- Media servers: downloads paused while someone was watching now carry on if the media server goes away or is removed.
- Other apps: searches sent by Radarr/Sonarr/Lidarr-style apps run one after another, so a long list no longer holds up your own searches; one command may name at most 200 titles.
- Downloads: with "start newer releases first", season packs, albums and books take their turn, and a resumed download goes back to the front of the line.
- Downloads: files brought home from Real-Debrid or TorBox keep to the speed limit; a brief hiccup talking to a download client or debrid service no longer fails the download.
- Downloads: the speed schedule applies within a minute of the hour, and safe mode still starts a download you started yourself when the download hours begin.
- Books: automatic retries after bad releases have the same daily limit as movies and shows.
- Activity: Retry on a failed download that keeps its files no longer loses them if Mediarium restarts while the retry waits in line.
- After you changed the folder of a movie or show, deleting, removing, renaming or rescanning the files it already had now works on the folder they are in, instead of being refused or proposing a move to the new folder.
- Renaming files to match the naming setting no longer leaves the library pointing at the old name when a subtitle or other side file can't be renamed: what was renamed is put back.
- Rescan files no longer marks a file missing when the disk gives an error or when two files with the same name and different extensions are there.
- With the proxy in Settings switched on, links from indexers can no longer reach the cloud metadata address through the proxy; pages FlareSolverr opens are checked the same way.
- A saved token or password is no longer kept when a notification, indexer or media server address changes from https to http, when an ntfy server is emptied (it then falls back to ntfy.sh), or when an email server's encryption is switched off.
- More ways of writing a local or metadata address inside an IPv6 address (local-use NAT64, Teredo) are now refused.
- Debrid downloads stop as soon as the service sends more than the file's size.
- An add-on address with spaces, quotes or semicolons is refused.
- Settings file: a Usenet server (or indexer or media server) added from the file is now switched on unless the file says `enabled: false`.
- Settings file: quality profiles name their fallback profiles and custom formats, so a file works on another install.
- Settings file: a typo under an indexer's `settings:` is now reported, and values Mediarium can't change on an existing indexer no longer show as a change on every run.
- Pressing Send one now for the weekly summary no longer cancels that week's scheduled summary.
- Security: a .7z download can no longer hide a link or an oversized file after the first 64 KB of its file list, or behind a file name with a line break in it. Such archives are refused before anything is unpacked.
- Unpacking a download again no longer damages a file that was already imported into the library as a hard link.
- Comics: .cbr and .cb7 comics now open in the reader and get their cover. Mediarium goes by what the file really is, so a .cbr that is really a ZIP works too.
- Comics: unpacked comics now take at most 2 GB of cache in total (the ones opened longest ago go first), and pages load with less memory.
- File names: a title with no name now gets a `tmdb-<id>` folder and file instead of an empty folder and a hidden file, and names no longer start with a dot (which hid them).
- File names: switching the naming style to Custom now checks the custom format you saved earlier, and an episode format must include {Season} and {Episode}.
- Imports: two imports to the same place at the same time no longer delete each other's half-copied file, and a broken link where the file should go is now handled by the "if a file already exists" setting.
- Importing a books folder laid out the usual comic way (one folder per series run, one file per issue) now adds every issue, with the series and issue number read from the file name. Before, only one issue per folder was added.
- An odd year in a comic's ComicInfo.xml (like "2021-05") no longer throws away the rest of its details.
- Lining up a subtitle with another one no longer runs for minutes on very long or dense subtitle files. It stops with a message instead, and stops when you leave the page.
- Covers are resized with less memory, so very large cover pictures can't use up the server's memory.
- A library scan now follows symlinked folders, and a library folder that is itself a symlink.
- Moving over from Radarr, Sonarr, Medusa or SickChill no longer links a whole library folder's files to one title when the other app reports a library folder as a title's folder. That title is skipped with a reason.
- Moving over from other apps checks indexers and Usenet servers the same way the settings pages do, skips one SickChill show that can't be read instead of failing the whole import, and refuses a redirect that switches between http and https.
- A TMDB show that lists the same season twice no longer gets its episodes twice.
- TV releases named "Show S01 E01" or "Show.S1.E1" are now read as one episode instead of a whole season, so they no longer satisfy a season search or fail the size check as a "pack".
- Packs of several seasons ("S01-S03", "S01-03") are no longer grabbed as if they were season 1 only.
- Release names like "S01E01.E02", "1x01-1x03" and year-numbered seasons ("S2024E01") are now read correctly.
- The release group is now read correctly when a posting tool added "-postbot", "-Obfuscated", "-xpost" and the like, or a site tag such as "[rarbg]" after it, so preferred and blocked group rules work on these releases.
- A release name that starts with its season ("Season.2.Show.1080p") now gets its show title.
- Book, comic and music covers now show when Mediarium runs under a URL base (a sub-path behind a reverse proxy).
- The single sign-on button on the sign-in page works under a URL base.
- Opening Mediarium no longer removes the service workers of other apps on the same domain, such as Jellyfin under its own path.
- Reopening a comic and leaving without turning a page no longer resets your place to page 1.
- Translations: Russian and Ukrainian no longer use the "this one" sentence for 21, 31, 101 and so on, French no longer uses it for 0, and more counts use the right plural form (in English too: "Search for 1 title now?").
- A very long error from the server can no longer freeze the page for readers using a language other than English.
- When your session ends (it expired, or you were signed out elsewhere), Mediarium shows the sign-in page and takes you back to the same page after you sign in.
- In the book reader, the arrow keys on the place slider and Space on a button no longer turn the page as well.
- The audiobook player keeps your place when you leave it with the Back link.
- A settings switch no longer flips back after a save when you click it right after coming back to the tab.
- A push notification without a link opens Mediarium, not the root of the domain, under a URL base. The error page's link does the same.
- The "can't be reached" page is now in Italian, Dutch, Polish, Russian and Ukrainian too, and follows the language you chose in Mediarium.
- Report on GitHub no longer puts the support report in the link. It is copied for you to paste instead.
- Connecting Plex (or Jellyfin Quick Connect) stops waiting when the code runs out and shows the success message only once.
- Signing out clears the music queue kept in the browser.

## [3.0.5] - 2026-10-13

### Fixed
- **A 7z archive with a password was refused even with the right password** (found while testing 12nick12's report on GitHub, #44, with a real archive): the check that runs before unpacking stopped at "password protected" for any 7z whose files are encrypted, before the password was ever tried. It now tries the password you gave (from the NZB or `{{password}}` after the release name), and an archive that also hides its file names fails as "password protected" when there is no password, as it should.

## [3.0.4] - 2026-10-13

### Added
- **Pause downloads while someone is watching** (asked for by yannicschuller on GitHub, #57): on the media servers page, **While someone is watching** pauses running and waiting downloads when someone is watching on Plex, Jellyfin or Emby, and lets them carry on a minute after the last person stops. It only resumes what it paused itself. Off by default.
- **Rescan files** (reported by blind0wl on GitHub, #59), on a show's and a movie's page: looks at the files on your disk again, follows a renamed file, and makes a title wanted again when its file was deleted by hand. It never believes an empty or missing library folder.
- **Remove several downloads at once** in Activity (#59): tick downloads (also failed and stopped ones), **Pick paused** picks all the paused ones, and **Remove** takes them off the list.
- **Delete one file, an episode's file or a season's files, and keep the title** (asked for by blind0wl on GitHub, #59): **Delete file** on a movie and on an episode, and **Delete files** on a season. The files go to the recycle bin and the movie or episodes are wanted again, so a new release can take their place. A season pack you pick yourself for a season you already have is no longer refused with "no episodes to fill": it goes through the import settings, and the message that explains a skipped import now says how to replace the files.
- **Activity shows what each download is** (suggested by yannicschuller on GitHub, #56): under a download's name there are small tags for the picture size, the source, the video codec and the audio language, read from the release name.
- **Tdarr and similar apps can tell Mediarium a file changed** (asked about by neoblitz on Reddit): the Radarr and Sonarr "rescan" and "refresh" requests are no longer ignored. Mediarium looks at the title's files again, follows a file that only changed its extension, and asks your media servers to scan the folder. See `docs/other-apps.md`.

### Fixed
- **Giving a quality profile to many titles at once no longer queues a download for every one** (reported by blind0wl on GitHub, #59): every title whose file was below the new profile was searched for at the same moment, and the limit of 10 an hour didn't apply. Now the first 10 are searched for right away and the scheduled search does the rest.
- **A better version found by "Look for better versions" now replaces the old file** (reported from inside the app): with the default setting for "If a file already exists" the better file was downloaded and then refused with "files for this release already exist in your library, so nothing was imported". A title that may be upgraded now takes a better file in place of the old one; a file that is not better, or a title set to leave its file alone, is still skipped.
- **A fix to IPTorrents (or Toloka) now reaches installs that already have the site list** (reported by xrandallx1 on GitHub, #28): the definitions that ship with Mediarium were only added to the saved site list when it was made, so an install that had saved it before kept the old copy of IPTorrents even after updating. The saved list is now fetched once again when the shipped definitions have changed.
- **The Updates card no longer says an old installed update is "waiting for the next restart"** when the Docker image is newer: Mediarium ignores such an update at start-up, and the card now says so.

## [3.0.3] - 2026-10-12

### Added
- **Keep your settings in a YAML file** (asked for by jdamner on GitHub, #43): `app config export` writes your settings as YAML, `app config diff FILE` shows what a file would change and `app config apply FILE` makes it so, through the same checks as the Settings pages. It covers the settings that are one set of values (general, library, downloading, the torrent client, the debrid service, the proxy and the update options); passwords and keys are written as `${NAME}` and read from the environment. Lists such as indexers and quality profiles are not in it yet. Nothing is read at start-up. See `docs/config-file.md`.
- **Transmission as a download client** (asked for by acortespr06 on GitHub, #53): Settings > Downloading > Torrents > Use your own torrent client now lists Transmission (version 3 or newer). Mediarium sends torrents with a label, follows them, pauses, resumes and re-checks them and removes them after the import, like it does with qBittorrent. Tested against a copy of Transmission's RPC, not yet against a real Transmission.
- **Ideas for the movie and show pages** (suggested by MrBanditt on GitHub, #54): a show's page says whether it is **Ended**, **Continuing** or **Upcoming**, and an ended show has a red **Ended** ribbon in the Library; every episode shows the size of its file and each season the total; the release list has an **Age** column you can sort; the release list scrolls into view when a search answers; the **TMDB** link (and IMDb and the site) stay on a title's page after it is in your library; and the Library sorts titles without a leading "The", "A" or "An".

### Fixed
- **IPTorrents: a signed-in member is recognised** (reported by xrandallx1 on GitHub, #28): the site sends a signed-in member from the front page on to the torrents page, and its "Log out" tooltip is not always inside a link, so the sign-in check found nothing. It now also accepts the tooltip and the torrents table.

## [3.0.2] - 2026-10-11

### Fixed
- **The explanations in "Move from other apps" are in your language** (reported by DFlexy on GitHub, #17): lines such as "Mediarium's site list has no ..., so it stays on Prowlarr", "already in your library" or "switched off in Prowlarr" were always English. The common ones are now shown in Spanish, German, French and both Portuguese; any line the list doesn't know stays as the server wrote it.
- **Two artists with the same name no longer get mixed up when you scan your music folder** (reported by barnetfan on Reddit): when the music database has two artists called the same (two bands named Blue Ruin), the one that has the albums found in your folder is now chosen, instead of whichever the search lists first. An artist already in your library counts too.
- **An album you don't monitor no longer says its tracks are "missing"**: they say "not monitored" instead, and "missing" is kept for albums you want.

## [3.0.1] - 2026-10-11

### Added
- **Send a download to the front, and pick several downloads at once** (asked for by 12nick12 on GitHub, #49 and #51): in Activity, a waiting download has **To the front**, and the small box on each download's picture lets you pick several and **Pause**, **Resume**, **Stop** or send them to the front together. A download that can't be changed is named and the rest still go through.

### Fixed
- **IPTorrents sign-in now works with the site's real pages** (reported by xrandallx1 on GitHub, #28): the site's sign-out link is an icon with a "Log out" tooltip, not a plain /lout.php link, so a good cookie was refused. Mediarium now recognises the link by its words as well as its address.
- **A rejected sign-in cookie now says what the site showed instead** (IPTorrents, reported by xrandallx1 on GitHub, #28): a browser check, its own sign-in page, or another page, so you can tell what to fix.
- **Slow Prowlarr and Jackett feeds no longer time out** (reported by DFlexy on GitHub, #18): a feed that Prowlarr or Jackett serves for a site they read page by page can take 20 to 40 seconds to answer. Mediarium gave up after 15, so the Test button and searches failed even though the feed worked in Prowlarr. Those feeds now get up to 60 seconds; indexers' own APIs keep the short wait.

## [3.0.0] - 2026-10-11

### Requested features
- **More than one folder per kind of media**, as in Radarr and Sonarr (asked for by u/joshpennington on Reddit): add more movie and TV folders under Settings > Library > Folders and file names (another drive, or kids, documentaries, concerts). The Add dialog and each title's page choose which folder a title is kept in; imports, renaming, the recycle bin, disk checks and the Radarr/Sonarr compatible root folder list all know about them.
- **A Download clients tab in Activity** (asked for by blind0wl on GitHub, #38): one place to see and control every downloader. The built-in Usenet downloader and the built-in torrent client come first as two cards you can show side by side or one at a time, each with its state, what it is doing and every download with the same buttons as the queue (pause, resume, stop, retry, remove), plus Pause all and Resume all for that downloader alone. Under them come the clients you connected: what is in qBittorrent, RDT-Client or Decypharr and on Real-Debrid or TorBox, with state, speed, peers, time left, ratio and how long a torrent has sat idle, and buttons to pause, resume, check, remove (with or without files) or give up on one and search again. Torrents the built-in client runs show their peers and seeds under Details in the queue.
- **Choose when to give up on a stalled torrent** (GitHub #39, blind0wl): Settings > Downloading > Usenet and torrents > Speed and space, from 1 hour to 72 hours or never. Until now it was a fixed 2 hours (built-in client) or 6 hours (download client and debrid).
- **Album pages look like music**: the cover sits on a record that turns slowly and slides out from the sleeve, each track has a small play button that searches YouTube for that song (and a **YouTube** button for the album). The page now shows the album at once and fills in the tracks a moment later, with a loading state (the Mediarium mark) while it waits; opening an album takes about half the requests it did.
- **Book pages**: the Open Library link sits beside the Add buttons instead of on its own line, subjects such as "series:Harry_Potter" read "Series: Harry Potter", and the note at the bottom no longer leaves one word on its own line. The page looks up the book and its author details at the same time.
- **Sharper trailer behind a title page**: the video is laid out as a full 1080p screen and scaled to fit, so YouTube sends its best picture, and the highest quality is asked for.
- **A page for every album on Discover**, also the ones you don't have: cover, artist, year, genres, the full tracklist and an **Add to library** button. Until now an album card only opened once the album was downloaded. The covers of a Discover page are also fetched in the background as the list is built, so they appear faster and fewer are left broken, and an album without cover art is remembered for an hour instead of being asked for again on every visit.
- **Trailer settings in one place**: under Settings > Info, lists and subtitles > Movie info and lists > Trailers, an administrator chooses whether the trailer plays behind title pages and whether it starts with sound. The two buttons on the title page are now small icons (film strip, speaker) that only change it for that browser, and the speaker choice is remembered.
- **Subtitle add-ons** (Settings > Info, lists and subtitles > Subtitles): paste the address of a subtitle add-on (the Stremio kind) and Mediarium searches that site too, for automatic downloads and when you pick a subtitle by hand. That brings in subs.ro, and any other site that has an add-on, such as Hebrew and Arabic ones. Subtitles saved in an older Windows code page (Romanian, Polish, Greek, Hebrew and so on) are converted to UTF-8 so players don't show garbage, and WebVTT is converted to SRT. The address can hold your own key for the site, so it is stored encrypted and only the host is shown (asked for by [@userkbmsr-png](https://github.com/userkbmsr-png) on GitHub, #27, and u/SarSha on Reddit)
- **Titles, descriptions, genres and posters in your language** (Settings > Info, lists and subtitles > Movie info and lists, and in setup): about thirty languages, separate from the screen language, on Discover, search and title pages. Files and folders always keep the English title, so nothing is renamed or searched differently (asked for by [@Apostol6](https://github.com/Apostol6) on GitHub, #26)
- **Download clients**: torrent releases can go to a torrent client you already run: qBittorrent, or a program that works like it, such as RDT-Client or Decypharr. The client downloads and keeps seeding in its own folder, and Mediarium imports the finished files from there without moving or deleting them. Set it under Settings > Downloading > Download client, with a **Test** button, a category, a path mapping for clients in another container, and an optional **Remove from the client after import**. Decypharr's symlinks are added to the library as symlinks once you set the folder they may point into. Choosing a download client turns the debrid service off and the other way round, so torrents go to one place only (asked for by [@PauloJf](https://github.com/PauloJf) on GitHub, #22)
- **Real-Debrid and TorBox**: torrent releases can go to a debrid service, which downloads them on its own servers; Mediarium then downloads the finished files over https and imports them as usual. No torrent traffic leaves your home, nothing is seeded, and the built-in torrent client can stay off. Nothing is mounted, so no special container permissions. Set it under Settings > Downloading > Debrid service (asked for by u/paulojf and u/evilpig on Reddit)
- **Silo** as a media server (Settings > Connections > Media servers): new downloads are scanned straight away, title pages get **Watch in Silo** buttons, and **Refresh now** scans every library. It uses Silo's own API at the address you open it at, with an administrator's API key (asked for by [@xrandallx1](https://github.com/xrandallx1) on GitHub, #19)
- **Add your own indexer definition file** (Settings > Indexers & Search > Pick a site from the list > Add a definition file), for a site the community list doesn't have, such as an indexer you run yourself that ships a `.yml` file for Prowlarr. The file is checked before it's kept, survives list updates, can point at any address on your own network, and takes the place of a community definition with the same id (asked for by [@DFlexy](https://github.com/DFlexy) on GitHub, #18)
- Mediarium in **Brazilian Portuguese**, next to Spanish, German and French (asked for by [@DFlexy](https://github.com/DFlexy) on GitHub, #17)
- Mediarium in **European Portuguese** (Português de Portugal), as its own language next to the Brazilian one: ficheiro, transferir, palavra-passe, Definições and so on. A browser set to Portuguese from Portugal picks it by itself (asked for by [@FACM-PF](https://github.com/FACM-PF) on GitHub, #17)
- Moving a title to a quality profile its file falls short of (a 1080p movie put on the 4K profile) now looks for a release in that quality straight away, even when the profile has better versions switched off or the title was set to leave what it has alone. A file better than the new profile is never swapped for a worse one (idea from u/Wiwer on Reddit)
- **Toloka.to** built in: the Ukrainian tracker shows in the site list under Settings > Indexers & Search, ready for your Toloka login. Its Ukrainian titles and season markers are turned into normal release names so episodes match. (asked for by [@Apostol6](https://github.com/Apostol6) on GitHub, #16)
- Keep a movie or show in two qualities, such as a 4K copy next to the 1080p one. Choose a folder for second copies in Settings > Library > Folders and file names, then press Add a second copy on the title's page. The copy follows its own quality profile, is downloaded and upgraded on its own, and goes in its own folder, ready to add to your media server as a separate library. (idea from u/Embyverse on Reddit)
- Custom formats, as in Radarr and Sonarr. A format spots something in a release name (HDR, a codec, a streaming service, a release group) and each quality profile gives it a score: the higher total wins between releases of the same quality, a minimum score keeps poor releases out, and an upgrade-until score swaps a file for a better-scoring release. Import the TRaSH Guides formats and ready-made profiles straight from Settings > Library > Quality, or paste the JSON from Radarr or Sonarr. Their patterns work unchanged. Test any release name to see what it matches and what it scores. Interactive search shows each release's score. (idea from u/Embyverse on Reddit)
- **Never download season packs**, per quality profile: episodes are fetched one by one even when a whole season is out. (idea from u/12_nick_12 on Reddit)
- A SOCKS5 or HTTP proxy for torrents, indexers and/or Usenet (Settings > Downloading > VPN protection > Proxy), for people who already run one, such as a VPN container's SOCKS5 port. Torrents follow the same rules as through the VPN, and a proxy for torrents counts for the kill switch. **Test** checks it before you save. (idea from u/this_for_loona on Reddit)
- Apps made for Radarr, Sonarr and Lidarr can connect to Mediarium as if it were those apps: Overseerr and Jellyseerr for requests, Homepage and Homarr dashboards, and phone apps such as nzb360, LunaSea and Ruddarr. Add Mediarium in them with the address `/radarr`, `/sonarr` or `/lidarr` and an administrator's API key (Settings > Connections > Other apps). (idea from u/12_nick_12 on Reddit)
- **Webhook** as a media server, for servers and tools without their own support. After each download it gets a JSON message with the folders that changed, path-mapped and batched like the scans of Plex, Jellyfin and Emby. An optional token is sent as a Bearer header. (idea from u/12_nick_12 on Reddit)
- **Skip bad releases**, on in every quality profile without any setup: whole Blu-ray discs, 3D, upscaled copies, burned-in subtitles and groups known for poor re-encodes are left out, and a fixed release (PROPER, REPACK) wins over the broken one. Custom formats are now an advanced option, hidden until you switch on **Show advanced options** (on already if you have custom formats). (idea from u/FilesFromTheVoid on Reddit)
- Two switches under Settings > Library > Quality > Automation: **Stop monitoring a movie once it's downloaded**, and **Stop monitoring a show once it has ended and every episode is in**. Both are off unless you switch them on. (idea from u/Wolfspider_79 on Reddit)

### Added
- **Wait for a better protocol** (delay profiles): automatic searches can hold back the protocol you like less (Usenet or torrent) for a number of minutes, like Radarr and Sonarr. Held releases show on Wanted and on the title page. Settings > Library > Languages and automation. Off by default.
- **An indexer that keeps failing is paused** with a growing wait, up to 6 hours, and says why and until when on the indexer list and in Health, with a Try again now button.
- **Size limits per quality** in MB per minute (Settings > Library > Quality), with reset to defaults. Releases outside them are skipped and marked in the release list. Off by default.
- **Indexer statistics** on the Statistics page: searches, failures, how often each worked, releases found and grabs.
- **Usenet retention**: tell Mediarium how many days your provider keeps posts; older posts are skipped by automatic searches and marked in the release list.
- **Releases with programs or scripts** (.exe, .scr, .bat and so on) are rejected before download and again after unpacking, put on the blocklist, and another release is searched for. On by default, with a switch under Settings > Downloading.
- **Skip duplicate downloads** (optional): a release that was already downloaded, or is already in the queue, is not downloaded again.
- **Add a download by hand** from Activity: an NZB or torrent file, an address or a magnet link, for a movie or episode you pick.
- **IRC announce**: Mediarium can listen to a tracker's IRC announce channel and download a wanted release the moment it is announced. Settings > Indexers & Search, off until you add a connection and switch it on. Four built-in announcement styles, a template editor and a test box.
- **More notification channels**: Matrix, Home Assistant and Apprise.
- **Run under a sub-path** of your domain (`URL_BASE=/mediarium`), and read any container variable from a file (`NAME_FILE=/run/secrets/x`) for Docker secrets.
- **Prometheus metrics** now cover wanted counts, library sizes, queue, disk space, health and indexer status. They are also at `/metrics` and accept a bearer API key.
- **Import lists**: Trakt, TMDB, MDBList, IMDb and Letterboxd (exported file) and the Plex watchlist add movies and shows by themselves on a schedule, with a quality profile, folder, tags and a minimum rating or year (Settings > Info, lists and subtitles > Import lists).
- **Request portal**: people are told by email and on their devices when a request is approved, declined or ready to watch; per-person request limits; 4K requests; and "Report a problem" on a movie or show, answered under Activity > Reports.
- **Music**: playlists (private or shared), a queue panel, gapless playback with an optional crossfade, synced lyrics (from a .lrc file, the file's tags or LRCLIB), ReplayGain, and sending your plays to your own ListenBrainz account.
- **Read on an e-reader**: an OPDS catalogue (KOReader, Moon+ Reader, Librera, Marvin, Foliate) with its own e-reader password, and Kobo sync with KEPUB conversion and reading position kept in step with Mediarium Books (asked for by PauloJf on GitHub, #34; not yet tested on a real Kobo).
- **Built-in torrent client controls**: choose which files to download (samples and notes are left out by default), download in order, speed limits per torrent and an upload limit of its own, categories with their own folders, seeding rules per indexer, and a UPnP/NAT-PMP switch that shows the result. Optionally only the wanted season of a season pack.
- **File permissions**: set the mode of the files and folders Mediarium creates, and the container honours `UMASK`.
- **Move many titles to another library folder** at once, either only for new files or with the files already there (copied and checked first when it is another drive).
- **Movie collections**: a movie's page shows its collection with "Add the whole collection" and an option to add new films that join it; the Library can be filtered by collection.
- **NFO and artwork files** (poster, background, logo, season posters) for Kodi, Jellyfin and Emby, written after imports and for the library you already have. Off by default.
- **Subtitles by kind**: per language choose normal or SDH, normal only, SDH only, forced only, or any of these with a forced track alongside. Files are named `.sdh` and `.forced` so Plex, Jellyfin and Emby understand them.
- **Anime and scene numbering**: TheXEM scene numbers, anime named by part of a season and the show's other names are read, with AniList, AniDB and MyAnimeList links and a Refresh mapping button on the show page. An "Add anime groups" button adds starter release-group terms to a quality profile.
- **Single sign-on** with an OpenID Connect provider (Authelia, Authentik, Keycloak, Pocket ID, Google), **directory sign-in** (LDAP and Active Directory), and **passkeys**. All are off until you turn them on; local sign-in stays available, and `MEDIARIUM_DISABLE_SSO=1` is the way back in.
- **A user guide inside Mediarium** (`/help`, also in the profile menu): the first steps, how searching and downloading work, and one page per area, in every language Mediarium speaks. About 100 settings now have a small (i) with a short explanation, and many have a "Read the guide" link to the right page.
- **VPN provider presets**: pick Mullvad, Proton VPN, AirVPN, IVPN, NordVPN, Surfshark, PureVPN, Private Internet Access, TorGuard and others from a list under Settings > Downloading > VPN protection, and the address fields are filled in for you. Cloudflare WARP has its own card.
- **Turn each subtitle source on or off**: OpenSubtitles, SubDL, your subtitle add-ons and, for Hebrew, **Wizdom** each have a switch under Settings > Info, lists and subtitles > Subtitles.
- **TorBox: prefer cached releases** (Settings > Downloading > Download clients): torrents TorBox already has are tried first, so they finish in seconds.
- **Check Usenet articles before downloading** (optional, Settings > Downloading > Usenet): Mediarium asks the provider whether a sample of an NZB's parts still exist, and gives up at once on a release that could not be repaired.
- **IPTorrents** built in to the site list under Settings > Indexers & Search (asked for by xrandallx1).
- **App language** is the first thing on the new General page under Settings, and also in the profile menu.
- **A Viewer role** that can look and play but never change anything, **read-only API keys**, and accounts that can be turned off without deleting them.
- **Release and subtitle lists sort and filter**: click a column name to sort (size, seeders, quality, score, indexer, release, language; rating and fit for subtitles), narrow the releases by indexer, quality or words, and press **Close** to put a results card away instead of reloading the page (asked for by [@PauloJf](https://github.com/PauloJf) on GitHub, #35)
- **Trailers open in a pop-up** on the page instead of a new YouTube tab (Ctrl-click still opens YouTube). Nothing is asked of YouTube until you press a trailer (asked for by [@PauloJf](https://github.com/PauloJf) on GitHub, #35)
- **Subtitles in the in-app video player**: SRT and VTT files saved next to a video are offered in the player's subtitle menu (asked for by [@PauloJf](https://github.com/PauloJf) on GitHub, #35)
- **More on each download** on the Activity page: speed and time left while it downloads, and a **Details** box with the indexer, release, size, when it was added and finished, where it goes and what happened to it (asked for by [@PauloJf](https://github.com/PauloJf) on GitHub, #35)
- **Find the right number** of connections for a Usenet provider (Settings > Downloading): it tries connections one by one, tells you how many your provider really allows, and sets it for you with one click. If the provider keeps saying "too many connections", the dashboard now says so and points to the test, instead of the downloads just slowing down (looked into after u/Wiwer's reports on Reddit)
- **Trailer behind the page** on movie and show pages: the button next to the trailer links plays the first trailer, muted, as a moving backdrop, with a **Sound on** button. On out of the box, so a title page starts its trailer by itself (the video comes from YouTube, so YouTube sees the visit): an administrator can switch it off for everyone under Settings > Info, lists and subtitles > Movie info and lists, and each browser can switch it off or on with the button on the page. It stays off with reduced motion or data saving, plays once at full strength across the whole width of the page (with a dark wash from the left so the text stays readable), with the still image fading out while it plays and back in as the trailer nears its end, shows only once the video is really playing, asks a player that is ready but hasn't started to play again, tries the next trailer when one can't be embedded, and says in a short note why when none will play (asked for by the owner)
- **Several audio languages, and the title's original language** (Settings > Library > Quality > Audio languages): list the languages you'd watch in, best first, and add **Original language of the title** to get a Japanese anime in Japanese and a French film in French while everything else stays in your language. A release with two or more audio tracks counts when one of them is on your list
- **The music player can pop out into a window of its own**, like the audiobook player, with the cover, controls and queue; it carries on from where it was, and **Back to the app** gives it back to the bar
- **Play and Shuffle for a whole artist** on the artist page, and a **Play** button on the artists in the music Library
- **Music player** built in: a **Play** button on every downloaded album and a play button on each track on the artist page start the music in a bar at the bottom of the app. It keeps playing while you move around, and has previous, next, a seek bar, shuffle, repeat (queue or one track), volume that is remembered, and works with the media keys and the lock screen. A track the browser can't play (ALAC outside Safari, for example) is skipped with a short note
- **Your Plex watchlist**: connect your Plex account under Your profile, and what you add to your watchlist in any Plex app is added to Mediarium and searched for within 20 minutes (or sent as a request, for accounts that have to ask). What was already on the list shows on Discover with Add buttons. Each account connects its own.
- **Third-party licences** in one place: `THIRD_PARTY_NOTICES.md` lists every library, font and tool Mediarium ships with and their licence texts. It's in the Docker images (`/usr/share/doc/mediarium/`), the download archives, and linked from the About page.
- **Report a problem or share an idea** from inside Mediarium: the bug button at the bottom of the sidebar (also in the profile menu and Settings > System) opens a window for a title, a description, a screenshot and, for administrators, the support report. **Send privately** sends it to the developer through mediarium.app, where nobody else sees it; **Open on GitHub** opens a new issue with everything filled in. Screenshots are shrunk and saved again as plain JPEGs before they leave the browser, and private reports are limited to a few an hour.
- A thank-you list on the About and credits page, and in the documentation, of the people whose ideas and bug reports shaped Mediarium.
- Links to the website, the documentation and GitHub in the profile menu, a GitHub button, and **Share Mediarium**: ready-made posts for Reddit, X, Bluesky, Facebook, WhatsApp, Instagram and forums, with pictures to download. After two weeks, a small card asks once in a while for a star, an idea or a share; **Don't ask again** stops it.
- Mediarium in Spanish, German and French. Pick a language under Profile > Language, on the sign-in page or at the start of setup; until then it follows your browser. Dates and numbers follow the language too. Messages from the server itself stay in English for now.
- Statistics over time: charts of your library's size, the number of movies and shows, and the downloads each week, over 3 months, a year or everything (Statistics > Over time). A small snapshot is kept each day, so the charts reach back further than the download history.
- Push notifications to your phone or computer straight from the browser, with no app or account: Settings > Connections > Notifications > **Push to this device**. Messages are encrypted for each device before they leave your server. Needs Mediarium opened over https; on an iPhone or iPad, add it to the Home Screen first.
- Two-step sign-in: a six-digit code from an authenticator app after the password, with recovery codes for a lost phone. Off until each person switches it on in their profile; suggested once Mediarium can be reached from outside your home.
- An empty movie or TV library shows a row of popular titles you can add straight away.
- Library: a slider to make posters bigger or smaller, and two more ways to sort: by release date and by size on disk.
- After an update, a short "What's new" note shows the highlights of the new version, once in each browser.
- Specials can be downloaded. Tick a special on the show's page and it's looked for like any episode, by its S00E number and by its title, since many specials are posted under their own name. Search finds one straight away. They go in the show's Season 00 folder, where media servers expect them.
- Subtitles inside the video: subtitle tracks in MKV and MP4 files count as there, so a language the video already has isn't downloaded again. Forced tracks don't count. Can be switched off.
- SubDL as a second place to find subtitles (needs a free key). Searches ask both sites and the best fit wins, and automatic downloads carry on with SubDL when the OpenSubtitles daily limit is used up.
- Cloud backups: a copy of each nightly backup in S3-style storage (Backblaze B2, Wasabi, Cloudflare R2, Amazon S3, MinIO) or a WebDAV folder (Nextcloud, NAS), locked with your passphrase before it leaves the server. Settings and database only, never media. Restore a copy by choosing it under Restore with the passphrase.

### Changed
- **Help opens in a window**: the small "?" buttons and "Learn more" links show the user guide in a window over the page, so what you were doing stays where it is. The info and help buttons are teal and sit in the middle of the line.
- **Usenet and Torrents each have their own on/off switch** on their pages (at least one stays on). The Cloudflare card sits under the indexers. The Accounts group is now called **Account & Access**. The sidebar has a slim scroll rail, and the drifting shapes in the background are a little fainter.
- **Password-protected downloads**: RAR and 7z releases with a password now unpack. The password is read from the NZB or from `{{password}}` at the end of the release name, as NZBGet does (asked for by 12nick12, #44).
- **Audiobooks that are on Audible but not on Open Library** now import: the books import asks Audnexus before giving up and adds the book with its narrator, length and series (a contribution by thegliffy, #41 and #42).
- **Discover is already there when you scroll**: every list on the page loads by itself within a few seconds of opening it (movies and shows first, music and books a little later because those services ask for patience), and the posters are fetched quietly in the background, so the cards are ready before you reach them. Posters are sent at the size a card needs (342 pixels wide, 500 on a sharp screen), and your browser keeps a Discover list for five minutes, so going back to the page costs nothing.
- **Books with accents in their names** (Le Père Goriot, Honoré de Balzac) now match releases written without them, and the other way round, so they no longer wait in Wanted for ever (a contribution by thegliffy, #40).
- **Shows and films with an apostrophe in their name are found**: Hell's Kitchen, Marvel's Agents of S.H.I.E.L.D. and the like. Indexers often answered "Hell's Kitchen" with nothing, because release names are written without the apostrophe, so the search now leaves it out. A release that adds a country tag after the name ("Hells.Kitchen.US.S24E01") also counts as that show (reported by Hoopes80).
- **A Posters view in the calendar**: big posters fill each day, with the name in a frosted bubble, and a day with several releases opens as a window of posters. Month and Agenda are still there (inspired by TryToTilt's fork).
- **Anonymous usage numbers, only if you say Yes**: the first time an administrator opens Mediarium (a new install or an update) it asks whether to share one small anonymous message a day, so the project knows how many installs are in use and which devices and setups are popular. Nothing is chosen for you and nothing is sent before Yes. The message is a random ID, the version, how it runs and rough bands for size and hardware, and yes/no for features, and you can see it exactly in the window and under Settings > General, switch it off, make a new ID, or set `MEDIARIUM_DISABLE_STATS=1`. The totals are public at mediarium.app/stats, and the code that makes the message and the code that receives it are open. Prefer not to share from the app? There is an anonymous form on mediarium.app/survey. See [usage-stats.md](docs/usage-stats.md).
- **Settings sidebar**: the Settings group stays open and shows every page, and opening a page opens only that group's pages. **General** is the first page (language, light or dark, time zone, address, updates, legal notice).
- **System logs and the blocklist** load a page at a time with Previous and Next, and the log filters sit on one row.
- **About and credits**: the six steps sit on one row, and the thank-you list is grouped by kind of help in cards.
- **Settings, reorganised**: the long pages are split so each has one job and a name that says it. **Library** now has Folders and file names, Quality, and **Languages and automation** (audio languages and the automatic searching, moved out of Quality). **Accounts** has **Your profile** (everyone) and **All accounts** (administrators: the list, adding people, sign-in through a proxy). **System** has **Server and updates** (was Server and backup), **Backup and restore**, Statistics, Logs and errors, Move from other apps, and About and credits. **VPN protection** is now **VPN and proxy**. Every settings page has a one-line description under its name, the header shows the group in smaller type before the page (and the page name alone on a phone), and the old addresses still work. The profile menu says **Your profile** for everyone, and **Show demo data** is for administrators only (it only changes what this browser shows).
- **Faster loading**: the web interface is sent compressed (about a quarter of the size on the first load or after an update), the rarely used pages (all of Settings, the setup wizard, Statistics, imports) load when you first open them instead of with the first page, and the big lists (queue, dashboard, activity, calendar, books, artists and Discover lists) answer "not changed" when nothing has. The Library reads its lists at the same time instead of one after the other and only redraws when something changed, Discover polls less, and a title that isn't in your library no longer re-reads its details every five seconds. The dashboard and the health check look at your folders at most every 30 seconds.
- The media cards on the dashboard have a crisp outline of the same width all the way round, and the bite out of the top corner is the shape of the kind's own icon (ticket, television, record, book, headphones)
- Pages about one title (movie, show, artist, book) no longer show the drifting shapes through the glass; they keep the plain dark ground
- **One menu for everything that plays**: the play button in the header now lists the Ebook reader, the Audiobook player, the Music player (with what is playing) and your media servers, instead of the book button and the media server menu being separate. The book button is gone from the header
- **Statistics** has its own place under Settings > System (members can open it too), not only the link on the dashboard
- **Search shows the newest first**: results in the search box, Discover and the Search page are ordered by year with the newest on top (a 2026 film above the 2022 one with the same name); titles that start with what you typed come before the rest. Books are ordered the same way, and artists with the same name and score are listed newest first
- The media server menu (the play button in the sidebar) shows each server's logo instead of a stretched letter
- A release named `HDRip` counts as an HDTV quality instead of a WEB-DL, so a profile that wants WEB-DL leaves it out
- In the release list of a film that isn't out digitally or on disc yet, every release carries the note that it may be a recording from a cinema even when its name says WEB-DL
- Posters that are waiting for a release keep their normal picture, with a thin still dashed outline. Before, the poster was dimmed and the outline marched, which made dark posters hard to read. On a movie ticket the outline steps aside while the ticket tilts on hover. "Admit one" on the ticket is darker, so it can be read.
- On a show's poster the speaker lines and knobs are lighter, so they show in the dark theme.
- The search box in the top bar uses the free space, up to about 780 pixels wide, and is taller.
- Discover's toolbar fits on one row: "From year", "To year" and "Hide owned" are shorter, and the Trakt button shows just its mark on screens under 1700 pixels.
- On a movie or show page the tags sit at the end of the row with the quality profile, instead of on a row of their own.
- **A new calendar.** It reads like a cinema programme: the month in big type, round arrows and Today to move between months, and a switch between **Month** and **Agenda**. In the month grid every release is a small poster in its kind's frame and colour, today is lit up, and past days are dimmed. The agenda lists the days with something on, each with a ticket stub for the date and cards with the poster, episode code and status. Phones always get the agenda. Status works as on the posters: solid when you have it, a bright line while it downloads, a dashed outline while it's wanted, with a glow when it's late. The legend now shows each kind's symbol and the three states.
- **A new look.** New fonts (Wix Madefor Display for headings, Host Grotesk for text, Reddit Mono for numbers and codes), a deeper night-blue background, and one colour per kind of media that follows it everywhere: movies amber, TV cyan, music pink, books lilac, audiobooks orange. Every poster has the shape of what it is: a movie is a cinema ticket with a tear line, a show is a TV set with a glass screen, speaker grille and knobs, an album has its record peeking out of the sleeve, a book has a ribbon bookmark and page edges, and an audiobook wears headphones. Something you want but don't have yet gets a moving dashed outline in its colour, and a download shows a bright line along the bottom of its poster. Title pages show the film's or show's own backdrop on the right, slowly drifting, with a much bigger title, a ticket stub under movie posters (or a TV set around a show's poster) that tilts towards the pointer and catches the light, and the main button in the title's colour. The sidebar is a floating panel where the open section lights up in its colour, the buttons at the bottom each have their own colour, and the header shows the page name in large type next to a glass search field. The dashboard greeting is a cinema marquee with chasing bulbs, the media counts use each kind's shape as their icon, wanted rows are dashed in their colour instead of having a bar down the side, and a book's own page shows it as a real book with page edges and a ribbon. Activity opens with a row of counts (downloading, in line, problems, waiting, downloaded), each download shows its percentage large next to a progress line in its colour, and titles still waiting for a release are tiles with the moving dashed outline. Every settings page now uses the same panels with the section name inside, the quality profiles table gives each column room, Media types shows each kind's own shape, and About lists what Mediarium does as numbered steps.
- The sidebar has no section labels, no status line under the logo and no collapse button; the version is a small bubble with the logo at the bottom. A group of settings pages opens only when you press it and closes when you press anywhere else. The books player, reporting a problem, GitHub and the support heart sit in the top bar, in colour, next to the light/dark switch and your profile (point at one to see what it does), with a play button that opens a menu of your media servers. On a phone the top bar has the page name, a search icon and your profile, the buttons and the light/dark switch are in the menu, and the filters in Library and Discover fold behind a Filters button.
- Mediarium is dark unless you pick light. The button in the top bar switches between dark and light; it no longer follows your device's setting.
- The README says how the name and logo may be used: forks are welcome, and a changed version that's shared should go by another name.
- Dashboard: Recently added is split into two cards side by side. **Just added to your library** shows what arrived, the latest download first, with when it came in. **Added, still to come** shows what's still waiting, the latest added first. On a phone they sit one under the other. The separate Recently downloaded card is gone, since the first card now covers it.
- Dashboard: **Connected folders** is a wide card with every kind of media (movies, TV, music, ebooks, audiobooks) and Downloads; kinds that are switched off are shown dimmed as Off.
- Discover: the filters fit on one row on more screens. The Ebooks & Audiobooks tab is now called Books, and Trakt list import is the list button at the end of the row.

### Fixed
- The built-in torrent client no longer follows a tracker, web seed or magnet address that points at your home network or this computer (a hostile torrent could use it to poke at things there), and reads at most 1 MB from a tracker. If you run a tracker or web seed at home, turn on **Let torrents use trackers on my own network** under Torrent client options.
- A crafted torrent file, or magnet metadata from a hostile peer, can no longer crash Mediarium.
- A huge page number in an OPDS address no longer crashes the catalogue.
- Only the Kobo's own headers are sent on to the Kobo store, and ebooks that unpack to gigabytes are not converted for a Kobo.
- The calendar feed and Kobo addresses are kept out of the log, and OPDS and Kobo addresses work under `URL_BASE`.
- A turned-off account loses its e-reader and calendar access as well, a read-only API key can no longer read other credentials, linking single sign-on to an account asks for the password, and a push address has to be a public one.
- Single sign-on works under `URL_BASE`; a domain limit needs a verified email; an LDAP administrator group filter has to name the person.
- IRC announces follow the size limits and the delay profile; the follow-up search for a held release waits for room under the hourly download limit; held releases are forgotten when a title is removed, grabbed or downloaded; and a title's search note counts size limits, the delay profile and scene or anime numbering.
- Titles added by an import list are searched for like any automatic search, and a new list adds 10 titles at a time.
- A music playlist page is no longer restyled by the logs page, and viewers are no longer shown buttons that always fail.
- A download can no longer be skipped as a duplicate of an identical one that started at the same moment, and a paused download keeps its title from being moved.
- The migrate page and the subtitle kind settings no longer overflow on a phone.
- Importing from Prowlarr no longer leaves indexers behind. A site Mediarium's list has no definition for (or can't run yet), one of Prowlarr's own built-in indexers, or a Newznab indexer with an unusual API path is now added as Prowlarr's own Torznab or Newznab feed for it, with Prowlarr's API key, instead of being skipped with "add it by hand" (reported by DFlexy on GitHub, #18).
- Searches and NZB downloads from Usenet indexers now say they come from Mediarium instead of using Go's default name, which some indexers' Cloudflare rules turn away with a 403 page (reported by Hoopes80 on GitHub, #37 with NZBFinder). A 403 that comes back as a web page is now reported as "An indexer is turning Mediarium away" instead of "refused the key".
- On Activity, the titles waiting for a release now have their poster and year, and a show is one tile ("6 episodes waiting") instead of one per missing episode. The search note on a tile no longer runs on for lines: it is cut short and reads in full when you point at it.
- Picking a music genre on Discover no longer ends in "MusicBrainz is slow to answer": the genre details are fetched four at a time, the listening statistics get 18 seconds, and when they are slow, down or know no genres for the list, the music database's own genre tags fill the page. A **Try again** button sits next to any error there.
- Popular artists on Discover now have a picture (the cover of the release of theirs people listen to most), and a missing cover is a small record instead of a music note.
- Opening an artist from the library (or an album from Discover or Activity) no longer scrolls the page down to the albums; the album opens in place and the page starts at the top.
- The version at the bottom of the sidebar stays pinned there, below the menu, even when a Settings group is open. The green dot beside the page name in the header no longer has its glow cut into a box.
- On a phone a page could be dragged sideways (seen on Downloading in iOS Safari), pages sometimes did not start at the top after moving between them, and a few inputs on Settings > Migrate were wider than the screen. Sideways panning is switched off on phones, the jump to the top is repeated once the finger's momentum and the loading page have settled, and the browser's own scroll restoring no longer fights the app's.
- **Start the trailer with its sound on** did nothing on a page opened straight from a link or a refresh, because browsers refuse sound until you tap something. The trailer now plays muted, the small speaker button says it is waiting, and the first tap or key press anywhere on the page turns the sound on. After you open a title from inside Mediarium it still starts with sound at once.
- On the book player's shelf, the active tab (All, Reading, Listening) had an empty space in front of its name.
- Security: two-step sign-in could be guessed at without limit by signing in again with the password after every few wrong codes. Wrong codes are now counted per account too, and the count is no longer wiped by the password step. Changing a password from a stolen session is slowed down the same way.
- Security: the saved proxy password could be sent to a different proxy address by an API key that left the password out. It now only goes with the address it was saved for.
- Security: a definition file added by an API key could replace the definition an indexer runs on and redirect its saved login. Adding or removing definition files now needs a signed-in administrator, and a file with the id of a definition in use is refused.
- A Plex watchlist could add movies or shows to an account that has no permission for that kind. Music playback now follows the Play permission like books and video.
- Posters and covers that fail to load no longer show the browser's broken-image icon, and a poster that fails once is tried again when its address changes.
- Back now puts a long list at the spot you left it, instead of the top, and typing in a search box or picking a filter no longer jumps the page to the top. The Queue and Wanted tabs, the Music and Books library filters, Discover pages (Browse all) and music Browse all pages are kept in the address too.
- Opening another book from a rail on a book page showed the last book's details until the new one loaded. Series search answers that arrive late no longer land under the wrong episode, only one release can be grabbed at a time, the Add dialog can't be closed while it is adding, and the Discover rows and pages have a Try again button when a page failed.
- Security: cloud backups (S3 and WebDAV) now go through the same guard as indexers, so an address pointing at a cloud metadata service is refused.
- The Music and Books library toolbars fold their filters behind a Filters button on a phone and sit in the same panel as Movies and TV, so their buttons no longer wrap onto lines of their own. The Calendar's kind, "not downloaded" tick and month are kept for Back too.
- Several buttons could be pressed twice (Search now on Wanted while another search runs, Refresh episodes, Clear finished and the blocklist buttons, asking for a book twice), and a slow answer could land after you had switched tabs on Wanted or typed on in the Queue history search or the book search. The Wanted > Upgrades tab no longer shows a search box above an empty list, the file player and viewer keep the keyboard inside them, and deleting a search down to one letter clears it from the address.
- On a phone, the Subtitles list under Wanted no longer squeezes its language badges into the thumbnail column.
- Back from a title, an album or a book now returns to the Discover tab and filters you were on, and to the Library tab, status chip, search and filters you had, instead of starting again on All or Movies. They live in the address now, so a link keeps them too.
- The **Downloading** chip in the Library moved its blue line even when nothing was downloading. It now moves only while something is.
- Posters waiting for a release (dashed outline) no longer have a darker ticket and different text colours than the rest. The dashed outline alone marks them.
- The **Select** and **Trakt list** buttons on Discover are icons and sit in the filter row instead of on a line of their own.
- A title page's poster no longer touches the left edge of the page.
- Book pages have a background now: the cover, blurred, behind the title.
- Subtitle results that came from a subtitle add-on were labelled "OpenSubtitles" in the results list; they now say Add-on, and show no rating they don't have
- Custom formats with a language condition set to **Original** (as in Radarr and Sonarr, and several TRaSH formats) never matched. They now use the language the film or show was made in, from TMDB (suggested by a question from u/DerGlordon on Reddit)
- Book covers load from a copy kept on your server. Open Library answers every cover with a redirect and takes one to two seconds each time, so a page of books filled in slowly. Each cover is fetched once, kept in the config folder (`book-covers`) and sent with a month-long browser cache, and Library and Discover ask for the next covers in the background.
- An artist with one album added showed "Partial 1/48", counting every release the artist has. It now counts what you asked for ("Partial 1/3", or Downloaded when all of it is in), and the hint says albums, not episodes.
- On an artist page the open album's track list is titled "Tracks on <album>", and a line "More by <artist>" marks where the artist's other albums start.
- **Skip bad releases** also leaves out upscales that only write "Ai" after the resolution (like `2160p.Ai.DTS-HD`), not just those that say "upscale" (seen in a report from u/Wiwer on Reddit).
- The Statistics page has its own name in the browser tab instead of just "Mediarium".
- Accessibility: every page has a proper main heading for screen readers again (they were hidden along with the visible title), headings no longer skip levels, links inside sentences are underlined, status labels on posters are readable in the light theme, empty table columns are named, the backup file picker has a label, and the calendar no longer confuses screen readers. Checked on every page in both themes with an automated checker, and by keyboard.
- Daily shows with two episodes on the same day: a release dated that day went to the first episode, whichever it really was. The guest or title after the date, or "Part 2", now picks the right one, and a release that can't be told apart is left for you to choose.

## [2.1.10] - 2026-10-08

### Changed
- A new film is no longer searched for automatically while it is only in cinemas. Nearly everything posted then is a recording made in the cinema, and some are named like a normal WEB-DL, so no quality profile can tell them apart. Mediarium waits for the digital or disc release date TMDB lists, or 90 days after the cinema date when TMDB has none. It looks at films from the last five months only, a film whose profile takes CAM/TeleSync (the Cinema recordings preset) is not held, and **Search now** and choosing a release by hand still work. The title's history says what it is waiting for (asked for by u/Dry_Register_5812 on Reddit).

### Fixed
- When a finished download has no video file in it, the error now says what the folder holds: how many files, how big, and the biggest names. A support report then shows whether archives were left unpacked or the files had odd names (looked into after reports from u/Wiwer on Reddit).
- A release posted with random file names and a PAR2 file that has no `.par2` ending is handled: the PAR2 file is recognised by what is in it, so the real file names come back and repair runs (looked into after reports from u/Wiwer on Reddit).
- Cinema recordings whose names end in Rip or use a dash (`HDCAMRip`, `HQCAMRip`, `HDTSRip`, `HDTCRip`, `TSRip`, `PreDVDRip`, `Tele-Sync`) were taken for a normal 1080p WEB-DL, so a profile set to WEB-DL only still downloaded them. They are now recognised as CAM/TeleSync like the others (reported by u/Dry_Register_5812 on Reddit).
- A WireGuard config whose server is a host name (Surfshark and several other providers write it that way, like `us-slc.prod.surfshark.com:51820`) failed with "The VPN server address isn't right". The name is now looked up each time the connection starts, the way `wg-quick` does, and the name stays in the settings so a provider that changes the address keeps working. A name that can't be found says so (reported by goneturbo on GitHub, #33).
- Importing from Sonarr, Radarr and the others through an address behind Cloudflare, like a Cloudflare Tunnel, ended with a bare "530". It now says that the address is behind Cloudflare, which can't reach the app, and suggests the app's address on your own network (reported by Hoopes80 on GitHub, #32).
- A torrent whose magnet link lists a UDP tracker crashed Mediarium while the VPN was on. UDP trackers can't go through the tunnel, so they are skipped now and the torrent carries on with its web (HTTP) trackers and peers (reported by u/Big_Dragonfruit9719 on Reddit).

## [2.1.9] - 2026-10-07

### Fixed
- Adding a media server by pasting the address from your browser (`https://host/web/#/home` for Jellyfin, `.../web/index.html#!/home` for Emby and Plex) failed. The part that only opens the server's web app is now dropped, so it becomes `https://host`; an address with a folder before it, like `https://host/jellyfin/web/#/home`, becomes `https://host/jellyfin` (suggested by msholly on GitHub, #29).

## [2.1.8] - 2026-10-07

### Fixed
- Torrent sites added through Prowlarr or Jackett as a **Usenet** indexer (an easy mix-up, since both kinds of feed look the same) failed with "couldn't read the NZB file". Results now say for themselves that they are torrents, from what the feed sends, so they download as torrents whichever tab the indexer was added on. If a torrent file or magnet link still reaches the Usenet downloader, the error now says to add that indexer again on the Torrent tab, and the release is no longer blocklisted for it (reported by Apostol6 on GitHub, #25).

## [2.1.7] - 2026-10-07

### Added
- **Import existing** can show just one kind of row in the review table: Unmatched, Check match, Matched or Already in library, with a count on each (asked for by PauloJf on GitHub, #24).

### Fixed
- Scanning a folder again after importing it showed titles you had matched by hand as unmatched, and never recognised shows as already imported. A scan now recognises files already in the library by their location and lists them as **Already in library** under the title they belong to (reported by PauloJf on GitHub, #24).
- The check for folders Mediarium can't write to inside a library folder no longer looks inside the filesystem root or system folders, and remembers fewer results at once.
- In the setup wizard, a site setting with a checkbox (1337x's "Disable sorting", for example) stretched the checkbox across the form and squeezed its label into a column one letter wide (reported by PauloJf on GitHub, #23).

## [2.1.6] - 2026-10-07

### Added
- Paste your WireGuard `.conf` file (or choose it) under **Settings > Downloading > VPN protection** and every field is filled in for you, including the preshared key, DNS servers and allowed IPs. Windscribe is in the provider list (asked for by PauloJf on GitHub, #21).

### Fixed
- The VPN form had no field for a WireGuard preshared key, so configs that use one (Windscribe's, some self-hosted servers) never connected. It's there now, and stored encrypted like the private key (reported by PauloJf on GitHub, #21).

## [2.1.5] - 2026-10-07

### Added
- File names understand Radarr's and Sonarr's tokens, so a format copied from either works as it is, for example `{Movie CleanTitle} ({Release Year}) - {Custom Formats}{ - Edition Tags}`. That includes text inside the braces that only shows when there's a value (`{ - Edition Tags}`, `{[Quality Full]}`), dotted names (`{Movie.CleanTitle}`), Plex's `{edition-{Edition Tags}}`, quality, media info and ids (asked for by u/Wiwer on Reddit).
- A file name builder under **Custom** naming: start from a ready-made format (including *Detailed, like Radarr and Sonarr* and *Plex with editions*) or paste your own, click tokens to add them, and see a preview of both a movie and an episode as you type. Episodes now have their own custom format.
- The preview says what's wrong with a format (an unknown token, a missing brace, no season or episode) while you type.

### Fixed
- Usenet releases posted with only PAR2 recovery volumes (`.vol01.par2` and so on) and no main `.par2` failed with "no PAR2 files to repair it" and were blocklisted, though they could be repaired. Mediarium now repairs from one of the volumes (reported by TryToTilt on GitHub, #20).

## [2.1.4] - 2026-10-07

### Fixed
- Obfuscated Usenet releases (random file names) failed PAR2 repair and were blocklisted, even when nothing was wrong with them. Mediarium now gives the files their real names back from the PAR2 data before repairing, and hands par2 every file in the download (reported by u/Wiwer on Reddit).
- A failed repair now says in one line why ("it needs 12 more recovery blocks than the release has") instead of pages of par2 progress output.
- A download is no longer started when Mediarium can't write to the folder the file will go in; the reason names the folder. Before, the file was downloaded in full and then failed to import (reported by u/Wiwer on Reddit).
- Setup, Settings and the dashboard warn about folders inside Movies and TV that Mediarium can't write to, such as ones another app created under a different user, with an example path.
- Obfuscated releases with many PAR2 files are verified once, not once per file.

## [2.1.3] - 2026-10-06

### Fixed
- A Torznab or Newznab address pasted with `/api` on the end, as Prowlarr and Jackett show it (for example `http://192.168.1.10:9696/1/api`), didn't work: Mediarium added its own `/api` and got Prowlarr's web page back. Both forms work now, and so does an address pasted with `?t=...&apikey=...` after it.

## [2.1.2] - 2026-10-06

### Fixed
- Sites from the definition list (UTOPIA, for example) that write their dates differently from what their definition expects failed every search with "could not read the results … dateparse". Such a date is now read as any common date format, as Prowlarr does.
- Adding Prowlarr's main address (or any web page) as a Torznab indexer gave a puzzling "parse newznab response … `<html>`" error. It now says the address gave back a web page, and how to copy an indexer's feed address from Prowlarr.

## [2.1.1] - 2026-10-06

### Fixed
- Outside your download hours, Activity said "Started downloading" for a grab that was in fact waiting for the hours to come round.
- Scripts after imports: a script stopped at its time limit now takes everything it started with it, and anything it leaves running in the background is stopped when it ends. **Try it** answers straight away when a run after an import is still going instead of waiting behind it.
- Subtitle timing: "Put the original back" could bring back an older, different subtitle after a new one was downloaded; and checking for the original left a file open.
- Books that aren't out yet no longer use up the automatic searches meant for missing books, a book announced for a later year is no longer searched for straight away, and a followed series keeps its books' release dates up to date when one is postponed.
- Dates such as "out on" and "unaired" use your own time zone, not UTC, so they no longer flip a day early or late in the evening.
- Audiobooks: chapters of very long books (over about 60 hours) are read again, and a damaged M4B can no longer keep the server busy.
- A Kindle book is no longer converted twice when the library folder is reached through a link.
- Kindle books: a damaged or hostile MOBI/AZW3 file could make the converter use up all memory and stop Mediarium; sizes are now capped. Books with many internal links (footnotes, big omnibus editions) convert many times faster.
- Daily shows were almost never found: the year in an air date ("Show.2024.03.15") was taken for the show's year and the release was turned down.
- Anime and daily shows: an automatic grab of one episode was queued as a whole season, which blocked the rest of the season. "Show S2 - 05" names are now read as one episode, a "12.5" recap is no longer taken for episode 12, and a site tag in front of a release name no longer replaces the real release group.
- Shows moved over from Sonarr keep Sonarr's series type, and shows from Overseerr or Jellyseerr requests get theirs guessed like any other.
- Specials: 2.1.0 let you switch a special on, but Mediarium couldn't download it, so it stayed missing and used up searches. Specials are now listed for reference only, with no Search button or Monitored box, until they can be looked for properly.
- Family accounts that have to ask could still add titles without a request: by picking a release in Search for something not in the library, or by following a book series or an author. Both now need "Add titles themselves" (the Follow switches are hidden without it).
- Requests: Approve, Decline and taking a request back no longer step on each other when clicked at the same time; two titles with the same name (Dune 1984 and 2021) are no longer treated as one request; a book request needs ebook or audiobook; a request for a media type that has since been switched off waits instead of being marked approved; and a music request for "Only this album" now adds and looks for that album when approved.
- Cleanup rules (off unless you switched them on) could remove things you still wanted. Now: "nobody watched" counts from when a movie arrived, not from when you first asked for it; a title downloaded again after it was watched is kept; nothing runs unless every media server answered; a media server that doesn't know when something was played no longer makes it look watched in 1970; cleaning an episode removes only that file, never the show's folder; a file with several episodes goes only when all of them match; a problem reading tags stops the run; the oldest go first; and "Remove these now" removes exactly what the preview showed.
- Security: sign-in through a reverse proxy believed the user-name header from any address on your home network, so another device could sign in as any account by sending it. It now needs your proxy's own address and believes the header only from there. If you use it, open Settings > Accounts through your proxy and save it once more.
- The Kindle converter ignores impossible positions inside a book instead of trusting them (found by GitHub's code scanning; no effect on 64-bit systems).

### Changed
- The standard Docker image runs a tiny init process (tini) first, like the full image already did, so processes a post-import script leaves behind are always cleaned up.
- Updated source-map-js, a library used only while building the web interface, for a security fix. The app itself is unchanged.

## [2.1.0] - 2026-10-06

### Added
- Run a script after each import: put your own script in the config folder's `scripts` folder and pick it under Settings > System. It is told what was imported in `MEDIARIUM_*` variables, runs one at a time with a time limit, and can be tried from the page. Off until you pick one, and it can't be chosen or run with an API key.
- Subtitles made for your exact file: searches send the video's fingerprint, so a subtitle timed against that very file is marked and picked first. With automatic downloading on, Mediarium also looks again for a month and swaps an earlier pick for one made for the file when it turns up. Hand-picked or edited subtitles are never touched.
- Watch statistics: with What's been watched on, the Statistics page shows how much of your movies and episodes get played, the space held by what nobody has watched, and the most watched and latest watched titles.
- Specials: a show's season 0 is listed as Specials, unmonitored to start with, so you can ask for the ones you want. Existing shows get theirs at the next refresh.
- Anime and daily shows: a show's page has Episode numbering (seasons, anime episode numbers counted from the start, or air dates), set by itself when the show is added. Releases like "[Group] Show - 105" and "Show.2024.03.15" are searched for, picked and imported to the right episode.
- Subtitle timing: move a subtitle earlier or later, or line it up automatically with another subtitle of the same title that is in time (frame-rate drift included), from the Files panel. The original is kept, and Put the original back undoes it.
- Download hours: let new downloads start only between two hours (for example at night). Outside them they wait in line and start by themselves; a running download finishes. Settings > Downloading > Usenet and torrents.
- Permissions for basic users: choose, when adding or editing the account, which types of media they can add, and whether they can add titles themselves, pick releases, start searches and change monitoring, retry downloads, get subtitles and play, read and listen. Everything is on by default.
- Requests: a basic user who can't add titles themselves sends a request instead. Admins approve (the title is added for them, as they chose) or decline it with a note under Activity > Requests, and can be told about new ones by notification.
- What's been watched: Mediarium can read play counts from Plex, Jellyfin and Emby every six hours and show them on movie and show pages. Off until you switch it on under Settings > Connections > Media servers.
- Cleanup rules: remove movies or episodes watched a while ago, or movies nobody watched long after they were added, with a preview first, tags that keep a title safe, the recycle bin, and every removal in Activity. Off by default.
- Book series. A book's page shows the series it belongs to, every book in it in reading order, and a **Follow this series** switch that adds the missing books now and new ones as they appear. Books that aren't out yet show their release date, and Mediarium waits for that day before looking for them.
- Books on the calendar: books with a release date show up on Upcoming > Calendar and in the calendar feed, with a Books filter. On Wanted, a book that isn't out yet shows the day it comes out instead of Search now.
- Audiobook details: who reads it and how long it runs, from Audnexus (Audible's catalogue), on the book page and in the player. The full unabridged reading is preferred over translations and dramatisations.
- Chapters inside one-file audiobooks: an M4B's own chapter marks show in the player's list, with previous and next chapter, a slider per chapter and End of chapter on the sleep timer.
- Kindle books (MOBI, AZW, AZW3) open in the built-in reader: Mediarium's own converter turns them into EPUB the first time, in well under a second, and keeps the copy in its cache folder without touching your library.
- An optional Hardcover token (Settings > Info, lists and subtitles) for more book series and release dates. Without one, Open Library is used, as before.
- Sign in through your reverse proxy: a proxy that does the login itself (Authelia, Authentik, Cloudflare Access) can pass the user name on in a header, and Mediarium signs that account in. Off by default, only believed from a trusted proxy, and only for accounts that exist. Set it under Settings > Accounts.
- Email notifications have a **From name** box: the name your emails show as coming from. It starts as Mediarium, so emails no longer show the part before the @ (such as "nas").

### Changed
- The repository is tidier: the compose files, the container start script and `.env.example` are in `docker/`, and the contributing, security and conduct guides are in `.github/`. The install command now downloads `docker/docker-compose.yml`; the file itself is unchanged.
- Updated the libraries Mediarium is built with (SQLite driver, Go time package, Vite, oxlint).
- The Synology guide has a step-by-step section for reaching Mediarium from outside your home with DSM's reverse proxy, and the Synology, Unraid and QNAP guides no longer call ebooks and audiobooks unfinished.

### Fixed
- Tick boxes in settings forms (such as the subtitle languages) sit beside their names again instead of above them.

## [2.0.0] - 2026-10-05

Version 2 adds ebooks and audiobooks, with a reader and player built in, and tags for movies and shows.

### Upgrading

- **More movie and TV folders are gone.** If you added extra folders under Settings > Library, the titles in them stay in your library, but Mediarium no longer renames, replaces or deletes their files there. Move them into your main movies or TV folder and use Import to pick them up. Tags (for example Kids or 4K) are the way to keep them apart now.
- For scripts using the API: adding a movie or show no longer takes a `rootPath`, and the settings `library.movies_extra_paths` and `library.tv_extra_paths` are removed.
- Nothing else needs doing. The database updates itself on the first start, and your compose file keeps working. To use books, switch them on under Settings > Media types; Mediarium suggests a folder inside the one you already map and can create it.

### Added
- Ebooks and audiobooks. Switch them on under Settings > Media types, find a book by title or author (book details come from Open Library), pick ebook, audiobook or both, and Mediarium searches your indexers, downloads the best release (EPUB first for ebooks, M4B first for audiobooks) and files it as Author/Title (Year).
- Discover's eBooks & Audiobooks tab: trending and popular books from Open Library, the most read classics, fantasy, science fiction and mysteries, and a browse by genre, year and order. A banner on each cover says whether an eBook, an audiobook or both have been published, and Add lights up when you point at a book.
- Every book has an info page (description, subjects, editions, Add, more by the author), also from the search box.
- Import the ebooks and audiobooks you already have: Mediarium reads the folder, recognises Author/Title folders (and Calibre's and Audiobookshelf's layouts), and adds them where they are.
- Mediarium Books: a built-in reader and audiobook player that opens in its own window and installs as an app of its own. Read EPUBs a page at a time (contents, text size, light, sepia and dark pages, swipe and keys), open PDFs, and listen with chapters, 30-second skips, speed, a sleep timer and lock-screen controls. Your place is saved and carries on across devices.
- A book's page shows more by its author, and you can follow an author so their new books are added by themselves.
- Connect Audiobookshelf and Kavita under Media servers: new books show up there straight away, and a book's page links to it ("Listen in Audiobookshelf", "Read in Kavita").
- The search box at the top finds books, and Upcoming > Wanted lists the books still missing, with Search now.
- Tags on movies and shows (Kids, 4K, anything): set them on a title's page, when adding, or on a whole selection; filter the Library by tag; and every tag shows up as a collection on Plex, Jellyfin and Emby. A tidy way to keep kids' films or 4K apart in one folder.
- A library folder that doesn't exist yet can be created from Settings and from the setup wizard, and when your other folders share one mapped folder (like /data) Mediarium offers to use and create /data/Ebooks, /data/Audiobooks or /data/Music for you, so no compose change is needed.

### Changed
- The header holds the small links that were at the bottom of the sidebar: the eBooks/Audiobooks Player, your media servers (named Plex, Jellyfin and so on) and, for administrators, the support heart. The search box sits next to the page title. On narrower screens the links show as icons.
- Settings > Media types has bigger cards, each with a short list of what that kind of media does.
- The dashboard's server details now sit in a slim panel inside the greeting card (the greeting takes a third, the server two thirds), instead of a separate strip.

### Removed
- More movie and TV folders. Each kind of media has one folder again, and tags sort it instead (see Upgrading above).
- The Windows and macOS programs. Releases now carry the Linux program only, next to the Docker image. On a Windows PC or a Mac, run Mediarium in Docker Desktop.

### Fixed
- The "Mediarium is slow to answer" notice no longer appears when the wait is for an outside service (TMDB, Open Library, MusicBrainz, your indexers). Those lists show their own loading placeholders, and a service that doesn't answer is named in the message.
- A book with a short title is no longer matched to a longer one that contains it ("It" picked up "If It Bleeds"): the title has to stand on its own in the release name.
- Once a book has downloaded, its earlier failed tries leave the queue, as they already did for movies.
- Ebook and Audiobook in the add-book window show a tick when chosen.
- The reader and the audiobook player no longer leave an empty strip down the right edge of the window, and the search box hint is shorter so it fits next to long page titles.

## [1.4.1] - 2026-10-04

### Fixed
- The "Mediarium is slow to answer" notice no longer appears after the phone or the tab was asleep: a request that waited while the page was out of sight does not count as slow.
- A failed download in Activity has **Why did this happen, and what can I do?**: a plain explanation of the failure (for example a release that is no longer complete on your Usenet provider) and what to try, such as another release, a quality profile that accepts more qualities, or a second Usenet provider.
- Failed tries of a movie or episode clear themselves from Activity once it has been downloaded another way.
- On the dashboard, each recently added title says where it stands: In library, Downloading, Some episodes, Waiting for a release or Not monitored.
- The dashboard's server details are a full-width strip under the greeting with a steady height, so the Movies, TV and Music cards have the whole row and the page no longer jumps as the numbers change.
- The lines under "Coming up" on the dashboard open their movie, show or album.
- In the Library, **Import** and **Add** (shorter names) sit together at the end of the toolbar row instead of Add wrapping onto its own line.

## [1.4.0] - 2026-10-04

A big release about control and safety, with everything kept simple: a recycle bin, nightly backups, speed and space limits, more ways to find and import titles, and many everyday pages reworked.

### Added
- **More than one library folder**: add extra movie and TV folders in Settings > Library, and choose which one a title goes in when you add it.
- **Rename existing files** (Settings > Library) renames files already in the library to match the naming preset, after showing every change.
- A **Statistics** page: library size, titles per quality, and downloads per month.
- Discover has **Select** to pick many titles and add them all at once, and **Not interested** (the x on a poster) to never see a title there again, with a list to undo it.
- **Quiet hours** for notifications: everyday messages wait until the morning; problems are still sent at once.
- **Search releases** (from the Search page) asks all your indexers for a release by name and downloads the one you pick; the movie or show is added to your library if needed.
- **Import a file by hand** (from Activity) lists the video files in the downloads folder with a guess of what each is, and puts the one you choose into your library as a movie or an episode.
- The series page folds its seasons (the one that needs attention stays open), has a row of season buttons to jump around, a **Missing episodes only** switch, and shows the next episode and when it airs.
- The Wanted page folds episodes of the same show into one line, has a search box, **Search all**, and shows 50 at a time.
- The calendar can be filtered (movies, TV, music, not downloaded yet), and **Add to your calendar app** gives a private address to subscribe to in Google, Apple or Outlook calendars.
- The History tab has a search box, **Show older lines**, and links each line to its title.
- The Library has a button to reverse the sort order, and remembers the sort.
- Indexers have a priority (Preferred, Normal, Last resort): between two equally good releases the preferred indexer wins. Each card shows how its last test went, and **Test all** tests them all at once.
- Releases far too small for the quality they claim (fakes and samples) are skipped by automatic searches, and a quality profile can set the **Largest download** in GB. Profiles can be duplicated.
- A torrent that gets no data for 2 hours is treated as stalled: it is stopped, blocklisted, and another release is tried.
- A download speed limit for Usenet and torrents together, optionally only between two hours (for example full speed at night), and a free-space floor: with less than 5 GB free in the downloads folder no new download starts until there is room. Both are in the new **Speed and space** box under Settings > Downloading.
- Automatic backups. Every night, and before every update, Mediarium saves a backup in `/config/backups` and keeps the newest 7. Settings > System > Backup lists them with a Download button, has **Back up now**, and lets you switch the nightly backup off or keep more.
- A recycle bin. Removing a title with its files now moves them to a hidden folder in the same library folder for 7 days. **Activity > Recycle bin** shows them, with **Put back** and **Delete now**. The number of days is under Settings > System > Clean up (0 deletes straight away, as before).

### Changed
- Notification emails have a new look: wider, with the full Mediarium logo on top, a big poster on one side, and the facts stacked on the other with bold titles. The logo travels inside the email, so nothing is loaded from the web except the poster, which is now sharper.
- You can delete an API key after you have revoked it. Revoked keys no longer pile up in the list.
- The test button on an email notification sends a real-looking email, using a title from your library, so you see the design you will get.
- When the update check fails, the Updates box now says why (for example that GitHub is limiting requests).
- An address that does not exist in the app shows a "That page doesn't exist" page with links, instead of jumping to the dashboard.
- Mediarium can be added to a phone's home screen and opens like an app.
- Finished library imports have a "Dismiss all" button when there is more than one.
- The Audiobooks and Ebooks tiles are gone from the dashboard until they are ready.
- The dashboard numbers no longer count up when your system asks for reduced motion.

## [1.3.1] - 2026-10-01

### Fixed
- A release that can never be completed no longer wastes a whole download. If articles are missing on every Usenet server and the release has too few PAR2 repair files to rebuild them (or none at all), Mediarium stops straight away, blocklists that release and moves on to the next one. Before, it downloaded everything and only then found out it could not be repaired.
- Logs and errors groups the same problem for the same movie, show or album on one line for 24 hours, even when different downloads caused it. A title that keeps failing is one line with a count, not a page of lines. The log keeps at most 2000 problems now (it was 5000).
- Emails no longer end with "This message is about...". They end with one plain line that says where to choose which emails you get.
- On Discover and on a title's page, the rows of posters no longer leave a big empty gap before "Load more".

## [1.3.0] - 2026-09-30

First public release.

### Movies and TV
- Add a movie or a show from search or Discover. Mediarium finds the best release on your indexers, downloads it, unpacks it, names it and files it in your library.
- Shows come with their full episode list. You can monitor a whole show, a season or a single episode, and season packs and multi-episode releases are understood.
- Every title has its own activity log that says what was searched, what was skipped and why, and what happened to the download.
- The Upcoming page has a calendar of releases and episodes, and a Wanted list of what is still missing.
- Discover has trending, popular and coming-soon rows, "More like your library" with a switch for older titles, browsing by genre, year and order, and importing a public Trakt list.
- In the Library, administrators can press Select and change many titles at once: monitor, better versions, quality profile, where to download from, search now, or remove.

### Music
- Music is off until you switch it on under Settings > Media types.
- Add artists from MusicBrainz, follow them, and download their albums. Music has its own quality profiles and its own Discover page.
- Import an existing music folder without moving or renaming anything.

### Downloading and the download line
- Mediarium has its own Usenet downloader (several providers, backup providers, PAR2 repair, unpacking) and its own torrent client. There is no download program to connect.
- Downloads wait in a line. **Downloads at the same time** sets how many run together (1 to 5, one by default), and what you start yourself goes before what the automatic searches add.
- Downloads can be paused, resumed and stopped, one at a time or all at once. A paused download stays paused after a restart.
- Torrents can go through a built-in WireGuard VPN with a kill switch. It needs no special container permissions. The VPN comes back by itself after a restart, says plainly whether it is really connected, and torrents wait for it instead of going out without it.
- Settings shows whether the torrent port is open and whether another peer has reached you.
- Indexers can be Newznab or Torznab sites, or sites from the community definition list, with support for the FlareSolverr helper for Cloudflare checks. The `-full` image has the helper built in.
- A daily clean-up removes leftovers from the downloads folder. Your library is never touched. You choose how many days finished downloads and activity are kept.

### Importing an existing library
- **Import existing** finds movies, shows and music you already have and adds them without moving, renaming or deleting anything.
- Imported titles start unmonitored and set to leave your files alone, so nothing is downloaded by surprise. The report has buttons to start monitoring afterwards.
- Details fill in on the server in the background, so you can leave the page. A banner shows the progress.
- **Move from other apps** reads Radarr, Sonarr, Prowlarr, SABnzbd, NZBGet, Jackett, NZBHydra2, Overseerr or Jellyseerr, Ombi, Bazarr, Medusa and SickChill, and only reads them.

### Quality and languages
- Quality profiles say which releases are acceptable, where to stop upgrading, and which other profiles to try if nothing is found. Five profiles come built in.
- Looking for better versions after a download is off unless you switch it on.
- An audio language setting decides which language tags in release names are taken (English unless you change it).
- Subtitles are off until you switch them on under Settings > Info, lists and subtitles > Subtitles. Subtitles that come inside a download are always kept.
- File names follow a preset for Plex, Jellyfin or Emby, Kodi, a short style, or your own pattern.

### Media servers
- Connect Plex, Jellyfin or Emby. Mediarium can find servers on your network, help you sign in, and ask the server to scan just the new folder after each import (or the whole library, when the server does not know that folder).
- Title pages get a "Watch in" link to your server.

### Notifications
- Send messages by email, ntfy, Gotify, Pushover, Slack, Discord, Telegram or a webhook, and choose which events each one is told about.

### Accounts and security
- Passwords, API keys and tokens are only ever sent to the address they were saved with, stored encrypted, and removed from the log before you see or copy it.
- Downloaded archives are checked before anything is unpacked, and update files are checked against a signature before they are installed.
- The first account is the administrator. Family members can get basic accounts that can find and add titles but cannot change settings.
- Every account can make API keys. Saved passwords and keys are stored encrypted, and sign-in attempts are rate limited.
- [docs/security.md](docs/security.md) has a checklist and examples for putting Mediarium behind a reverse proxy.
- A backup and restore of your settings and database is built in (Settings > System > Server and backup).

### Updates and restart
- Mediarium checks GitHub once a day for a new version and shows a notice with what is new. You can turn the check off.
- **Update now** installs a new release in the Docker image after checking its signature. Installing overnight and pushing an update through the API are both off unless you switch them on.
- **Restart Mediarium** and **Restart with automation paused** are on the Server and backup page. Mediarium also restarts itself if it stops answering.
- Setting `MEDIARIUM_PAUSE_AUTOMATION` starts it in safe mode, with no automatic searching, downloading or refreshing.

### Logs and errors
- Settings > System > Logs and errors lists what went wrong in plain words, with what to try. Repeats are counted on one line and problems are kept for 30 days.
- **Copy for support** puts a report on your clipboard, with passwords and keys left out.

### Install and platforms
- Runs in Docker on 64-bit Linux, Synology, Unraid, QNAP and Raspberry Pi (`amd64` and `arm64`). Images are published as `ghcr.io/rdborg/mediarium` with the tags `latest`, `1.3.0` and `1.3`, and the same with `-full`.
- A first-run wizard asks what you want to manage (movies, TV, music), checks your folders live, and helps you connect your indexers, Usenet provider, media player and media server.
- Audiobooks and ebooks are not ready yet. Windows and macOS installers and one-click app store entries are still to come.

### Support the project
- A small "Support Mediarium" link sits at the bottom of the sidebar for administrators. One click hides it.

### Documentation
- Step-by-step guides for Synology, Unraid, QNAP and Linux, and pages for each part of the app, are in [docs/](docs/README.md).
- The pages for the HTTP API, environment variables, stored settings and problem codes are generated from the code.

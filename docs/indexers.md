# Indexers & Search

Indexers are the sites Mediarium asks when it looks for releases (a release is one downloadable copy of a movie, episode, album or book). You find them under **Settings > Finding releases > Indexers & Search**. There are three kinds, and you can mix them. Every search goes to all enabled indexers at once, and the results come back as one list.

| Kind | What it is | You need |
|---|---|---|
| **Newznab** (Usenet) | The API (a way for programs to talk to a site) that almost every Usenet indexer offers. Results are NZB files (small files that tell the Usenet client what to fetch), downloaded by the built-in Usenet client. | The indexer's address and your API key, plus a Usenet provider account (Settings > Downloading > Usenet). |
| **Torznab** (torrents) | The same API for torrent sites, offered by some trackers and by Prowlarr or Jackett if you already run them. | The Torznab address and API key. |
| **Sites from the definition list** (torrents) | Torrent sites without an API. A community-maintained definition file describes how to search the site and read its pages. Prowlarr and Jackett use the same approach ("Cardigann"). The engine is built into Mediarium, so you don't need an extra container. | Nothing for public sites. Your login or browser cookie for private ones. |

![The Indexers page: the Add an indexer form with its Usenet and Torrent tabs, and below it the list of the indexers you added](images/settings-indexers.png)

*Settings > Finding releases > Indexers & Search: add an indexer at the top, with your indexers below it (each with Test, Edit, Disable and Remove). The optional Cloudflare helper (FlareSolverr) card is further down. The indexers and addresses shown are made-up examples.*

## Searching for a release by name

**Search > Releases** asks every indexer for a release name, the way you would on the indexer's own site (for example "Heat 1995 1080p"). The results list the quality, indexer, size and seeders (people sharing the torrent). Blocklisted releases are hidden unless you untick **Hide blocklisted releases**. **Download** works out the movie or show from the release name, adds it to your library if it isn't there yet, and downloads it as usual. Scripts: `GET /api/search?q=...` and `POST /api/search/grab`.

## Freeleech and discounted torrents

Some private trackers do not count a download, or only part of it, against your upload ratio (how much you have uploaded compared with what you have downloaded). When the indexer says so, the release list marks it: a green **Freeleech** label next to the release name when none of the download is counted, and **50% off** (or 25%, 75%) when only part of it is. Hover the label for what it means. When at least one release in a list is freeleech, a **Freeleech only** button appears next to the other filters and hides everything else; **Clear filters** switches it off.

Mediarium reads this from the `downloadvolumefactor` attribute of a Torznab feed (0 is freeleech, 0.5 is half price) and from the `downloadvolumefactor` field of a site definition, which is how the IPTorrents and Toloka definitions mark their free torrents. A tracker that does not report it, or an indexer behind Prowlarr that does not pass it on, shows no label. Scripts: a search result has a `discount` number, the percent of the download that is not counted (100 is freeleech); it is left out when there is no discount.

## How many releases a search reads

A Newznab or Torznab indexer can list IMDb, TheTVDB or TheMovieDB ids among the things it understands. Mediarium reads this from the indexer's capabilities, at most once every 12 hours. For such an indexer, Mediarium also searches by id when it looks for a season or an episode of a show, or for a film. A name like "The Girlfriend" also matches other shows, while an id names exactly one. For a film, Mediarium uses its IMDb id (looked up once from TMDB), or its TMDB id when the indexer lists only that. Mediarium merges the releases of the search by name and the search by id, so nothing that was found before goes missing. The extra request counts against the indexer's daily limit. It shares the time-out of the search by name, so Mediarium never waits twice for a slow indexer. Mediarium searches an indexer that lists none of these ids by name only, as before.

**Russian and Ukrainian trackers.** Their packs are called "Сезон 3" or "Сезон: 3", and their search does not match "S03". So when Mediarium looks for a season pack, an indexer whose language is Russian or Ukrainian (or any indexer, if the show's title is written in Cyrillic) is also asked for "Title Сезон 3", and releases named that way are read as the right season.

A Newznab or Torznab indexer answers a search one page at a time. Many give 50 or 60 releases on a page unless asked for more. Mediarium asks for 100 per page. When the indexer says it has more for that search, Mediarium reads up to two more pages (300 releases at most) in a search that it starts by itself. When you open Choose a release, it reads up to nine more pages (1,000 releases at most). The pages after the first count against the indexer's daily limit like any other request. So a title with a great many releases, such as a popular film, is not cut short in Choose a release or in automatic searches. Sites from the definition list return what their own page shows. Mediarium lists each release once per indexer. Sometimes an indexer (or Prowlarr in front of it) ignores the page number and sends the same page again, or the same release comes back from two of Mediarium's searches. Mediarium then merges releases that have the same id, the same info hash or the same download link, and it stops reading when a page brings nothing new.

**Searching with your own words.** Choose a release (for a movie, a season or an episode) has a **Search for other words** box above the list. Type what you want to look for, for example another title a release was posted under, and press **Search**. Mediarium sends exactly those words to your indexers and shows every answer, without leaving out releases that don't match the title. The download still goes to the movie, season or episode you opened, so it is imported as that title. Search with the box empty to get the usual list back. The release list of an album in Music has the same box; Soulseek is not asked for words you type there.

**Searches used.** Under the line "Searched 8 indexers: ..." of every release list is a **Searches used** part that you can open. For each indexer, it lists the exact words (and the categories) that Mediarium sent and how many releases the indexer sent back. This shows why a release did not turn up. Below that, it says how many releases were left out or marked as skipped, and why. This works for movies, shows, albums and books alike. The reasons include: releases of another title, a release of the show that is not a pack of several seasons (in the list for the whole series), a book only in the other format (an audiobook for an ebook), and each reason that an automatic search would skip a release (the profile, the blocklist, too few seeders, another language...). Mediarium searches an album with German umlauts in its artist or title twice: once as written and once with the umlauts written out (ä as ae, ö as oe, ü as ue, ß as ss). Both searches are listed.

## Priority, health and Test all

Each indexer card has a **Priority**, a number from 1 to 50 like in Prowlarr. A lower number is tried first and wins ties: 1 is the highest priority, 50 the lowest, and 25 is the default. Quality always comes first. Between two releases that are equally good, the one from the lower-numbered indexer is picked, then a Usenet release over a torrent. The list on this page is sorted by priority, lowest number first, and by name when two are equal. With more than eight indexers, a box above the list filters it by name. Indexers that used to be Preferred, Normal or Last resort became 10, 25 and 40.

Scripts: `PUT /api/indexers/{id}/priority` with `{"priority": 10}`. The old words (`preferred`, `normal`, `last resort`) are still accepted and mean 10, 25 and 40. A plain 1, 2 or 3 now means exactly that number. So an API client or settings file that still sends the old values 1, 2 and 3 (for preferred, normal and last resort) now sets ranks 1 to 3 of 50, all near the top, and a 3 that used to mean last resort no longer does. Change those to 10, 25 and 40, or to the words.

Under the address, each card says how its last test went ("Last test passed 2 hours ago", or why it failed). **Test all** above the list tests every enabled indexer, one after another, and says which did not answer.

### Why some indexers are missing from a release list

A release list (**Choose a release**) starts with a line like *Searched 8 indexers: 2 had releases, 5 had nothing for this title, 1 did not answer.* Press it to see every indexer in a table: its type, what it found (*12 releases*, *Nothing found*, *Did not answer: daily limit used up*, *Skipped: does not list this kind of release*) and how long it took. Seeing only a few indexers in the **Any indexer** list is normal when the others simply have nothing for that title. A movie site has no shows, and a Usenet indexer may not carry a new or small release. An indexer that did not answer is marked with a warning sign, and the table says why. Two reasons come with a full sentence under the result, and the technical text on a line below it:

- *FlareSolverr isn't running or Mediarium can't reach it at http://127.0.0.1:8191. Start FlareSolverr, or set its address under Settings > Finding releases > Indexers & Search.* It shows the address Mediarium used (without any login in it). The site needs FlareSolverr to pass a Cloudflare check, and nothing answered at that address: start FlareSolverr, or fix the address ([Sites behind a Cloudflare check](#sites-behind-a-cloudflare-check)).
- *This site says the page is gone (HTTP 410). The site may have moved or closed. Check its address, or turn it off.* The site answered a search with "gone" (410) or "not found" (404). Sites move and close. Open the indexer, check its address against the site's own, or turn it off.

When a movie's list is empty, the line above it says which of three things happened: an indexer did not answer (it is named), nothing was found (*Your indexers answered, but none of them has this yet*), or releases came back but none of them fits the movie's title and year (*Your indexers answered with releases, but none of them fits this title and year*, followed by the names of a few of them). In the last case, the movie in your library most likely has a different name or year from the releases. For example, a re-release year, or a title with the maker's name in front. Compare those names with the movie's title and year on its page. A release that fits the title but is turned down by your quality profile or size limits is never left out. It stays in the list, marked with the reason. (Reported by Hoopes80 on GitHub, #121.)

The same sentences are used on the indexer card (after **Test**, with the technical text under it), in the pause reason and in the problem log, which keeps the technical text as the detail.


## When an indexer keeps failing

An indexer that is down, blocks you or limits your requests would slow every search and fill the Health page with the same error. After **3 failures in a row** (a site that cannot be reached, an HTTP 5xx error, a Cloudflare page, a refused key), Mediarium leaves the indexer out of searches for a while. The first pause is 5 minutes, then 10, 20, 40 and so on, up to 6 hours. An indexer that says you made too many requests is paused at once, for as long as it asks with its `Retry-After` header (at least 5 minutes, at most 6 hours).

While an indexer is paused:

- its card shows a **Paused** tag next to its name, says "Paused until 14:20 after 3 failures in a row, because it could not be reached", and has a **Try again now** button;
- **Health** lists it as a warning;
- searches skip it without an error, and a release list that you open says which indexer was skipped.

The first answer that works clears the count. So does **Try again now**, a **Test** that passes, or editing the indexer. Mediarium also checks a paused indexer by itself. About every half hour, it asks the indexer the small "what do you support" question (one request, not a search). When the indexer answers, Mediarium lifts the pause. So an indexer that came back, or whose key was refused for a while, is not left out for hours. Mediarium does not check an indexer early when it said you made too many requests, so it is not asked while it cools down. When a pause ends, the next search asks the indexer again. If that fails too, the next pause is longer. The pauses survive a restart. A search that you cancel yourself is never counted as a failure.

Mediarium also spaces out searches on one indexer: a second and a half apart (six seconds for an indexer that recently said you made too many requests). So a search of the whole library never sends a burst. When so many searches are already lined up for an indexer that a new one would wait more than 10 minutes, the new search skips that indexer instead of waiting. This does not count as a failure. A movie or show with other titles in the languages you want ([Releases named in your language](./quality-profiles.md#releases-named-in-your-language)) needs one more search for each title: at most four more for a movie and two for a season or episode. These are spaced the same way.

An indexer whose saved key or password can't be read (usually because the `secret.key` in `/config` is not the one that belongs to this database) is a different problem: Mediarium can't ask it at all. **Health** names it ("Mediarium can't read the saved key of ...: re-enter it"), the log says the same, and it is left out of searches while your other indexers keep working. Open it, enter the key again and save.

When the error on an indexer card (the pause reason, the last test or a test you just ran) is one that a newer version already fixed, and you run an older one, a line under it says "This is fixed in 3.2.1. Update Mediarium and press Try again." The list of known errors is in `web/src/knownFixes.ts`.

Health adds one line when your indexers as a group can't search. **No indexer is set up** only appears when you haven't added one. If they are all turned off, it says *All your indexers are turned off*. If you only have torrent indexers and torrents are off, it says so and links to the torrent settings. If every indexer that is turned on is failing (paused, or its last search or test failed), it says *None of your indexers works right now*. One indexer that still works is enough to hide it.

Scripts: `POST /api/indexers/{id}/resume` is **Try again now**; `GET /api/indexers` adds `failures`, `pausedUntil`, `pausedNote` and `pausedWhy` to a paused indexer.

## Minimum seeders

A torrent with few or no seeders (people who have the whole file and share it) can sit in the download client for days. Each torrent indexer card has a **Minimum seeders** box next to the priority. Put in a number such as 5 and Mediarium skips the releases from that indexer that have fewer seeders than that. 0 means off, which is how every indexer starts, and 1000 is the highest you can set. Each indexer has its own number, so a private tracker can be left at 0 while a public one asks for 5. The box saves when you leave it or press Enter.

- **What it covers.** Everything Mediarium grabs by itself: the scheduled searches for movies, shows, albums and books, the regular check for new releases, upgrades and replacing a file with a smaller one, and the hunt for season packs. A skipped release is counted in the note of the search ("3 with fewer seeders than the indexer's minimum") that shows on the item's activity.
- **What it does not skip.** A release whose indexer did not say how many seeders it has, a release your debrid service already has cached (see [Downloads](./downloads.md)), Usenet releases, and releases announced over IRC, which come without a seeder count.
- **Searching by hand.** The list still shows every release. One that is under the minimum gets a **Below minimum seeders** label, its seeders are dimmed, and it is never marked as the best match. You can still grab it yourself.
- **From Prowlarr.** When you import from Prowlarr, a minimum seeders number set on a torrent indexer there comes along.

Scripts: `GET /api/indexers` has `minSeeders`; `PUT /api/indexers/{id}` takes `minSeeders` (a whole number from 0 to 1000) and a search result has `belowMinSeeders` and `minSeeders` when it is under the minimum. In a settings file an indexer can have `minSeeders: 5`.

## Where torrents go

Torrents normally go to the first of these that is set up: your download client (qBittorrent and similar), then a debrid service, then the built-in client. Each torrent indexer card has a **Where torrents go** list that changes this for that indexer alone. The choices are **The usual way** (how every indexer starts), **The download client**, **The debrid service** and **The built-in client**. For example, a private tracker can send its torrents to qBittorrent, so they seed there and your ratio grows, while public indexers go to debrid. This works when a download client and a debrid service are both set up. Saving one does not turn the other off. Without a choice on an indexer, Mediarium uses the download client first. The list saves as soon as you pick another place.

- **When the place isn't set up.** If you pick the debrid service and then remove its key, or pick the download client and it isn't set up, torrents from that indexer go the usual way again. Nothing fails because of it.
- **Downloads already running.** A download keeps the place it started in. Changing the list only affects torrents grabbed after that.
- **Debrid's cache and minimum seeders.** A torrent the debrid service has cached normally gets past the [minimum seeders](#minimum-seeders). For an indexer that sends its torrents somewhere else, it doesn't, since debrid won't fetch it.
- **Torrents with no indexer.** A magnet link you paste, or a release whose indexer isn't known any more, goes the usual way.

Scripts: `GET /api/indexers` has `torrentRoute` (`client`, `debrid`, `builtin` or empty); `PUT /api/indexers/{id}` takes it. In a settings file an indexer can have `torrentRoute: client`.

## Extra categories

Mediarium searches an indexer in the standard categories: 2000 for movies, 5000 for TV, 3000 for music, 7000 and 7020 for books and 3030 for audiobooks. Some indexers file releases under numbers of their own as well, such as 105000 for TV or 7120 for German ebooks, and a search for the standard number never finds those. **Edit** on a Newznab or Torznab indexer has an **Extra categories** part with a box for movies, TV, music, books and audiobooks. Type the extra numbers you want, separated by commas, for example `105000, 105010`, and **Save changes**. From then on those numbers are asked for together with the standard ones whenever that kind of media is searched on that indexer, in manual searches and in the automatic ones. Other indexers are not affected, and leaving a box empty keeps the standard search.

- **Finding the numbers.** **Show the categories this indexer lists** asks the indexer what it offers and puts the categories that fit each box under it. Click one to add its number. This is only a help: you can always type a number yourself, and an indexer that doesn't list its categories simply shows nothing.
- **What is accepted.** Whole numbers from 1 to 999999, up to 30 for each kind of media. Anything else is refused with a message under the box.
- **Sites from the definition list.** They get the numbers too when the site's definition lists the number among its categories, but the box is only on the Newznab and Torznab cards for now.
- **Language.** The numbers only change where Mediarium looks. A release found in an extra category is not treated as being in that language: the language of a release still comes from its name.

Scripts: `GET /api/indexers` has `extraCategories`, an object such as `{"tv": [105000], "books": [7120]}` (the kinds are `movies`, `tv`, `music`, `books` and `audiobooks`); `PUT /api/indexers/{id}` takes it too, and an empty object clears it. `GET /api/indexers/{id}/categories` lists what the indexer says it has. In a settings file an indexer can have `extraCategories`.

## Daily limits

Free indexers often allow only a few requests a day, 25 for example, and answer "Request limit reached" after that. Spacing searches apart does nothing against a daily count, so Mediarium counts the requests it makes to each indexer per day (UTC) and leaves the indexer alone before the day is used up.

- **Learning the limit.** When an indexer answers with something like `Request limit reached (26/25)` or `Request limit reached. Retry in 894 minutes.`, Mediarium remembers the limit (25) and when the requests are back: after the number of minutes the indexer gave, or after midnight UTC when it gave none. This is not counted as a failure, and the indexer is not paused for hours like one that keeps failing.
- **A limit that goes out of date.** Mediarium trusts a learned limit for a week and then forgets it until the indexer says it again. Mediarium drops it at once when a search that you start works after the count went past it (for example, when you upgraded the plan). It believes a limit below 5 only when the indexer says it twice. It ignores numbers that make no sense. It never takes a "retry in" wait as longer than 48 hours. Because of this, the connection watch still checks an indexer that is held back only by an old learned limit.
- **Setting it yourself.** Edit the indexer and fill in **Requests per day**. A number you set wins over what the indexer reported. Leave it at 0 to use the limit the indexer reports, if it reports one; an indexer with no limit set and none learned is never held back.
- **What counts.** Every request Mediarium makes to the indexer: searches, feed reads, the Test button, the connection watch and fetching a release you grabbed. The card shows "12 of 25 requests today" once a limit is known. Requests made by other programs with the same key aren't seen, but the count catches up as soon as the indexer reports its own.
- **What happens at the limit.** Automatic searches, feed reads and connection checks stop two requests before the limit (so a search you start by hand still has room) and the card says "Daily limit of 25 reached. It is used again after midnight (UTC)." They start again by themselves when the day turns. A search you start yourself from a movie, show or album still asks the indexer, and warns you that it may be refused.
- **A limit on grabs.** Some indexers allow unlimited searches but only a number of downloads a day. Edit the indexer and fill in **Grabs per day**. Every release Mediarium grabs from it counts, and the card shows "12 of 200 grabs today". When the day's number is used up, automatic searches, the check for new releases and IRC announces leave that indexer alone and take releases from the others, with the card saying "Grab limit of 200 reached. It is used again after midnight (UTC)." A release you pick yourself is never refused, and searching it by hand still works. It starts again after midnight (UTC). 0 means no limit.
- **Only by hand.** Tick **Only use when I search by hand** on an indexer to keep it out of everything Mediarium starts by itself: automatic searches, the check for new releases and IRC announces. It is only asked when you search yourself with **Choose a release**, which is also how you grab from it. The card says "Only used when you search by hand."

- **Checking for new releases (RSS).** The regular check for new releases reads each indexer's latest releases again and again. That could use up a small daily limit before the searches for specific titles run. For an indexer with a known limit (set or learned), the check uses at most about a third of the limit a day, spread over the day. With a limit of 25, that is about 8 reads, roughly every 3 hours (every 6 hours when movies and shows are both on, because each run asks twice). The check also never uses the last 40% of the day's limit. Mediarium keeps that for searches. The card says how often it checks, for example "New releases are checked about every 3 hours". With a limit of 1, or one too small to fit a run, only the searches look for new releases. Mediarium reads indexers with no limit on every run.

The connection watch ([Notifications](./notifications.md#connection-watch)) doesn't use up searches: see the page for what it asks.

Scripts: `GET /api/indexers` adds `requestsPerDay` (what you set), `dailyLimit` (the limit in use), `limitLearned`, `requestsToday`, `limitNote`, `rssEveryMinutes` and `rssNote`; `PUT /api/indexers/{id}` takes `requestsPerDay`. In a settings file an indexer can have `requestsPerDay: 25`.

## A running Prowlarr

Mediarium reads the same site definitions Prowlarr's sites are written in, but some of Prowlarr's indexers (TorrentSyndikat, for one) exist only as code inside Prowlarr. If you run Prowlarr anyway, you can link it: **Prowlarr (optional)** on **Settings > Finding releases > Indexers & Search**, with Prowlarr's address and its API key (in Prowlarr under Settings > Basics > General). Mediarium checks the two first, then adds every indexer Prowlarr has as the feed Prowlarr serves for it (`http://prowlarr:9696/5`), so searches go through Prowlarr and every site it can do works here.

- **Kept in step.** With **Keep in step every few hours** on (it is, once linked), Mediarium reads Prowlarr every six hours, and **Sync now** does it at once. An indexer added in Prowlarr appears here, one renamed or switched off follows, and one removed from Prowlarr is removed here. An indexer you had already added through Prowlarr's address (by hand or with the import) is taken over, not added twice.
- **What stays yours.** The priority, minimum seeders, where torrents go, the seeding rules and extra categories you set on an indexer here stay through every sync. Change an indexer's name, address or on/off switch in Prowlarr instead; its card says **From Prowlarr**. Removing one here doesn't stick: the next sync adds it again, so switch it off in Prowlarr.
- **Unlink** forgets the link and leaves the indexers as they are.

Scripts: `GET`/`PUT /api/settings/prowlarr` (`url`, `apiKey`, `sync`, `remove`) and `POST /api/settings/prowlarr/sync`; `fromProwlarr` on an indexer in `GET /api/indexers`. The one-time import (Settings > System > Move from other apps) is still there if you want to leave Prowlarr behind (#134, mx4k).

## How each indexer is doing

**Settings > System > Statistics** has an **Indexers, last 30 days** card (administrators only): for each indexer the number of searches, how many failed, the share that worked, how many releases it returned and how many of its releases were grabbed, by hand or by Mediarium, with their size, so you can see which paid indexer or VIP tracker does the work. A search skipped because of a pause is not counted. The counters are kept for 90 days. Script: `GET /api/stats/indexers` (`grabBytes` on each indexer).

## Grabbing from IRC announcements

Trackers post every new release in an IRC channel (a chat room) seconds after it is uploaded. The **IRC announce** card under the indexers (Settings > Finding releases > Indexers & Search) can listen there and download a release you want right away, instead of waiting for the next RSS check. It only ever acts on movies and shows that are already in your library and wanted, with the usual quality rules, and it is off until you add a connection and switch it on. Setup, the templates, the test box and the limits are in [irc-announce.md](./irc-announce.md).

## Usenet or torrent?

- **Usenet**: you pay a Usenet provider for access and use an indexer to find NZBs. Downloads are a direct, encrypted connection to your provider. Nobody else sees what you fetch.
- **Torrents**: free, but you download from (and upload to) other people. Everyone in the same swarm (the group sharing one torrent) can see your IP address. Mediarium's built-in VPN (Settings > Downloading > VPN and proxy, see [vpn.md](./vpn.md)) can hide it. Torrents can be switched off in Settings, and torrent indexers are then skipped. The VPN can carry your indexer searches too ([Indexers through the VPN](./vpn.md#indexers-through-the-vpn)).

## Adding a Newznab or Torznab indexer

Under **Add an indexer** on **Settings > Finding releases > Indexers & Search**, choose the **Usenet (NZB)** or **Torrent** tab. For Usenet, pick your indexer from the list (or **Other** and type its address) and paste your API key. For a Torznab link, choose **Paste a Torznab link** on the Torrent tab, then paste the address and the API key. Press **Test connection**, then **Add this indexer**. The button stays grey until the test has passed. The name is required. The address must start with `http://` or `https://` and name a server. The API key cannot contain spaces or line breaks. The page points out mistakes under the field, and the server refuses the same mistakes from a script.

**Indexers from Prowlarr or Jackett:** add each one with its own Torznab (or Newznab) feed address, not Prowlarr's main page. In Prowlarr, open the indexer and copy its feed address, which looks like `http://192.168.1.10:9696/5/api`. Use Prowlarr's API key (Settings > Basics > General). Mediarium refuses an address that gives back a web page instead of a feed, with a message that says so. To bring over all of them at once, use **Settings > System > Move from other apps** ([migrate.md](./migrate.md)). A few indexers are built into Prowlarr's own code and are not in the shared definition list. Mediarium has its own definition for three of them (Toloka, IPTorrents and Knaben, see below). You can add any other site like that only through Prowlarr's feed address. Prowlarr also stays the fallback for IPTorrents: if the built-in definition does not work for you, add IPTorrents in Prowlarr and give Mediarium its feed address.

Torznab download links can return a `.torrent` file or redirect to a magnet link. Mediarium accepts either, including ordinary web redirects before the magnet link.

If you added a torrent indexer on the **Usenet (NZB)** tab by mistake, Mediarium still tells torrents from NZB files by what the feed sends and downloads them as torrents. Still, add torrent sites on the **Torrent** tab: that's where the seeders, the VPN and the torrent client settings apply to them.

Each saved indexer has **Test**, **Edit**, **Disable** and **Remove**. **Edit** changes the name, address and API key, and a blank API key keeps the saved one. A failed test says what went wrong in plain words (address not found, connection refused, no answer in time, certificate problem, wrong API key, IP address not allowed). The key is never sent back to the browser. The indexer list only says whether one is saved (`hasApiKey`).

## Adding a site from the definition list

On the **Torrent** tab of Settings > Finding releases > Indexers & Search, **Pick a site from the list** opens a searchable list of sites, which you can narrow with **Public**, **Semi-private** and **Private**. Pick one, fill in what it asks for and press **Add** (the button carries the site's name). Then press **Test** on its card in **Your indexers**. Adding doesn't test it for you.

- **The list isn't part of Mediarium.** Mediarium ships no list of sites. The first time you open the list, your server downloads the community definitions (one archive from GitHub) and keeps a copy in `/config/indexer-definitions`. It refreshes that copy at most once a day when you open the list again, or when you press **Update list**. You choose which sites, if any, to add.
- **Built in: Toloka.to.** The Ukrainian tracker isn't in the community list (Prowlarr runs it from its own code), so Mediarium brings its own definition for it. It shows in the list like any other site: add your Toloka username and password, and optionally *Search freeleech only*. Toloka's titles carry the Ukrainian name, the original name and markers such as "Сезон 2, Серії 1-8 з 10"; Mediarium turns these into a normal release name (`Show S2E1-E8 (2023) WEB-DL 1080p`) so the right episodes are matched. If the community list ever adds Toloka, its version is used instead.
- **Built in: IPTorrents (new, needs a tester).** IPTorrents isn't in the community list either (Prowlarr and Jackett code it by hand and sign in with a browser cookie). Mediarium brings its own definition, which shows in the list as **IPTorrents** with a note that it is new. It was written from public descriptions of how the site's pages are laid out and has not been run against the real site yet, so it may need a fix. If you have an account, see [Trying the IPTorrents definition](#trying-the-iptorrents-definition) below. If it doesn't work for you, use IPTorrents through Prowlarr as before.
- **Built in: Knaben.** Knaben (knaben.org) is a public torrent search engine that collects results from many sites. It isn't in the community list (Prowlarr runs it from its own code), so Mediarium brings its own definition. It shows in the list as **Knaben**, needs no login, and searches through Knaben's public search service. Results come most-seeded first (up to 100 per search) with Knaben's own filters for risky and adult results switched on, and they come as magnet links. Knaben's categories are matched to movies, TV, anime, music, audiobooks, books, games and software; a result in a category Mediarium doesn't know is kept without one. Like every site on the list it follows your VPN setting and the waits between requests.
- **Public sites** usually need nothing: pick one and save. Some let you choose sorting or filters.
- **Private sites** need your account. Depending on the site, the form asks for a username and password (Mediarium signs in for you and signs in again when the site logs it out), an API key or passkey, or the **cookie** from your browser (for sites whose login has a CAPTCHA). To copy a cookie: sign in to the site in your browser, open the developer tools (F12), reload a page of the site, open the request in the Network tab and copy the whole `Cookie` request header. Some sites also want your browser's User-Agent; when a site has a **User-Agent** field, Mediarium sends what you type there with every request to that site. When the site signs you out, copy a fresh cookie.
- Passwords, cookies, API keys and passkeys are stored encrypted and never sent back to the browser. **Edit** on a site added from the list renames it and sets its requests per day (and, for a site on your own network, its address: see the next point). To change its login or cookie, remove the site and add it again.
- **Addresses**: sites often have several mirrors. The form lets you choose one of the addresses in the definition, and the first is used unless you pick another. When a site moves to a new domain and the definition lists the old address as a legacy one, an indexer saved with the old address follows the definition to its first current address by itself, so nothing has to be added again. An address you typed yourself that the definition never listed is left alone.
- **Sites that run on your own network** (BitMagnet, for example) list an address such as `http://127.0.0.1:3333` in their definition. This is only an example, because the real server is wherever you run it. When every address in a definition is local (localhost, a name without a dot, or a private address such as `192.168.x.x`, `10.x.x.x` or `172.16.x.x` to `172.31.x.x`), the form shows an **Address** field, filled in with the first one. Type the address of your own server, for example `http://192.168.1.10:3333`. You can change it later with **Edit**. It must be an `http` or `https` address with a server name, up to 200 characters. It cannot contain a user name or password, or anything after a `?` or `#`. The port is optional. Inside Docker, `127.0.0.1` is the Mediarium container itself. A server on another machine (or on the Docker host) needs that machine's address. If **Test** gets *connection refused* on a `127.0.0.1` address, it says so. Sites on the public internet keep to the addresses in their definition.
- **Test** signs in (if needed), runs a search and reports how many releases came back. If a test fails, the dashboard shows it until a later test passes.
- Mediarium waits between requests to the same site (at least one second, longer if the definition asks, up to ten seconds) and keeps each site's sign-in between searches, so it doesn't hammer sites.

### Trying the IPTorrents definition

This definition is new and nobody has run it against the real site yet. If you have an IPTorrents account and a few minutes, please try it. Here is what to do.

**1. Set up your profile on IPTorrents.** In your profile settings on the site, set *Torrents per page* to 100, tick the option that shows the files count, and set the category column to icons (not text). Mediarium reads the result table by position and by the category icon links, so with other settings results can come back empty or in the wrong category. Wait a minute or two for the site to apply it.

**2. Copy your cookie.** Sign in to IPTorrents in your browser. Open the developer tools (F12), go to the *Network* tab, reload any page of the site, click the first request, and under *Request Headers* copy the whole value of `Cookie`. It looks like `uid=123456; pass=abcdef...`. Also copy the value of `User-Agent` from the same list. IPTorrents ties the cookie to the browser it was made in, so the two have to match.

**Keep the cookie secret.** It is your login: anyone who has it can use your account. Mediarium stores it encrypted and never shows it again, but don't paste it into a chat, a forum post or a bug report. When you sign out on the site, or it signs you out, the cookie stops working and you have to copy a fresh one.

**3. Add the site.** Settings > Finding releases > Indexers & Search > Torrent > *Pick a site from the list* > **IPTorrents**. Paste the cookie and the User-Agent. *Search freeleech only* limits results to freeleech torrents. *Sort results by* picks the order the site sends them in. If the main address is blocked where you live, the **Site address** list has mirror addresses of the site; use the one that works in your browser. Press **Add**, then **Test** on its card.

**4. What you should see.** *Test* signs in with the cookie (it looks for the sign-out link on the front page) and runs a search, then says how many releases came back. A search from Search > *Search your indexers for a release* should list releases with size, seeders and the right quality in the name, and **Download** should send a normal torrent to your client. Possible messages:

- *the cookie was not accepted*: the cookie is wrong, has expired, or was copied with the wrong User-Agent. Copy both again.
- *enter the cookie from your browser*: the cookie field is empty.
- *This site is behind a Cloudflare check*: IPTorrents showed a browser check. Set up FlareSolverr (see below) or copy a cookie that includes the Cloudflare part (`cf_clearance`).
- Test passes but searches find nothing, or sizes, seeders or dates are wrong or missing: the page layout is probably different from what the definition expects. That is what this test is for.

**5. What to send back.** Please open an issue on GitHub (or send a message) and say what you saw. If something is wrong, include one **anonymised** result row: in your browser, right-click a result row on the *Browse* page, choose *Inspect*, copy the `<tr>` element's HTML ("Copy outerHTML"), and paste it with these parts removed or replaced: the numbers after `uid=` and `pass=` (if they appear), your username, any `torrent_pass=` value in the download link, and any other personal text. The titles, sizes, seeder numbers and the layout of the cells are what matter. Also say whether the files-count option is on, and which address you used. Never send your cookie.

What the definition expects, for anyone checking it against the site: the search is `/t?<category id>=&q=<words>` (with `free=on` for freeleech only and `o=<sort>`); the results are in a table with the id `torrents`; the title is the link with class `hv`; the download link starts with `/download.php/`; size is the sixth cell; snatches, seeders and leechers are the last three cells; a `span` with class `free` marks freeleech torrents; the date is the text after the last `|` in the `sub` line, such as "3.2 hours ago". Paging is not used: you get the first page, which is why the profile asks for 100 per page. The categories are mapped to the usual movie, TV, audio, book, PC and console categories; the adult categories are left out.

### Adding your own definition file

For a site that isn't in the list, such as an indexer you run yourself that comes with a Cardigann definition file (`.yml`) for Prowlarr or Jackett, press **Add a definition file** under the list and pick the file.

- Mediarium checks the file before keeping it: it must be a readable definition of 1 MB at most, with an id made of letters, numbers, dots, dashes and underscores, at least one `http` or `https` address under `links`, and nothing the engine can't run. If something is wrong, it says what and keeps nothing.
- The file is kept in `/config/indexer-definitions-custom`, apart from the downloaded list, so refreshing the list never removes it. It isn't part of a Mediarium backup (that holds the settings database), so keep your own copy of the file: after restoring on a new server, add it again.
- It shows in the list on the Torrent tab with an **Added by you** badge. A Usenet definition shows there too, and is added as a Usenet indexer. Pick it and add it like any other site. Its **Site address** can be changed to any web address, such as `http://192.168.1.20:8080/` for a helper running on another computer at home.
- A file with the same id as a site in the community list takes its place, which is handy for trying a fix before the community list has it. Remove your file and the community version is back.
- **Definition files you added**, above the list, shows your files with a button to remove each. A file can't be removed while an indexer still uses it: remove the indexer first.
- To update a file, add the new version: it replaces the old one, and indexers using it pick up the change on their next search.

Only add files from people you trust. A definition decides which addresses Mediarium contacts and what it sends there, including the login you fill in for that site.

### What doesn't work (yet)

A few definitions use things the engine can't run. The list marks them as unsupported and says why. Today that's:

- logins that always show a CAPTCHA (use the cookie option if the site offers it);
- regular expressions with look-ahead or look-behind in the definition's extraction filters (in text clean-up replacements they're skipped, leaving the text unchanged);
- a small number of definitions with invalid selectors.

Sites change their pages. When a site changes before its definition is updated, searches from it fail or come back empty. A date the site writes differently from what its definition expects is read as any common date format instead, so it no longer fails the search. Refreshing the list picks up the fix once the community has made one.

## Sites behind a Cloudflare check

Many public sites sit behind Cloudflare, which sometimes shows a "checking your browser" page that only a real web browser can pass. Mediarium can't embed a browser. When a site shows that page you'll see:

> This site is behind a Cloudflare check. Set up FlareSolverr (see Settings > Finding releases > Indexers & Search) to use it.

[FlareSolverr](https://github.com/FlareSolverr/FlareSolverr) is a small helper that opens the page in a headless browser (a browser with no window) and hands back the cookies that let Mediarium in. Only sites that show the check use it. Everything else talks to sites directly.

**The simple way is the `-full` image** (`ghcr.io/rdborg/mediarium:latest-full`). The helper is built in and already running, so there is nothing to add or type. Settings > Finding releases > Indexers & Search then shows "Built in and running". An address of your own saved there is used instead. The image is bigger and uses more memory, see [INSTALL.md](./INSTALL.md#optional-getting-past-cloudflare-checks). Cloudflare changes its checks now and then, so no site is guaranteed to keep working.

**Or add FlareSolverr yourself** as a separate container next to Mediarium in your compose file:

```yaml
services:
  flaresolverr:
    image: ghcr.io/flaresolverr/flaresolverr:latest
    container_name: flaresolverr
    restart: unless-stopped
    environment:
      - LOG_LEVEL=info
      - TZ=Etc/UTC
    # Only needed if Mediarium is not in the same compose file:
    # ports:
    #   - "8191:8191"
```

Then set its address in the **Cloudflare sites (optional)** section of Settings > Finding releases > Indexers & Search (stored as `flaresolverr.url`, `flareSolverrUrl` in `GET/PUT /api/settings`): `http://flaresolverr:8191` when both are in the same compose file, otherwise `http://<host>:8191`. With no address set, Cloudflare-protected sites fail with the message above. With an address that nothing answers on (FlareSolverr stopped, or the wrong host or port), the site's card, a release list and Health's pause reason say *FlareSolverr isn't running or Mediarium can't reach it at ...* with that address.

Cloudflare's clearance is tied to your IP address and the browser's User-Agent, so FlareSolverr should reach the internet the same way Mediarium does (same host, same VPN or none). The built-in helper of the `-full` image does while **Send indexer traffic through the VPN** is off, because it runs in the same container. With the switch on, Mediarium's own requests use the VPN but FlareSolverr's don't, which breaks that rule unless FlareSolverr is behind the same VPN.

Technical: the `-full` image sets `BUNDLED_FLARESOLVERR=1` and runs the helper on `127.0.0.1:8191`. `GET /api/flaresolverr/status` (administrators) reports `{bundled, configured, running, version}`, and the dashboard shows a warning if the built-in helper stops answering.

## Where the definitions come from, and their licence

The definitions are the community-maintained Cardigann YAML files from [github.com/Prowlarr/Indexers](https://github.com/Prowlarr/Indexers) (the current `definitions/v11` folder), many of them synced from [Jackett](https://github.com/Jackett/Jackett). At the time of writing the Prowlarr/Indexers repository publishes no licence file (GitHub reports none). Jackett is GPL-2.0. Mediarium, which is AGPL-3.0, doesn't include, modify or redistribute these files. Your own server downloads them from GitHub when you open the site list, and reads them as data. The engine that runs them is Mediarium's own code. Credit for the definitions goes to the Prowlarr and Jackett contributors.

## Responsible use

Mediarium doesn't include, recommend or endorse any site. You choose which indexers and sites to add, and you're responsible for using them, and what you download through them, in line with the law where you live and the rules of each site. See [LEGAL.md](./LEGAL.md).

## For developers

- Engine: `internal/indexers` (`cardigann*.go` for the engine, `definitions.go` for the download and cache, `cardigann_selector.go` for the CSS selector subset). Tests use local fixture sites only (`internal/indexers/testdata/cardigann`). Definitions shipped with Mediarium live in `internal/indexers/builtin` (`builtin.go` adds them to the downloaded list).
- To check the engine against a local copy of the real definitions: `MEDIARIUM_CARDIGANN_DEFS=/path/to/definitions/v11 go test ./internal/indexers -run Corpus -v`.
- API: `GET /api/indexer-definitions?refresh=1`, `POST /api/indexers` with `{definitionId, name, baseUrl?, settings}`, `PUT /api/indexers/{id}` with any of `{name, baseUrl, apiKey, protocol, enabled, settings}` (left out = unchanged; blank `apiKey` or secret setting = keep the saved one; `protocol` only for Newznab/Torznab), `POST /api/indexers/{id}/test`. See [reference/api.md](./reference/api.md).
- Result download links from definition-based sites look like `mediarium-indexer://<id>?link=...`. The grab pipeline resolves them through that indexer's session (login, details page, Cloudflare) when the download starts.

## FlareSolverr with the bundled compose file

The compose file in this repository has an optional `flaresolverr` service. Start it together with Mediarium:

```bash
docker compose --profile cloudflare up -d
```

Then enter `http://flaresolverr:8191` under Settings > Finding releases > Indexers & Search. The first request to a protected site can take up to a minute while FlareSolverr passes the check. Later requests reuse its cookies and are fast. The Test button on a site waits up to 100 seconds when FlareSolverr is set up, and shows "Solving the Cloudflare check" while it waits. If it still runs out, the message says how long it waited: check that FlareSolverr is running and has internet access, then try again.

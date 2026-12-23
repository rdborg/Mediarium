# Discover and adding titles

**Discover** is for when you don't know what to add. It has rails (rows of posters) for what's trending, popular and coming soon, and a row of titles like the ones you already have. Every poster has an **Add** button. Titles you already have say so and open their page. **Browse all** and **Browse more** open a list on its own page. The list comes in pages of whole rows, with **Previous**, page numbers and **Next**.

The tabs at the top choose what you see: **All**, **Movies**, **TV shows**, **Music** (with the Music module on) and **Books** (with ebooks or audiobooks on). **All** has one section for each kind that is switched on, in this order: Movies, TV shows, Music, Books. Each section has its own title and line, and only holds its own kind. The Books tab is described in [books.md](./books.md#finding-books-on-discover).

Every tab has the same row of filters: **Genre**, **From year**, **To year** and **Order** (Most popular, Highest rated, Newest first, Oldest first; music has no Highest rated). On Music there is also **Type** (Albums, EPs, Singles). Picking a filter turns the rails into one filtered list. Genre needs a single kind, so it waits on **All**. **Clear filters** puts them back.

The **Hide what I have** switch leaves out titles already in your library. This browser remembers the choice. In a filtered list, Mediarium keeps reading until the page is full of titles you don't have, so hiding a lot leaves no gaps. If everything that matches is already yours, the page says so.

The list button at the end of the row (**Import a Trakt list**, an icon on its own) takes the address of any public Trakt list and shows what's on it, with **Add** buttons. It uses the Trakt Client ID from **Settings > Library and files > Movie and show info**.

![Discover with the More movies like your library row, an Include older titles switch and Browse more](images/discover.png)

*Discover. The rows for movies and shows like your library come first.*

## More filters for movies and TV shows

The **Movies** and **TV shows** tabs have a **More filters** row under the filter bar. It is closed until you open it, and its header says how many of these filters are on. A link with one of them in it opens it by itself. They work together with genre, years and order, and **Clear filters** clears them too.

- **Original language** is the language the title was first made in. English, Korean, Japanese and the other common ones come first, then every other language by name. The names are shown in the language Mediarium is set to. This is not the language Mediarium shows titles and summaries in (**Settings > Library and files > Movie and show info**). That setting changes how a title is written on screen. This filter decides which titles are listed. Chinese means Mandarin, and Cantonese has its own entry.
- **Lowest rating** is **Rated 6+**, **7+** or **8+**. Titles with very few votes are left out (fewer than 100 for movies, 50 for shows). Otherwise a title with one ten-star vote would come first.
- **Runtime** is **Under 90 min**, **90 to 120 min** or **Over 120 min**. For shows it is the length of an episode.

The list's heading says what is picked, for example *Shows in Korean from 2020 to 2026, rated 7+*. The choices live in the address (`language`, `minRating`, `runtime`), so a reload or a shared link shows the same list. They are only for the Movies and TV shows tabs, not for **All**, Music or Books.

For scripts: `GET /api/discover/browse?kind=movie|tv&language=ko&minRating=7&runtime=over120` takes the same choices. `language` is a two or three letter code in lower case, `minRating` is 6, 7, 8 or 9 and `runtime` is `under90`, `90to120` or `over120`. Anything else is answered with a 400 and an explanation.

Movies and shows need a TMDB key. On a new install without one, the Movies and TV shows lists are empty. A notice at the top says so and links to **Settings > Library and files > Movie and show info**, where you enter the key. A member who is not an administrator sees a note to ask the administrator instead. If a list cannot be read for another reason, it shows the reason and a **Try again** button.

## Hide what you already stream

Under the filters, **Streaming services** lets you pick the services you already pay for: Netflix, Prime Video, Disney+, Max (HBO), Apple TV+, Paramount+, Hulu and Peacock. With **Hide titles on my services** switched on, Discover leaves out every movie and show you can watch on those services in your country. A service's own originals no longer crowd the lists either. The switch is off to begin with, and it works on the All, Movies and TV shows tabs. Your picks and the switch are kept with your account, so they follow you to every browser and device. Each person on the server has their own. The summary of the open section says what is being hidden. An older version may have remembered your pick in this browser. If so, it is moved to your account the first time you open Discover. (With sign-in switched off there is no account, so the browser keeps it.)

Your country is the one used for release dates (see below). Titles that are not out yet are still shown, because no service lists them yet. Trending and Popular stay TMDB's own charts, in the same order. Mediarium takes out the titles on your services and fills the gaps with the titles that follow. TMDB cannot filter those two charts itself. So Mediarium asks TMDB where each title can be watched in your country, once for each title, and remembers the answer for a few hours. A page of the list needs at most four pages of the chart. The first time you open a list with the switch on, it can take a moment longer than usual. If TMDB cannot say where a title is shown, the title stays in the list. The browse list, Upcoming and the filters use TMDB's own filter. "More like your library" is not filtered.

For scripts: add `hide=netflix,disney` to `GET /api/discover/browse` or `GET /api/discover/list`. The names are `netflix`, `prime`, `disney`, `max`, `apple`, `paramount`, `hulu` and `peacock`; anything else is answered with a 400. Your saved choice is `GET` and `PUT /api/auth/discover-services` with `{"services": ["netflix"], "on": true}`; the app asks for it itself, so `hide` is only needed when you call the lists directly.

## More like your library

This row asks the movie database which titles are like yours, merges the answers and lists the best ones. It shows when your library has at least one movie or show and a movie database key is set (Settings > Library and files > Movie and show info).

![The More movies like your library row: six movie cards with an Add button each, the Include older titles switch and Browse more](images/discover-similar.png)

*The movies row. Titles you already have are left out.*

- **Based on your library.** Each visit it picks up to 10 of your 40 most recently added movies (or shows), a different mix from day to day, and asks for the titles related to each.
- **Recent and popular come first.** A title scores higher the more recent and popular it is, and the more of your titles point to it. Titles with a poster come before titles without one.
- **Recent means the last 15 years.** Only titles from this year and the 15 years before it are listed, so a library of classics doesn't fill the row with films from the 1970s. Switch on **Include older titles** to see the rest. They come after newer ones of the same standing. The switch is remembered in this browser.
- **Nothing you already have is listed.** Once you add a title, its card turns into **In library** and it drops off the list the next time it loads.
- **Movies and shows apart.** With **All** selected, the Movies section has a row of movies and the TV shows section a row of shows. With **Movies** or **TV shows** selected there's one row. **Browse more** opens the full list for that kind, with its own Movies and TV shows buttons and the same **Include older titles** switch.

For scripts: `GET /api/discover/list?kind=movie|tv&list=similar&page=1&older=true` returns the same page shape as the other lists (`results`, `totalPages`, `totalResults`), at most 200 titles. `older=true` lifts the 15-year limit. `GET /api/discover/for-you` still returns the first 20 movies of the same ranking. The rails on the page use `GET /api/discover/trending`, `/popular`, `/tv/trending` and `/tv/popular`. `GET /api/movies/{id}/similar` and `GET /api/tmdb/movies/{tmdbId}/similar` give the "more like this" row of a film.

## Your Plex watchlist

Anyone can connect their own Plex account under **Plex watchlist** on **Settings > People and access > Linked services**. Press **Connect my Plex watchlist**, then approve it in the Plex window that opens. After that:

- **What you add to your Plex watchlist, in any Plex app, comes to Mediarium by itself.** Mediarium checks every 20 minutes. Movies and shows are added and searched for straight away, the same as pressing **Add**. For an account that has to ask (**Add titles themselves** off), they become requests for an administrator instead, under **Activity > Requests**.
- **What was already on the list when you connected** isn't added in one go. It shows at the top of Discover as **Your Plex watchlist: movies** and **...: shows**, with the usual **Add** buttons.
- A title already in the library is left alone, and each title is handled once: taking it off the watchlist and putting it back doesn't add it again.
- An account that an administrator has turned off, or that is a read-only viewer, adds nothing from its watchlist. The card shows why.
- **Check now** looks straight away; switching off **Add what I add to my watchlist** stops it without disconnecting, and **Disconnect** forgets the Plex account.

Mediarium keeps your Plex sign-in encrypted and only uses it to read your watchlist. A watchlist belongs to your Plex account, not to a Plex server. So this works with or without a Plex server, and with Jellyfin or Emby too.

Scripts: `POST /api/plex-watchlist/pin` starts the connection and `GET /api/plex-watchlist/pin/{pinId}` shows if you approved it. `GET /api/plex-watchlist/items` lists your watchlist, and `POST /api/plex-watchlist/check` reads it now. These work for the signed-in account.

## The page of a title you don't have yet

Click a poster or title in Discover, a result in the search box at the top, or a result on the Search page. A title you don't have opens its own page. It shows:

- a big poster, the title and year, the age rating, runtime, rating, genres, the tagline and the full summary
- the trailers (Trailer 1, Trailer 2, Teaser and so on)
- links to the film's website, IMDb and TMDB
- the director and writers (or the creators of a show)
- the cast with their photos, each a link to that person's page (see People below)

A show also lists its seasons with the number of episodes in each, and its network and studios. A movie lists its studios too.

A movie also shows when it is in cinemas and when it comes out digitally. If the date is still ahead, it says how long that is from now. A date that has not been announced says so. The dates are the ones for your country. Pick it under **Settings > Library and files > Movie and show info > Country for release dates**. Left on **Same as the info language**, it comes from the language you read titles in (German gives Germany, English gives the US). When your country lists no date, the US date is shown with (US) next to it. When the US has none either, it says Not announced. A date is never taken from any other country.

All of this is fetched from TMDB when you open the page and kept for ten minutes. The page has none of the parts that only make sense for something in your library (what happened, files, subtitles, better copies). It has one big **Add to library** button that opens the Add dialog below. Titles you already have open their normal page.

**Trailers open in a pop-up.** A click on Trailer 1, Trailer 2 and so on plays it in a box over the page (from `youtube-nocookie.com`, and only once you pressed it); **Open on YouTube** in the box, or a Ctrl-click on the link, opens it on YouTube itself.

**Trailer behind the page.** A title page plays its first trailer by itself, a moment after the page opens, like a streaming service's title page. It is muted unless you turn sound on (see below). The video fills the whole width of the page, behind the text, in place of the still picture. The picture fades back in as the trailer nears its end. A **Sound on** button sits beside the trailer links. The video is loaded from YouTube (`youtube-nocookie.com`), so YouTube sees that you opened the page.

- An administrator can switch it off for everyone under **Settings > Library and files > Movie and show info > Trailers** (`trailerBackground` in `PUT /api/settings`, on until set to false).
- The switch below it, **Start the trailer with its sound on** (`trailerSound`, off until set to true), asks the browser to unmute the trailer once it plays. Browsers only allow that after you have clicked something on the page. When the browser refuses, the trailer carries on muted.
- Each browser can turn the trailer and its sound on or off for itself with the two small icon buttons next to the trailer links (a film strip and a speaker). That browser remembers the choice, and it wins over the server's choices.
- It stays off for anyone whose system asks for reduced motion or for data saving.
- If no trailer will play, a short note under the trailer links says why.
- The browser keeps a small log of what the player reported in its own storage (`mediarium-trailer-log`), for finding out why a trailer doesn't start. It is never sent anywhere.

Without a TMDB API key, the search for movies and shows can't answer. The box at the top and the **Movies and shows** tab on the Search page then say so, and tell an administrator where to add the key (**Settings > Library and files > Movie and show info**). They don't ask and fail. The **Books** and **Music** tabs search as usual. The key is `tmdbKey` in `GET /api/modules`.

Search results (the box at the top, Discover and the Search page) list the newest year first. When two shows in the results share a name, each shows its country or year after the title, such as Shameless (UK). Results whose title starts with what you typed come before the rest, so a 2026 remake is above the 2022 film with the same name. Releases from the same year keep the order the movie database gave them. Books are ordered the same way by year. Artists with the same name and score are listed with the newest first.

For scripts: `GET /api/tmdb/movies/{tmdbId}` and `GET /api/tmdb/tv/{tmdbId}` return all of this, and any account can read them. A movie carries `releaseDates` (`cinema` and `digital` as `YYYY-MM-DD`, `region`, and `cinemaRegion` or `digitalRegion`, which is only ever `US`, when a date came from the US because your country lists none), `directors`, a show `creators` and `seasonList` (`number`, `name`, `episodes`, `airDate`), and both `cast` (up to 30, in billing order, each with the person's `id`), `crew` (the directors and writers of a movie, the creators of a show, with `id` and `job`) and `trailers`.

## People

The cast, the directors, the writers and the creators on a title page are links. The **Cast** card shows the first twelve people with their photo, name and role, and **Show all** lists the rest. The same cast card also shows on the page of a movie or show you already have. Click a name, in the cast or in the **Starring**, **Director**, **Writer** and **Creator** lines at the top, and you get that person's page.

The person page shows their photo, name, when and where they were born (and when they died, if they did), a short biography that folds up when it is long, and links to IMDb and TMDB. Below that are the movies and the TV shows they worked on, as the same cards Discover uses: most popular first, newest first among equals. A title you have shows its state and opens your page for it; any other title has the usual **Add** button. When the person has worked in more than one way, **All**, **Acting**, **Directing** and **Writing** at the top narrow the list to one kind of work (the choice is kept in the address). A long list shows 60 titles at first, with **Show more** for the next 60.

The biography is in the language you picked under **Settings > Library and files > Movie and show info**. Where TMDB has no biography in that language, the English one is shown. A person without a photo gets their initial. A person without a biography has none shown. Everything on the page comes from TMDB and is kept for six hours.

For scripts: `GET /api/tmdb/people/{id}` (any account can read it) returns `name`, `biography`, `birthday`, `deathday`, `placeOfBirth`, `photoUrl`, `imdbId`, `workKinds`, and `movies` and `shows`, each a list of Discover items with `roles` (`acting`, `directing`, `writing` or `other`) and, for acting, the `character`.

## The Add dialog

**Add** on a title opens the Add dialog: the quality profile, what to monitor, where to download from, and whether to start searching now.

- **Monitoring.** A movie is **Monitored** (searched for and downloaded) unless you change it to **Not monitored**. For a show, **Which episodes to monitor** starts on **All episodes**. The other choices are **Only episodes that haven't aired yet** and **None**. For a show already in your library, the same three choices are on its page ([library.md](./library.md)). Untick **Start searching for it now** (**Start searching for missing episodes now** for a show) to skip the first search. The box is greyed out while no indexer is set up.
- **Starting choices.** If you always untick the same things, set them once in **Settings > Finding releases > Automatic searching > When you add a title**. The three settings are **Monitor new titles by default**, **Start searching when a title is added** and **Keep looking for better versions on new titles**. The first two are on at first. The third is on for an install set up with the wizard, and off for one that was set up before it existed. They decide what the dialog starts with, so you can still change them for each title.
  - **Start searching when a title is added** also applies to albums and books. The book dialog has the **Start searching for it now** box, and adding a book from the Books page follows the setting too.
  - **Monitor new titles by default** applies to movies, shows and artists. An album or book you pick is always one you want.
  - Requests from members and import lists use their own settings.
  - In the API the settings are `library.add_monitored`, `library.add_search_now` and `library.add_keep_better` (`addMonitored`, `addSearchNow` and `addKeepBetter` in `PUT /api/settings`).
- **Keep looking for better versions after it is downloaded.** Tick it and Mediarium swaps the title for a better release when your quality profile allows it. Left off, the title stays as first downloaded. It starts from **Keep looking for better versions on new titles** under Quality. Once you tick or untick it here, this browser remembers your choice for the next titles you add. You can change it for a single title later, on its page, under **Better versions**. What counts as better, and the quality where it stops, is set per profile under **Settings > Finding releases > Quality**. The profile's own **Keep looking for better versions** switch must be on too, or nothing is replaced.

For scripts: `POST /api/movies` and `POST /api/series` take `noUpgrade`. Left out, it's `true` (better versions off). Send `false` to look for better versions. A title added by grabbing a release from a search also starts with better versions off.

## Adding many titles, and Not interested

- **Select** (the tick button at the end of the filter row, next to the Trakt list button) turns Discover into a picking mode: each poster gets **Pick**, and a bar at the top counts what you picked. **Add N titles** adds them all with the usual defaults (monitored, the default quality profile, and a search straight away). **Done** leaves picking mode.
- The **x** next to **Add** on a poster means **Not interested**: that movie or show is never shown on Discover again. **Not interested (N)** at the top lists them, each with **Show again**. In picking mode, **Not interested** does the same for everything picked. The list is shared by everyone using this Mediarium, so only administrators and accounts that may add that kind of title themselves (without asking) can change it. Scripts: `GET /api/exclusions`, `POST /api/exclusions` with `{"kind": "movie", "tmdbId": 603, "title": "Night Harbour"}`, and `DELETE /api/exclusions/{kind}/{tmdbId}`.

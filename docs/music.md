# Music

Mediarium can manage a music collection: artists, their albums and the tracks on them. It finds music with the same indexers (the sites that list releases) and downloads it with the same Usenet and torrent downloaders as your movies and shows. Music is a module you switch on. Until you do, nothing about music appears or runs.

## Switching it on

1. Decide where your music lives. Inside the container this is `/music`. If you use the recommended single `/data` folder (see [INSTALL.md](./INSTALL.md)), add this line to the `environment` section of your compose file. Then music sits beside your movies and TV, and finished downloads can be hardlinked (one file shown in two places, using no extra space):

   ```yaml
         - MUSIC_DIR=/data/music
   ```

   Or map a folder of its own, for example `- /volume1/music:/music`. You do not need a `MUSIC_DIR` line while the right side stays `/music`. The compose file in the install guide has both options as commented lines you can switch on. On a NAS, create the folder first, or Docker stops with `Bind mount failed ... does not exist`. Mediarium only uses the folder once the module is on.
2. As an administrator, open **Settings > Basics > Media types** and switch on **Music** (see [modules.md](./modules.md)). After that you can change the music folder on the **Folders** page (**Settings > Library and files**). The value in Settings wins over `MUSIC_DIR`.

In the first-run setup wizard, if you choose Music on the **Media types** step, the **Library paths** step gets a music box. It starts from `MUSIC_DIR`. If nothing is mapped at `/music` but your movies and TV share a parent folder such as `/data`, it suggests a folder inside it (for example `/data/Music`). If the folder is not mapped at all, it shows the exact compose line to add.

If you switch it off again, the music pages are hidden and automatic album searches stop. Nothing is deleted. Your artists, albums and files stay, and downloads that are already running finish.

For scripts: `PUT /api/settings` with `{"musicEnabled": true, "musicPath": "/data/music"}` switches it on. `PUT /api/modules` with `{"music": true}` does the same. `GET /api/modules` tells every signed-in account which modules are on. While the module is off, every `/api/music/...` request answers 404 `{"error": "The music module is switched off. ..."}`.

## In the app

With the module on, music shows up next to movies and TV. Basic users can browse, add artists and grab releases. Only administrators see the buttons that delete things or change settings.

![The Music tab of the Library with six artists as cards showing how many albums are downloaded](images/music-library.png)

*Library, Music tab: your artists, with how many of their albums you have.*

![An artist page with the cover, a follow switch, a quality profile picker and the albums as cards](images/music-artist.png)

*An artist page: the summary, the follow switch and quality profile, and the albums with their status.*

![Discover on the Music tab with the same filters as Movies and TV shows and a Popular this week rail of albums](images/discover-music.png)

*Discover, Music tab: the same filter row as Movies and TV shows, and the rails of popular and new albums.*

- **Library, Music tab** (`/library?kind=music`): your artists as cards with a coloured corner, how many albums you have and how many are missing. You can find an artist by name, filter by **Genre** or by followed or not (**Following**), and sort by **Recently added**, **Name A–Z** or **Most albums missing**. **Playlists** opens your playlists (see [Playlists](#playlists)). The chips filter by Complete, Partial, Waiting for a release or Nothing monitored. **Add new** opens the artist search. **Import existing** starts the collection scan (administrators). Administrators can also use **Select** to follow, stop following, set the quality profile of, or remove several artists at once (see [library.md](./library.md)). A kind that is switched off has no tab. If the tab you used last was switched off, the first tab that is on opens.
- **Artist page** (`/music/artist/{id}`): the artist with a summary (releases, downloaded, missing, the quality profile in use, monitored) and their **Albums**, **EPs** and **Singles** as cards. Each card shows the cover, year, quality and status (Waiting for a release, Downloading with a progress bar, Downloaded, Not monitored). It also has:
  - an eye button to monitor or stop monitoring the album,
  - **Search now** (or **Look for better** once downloaded),
  - **Add a download by hand** (administrators), to give the album an NZB or torrent you already have, see [Add a download by hand](activity.md#add-a-download-by-hand),
  - **Choose a release**, the list of releases found (filter it by indexer or by quality, such as FLAC or MP3 320), with the quality and the reason automation would skip a release, or a "fallback" label when only a fallback profile accepts it. You can always grab any release by hand,
  - **Details**, which opens the album across the page: **Tracks** (each track with "in library" or "missing"), **Releases**, **What happened** (the album's own activity log, newest first) and **Files** (everything in the album's folder, see below).

  The page refreshes every few seconds while it is open. **Search for N missing albums** searches every monitored album that is missing. Administrators can **Remove** the artist. The "Also delete everything on disk" option is unticked, and shows how many files and how much space the albums take. Administrators can also change two things right in the summary: **Follow this artist** (whether releases that come out later are picked up, see "Following an artist") and the artist's **Quality profile** (Default, or one of the music profiles). Basic users see both as labels. The cover on the page is the artist's picture (the cover of their first album that has one). When there is none, a music note takes its place. **More about this artist** opens the artist on MusicBrainz. Releases that are not an album, EP or single are listed under **Other releases**.
- **Discover, Music** (`/discover?kind=music`, and inside **All** while Music is on): it has the same row of filters as the Movies and TV shows tabs. To look for an artist by name, use the search box at the top of the page. Below the filters are the rails **Popular this week**, **New releases**, **Coming soon** (albums with a release date still ahead) and **Popular artists**. An album card shows the cover, title, artist, year, whether it is an album, EP or single, and an **Add** button. Artist cards show how many listens they have. Something already in your library says **In your library** and opens its artist page. Each rail has **Load more** and **Browse all**. **Browse all** opens the whole list on its own page, with pages to step through, a time choice for the popular lists (this week, month, year, all time) and the same filters.

  The filters are **Genre** (Rock also finds punk rock and hard rock), **From year**, **To year**, **Order** (Most popular, Newest first, Oldest first) and **Type** (Albums, EPs, Singles). Once you pick a filter, the rails give way to one list of everything that matches, taken from the most played albums of all time, in pages of whole rows. **Hide what I have** leaves out what is already in your library. If a list can't be shown right now, the rail says so instead of staying empty.

  **Add** opens the "Add <artist>" dialog (the same one the header search uses, see "Adding an artist"): **Follow all albums**, **Only future albums** or **Only this album** (for an album; the artist is added but nothing else is monitored), the quality profile, and whether to start searching now. For an artist already in the library, adding an album only switches that album on.
- **Header search**: with music on, the search box at the top also lists matching **Artists** under the movies and shows, each with Add or Open when already in the library. Add opens the same "Add <artist>" dialog as Discover: the choice of what to follow, **Quality profile** and a tick box to start searching now.
- **Album files**: the **Files** tab lists what's in the album's folder (songs, cover, notes) with sizes and dates. **Play** on a song opens a small player in front of the page. **View** shows the cover or a text file. **Download** saves the song on your device. Playing is direct, so it depends on your browser. MP3 and AAC/M4A play everywhere, FLAC plays in current browsers, and Apple Lossless plays only in Safari. If your browser can't play a file, the player says so. The file itself is not changed.
- **Calendar**: with music on, albums with a release date show up on the Upcoming calendar with their cover in a pink sleeve with the record peeking out (and a "Music" entry in the legend). Clicking one opens the album on its artist page.
- **Settings > Finding releases > Quality > Music** (administrators): all music profiles as cards with their formats, where they stop upgrading (highlighted), fallback and how many artists use them. **New profile** and **Edit** open the same kind of editor as for movies, scrolled into view with the cursor in the name (name, accepted qualities, the quality at which upgrading stops, upgrades on or off, and the fallback order, which you drag). **Make default** sets the profile artists without one of their own use. **Delete** asks first. Mediarium refuses to delete a profile that is the default or that artists use, and says why.
- **Upcoming, Wanted**: with more than one kind of media on, chips (All, Movies, TV shows, Music, each with its own icon) filter the list. Albums that are monitored, released and missing (or below the profile's cutoff, under Upgrades) are listed as "Artist – Album" with the cover, the profile and the last search result on hover, a **Search now** button and a link that opens the album on its artist page. The counts on the Missing and Upgrades tabs include albums.
- **Activity**: album downloads appear in the queue like movie downloads, titled "Artist – Album" with the cover and an orange edge, and with the same retry, blocklist-and-search-again and remove buttons. A failed one opens the album from the arrow. Albums still waiting for a release join the "Waiting for a release" list. Recently added and recently downloaded albums on the dashboard open their album too.
- **When MusicBrainz is busy**: to import an album, Mediarium needs its track list from MusicBrainz (the free public music database). Now and then MusicBrainz is busy, or does not answer, for a while. Mediarium then asks again with longer pauses (2 seconds, then 5, 15 and 45 seconds, then 2 minutes). It never asks faster than once a second. If there is still no answer, the download does not fail and Mediarium does not download it again. Instead:
  - The row in Activity says **Waiting for MusicBrainz** with "MusicBrainz is busy. Mediarium will try again later."
  - The files stay where they are.
  - The import is tried again every 15 minutes for up to a day. **Retry now** on the row tries the import at once.
  - If MusicBrainz still does not answer after a day, the row fails with a message saying the files are kept. **Retry** then runs only the import again, from the same files, without downloading.
  - A restart of Mediarium pauses a waiting row like any other download in progress. Press **Resume** on it.
- **Import my music collection** (`/music/import`, administrators): press **Start scanning** and follow the progress bar. It reads the folder, then looks each album up in the music database, one a second. Then you get a summary (added, already in your library, not matched, with a problem) and two lists side by side: what was added (each opens its artist) and what was not matched, with the reason and the folder. Scanning again is safe. You can leave the page while it runs. The scan shows again when you come back. **Stop the scan** ends it.

## Adding an artist

Search for the artist by name. A short description ("jazz", "UK rock band") tells artists with the same name apart. When you add one, Mediarium lists its **albums, EPs and singles**. Live albums, compilations, remixes, soundtracks and DJ mixes are left out unless you change that (see [Choosing what to show](#choosing-what-to-show)). So by default the list is the artist's own studio releases.

### Adding an album by hand

When the music database does not have an album, or has it under the wrong name, press **Can't find it? Add it by hand** under the results on the Music tab of Search. You need the permission to add titles yourself. Choose **Album**, then type the album title and the artist. You can also add the year, the type (album, EP or single), an ID of your own such as a catalogue number, and a cover picture. The cover picker only shows for people who may change covers (the **Search now and monitoring** permission). If the library has an artist of that name, the album goes to that artist. Otherwise a new artist is made. The album is monitored, searched for, downloaded and imported like any other.

Nothing is looked up for an album added by hand. There is no tracklist from the music database, so the tracks are made from the files when they arrive. They are numbered by their tags or file names, or in name order when there are none. Following the artist does not add releases for it. Its page has no "hidden by the filter" list. The schedule that refreshes artists skips it, so it keeps exactly what you typed. The same album title for the same artist is refused. For scripts: `POST /api/music/manual` with `{artist, album, year?, type?, externalId?, searchNow?}` answers `{artistId, albumId, newArtist, album}`; the ids start with `manual:`, and the artist and album payloads carry `manual: true`. The cover goes up afterwards with `POST /api/music/albums/{id}/cover` (multipart, field `file`, only for albums added by hand); it is kept in the `music-own-covers` folder in your config folder and is written into the album folder on import. When the artist is removed from the library, the covers of its albums added by hand are deleted from that folder too.

### Searching by album or song

The **Music** tab of the search page has one box. Type an artist, an album, a song or a mix such as "Gul Anuv Jain". You get one list with artists, albums and songs together, best match first. Each card has a chip that says **Artist**, **Album** or **Song**. The buttons **All** (the default), **Artists**, **Albums** and **Songs** above the list show only one kind. A song is found by its own title ("Cornfield Chase" finds the song and its album *Interstellar*).

#### One search for music

How the list is ordered:

- The words can be in any order and in the title or the artist, so "Gul Anuv Jain" finds the song *Gul* by Anuv Jain, and "jain anuv" finds the artist Anuv Jain. Capitals and accents do not matter, and a word a letter or two off ("Jian") still counts, a little less than the right spelling.
- An exact name comes before a name that only starts with what you typed, and that before names with more words around it. "(Deluxe Edition)" and other brackets are not counted as extra words.
- Studio albums come before EPs, and those before singles. Compilations, remixes, live albums and bootlegs are pushed down, unless you typed "live" yourself.
- A film or show name leads to its soundtrack: "Interstellar" puts *Interstellar (Original Motion Picture Soundtrack)* above singles and bands that share the name.
- A song that sits on several releases is one card, on its studio album (or its soundtrack). A song that is on many releases counts as better known.
- The score the music database gives each match is part of the order too.

The three searches (artists, albums, songs) run at the same time. If one of them cannot answer because the music database is slow or busy, the other two still show, with a note that some results may be missing. The same words typed again give the same list straight away. When a search fails, Mediarium tries it once more before it shows an error.

**Add** on an artist or an album opens the same dialog as everywhere else (**Only this album** is picked for an album). For an album, **Songs on this album** in that dialog opens the track list, so you can see what you are adding. A soundtrack or compilation that isn't one of the artist's own albums is added to that artist all the same, as a wanted album.

#### Adding just one song

A song card has two buttons: **Add the whole album** and **Add only this song**. Mediarium works in albums, so it adds a song by adding its album, and the artist if you do not have them yet. With **Add only this song**:

- The album is searched for and downloaded as a whole, like any album. Nothing about the search or the quality profile changes.
- Only the song you picked is **wanted**. When the download is imported, the track with that name goes into your music folder. Capitals, accents and brackets such as "(Remastered)" or "(feat. ...)" do not matter. The other tracks are left out: they stay in the download folder and are cleaned up with it. The album is then **downloaded** and is not listed as missing anything.
- If no track on the album has the song's name (the music database spells it differently), nothing is left out and the whole album is imported. So you are never left with nothing. The album's log says how many tracks are wanted.
- If the release you pick has no file for that song, Mediarium treats it like any release that does not match the album. It is blocklisted and the next one is tried.
- The **Tracks** tab of the album says "Added for one song" and shows **not wanted** on the other tracks. Press **not wanted** on a track to want it after all, or **Want the whole album** to bring all of them back, then use **Search for missing tracks** to download what is missing.
- The song buttons are for an album you don't have yet. For an artist you already have, only that album and that song are added.

Every album that is added in the usual way, and every album you already have, keeps all tracks wanted. A request from an account that has to ask carries the song along. The request reads "Artist – Album (only “Song”)".

Scripts: `GET /api/music/search?type=all&q=` answers `{items: [{kind, rank, name, mbid, title, artistName, artistMbid, type, releaseDate, coverUrl, inLibrary, artistId, albumId, song, soundtrack, ...}], note}` with `kind` artist, album or song (for a song, `title` is its album and `mbid` the album's id). `type=album` and `type=song` answer as before, and the search without `type` still answers the plain list of artists (#143, SanketBaraiya). `POST /api/music/artists` takes `song` with `albumMbid`; `POST /api/music/artists/{id}/albums` takes `song`; `PUT /api/music/albums/{id}/monitored` takes `song` (an empty one wants every track again); `PUT /api/music/tracks/{id}/monitored` switches one track.

The Add dialog is the same everywhere you can add an artist (Discover and the header search), with these choices:

| Choice | What is monitored |
|---|---|
| **Follow all albums** (default) | every album, EP and single, and new releases as they come out |
| **Only future albums** | releases that are not out yet (and new ones, once they are found) |
| **Just add the artist** | nothing: the artist is listed, you pick albums yourself |
| **Only this album** (when you add from an album) | that one album; nothing else is monitored |

You can switch any album on or off later. Each album has its own switch. Only albums that are monitored and already released are searched for automatically. Basic users can add artists and albums and grab releases, as with movies. Only administrators can remove an artist.

Adding a large discography can take a few seconds, because the music database allows only about one lookup a second. Mediarium remembers answers for a few hours. [Sources](#sources) lists where the data comes from.

## Choosing what to show

By default an artist's page lists albums, EPs and singles. It leaves out every release that has a secondary type (live, remix, compilation and so on). You can change that for the whole library under **Settings > Finding releases > Quality**, in the card **Music: what to show**. You can also change it for one artist on that artist's page. Changes are saved as you make them.

- **Release types to show**: Albums, EPs and Singles. At least one has to stay on.
- **Kinds to hide**: Live, Remix, Compilation, DJ-mix, Soundtrack, Demo, Mixtape/Street, Spokenword, Interview, Audiobook, Audio drama and Other (any kind the music database adds later). A release is hidden when any of its kinds is ticked. Everything is ticked by default, which is what Mediarium always did. Untick **Live** to list live albums.
- **Hide bootleg-only releases**: off by default. The music database has no status for a release group itself, only for the releases inside it. So a group that only exists as a bootleg (an unofficial recording) is listed like any other album. With this on, Mediarium asks about each group once. It makes one request for an official release, and a second only when there is none. It then leaves out the groups whose releases are all bootlegs, promotions or pseudo-releases. A group with no release at all (an announced album) is kept. The questions go out one a second in the background, so the page opens at once. Releases that have not been checked yet stay visible until they have. The answers are kept in the database for about six months. Each release it has to check costs one or two requests, so a long discography takes a few minutes the first time.
- **Official studio releases only** is a one-click preset: albums only, every kind hidden, bootleg-only releases hidden. **Back to the defaults** undoes it.

Your choice decides what **following an artist** adds. A new artist gets the releases that pass, and the check that runs every 12 hours only adds new releases that pass. It never removes or unmonitors an album that is already in the library, whatever you change. If you widen the choice (say you allow EPs), the next check adds the EPs that were left out before. Saving an artist's own choice starts that check at once.

On an artist's page, administrators see the chips **Show: Albums EPs Singles** and a folded **More filters** with the same checkboxes as the settings card, plus **Use the library setting** (the default for every artist). Under them, a line says what the choice leaves out of the artist's page on the music database, for example "3 hidden: 2 live, 1 bootleg". **Show them** lists those releases for this visit, and **Add to library** adds one by hand.

The same choice also applies to the albums you already have. An album in your library that the choice leaves out, and that has no files yet, is left out of the list. A second line says so ("3 in your library are hidden by this filter") with its own **Show them** / **Hide them again** button. An album with files always stays in the list. A filter only changes what the page shows. It never deletes, unmonitors or changes an album, so showing a type again brings its albums straight back. Nothing is hidden without being counted.

## How albums are found

Mediarium searches your indexers for **"Artist Album"** in the audio categories (3000 audio, 3010 MP3, 3040 lossless, 3050 other). For every result it reads the release name: artist, album, year, format (FLAC, ALAC, MP3, AAC), bitrate (320, V0, 256, 192), bit depth (16 or 24 bit) and source (WEB, CD, vinyl). It understands both common naming styles:

- `Artist - Album (2020) [FLAC 24bit-96kHz]`
- `Artist_Name-Album_Title-(CAT001)-WEB-2020-GROUP`

A release is skipped when it is:

- another artist or another album
- a discography or collection instead of one album
- dated before the album came out (a later year is fine, because that is a reissue or remaster)
- blocklisted (for every title, or for this album only)
- of a quality the album's profile does not take

Mediarium checks the blocklist again at the moment an automatic search starts a download. So a release you blocklisted while a search was running is not taken.

Umlauts count the same either way. "Björk" and "Bjoerk", "Die Ärzte" and "Die Aerzte", "für" and "fuer" are one name, and an album with umlauts is searched under both spellings. A scene name (the compact style release groups use) that keeps spaces inside the names and uses only dashes between the fields (`Artist-Album Name-16BIT-44-KHZ-WEB-FLAC-2024-GROUP`) is read as artist and album too. An artist with a dash in the name (AC-DC, Jay-Z, Blink-182) is still recognised in such a name.

The album's page shows every result with these reasons (interactive search). It has a box to search for other words, and a **Searches used** part that lists the words sent to each indexer. The album's activity log records each automatic search: how many releases were found, how many were acceptable, why the others were not, and which one was picked.

Wanted albums are searched on the same schedule as movies and shows (see [Automatic searching](./quality-profiles.md#automatic-searching)), at most 25 albums per run. If the wanted list is longer, the next runs work through the rest.

### Following an artist

An artist is either **followed** or not (`monitored` on the artist). Following decides one thing: whether releases that come out **later** are picked up. While the music module is on, Mediarium checks the releases of each followed artist every 12 hours. A new album is added and monitored, so it is searched for as soon as it is out. An announced album that now has a release date gets that date. If you unfollow an artist, this stops. **It never changes the monitored switch of any album already listed.** Those switches still decide, one album at a time, what is searched for. So the monitored albums of an unfollowed artist are still wanted.

Administrators can change it, and the quality profile, with `PUT /api/music/artists/{id}` and `{monitored?: bool, profileId?: number, filter?: {types, hideSecondary, hideBootlegs}, useLibraryFilter?: bool, folderName?: string}` (`profileId` 0 puts the artist back on the default profile; a field left out changes nothing). `filter` is this artist's own choice of what to list and add (see [Choosing what to show](#choosing-what-to-show)) and `useLibraryFilter: true` takes it back. The answer is the artist with its albums, like `GET /api/music/artists/{id}`.

## Quality

Music has its own quality ladder, worst to best: **MP3-192, MP3-256, AAC-256, MP3-320/V0, FLAC, FLAC 24bit**. ALAC (Apple Lossless) counts as FLAC. A release name that says nothing about the format is "Unknown" and is not taken automatically. An MP3 release that names no bitrate counts as MP3-192. Once files are on disk, Mediarium reads their quality from the files themselves (see below), not from the release name.

Two profiles are built in:

| Profile | Takes | Stops upgrading at |
|---|---|---|
| **Lossy (MP3 320)** (default) | MP3 320/V0, AAC 256 | MP3-320/V0 |
| **Lossless (FLAC)** | FLAC, FLAC 24bit; falls back to *Lossy* when no lossless release exists | FLAC |

Upgrades are off in both, so an album is downloaded once and left alone. "Stops upgrading at" is where a profile stops if you switch upgrades on (**Settings > Finding releases > Quality > Music**, *Keep looking for better versions after it is downloaded*). If an album is only there because of a fallback profile, it is still replaced when a release the main profile accepts appears. That happens with upgrades on or off.

MP3 is the default because it is the most common format. With the Lossless profile, an album that is only available as MP3 320 is downloaded as MP3 (a fallback), and replaced as soon as a FLAC release turns up. New installs start with this order. Profiles and the default you already chose are not changed, and they keep the upgrade setting they were saved with. 24-bit FLAC is taken when it is the best release found, but Mediarium does not hunt for it, because those files are several times larger.

## Where files go

After the download is repaired and unpacked (as for movies), Mediarium finds the audio files (`.flac`, `.mp3`, `.m4a`, `.aac`, `.ogg`, `.opus`, `.alac`), and matches them to the album's tracklist from the metadata service. It then puts them in place like this:

```
<music folder>/<Artist>/<Album> (<Year>)/01 - Title.flac        one disc
<music folder>/<Artist>/<Album> (<Year>)/2-01 - Title.flac      albums with several discs
<music folder>/<Artist>/<Single> [Single] (<Year>)/01 - Title.flac   singles (and `[EP]` for EPs)
```

Plex, Jellyfin and Navidrome all read this layout.

- A name too long for a folder is shortened, and the year is kept.
- Two artists with the same name get the second one's disambiguation or the start of its id after the name (`Blue Ruin (US punk)`).
- You can name an artist's folder yourself. See "Giving an artist its own folder" below.
- A new single or EP always gets `[Single]` or `[EP]` after the title (`Sinnerman [Single] (1965)`). This makes it easy to tell from the album of the same name, and their files never end up in one folder. Albums have no tag.
- Only imports from now on are named this way. Folders that already exist keep their names, and a single imported earlier stays where it is.
- Files are hardlinked from the downloads folder when both are on the same disk (no extra space). Otherwise they are copied.
- `cover.jpg` and `folder.jpg` (or `.png`, or `.webp`) are kept beside the tracks. Other files (`.nfo`, `.log`, `.cue`) are not copied.

Files are matched by disc and track number first (from the file name, or a `CD1`/`Disc 2` folder), then by title, then by number alone. If none of a release's files can be matched, the release is blocklisted as bad and the next-best one is tried, as for movies. The album's activity lists the tracks the release does not have and the extra files it has. When an album is upgraded (MP3 to FLAC), the old files are removed once the new ones are in place.

### Your own profiles

Administrators can make, change and delete music profiles, and choose which one is the default (the one artists use when they have none of their own; the built-in Lossy (MP3 320) until you change it). A profile has:

- a name
- the qualities it accepts
- a **cutoff**: once an album reaches it, Mediarium stops searching for upgrades
- a setting for whether upgrades are allowed at all
- an optional **fallback chain**: other profiles that are tried, in order, when nothing the profile accepts can be found

The rules are the same as for movie and TV profiles. The name must be unique, at least one quality must be picked, and the cutoff must be one of them. You can't delete a profile that is the default or that an artist uses, and the answer says which. Only a profile's own fallback list is followed.

`POST /api/music/profiles`, `PUT /api/music/profiles/{id}` and `DELETE /api/music/profiles/{id}` take and return `{id, name, allowed[], cutoff, upgradeAllowed, fallback[], default, inUse}` (`GET /api/music/tiers` lists the qualities to pick from, worst to best). The default is chosen with `musicDefaultProfileId` in `PUT /api/settings` (stored as `music.default_profile_id`).

### Tags and real quality

Mediarium reads the tags inside audio files (ID3, Vorbis comments, MP4) with the [dhowden/tag](https://github.com/dhowden/tag) library. It reads the title, artist, album artist, album, track and disc number, year, and whether a picture is embedded. **It only reads. Your files and their tags are never rewritten.** After a download, the tags identify each file first (track and disc number, title). Then the file and folder names fill in what the tags lack.

Mediarium reads the quality from the file headers, so it is what the files really are, not what the release was called:

| Format | How it is rated |
|---|---|
| FLAC | 16 bit is **FLAC**, 24 bit is **FLAC 24bit** |
| Apple Lossless (`.m4a`) | the same, from the bit depth stored in the file |
| MP3, constant bitrate | 320 kbit/s is **MP3-320/V0**, 256 is **MP3-256**, less is **MP3-192** |
| MP3, variable bitrate | by the average bitrate: about 220 kbit/s and up (LAME V0 averages 220 to 260) is **MP3-320/V0**, 190 and up **MP3-256**, less **MP3-192** |
| AAC (`.m4a`, `.aac`) | 224 kbit/s and up is **AAC-256**, less ranks with the lowest MP3 |
| Ogg Vorbis and Opus | a rough guide from the average bitrate, on the MP3 steps |

An album is rated by its weakest file, so one MP3 among FLAC files makes it MP3. A file whose header can't be read is left out of the count. When no header can be read, the album is **Unknown**, which automation never upgrades.

## Files and playing tracks

`GET /api/music/albums/{id}/files` (any account) lists the files in an album's folder like the movie and show file listings: `{folder, files: [{path, size, modified, kind, main, trackId}]}`. `folder` is relative to the music folder (never the full path on the server), `kind` is `audio`, `image`, `nfo`, `subtitle` or `other`, and a track's file has `main: true` and its `trackId`. An album that isn't on disk yet has an empty listing.

`GET /api/files/stream?album={id}&path=<relative path>` sends one of those files as it is. It supports range requests (so a browser can seek), and it sends an audio file with its own type: `audio/flac`, `audio/mpeg` (MP3), `audio/mp4` (M4A, ALAC), `audio/aac`, `audio/ogg` and `audio/opus`. The cover and text files preview as they do for movies, and everything else is refused. Every answer keeps the `nosniff`, `Content-Security-Policy: sandbox` and inline `Content-Disposition` headers. Only files inside the album's folder, which must lie inside the music folder, can be reached: no `../`, no absolute paths, no symbolic links leading out. Whether a browser can play a format is up to the browser (MP3 and AAC/M4A play everywhere, FLAC in current browsers, ALAC only in Safari). Playing is refused while the music module is off.

## Playing music in Mediarium

On an artist page, **Play** on a downloaded album starts it from the first track. The play button next to a track starts the album from there. **Play** and **Shuffle** at the top of the page queue everything of that artist that is in your library, newest album first. Every artist card in the music Library has a **Play** button too.

A bar appears at the bottom of the window with the cover, the title, previous and next, a seek bar, shuffle, repeat (the whole queue, or one track), a volume slider and a close button. The music keeps playing while you move to other pages. The media keys, headphone buttons and lock screen work too (the browser decides how much of that it shows). The volume is remembered in your browser.

The button next to the volume (**Open the player in its own window**) moves the music to a small window of its own, like the audiobook player. It has the cover, the controls and the queue, which carries on from where it was. **Back to the app** in that window gives the music back to the bar. If you start something new in the app, it takes over from the window. If no window opens, allow pop-ups for the site.

Which formats play depends on the browser, as described above. When a track can't be played, the bar says so and moves on to the next one after a couple of seconds.

`GET /api/music/tracks/{id}/play` (any account) sends a track's file with range support, so seeking works. It answers 404 for a track that isn't on disk, and only files inside the music folder can be reached.

## Queue, playlists, lyrics and scrobbling

Besides play, previous, next, seek, shuffle, repeat and the volume, the player bar has a **Queue** button, a **Lyrics** button and a **Player settings** button. Each opens a panel above the bar.

### The queue

The **Queue** button opens the list of what is coming. The track that is playing is highlighted. Click a track to play it, drag a track by its dots to move it (or use the arrows on the right, which also work on a phone), and press the cross to remove it. **Clear** removes everything except the track that is playing.

The **...** menu on a track, an album or an artist has **Play next** (right after the track that is playing) and **Add to queue** (at the end). **Save as playlist** in the queue panel puts the whole queue on a playlist.

The queue is saved on the device you use, in the browser's own storage. A reload or a new visit brings it back, paused, at the place you left it. It is not shared between your devices. If the music module is switched off, the saved queue is dropped.

### Playlists

Open **Library > Music > Playlists** (`/music/playlists`). A playlist belongs to the account that made it and is private by default. If you switch on **Share with everyone**, everyone on the server can see and play it, but only you can change or delete it.

- **New playlist** makes an empty one. From the **...** menu on a track, an album or an artist, **Add to playlist** puts it on an existing list or on a new one. An album adds the tracks you have, in track order. For an artist the menu says **Add top tracks to a playlist**. It adds up to 20 of their tracks, the most played first. The order comes from ListenBrainz (a free service that counts listens), and only tracks you own are used. If ListenBrainz can't be reached, or knows none of them, you get their tracks starting from the newest album.
- On a playlist you can play it, shuffle it, add it to the queue, rename it, drag tracks into another order, remove tracks, and delete the list. A track you do not have a file for yet stays on the list, greyed out, and is skipped when playing. The same track can be on a list more than once. A list holds up to 5000 tracks.
- If an album is removed from the library, its tracks leave the playlists. Deleting an account deletes its playlists.

### Lyrics

The **Lyrics** button shows the words of the song. If the lyrics have times, the line being sung is highlighted and follows the song, and a click on a line jumps to it. Without times you get the plain words. Mediarium looks in this order:

1. A `.lrc` file with the same name as the audio file, next to it (`01 - Song.flac` and `01 - Song.lrc`).
2. The lyrics written in the file's tags (ID3 lyrics, Vorbis `LYRICS`, `UNSYNCEDLYRICS` or `SYNCEDLYRICS`, MP4 lyrics). Text that has `[mm:ss.xx]` times counts as synced.
3. [LRCLIB](https://lrclib.net), a free lyrics service. Mediarium sends it the title, artist, album and length of the track, and says who it is in the User-Agent. The answer is kept in the database, so Mediarium asks about a track once. If the service had nothing for a track, Mediarium asks again after 30 days. If the service can't be reached, nothing is remembered and the next look tries again.

Synced lyrics win over plain ones: if a file only has plain words and LRCLIB has them with times, you get the timed version. Your files are only read, never changed.

An administrator can stop the online lookup in the player's settings (**Settings** tab of the player panel, **Look up lyrics online**). It is on until you switch it off. It only happens when someone opens the lyrics of a track that has none of its own. `GET /api/music/player-settings` (any account) and `PUT /api/music/player-settings` with `{"lyricsOnline": false}` (administrators) do the same.

### Crossfade, gapless and ReplayGain

These are in the **Settings** tab of the player panel and are kept on the device, in the browser.

- **Gapless.** While a track plays, the next one is already loaded in a second audio element. The player starts it just before the first one ends. A gap of a few milliseconds is possible. Seeking, skipping and loading a new track work as always.
- **Crossfade** (0 to 12 seconds, off by default). The end of one track fades out while the next fades in. Tracks of the same album follow each other without a fade, because live albums and mixes are made to run on. A short track never gives up more than 40% of itself. If you skip with a button, it is always a clean cut.
- **Even out the volume (ReplayGain)**: off, by track or by album. It is off by default. The player reads the `REPLAYGAIN_TRACK_GAIN`, `REPLAYGAIN_ALBUM_GAIN` and the peak tags (and Opus `R128_*` tags) and turns the track up or down to match. A track is never turned up so far that it would clip (distort). If the loudest sample would pass full scale, the boost is held back. A boost is refused altogether when the file has no peak tag. A file without the tags plays as it is, and "by album" uses the track gain for a file that only has that. Mediarium does not measure or write these tags.

Crossfade and ReplayGain use the browser's Web Audio. It is only switched on when one of them is. With both off, playback uses the plain audio element. **Safari on iPhone and iPad:** it ignores the volume of an audio element. It also has bugs where Web Audio goes quiet when the screen is locked. So on those devices, crossfade and ReplayGain may stop working while the screen is locked, and the volume slider is hidden (use the buttons on the side). Gapless also needs the page's code to run when a track ends, which a locked iPhone does not always allow. The lock screen and headphone controls (previous, next, play, pause, seek) still work through the media session.

`GET /api/music/tracks/{id}/gain` (any account that may play) answers `{trackGain, trackPeak, albumGain, albumPeak}` in dB and as a plain number, with `null` for what the file doesn't have.

### Sending your plays to ListenBrainz

Each account can send what it plays to its own [ListenBrainz](https://listenbrainz.org) account. Go to **Settings > People and access > Linked services > ListenBrainz**. Copy your user token from listenbrainz.org/settings, paste it and press **Connect**. Mediarium asks ListenBrainz whether the token is good before it keeps it. The token is stored encrypted, belongs to your account, is never shown again and is never written to the log. **Send my plays to ListenBrainz** switches sending on and off without losing the token. **Disconnect** forgets the token.

- When a track starts, ListenBrainz is told what is playing now.
- A track counts as a listen once you have heard half of it or four minutes, whichever is less. Seeking ahead does not count as listening. It is sent with the time it started.
- Mediarium looks the track up in its own library, so the title, artist, album, length, track number and the MusicBrainz ids of the artist and album come from there.
- If ListenBrainz can't be reached, or asks for fewer requests, Mediarium keeps the plays (up to 500 per account) and sends them together, oldest first, with the next one. If ListenBrainz stops accepting the token, sending is switched off and the profile says why until you paste the token again.

Last.fm isn't supported.

`GET`, `PUT` and `DELETE /api/music/listenbrainz` read, change and remove your own connection (`{token?, enabled?}`; the answer is `{connected, user?, enabled, lastError?, submitted, pending}` and never has the token). `POST /api/music/listenbrainz/playing` with `{trackId}` and `POST /api/music/listenbrainz/listen` with `{trackId, listenedAt}` (Unix seconds) are what the player calls.

## Dashboard

`GET /api/dashboard` (any account) has a `library.music` block, `{artists, albums, downloaded, missing}`. It is counted from your library whether or not the music module is switched on (zeros when there is nothing). `missing` counts albums that are neither downloaded nor downloading. The other fields are unchanged.

## Calendar

Albums appear on the calendar (`GET /api/calendar`, entries with `kind: "album"`) while the music module is on: monitored albums that come out within the same window as episodes, 30 days back and 120 days ahead. Only albums with a full release date can be placed on a day, so an album that's only dated to a year isn't shown. An entry is `{kind: "album", id, albumId, artistId, title: "Artist — Album", subtitle: "Album"|"EP"|"Single", releaseDate, status}`. Movies and episodes are unchanged.

## Media servers

After an album is imported, Mediarium asks Plex, Jellyfin and Emby to scan its folder. It uses the same short wait, path mapping and settings as for movies and shows ([media-servers.md](./media-servers.md)). Albums found by scanning an existing folder are not announced, because the files were already there. Point your media server's music library at the same folder as Mediarium's music folder.

## Discover

The Music option on Discover also lists what is popular, what came out lately and what is coming. The lists come from a free public service that needs no account or key. Mediarium keeps them in memory for an hour, so many people can open the page without asking again. Every account can use them. Like every music route, they answer 404 while the module is off.

`GET /api/music/discover` takes:

| Query | Values | Meaning |
|---|---|---|
| `list` | `popular` (default), `new`, `upcoming` | `popular`: the most listened-to releases over `range`. `new`: released in the last 14 days, newest first. `upcoming`: dated after today, up to 90 days ahead, soonest first. |
| `type` | `all` (default), `album`, `ep`, `single` | Only that kind of release. Live albums, compilations, remixes and other odd releases are left out, as they are when an artist is added. |
| `range` | `week` (default), `month`, `year`, `all_time` | Only for `popular`. |
| `genre` | a genre name, case-insensitive | Only releases with a tag that is that genre or a kind of it (`rock` finds `punk rock`). A list whose releases carry no tags at all cannot be filtered, so the genre is then ignored. |
| `yearFrom`, `yearTo` | a four digit year | Only releases from that year on, and up to that year. A release with no known date is left out when either is given. |
| `sort` | `popular` (default), `newest`, `oldest` | `popular` keeps the order of the list. The other two order by release date; releases with no date come last. |
| `page`, `pageSize` | 1.., 24 (at most 100) | Paging. |

It answers `{page, totalPages, items, note?}` where each item is `{mbid, title, type, artistName, artistMbid, releaseDate, genres, coverUrl, inLibrary, artistId?, albumId?}`. `mbid` is the release group id, `type` is `album`, `ep` or `single`, `genres` is a list of up to four names (empty when there are none), and `releaseDate` is `YYYY-MM-DD` (or a shorter date, or empty, when only that is known). `inLibrary` is true when that album is already in your library (then `albumId` and `artistId` are set and `coverUrl` is the album's own cover). `artistId` alone means you have the artist but not that release. `totalPages` is at least 1, and a page past the end has no items. If the lists can't be reached the answer is still 200 with `items: []` and `note: "The list is not available right now. Try again later."`.

`GET /api/music/discover/artists?range=week|month|year|all_time&page=&pageSize=` lists the most listened-to artists as `{page, totalPages, items: [{mbid, name, listenCount, inLibrary, artistId?, coverUrl?}], note?}` (`coverUrl` is only there for artists you have). Add one with `POST /api/music/artists` and its `mbid`.

Covers on these lists never come from an outside host. `coverUrl` is `/api/music/covers/release-group/{mbid}` (any account), which fetches the front cover of that release group once, keeps it in the `music-covers` folder and serves it like the album covers below. A release group without cover art answers a plain 404.

### The page of an album you don't have yet

A card on the Music tab of Discover opens a page of its own. It shows the cover, the artist, the year and genres, the full tracklist with lengths, and an **Add to library** button (**Add early** for an album that is not out yet). A **YouTube** button, and a small play button on each track, open a YouTube search for the album or the song in a new tab, so you can hear it before you add it. YouTube sees that visit. An album already in your library opens at its place on the artist page instead. The tracklist and genres come from the music database. If it can't be reached, the page says the tracklist is not available right now, and **Add** still works. For scripts: `GET /api/music/preview/{mbid}` (any account; `mbid` is the release group id) answers the card's fields plus `tracks: [{disc, position, title, lengthMs?}]`. The covers of a Discover page are fetched in the background as soon as the list is built, a few at a time, so they are usually ready before the page asks for them.

## Cover art

Covers are the 500 pixel front cover of the album. Mediarium fetches each one **once** and keeps it in the `music-covers` folder inside your config folder. So the app never loads images from an outside site, and your browser only talks to Mediarium. `GET /api/music/albums/{id}/cover` and `GET /api/music/artists/{id}/cover` (any account) serve the image with cache headers so browsers keep it for a day, and with an `ETag`, so a browser that asks again gets a short "not modified" answer. An artist's picture is the cover of its first album that has one.

### Thumbnails

The artist and album grids do not need a 500 pixel cover (or a 3000 pixel scan from your album folder), so they ask for a small one. Add `?size=thumb` to any cover address, for example `/api/music/artists/12/cover?size=thumb`. The first time a thumbnail is asked for, Mediarium makes a JPEG of at most 256 by 256 pixels at quality 70 (a few kilobytes). It keeps it in the same `music-covers` folder as `thumb-<hash>.img` and serves that from then on. Browsers keep a thumbnail for three days and ask again with its `ETag`. Without `?size=thumb` you still get the full picture. A picture that can't be shrunk is sent as it is. Mediarium makes a thumbnail from the picture it belongs to, so when you replace a `cover.jpg`, the new thumbnail follows by itself. It never touches the cover files in your album folders. There is no setting for this. A thumbnail costs a few kilobytes, and Mediarium only makes one for a cover that is shown.

Looking for and shrinking covers is gentle on large libraries:

- Many requests for the same cover (or the same artist) share one download. At most four downloads from the archive or resizes run at the same time, and the rest wait their turn. A download carries on even when the browser has already moved on, so the cover is there next time.
- Mediarium remembers an artist whose albums have no cover for three hours. An album or artist without a cover tells the browser not to ask again for half an hour. A cover that is found is remembered for ten minutes. When the archive can't be reached, the answer is kept for a minute only, and the cover is tried again after that. Importing an album forgets what was remembered for its artist.
- A cover already in an album folder is found with one look at the folder, not one per file name.
- The cache keeps up to 20,000 covers and 60,000 thumbnails, the oldest first. The small "no cover" notes are not counted and expire after a day. A cover that is in use is marked as used every few days, so the ones you look at stay.

To clear the thumbnails (they come back by themselves), delete the files starting with `thumb-` in the `music-covers` folder. To start over completely, delete the whole `music-covers` folder. Covers are fetched again as they are shown. Nothing in your music folders is touched.

If there is no cover, the answer is a plain 404, and Mediarium does not look again for a day.

When an album is imported after a download and its folder has no `cover.jpg`, `folder.jpg` or `cover.png`, Mediarium saves the cover there as `cover.jpg` (`cover.png` for a PNG), so Plex, Jellyfin and Navidrome show it too. **An existing cover is never replaced**, and a cover file already in the album folder is also what the cover routes serve. Scanning an existing collection writes nothing into your folders.

### Giving an artist its own folder

By default an artist's folder is named after the artist. Two artists can have the same name (two bands called Ankor, say), and then they would share one folder. To keep them apart, an administrator can set a **folder name** on the artist's page, under **Folder on disk**. Type a name such as `Ankor (Death Metal)` and press **Save folder name**. The page shows the full folder that new downloads will go to. Leave the field empty to go back to the artist's name.

- When you add an artist whose name is already in your library, and the music database gives a note to tell the two apart (the disambiguation), the new artist starts with the folder name `Name (note)`. The artist that was there first keeps its folder. If there is no note, nothing changes, and the album folders are told apart as described above.
- A folder name can't contain `/` or `\`, and can't be `.` or `..`. Characters that are not allowed in a folder name are cleaned the same way as in other folder names.
- Saving a folder name **does not move any file**. Albums that are already in your library stay where they are. The new name is used for downloads and imports from now on.
- When you scan an existing collection (see below), a folder whose name is an artist's folder name (capital letters do not matter) is matched to that artist first, before the name is looked up. So a folder you named `Ankor (Death Metal)` by hand is attached to the right Ankor.

## Importing an existing collection

If your music is already in the music folder as `Artist/Album/tracks` (a year in the album folder name helps: `Album (1997)`, `1997 - Album`), an administrator can have Mediarium find it. `POST /api/music/import/scan` reads the folder in the background and looks every artist and album up in the music database by name (and year). It registers what matches **where it is**. No file is moved, renamed or changed.

- A folder whose name is an artist's own folder name (see "Giving an artist its own folder") belongs to that artist, whatever the tags say.
- A matched artist is added to the library with its albums, EPs and singles. Only the albums found in your folder are monitored, so nothing else starts to download.
- A matched album is marked downloaded, its folder recorded and each track linked to its file.
- The tags of the files say who and what an album is (the artist, album and year that most of its files agree on), so a folder with a wrong or odd name is still found. Folder names are used when the files have no tags, and as a second try when the tags find nothing in the music database.
- The quality is read from the files (see "Tags and real quality"). It is **Unknown** only when no file's header can be read. Automation leaves an Unknown album alone, so it is never swapped for a better release behind your back. Choose the album and search by hand if you want an upgrade.
- What does not match is reported, with the reason: no artist of that name in the music database, no album of that name among the artist's albums, or audio files loose in an artist folder (put them in an album folder).
- Scanning again is safe. Albums already registered are reported as "already in your library".
- When an album, an EP and a single share a name and a year (AC/DC "Back in Black", Roxette "Joyride"), the folder goes to the album, or to the single when it holds only one or two audio files. A folder that an older version linked to the single is moved to the album by scanning again, and the single goes back to wanted.
- A damaged file can't hold the scan up. Reading one file's tags stops after 5 seconds or 16 MB, and the file is then matched by its name. The album gets a note saying how many files that happened to (a truncated or zero-filled FLAC is the usual cause), and the log names each file.
- The scan keeps running when you leave the page. When you come back, it shows the scan again, with the folder it is on now. **Stop the scan** ends it. What it had already added stays in your library. A scan that makes no progress for 10 minutes is replaced when you start a new one.

`GET /api/music/import/scan/{id}` answers `{id, root, phase: "scanning"|"matching"|"done"|"failed"|"stopped", done, total, current, summary: {artists, albums, imported, already, unmatched, failed}, results: [{artist, album, folder, files, status: "imported"|"already"|"unmatched"|"failed", message, note, artistId, albumId, quality, tracks}], error?}`. `GET /api/music/import/scan` answers the latest scan the same way (`{"id": ""}` when none has run since the server started), and `DELETE /api/music/import/scan/{id}` stops a running one. Starting a scan while one is running returns the running one.

## Rescanning an album's folder and deleting a file

The import above skips albums that are already in your library. Sometimes you change an album's folder by hand: you copy in the missing tracks, replace a damaged file, or remove one. In that case, press **Rescan album folder** on the album's card (administrators only). Mediarium reads the audio files in the album's folder again and matches them to the album's tracks the same way the import and a download do: by the tags, the track numbers and the titles. Then:

- A track that now has a file is linked to it, where the file lies. Nothing is moved, renamed or deleted.
- A track whose file is gone from the folder loses its link.
- The album's quality is read from the files again (the lowest one among them), and the album's status follows: **downloaded** while at least one track has a file, **missing** (wanted again, if it is monitored) when no audio file is left.
- Files that fit no track are counted and left alone.

The card then says how many tracks have a file, which ones are missing, and the quality. If the album is still incomplete and monitored, the card says so and offers **Search for missing tracks**. It searches right away and accepts any release your profile allows, not only an upgrade over what is there. If the album is not monitored, the card says that Mediarium will not look for the rest. Automatic searches do not go looking for albums that are only partly there. Use that button, or **Choose a release**, when you want the rest.

In the album's **Files** tab, **Delete file** (administrators only) asks first and then removes that one file from the album's folder. The file goes to the recycle bin when that is on, and is deleted for good otherwise. You can only remove a file inside the album's folder, which must lie inside the music folder. No `../`, no absolute paths and no link leading out are allowed. The track that used the file loses its link. The album's quality and status are worked out again (the album is wanted again when no audio file is left), and the card says what is left. You can't delete a file while its album is downloading.

`POST /api/music/albums/{id}/rescan` and `DELETE /api/music/albums/{id}/files?path=<relative path>` (both administrators only) answer with `{status, quality, folder, files, tracks, matched, linked, dropped, extra, complete, missingTitles, monitored}`; the deletion also has `deleted` (the path) and `trashed`. `matched` is the number of tracks with a file, `linked` how many of them this rescan linked, `dropped` how many links it removed because the file is gone, `extra` the files that fit no track, and `missingTitles` the first 25 tracks without a file. A rescan of an album that is downloading answers 409.

## Removing an artist

Removing an artist (administrators) always cancels its downloads and deletes their files in the downloads folder. With **Delete files** its album folders in the music folder go too, and the artist folder once it is empty. Nothing outside the music folder is ever deleted.

## Sources

Album, artist and release information, cover art, and the popular and new-release lists on Discover all come from free public music services. These services ask apps to make at most one request per second and to say who they are. Mediarium does both. Lyrics are looked up on [LRCLIB](https://lrclib.net) (see "Lyrics"), and ListenBrainz also receives your plays if you connect it. The services are named and credited on the **About and credits** page in the app and in [LEGAL.md](./LEGAL.md).

## API

| Method | Path | Body / query | Answer |
|---|---|---|---|
| GET | `/api/music/search?q=` | | `[{mbid, name, sortName, disambiguation, type, country, score, artistId}]` (`artistId` 0 when not added); `&type=all` answers `{items, note}` with artists, albums and songs ranked together |
| GET | `/api/music/discover?list=&type=&range=&genre=&yearFrom=&yearTo=&sort=&page=&pageSize=` | see "Discover" | `{page, totalPages, items: [{mbid, title, type, artistName, artistMbid, releaseDate, genres, coverUrl, inLibrary, artistId?, albumId?}], note?}` |
| GET | `/api/music/discover/artists?range=&page=&pageSize=` | | `{page, totalPages, items: [{mbid, name, listenCount, inLibrary, artistId?, coverUrl?}], note?}` |
| GET | `/api/music/covers/release-group/{mbid}` | | the front cover of a release group (JPEG or PNG), or a plain 404 |
| GET | `/api/music/profiles` | | `[{id, name, allowed[], cutoff, upgradeAllowed, fallback[], default, inUse}]` |
| GET | `/api/music/tiers` | | `["Unknown", "MP3-192", ..., "FLAC 24bit"]` |
| POST | `/api/music/profiles` | `{name, allowed[], cutoff, upgradeAllowed, fallback[]}` | 201 profile; admin only |
| PUT | `/api/music/profiles/{id}` | same (a missing `fallback` keeps the chain) | the profile; admin only |
| DELETE | `/api/music/profiles/{id}` | | 409 when it is the default or in use; admin only |
| POST | `/api/music/artists` | `{mbid, monitor?: "all"\|"future"\|"none", profileId?, searchNow?}` | 201 artist with `albums` |
| GET | `/api/music/artists` | | `[artist]` |
| GET | `/api/music/artists/{id}` | | artist with `albums` |
| PUT | `/api/music/artists/{id}` | `{monitored?, profileId?, filter?, useLibraryFilter?, folderName?}` | the artist with `albums` (and `folderName`, `folderPath`); admin only |
| GET | `/api/music/artists/{id}/discography` | | what the artist's filter leaves out: `{filter, hidden: [{mbid, title, type, releaseDate, secondaryTypes, hiddenBy}], library: [{albumId, mbid, hiddenBy}], counts: {reason: n}, checking}`. `hidden` and `counts` are releases that are not in the library; `library` names the albums that are, which the page leaves out of its list because they have no files (an album with files is never named); `hiddenBy` is `album`, `ep`, `single`, a kind (`live`, `remix`, ...) or `bootleg`; `checking` counts releases the bootleg test has not looked at yet |
| POST | `/api/music/artists/{id}/albums` | `{mbid}` | 201 album: adds one release the filter left out, monitored; needs the manage permission |
| GET | `/api/music/filters` | | `{filter: {types, hideSecondary, hideBootlegs}, defaults, studio, secondaryTypes: [{key, name}]}` |
| PUT | `/api/music/filters` | `{types, hideSecondary, hideBootlegs}` | the same as GET; admin only |
| DELETE | `/api/music/artists/{id}?deleteFiles=true` | | admin only |
| GET | `/api/music/albums/{id}` | | album with `artistName` and `tracks` |
| PUT | `/api/music/albums/{id}/monitored` | `{monitored}` | |
| POST | `/api/music/albums/{id}/rescan` | | `{status, quality, folder, files, tracks, matched, linked, dropped, extra, complete, missingTitles, monitored}`; admin only |
| DELETE | `/api/music/albums/{id}/files?path=` | | the same, plus `deleted` and `trashed`; admin only |
| POST | `/api/music/albums/{id}/search` | | `[release]` with `rejections` |
| POST | `/api/music/albums/{id}/grab` | `{releaseTitle, downloadUrl, sizeBytes, protocol?}` | 202 `{queueId}` |
| POST | `/api/music/albums/{id}/search-now` | | `{grabbed, message}` |
| GET | `/api/music/albums/{id}/files` | | `{folder, files: [{path, size, modified, kind, main, trackId?}]}` |
| GET | `/api/files/stream?album={id}&path=` | | one file of the album, with ranges (audio types as above) |
| GET | `/api/music/albums/{id}/cover` | | the cover image (JPEG or PNG), or a plain 404 |
| GET | `/api/music/artists/{id}/cover` | | a picture for the artist (its first album cover), or a plain 404 |
| GET | `/api/music/albums/{id}/events` | | `[{at, kind, message, level}]` |
| GET | `/api/music/wanted?kind=missing\|cutoff` | | `[album + {artistName, profileName, cutoff, lastSearch, lastSearchAt}]` |
| GET | `/api/music/playlists` | | `[{id, name, shared, mine, owner, trackCount, durationMs, albumIds[], updatedAt}]`: your lists, then the ones shared with everyone |
| POST | `/api/music/playlists` | `{name, shared?, trackIds?, albumId?, artistId?}` | 201 playlist with `tracks` (`albumId` adds the album, `artistId` the artist's top tracks) |
| GET | `/api/music/playlists/{id}` | | playlist with `tracks: [{entryId, trackId, title, artist, artistId, album, albumId, lengthMs, hasFile}]`; 404 for a private list of someone else |
| PUT | `/api/music/playlists/{id}` | `{name?, shared?}` | the playlist; owner only |
| DELETE | `/api/music/playlists/{id}` | | 204; owner only |
| POST | `/api/music/playlists/{id}/tracks` | `{trackIds?, albumId?, artistId?}` | `{added, playlist}`; owner only |
| DELETE | `/api/music/playlists/{id}/tracks/{entryId}` | | the playlist; owner only |
| PUT | `/api/music/playlists/{id}/order` | `{entryIds: [...]}` every entry once, in the new order | the playlist; owner only |
| GET | `/api/music/tracks/{id}/lyrics` | | `{source: "sidecar"\|"file"\|"lrclib"\|"", synced, plain, instrumental, online}` |
| GET | `/api/music/tracks/{id}/gain` | | `{trackGain, trackPeak, albumGain, albumPeak}` (dB; `null` when missing) |
| GET | `/api/music/player-settings` | | `{lyricsOnline}` |
| PUT | `/api/music/player-settings` | `{lyricsOnline}` | administrators only |
| GET | `/api/music/listenbrainz` | | `{connected, user?, enabled, lastError?, submitted, pending}` for your account |
| PUT | `/api/music/listenbrainz` | `{token?, enabled?}` | the same; a token is checked with ListenBrainz first |
| DELETE | `/api/music/listenbrainz` | | 204; forgets the token and any unsent plays |
| POST | `/api/music/listenbrainz/playing` | `{trackId}` | `{sent}` |
| POST | `/api/music/listenbrainz/listen` | `{trackId, listenedAt}` | `{sent, submitted, pending}` |

An artist is `{id, mbid, name, sortName, disambiguation, monitored, monitorNew, profileId, profileName, addedAt, addedBy, albumCount, monitoredCount, downloadedCount, coverUrl, imageUrl}` (and, on `GET /api/music/artists/{id}`, `filter: {types, hideSecondary, hideBootlegs, useLibrary}` and, for administrators, `origin`); an album `{id, artistId, mbid, title, type, releaseDate, year, monitored, status, quality, path, coverUrl, coverArchiveUrl}` (with `origin` for administrators on the artist's and the album's own answer); a track `{id, disc, position, title, lengthMs, hasFile, filePath, monitored}` (`monitored` is false for a track that is not wanted; `GET /api/music/albums/{id}` also has `onlySong`). A release in the interactive search carries what its name says (`artist, album, year, format, bitrate, bitDepth, source, discography, quality`) beside the usual `title, indexerName, protocol, downloadUrl, sizeBytes, publishDate, seeders, peers, blocklisted, rejections, acceptedBy`. `coverUrl` (and, on artists, `imageUrl`, the same address) point at the cover routes above. `coverArchiveUrl` is the address of the original picture at the cover-art service. Album downloads appear in `GET /api/queue` with `albumId` and the title "Artist – Album". `origin` says how an artist or album came into the library: `manual` (with the person), `request`, `api`, `import` (a library folder scan) or `auto` with `name` `follow` for a new release found because the artist is followed; see [Who added a title](library.md#who-added-a-title).

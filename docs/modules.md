# Media types (modules)

Mediarium looks after several kinds of media, and each kind is a module. Administrators switch modules on and off under **Settings > Basics > Media types**. A module that is off disappears from the menu and does nothing in the background.

| Module | Default | State |
|---|---|---|
| Movies | on | available |
| TV | on | available |
| Music | off | available, see [music.md](./music.md) |
| Ebooks | off | see [books.md](./books.md) |
| Audiobooks | off | see [books.md](./books.md) |
| Other | off | see [other.md](./other.md) |
| Anime | off | a library of its own inside TV, see [the anime library](./library.md#the-anime-library) |
| Library lifecycle | off | see [lifecycle.md](./lifecycle.md) |
| Channel archiver | off | see [archiver.md](./archiver.md) |

## The Media types page

![The Media types page: cards for Movies, TV shows, Music, Ebooks and Audiobooks, all switched on](images/settings-modules.png)

*Settings > Basics > Media types. The five main kinds are switched on. The Settings entry in the sidebar is open.*

**Settings > Basics > Media types** is the first page in Settings, and the one administrators land on. Each kind of media has a card with a switch. The cards sit side by side and have the same height. A card says in one line what that kind does, with a short list of what you get. There is no Save button. A small message confirms the change. If the server refuses the change, the switch goes back and the reason is shown.

- **Movies**, **TV shows** and **Music** can be switched on and off.
- **Ebooks** and **Audiobooks** switch on and off like the others (see [books.md](./books.md)).
- **Other** is for anything that is not a movie, show, song or book (see [other.md](./other.md)). It is off at first.
- **Anime** gives anime shows a library of their own inside TV (see [the anime library](./library.md#the-anime-library)). It is off at first. It can only be on while TV is on, so its switch is locked with a note while TV is off. It is not a kind of media of its own, so it can't be the last one left on.
- **Library lifecycle** removes what nobody watches, after a dry run and a stay on a Leaving soon shelf on Home (see [lifecycle.md](./lifecycle.md)). It is off at first. It is not a kind of media, so it can be off while every kind is on.
- **Channel archiver** follows YouTube channels and playlists. It keeps their videos, or just the audio, in a folder of its own, using a yt-dlp (a download tool) that you supply (see [archiver.md](./archiver.md)). It is off at first and it is not a kind of media. Its switch refuses until you have ticked the warning, chosen a folder and given a yt-dlp file that answers `--version`. Its card has those settings, so you set it up before you switch it on.
- Each card says **On** or **Off**, and its switch reads **Switched on** or **Switched off**.
- The last kind of media that's on can't be switched off. Its switch is locked, with a note that Mediarium needs at least one kind of media.
- All the cards look alike: an icon, the name, a one-line description and the switch.
- The music folder and the **Import my existing collection** button are on the **Folders** page, with the movie, TV and downloads folders (see [music.md](./music.md#importing-an-existing-collection)). The music folder shows there even while Music is off, greyed out with a note to switch Music on first. The Ebooks and Audiobooks folders work the same way. They are greyed out while their format is off, and start from `EBOOKS_DIR` and `AUDIOBOOKS_DIR` (or the folder you set in the setup wizard).

Every signed-in account, basic users included, sees only the modules that are on. The tabs in the Library and Discover, and the music pages, appear and disappear with the switches.

![The Library page on the Movies tab, with Movies, TV, Music, Ebooks and Audiobooks tabs and a status badge on each poster](images/library.png)

*The Library with every module on: one tab each for Movies, TV, Music, Ebooks and Audiobooks. Switch a module off and its tab disappears.*

![The sidebar with Settings open: Basics, Library and files, Finding releases, Downloading, Media servers and apps, People and access and System, with Media servers and apps expanded to its four pages](images/settings-menu.png)

*The Settings menu in the sidebar. Pages on one topic share a group (here Media servers and apps). Opening a group shows its pages underneath, and the other groups stay closed.*

## In the setup wizard

The second step of the first-run wizard is **What do you want to manage?**, with the same cards. Movies and TV shows start on. Music, Ebooks, Audiobooks, Anime and Library lifecycle start off. Anime can only be picked together with TV shows. The Channel archiver is shown too, marked **Later**. It needs your own yt-dlp and a ticked warning, so it can't be picked there and is set up in Settings. At least one kind has to stay on. Your choice is saved to the same switches (`PUT /api/modules`), and the later steps only ask about what you picked.

- The **Library paths** step has a box for each kind you chose, plus Downloads.
- **Quality & naming** talks only about movies and TV shows. With music alone there's nothing to pick there.
- Folders for ebooks and audiobooks you didn't pick can be filled in ahead of time, in a section for later.

## New things to switch on after an update

Some new features start off, so an update never changes how Mediarium works by itself. After an update that brings such a feature, the **What's new** window shows administrators a short list under **New, and off until you switch it on**. Each item has three buttons:

- **Switch on** turns it on there and then. For something that needs more than a switch (a key, a choice on each indexer), the button is **Set it up** and opens the page where you do it.
- **Not now** asks again after the next update.
- **Never** stops asking.

The same list is under the module cards on **Settings > Basics > Media types** as **New things you can switch on**. It shows whatever is still off, also after a **Never**. **Offer it again after updates** takes a Never back. The answers are kept on the server, so every browser you use agrees.

Every offer that is a single switch or key is also in the setup wizard where it fits: the anime library on the Media types step, TheTVDB on the services step, and UDP trackers and DHT on the VPN step. The ones set up per indexer or per list (where torrents go, RSS feed lists, the link to Prowlarr) are offered after updates and on this page only.

Scripts: `GET`/`PUT /api/feature-offers` (`{"id": "anime", "choice": "never" | "later" | "clear", "version": "4.0.0"}`).

## Folders for each module

Each kind of media has its own folder, set with a container variable (or the box in the wizard and Settings). The value in Settings wins over the variable.

| Module | Variable | Default | Setting |
|---|---|---|---|
| Movies | `MOVIES_DIR` | `/movies` | `library.movies_path` |
| TV | `TV_DIR` | `/tv` | `library.tv_path` |
| Music | `MUSIC_DIR` | `/music` | `music.path` |
| Ebooks | `EBOOKS_DIR` | `/ebooks` | `ebooks.path` |
| Audiobooks | `AUDIOBOOKS_DIR` | `/audiobooks` | `audiobooks.path` |
| Other | `OTHER_DIR` | `/other` | `other.path` |

Downloads use `DOWNLOADS_DIR` (`/downloads`, setting `library.downloads_path`). `GET /api/settings` returns the folder in use for each (`moviesPath`, `tvPath`, `downloadsPath`, `musicPath`, `ebooksPath`, `audiobooksPath`) and a read-only `containerFolders` object with the values from the environment, so a screen can tell when a saved folder differs from the mapped one.

### Adding music, ebooks or audiobooks later

**The easy way:** if your movies, TV and downloads already share one mapped folder (for example `/data/Movies`, `/data/tv` and `/data/downloads`), there's nothing to change in your compose file. Under **Settings > Library and files > Folders**, a folder that isn't found offers **Use /data/Ebooks** (or Music, Audiobooks), which creates it next to the others and fills in the box. Then press **Save**. A missing folder inside a mapped one also gets a **Create this folder** button, and the setup wizard offers **create it now**. Mediarium only creates a folder one level inside a folder that is mapped to your device and writable, so nothing ends up inside the container where an update would lose it.

**Otherwise:**

1. Create the folder on your server (on a NAS, before the next step, or Docker won't start).
2. Give it to the container: either a `*_DIR` line in `environment` pointing inside your `/data` folder (for example `MUSIC_DIR=/data/music`), or a `volumes` line such as `- /path/to/music:/music`. Then recreate the container ([INSTALL.md](./INSTALL.md#optional-folders-music-ebooks-and-audiobooks)).
3. Switch the type on under **Settings > Basics > Media types** (Music, Ebooks or Audiobooks), and check the folder under **Settings > Library and files > Folders**, which shows whether it's **Mapped to your device**.

## On the dashboard

The top row of the dashboard has a card for every kind of media (Movies, TV shows, Music, Ebooks, Audiobooks) and a compact **Server** card as the last one. A card shows how many items you have and opens that Library tab. A kind that is switched off keeps its card. The card is dimmed, with an "Off" label and the count it had. The Server card shows the processor (with Mediarium's own share), memory and storage in use, with a small dot that turns amber and then red as any of them fills up. What's downloading and what's wanted are in the greeting card above it. The wanted number is the length of the list on Upcoming > Wanted: monitored titles with no file, and episodes that have already aired. On wide screens all six cards sit in one row, on medium screens in two rows of three, and on phones two by two. Basic users don't see the Server card.

![The Server card on the dashboard, opened to show load, uptimes, what Mediarium itself uses and the free space of each folder](images/dashboard-server.png)

*The Server card opened in place: load and uptimes, what Mediarium itself uses, and one bar per folder. Press it again to close it.*

The full picture (bars for CPU, memory and storage side by side, load, uptimes and the disk of each folder) is on the Server card of the **Server** settings page (Settings > System > Server).

The numbers come from `GET /api/system/stats` (administrators only).

- `cpu.percent` is the whole machine, all cores together (100 means every core busy). In a container limited to fewer cores than the machine has (Docker `--cpus`, a NAS app limit), it's that container's own use of its allowance instead, and `cpu.cores` is the allowance.
- `app.cpuPercent` is Mediarium's own use as a share of **one** core (100 is one core fully busy, 250 is two and a half), so it can pass 100 on a multi-core machine.
- On Docker Desktop for Windows or macOS, the container only sees the small Linux virtual machine Docker runs in, not the computer around it. An idle Mediarium then shows about 0% for the machine, while `app.cpuPercent` shows what Mediarium itself uses.
- Readings are taken over at least a second, so opening the page twice in a row shows the same figure.
- `storage` (`{usedBytes, freeBytes, totalBytes}`) adds up the disks that hold the downloads, movies, TV, music (when the music module is on) and settings folders. Each disk is counted once, however many of the folders are on it. Two folders count as one disk when the system gives them the same device or file system id, or when they report exactly the same total, free and used space. That second check catches a NAS volume (Synology Btrfs shares, for example) whose shared folders are separate mounts that all sit on one volume. On Windows a disk is a drive letter. `disks` still lists every folder.

## What switching a module off does

- Its pages are hidden, for basic users too.
- Automation skips it: no scheduled searches, no RSS sync and no automatic retries for that kind of media.
- Adding a title of that kind is refused with `409` and "Movies are switched off. Switch them on in Settings > Basics > Media types." (for TV: "TV is switched off. Switch it on in Settings > Basics > Media types."). That includes grabbing a release from the search page that would add one.
- **Nothing is deleted.** Your movies, shows, artists, files and settings stay as they are. Downloads already running finish. Switch the module on again and everything carries on.

At least one kind of media must stay on. A change that would switch every available module off is refused.

## For scripts

`GET /api/modules` (any signed-in account) returns

```json
{
  "movies":     {"enabled": true,  "available": true},
  "tv":         {"enabled": true,  "available": true},
  "music":      {"enabled": false, "available": true},
  "audiobooks": {"enabled": false, "available": true},
  "ebooks":     {"enabled": false, "available": true},
  "other":      {"enabled": false, "available": true},
  "anime":      {"enabled": false, "available": true},
  "lifecycle":  {"enabled": false, "available": true},
  "archiver":   {"enabled": false, "available": true}
}
```

The answer also has a few plain settings next to these: `subtitlesEnabled`, `trailerBackground`, `trailerSound`, `artworkProxy`, `torrentsOn` and `tmdbKey`.

`PUT /api/modules` (administrators) takes any of `{"movies": bool, "tv": bool, "music": bool, "audiobooks": bool, "ebooks": bool, "other": bool, "anime": bool, "lifecycle": bool, "archiver": bool}` and returns the same shape. Fields left out keep their module as it is. A change that would leave nothing on is refused with 400 `{"error": "At least one media type has to stay switched on."}`. A refused request changes nothing.

The switches are stored as the settings `modules.movies`, `modules.tv`, `modules.music`, `modules.audiobooks`, `modules.ebooks`, `modules.other`, `modules.anime`, `modules.lifecycle` and `modules.archiver` (see [reference/settings-keys.md](./reference/settings-keys.md)). The older `music.enabled` setting still works. Mediarium uses it while `modules.music` has never been set, and keeps it in step when you change the music switch. `PUT /api/settings` with `musicEnabled` goes through the same rules.

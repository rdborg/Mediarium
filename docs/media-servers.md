# Media servers (Plex, Jellyfin, Emby, Silo, tofa, Audiobookshelf, Kavita, any other by webhook)

Mediarium downloads and organises your movies and shows. You watch them in Plex, Jellyfin, Emby, Silo or tofa. When you connect your media server, the two work together:

- **New downloads show up at once.** After each import, Mediarium asks the media server to scan the folder of the new file. So you do not wait for the next scheduled scan.
- **Refresh now.** This button asks the server to scan all of its libraries.
- **Watch in Plex / Jellyfin / Emby / Silo.** The page of a title links to the same title on your media server (Mediarium finds it by its TMDB id). It is the filled main button at the start of the button row of the title. It opens the server in a new tab.
- **Open Plex / Jellyfin / Emby.** The play button (at the bottom of the sidebar, or in the header on a phone) opens one menu with everything that plays. The menu lists the **Ebook reader** and **Audiobook player** (Mediarium Books, in its own window), the **Music player** (it takes you to your music library and shows what is playing), and your media servers. Pick a server to open its own web app in a new tab. The menu lists only what you have switched on. Plex, Jellyfin, Emby and Audiobookshelf show their own logo. Kavita, Silo and webhooks show a simple Mediarium logo.

Mediarium does not convert video. Its only player is the simple one in the browser, on the Files card of a title. Your media server is still the place to watch.

## The page

**Settings > Media servers and apps > Media servers** lists the servers that you added at the top. Each has **Test**, **Refresh now**, **Open**, **Edit**, **Disable** and **Remove**. Below them, **Add a media server** has the ways to connect on the left. They are **Find my media servers**, **Plex**, **Jellyfin** and **Emby**. When ebooks or audiobooks are on, they also include **Audiobookshelf** and **Kavita**. **Silo** and **Webhook** are also in the list. The form for the one you pick is on the right. On a phone the list is a row that you slide sideways. Mediarium keeps what you type for one kind while you look at the others, until you add the server.

![The Media servers page with a Plex and a Jellyfin server added and the Add a media server panel below](images/settings-media-servers.png)

*Settings > Media servers and apps > Media servers: the servers you added, each with Test, Refresh now, Open, Edit, Disable and Remove, and the ways to connect another. The addresses shown are examples.*

## Find my media servers

**Find my media servers** is the first choice when you add a server. It looks for Plex, Jellyfin and Emby on your network, so you do not need to know addresses and ports. It takes about ten seconds and does two things at once. The search runs on the machine where Mediarium runs, not in your browser. So your browser does not ask for permission to reach the local network.

- It **asks the network**. Jellyfin and Emby answer a broadcast (a message sent to every device on the network) on UDP port 7359. Plex answers its "GDM" discovery on UDP port 32414.
- It **checks the usual ports** (32400 for Plex, 8096 for Jellyfin and Emby) on every address of a few networks. It asks whatever answers who it is. This needs no sign-in.

When you do not type a network, Mediarium also tries the default gateway of the machine and the names `host.docker.internal`, `host.containers.internal`, `jellyfin`, `plex` and `emby`. In Docker, this reaches the computer that Docker runs on (where a published Plex or Jellyfin port answers) and servers on the same Docker network.

Mediarium checks the networks that it is on itself (Docker's own networks last, so they do not crowd out your home network). It also checks the most common home networks (`192.168.0.x`, `192.168.1.x`, `10.0.0.x`, `10.0.1.x`, `172.16.0.x`). You can type your own networks instead, for example `192.168.50.0/24` or a single address like `192.168.50.10`. You can enter up to 8 networks, each with at most 256 addresses (`/24`). Mediarium checks only private networks (`10.x.x.x`, `172.16.x.x` to `172.31.x.x`, `192.168.x.x`, and `100.64.x.x` to `100.127.x.x`, which Tailscale uses). It refuses anything else, so the search can never point at the internet.

Each server that Mediarium finds shows its type, name, address and version, and whether it is **already added**. Press **Connect** on one to sign in to it (see below). Mediarium fills in the address for you.

### Why the broadcast may find nothing in Docker

Broadcasts reach only devices on the same network. With the default **bridge** network of Docker, Mediarium sits on a small private network inside your computer, and its broadcasts do not reach your home network. The port check still works, if you search the right network. If your home network is `192.168.50.x`, type `192.168.50.0/24` and search again. Mediarium always includes the Docker network itself (usually `172.17.0.x`). That finds a media server that runs directly on the same computer (at `172.17.0.1`).

What works where:

| Where Mediarium runs | Broadcast | Port check |
| --- | --- | --- |
| Directly on a Linux machine | Yes | Yes |
| Docker with `network_mode: host` (Linux), or a macvlan network | Yes | Yes |
| Docker's default bridge network | Only servers in containers on the same Docker network | Yes for the Docker network, the computer Docker runs on and any home network you type. Not for a home network you don't type (only the common ones are tried) |

If Mediarium finds nothing, the page says so and says why. On the default network of Docker, it suggests that you type your home network, add the server by its address, or use host networking (the container shares the network of the computer). The **Add one by its address** button takes you to the forms. See [Adding a server](#adding-a-server).

## Sign in with Plex

This is the easiest way to add Plex. Other Plex apps use it too.

1. Choose **Sign in with Plex**. Mediarium opens a small `app.plex.tv` window. If nothing opens, use the **Open it here** link under the button.
2. Sign in to your Plex account there (if you aren't already) and approve **Mediarium**.
3. Back in Mediarium, your Plex servers are listed: the ones you own, and ones shared with you. Press **Add** on the one that holds your library.

Mediarium tries the local addresses of the server first and uses the first one that answers. If the address that you picked does not answer, it tries the others. It saves the own access token of that server (encrypted), not the token of your Plex account. Mediarium keeps your account token in memory only while you choose. It never saves it, and forgets it after 30 minutes. The sign-in also expires after 30 minutes. If it does, start again.

Mediarium must reach `plex.tv` for this. You can add a server that is shared with you. But Plex lets only the token of the owner rescan libraries, so **Refresh after every download** does not work on a shared server.

## Jellyfin Quick Connect

Quick Connect lets you sign Mediarium in to Jellyfin without a password:

1. Enter the Jellyfin address (or pick it from **Find my media servers**) and choose **Use Quick Connect**. Mediarium shows a six-digit code.
2. In a Jellyfin app or web page where you are signed in as an administrator, open your user menu, then **Quick Connect**, and enter the code.
3. Within a few seconds, Mediarium sees this and adds the server.

The code is valid for 10 minutes. Quick Connect must be switched on in Jellyfin: **Dashboard, General, Quick Connect**. If it is off, Mediarium says so. Switch it on, or use a username and password instead. Quick Connect is a Jellyfin feature. Emby does not have it.

## Username and password (Jellyfin and Emby)

Enter the address of the server and your Jellyfin or Emby username and password. Then choose **Sign in to Jellyfin** (or **Sign in to Emby**). Mediarium signs in once, gets an access token from the server and saves the token (encrypted). Mediarium sends the password only to your media server. It never saves the password or writes it to the log.

Use an **administrator** account. Mediarium needs one to ask the server to rescan its libraries, and says so if the account is not one. "Wrong username or password" means just that. "Could not reach ..." means the address or port is wrong, or the server is off.

If you sign in again to a server that is already added (by any of these methods), Mediarium updates its address and token. It does not add the server twice. You can use this to fix a token that stopped working.

## Adding a server

You can always add a server by hand, with its address and a token or API key. You can paste the address from the address bar of your browser. Mediarium drops the end that only opens the web app of the server (`/web/#/home` for Jellyfin, `/web/index.html#!/home` for Emby and Plex). Go to **Settings > Media servers and apps > Media servers** and pick the kind on the left of **Add a media server**. For Plex, open **Or enter the address and token by hand**. For Jellyfin or Emby, open **Or enter an API key by hand**. **Address you open in your browser (optional)** and **Folder mapping (optional)** are under **More options**.

| Field | What to enter |
|---|---|
| Type | The kind you picked on the left: Plex, Jellyfin or Emby. |
| Address | How Mediarium reaches the server, for example `http://192.168.1.10:32400` (Plex) or `http://192.168.1.10:8096` (Jellyfin and Emby). If both run in Docker on the same network, the container name works too: `http://plex:32400`. |
| Plex token / API key | See below for where to find it. Mediarium stores it encrypted and never shows it again. When you edit the server, leave it blank to keep the saved one. |
| Address you open in your browser (optional) | The address that *you* open in your browser or app, if it is different from the one above (for example `https://jellyfin.example.com`). "Watch in" links use it. When it is blank, Mediarium uses the address above. Plex links go through `app.plex.tv`, which works anywhere you are signed in to Plex. |
| Refresh after every download | On by default. You set it on the card of the server in the list. Turn it off if you want the server to scan only on its own schedule. |
| Folder mapping (optional) | You need it only when the server sees your library under a different folder than Mediarium does. See [Path mapping](#path-mapping). |

**What is checked.** The address (and the browser address, if you use one) must be an `http://` or `https://` address with a server name. Its port, if any, must be 1 to 65535. Tokens and API keys cannot contain spaces or line breaks. Each folder mapping needs both sides filled in. Each side must be a full path (starting with `/` or a drive letter such as `D:\`). The page shows the problem under the field. The server refuses the same mistakes from a script.

Press **Test** before you add the server. If something is wrong, the test says what. The address cannot be reached, the server refused the token, or the address answered but is not a server of the chosen type. A good test lists the libraries of the server and the folders that they use. This helps with path mapping.

### Finding your Plex token

1. Open Plex in a web browser and sign in as the server owner.
2. Open any movie or episode, choose the **...** menu, then **Get Info**, then **View XML**.
3. A new tab opens. At the very end of its address is `X-Plex-Token=` followed by a string of letters and numbers. That string is your token.

Treat the token like a password. It gives full access to your Plex server.

### Finding a Jellyfin API key

1. In Jellyfin, open **Dashboard** (Administration), then **API Keys**.
2. Choose **+**, name it `Mediarium` and save.
3. Copy the key that appears in the list.

### Finding an Emby API key

1. In Emby, open **Settings** (Manage Emby Server), then **Advanced**, then **API Keys**.
2. Choose **New API Key**, name it `Mediarium` and save.
3. Copy the key.

## Silo

[Silo](https://siloserver.org) is a self-hosted media server. To connect it, pick **Silo**, type its address and paste an API key:

- **Address:** the address that you open Silo at in your browser, usually `http://<server>:8090`. Silo also has a Jellyfin-compatible port (`8096`) for Jellyfin apps. Mediarium does not use that port, and **Test** says so if you type it.
- **API key:** in Silo open **Admin > API keys**, create one named `Mediarium` and copy it. It starts with `sa_`. It must belong to an administrator, because only an administrator can start a scan.

Press **Test** (it lists Silo's libraries), then **Add**. What you get:

- **New downloads show up at once.** After each import, Mediarium asks Silo to scan only the new folder. If the folder is outside all libraries of Silo, Mediarium asks for a scan of every library instead, as with Jellyfin. Add a folder mapping to avoid that. Mediarium sends a book only when one of the libraries of Silo holds its folder.
- **Watch in Silo** on movie and show pages. Silo files a movie under its TMDB id. It files a show under its TheTVDB id (or the TMDB id or IMDb id, when it has no TheTVDB id). Mediarium looks the title up by the same ids.
- **Refresh now** scans all of Silo's libraries.
- **Old and new Silo builds.** Current Silo builds moved their API from `/api/v1` to `/api/v2`. They answer the old one with 410 Gone. Mediarium tries the new API first and falls back to the old one for older builds. It remembers which one your server answers on until Mediarium restarts. Test, the scans and **Refresh now** work on both. **Watch in Silo** still uses the old lookup (the new one needs a profile, and its title ids are not documented). On a current build, Mediarium does not show the button for now.
- Tags as collections and **What's been watched** aren't available for Silo.

Silo also watches its folders for changes by itself (real-time monitoring). So new files usually appear even if Mediarium does not tell Silo. When you connect Silo, you get the links. You also get a scan that you can rely on when monitoring is off or your folders are on a network share.

## tofa

[tofa](https://tofa.tv) is a self-hosted media server. To connect it, pick **tofa**, type its address and paste an API key:

- **Address:** the one you open tofa at in your browser, usually `http://<server>:33333`. An address that ends in `/api/v1` also works. Use the address of the server itself. API keys do not work through tofa's remote access.
- **API key:** in tofa open the admin area, go to the **API** section, create a key in **API keys**, name it `Mediarium` and copy it. It is shown only once and starts with `tofa_`. Leave the access limit off. A key limited to **Read only**, **Read only, can stop streams** or **Metadata and artwork edits** can read the libraries but cannot start a scan.

Press **Test** (it lists tofa's libraries), then **Add**. What you get:

- **New downloads show up straight away.** After each import Mediarium asks tofa to scan just the new folder, in the library that holds it (one scan per library). A folder outside all of tofa's libraries gets a scan of every library instead, as with Silo; add a folder mapping so that doesn't happen. A book is only sent when one of tofa's libraries holds its folder.
- **Refresh now** scans all of tofa's libraries.
- If tofa refuses a scan, the message says so with tofa's own words and the status code (401 or 403). A 403 about a read-only key means the key needs full access. **Test** only reads, so it passes with a limited key. The first refresh is where a limited key shows up.
- **Watch in tofa**, tags as collections and **What's been watched** aren't available for tofa. Mediarium does not look titles up in tofa.

tofa scans a folder by the path it sees, so use **Path mapping** below when tofa sees your library under another name.

## Audiobookshelf and Kavita (books)

While ebooks or audiobooks are switched on, the list of servers also offers **Audiobookshelf** (for listening to audiobooks, with phone apps) and **Kavita** (for reading ebooks and comics in the browser). Both are free and run in their own container next to Mediarium. Mediarium does not play or show books itself. These apps do that, and Mediarium keeps their libraries up to date.

To connect one, pick it, type its address and paste a key:

- **Audiobookshelf**: an API token. In Audiobookshelf open **Settings > API Keys** and add one (older versions: **Settings > Users**, your user, **API Token**). The usual address is `http://<server>:13378`.
- **Kavita**: your API key. In Kavita open your user settings (your name, top right), then **3rd Party Clients**, and copy the key. The usual address is `http://<server>:5000`. Mediarium swaps the key for a short sign-in token and keeps the token for half an hour.

Press **Test**, then **Add**. What you get:

- **New books show up at once.** After a book is downloaded, Mediarium scans the library that holds its folder. It scans only libraries whose folder contains the book. It does nothing for a book folder outside all of them. (Audiobookshelf with audiobooks only is never asked about ebooks.) Mediarium never scans podcast libraries.
- **Read in Kavita / Listen in Audiobookshelf** on the page of the book, when the server has the book (Mediarium looks it up by title).
- **Refresh now** scans all of the server's book libraries.
- Mediarium never sends movies, shows or music to these two.

If the server sees your books under another path (for example, `/audiobooks` in Mediarium is `/data/audiobooks` there), add a folder mapping, as described [below](#path-mapping).

Mediarium tells Plex, Jellyfin and Emby about a new book only when one of their libraries holds its folder. They do not get a whole-library scan for it.

## Any other server: Webhook

For a media server or tool that Mediarium does not support, pick **Webhook**. A webhook is a web address that Mediarium calls when something happens. After each download, Mediarium sends that address a small JSON message that names the folders that changed. Mediarium batches the messages and maps the paths, as it does for the scans of Plex, Jellyfin and Emby. So a season pack sends one message, not one per episode.

```json
{
  "event": "refresh",
  "kind": "movie",
  "folders": ["/data/movies/Night Harbour (2021)"],
  "source": "mediarium",
  "at": "2026-10-06T14:05:01Z"
}
```

- `event` is `refresh` after downloads, or `test` when you press **Test**. A `refresh` with an empty `folders` list (from **Refresh** on the server's card) means "scan everything".
- `kind` is `movie`, `tv`, `music`, `book` or `other`.
- `folders` are the folders as the other server sees them, after the folder mapping below.
- Mediarium sends the **Token (optional)** with every message as `Authorization: Bearer <token>`. Put a key in the token, not in the address. The page shows the address, but Mediarium stores the token encrypted.

Any answer from 200 to 299 counts as success. Answers 401, 403 and 404 get their own message. A webhook has no titles to look up, so it adds no "Watch in" buttons. Mediarium does not use it for tags or for what has been watched. For a message about the downloads themselves (title, quality, size), use a **Webhook** notification instead ([notifications.md](./notifications.md)), or [run a script](./scripts.md).

## Path mapping

Mediarium tells the media server *which folder* changed. It uses the path of the folder as Mediarium sees it. If your media server sees the same files under a different path, it does not recognise the folder. Path mapping (called **Folder mapping** in the app) translates the path.

Example: in Docker, Mediarium has your movies at `/movies`, but Plex has the same drive at `/data/movies`. Add one mapping:

| Mediarium folder | Media server folder |
|---|---|
| `/movies` | `/data/movies` |

Now Mediarium reports a new film in `/movies/Heat (1995)` to Plex as `/data/movies/Heat (1995)`. Add one row for each library folder (for example, another row for `/tv`). A Windows media server works too: map `/movies` to `D:\Media\Movies`.

When nothing needs translating (both see `/movies`), leave path mapping empty.

If Plex cannot match the folder to any library, Mediarium scans all movie (or TV) libraries of Plex instead. The new file still appears, but more slowly. The log says so and suggests that you check the mapping. Mediarium tells Jellyfin and Emby the translated folder. If that folder is not inside any library of the server, Mediarium asks for a scan of the whole library instead. (The server lists its libraries, and Mediarium compares them.) The new file still appears, and the log suggests that you add a mapping.

## What happens after an import

- Mediarium first collects imports for about 15 seconds. So a season pack, or several downloads that finish together, cause one scan for each folder, not one for each file.
- **Plex** scans only that folder in the library that contains it (a partial scan). Mediarium tells **Jellyfin and Emby** which folders changed, and they scan those. An old version that does not support this gets a full library scan instead.
- This runs in the background. A media server that is down never delays or fails an import. Mediarium writes the outcome to the log.
- If the last test or refresh of a server failed, the dashboard shows it ("Plex (Plex) isn't working") with the reason, until a test or refresh works again. A failed refresh is also listed in **Settings > System > Logs and errors** ([logs-and-errors.md](./logs-and-errors.md)).
- Mediarium does not tell servers that are switched off, or that have **Refresh after every download** off.
- **Music** works in the same way once the music module is on ([music.md](./music.md)). After an album is imported, Mediarium scans its folder (`<Artist>/<Album (Year)>`). Plex scans it in the library that contains it. This must be a Plex *music* library (type "Music"). If no library contains the folder, Plex scans all music libraries, never your movie or TV libraries. Jellyfin and Emby get the album folder like any other. Add a path-mapping row for the music folder too (for example `/data/music` to `/music`).
- **Other.** Mediarium tells Plex, Jellyfin and Emby about a folder from the Other library only when one of their libraries holds the folder. It does not scan all libraries for it. Audiobookshelf and Kavita get nothing for it.

## Pause downloads while someone is watching

If your internet is slow, a download can make the picture stutter. Once you have a Plex, Jellyfin or Emby server, the media servers page has a **While someone is watching** card. Its switch, **Pause downloads while someone is watching**, pauses downloads whenever someone is watching. The downloads continue afterwards.

- Every half minute, Mediarium asks each Plex, Jellyfin and Emby server whether anyone is watching. A paused stream counts as watching. Mediarium does not ask Silo, Audiobookshelf, Kavita and webhook servers.
- While someone is watching, Mediarium pauses running downloads and downloads that wait in the queue. Downloads that are only being unpacked and imported can finish, because they use no internet.
- When nobody has been watching for two checks in a row (about a minute), Mediarium resumes the downloads that it paused. It resumes only what it paused itself. A download that you paused by hand stays paused. Mediarium keeps the list in the settings, so a restart cannot leave downloads paused for good.
- If Mediarium cannot ask any server for a short while (all are down), nothing changes. When you switch the setting off, Mediarium resumes what it was holding.
- Suppose no media server can be asked any more (it is down, or its address changed) while downloads are held. Then the downloads continue after 10 minutes of trying. When every Plex, Jellyfin and Emby server is removed or switched off, they continue at the next check. Downloads are never left paused because the server that said someone was watching went away.
- The switch is off by default. The page shows how many people were watching at the last check. Scripts: `GET` and `PUT /api/downloads/stream-pause` with `{"enabled": true}`.

## NFO and artwork files

Kodi, Jellyfin and Emby read small files that sit next to your videos. An **NFO file** holds the title, plot, cast and the ids of the title on TMDB, IMDb and TheTVDB. Other files are pictures for the poster and the background. Mediarium can write these files. This is **off by default**. You choose it separately for movies and for TV shows, in **Settings > Library and files > Folders > NFO and artwork files**. For each kind there is one switch for the NFO files and one for the artwork. Nothing changes until you switch something on.

What is written:

| For | Files |
|---|---|
| A movie in a folder of its own | `movie.nfo`, `poster.jpg`, `fanart.jpg`, and `clearlogo.png` when TMDB has a logo for it |
| A movie that shares its folder with other videos, or lies straight in the library folder | the same, named after the video: `Film (2020).nfo`, `Film (2020)-poster.jpg`, `Film (2020)-fanart.jpg`, `Film (2020)-clearlogo.png` |
| A show, in its folder | `tvshow.nfo`, `poster.jpg`, `fanart.jpg`, `clearlogo.png` when there is one, and a poster for each season: `season01-poster.jpg`, `season02-poster.jpg`, and `season-specials-poster.jpg` for the specials |
| An episode | `<video name>.nfo` next to the video. A file that holds two episodes gets one NFO with both. |

The layout follows what Kodi writes itself. The NFO of a movie (`<movie>`) has the title and original title, the plot and tagline, runtime, release date and year, the rating from TMDB, the age rating, genres, countries, studios, directors, writers, the cast with their roles, a link to the trailer and, for a film in a collection, the name of the collection. The NFO of a show (`<tvshow>`) has the same kind of details, with the status and networks. The NFO of an episode (`<episodedetails>`) has its title, season and episode number, air date and plot. Mediarium writes the ids as `<uniqueid type="tmdb">`, `imdb` and `tvdb`. Kodi, Jellyfin and Emby use these to match the title to the right one. It also writes them as `<tmdbid>`, `<imdbid>` and `<tvdbid>` for Jellyfin and Emby. The `<id>` of a movie is its IMDb id, and the `<id>` of a show is its TVDB id. Titles and plots use the language that you chose in Settings > Library and files.

**Mediarium never overwrites an existing file.** It looks for your own files first, whatever they are called and in whatever picture format. A `folder.jpg` or `cover.png` counts as the poster. A `backdrop.jpg` or `background.jpg` counts as the background. A `logo.png` counts as the logo. An NFO named after the video, or `movie.nfo`, counts as the NFO. If one of them is there, Mediarium writes nothing for that job. Under **If a file is already there**, you can pick **Replace the ones Mediarium wrote**. This replaces only the files with the exact names above. It never touches anything that you named differently.

When they are written:

- **After each import**, before Mediarium tells your media servers about it. So they find the files on their first scan. A problem (TMDB does not answer, a folder cannot be written) goes to the log and never stops the import.
- **For what is already in your library**: **Write the files**, under the switches, goes through every title with a file on disk. **Count what would be written** first tells you how many files Mediarium would make, and writes nothing. The run shows its progress and you can stop it. You can run it again later, and it makes only what is missing. It needs a TMDB key. Mediarium asks TMDB at a gentle pace, so a big library takes a while.
- Mediarium skips a title whose file is missing on disk, or that lies outside its library folder.
- The files get the permissions that you set under [File permissions](./library.md#file-permissions), or the usual ones if you set none. Mediarium downloads pictures at the full size from TMDB. It asks only one picture server, `image.tmdb.org`.
- When you move a title to another folder ([library.md](./library.md#moving-titles-to-another-folder)), these files move with it if it has a folder of its own.

What each program does with them:

- **Kodi** reads the NFO files and the pictures.
- **Jellyfin and Emby** read the NFO files and the pictures too. Their local files take priority over what they download themselves. So with the NFO switched on, a title shows the title and plot that Mediarium wrote. Make sure the NFO reader is ticked in the settings of the library (Metadata readers).
- **Plex** does not read NFO files. It matches titles from the folder and file names (title and year). The NFO files change nothing there. Plex can use pictures next to your files only if the library is set to use local media assets. Plex describes the names that it accepts on its own page about local media assets. Mediarium does not write pictures with special names for Plex.

Scripts (administrators): `GET`/`PUT /api/settings/metadata-files` with `{"movies": {"nfo": false, "artwork": false}, "tv": {"nfo": false, "artwork": false}, "replace": false}`; `POST /api/library/metadata-files/run` with `{"dryRun": true}` counts and answers at once, without `dryRun` it starts the run (`202`) with `kind` set to `all`, `movies` or `tv`; `GET /api/library/metadata-files/status` follows it and `POST /api/library/metadata-files/cancel` stops it. The setting is `library.metadata_files`.

## Tags as collections

Tags you put on movies and shows in Mediarium (see [library.md](./library.md#tags)) are passed on to every enabled Plex, Jellyfin and Emby server:

- **Plex**: the tag is added to the title's **Collection** field, so Plex shows a collection of that name in the library.
- **Jellyfin and Emby**: the title is put in a collection (box set) named after the tag, created when it doesn't exist yet.

When you take a tag off, Mediarium takes the title out of that collection. Mediarium changes only the tags that you change in Mediarium. Collections that you made yourself on the server stay as they are. If the server does not have a title yet, it gets the tags a few minutes after the title is downloaded (after the server has scanned it). Audiobookshelf and Kavita do not get tags.

## Watch in and Open links

On a movie or show page, Mediarium asks each enabled server whether it has the title (by TMDB id). It shows a **Watch in** link for each server that does. Mediarium remembers the answers for a few minutes (and forgets them after an import or a refresh), so pages stay quick. Every account, basic users included, sees these links. Only administrators can see or change the servers themselves.

Matching needs the TMDB id on the media server's side:

- **Plex:** the current Plex Movie and Plex TV Series agents record TMDB ids, and so does the older "The Movie Database" agent. Mediarium cannot find titles that only the old IMDb or TheTVDB agents matched. To fix that, refresh their metadata with a current agent.
- **Jellyfin and Emby:** the TMDB metadata provider is on by default. A title without a TMDB id gets no link.
- **Silo:** movies by their TMDB id, shows by their TheTVDB id first (Mediarium knows it from TMDB), then TMDB and IMDb ids.

Mediarium leaves out a server that it cannot reach.

## What's been watched

Under the list of servers, **What's been watched** is a switch. It is **off** until you turn it on. When it is on, Mediarium asks Plex, Jellyfin and Emby every six hours which movies and episodes have been played. It shows the result on title pages ("Watched 2 times · last on 3 Mar 2026", or "12 episodes watched" for a show) and on the Statistics page (how much of your library gets watched, and the space taken by what nobody played). **Read now** asks at once.

- Plex tells Mediarium what the account of the token that you connected has watched. Jellyfin and Emby tell it about all their users together (up to 25). So a title counts as watched when anyone watched it.
- Mediarium matches titles by their TMDB id, and episodes by their show, season and number. It changes nothing on the media server.
- When you switch it off, nothing changes on the server, and cleanup switches off too.
- The **Keep ahead** setting of a show (the rolling window, see [Library](./library.md#rolling-window-keep-a-few-episodes-ahead-of-what-you-watch)) uses this to keep only the next few episodes after the last one that you watched. It does nothing while this switch is off.

## Cleanup rules

Once **What's been watched** is on, **Cleanup rules** can free up space. Each rule has its own switch and a number of days:

- **Movies watched a while ago**: a movie last watched that many days ago.
- **Movies nobody watched**: a movie that nobody watched, that many days after it arrived (downloaded, or added to the library, whichever is later). A movie that you asked for months ago and got yesterday counts as new. Only movies that a media server lists count. Mediarium leaves alone a movie that is in none of your Plex, Jellyfin or Emby libraries (another folder, not scanned yet, or filed under a Plex agent without a TMDB id), because nobody could have watched it.
- **Episodes watched a while ago**: an episode last watched that many days ago.
- **Always keep titles tagged**: tags (for example `Keep, Kids`) that protect a movie or a whole show from every rule.

**Preview** lists what the rules match now and changes nothing. **Remove these now** removes the previewed titles at once. **Run once a day** (off by default, and it asks first) applies the rules every day.

Mediarium never removes these: a title with a keep tag; a movie or episode that was downloaded again after it was last watched (someone wants to see it again); a title that the media server marks as watched without saying when; and a file with several episodes, unless every one of them matches.

What a removal does: Mediarium deletes the files of the title, or moves them to the recycle bin when it is on (Settings > System). The title stays in your library as missing and Mediarium stops looking for it, so it is not downloaded again. Switch monitoring back on to get it again. Mediarium writes every removal to Activity. For an episode, only its own file and the files named after it go, never the folder of the show. A run removes at most 50 titles, the ones that have waited longest first. Nothing runs unless Mediarium read what has been watched from every media server in the last two days. If one of them does not answer, or answers with no libraries or titles at all (for example, Plex started before its drive was mounted), cleanup waits, because the plays of that server would be missing. **Remove these now** removes exactly what the preview listed. If you change a rule, it asks for a new preview.

With **Library lifecycle** on (Settings > Basics > Media types), the same rules put titles on a Leaving soon shelf first and the daily run above stops: see [lifecycle.md](./lifecycle.md).

## Troubleshooting

| Message | What to check |
|---|---|
| Could not reach ... | The address and port, that the server is running, and that the container of Mediarium can reach it. Inside Docker, `localhost` means the Mediarium container itself. Use the IP address of the host or the container name. |
| ... refused the token / API key | That you copied the whole token or key, and that it has not been removed or made again. |
| That address answered, but it does not look like a ... server | The port (Plex is usually 32400, Jellyfin and Emby 8096), and that you chose the right type. |
| This is a Jellyfin server / This looks like an Emby server | Change the type to the one the message names. |
| Secure connection (certificate) problem | Use the plain `http://` address on your local network in the Address field. Put the `https://` address under **Address you open in your browser (optional)**. |
| Find my media servers: nothing answered | See [Why the broadcast may find nothing in Docker](#why-the-broadcast-may-find-nothing-in-docker): type your home network and search again. |
| ... is not a private network / is too large to scan | Mediarium can search only private networks of at most 256 addresses, for example `192.168.1.0/24`. |
| Could not connect to "..." at any of its addresses (Sign in with Plex) | Mediarium cannot reach the Plex server on any address that plex.tv knows. Add the server by its address instead. |
| Quick Connect is turned off | Switch it on in Jellyfin under **Dashboard, General, Quick Connect**, or sign in with a username and password. |
| ... is not an administrator on this server | Sign in with an administrator account. |
| tofa refused this request (403) | The API key has a limit. In tofa, make a new key without a limit (admin area, **API** section). |

## For developers

- `GET`/`PUT /api/watched/settings` (administrators): `sync` (read what's been watched), `status` (last read, how many movies and episodes, the last problem, the last cleanup) and `cleanup` (`enabled`, `moviesWatchedDays`, `moviesUnwatchedDays`, `episodesWatchedDays`, `keepTags`; 0 days switches a rule off). Stored as `watched.sync`, `watched.status` and `cleanup.rules`.
- `POST /api/watched/sync` reads now. `GET /api/watched/cleanup/preview` (optionally `?rules=` with the rules as JSON) lists what would be removed; `POST /api/watched/cleanup/run` applies the saved rules once.
- `GET /api/watched` (every account) gives play counts and last-played dates by movie id and, for shows, by series id with how many episodes were watched. Empty while reading is off.

Endpoints (administrators, except the links): `GET/POST /api/media-servers`, `PUT/DELETE /api/media-servers/{id}`, `POST /api/media-servers/test`, `POST /api/media-servers/{id}/test`, `POST /api/media-servers/{id}/refresh`, and `GET /api/media-servers/links?tmdbId=&kind=movie|tv` for every account. Details are in [reference/api.md](./reference/api.md). The code is in `internal/mediaservers`.

Finding and signing in (administrators only; no token is ever included in an answer):

| Endpoint | Body | Answer |
|---|---|---|
| `POST /api/media-servers/discover` | `{subnets?: ["192.168.1.0/24"]}` (optional) | `{found: [{kind, name, address, version?, id?, alreadyAdded, via: "broadcast"\|"scan"}], scanned: ["192.168.1.0/24"], note?}`; 400 for a public, too large or unreadable network, or more than 8 |
| `POST /api/media-servers/plex/pin` | none | `{pinId, code, authUrl, expiresIn}` |
| `GET /api/media-servers/plex/pin/{pinId}` | | `{done: false}`, `{done: false, expired: true, error}`, or `{done: true, servers: [{name, machineIdentifier, version?, owned, alreadyAdded, connections: [{uri, local}]}]}`; 404 for an unknown or expired sign-in |
| `POST /api/media-servers/plex/pin/{pinId}/add` | `{machineIdentifier, uri?}` | the saved server (201, or 200 when it was already saved and got a new token); 409 before the PIN is approved |
| `POST /api/media-servers/jellyfin/quickconnect` | `{baseUrl}` | `{id, code, expiresIn}` |
| `GET /api/media-servers/jellyfin/quickconnect/{id}` | | `{done: false, code}`, `{done: false, expired: true, error}`, or `{done: true, server}`; 404 once used or expired |
| `POST /api/media-servers/login` | `{kind: "jellyfin"\|"emby", baseUrl, username, password}` | the saved server (201, or 200 when already saved) |

Problems worth showing as they are (wrong password, can't reach, Quick Connect off) come back as 400 `{"error": "..."}`. The install's device id sent to plex.tv, Jellyfin and Emby is stored in the `mediaservers.client_id` setting.

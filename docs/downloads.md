# Downloads

This page explains how Mediarium's built-in downloaders use your network and disk. It covers the torrent port, seeding (sharing a finished torrent with other people), debrid services (paid services that download torrents for you), download clients that you run yourself, what happens to files after the import, the clean-up, and what removing a title deletes.

![The Usenet page under Downloading: the Download from Usenet switch, the built-in downloader, the Add your Usenet provider button and how old a post may be](images/settings-usenet.png)

*Settings > Downloading > Usenet: the built-in downloader, waiting here for a Usenet provider.*

![The Torrents page under Downloading: the Download from torrents switch, the built-in client, the client settings and the torrent options](images/settings-torrents.png)

*Settings > Downloading > Torrents: the built-in torrent client and its options.*

## The Downloading pages

**Settings > Downloading** has four pages: **Usenet**, **Torrents**, **VPN and proxy** and **Download rules**. The cards below are on **Usenet**, **Torrents** and **Download rules**. [Speed and space](#speed-and-space) and [Checks on releases](#checks-on-releases) are on Download rules. The age limit for Usenet posts is on the Usenet page. You can also [add a download by hand](activity.md#add-a-download-by-hand) from Activity.

- **Where to download from** (Download rules): **Usenet and torrents**, **Usenet only** or **Torrents only** for every movie and show. You can change it for a single title when you add it or on its page. When a Usenet release and a torrent release are equally good, Usenet wins. Choosing Usenet only also switches the torrent client off.
- **Downloads at the same time** (Download rules): how many downloads run together (1 to 500). See [below](#downloads-at-the-same-time-the-download-line).
- **Usenet (NZB)** (Usenet page): the built-in downloader needs only your provider's login. An NZB is a small file that lists the Usenet articles that make up a release. **Add your Usenet provider** takes the server address, port, username, password, number of connections and whether to use SSL.
  - Press **Test connection** first. **Add server** (or **Save server**) works once the test has passed.
  - With SSL on, the server needs a certificate from a public authority. Mediarium refuses a self-signed certificate, a certificate for another name and an expired certificate. The test says why, for example "The server's certificate isn't trusted ...".
  - Each server has **Test**, **Edit**, **Disable** and **Remove**.
  - A second server (**Add a backup provider**) is used for articles your main one is missing. Priority 0 is the main provider. Higher numbers are backups.
- **Torrents** (Torrents page): the switch **Download from torrents**, **Client settings** (listen port, seed ratio limit, seed time limit; press **Save**), **Stalled torrents**, **Torrent options** (the router port, new torrents in order, upload limit, categories), a **Debrid service** and **Use your own torrent client**. The Download clients tab in Activity shows the router port and links here.

## Torrent port (58264)

All torrents run in one built-in engine that listens on **port 58264, TCP and UDP**. The port is in the range never assigned to any service (49152 to 65535), so it's unlikely to clash with anything else, and it's easy to remember next to the web interface's 8264.

- **It's optional.** Torrents download without it, because Mediarium connects out to peers (the other people sharing the torrent) either way. Publishing the port lets other peers connect **to you** too. That finds more peers (faster downloads, fewer stalled torrents) and lets you seed properly.
- **Docker:** the compose files in this repository publish it for you:
  ```yaml
  ports:
    - "8264:8264"
    - "58264:58264/tcp"
    - "58264:58264/udp"
  ```
  With `docker run`, add `-p 58264:58264/tcp -p 58264:58264/udp`. Keep the same number on both sides of the colon.
- **Router:** for peers on the internet to reach you, the port has to be open on your router. Mediarium asks the router to do it with UPnP and then NAT-PMP, and the torrent client card says what came of it (see [Opening the port on your router](#opening-the-port-on-your-router)). If no router answers, forward port 58264 (TCP and UDP) to the machine running Mediarium yourself, as you would for any torrent client.
- **Changing it:** go to **Settings > Downloading > Torrents > Client settings > Listen port** (stored as `torrent.listen_port`). If you change it, publish the new number in Docker too (for example `51413:51413/tcp` and `51413:51413/udp`). `0` means 58264 (the box says "0 = the default, 58264"). Older versions used `0` to mean "any port". Installs that saved `0` now use 58264. A port that you chose yourself stays.
- **If the port is taken** by another program on the same machine, the engine falls back to a port the system picks and says so in the log. `GET /api/downloads/status` then reports the port in use as `torrent.activePort`.
- **Is it working?** The **Client settings** card says whether the port is open right now and whether another peer has connected to you yet. The same facts are in `GET /api/downloads/status` (`torrent.listenPort`, `torrent.listening`, `torrent.activePort`, `torrent.activeTorrents`, `torrent.incomingSeen` and `torrent.lastIncomingAt`). The engine listens only while a torrent downloads or seeds, and a peer connects only when it wants a torrent that you have. So "not seen yet" right after a start is normal. If it still says that after a while of seeding, the port is probably not reachable. Check that you published the port, that your router forwards it, and that no firewall blocks it.
- **While a VPN is connected** (Settings > Downloading > VPN and proxy; see [vpn.md](./vpn.md)), torrent traffic only goes out through the tunnel and nothing listens on the host at all, so no incoming connection is ever seen. That's expected, and the port card says "Not used while your VPN is on".

### UDP trackers and DHT

DHT is a way to find peers without a tracker. While a VPN is connected, **UDP trackers and DHT through the VPN** (**Settings > Downloading > VPN and proxy**, `vpn.discover_through_tunnel`) is off until you turn it on. The setup wizard offers the same switch, and after an update it is listed in What's new.

- **Off:** announces to `udp://` trackers and DHT queries are skipped. HTTP trackers still work, which is why a torrent that lists only UDP trackers stays at 0 B/s until the VPN is disconnected.
- **On:** those announces and DHT queries leave through the tunnel, so peers and trackers see the VPN address. The tracker and DHT names are looked up through the VPN's DNS, not on your home connection. The connection needs DNS servers (the same field as for indexers). If a name cannot be looked up that way, or the tunnel cannot open its UDP socket, nothing is sent from your home address.
- A download that has already started keeps the choice it started with until you retry it. uTP stays off, and nothing listens for incoming peers.
- A SOCKS or HTTP proxy cannot carry this UDP, so with only a proxy the trackers and DHT stay off.

The same rules are written out in [vpn.md](./vpn.md#udp-trackers-and-dht).

### When torrents are switched off

Torrents are on unless you switch them off (or choose **Usenet only**). While they are off, Mediarium cannot download a torrent release, and it says so before you try. A release list (**Choose a release**, or Search > Releases) that holds torrent releases starts with this line: *Torrents are switched off, so torrent releases can't be downloaded.* An administrator sees a **Switch on torrents** button next to it. It does the same as turning on **Download from torrents** on the Torrents page, and it leaves **Usenet only**. Everyone else sees *Ask an administrator to switch torrents on.* After you switch torrents on, the line asks you to press the release's **Grab** button again.

If you grab a torrent release anyway, the message *Torrents are switched off. Switch them on in Settings > Downloading > Torrents to download torrent releases.* appears with the same button. Administrators get a **Grab now** button once torrents are on. A download that failed for this reason shows a similar line in Activity, with the button, and the row's **Retry** works once torrents are on. A torrent release from an IRC announce is skipped while torrents are off, and the announce log says why.

For scripts: that refusal is HTTP 409 with `{"error": "...", "code": "torrents_off"}`. `GET /api/modules` has `torrentsOn`, true when torrent releases can be downloaded at all (the built-in client, a debrid service or a download client).

## Controls of the built-in torrent client

These options are for the built-in torrent client only. Torrents that go to a debrid service or a download client are managed there. Everything below is off, or the same as before, until you change it. You find all of the options in the **Torrent options** card on **Settings > Downloading > Torrents**. The torrent client card on **Activity > Download clients** shows the main ones and links to the rest. The options for one torrent are under **Details** on its row in Activity. Only administrators see them.

### Choosing files

A torrent often holds more than the film or episode you want: samples, notes, extras, or the other episodes of a season pack. Open **Details** on a torrent that is downloading and you get its list of files, each with a tick box, its size and how much is there. Untick a file and it is not downloaded. Tick it again and it is. You can do this while it downloads. At least one file has to stay ticked. Once the download is finished the list is only for reading.

- **Leave out samples and notes** is on by default (`torrent.skip_junk`). When a torrent is added, these are left out: sample clips (a short video called sample, or anything small in a folder called Sample), and `.nfo`, `.txt`, `.exe`, `.url` and `.lnk` files. A `.txt` file is kept in a book, where it can be the book. A file you tick yourself stays ticked. If everything in a torrent looked like junk, nothing is left out.
- **Only the wanted season of a pack** is off by default (`torrent.pack_only_wanted`). When it is on and Mediarium grabbed a pack for one season of a show, files that say they belong to another season (or to the specials) are left out, found by `S02E05` in the file name or a folder called `Season 2`. When it grabbed a single episode, other episodes of the pack are left out too. A file whose name says nothing about the season stays. If no video in the pack can be matched to the season, nothing is left out.
- Pieces that two files share are still downloaded, so a file you left out can be partly on disk. It is never imported.
- **Importing a partial pack works.** The files you left out are not imported. The episodes the pack did not deliver go back to wanted, as they do for any pack that is missing something.
- Your choice is kept while the download is paused or after a restart, and the seeding ratio counts against the size of what was downloaded.

### Download in order

**Download new torrents in order** (`torrent.sequential_default`, off by default) asks for the pieces from the first to the last, so a video can be played while it downloads. The first piece of every file and the last piece of the file being read are asked for early too, because many video files keep their index at the end. Each torrent has its own choice under Details: **Use the default**, **On** or **Off**. It is a little slower than the usual order, which favours the rarest pieces, and a torrent downloaded in order is harder on the peers that have it, so leave it off unless you want to preview.

### Speed limits

- **Per torrent:** under Details, **Download KB/s** and **Upload KB/s** limit one torrent. Empty means no limit of its own. The torrent is held back whenever it has taken more than its share, so its speed stays near the limit on average, but it can come in bursts and a limit below about 50 KB/s is rough.
- **Upload limit for the whole client:** **Upload limit (KB/s)** in the torrent client card (`torrent.upload_limit_kb`). Empty means no limit. This is the default. `0` switches uploading off: the built-in client sends data to no one, and downloading keeps working. Mediarium refuses a fraction or a negative number. Some trackers need you to share, and private trackers may ban accounts that don't seed, so use `0` with care. This limit is separate from the download limit in Settings. It applies in the same hours as the download limit ("Only from ... to ...", see [Speed and space](#speed-and-space)).
- The limit of one torrent, the upload limit and the download limit all apply together. The slowest one wins.

### Categories and save folders

A category files torrents in a folder of their own. Under **Categories** in the torrent client card, add a name and, if you like, a folder name, then pick which category each kind of download gets: **Movies**, **TV shows**, **Music** and **Books**. With none picked (the default) torrents are saved in `incomplete/queue-N` as always.

- With a category, a torrent is saved in `incomplete/<folder>/queue-N`, inside the downloads working folder, for example `incomplete/movies/queue-12`. The folder is made when the first torrent needs it. A category without a folder name uses the working folder itself.
- A folder name is one plain name. It cannot contain `/`, `\`, `:` or similar characters. It cannot start with a dot or with `queue-`. Two categories cannot share a folder. You can have up to 12 categories.
- The category is chosen when a torrent starts, and kept: changing the categories later never moves a download that is already running or paused.
- Activity shows the category next to the word torrent on each row, and under Details.
- The [clean-up](#clean-up) looks inside the category folders and removes a folder once nothing is left in it.

### Seeding rules for one indexer

Private trackers have their own rules. On **Settings > Finding releases > Indexers & Search**, a torrent indexer has **Seeding rules**: **Seed until ratio** and **or for hours**. (The ratio is how much you uploaded divided by the size of the torrent.) A torrent from that indexer stops seeding at the first of the two that is reached.

- With an [external download client](#how-a-download-goes), the limits are sent to the client when the torrent is added, and the client enforces them.
- An empty box follows the global limit (`torrent.seed_ratio_limit` and `torrent.seed_time_limit_h`).
- `0` means don't seed at all, even when the global limit would let it.
- To have no limit of that kind even when the global one has a limit, type `unlimited` (the API holds it as `-1`).
- A rule applies to torrents that start downloading after you save it.

Mediarium remembers which indexer a release came from when it grabs the release. This is true whether you picked the release or an automatic search did. A torrent with no indexer (a magnet link you pasted, or a search too old to remember) uses the global limit. So does a torrent from an indexer without a rule.

### Opening the port on your router

**Open the port on my router** (`torrent.port_mapping`, on by default, as the built-in client always did) asks the router to forward the listen port to this machine, so peers can connect to you. It tries UPnP first and NAT-PMP if no UPnP router answers. The torrent client card shows the answer next to **Router port**:

- **open:** "the router forwards port 58264 (UPnP)", or NAT-PMP. If the router gave another port, that one is shown.
- **not mapped:** no router opened the port. Forward it yourself if peers can't reach you.
- **not used:** the switch is off, or a VPN or proxy carries the torrent traffic (nothing listens on your home connection then).
- **checked when the first torrent starts:** the client only runs, and so only asks, while a torrent downloads or seeds.

The request is made when the client starts. The port is taken off the router when the client stops. Routers answer UPnP and NAT-PMP only to machines on the same network, so Docker's default bridge network usually finds no router. Run the container with host networking to use this, or forward the port yourself as described above. When you switch the option off, Mediarium removes the mapping at once. `GET /api/downloads/torrent-options` returns the result as `portMapping` (`state`, `method`, `port`, `externalIp`).

**Let torrents use trackers on my own network** (`torrent.allow_local_addresses`, off by default) decides whether a torrent may use trackers, web seeds and magnet addresses on your home network or on the machine that runs Mediarium. A torrent can name any address, so Mediarium refuses these by default. It also refuses a UDP tracker at such an address. Turn this on only if you run a tracker or web seed at home, over a LAN or Tailscale. It applies when Mediarium restarts. Peers are not affected: other computers on your network can still send and receive pieces. Mediarium reads the answer of an HTTP tracker only up to 1 MB, which is far more than a real tracker sends. In the API, it is `allowLocalAddresses` in `GET` and `PUT /api/downloads/torrent-options`.

### For scripts

Administrators only: `GET` and `PUT /api/downloads/torrent-options` (`sequentialDefault`, `skipJunk`, `packOnlyWanted`, `uploadLimitKB`, `portMapping`, `seedFromLibrary`, `categories`, `categoryByKind`), `GET` and `PUT /api/queue/{id}/torrent` (`sequential` as `default`, `on` or `off`, `downLimitKB`, `upLimitKB`), `PUT /api/queue/{id}/torrent/files` (`skip`, the list of file paths to leave out), and `GET /api/indexers/seed-rules` with `PUT /api/indexers/{id}/seed-rules` (`ratio`, `hours`; `null` follows the global limit, `0` is don't seed, `-1` is no limit). In `torrent-options`, `uploadLimitKB` is `null` for no limit and `0` for no uploading; send `-1` to clear the limit.

## Usenet connections

Your Usenet provider lets each login open only a set number of connections at once. Your plan says how many. Mediarium keeps to the number you set on the server for all downloads together, so two downloads at once share it. A new server starts at 10. Raise it when you know that your plan allows more.

If the provider says "too many connections", Mediarium lowers the number, waits a little and tries again. This usually happens when another program, such as SABnzbd, uses the same login. After five minutes, Mediarium tries a higher number again, doubling it up to the number you set. The download carries on during this time. The connection check that runs in the background every half hour (`monitor.interval_minutes`) and the **Test** button leave a login alone while downloads use it. A login that is full of Mediarium's own connections would only refuse one more. After several minutes of refusals, the download stops, and the queue says: "Your Usenet provider says there are too many connections on this login. If another program (like SABnzbd) uses the same account, stop it or lower the number of connections here." The **Test** button says the same. The number that Mediarium settled on is in the report from **Copy for support** (Settings > System > Logs and errors).

**Find the right number.** Under each Usenet provider in **Settings > Downloading > Usenet**, this button opens connections to the provider one at a time, up to the number you set. It stops when the provider says there are too many. Then it closes the connections and tells you how many it opened. If that is fewer than you set, **Use N** sets it for you. If the provider refuses even the first connection, something else is holding the login. That can be another program, or Mediarium itself a few minutes ago, because providers take a while to notice a closed connection. The message says so. The button does not run while a download uses the server (`POST /api/usenet-servers/{id}/probe`, administrators only; the answer has `accepted`, `requested`, `refused` and a `message`).

When the provider keeps refusing connections, the dashboard's **Needs your attention** list also says so (for example "news.example.com allows fewer connections than you set"), with a button to the test. It stays there for twelve hours after the last refusal.

Using SABnzbd or NZBGet instead? See [SABnzbd and NZBGet](#sabnzbd-and-nzbget).

Connections close when a download finishes, fails or is cancelled, and when you remove or switch off a server or change its address or login. Lowering the number of connections takes effect at once, even for a download that's running.

### How much each provider delivered

**Settings > System > Statistics** has a **Usenet providers, last 30 days** card (administrators only). For each news server, it shows how much the server delivered, how many articles it delivered, and how many it did not have (Mediarium asked for those on the next server). This helps you decide whether a block account or a second plan is worth keeping. Only the built-in downloader counts. SABnzbd and NZBGet do not say which server served what. Mediarium saves the counts every minute and keeps them for about two years. A server that you remove takes its counts with it. Under it, **Usenet providers, month by month** adds the days up for each calendar month (UTC) for the last 6, 12 or 24 months, with a total. This helps when a provider is paid by the year. Months before 4.0 are empty. Scripts: `GET /api/stats/usenet-months?months=12`, and `servers` in `GET /api/stats/indexers` (#167, nexus4004).

## What is checked when you save

Every field in Settings points out a mistake under the box when you leave it, or when you press the button, before anything is sent. The server checks the same things, so a script can't save a value the page would refuse.

- **Usenet servers:** the server is a bare host name or IP address (`news.example.com`, no `https://`, no port and no path), the port is 1 to 65535, connections are 1 to 100 and the priority is 0 to 99. A username and password go together.
- **Torrents:** the listen port is 0 (use the default) or 1 to 65535. The seed ratio is 0 to 1000 and the seed time is 0 to 87,600 hours. For both, empty means unlimited and 0 means don't seed.
- **Downloads at the same time:** a whole number from 1 to 500.
- **VPN:** the endpoint is `host:port` with a port from 1 to 65535, the two keys are 44-character WireGuard keys, and the tunnel address is an IP address with an optional `/prefix`.
- **Folders:** each folder must be a full path, starting with `/`, a drive letter such as `D:\`, or a network path such as `\\server\share`. A custom movie file name must include the movie's title and an episode file name its season and episode; both use only known tokens and can't contain `/` or `\` (see [library.md](./library.md#file-names)).

Only what you change is checked, so a value an older version saved never stops you saving something else.

## Debrid services (Real-Debrid, TorBox, Premiumize)

Instead of downloading torrents itself, Mediarium can hand them to a debrid service. This is a paid service that downloads the torrent on its own servers. Mediarium then downloads the finished files from it over https into the download's folder, where unpacking and import work as for any other download.

- **Set up:** **Settings > Downloading > Torrents > Debrid service**. Pick **Real-Debrid**, **TorBox** or **Premiumize**, paste your API key (Real-Debrid: real-debrid.com/apitoken; TorBox: torbox.app/settings; Premiumize: premiumize.me/account), press **Test** to see the account and when its premium ends, then **Save**. Most downloads need a premium account.
- **The built-in torrent client can stay off.** Torrent sites are still searched while a debrid service is set, and torrent releases go to the service. No torrent traffic leaves your home, nothing is seeded from here, and the VPN for torrents isn't needed for them. Seeding settings don't apply.
- **Progress:** the first half of the bar is the service downloading the torrent, the second half is Mediarium bringing the files home. A download that was paused or interrupted carries on where it stopped, also after a restart, without adding the torrent to the service again.
- **A link that runs out part way.** The download links from a service are good for only a few hours (about three for TorBox), so a very big file can outlive its link. A link can stop working in three ways: the service refuses it (HTTP 401, 403, 404 or 410), the service is busy, or the connection drops half way. Then Mediarium keeps the part it has, asks the service for a fresh link to the same file, and carries on from the bytes already on disk with an HTTP Range request. The queue says so, for example "The link ran out, asked TorBox for a new one and carried on from 3.2 GB". If the server ignores Range and sends the whole file again, that file starts over from the beginning. Mediarium asks for a fresh link up to three times in a row without progress, with a pause that grows each time. A try that brings more bytes home starts the count again. This works the same for Real-Debrid, TorBox and Premiumize.
- **When the service gives up** (no one sharing it, a dead or harmful torrent), or nothing moves there for 6 hours, the release is blocklisted and, with automation on, the next-best one is tried, as with a stalled torrent.
- Samples, notes and (when that is set) other seasons of a pack are left out, as with the built-in client (see **Torrent options**). Before the files are brought home, Mediarium checks that the downloads folder has room for them and stops with a plain message when it doesn't.
- When the files are home, the torrent is removed from your account on the service, so it doesn't use up your slots.
- The service's API key is stored encrypted. Requests to the service go through the proxy set for indexers, if you have one (Settings > Downloading > VPN and proxy > Proxy).
- Mediarium never mounts anything or streams from the service: no special container permissions are needed.

### Premiumize

Premiumize works like the other two, with a few differences.

- **Where to find the API key:** sign in at premiumize.me and open [premiumize.me/account](https://www.premiumize.me/account). The key is on that page. Paste it into the **API key** box. It is stored encrypted, like the other keys.
- **What the Test button does:** it asks Premiumize for your account (`/account/info`) and shows your customer number, the date your premium ends and how much of this month's fair-use limit is used. A wrong key is reported as such. A free account is accepted by the test, but Premiumize refuses most downloads on it.
- **Cached torrents are instant.** Premiumize keeps torrents other people already downloaded. When you grab one of those, Mediarium reads the file list straight away and starts bringing the files home, without adding anything to your account. Everything else becomes a normal transfer on your account, and the first half of the progress bar follows it.
- **Cached tags and ranking** work as for TorBox, see below.
- **Clean-up:** when the files are home, Mediarium deletes the transfer and the folder it made in your Premiumize cloud storage, so the finished torrent doesn't use up your space. Anything else in your cloud storage, and other transfers on the account, are never touched.
- **Limits and manners:** Premiumize has a monthly fair-use limit that every transfer counts against (the Test button shows how much is left). Mediarium asks for the list of your transfers at most once every 5 seconds, no matter how many downloads are waiting, and only while a torrent is waiting on Premiumize or the Activity page is open. If Premiumize answers "too many requests" (HTTP 429), Mediarium waits and tries again at the next check instead of giving up on the download.
- **When Premiumize gives up** (an error, a time-out, a banned torrent) the release is blocklisted with Premiumize's own message, as with the other services.
- **Private torrents** are your own call: some trackers forbid debrid services. Mediarium doesn't check.
- Requests go through the proxy set for indexers, if you have one, and only to premiumize.me, only while Premiumize is the chosen service.

### Releases that are already cached (TorBox and Premiumize)

TorBox and Premiumize keep torrents other people already downloaded. When you grab one of those, it is ready at once. They will tell Mediarium which torrents they have, so you can see them and have them preferred.

- **In the release list:** a green **Cached** tag on a release means TorBox or Premiumize (whichever you chose) already has it. Mediarium asks once per search, for the whole list, and remembers the answer for 5 minutes. A release with no tag is either not cached or not known: some indexers give no torrent hash, and a plain .torrent link is not downloaded just to find out.
- **In automatic searches:** among releases of the same quality, Mediarium picks a cached release before one that has to be downloaded first. The quality profile comes first. A release that the profile refuses is never picked for being cached, and a cached release of lower quality never wins over a better one. The delay profile, size limits, blocklist and the order of your indexers and protocols work as before, so a cached release is not treated specially there. When two releases score differently under the profile's preferred terms, the higher score still wins.
- **Settings > Downloading > Torrents** (with TorBox or Premiumize chosen):
  - **Prefer releases TorBox already has** (or Premiumize) is on by default for both. Turn it off and Mediarium stops asking the service about torrents: no tags and no ranking, and no hashes are sent (`debrid.prefer_cached`).
  - **Accept a lower score for a cached release** is off by default. Turn it on and a cached release also wins over a higher-scoring one of the same quality (`debrid.cached_lower_score`). It still never wins over a better quality.
- **What is sent:** only the info hashes of the torrents in the results, to TorBox's `checkcached` call or Premiumize's `cache/check` call. Nothing else.
- **If the service is slow or unreachable,** the search carries on without the information, after waiting at most 5 seconds. Mediarium then leaves it alone for a minute before it asks again. A failed check never stops a search or a download.
- **Real-Debrid** has no cache check: it turned off its availability endpoint (`instantAvailability`) at the end of 2024, and its API documentation no longer lists it, so nothing is marked or preferred when Real-Debrid is the service.
- The tag shows in the release lists of movies, shows and books, and in the main search. Music release lists don't show it yet.

## Download clients (qBittorrent, Transmission, RDT-Client, Decypharr)

If you already run a torrent client, Mediarium can hand torrent releases to it instead of downloading them itself. It works with qBittorrent, with Transmission, and with programs that copy qBittorrent's web interface, such as RDT-Client and Decypharr. The client downloads the torrent into its own folder and can keep seeding it there. When it's done, Mediarium imports the files straight from that folder. It never moves or renames the client's files, and deletes them only when you stop or remove a download before it finished, or when you switch on removal after import (see [How a download goes](#how-a-download-goes)).

A download client and a debrid service can both be set up at the same time. Torrents then go to the download client unless an indexer sends them elsewhere: each torrent indexer has a **Where torrents go** choice, so a private tracker can go to your download client (and seed there) while public indexers go to the debrid service (see [Where torrents go](./indexers.md#where-torrents-go)). The built-in torrent client can stay off: torrent sites are still searched while a download client is set.

**Set up:** Settings > Downloading > Torrents > **Use your own torrent client**. Pick the client, then fill in:

- **Address:** where you open its web page, for example `http://192.168.1.10:8080`. In Docker, use the client's container name if both are on the same network (`http://qbittorrent:8080`).
- **User name** and **Password:** the web login. Leave them empty if the client lets Mediarium in without one. The password is stored encrypted and never shown again.
- **Category:** Mediarium adds torrents in this category (`mediarium` if you never set anything), so they are easy to find in the client. Each torrent also gets a tag like `mediarium-q12`. Mediarium uses the tag to find the torrent again, with or without a category. You can clear this field. If you fill in a category for some kinds and leave this one empty, a kind without its own category is added with **no category**. Mediarium uses `mediarium` only when this field and all four kind fields are empty.
- **Category for movies, TV shows, music and books:** optional. Fill one in to keep that kind of download in its own category (for example `movies` and `tv`), which is handy when the client moves finished files by category. An empty one uses the main category (or none, if you cleared that too, see above), so nothing changes if you leave them all empty. A torrent added earlier under the main category is still shown as Mediarium's. In Transmission the category is a label.

Press **Test** to check the address and login (it shows the client's version), then **Save**.

### qBittorrent

Use the address and login of qBittorrent's Web UI (**Tools > Options > Web UI** in qBittorrent). Mediarium needs to see qBittorrent's download folder, so mount the same folder into both containers. If you mount one parent folder (for example `/data`) into both, with the same path inside each, you need no path mapping. Imports can then use hardlinks instead of copies. A hardlink is a second name for the same file on the disk, so it uses no extra space.

### Transmission

Pick **Transmission** and use the address of its Web UI, for example `http://192.168.1.10:9091` (in Docker, `http://transmission:9091`). Mediarium adds `/transmission/rpc` itself. If you set a user name and password in Transmission (`rpc-authentication-required`), enter them; otherwise leave them empty. Transmission needs to be **version 3.00 or newer**: Mediarium marks its torrents with **labels** (the category, and a tag like `mediarium-q12`), which older versions don't have. As with qBittorrent, mount the folder Transmission downloads to into the Mediarium container, and set the path mapping if the paths differ. If Transmission's `rpc-host-whitelist` is on, add Mediarium's address to it.

What Mediarium does with it: it sends the magnet link or the torrent file and follows the progress. When you press **Pause**, **Resume** or re-check in Activity, it does the same in Transmission. **Pause** on a download in the queue pauses the torrent in the client too (qBittorrent 4 and 5 alike), and **Resume** starts it again. A torrent that you pause in the client yourself stays paused and does not count as stalled. When you switch on **Remove from the client after import**, Mediarium removes the torrent after the import. A tracker error in Transmission does not fail a download. A local error (disk full, files gone) does. This was only tested against a copy of Transmission's RPC, not a real Transmission, so please say how it goes.

### RDT-Client

RDT-Client sends torrents to Real-Debrid or another debrid service and downloads the finished files to its own folder. Add it with its address and login, and pick **RDT-Client**. If you set RDT-Client to download real files, nothing else is needed beyond the shared folder. If you use its symlink mode, set **Symlinks may point into** as for Decypharr below.

### Decypharr

Decypharr gives each finished torrent a folder of symlinks that point into its rclone mount of your debrid account. Mediarium refuses symlinks in downloads unless you say where they may point:

- Mount Decypharr's rclone mount into the Mediarium container at the **same path** Decypharr uses (for example `/mnt/remote`), and also into your media server's container, since the library gets links to it.
- Set **Symlinks may point into** to that mount, as Mediarium sees it (`/mnt/remote`).

A symlink is then imported as a new symlink to the same file, but only when the file it finally leads to is inside that folder. Links that lead anywhere else, through other links or `..`, are refused, and the download fails with a message saying so. Real files are imported the usual way.

The same setting is on the Usenet card too, for downloaders that pretend to be SABnzbd and hand over symlinks (AltMount, NzbDav, AIOStreams, Decypharr). It is one setting: change it in either place and both cards show it. See [Symlinks from a Usenet downloader](#symlinks-from-a-usenet-downloader).

### Path mapping

The client reports where it saved a torrent as it sees it. If it runs in another container or on another computer, that path can be different inside Mediarium. Fill in both fields:

- **The client's folder:** the folder as the client reports it, for example `/downloads`.
- **The same folder in Mediarium:** that folder as Mediarium sees it, for example `/data/torrents`.

A download the client saved at `/downloads/Movie.2024.1080p` is then looked for at `/data/torrents/Movie.2024.1080p`. Leave both empty when the paths are the same. When Mediarium can't see a finished download, it fails with a message that points here.

### How a download goes

- The magnet link or `.torrent` file is sent to the client. The progress bar follows the client's progress. Pausing in Activity leaves the torrent in the client; resuming picks it up again, also after a restart, without adding it twice. Stopping a download, or removing one that hasn't finished, takes the torrent out of the client too (see below).
- If the client says the torrent has an error, or nothing moves for 6 hours, the torrent is removed from the client with its files, the release is blocklisted and, with automation on, the next-best one is tried.
- When the torrent is done, the download's own folder (`incomplete/queue-N`) gets a link to each of the torrent's files. For a single-file torrent that's only that one file, never other files that sit next to it in the client's folder. Archives (RAR, ZIP, 7z) are unpacked into the download's own folder, not into the client's folder. Files are imported from the client's folder with a hardlink when possible, otherwise copied.
- Afterwards the download's own folder is cleaned up as usual. That removes only the links and what was unpacked, never the client's files.
- **When I stop or remove a download, remove it from the client too** is on by default (`downloadclient.remove_on_stop`, `removeOnStop` in `PUT /api/download-client`). It applies when you stop a download in Activity, remove it from the list, remove its movie or show, or press **Blocklist & search again**. Mediarium then also removes the torrent from the client, with what it downloaded, so you do not have to clean up there by hand. Mediarium touches only a torrent that it sent itself (it has the tag `mediarium-q12` for that download), and only one that has not finished downloading. A torrent that has finished stays and keeps seeding. A download that was already imported is never touched. A torrent that was in the client before Mediarium sent it is left alone. **Blocklist & search again** removes the torrent even when it had finished, because Mediarium throws that release away. Pausing never removes anything. If the client is down or no longer has the torrent, Mediarium still removes the download from its own list and shows nothing. It writes the reason in the log. Switch the option off to keep every torrent in the client when you stop or remove a download.
- **Remove from the client after import** is off by default, so the torrent keeps seeding as long as the client wants it to. Switch it on to have the torrent removed once it's in your library. Its files go with it, unless they are symlinks (the library's links still need them) or the torrent was already in the client before Mediarium sent it. Mediarium removes only the torrent it sent for that download (it has the tag `mediarium-q12` for that download).
- **Seeding limits are sent to the client.** When Mediarium adds a torrent, it also gives that torrent its seeding limits. These are the global ones (`torrent.seed_ratio_limit`, `torrent.seed_time_limit_h`) or, for a torrent from an indexer with [seeding rules](#seeding-rules-for-one-indexer), that indexer's. The client then enforces them itself.
  - In qBittorrent they are the torrent's own share limits (ratio and seeding time in minutes). You can see them in the torrent's right-click menu under **Limit share ratio...**.
  - Mediarium sends them in the add call and again with `setShareLimits` on the torrent's hash, so qBittorrent 4 and 5 both take them.
  - A rule with only hours sends "no ratio limit" next to the time, so the time limit is enforced whatever ratio limit qBittorrent has itself.
  - A kind that is empty is sent as "no limit". With both empty, Mediarium sends nothing and the client keeps its own defaults.
  - A limit of `0` (don't seed) is sent as ratio `0`, so the client stops the torrent as soon as it has finished. What it does then (pause or remove) is its own setting.
  - Transmission only gets the ratio, because it has no total seeding time. (Its idle limit is something different.)
  - RDT-Client, Decypharr and other programs that copy the qBittorrent API may ignore the limits. That never fails the download.
- **The client decides what happens at the limit.** In qBittorrent this is a global setting, and Mediarium does not change it. To have qBittorrent remove, pause or stop the torrent at the limit, set **then** (pause, stop or remove torrent) under Options > BitTorrent > Seeding Limits in qBittorrent. This is separate from **Remove from the client after import**, which removes the torrent as soon as it is in your library, whatever its limits are. Mediarium sets the limits when it adds the torrent. If you change a rule later, torrents already in the client keep their old limits.
- The VPN settings for the built-in torrent client don't apply: the client handles its own traffic.

## SABnzbd and NZBGet

Mediarium downloads from Usenet by itself and that stays the default. If you already run SABnzbd or NZBGet, you can have Mediarium hand Usenet releases to it instead. The downloader fetches, repairs and unpacks into its own folder, and when it is done Mediarium imports the files straight from that folder. It never moves or renames the downloader's files. They are only deleted when you stop or remove a download before it finished, or when you switch on removal after import (see below).

**Set up:** Settings > Downloading > Usenet > **Use SABnzbd or NZBGet** (the last card on the page). Pick the downloader, then fill in:

- **Address:** where you open its web page, for example `http://192.168.1.10:8080` for SABnzbd or `http://192.168.1.10:6789` for NZBGet. In Docker, use the container name if both are on the same network (`http://sabnzbd:8080`). Tools that pretend to be SABnzbd (AltMount and similar) usually answer only under `/sabnzbd`, so type the address with it, for example `http://192.168.1.10:8084/sabnzbd`; Mediarium tries both forms.
- **API key** (SABnzbd): in SABnzbd under Config > General. It is stored encrypted and never shown again.
- **User name** and **Password** (NZBGet): the `ControlUsername` and `ControlPassword` from NZBGet's settings (Security). Stored encrypted.
- **Category:** NZBs are added in this category (`mediarium` if you never set anything). It has to exist in the downloader already: in SABnzbd under Config > Categories, in NZBGet under Settings > Categories. That is also where its download folder is set. As with torrent clients, you can clear it when you fill in a category for some kinds: a kind without one then gets no category.
- **Category for movies, TV shows, music and books:** optional, to keep each kind in its own category and folder.
- **Priority:** Low, Normal, High or Force. Mediarium sends it with every release.
- **Send Usenet releases to SABnzbd** (or **NZBGet**): the switch that makes it the downloader. It is off until you turn it on, so you can save and test everything first. Off, or with no downloader chosen, Mediarium uses the built-in downloader. Turning it on does not change what is already downloading.
- **Let SABnzbd fetch the NZB file itself** (or **NZBGet**): off by default. When it is off, Mediarium gets the NZB from the indexer, checks it (no programs or scripts in it, not the same NZB as an earlier download of the title, and the other checks under [Checks on releases](#checks-on-releases)) and sends the file. When it is on, Mediarium sends only the link. The indexer's address, which holds your key, then ends up in the downloader, and Mediarium cannot check the file first. A release that only Mediarium can open (an indexer that needs its sign-in, or an NZB you uploaded) is always sent as a file.

Press **Test**. It says which part is wrong: that nothing answers at the address, that the API key or the login was refused, that the address is something else than SABnzbd or NZBGet, or that a category doesn't exist in the downloader (it names the category). On success it shows the downloader's version. Then **Save**.

The Usenet provider is then the downloader's business: Mediarium doesn't need a news server of its own while the switch is on, and the "No Usenet provider added" warning goes away.

### Symlinks from a Usenet downloader

Some tools pretend to be SABnzbd and hand over symlinks that point into a mounted drive: AltMount, NzbDav, AIOStreams and Decypharr. To import them, set **Symlinks may point into** on the Usenet card (under **Path mapping**) to that mount, as Mediarium sees it (for example `/mnt/remote`). It is the same setting as on the Torrents card, so you only set it once. Mediarium links to the file in that folder and never copies it. Links that lead anywhere else are refused. With the field empty, symlinks are not imported.

With **Remove from SABnzbd after import** on, a job whose files are symlinks is removed from the downloader **without its files**, and Mediarium leaves its folder alone, because the library's new links still need them. Real files are removed as before.

### Path mapping

The downloader reports where it saved a finished download as it sees it. If it runs in another container or on another computer, that path can be different inside Mediarium. Fill in both fields, exactly as for a [torrent client](#path-mapping): **The downloader's folder** (for example `/downloads/complete`) and **The same folder in Mediarium** (for example `/data/usenet/complete`). Leave both empty when the paths are the same. Mounting one parent folder (for example `/data`) into both containers, with the same path inside each, needs no mapping and lets imports use hardlinks instead of copies. When Mediarium can't see a finished download, it fails with a message that points here.

### How a download goes

- The NZB is sent to the downloader with the category of its kind and your priority. Mediarium keeps the job's id in the download's own folder (`incomplete/queue-N`), so a restart or a retry picks the job up again instead of sending it twice.
- Mediarium asks every few seconds how it is doing. The progress bar follows the downloader's. Waiting, downloading, paused, "checking and unpacking" (repair and unpack) and done are shown the same way as for torrents, on the Queue tab and under Activity > Download clients.
- When the job is done, the download's own folder gets a link to each file in the downloader's folder, and the import goes on as for any download. Files are imported with a hardlink when possible, otherwise copied. Mediarium does not repair or unpack in the downloader's folder: the downloader already did.
- **If the downloader gives up** on a release (SABnzbd's history says Failed, NZBGet's says FAILURE or WARNING such as too many articles missing, a repair or unpack that failed, or a password), that is the release's fault: it goes on the [blocklist](#when-a-download-fails), the job is removed from the downloader with what it had, and with automation on the next-best release is tried, exactly as for a failure of the built-in downloader.
- The downloader's own trouble (a full disk, a folder it can't write to, NZBGet failing to move the files) is not held against the release. It is not blocklisted, the job stays in the downloader for you to look at, and the download fails with a message saying so. **Retry** removes that failed job from the downloader before it sends the release again, so it is not there twice. The same goes for a job deleted by hand in the downloader.
- **Pause** in Mediarium pauses the job in the downloader, and **Resume** starts it again. A download left paused in the downloader by hand keeps waiting there.
- **When I stop or remove a download, remove it from SABnzbd too** (or NZBGet) is on by default (`usenetclient.remove_on_stop`). When you stop a download, remove a download, remove its movie or show, or press **Blocklist & search again**, Mediarium also removes the job from the downloader, with what it downloaded. It touches only a job that Mediarium sent and that has not finished. A finished job stays, and a download that was already imported is never touched.
- **Remove from SABnzbd after import** (or NZBGet) is off by default, so Mediarium deletes nothing there. Switch it on to have the job removed once it is in your library. Neither SABnzbd nor NZBGet deletes the files of a finished job when you remove it from outside. So Mediarium deletes the release's folder in the completed folder itself. The links in your library stay. Mediarium does this only for a real folder inside the completed folder that you set in the path mapping, never for a library folder. With no path mapping, it deletes nothing. When SABnzbd saved a job as one file (it then names the file, not a folder), Mediarium deletes that file and its own folder if it has one. A file that lies directly in the completed folder is removed on its own, never the completed folder.
- **The [clean-up](#clean-up)** also clears old jobs from the downloader's history, but only in Mediarium's categories. A failed job goes two days after it failed, unless a download in Mediarium still points at it (one you can still retry). A finished job goes after two days too, but only when **Remove from SABnzbd after import** (or NZBGet) is on. Mediarium deletes its folder the same way as above. Jobs in other categories are never touched. `POST /api/system/cleanup` says how many jobs went in `clientJobs`.

Not supported: the downloader's own post-processing scripts (it keeps them), changes to the downloader's settings, and the speed limit of Mediarium (it applies only to the built-in downloader). This was only tested against copies of the SABnzbd and NZBGet web APIs, not the real programs, so please say how it goes.

Scripts (administrators): `GET` and `PUT /api/usenet-client` (the secrets are `apiKey` and `password`, write only), `POST /api/usenet-client/test`, `GET /api/usenet-client/jobs?scope=mine|all`, `POST /api/usenet-client/jobs/{id}/pause|resume|remove|remove-files`.

## Soulseek for music

Music can also come from [Soulseek](https://www.slsknet.org), through your own [slskd](https://github.com/slskd/slskd), the Soulseek client with a web page. Mediarium never connects to Soulseek itself: slskd does, with your Soulseek account and the files you share.

- **Setting it up.** Run slskd. Make an API key with the `readwrite` role (under `web > authentication > api_keys` in `slskd.yml`). Mount slskd's downloads folder into Mediarium's container too. Then open **Settings > Downloading > Download rules > Soulseek through slskd (optional)** and enter slskd's address (for example `http://192.168.1.10:5030`), the key and the downloads folder as Mediarium sees it. **Save** checks that slskd answers with the key, that Mediarium can see the folder, and that slskd is logged in to the Soulseek network. If you leave the folder empty, Mediarium saves it but says that Soulseek is skipped on albums until you fill in the folder. The card shows only while music is switched on.
- **Finding an album.** **Choose a release** on an album also asks Soulseek, together with your indexers. A Soulseek search takes up to a minute. Each try waits about 20 seconds, and there are up to three tries with fewer words. Mediarium adds one more try with German umlauts written out ("fuer" for "für") when the artist or album has any. Each user's folder with the album's tracks is one release. It is named after the folder with its format (FLAC, FLAC 24bit, MP3 320...), and the source says **Soulseek** and the user's name. Folders with the whole album come first, then users with a free upload slot, a short queue and a fast connection. A folder with fewer tracks than the album, or a user whose upload slots are all busy, says so.
- **Queue and speed.** In the release list, the column that shows seeders for torrents shows "Free slot" or "N in queue" for a Soulseek user, with their upload speed. Folders with a free slot and the shortest queue are listed first.
- **What Choose a release says about Soulseek.** The table behind "Searched ... indexers" (press **Show details**) has a **Soulseek (slskd)** row, so you can always see whether Mediarium asked Soulseek. The row can say: "3 folders found", "Nothing found", "Not set up" (it names what is missing: the address, the key or the downloads folder), "Music is switched off", "slskd did not answer" with the reason, or "slskd is not connected to the Soulseek network (state: ...)". The last one means that the slskd web page works but slskd itself is not logged in to Soulseek. Look at slskd's own **System** page and log. Mediarium leaves the row out when none of the Soulseek settings are filled in. Each search also writes a line that starts with `soulseek:` to **Settings > System > Logs and errors**. It shows the words searched for, how many users answered, how many folders came back and how long it took.
- **In slskd.** The search shows up on slskd's **Searches** page, named after the artist and album. Mediarium leaves it there for an hour and then removes it, so slskd's list does not fill up.
- **Downloading.** When you pick a release, Mediarium asks slskd for that user's audio files. If a song fails, Mediarium asks for it again from the same user, up to twice, before it gives up on the release. Activity follows the download like any other. Soulseek users often have queues, so a download may wait. Mediarium gives a user up to 6 hours to start sending (you can change this with **Longest wait in a user's queue**) and 30 minutes without any data once it has started. Then it cancels the waiting files in slskd and puts that user's release on the blocklist, and you can pick another. A download that has only waited for a minute gives its place in the download line to the next one, so it does not hold up your other downloads. The wait counts from the last time any song came, so Mediarium gives up in the same way on a user who sent some songs and keeps the rest in a queue. If slskd no longer lists a song (it was restarted, or its list was cleared), Mediarium asks for it again. The same happens if the user goes offline or some files fail.
- **Importing.** When every file is in slskd's folder, Mediarium imports them like any album: tagged, renamed and put in your music folder. The files in slskd's folder stay where they are, so slskd keeps sharing them. Delete them there when you want the room back.

### Soulseek in automatic searches

By default Mediarium asks Soulseek only when you press **Choose a release**. Switch on **Use Soulseek in automatic searches** in the same card to let it search by itself too: the scheduled searches, **Search now**, and the search after you add an artist or album. It works without any indexer.

- **Which folders it takes.** Nobody looks at the result, so the rules are stricter than in **Choose a release**. The folder's name must fit the artist and the album. The folder must have at least as many songs as the album, and not far more. The quality must be in the artist's quality profile. If Mediarium doesn't know the album's track list yet, it takes nothing from Soulseek. An album that a user keeps in one folder for each disc is not taken.
- **Which source to try first.** You can choose an order of Soulseek, Usenet and torrents. Mediarium takes the best release of the first source that has one your profile accepts. If that source has nothing, or slskd is not connected, it tries the next one. Sources after that one are not asked. With **Best quality, from any source**, Mediarium asks all of them and takes the best quality. When the quality is the same, your indexers win. The order is used only while automatic searches use Soulseek. New releases from an indexer's feed (RSS) are still taken when they appear, whatever the order is.
- **When a user can't send the files.** Mediarium puts that user's release on the blocklist, cancels the files that still wait in slskd, and searches again. Another user with the same folder can then be picked. After three users in a day, Mediarium leaves Soulseek out for that album and uses your other sources.
- **Longest wait in a user's queue.** The default is 6 hours. Choose a shorter time to move on sooner. It also applies to releases you pick yourself.
- **Fewer albums in each scheduled search.** A Soulseek search takes up to a minute and a half, and the network blocks people who search too much. So one scheduled search looks for 10 albums and not 25. The next one carries on where it stopped.

## Seeding

A finished torrent is imported straight away. It keeps seeding in the background until it meets its **seeding goal**. The goal is the seed ratio limit (`torrent.seed_ratio_limit`, uploaded divided by size, for example 2.0) or the seed time limit (`torrent.seed_time_limit_h`, hours), whichever comes first. A torrent indexer can have its own rules, and a torrent from it follows those instead (see [Seeding rules for one indexer](#seeding-rules-for-one-indexer)). When both boxes are empty, a torrent seeds until Mediarium stops or torrents are switched off. Empty is the default. Older versions saved `0` for this, and an update turned it into empty, so nothing changed for you. A `0` in either box now means **don't seed**: Mediarium stops the torrent as soon as it has downloaded, and the files stay for the import (a hardlinked library file is not affected). Some trackers need you to share, and private trackers may ban accounts that don't seed. Seeding does not survive a restart. When the goal is met, the torrent stops and Mediarium deletes its data from the downloads folder (see below).

### Seed from the library

You don't need two copies of a torrent's files to seed. There are two ways to have one.

**Hardlinks (nothing to switch on).** When the downloads folder and the library are on the same drive, Mediarium imports with a hardlink. A hardlink is a second name for the same file on the disk, so the data exists once. The torrent keeps seeding from the downloads folder while the library has its own, renamed name for the same data. When seeding is done, the download's name is removed and the library file stays. This is how it works today, for the built-in client and for qBittorrent, Transmission and the other [download clients](#download-clients-qbittorrent-transmission-rdt-client-decypharr). It needs one thing from you: the downloads folder and the library must be one mount in Docker (for example `/data/downloads` and `/data/media` inside one `/data` mount). Two separate mounts are two drives to Docker, and then every import is a copy.

**Keep seeding from my library (off by default).** If a hardlink is not possible, for example because the library is on another drive, an import is a copy and the data is on disk twice until seeding ends. Switch on **Keep seeding from my library** under **Settings > Downloading > Torrents** (`torrent.seed_from_library`, `seedFromLibrary` in `PUT /api/downloads/torrent-options`) to avoid that. It is only for the built-in torrent client. It applies to torrents you add after you switch it on.

What it does, step by step:

1. The torrent downloads and is imported as always. It seeds while this happens.
2. When the import is done, Mediarium starts the torrent again, reading the files from where they were imported (renamed or not). Every piece is checked against the torrent first. This reads all the data once, so a big torrent takes a while.
3. Only if every piece is good, the copies in the downloads folder are deleted. A file that is a hardlink of the library file is left alone. If anything doesn't match, nothing is deleted and the torrent keeps seeding from the downloads folder. The activity list says so.
4. The torrent keeps seeding under the same [seeding rules](#seeding-rules-for-one-indexer), and the upload counter carries on where it was. Files that were not imported (a `.nfo`, a sample) stay in the downloads folder and are seeded from there until the goal is met.
5. The torrent never downloads or writes anything again. Every half minute Mediarium checks that each library file it seeds from is still there with the same size and time. If you move, rename, replace, edit or delete one of them (an upgrade replaces the file, for example), the torrent stops seeding and the leftover files in the downloads folder go. Nothing in your library is ever deleted by this.

What it doesn't do:

- Seeding still doesn't survive a restart of Mediarium (see above).
- A file that was changed after the import by Mediarium itself (tags written to a music file, for example) is no longer the same data, so that torrent keeps seeding from the downloads folder.
- Files taken out of a RAR or ZIP can't be matched to the torrent, so they are not used.
- A download that was imported in a way that replaced an older file, or that you imported by hand, isn't re-pointed.

**qBittorrent, Transmission and other clients.** Mediarium doesn't move their files and doesn't change where they seed. qBittorrent can move a whole torrent to another folder, but not file by file to renamed library names, so a safe version of this isn't possible there. Use the hardlink setup above: mount one parent folder into both containers, with the same path inside each, leave **Remove from the client after import** off, and set the share limits in the client. The library file and the seeding file are then the same data.

## Downloads at the same time (the download line)

Downloads run in a line. **Downloads at the same time** (**Settings > Downloading > Download rules**, saved as `downloads.concurrent`) is a number from 1 to 500 and starts at **1**, the safest choice. Usenet and torrents share the number, so 1 means one download in total. A high number is for a [download client](#download-clients-qbittorrent-transmission-rdt-client-decypharr) such as qBittorrent, which can run a hundred torrents side by side, as it did for Radarr and Sonarr.

The built-in downloaders keep their own limit, however high the number is. Built-in Usenet downloads run at most as many at once as your provider allows connections (never fewer than 5, never more than 50). Built-in torrents run at most 20 at once. The rest wait in line. With the built-in clients, more downloads at once mostly share the same bandwidth anyway, so a handful is usually enough.

- **A download keeps its place for the whole trip:** downloading, repairing, unpacking and moving into your library. (Repairing uses PAR2 files, which are extra files posted with a release so that missing pieces can be rebuilt.) When it's done, or fails, the next one in line starts. A failed download waits in Activity to retry and doesn't stop the line.
- **Videos with no file extension are found.** Some releases hold a video with a random name and no extension. After unpacking, the built-in downloader reads the file header. If it is an MKV, MP4 or MOV video, Mediarium makes a hardlink (or a copy) with the right extension and imports that. The original name stays, so repair and retries still work. This does not apply to downloads that a SABnzbd, NZBGet or torrent client handles.
- **Releases that cannot be finished stop early:** Usenet posts lose articles over time. If articles are missing on all your servers and the release has no PAR2 repair files, or too few to rebuild what is gone, Mediarium stops at once instead of downloading the rest. The release goes on the blocklist and, when automation is on, the next-best release is tried. The reason shows in Activity and in Logs and errors as "Parts of a download are missing". A second Usenet provider from a different company often has the missing pieces.
- **Damaged articles are fetched again:** an article whose checksum doesn't match what it says was damaged on the way, so it is asked from your next Usenet server, and counts as missing when no server has a good copy.
- **One connection failing is not the end:** when a connection to your last (or only) Usenet server keeps failing while the others work, it waits a little and tries again. The download only fails when every connection to the server is failing.
- **An indexer limit does not blocklist anything.** Sometimes the indexer sends something other than an NZB file (its "request limit reached" answer, a sign-in page or a maintenance page). Then the download fails with that reason, but Mediarium does not blocklist the release, and it does not grab another release from that indexer in a hurry. The indexer would most likely send the same page again. So for six hours, the searches that Mediarium starts by itself (the scheduled search, the RSS check, **Search now**, the search after adding a title, IRC announces) leave that release alone on that indexer. The failed row in Activity says so. You can still choose the release yourself, or press **Retry**, at any time. Mediarium sends the "failed" notification for it once a day at most, and Logs and errors files it as **An indexer sent a web page instead of the file** (`indexer.not_nzb`).
- **Archives inside archives:** when nothing but more archives comes out of a release, Mediarium unpacks those too, up to three levels deep. A sample clip next to them makes no difference. An archive next to the real video, such as a zip of subtitles, stays packed.
- **Unpacking big releases:** Mediarium reads RAR volumes and writes the files in pieces of 4 MB. This matters on network shares and on file systems that run in a separate program, such as Unraid's user shares or mergerfs, where every small read or write is a round trip. A 75 GB movie used to take hours there. Now it takes about as long as the disk needs to copy it. Mediarium unpacks files straight into the download's own folder (under a temporary name, then renames them), so nothing is copied a second time. [Activity](activity.md) shows how much is unpacked while it runs. If an unpack takes more than a minute, the log says how far it is and how fast it goes (`unpack: still going`). If nothing is written for two minutes, the log warns that the disk or share may be stuck (`unpack: nothing has been written for a while`).
- **Shares that refuse permission changes:** some network shares, NAS boxes and NTFS or exFAT mounts don't allow changing a file's permissions. An unpacked file is simply left with the permissions the share gives it, and the unpack goes on. Other write errors, such as a full disk, still fail it.
- **Archives in folders:** a torrent or debrid download keeps its files in a folder of its own. RAR, ZIP and 7z files inside that folder (or any folder below it) are unpacked too, each one next to where it lies. A `Sample` folder is skipped. A file inside an archive can't be named like the files the app keeps for itself (`.mediarium-...`); an archive with such a name is refused.
- **Trouble on this machine isn't the release's fault:** when PAR2 repair or unpacking stops because the disk is full, a folder is read-only or not writable, or repair ran out of time, the release isn't blocklisted. The reason is shown and **Retry** tries again once it's fixed.
- **Obfuscated releases:** many releases are posted with random file names (`wFvDJHhDrbESDBLq.mkv`, `-Bz4tuzCT0GRU49jgjrQx.par2`). Mediarium would save a file with no name in its subject as `file_1.bin`. Instead, it uses the name in the article's own header when that name is readable or has a real extension such as `.rar`. Before repairing, Mediarium reads the real names from the PAR2 files. They also hold a fingerprint of the start of each file. Mediarium gives every matching file its real name back. Repair, unpacking and import then work as with any other release. Mediarium also gives par2 every file in the download, so par2 finds the data and recovery files whatever they are called. When a release truly cannot be repaired, the reason says how many recovery blocks are short.
- **Folders Mediarium can't write to are caught first:** before a download starts, Mediarium checks it may write to the folder the file will go in (or the closest folder above it that exists). If not, nothing is downloaded and the reason says which folder and why, instead of finding out after the whole download.
- **A torrent that's only seeding after it was imported doesn't hold a place.** The next download starts while it seeds.
- **Who goes first.** Everything a person starts (**Choose a release**, **Search now**, adding a title with a search, a bulk search, **Retry**) goes before everything the automatic searches added. Inside each group, it is first come, first served. [Activity](activity.md#the-download-line) shows the line as "Waiting in line", "Next in line", "3rd in line".
- **Paused and stopped downloads don't hold a place.** **Resume** puts a paused download back at the front of its group, and it starts when a place is free.
- **Changing the number.** Raising it starts waiting downloads at once. Lowering it never stops a running download. The running ones finish, and nothing new starts until fewer than the new number are running.
- **After a restart** the downloads that were waiting are still waiting and start about a minute after Mediarium starts. A download that was running comes back paused (see [Activity](activity.md#after-a-restart)).
- **Safe mode** (`MEDIARIUM_PAUSE_AUTOMATION`) starts nothing by itself. Waiting downloads come back paused, and a download you start yourself still runs. Mediarium still checks the download line and the speed schedule every minute, so a download you started outside the download hours begins when they do, and the speed limit follows its schedule.
- **Pause while someone is watching.** With **Pause downloads while someone is watching** on (`downloads.pause_while_streaming`, see [Pause downloads while someone is watching](./media-servers.md#pause-downloads-while-someone-is-watching)), Mediarium holds running downloads while someone streams from Plex, Jellyfin or Emby. They come back when nobody watches. Scripts: `GET` and `PUT /api/downloads/stream-pause`.

### Newer releases first

Tick **Start newer releases first** (under **Downloads at the same time**) and, among the downloads Mediarium found by itself, the movie that came out most recently, or the episode that aired most recently, starts first. Older ones wait their turn. It is off by default: the line is first come, first served. What you started by hand, and what you moved to the front of the line, still go before everything else, and a download you resume goes back to the front of its group whatever its date. A download with no date (a season pack, an album, a book) counts as if it came out the day it was added, so it takes its turn instead of waiting behind every newer release that comes along. Stored as `downloads.newest_first`; scripts use `newestFirst` in `PUT /api/settings`.

### Resume after a restart

Tick **Resume interrupted downloads after a restart** (**Settings > Downloading > Download rules**; on by default, `downloads.resume_interrupted`) and downloads that were running when Mediarium stopped carry on by themselves when it starts again. See [Activity: after a restart](./activity.md#after-a-restart) for what is and is not resumed.

### Limits on the automatic searches

The automatic search and the RSS check only add to the line, so a big library can't fill it in a minute. They add at most **ten downloads in any hour**, and none while **ten** downloads are already waiting or running. What's left waits for a later run, so it's slower, never lost. Downloads you start yourself are never held back and don't count toward these limits. The automatic loops also wait a minute after Mediarium starts, and then start one after another over the next few minutes so a restart is not a rush of work. To start with all of them switched off, see safe mode in the [troubleshooting section](./INSTALL.md#troubleshooting).

## Checks on releases

**Settings > Downloading > Download rules > Checks on releases** has three switches, and each one saves the moment you change it. The age limit for Usenet posts is on the Usenet page (**Settings > Downloading > Usenet > How old a Usenet post may be**), and it saves the same way.

### Usenet retention

Usenet providers only keep posts for a while, most of them between 1,000 and 5,000 days. This is called retention. **Leave out Usenet posts older than** takes the number of days your provider keeps posts. You find it on the provider's site. It is **off** (no limit) until you choose a number.

- The automatic searches, the RSS check and the search after adding a title skip a Usenet post older than that, using the date the indexer says it was posted. Their note in the title's activity says how many were left out: `older than your Usenet retention of 1000 days`.
- In the list of releases from **Choose a release**, the post stays visible with a reason beside it, `Posted 1500 days ago, longer than your Usenet retention of 1000 days`. You can still grab it by hand, in case your provider keeps more than you set.
- A result without a post date is never judged. Torrents have no retention and are never left out.
- Stored as `downloads.retention_days` (0 = off, up to 10000); scripts use `usenetRetentionDays` in `PUT /api/settings`.

### Programs and scripts

Fake releases hide a program next to the video, or inside the archive, hoping someone opens it. **Reject releases that contain programs or scripts** is **on** unless you switch it off. These file endings count: `.exe .scr .pif .msi .msp .bat .cmd .lnk .vbs .vbe .js .jse .wsf .wsh .ps1 .psm1 .hta .cpl .jar .sh .reg .scf .inf .gadget .application .msc .dll`, and the archive types `.arj .lzh .zipx`, which download tools cannot open and which people use to hide things. The list follows what Sonarr and Radarr call executable and dangerous files, plus other Windows and script endings that fake releases use. The page shows the list under the switch. Only the last ending counts, so `film.mkv.exe` is caught and `film.exe.mkv` is not. `.com` and `.url` are not on the list, because honest releases come with files named after a web site.

Mediarium looks twice:

1. **Before anything is downloaded.** The file list of an NZB (or of a `.torrent` file) shows the names. If one of them is a program, nothing is fetched.
2. **After unpacking, before the import.** A release with random file names only shows what it holds once it's unpacked, and so does a program inside an archive. The whole working folder is looked through.

Either way the download fails with `the release contains programs or scripts (Player.exe), so Mediarium did not download it` (or `the unpacked download contains ...`), the release goes on the [blocklist](activity.md#when-a-release-turns-out-to-be-bad), and the search for another release starts as for any bad release. Logs and errors lists it as **A release held programs or scripts** (`download.unsafe_files`). Nothing in the unpacked folder is ever run.

With the switch off, the release is treated like any other. Stored as `downloads.reject_executables` (`0` = off); scripts use `rejectExecutables`.

### Password-protected downloads

Some releases are RAR, 7z or ZIP archives with a password. Mediarium reads the password the way NZBGet and SABnzbd do: from the NZB file itself (its `password` entry), or from the release name when it ends in `{{password}}`, for example `My.Movie.2024{{secret}}`. Mediarium keeps the password in the download's own folder until the download is imported. It never shows the password in the activity or the logs. This works for RAR archives whose file names are hidden too (made with `rar -hp`), for older RAR4 archives and for sets of RAR volumes. If there is no password, the download fails with "archive is password protected". If the password that came with it does not open the archive, the download fails with "the password that came with it is wrong". Either way, nothing is left half unpacked, and the release goes on the blocklist like any other bad release. Mediarium opens a ZIP with a password with the same `7z` tool that opens 7z archives, so it needs that tool (it is in the Docker image). While `7z` runs, the password is on its command line, so a program that can list the processes in the container can see it for that time.

### Skipping duplicates

**Skip a release that was already downloaded** is **off** until you switch it on. Like SABnzbd, Mediarium looks at what the NZB holds, not just what it is called. A download is skipped when, for the same movie, episode, album or book, there already is one in the queue or finished that is either

- **the same NZB:** it lists the same articles, whatever the release is called or which indexer it came from (Mediarium keeps a fingerprint of the sorted article ids, as SABnzbd does with its combined hash), or
- **the same release:** the same name, ignoring capitals, and the same size.

A few things don't count: a download that failed or was stopped (it never delivered anything, so trying again is not a second copy), a finished download whose file is no longer there (you deleted it, so downloading it again is what you want), and anything for another title. The name check happens just before the download starts, the NZB check as soon as the NZB has been read, before any article is fetched.

A skipped download appears in the queue as failed with `Skipped: "..." is already in the queue or downloaded.`, and Activity gets a `skipped` note with the same words. It is not a problem: nothing goes on the blocklist, nothing goes in Logs and errors, no other release is searched for, and the title keeps its state. Stored as `downloads.skip_duplicates` (`1` = on); scripts use `skipDuplicates`.

### Checking the articles first

**Check that the articles exist before downloading** is **off** until you switch it on. A Usenet post is split into thousands of articles, and a release that has lost a lot of them can't be finished. Without this check you only find out after downloading most of it, which can take an hour. With it, Mediarium asks your Usenet servers whether the articles are there before it fetches a single one. It uses the `STAT` command, which only answers yes or no and sends no data.

How it works:

- It doesn't ask about every article. It picks a sample spread over the whole NZB: about 3% of the articles, never fewer than 10 (or all of them in a tiny NZB) and never more than 100. The first and last article of every large file are always in it.
- It asks your servers in the order you set them. As soon as one server has an article, the servers after it aren't asked about that one. An article only counts as missing when none of them has it.
- It uses at most two connections per server, never more than you set for that server, and they come out of the same connection limit as downloads. The whole check stops after 30 seconds.
- From the sample it estimates how much of the release is missing and compares that with what the PAR2 files in the NZB can repair. If more is missing than they can rebuild, the download is stopped before it starts.

What you see:

- In the title's activity, a line such as `Checked 48 of 1612 articles: all found`, or `Checked 48 of 1612 articles: 9 not found, more than the PAR2 files can repair`.
- When it fails the download, the queue item says `Checked 48 articles; 9 of them are not on your Usenet servers`. The release goes on the [blocklist](activity.md#when-a-release-turns-out-to-be-bad), it is listed in Logs and errors as **Parts of a download are missing** (`usenet.articles_missing`), and the search for another release starts, as for any bad release.
- When some articles are missing but the PAR2 files can repair that much, the download goes ahead and the line says so.

When the check can't be made, Mediarium doesn't fail anything. It writes `Article check skipped: ...` with the reason in the activity and downloads as usual. That happens when a server doesn't understand `STAT`, refuses the login for it, is too slow, can't be reached, or when a backup server can't be asked about an article the first server lacks. A download that carries on from a partly downloaded folder isn't checked again.

Things to know:

- It's an estimate from a sample, not a count. A release that is slightly damaged can slip through, and the download still fails on its own later if it turns out worse. It is meant to catch the clearly dead ones early.
- It sends up to 100 requests per server for each release. Some providers count or limit these, which is why it is off by default. Leave it off if your provider complains.
- It is not SABnzbd's "Check before download", which asks about every article and is slow. This is the quick version.
- Stored as `downloads.precheck` (`1` = on); scripts use `usenetPrecheck` in `PUT /api/settings`.

## Stalled torrents

A torrent that gets no data at all for 2 hours counts as stalled. Usually this means no one shares it any more. For a download client (qBittorrent and similar) or a debrid service, the wait is 6 hours. Mediarium stops the torrent and puts the release on the blocklist. When automation is on, it also looks for another release, as it does for a broken Usenet post. Activity shows the reason.

A magnet link first needs a peer to send the torrent's details (its file list). In the built-in client, a magnet whose details do not arrive within 10 minutes counts as dead. Mediarium puts it on the blocklist and tries the next release. It does not hold its place in the line any more.

**The reason says what was tried.** The message in Activity is not just "nobody answered". For example: "No metadata after 10 minutes: no peer sent the torrent's details (0 of 3 trackers answered, 1 peer found, 0 connected). The VPN was on and connected. Try the same torrent with the VPN off, to see if the VPN is the problem." It gives:

- how many of the torrent's trackers answered, how many peers were found and how many connected (a stalled torrent says the same, after its 2 hours or the time you chose);
- how the traffic left your computer: through the VPN (connected, or not answering), through your proxy, or with the VPN off;
- a hint that fits. "Try the same torrent with the VPN off" is only given when a VPN really was on. A link with no trackers at all says so: with a VPN or proxy DHT is off, so there was no way to find peers, and another release is the answer. If the VPN itself wasn't answering, it points to the **Test** button on the VPN page ([VPN protection](./vpn.md#is-traffic-really-flowing)).

With **Detailed logging** on (**Settings > System > Logs and errors**), the log also gets which trackers answered or failed (their host only), the peer counts and how far a magnet link got, one line a minute while it waits for its details and one every five minutes while it downloads.

Some stops are not the release's fault. Those never go on the blocklist. A disk that refuses the data (full, or not writable) stops the torrent at once with that reason. When the VPN connection that a torrent runs through is replaced or closed (another server chosen, or **Disconnect** pressed), Mediarium stops the torrent with "the VPN connection changed". Press **Retry** to carry on through the current connection.

A torrent whose download finished but then failed (the import was refused, the folder isn't writable) stops seeding at once, so **Retry** can add it again. A torrent you take off the Activity list stops with it. If your own torrent client reports an error for a torrent (its disk is full or read-only, or its files were deleted), the release isn't blocklisted and the torrent stays in the client for you to look at.

You can change the times under **Settings > Downloading > Torrents > Stalled torrents**, in **Give up on a torrent that gets no data for**. The choices are 1 hour to 72 hours, **never**, or the usual time. One choice covers the built-in client, download clients and debrid services (`torrentStallHours` in `PUT /api/settings`; `downloads.stall_hours`; absent or -1 is the usual time, 0 is never).

A torrent you want to give up on sooner can be dealt with by hand on **Activity > Download clients**: **Give up and search again** blocklists the release, removes the torrent and its files and searches for another.

## When something on your computer is the trouble

Some failures are not the release's fault but your computer's: a folder that Mediarium may not write to, a full disk, or a network share (NFS, SMB) that dropped away for a moment. Mediarium tries those downloads again by itself, from the files already downloaded: after 10 minutes, then 30 minutes, then 2 hours. The history of the title says when the next try is. After the third try, the download stays failed, and the history says "Tried again 3 times by itself and it still fails". Fix the cause, then press **Retry**. Mediarium leaves a download alone when you retry, remove or blocklist it first. A release that is broken goes the other way: Mediarium blocklists it and searches for another one, as above.

**Downloads that stop moving.** When a running download hasn't moved for half an hour (in the built-in clients, a download client, SABnzbd, NZBGet or a debrid service), its row in Activity says "Nothing has moved for 45 minutes" with what to check. Mediarium doesn't stop a Usenet job in SABnzbd or NZBGet by itself: their own schedules can hold the whole queue for hours, which looks the same from outside.

## Speed and space

**Settings > Downloading > Download rules** has a **Speed, hours and free space** box:

- **Limit download speed to** caps Usenet, torrents and files brought home from a debrid service together (no limit by default; 1 to 100 MB/s). Tick **Only from ... to ...** to apply the limit only between two hours, for example from 8:00 to 23:00, so that downloads run at full speed at night. The hours are server time and may cross midnight (22:00 to 6:00). Running downloads follow a change at once. The built-in torrent client has its own upload limit, which uses the same hours (see [Speed limits](#speed-limits)). Stored as `downloads.speed_limit_mb` and `downloads.speed_limit_hours` ("8-23"); scripts use `speedLimitMB` and `speedLimitHours` in `PUT /api/settings`.
- **Only start downloads from ... to ...** (off by default) sets the hours in which new downloads may start, for example from 1:00 to 7:00 to download only at night. Outside those hours, grabbed releases wait in line and start by themselves when the window opens. A download that is already running finishes. The hours are server time and may cross midnight. Stored as `downloads.hours` ("1-7"); scripts use `downloadHours` in `PUT /api/settings` ("" for any time).
- **Keep at least ... free in the downloads folder** (5 GB by default, or no minimum): with less free space than that, no new download starts. When you use a [temporary download folder](#temporary-download-folder), the check looks at the drive of that folder. Running downloads carry on. The rest wait in line and start by themselves once there is room. Logs and errors says why ("Downloads are waiting: the disk is nearly full"), and so does each waiting row in Activity ("Downloads are waiting: only 52.4 MB free in the downloads folder, less than the 5 GB you asked to keep."). Stored as `downloads.min_free_gb`; scripts use `minFreeGB`.
- **Skip releases bigger than ...** (no limit by default; 5 to 200 GB) sets the largest release that Mediarium takes, whatever the quality profile says. A profile can also set its own, lower limit. The smaller of the two counts. Automatic searches leave out a bigger release. An interactive search still lists it, marked with the reason ("larger than the 20 GB you allow for a release"), and you can grab it by hand. The same marks and the same skipping apply to a release that would take the disk below the **Keep at least ... free** amount: Mediarium skips it before it grabs it. If a download starts anyway, Mediarium refuses it before it fetches anything, and the message shows the free space and your minimum. Stored as `downloads.max_release_gb`; scripts use `maxReleaseGB` in `PUT /api/settings` (0 for no limit).

## Speed schedule

For a limit that changes by day and hour, use **Settings > Downloading > Download rules > Speed schedule**. Each line has the days it counts for (all seven by default; press a day to leave it out), a start and an end hour, and a speed (or **no limit**). For example, a line for the weekday evenings at 2 MB/s while people watch, and a line for 0:00 to 7:00 with no limit.

- The first line that fits the moment sets the limit. When no line fits, the plain limit above is used.
- A line that goes past midnight (22:00 to 6:00) belongs to the day it starts on, so a Friday line also covers early Saturday.
- The same hour twice (for example 0:00 to 0:00) means the whole day.
- The schedule sets the download limit only. The upload limit of the built-in torrent client follows the plain limit's hours.
- The schedule is checked every minute, so a new hour's limit applies within a minute of the hour.
- Up to 14 lines. Hours are server time. Stored as `downloads.speed_schedule`; scripts and the [settings file](config-file.md) use `speedSchedule`, a list of `days` (0 is Sunday), `from`, `to` and `limitMB`.

## Pausing and stopping

Pause, resume or stop any download from **Activity**, Usenet or torrent, or pause and resume them all at once. A paused download keeps what it has downloaded and stays paused after a restart, even in safe mode. Stopping can delete the partly downloaded files, but only from the downloads folder. The details are on [the Activity page](activity.md#pause-resume-and-stop).

## Temporary download folder

By default everything a download needs while it is not finished (the parts being fetched, the PAR2 repair and the unpacked files) lives in `incomplete/queue-N` inside the downloads folder. If you have a fast drive, such as a cache drive on Unraid, you can do that work there instead and keep the downloads folder on your big, slower array. SABnzbd calls this the temporary download location.

Set it under **Settings > Downloading > Download rules > Temporary download folder** and press **Save**. Leave it empty and nothing changes. It is used for Usenet, the built-in torrent client and files brought home from a debrid service. An outside download client (qBittorrent, Transmission) keeps working in its own folders and is not affected.

- **What goes where:** new downloads work in `<temporary folder>/incomplete/queue-N`. When a download is finished and checked, the movie or episode goes into your library from there, exactly as it does from the downloads folder. If the temporary folder is on the same drive as the library, Mediarium hardlinks the file. If not, it copies the file and then deletes the work folder. In that case, the activity line says "copied over from the temporary download folder, which is on another drive". Mediarium writes a copy under a temporary name and gives it its real name only when the copy is complete. So a half copy never shows up in your library, and Mediarium throws away a copy that comes out short.
- **Free space:** the "keep at least ... free" rule (see [Speed and space](#speed-and-space)) looks at the temporary folder for new downloads. Before a finished download is copied to a library on another drive, the library's drive is checked too, and the import fails with a plain message if the file doesn't fit.
- **Changing it later:** a download that has already started stays in the folder it began in, also when you change or clear this setting, and keeps going from there after a restart or a pause. Only downloads that start afterwards use the new folder. Mediarium remembers the earlier folders so the clean-up and "remove a title" still find them.
- **What Mediarium touches in it:** only its own `incomplete` folder inside the folder you choose. Anything else you keep there is left alone.
- **When the folder is missing:** if the drive isn't mounted when a download should start, that download fails with a message saying so. It does not fall back to the downloads folder, because that would quietly fill the wrong disk.

The folder has to be a full path (starting with `/`) that exists and that Mediarium can write to. It can't be a symbolic link, the downloads folder, Mediarium's own settings folder or a library folder (or hold or sit inside one), and it can't be inside the downloads folder's own `incomplete` folder. You get a plain message when you save if something is wrong.

**In Docker** the folder must be mounted into the container by you, like the other folders, and you enter the path as the container sees it. On Unraid, add another path to the template, for example `/cache-downloads` pointing at a folder on your cache pool, then type `/cache-downloads` in the box. Create the folder on the host first.

Stored as `downloads.temp_dir` (earlier folders are kept in `downloads.temp_dir_previous`); scripts use `downloadsTempPath` in `PUT /api/settings` (`""` switches it off).

## What happens to downloaded files

Every download works in its own folder, `incomplete/queue-N` inside the downloads folder (or inside the [temporary download folder](#temporary-download-folder) when you set one). Once its files are in the library (hardlinked, or copied when a hardlink isn't possible) that folder isn't needed any more:

- **Usenet:** the folder is deleted straight after the import, including an import you finish later from a parked conflict ("Ask me each time": both **Overwrite** and **Skip** remove the download's folder).
- **Torrents:** the data is kept while the torrent seeds, and deleted once its seeding goal is met, provided the download has been imported. A hardlinked file in the library is a second name for the same data, so deleting the download's copy never touches the library file.
- **Failed downloads** keep their folder for a day, so you can retry them or look inside. After that the clean-up removes it. Stopped downloads whose partial files you chose to keep go the same way.
- **Paused downloads** keep their folder while they're paused, so you can resume them. See [Pause, resume and stop](activity.md#pause-resume-and-stop).

## Fake and cut-off downloads

Before Mediarium files a finished download into the library, it reads the length of the video from its header. It compares that with how long the movie or episode should be (the runtime that TMDB gives). A video under half of that is a fake, a sample or a download that was cut off, so Mediarium does not import it. The download fails with a plain reason, for example "The file is only 1 min long, the episode is about 45 min. This looks like a fake or broken release." Mediarium clears the working folder and blocklists the release with the reason *incomplete file*. With automation on, it tries the next-best release. In a season pack, Mediarium leaves out only the short files. Mediarium imports a file whose length it cannot read, as before. When the runtime of a title is unknown, Mediarium refuses only a very short file (a movie under 10 minutes, an episode under 3). The check is on by default. To switch it off, use **Check that the video is as long as the episode or movie** in Settings > Library and files > File names and importing (`import.check_duration`). To find fakes that are already in your library, use the **Looks incomplete** filter, see [Files that look incomplete](library.md#files-that-look-incomplete). Sometimes the short file is right: a dub can run 12 minutes where the original runs 25. On the failed download in Activity, and on the entry in the Blocklist tab, **Keep anyway** remembers the release. It comes off the blocklist, and the length check lets it through from then on. On the Activity button, Mediarium also downloads it again straight away. From the Blocklist tab, you grab it again yourself, from the title or from search. Archives that were never unpacked are still turned away.

## Clean up

The clean-up is a card on **Settings > System > Server**.

![The Server page with the Server card, the Restart card and the Clean up card](images/settings-system.png)

*Settings > System > Server: the live Server card, then Restart and Clean up.*

The clean-up looks only inside the working folder (`<downloads>/incomplete`) and, when you use one, the `incomplete` folder inside the [temporary download folder](#temporary-download-folder) (also folders you used before). Leftovers there follow the same rules, and anything a download still uses is left alone. Paths in that folder are shown in full. It never deletes anything else in the downloads folder, or anything in the movie or TV library, even when a library folder sits inside the downloads folder. Symbolic links are removed as links and never followed, and paths that would lead outside (`../`, a linked folder) are refused.

It finds these, with the space each one frees (a file that's also hardlinked into the library frees nothing and counts as 0):

| Reason | What it is |
|---|---|
| `imported-leftover` | the folder of a download that was imported and isn't seeding any more (after a restart, for example, since seeding doesn't survive one) |
| `seeding-finished` | a torrent that has reached its seeding goal |
| `orphaned` | a folder or file no download owns any more, or a failed download's folder, unchanged for a day |
| `empty-folder` | a folder with no files in it |

Anything a download is still using (queued, downloading, importing, paused, seeding, or waiting for a conflict decision) is never touched.

- **Automatic:** runs once a day (`cleanup.auto`, on unless you switch it off).
- **Clean up now:** runs it straight away.
- **API:** `GET /api/system/cleanup` returns `{reclaimableBytes, items: [{path, sizeBytes, reason}], lastRunAt, auto, historyRetentionDays}` (`path` is relative to the downloads folder, for example `incomplete/queue-12`). `POST /api/system/cleanup` runs it and returns `{removedBytes, removed: [...], prunedQueueItems, prunedActivity, clientJobs, lastRunAt, errors}` (`clientJobs` is how many old jobs it removed from [SABnzbd or NZBGet](#sabnzbd-and-nzbget)). Both are for administrators only.

### History and activity

Each clean-up also drops finished (completed, failed or stopped) downloads from the queue history, and activity entries, older than **90 days** (`cleanup.history_retention_days`; `0` keeps them forever). Downloads still running, paused or waiting for a decision are never dropped. The Clean up card has the automatic switch and a box for the number of days (**Keep finished downloads and activity for … days**, press **Save**). Scripts can use `historyRetentionDays` in `PUT /api/settings` (`cleanupAuto` is the switch).

## When a download fails

Open **Settings > System > Logs and errors**. Every failed download is listed there with the movie or show it was for, what most likely happened (a full disk, a broken archive, a login your provider refused, missing parts) and what to try, with a button to the settings page that fixes it. "Too many connections" from your Usenet provider is listed there too, with a count. See [Logs and errors](logs-and-errors.md).

## Removing a movie or show

Removing a title from the library leaves nothing behind in the downloads folder. Its downloads are cancelled (a running Usenet download stops, a torrent stops downloading or seeding), their folders are deleted (including leftovers from failed downloads, also in the temporary download folder), and they leave the queue. A torrent that is still downloading in your own [download client](#how-a-download-goes) is removed from the client too, unless you switched that off there. The activity list keeps a line saying so.

**Also delete everything on disk** (`?deleteFiles=true`, unticked in the app, which shows the number of files and their size first) deletes the title's files too:

- **A movie in its own folder** (`Movie (Year)/`): the whole folder, with subtitles, `.nfo`, artwork and extras.
- **A show:** the show's folder with every season, subtitle, `.nfo` and artwork.
- **A file loose in the library folder, or in a folder shared with other titles:** only the video and the files named after it (`Movie (Year).en.srt`, `Movie (Year).nfo` and so on). Other titles' files are left alone. A folder counts as shared when another title in the library has a file in it, or when it holds a video named after something else.

### The recycle bin

Files removed this way are not deleted straight away. They move into a hidden folder, `.mediarium-trash`, inside the same library folder (the movie, TV or music folder they came from). Moving them is instant because they stay on the same disk. Media servers and Mediarium's own scans skip hidden folders, so nothing in the bin shows up anywhere.

- **Activity > Recycle bin** lists what is there, with its size and when it will be deleted for good. **Put back** returns the files to where they were; it refuses, and changes nothing, if something new is already in that place. Putting files back does not add the title to the library again: use **Import** in the Library, or add the title again. **Delete now** and **Empty the recycle bin** delete for good, after a confirmation.
- A removal that was cut short (the container was stopped while the files were moving) still shows up in the list, with the date taken from its name. It can't be put back, because there is no record of where its files came from, but **Delete now** and the daily clean-up remove it like any other.
- Files stay **7 days** by default. Change it under **Settings > System > Server > Clean up** ("Keep removed titles' files in the recycle bin for"); 0 deletes removed files straight away, as before. The daily clean-up empties what is older. Stored as `library.trash_days`; scripts use `trashDays` in `PUT /api/settings`.
- If a move fails for any reason other than safety (for example the library folder spans two disks), the files are deleted as you asked and Activity says so.
- Scripts: `GET /api/trash`, `POST /api/trash/{kind}/{id}/restore`, `DELETE /api/trash/{kind}/{id}` and `DELETE /api/trash` (empty everything), for administrators. `kind` is `movies`, `tv` or `music`.

`GET /api/movies/{id}/disk-usage`, `GET /api/series/{id}/disk-usage` and `GET /api/music/artists/{id}/disk-usage` (administrators) answer `{files, bytes, trashDays}`: what that choice would delete from the library, so a script or the app can show it before asking.

The library folder itself is never deleted. A file that isn't inside the movie or TV folder, or is reached through a symbolic link leading out of it, is never deleted either. The removal is refused (409) and nothing is changed, so you can remove it by hand or remove the title without deleting files.

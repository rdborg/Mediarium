# Keep your settings in a file

You can keep all your settings in one YAML file (a plain text format) and apply it. This helps if you keep your setup in git or set up Mediarium from a script. You run the command yourself. Mediarium does not read the file at start unless you switch that on (see [Settings file with a check](config-as-code.md)). So nothing changes without you, and you can still change anything on the Settings pages. You can also download, check and apply the same file in **Settings > System > Backup and restore**. There, Mediarium checks the file first and copies the database before it changes anything.

The command talks to your running Mediarium through its API (the interface programs use to talk to it). Mediarium checks every value in the same way as the Settings pages do. If Mediarium refuses a value, it tells you, and it writes nothing for that block.

## What the file can hold

One block for each Settings page that holds a single set of values:

| Block | Where it is in Mediarium |
|---|---|
| `settings` | Most Settings pages, the ones that are one set of values (folders, file names, schedules, languages, subtitles, retention...) |
| `downloadClient` | Settings > Downloading > Torrents > **Use your own torrent client** (qBittorrent, Transmission, RDT-Client, Decypharr) |
| `debrid` | Settings > Downloading > Torrents > **Debrid service** |
| `proxy` | Settings > Downloading > VPN and proxy: the SOCKS5 or HTTP proxy for Usenet, indexers and torrents ([vpn.md](./vpn.md#a-socks5-or-http-proxy-instead)) |
| `systemOptions` | The update options under Settings > Basics > General (daily check, overnight install, restart when stuck) |

Things you can have several of are **lists**. Each item has a `name`. Mediarium matches items by that name. Capital letters do not matter.

| List | Where it is in Mediarium |
|---|---|
| `indexers` | Settings > Finding releases > Indexers & Search (Newznab, Torznab and the sites from the site list) |
| `usenetServers` | Settings > Downloading > Usenet |
| `mediaServers` | Settings > Media servers and apps > Media servers (Plex, Jellyfin, Emby, Silo, Audiobookshelf, Kavita and webhook servers) |
| `qualityProfiles` | Settings > Finding releases > Quality |
| `notifications` | Settings > Media servers and apps > Notifications (the `config:` lines are the fields of that kind of channel) |

Mediarium **adds** an item that it does not have. It **changes** an item that it has to match the file. It **leaves alone** an item that is not in the file. The command never deletes anything. To delete an item, use the Settings page. (The Settings file card can delete items in replace mode, see [Settings file with a check](config-as-code.md#replace-mode).)

Custom formats, import lists and accounts are not in the file yet.

In `settings`, `defaultProfileId` is the quality profile movies use when they have none of their own. `defaultTvProfileId` is the one shows use (`0` means shows use the movie default). Both are profile numbers, as `config export` shows them.

```yaml
usenetServers:
  - name: Main server
    host: news.example.com
    port: 563
    useSsl: true
    username: me
    password: ${NEWS_PASSWORD}
    connections: 20

indexers:
  - name: My Newznab
    kind: newznab
    baseUrl: https://indexer.example.com
    apiKey: ${NZB_KEY}
    protocol: usenet
    priority: 10         # 1 to 50, lower is tried first (25 = default)
    requestsPerDay: 25   # most requests a day (0 = none set)
    grabsPerDay: 10      # most grabs a day (0 = none set)
    manualOnly: false    # true: use this indexer only for searches you start yourself
    minSeeders: 5        # torrent indexers: skip releases with fewer seeders (0 = off, up to 1000)
    torrentRoute: client # torrent indexers: client, debrid or builtin (left out = the usual order)
    extraCategories:     # more category numbers to search, per kind: movies, tv, music, books, audiobooks
      tv: [105000]
      books: [7120]

qualityProfiles:
  - name: Any HD
    allowed: [WEBDL-720p, WEBDL-1080p, Bluray-1080p]
    cutoff: WEBDL-1080p
  - name: Only 1080p
    allowed: [WEBDL-1080p, Bluray-1080p]
    cutoff: WEBDL-1080p
    upgradeAllowed: true
    fallback: [Any HD]   # other profiles, by name
    formatScores:        # custom formats, by name
      - format: x265 (HD)
        score: 10
```

A server, indexer or media server added from the file is switched on, unless the file says `enabled: false`.

In a quality profile, `fallback` lists other profiles by **name**. Each entry of `formatScores` names a custom format with `format:`. A profile used as a fallback must be in Mediarium already, or come earlier in the file. A custom format must be in Mediarium already, because custom formats are not in the file. If Mediarium does not find a name, it reports that for the profile and does not change the profile.

For an indexer from the site list, use `kind: cardigann`, the `definitionId`, and the site's own settings under `settings:`. A password or cookie there can be `${NAME}` too. Mediarium checks the names under `settings:` against the site's own settings, so a typo stops the command like any other. (If Mediarium cannot read the list of sites, it sends them without a check.) Newznab and Torznab indexers have no `settings:`.

You cannot change the `kind` and `definitionId` of an indexer after you add it. The same is true for the `protocol` and `apiKey` of an indexer from the site list. To change them, remove the indexer and add it again. The file still accepts these fields. For an indexer that Mediarium already has, it does not compare or send them.

## Start from what you have

```bash
docker exec -e MEDIARIUM_API_KEY=your-key mediarium /app/app config export -o /config/mediarium.yml
```

An administrator makes the API key in **Settings > People and access > Security**, under **API keys**. The command writes the file inside the container, so use a folder that is mounted (`/config` is). Mediarium never exports passwords and keys.

Open the file and **delete every line you do not want to control**. Mediarium leaves alone anything that is not in the file. A short file is a good file:

```yaml
settings:
  huntIntervalHours: 12
  trashDays: 14
  automationEnabled: true
  unsafeExtensions: [.exe, .scr, .bat]

downloadClient:
  kind: transmission
  url: http://transmission:9091
  username: admin
  password: ${TRANSMISSION_PASSWORD}
  category: mediarium

debrid:
  preferCached: true
```

## Secrets

An export writes `<secret>` where Mediarium has a password or key saved. It means "keep the one that is saved". If the file adds a new item and has `<secret>` for it, you must still enter the password. The line `formatVersion: 1` is the version of the file format. Mediarium refuses a file from a newer version.

To use a real password or key, write it as `${NAME}`. When you apply the file, Mediarium replaces it with the value of the environment variable `NAME`. So the secret does not have to be in the file or in git. `${NAME:-fallback}` uses `fallback` when `NAME` is not set. A `${NAME}` with no value and no fallback stops the command before it changes anything.

Mediarium accepts these values but never shows them back:

- in `settings`: `tmdbApiKey`, `openSubtitlesApiKey`, `openSubtitlesUsername`, `openSubtitlesPassword`, `subdlApiKey`, `traktClientId` and `simklClientId`
- `password` in `downloadClient` and `proxy`
- `apiKey` in `debrid`
- in the lists: the `password` of a Usenet server, the `apiKey` of an indexer (and the passwords of a site's `settings`), and the `token` and `apiKey` of a media server

Mediarium cannot compare these values, so it sends them again every time you apply.

## See what would change, then apply

```bash
docker exec -e MEDIARIUM_API_KEY=your-key -e TRANSMISSION_PASSWORD=... mediarium /app/app config diff /config/mediarium.yml
docker exec -e MEDIARIUM_API_KEY=your-key -e TRANSMISSION_PASSWORD=... mediarium /app/app config apply /config/mediarium.yml
```

`diff` (or `apply -n`) prints one line per difference, for example `settings.huntIntervalHours: 6 -> 12`, and changes nothing. `apply` makes the changes and prints what it did. If you run it again, it says there is nothing to change.

- A name that is not one of Mediarium's settings (a typo) stops the command before it changes anything. The command lists the name.
- If Mediarium refuses a block, the command reports it and still applies the other blocks. The exit code is then 1, so a script can tell.
- An API key cannot do a few things, for security (for example, switching on pushed updates with `systemOptions.allowPush`). Mediarium says so. Do those on the Settings page.

Options for all three commands: `--url` (the address of your Mediarium) and `--key` (the API key; the default is `$MEDIARIUM_API_KEY`). The default address is `$MEDIARIUM_URL`. If that is not set, it is `http://127.0.0.1:` and the port Mediarium uses (8264 unless you changed it). Put options before the file name.

Outside Docker, the same command is `mediarium config apply mediarium.yml` (the program file is the `app` binary).

## OpenTofu and Terraform

If you manage your servers with OpenTofu or Terraform, a community provider can set up Mediarium from the same code: which modules are on, the OpenSubtitles and OMDb accounts, and the media server Mediarium refreshes. It can also make sure the settings file above is applied at start. It uses the API and an administrator's API key, so it needs nothing inside the container. It is made by a user, not by the Mediarium project: [eduvhc/terraform-provider-mediarium](https://github.com/eduvhc/terraform-provider-mediarium).

## Idea or missing block

This is a first version, built from what people asked for. If a setting you want in git is not in one of these blocks, tell me which one on [GitHub](https://github.com/rdborg/Mediarium/issues) and I will add it.

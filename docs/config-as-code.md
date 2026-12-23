# Settings file with a check

**Settings > System > Backup and restore** has a **Settings file** card. It saves your setup as one text file. It can also load such a file back. It checks the file first, so you see what it would add, change or remove before it writes anything. Use it to keep your setup in git, to move to a new install, or to see what changed between two files.

The file is YAML (a plain text format). It is the same file that the command line uses (see [Keep your settings in a file](config-file.md)). A file from one place works in the other.

## Download the file

**Download settings file** saves everything that is not a secret:

- the settings of every Settings page that is one set of values (folders, naming presets, schedules, languages, subtitles and so on), the torrent client, the debrid service, the proxy and the update options
- indexers, Usenet servers and media servers
- quality profiles, with the profiles they fall back to and their custom format scores named, not numbered
- notification channels

These are not in the file: accounts, passwords, sign-in settings, your library and the history. Custom formats themselves, import lists and the switches for media types are not in it yet either.

The file starts with `formatVersion: 1`. Lists are sorted by name and the keys are in a fixed order. So two downloads of the same setup are identical, and a diff in git shows only what changed.

Two settings point at a quality profile by its number: `defaultProfileId` and `defaultTvProfileId`. The numbers belong to the Mediarium that made the file. When you restore onto a different install, check on the Quality page that the default profiles are the ones you expect.

### Passwords and keys

A password or key is never written into the file. Where Mediarium has one saved, the file says `password: <secret>` so you can see there is one. When the file is read back, `<secret>` means "keep the one that is saved".

When you restore onto a new install, the file adds the Usenet server, indexer or notification channel without its password. The check lists which ones still need a password. Enter those on the Settings page afterwards. You can also write the real password in the file. Or write `${NAME}` (an environment variable) when you apply the file at start (see below). A file that you choose on the page cannot read environment variables, so there you must write the value in.

## Check this file

Choose a file and press **Check this file**. Nothing is written. Mediarium reads the file and shows:

- **Added**: items the file has and Mediarium doesn't
- **Changed**: what differs, one line per value (`trashDays: 7 -> 14`)
- **Unchanged**: how many items already match
- **Removed**: only in replace mode, see below
- **Passwords still to enter**: new items whose password is not in the file

The check rejects the file, and says why, when:

- it is not YAML or JSON, or it is empty
- it was made by a newer Mediarium (`formatVersion` higher than this one reads). Update Mediarium first
- a name is not one Mediarium knows (a typo in a setting)
- a value is the wrong kind, such as text where a number goes, or something other than true or false
- an address (`url`, `baseUrl`, `publicUrl`) doesn't start with `http://` or `https://`
- a quality profile falls back to a profile, or scores a custom format, that is neither in Mediarium nor in the file

The limits of each setting (a number between 1 and 50, a folder that must exist) are Mediarium's own rules. They run when you apply. If one of them refuses a value, Mediarium keeps no change (see below).

### Replace mode

Normally a file only adds and changes. An item that is in Mediarium but not in the file stays. Tick **Replace what the file lists** to also remove, from each list the file has, the items it does not mention. The check lists each one as **Removed**. A list the file does not have at all is never touched, and settings missing from the file are never reset.

Removing is the one step that you cannot fully undo: a removed indexer or server comes back without its password. Mediarium copies the database first (see below). It also refuses some removals, such as the default quality profile. If that happens, Mediarium undoes the whole apply.

## Apply

The **Apply** button only appears once the check found something to do and no problems. It applies the file you checked. If you change the file after checking, check it again.

1. Mediarium saves a copy of the database, `pre-config-<date and time>.db`, in your config folder next to the database. It keeps the newest three.
2. It makes the changes one after another, through the same routes the Settings pages use. Every value passes the same rules as when you type it in.
3. If Mediarium refuses something halfway, it puts back everything already done and tells you which item was refused and why. Nothing stays half-applied.

Mediarium cannot put back one thing: a password or key that the file set. Mediarium never shows passwords, so it does not know the old one. The result says how many there were. To go back, stop Mediarium and replace `app.db` with the copy from step 1. The **Restore** card on this page works with backups, not with these copies.

## Apply the file in the config folder at start

Mediarium can apply the file for you at start. This is off until you switch on **Apply the settings file at start** on the card. You can switch it on only from a signed-in browser, not with an API key. Put the file in the config folder, the folder you mapped to `/config`.

With the switch on, Mediarium looks in the config folder at every start for `mediarium-config.yaml`, `mediarium-config.yml` or `mediarium-config.json`. If the file is different from the one it applied last time, Mediarium checks it and applies it the same way as above, with a copy of the database first. Details:

- Mediarium does not apply a file again if it has not changed. So the next start does not overwrite settings that you changed by hand.
- It only adds and changes. It never removes anything.
- `${NAME}` in this file is read from the environment of the Mediarium container, so passwords can stay out of the file.
- A problem in the file never stops Mediarium from starting. If the file has a problem, Mediarium changes nothing. It writes the reason to the log and shows it on the card. It does not try the same file again until you change it.
- Nothing is applied while there is no administrator account yet.

## For scripts

| Address | What it does |
|---|---|
| `GET /api/system/config-file` | the settings file |
| `POST /api/system/config-file/check` | the file as the body (`?replace=1` for replace mode). Answers `review` and a `hash` |
| `POST /api/system/config-file/apply` | the same body, with `?hash=` from the check. Signed-in browser only |
| `GET`, `PUT /api/system/config-file/start` | the switch for applying at start, and what the last apply at start did |

All of them need an administrator.

# Running a script after each import

Mediarium can run a script of your own each time it imports something: a movie, episodes, an album, an ebook or an audiobook. It also runs when a better version replaces one you had. Use it for extra steps that Mediarium does not do, such as calling another app, copying a file or writing a line to your own log.

It is off until you pick a script.

## Setting it up

1. Put the script in the `scripts` folder inside your config folder. In the container that is `/config/scripts`; on the host it is the folder you mapped to `/config`, for example `/volume1/docker/mediarium/config/scripts` on a Synology. Mediarium creates the folder the first time you open the page.
2. Make it executable: `chmod +x /path/to/config/scripts/myscript.sh`. It must also be readable by the user Mediarium runs as (`PUID`/`PGID`).
3. Make the first line name the program that runs the script (a "shebang"). The container has only a plain shell, so use `#!/bin/sh`. It has no Python or Bash, so a script that needs them does not start.
4. In Mediarium go to **Settings > Library and files > File names and importing > Run a script after each import**. Pick the script under **Script**, set the **Time limit (minutes)** if you want a different one, and press **Save**. **Try it** runs the script once, at once, with a made-up movie. Use it to check that the script works. If you add a script later, press **Refresh list**.

You can pick only files in that folder, and only on that page while signed in. An API key cannot choose or run a script. The reason: whoever can choose the script can run anything as Mediarium's user. Files whose name starts with a dot, folders, and links that lead out of the folder are not offered.

## What the script is told

The script gets its information in environment variables (named values the program can read). A variable is left out when there is nothing to put in it.

| Variable | What it holds |
|---|---|
| `MEDIARIUM_EVENT` | `imported`, or `test` for **Try it** |
| `MEDIARIUM_MEDIA` | `movie`, `episode`, `show` (a season pack), `album`, `ebook`, `audiobook` or `other` |
| `MEDIARIUM_TITLE` | The movie, show or book title; for music "Artist – Album" |
| `MEDIARIUM_YEAR` | The year, when known |
| `MEDIARIUM_EPISODE` | For TV: `S02E03`, `S02E03-E04`, or `Season 2` for a season pack |
| `MEDIARIUM_QUALITY` | The quality, for example `Bluray-1080p` or `FLAC` |
| `MEDIARIUM_PATH` | Where the file was saved, or the folder when several files came in together (a season pack, an album) |
| `MEDIARIUM_FOLDER` | The folder the files are in |
| `MEDIARIUM_RELEASE` | The name of the release that was downloaded |
| `MEDIARIUM_SIZE` | The size in bytes |
| `MEDIARIUM_PAGE` | The title's page in Mediarium, for example `/title/597` |

The script also gets `PATH`, `HOME`, `TZ` and `LANG`. It gets nothing else from Mediarium's own environment. It starts in the scripts folder.

A small example that keeps a list of everything imported:

```sh
#!/bin/sh
echo "$(date '+%Y-%m-%d %H:%M') $MEDIARIUM_MEDIA: $MEDIARIUM_TITLE $MEDIARIUM_EPISODE -> $MEDIARIUM_PATH" >> imported.log
```

## How it runs

- Only one script runs at a time. When several imports finish together, their runs wait in line. If more than 50 are waiting, the extra ones are dropped and a line is written to the log.
- A run is stopped after the time limit. The default is 5 minutes and the most is 60 minutes. Anything the script started is stopped with it. When the script ends, Mediarium also stops any program it left running in the background. **Try it** stops after 1 minute at most. If a run after an import is still going, **Try it** tells you to wait.
- The import does not wait for the script and does not depend on it.
- A run fails when it cannot start, ends with an exit code other than 0, or is stopped. Then the page shows what went wrong and the last lines the script printed, and a line is written to Activity. A run that went well shows only on the page.

## Turning it off

Pick **None (off)** and press **Save**. If you remove the file from the folder, the script also stops. The page then shows it as missing.

## For developers

- `GET /api/scripts` (administrators): `folder`, `scripts` (the executable files in it), `script`, `timeoutSec` and `lastRun`.
- `PUT /api/scripts` with `{"script": "myscript.sh", "timeoutSec": 300}`; an empty `script` turns it off. `POST /api/scripts/test` runs it once. Both answer 403 to an API key.
- Stored as `scripts.after_import` and `scripts.last_run`.

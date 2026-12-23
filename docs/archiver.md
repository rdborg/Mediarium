# Channel archiver

The Channel archiver follows YouTube channels and playlists and saves their videos to a folder that you choose. It can save only the sound, if you want music. It is **off** until you switch it on under **Settings > Basics > Media types**. It needs a copy of **yt-dlp** (a free command-line video downloader) that you supply yourself.

## Read this first

Downloading from YouTube may break YouTube's terms of service. You are responsible for what you download and for having the right to keep it. Mediarium does not include yt-dlp, does not download it and does not update it. You can only switch the module on after you tick a box that says you have read this.

## Setting it up

1. **Get yt-dlp yourself** from [its own project](https://github.com/yt-dlp/yt-dlp). Audio-only formats (mp3, m4a) and merging video need `ffmpeg` too (a tool that converts audio and video), on the same machine or in the same container.
2. Under **Settings > Basics > Media types**, the **Channel archiver** card has these fields:
   - **The yt-dlp file**: the full path, for example `/usr/local/bin/yt-dlp`. **Test** runs `yt-dlp --version` and shows the version it prints.
   - **Download folder**: where the videos go. Mediarium makes it if it is missing and checks that it can write there.
   - **Format for new channels**: **Video, up to 1080p** (mp4), **Audio only, mp3** or **Audio only, m4a**. Each channel can have its own.
   - **Videos per check**: the most videos to download for one channel in one check (starts at 5, range 1 to 50).
   - **Pause between downloads (seconds)**: how long to wait between two downloads (starts at 30, range 0 to 3600).
   - **Check every (hours)**: the time between checks (starts at 12, range 1 to 168).
   - **Longest for one video (minutes)**: starts at 60, range 5 to 720. Mediarium stops a download that takes longer.
   - **Other websites**: YouTube is allowed by default (`youtube.com`, `www.youtube.com`, `m.youtube.com`, `music.youtube.com`, `youtu.be`). To use any other website yt-dlp can read, add its name here first, for example `vimeo.com`. Only plain website names work, not full addresses or IP numbers.
3. Tick **I have read this** under the warning, press **Save**, then switch **Channel archiver** on. The switch refuses, and says why, if the box is not ticked, there is no folder, or the yt-dlp file does not answer with a version.

There is no setting for a cookies file, so videos that need a sign-in can't be downloaded.

### yt-dlp in Docker

Mediarium's Docker image does not include yt-dlp. Put the file next to your other config and mount it read-only:

```yaml
    volumes:
      - ./yt-dlp:/usr/local/bin/yt-dlp:ro
      - /srv/archive:/archive
```

Then set **The yt-dlp file** to `/usr/local/bin/yt-dlp` and **Download folder** to `/archive`. The file has to run inside the container, so use the standalone Linux build that matches it (`yt-dlp_linux` or `yt-dlp_linux_aarch64`). For audio or merged video, ffmpeg has to be in the container too. Update the file yourself when YouTube changes something and downloads start to fail.

## Following a channel

In the card, **Follow** takes the address of a channel (`https://www.youtube.com/@name`) or a playlist, an optional **Folder name** and a format. For a channel address, Mediarium adds `/videos` so the list holds videos and not the channel's tabs. Only `https` addresses on the allowed websites work.

- A new channel starts from now. The videos already there are marked as seen and not downloaded. Tick **Also download the videos already there** to get the older videos too, a few at a time (Mediarium looks at the newest 200 videos of a channel).
- The table **Followed channels and playlists** shows each channel with its format, when it was last checked, and how many videos are downloaded, waiting and failed. It also shows what went wrong. **Check now** checks the channel straight away and tries the failed videos again. **Stop following** (or **Remove**) stops following the channel and leaves the files where they are.
- Under the table, **Recent videos** lists the last 30 videos that were downloaded or failed, with the reason.

## How it runs

Every ten minutes a background job picks the channel that has waited longest, if its **Check every** time has passed, and checks it. It checks one channel at a time, and nothing is checked in the first ten minutes after Mediarium starts. A check does this:

1. It asks yt-dlp for the list of the newest videos. This downloads nothing.
2. It remembers every video id it has seen.
3. It downloads the new videos one after another, newest first, up to **Videos per check**, with the pause between two.

A video that fails is tried again at the next checks, three times in all.

Files go to `<download folder>/<channel name>/<title> [<video id>].<ext>`, with the `.info.json` yt-dlp wrote next to it. Slashes and other odd characters are taken out of the title before it becomes part of a file name. While a video downloads, it sits in a hidden `.archiver-...` folder inside the download folder. Mediarium cleans that folder up afterwards.

If you switch the module off, a running check stops after the video it is on. Your channels, the list of seen videos and the files are kept. Nothing is checked in safe mode.

## How it keeps yt-dlp in check

- Mediarium starts yt-dlp directly with a fixed list of options, and never through a shell. It always uses `--ignore-config`. The address always comes after `--`, so yt-dlp can never read it as an option.
- Addresses have to be `https` on an allowed website, with no user name or port.
- File names do not come from yt-dlp's `-o` templates with text from the video. yt-dlp writes `<id>.<ext>` and Mediarium renames it.
- Each download has a time limit. It also stops when you switch the module off or Mediarium stops.
- yt-dlp gets a small environment with no Mediarium keys. Only the last few lines of what it says are kept, and they show in the list when a video fails.

## Left out

- Audio-only mode does not file audio into the music library. Audio stays in the download folder, under the channel's name. Move it yourself or point your player at that folder.
- Videos do not show in Activity. The card has its own list.

## For scripts

All of these are for administrators.

| Route | What |
|---|---|
| `GET /api/archiver` | the settings, the followed channels and the last videos |
| `PUT /api/archiver` | save the settings (`ytdlpPath`, `folder`, `format`, `maxPerRun`, `pauseSeconds`, `intervalHours`, `timeoutMinutes`, `extraHosts`, `acknowledged`) |
| `POST /api/archiver/test` | `{"path": "..."}` runs `--version` and answers `{"version": "..."}` |
| `POST /api/archiver/sources` | `{"url", "name", "format", "backlog"}` follows a channel or playlist |
| `DELETE /api/archiver/sources/{id}` | stop following |
| `POST /api/archiver/sources/{id}/check` | check now, in the background |

The switch is `archiver` in `PUT /api/modules`. The settings are `modules.archiver` and `archiver.config` (see the [settings keys](./reference/settings-keys.md)).

The idea came from SanketBaraiya (#143); see the [community page](./community.md).

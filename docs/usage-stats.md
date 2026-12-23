# Anonymous usage numbers

Mediarium can send one small, anonymous message a day. It tells the project how many installs are in use and **which devices and setups are popular**, so Mediarium can be made to work better on them. It is **off until an administrator chooses Yes**. If you say No, nothing is ever sent. The totals of everyone who said Yes are **public**. All of it is in the open source code, so you can check every claim on this page.

## How you are asked

- The first time an administrator opens Mediarium (a new install, or an install that has just been updated), a window asks: **Yes, share anonymous numbers**, **No thanks**, or **Ask me later**. Nothing is chosen for you. **Ask me later** only closes the window until the next time you open the app.
- The window shows the exact message that would be sent, with the links to the code.
- You can change your answer at any time under **Settings > Basics > General > Anonymous usage numbers**. Switching it off forgets the random ID. **Reset my ID** makes a new one, used from the next day's message on. It never sends a second message on the same day.
- Accounts that are not administrators are not asked, and do not see the numbers.
- **Never ask, never send:** set the environment variable `MEDIARIUM_DISABLE_STATS=1` on the container. The window is not shown and nothing is sent, whatever you answered before. The variable is listed in [reference/environment.md](https://github.com/rdborg/Mediarium/blob/main/docs/reference/environment.md).

## What is in the message

One message a day, at most. It holds these fields and nothing else. The code is in [`internal/usagestats/usagestats.go`](https://github.com/rdborg/Mediarium/blob/main/internal/usagestats/usagestats.go). A test fails if a field is added without this page changing.

| Field | What it holds |
|---|---|
| `schema` | The version of the message layout (a small whole number). |
| `id` | A random ID of 32 characters (the digits 0 to 9 and the letters a to f), made on this install when you say Yes. It is not made from anything about you or the machine. It lets one install count once. |
| `version` | The Mediarium version, such as `4.0.3`. |
| `arch`, `docker` | `amd64`, `arm64` or `other`, and whether it runs in a container. |
| `cores`, `memory` | Bands, such as `3-4` cores and `4-8 GB` of memory, never exact figures. |
| `age` | How long the install has existed, as a band such as `1-3 months`. |
| `library`, `accounts`, `indexers` | Bands for how many titles, accounts and indexers there are, such as `101-1000`. |
| `media` | Which kinds of media are switched on: movies, tv, music, ebooks, audiobooks. |
| `features` | Which of a fixed list of features are in use: usenet, torrents, vpn, proxy, debrid, download-client, irc, import-lists, requests, sso, passkeys, kobo, notifications, subtitles. |
| `servers` | Which kinds of media server are connected: plex, jellyfin, emby, audiobookshelf, kavita, silo, tofa, webhook. |

Every value is a number band, a yes or no, or a name from these fixed lists. The receiver checks them against the same lists. It throws away any message that has anything else in it.

**Never sent:** your name, titles, folder or file names, host names, web addresses, the names of your indexers, Usenet provider or other services, passwords or keys, anything you typed, or error messages. The app also does not collect anything from your browser: no device, screen or browser details.

## Where it goes and what is kept

- The message goes to `https://mediarium.app/stats/ping.php`. The code that receives it is in [`tools/stats-receiver`](https://github.com/rdborg/Mediarium/tree/main/tools/stats-receiver) and is the same code that runs there.
- It keeps one row per install per day for 120 days, then deletes it. The row holds only the fields above.
- Like any web server, the server sees the address a message comes from while it arrives. That address is **not saved with the numbers**. To stop one address from sending thousands of fake installs, the server makes a one-way scrambled value (a hash) from the address. It adds a salt (extra random text) that is replaced every day, and the old salts are deleted. The scrambled value is kept until the day ends. Nobody can turn it back into an address or follow anyone from one day to the next.
- The totals are shown at <https://mediarium.app/stats/>. A group of fewer than 10 installs is never shown, so nobody can be picked out.
- Nobody outside the project is given the data. It is not sold, and it is not used for advertising.

## Not comfortable sharing from the app?

You can tell the project about your setup once, by hand, on the website: <https://mediarium.app/survey/>. The app is not involved.

- Every answer comes from a list: what it runs on, processor, memory, system, how it was installed, size, media servers, what it is used for and how you download.
- There is one optional short note. Only the maintainer reads it, and it is never shown.
- The survey asks for no name or email address. It does not record your address and does not look up where you are. The country (and what you would like next) is only what you choose to say.
- The answers are kept apart from the numbers the app sends. Someone who does both may be counted twice, and nothing links the two.
- To keep robots out, the page asks the server for a signed one-time token, waits a few seconds and does a small piece of work in your browser. The same limit per address as above applies.
- The answers are deleted after 24 months. The totals appear on the same public page, marked as self-reported.

## Live numbers about the project

The public page also shows the project's own numbers, read from the public pages of GitHub (stars, forks, the latest release, downloads of release files, open issues) and Docker Hub (pulls and stars), at most once an hour. They count the project, not people, and no personal information is involved. Downloads through the GitHub container registry are not public, so they are not shown.

## Good to know

- Only people who say Yes are counted, so the numbers are always lower than real use. They are good for comparing weeks and seeing what kinds of devices people run.
- Anyone with a script can fake a message. The limits above make large fakes hard, but the numbers are a guide, not a count of every install.
- If you run a fork, `usagestats.URL` is the one place in the code where you can point it elsewhere or switch it off.

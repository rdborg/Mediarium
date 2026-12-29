# Logs and errors

**Settings > System > Logs and errors** lists the things that went wrong, in plain words, with what to try. Only administrators can open it.

It is not a copy of the log file. Normal activity (a movie was added, a download finished) is in [Activity](activity.md). This page keeps only real problems. Examples are a download that failed, a Usenet provider that refused the login, an indexer that said "too many requests" and a disk that is full.

## What is recorded

| Where | Examples |
|---|---|
| Downloads | a download failed, an archive could not be unpacked, a repair (PAR2) did not work, parts of a release are missing |
| Usenet | the provider says there are too many connections, refused the login, has a fault, or cannot be reached |
| Indexers & Search | an indexer is limiting you, refused the key, cannot be reached or returned an error |
| Media servers | Plex, Jellyfin or Emby cannot be reached, or refused the sign-in, when Mediarium asked for a library refresh |
| Import | a file could not be moved into the library, a download had no video, a file is already there |
| Disk and folders | the disk is full, Mediarium may not write to a folder, a folder is missing |
| Database | a call to the database took several seconds |
| Movie and show info | TMDB or OpenSubtitles said Mediarium has asked for too much, TMDB refused the key |
| Notifications | a message could not be delivered |
| Updates and system | a check for updates or an update failed, Mediarium restarted itself |

If the database is busy with a long write when a problem happens, the problem waits and is saved a few seconds later. It tries up to five times, so a busy moment does not lose it.

Every kind of problem has a fixed code, such as `usenet.too_many_connections`. The [list of problem codes](reference/problem-codes.md) says what each one means and what to try.

## The page

![The Logs and errors page: counts of errors and warnings, filters, and a list of problems with the top one opened to show what happened, what to try and the technical detail](images/settings-logs.png)

*Settings > System > Logs and errors, with one problem opened: a notification that could not be delivered, what to try and where to go to fix it.*

- **Cards** at the top count errors and warnings today (since midnight) and in the last 7 days. An error is something that failed and didn't fix itself. A warning is something that went wrong but Mediarium worked around, or that may pass by itself.
- **Filters** narrow the list by level, by part of the app, by time (a preset or your own dates), by words (**Search the log** looks in the message, the technical detail and the name of the movie or show) and to **Only unread**. **Clear filters** puts them back.
- **Each problem** is a card with the level, the part of the app, a plain title, when it last happened, how many times, the movie or show it was about and the download (links). A red **New** tag stays until you mark it as read. On a wide screen the cards sit three across. On a medium screen they sit two across. On a phone they sit one under the other.
- **Open a card** (the arrow at its top right) to see **What happened**, **What to try** (with a button to the settings page where it can be fixed) and **Technical detail** (with a **Copy** button). Activity and the title pages use plain words. The exact error text is here. If the page has no help for a problem yet, it shows the problem's own message and the detail.
- **Mark as read** on a card clears its **New** tag. **Mark all as read** at the top clears every unread problem that matches your filters, not only the ones on screen. With no filter on, it clears all of them. It asks first and says how many it will mark.
- The page loads 30 problems at a time and says how many there are in all ("Showing 30 of 412"). **Show 30 more** adds the next 30. The cards at the top always count everything, and marking a problem as read doesn't move the list.
- The page updates by itself while it is open.

The same problem happening again within 10 minutes is counted on the same row ("14 times, last 2 minutes ago") instead of adding a new one. When it is about a movie, show or album, the same problem for that title is also counted on one row for 24 hours, even when a different download caused it. A different indexer, server or title gets its own row.

## Where else you see it

- A **red dot** appears next to **Settings** in the sidebar while there are errors from the last 24 hours that nobody has marked as read. Once Settings is open, the dot is next to **System**, and the number of them is next to **Logs and errors**.
- The **dashboard** shows "N new errors in the last 24 hours" in its "Needs your attention" box, with a link to this page.

## Copy for support and the log file

- **Copy for support** copies the report you attach to a support request: version, database, setup warnings, the latest problems from this page and the last 500 lines of the log.
- **Download log file** saves the problems as a plain text file. It holds every problem that matches your filters, not only the ones loaded on the page. To save everything, clear the filters first.

Mediarium takes passwords, API keys and tokens out before it stores anything, so what you copy or download is safe to send. To send it straight from Mediarium, use the bug button at the bottom of the sidebar ([Report a problem or share an idea](report-a-problem.md)).

## Messages about errors

Switch on **Tell me when an error happens** at the bottom of the page to get a message too. It goes to the places you set up under [Notifications](notifications.md) that have **Something is wrong** ticked. Only errors are sent, not warnings. A problem that repeats is sent once, and again after 10 quiet minutes. If the connection check already told you about an indexer or Usenet server, you are not told a second time. The setting is `notify.on_problems`.

## Detailed logging

**Detailed logging**, at the bottom of the page, makes Mediarium write more to its log. With it on, the log also gets small details it normally leaves out. Two examples:

- What an app like nzb360 asked for, when one of its cards stays empty.
- How torrents are doing at finding peers: which trackers answered, how many peers were found and connected, and how far a magnet link got. This is one line a minute while a magnet link waits and one every five minutes while a torrent downloads.

Use it when you are tracking down a problem with someone who is helping you. Switch it on, repeat what went wrong, press **Copy for support** (the log lines are in what it copies), and switch it off again. It writes a lot, so the recent lines fill up fast.

The switch works at once, with no restart. It stays on after a restart until you switch it off. Only administrators can change it. Passwords, API keys and tokens are taken out of the extra lines like any others. The setting is `log.debug`.

## How long problems are kept

Problems are kept for **30 days**, and at most 2000 of them. A shorter time in **Keep finished downloads and activity for** (under **Settings > System > Server**, in the clean-up card) applies here too. See [History and activity](downloads.md#history-and-activity). The setting key is `cleanup.history_retention_days`. The daily [clean-up](downloads.md#clean-up) removes older ones.

## "Mediarium is slow to answer right now"

This is a small yellow notice in the bottom right corner. It sits over the page and never pushes the page down. It appears when Mediarium itself takes more than 10 seconds to answer the page, for example while a big download is being unpacked or a library import is running. It waits until the slowness has lasted a few seconds, so one slow answer doesn't make it flash. It stays while the slowness lasts and goes away by itself a moment after answers are quick again. **Try again** reloads the page. You don't need to do anything. If it stays for a long time, check that the server isn't out of memory or disk space (**Settings > System**).

Lists that come from outside services don't raise it: Discover (TMDB, MusicBrainz, Open Library), the search box, release searches on your indexers, subtitles and media server links. Those show their own loading placeholders. If one of the services doesn't answer at all, the message names it ("Open Library is slow to answer right now") instead of blaming Mediarium.

## Examples

**"Too many connections to your Usenet provider."** Your provider allows only so many connections at once for one login. If another program such as SABnzbd uses the same account, stop it, or lower the number of connections in **Settings > Downloading > Usenet**. While the provider complains, Mediarium lowers the number by itself. Downloads keep going, only slower.

**"Could not get a file from an indexer."** A download was chosen, but the indexer didn't hand over the file that starts it (the NZB or torrent file). This is filed under **Indexers**, not Usenet, because your Usenet provider was never asked. Use **Test** on the indexer. If it works, retry the download in **Activity**.

**"The disk is full."** Free some space, or run **Clean up now** on **Settings > System > Server**. Then open **Activity** and retry the download. A Usenet release or a built-in torrent that is bigger than the free space is refused before it starts ("there is not enough free disk space in the downloads folder for this release"), and Mediarium tries it again by itself later.

**"Mediarium may not write to a folder."** Give the user Mediarium runs as (the `PUID` and `PGID` you set) read and write access to the folder. On a Synology, check the permissions of the shared folder.

## For scripts

Administrators only, like the page: `GET /api/system/problems` (filters and paging; `summary=1` for only the counts), `POST /api/system/problems/read`, `GET /api/system/problems/export` (plain text), `PUT /api/system/problems/notify` and `PUT /api/system/problems/debug`. See [reference/api.md](reference/api.md).

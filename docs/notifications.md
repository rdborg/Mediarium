# Notifications

A notification tells you when something happens. For example: a download started or finished, a download failed, Mediarium needs a decision, a subtitle arrived, the connection to your Usenet provider or an indexer broke, a download client went down or came back, an error was added to Logs and errors, or a new version of Mediarium is out. Administrators set notifications up in **Settings > Media servers and apps > Notifications**.

## The page

- **Your notifications** is at the top. It lists everything you have set up, one card each, with the logo, the name, where it goes and what it tells you about. Every card has an **on/off switch** (off keeps the settings but sends nothing), **Test** (sends a test message at once), **Edit** and **Remove**. If you have no notifications yet, the section says so and suggests ntfy, which needs no account.
- **Add a notification** is below it. The list of ways to be notified is on the left. The form for the one you picked is on the right. On a phone the list is a row that you slide sideways. Mediarium keeps what you type in one method while you look at the others. A small dot marks the ones you started. The text stays until you press the add button (**Add** and the name of the method, for example **Add Discord**).

![The Notifications page with three notifications set up (ntfy, Discord and email) and the list of methods to add](images/settings-notifications.png)

*Settings > Media servers and apps > Notifications: the notifications you have set up, each with its switch, Test, Edit and Remove, and the ways to add another below.*

## Ways to be notified

| Method | What it needs |
|---|---|
| Email | The outgoing (SMTP, the standard mail-sending protocol) server of your email account, a login if it needs one, a "from" and a "to" address. Gmail and Outlook need an app password. The **From name** box sets the sender name that emails show. The default is Mediarium. |
| ntfy | A topic name, nothing else. Free push messages to your phone. Use your own ntfy server if you have one. |
| Gotify | The address of your Gotify server and an application token. |
| Pushover | Your user key and an application token from pushover.net. |
| Slack | An incoming-webhook address from a Slack app. |
| Discord | A webhook address from a channel's Integrations settings. |
| Telegram | A bot token from @BotFather and the chat ID. |
| Matrix | The address of your Matrix server, the ID of a room, and an access token for an account that is in that room. See [Matrix](#matrix). |
| Home Assistant | The address of Home Assistant and a long-lived access token (for a notify service), or a webhook ID (to start an automation). See [Home Assistant](#home-assistant). |
| Apprise | The address of an Apprise API server, and either the service addresses to send to or the key of a configuration saved on that server. See [Apprise](#apprise). |
| Push to this device | Notifications sent straight to the phone or computer you use, through the browser. No app or account needed. See [Push to this device](#push-to-this-device). |
| Webhook | Any web address. Mediarium sends it a small JSON message (structured text a program can read), for your own automations. You can write your own JSON body with `{{event}}`, `{{title}}`, `{{message}}`, `{{at}}` and the release details listed [below](#what-a-message-looks-like). |

### Matrix

Mediarium posts into one room as an account that you choose. A separate account only for Mediarium is the best choice.

1. Make the account (or use your own) and join it to the room.
2. **Access token:** in Element, Settings > Help & About > Advanced > Access Token. Anyone who has it can act as that account, so treat it like a password. Mediarium stores it encrypted and never shows it again.
3. **Room ID:** in the room's settings, Advanced, copy the internal room ID. It starts with `!`, like `!abcdefg:example.org`. A room alias that starts with `#` does not work.
4. **Homeserver address:** the server your account lives on, for example `https://matrix.org`.

Mediarium sends messages as normal text with the details in bold, so your phone makes a sound for them. (A Matrix "notice" stays silent with the usual settings.) Mediarium does not do end-to-end encryption. In an encrypted room, its messages show as not encrypted. A room without encryption is the simplest choice.

### Home Assistant

There are two ways. Fill in only one of them:

- **A notify service.** Create a **long-lived access token** at the bottom of your profile page in Home Assistant and paste it in. **Notify service** is the name after `notify.` in Developer tools > Actions, for example `mobile_app_your_phone`. Leave it as `notify` to use `notify.notify`. Mediarium sends the subject as the title and the details as the message.
- **A webhook.** Leave the token empty and give a **Webhook ID**. Mediarium posts to `/api/webhook/<id>` with the event, title, message, time and (when there is one) the link and poster, as JSON. In your automation use a Webhook trigger with the same ID and read `trigger.json`. Webhook triggers only accept requests from your local network unless you changed that on the trigger.

If both are filled in, the webhook is used. The webhook ID and the token are stored encrypted. Use the address you open Home Assistant at, for example `http://homeassistant.local:8123`.

### Apprise

[Apprise](https://github.com/caronc/apprise-api) is a small server that can send a message to dozens of services (Teams, Signal, Mastodon, SMS gateways and many more). Mediarium talks to its API and Apprise does the rest.

- **Apprise API address:** where your Apprise API server runs, for example `http://apprise:8000`. If it asks for a login, fill in the username and password too.
- **Either** the **Service addresses**: one or more Apprise addresses such as `discord://webhook_id/token`, separated by commas. They contain tokens, so Mediarium stores them encrypted. Mediarium sends them with every message (Apprise's "stateless" mode). **Or** the **Configuration key** of a configuration that you saved on the Apprise server. Then the services come from there. Use one or the other, not both. You cannot clear a saved value by leaving the box empty. To switch from addresses to a key (or back), remove the notification and add it again.
- **Tag:** optional. Only the services with this tag get the message.

If Apprise cannot reach one of its services it answers with an error (424) and the test says so; the details are in the Apprise log.

Matrix, Home Assistant and Apprise use Mediarium's usual address check, like the other methods. They also have the **Send a test** log and the choice of events.

### Webhook headers

If the service behind your webhook needs a token, add it as a header. Under **Custom headers** press **Add header** and fill in a name and a value, for example `Authorization` and `Bearer your-token`. You can add up to 10. Every message and every test sends them. Mediarium stores the values encrypted, as it does the webhook address, and never shows them again. When you edit the webhook, you see only the names. An empty value keeps the saved one. If you change the webhook address, you must type the values again. Mediarium sets `Host`, `Content-Length`, `Content-Type` and `Connection` itself, so you cannot use those.

## Adding one

1. Choose the method on the left.
2. Fill in the fields. Each has a short explanation under it. A star marks the required ones. The page points out mistakes as you type, for example an address without `http://`, an email address without an `@`, or a port that is not a number.
3. Under **Tell me when**, choose what it should tell you about: **Download started**, **Downloaded**, **Failed**, **Needs a decision**, **Subtitles**, **Something is wrong**, **New version** and **Requests** (someone asked for a title, reported a problem or asked for a removal). There are also **Weekly summary** (see [below](#weekly-summary)), **Download client down** and **Download client back** (see [below](#download-client-down-and-back)), and **TRaSH Guides sync applied** (see [below](#trash-guides-sync-applied)). The default is Downloaded, Failed, Something is wrong, New version and Requests. The download client events and the TRaSH Guides event are off until you tick them. Notifications that you made before these events existed do not get them.
4. Press **Send a test** and check your device. Then press the add button (for example **Add Discord**). Adding works without a test, but a test finds a wrong address or password before you need the notification.

**Failed** comes when Mediarium has nothing else to try right now. When a release is broken, Mediarium starts another one by itself and stays quiet. You get a message when no other release takes over, or when the problem is not the release (for example a full disk). [Activity](./activity.md) lists every failed release.

### The test log

**Send a test** shows a dark log box under the form, for every method, with a line for each step and the time it happened, for example:

```
14:05:01.113  Connecting to smtp.example.com:587
14:05:01.290  Connected
14:05:01.291  Starting a secure connection
14:05:01.402  Secure connection started (TLS 1.3)
14:05:01.403  Signing in as name
14:05:01.655  Sign-in refused: wrong username or password (535)
```

The last line is the result. It is `Done: accepted by the server`, or the reason it failed, such as `Could not connect: connection refused`, `Refused: wrong token, key or password (401)` or `Not found: check the address, topic or chat (404)`. **Copy** puts the whole log on your clipboard. The log never has passwords, tokens or the secret part of a webhook address. The one-line result stays above the log. The same log appears when you press **Test** on a notification that you already set up. Scripts get the lines as `steps` (`time`, `text`, `ok`) in the answer of `POST /api/notifications/test`.

## What a message looks like

Every message has a subject and the same details, made from one template. An email, a Discord message and a phone push all say the same:

| Event | Subject |
|---|---|
| Downloaded | `Night Harbour (1997) is ready to watch` (an album: `is ready to listen to`) |
| Download started | `Downloading Night Harbour (1997)` |
| Failed | `Download failed: Night Harbour (1997)` |
| Needs a decision | `Needs your decision: Night Harbour (1997)` |
| Subtitles | `Subtitles added: Night Harbour (1997)` |
| Something is wrong | `Mediarium needs attention: your Usenet login was refused` |
| New version | `Mediarium 2.1.0 is available` |
| Test | `Mediarium test message` |

Under the subject are one sentence and a small table. The table has the title, year, quality, size, where the file was saved (or the reason it failed, or the release name) and the time.

The "download started" and "ready to watch" messages also say what Mediarium knows about the release. Each item has its own row, and a row appears only when Mediarium knows the item. The items are the **release group**, the **indexer** it came from, the **custom format score** and the **custom formats** it matched (the five that count most). The score appears only when the quality profile has custom formats. It has its sign, like `+1750`. For a movie or show that you downloaded earlier, the "ready to watch" message shows the same rows. Mediarium works them out from the release name and the profile as they are now.

When subtitles are on, the "ready to watch" message also has a **Subtitles** row. It says where the subtitles stand at the moment of the import. `Already there (en, nl)` means Mediarium found the wanted languages next to the video, inside it, or in the download. `Already there (en), nl still missing` means one language is missing. `None yet, searching for en` means automatic downloading is on and Mediarium is about to look. With automatic downloading off, the row says `None yet, not downloaded`. The row is left out when subtitles are off. It shows what was there when the file arrived. If Mediarium then downloads a subtitle, it sends its own **Subtitles** message, if you chose that event. For a season pack the row covers all its episodes.

- **Email** is a formatted page with the Mediarium name on the brand colour, the poster, the table and an **Open in Mediarium** button. It also has a plain-text version of the same message, for mail programs that do not show pages. It loads only the poster picture from TMDB: no tracking pictures, scripts or fonts. A message about a problem has a warmer colour under the header.
- **Discord** gets an embed with the poster as a thumbnail and a field per detail. **Slack** gets a header, the sentence, the details in two columns and a button. **Telegram** gets bold text and a link. **ntfy** gets a title, a priority, an emoji tag for the event, and the title's page as the tap action. **Gotify**, **Pushover** and webhooks get the same subject and details in their own format.
- A webhook gets `event`, `title`, `message` and `at`. It also gets `customFormatScore` (a number), `customFormats` (a list of names), `releaseGroup`, `indexer` and `size` (in bytes), each only when it is known. It also gets `details` (a list of `label` and `value`), and `link` and `poster` when there are any. On a "downloaded" message while subtitles are on, it also gets `subtitles` (the same words as the Subtitles row). `title` is the subject. `message` is the sentence with the details, one per line. A custom JSON body can use the same `{{title}}` and `{{message}}`. It can also use `{{subtitles}}`, `{{customFormatScore}}`, `{{customFormats}}` (names separated by commas), `{{releaseGroup}}`, `{{indexer}}`, `{{size}}` (bytes) and `{{sizeText}}` (like `4.2 GB`). Each is empty when there is nothing to say. Put them inside quotes, as in `{"score": "{{customFormatScore}}"}`.

### Download client down and back

Tick **Download client down** and **Download client back** on a notification to hear when a download client stops answering and when it answers again. This covers the torrent client you connected (qBittorrent, Transmission, Deluge...), the Usenet downloader you connected (SABnzbd or NZBGet) and the built-in Usenet downloader. Mediarium makes no extra checks. It notices when the requests it already makes to the client fail. It makes those requests while a download runs and while you have the Activity page open.

- A client counts as down after three failed checks in a row that cover at least one minute. So a quick restart does not count. Message: `qBittorrent can't be reached: connection refused.`
- When it answers again, you get one message: `qBittorrent is reachable again after 12 minutes.` You only get "back" for an outage you were told about.
- You get one message for one outage. A new "down" message waits until ten minutes have passed since the last message about that client. So a client that keeps going down and up does not fill your phone.
- A client that answers but refuses the login or the category does not count as down. The Health list and the download itself already tell you about that.
- "Down" is sent at once, even in quiet hours. "Back" waits for the quiet hours to end, like the other everyday messages.
- Both are off for every notification that already exists. The built-in torrent downloader is not a separate program, so it sends neither.


### TRaSH Guides sync applied

Tick **TRaSH Guides sync applied** to hear when the update of your TRaSH custom formats changed something (see [Keeping the TRaSH formats up to date](quality-profiles.md#keeping-the-trash-formats-up-to-date)). It covers the automatic daily or weekly update and the **Update from TRaSH** button.

- You get one message per update that changed at least one format, for example: `2 custom formats updated from the TRaSH Guides.` with the rows **Custom formats** (the first five names, then `and 3 more`), **Profile scores** (`4 scores changed in 2 profiles`, only when a score moved) and **Started by** (the automatic update, or the button).
- When the guides have nothing new, Mediarium sends nothing. To change that, tick **Also tell me when nothing changed** under the event. The box appears after you tick the event, and it applies to every notification that listens for the event. Then you get `TRaSH Guides checked: nothing needed updating.` after each check.
- When a check fails (for example, GitHub cannot be reached), you always get `TRaSH Guides check failed: <reason>.`, with or without that box.
- Mediarium does not apply the size limits from the TRaSH Guides by itself, so they never appear here.
- It is an everyday message. Quiet hours hold it back until they end.
- A webhook gets the usual `event` (`trashsync`), `title`, `message` and `details`, and `customFormats` with the names of the formats that changed (up to ten). The custom body placeholder `{{customFormats}}` has them too.
- It is off for every notification that already exists, and for new ones, until you tick it.


### The link

**Quiet hours** is a card on the Notifications page. Tick **Hold everyday messages from** and pick two hours, for example 23:00 to 7:00. Mediarium holds everyday messages in that time. These are download started, ready to watch, subtitles, new version, weekly summary, download client back and TRaSH Guides sync applied. The held messages arrive together, one after the other, when the quiet hours end. Mediarium always sends problems at once: a failed download, a broken connection, a download client that is down, and a decision to make. Mediarium keeps waiting messages in memory, so a restart during the quiet hours drops them. The hours are server time. Stored as `notify.quiet_hours` ("23-7"). Scripts use `notifyQuietHours` in `PUT /api/settings`. A season pack already sends one message, not one per episode.

**Link in messages** is the address that you open Mediarium at, for example `https://mediarium.example.com`. You set it in **Settings > Basics > General**, under **Address of Mediarium**. Mediarium saves it by itself. With this address, messages get the **Open in Mediarium** button, and the footer of an email links to Mediarium. Without it, messages have no link. Scripts use `publicUrl` in `PUT /api/settings`. It is stored as `server.public_url`.

**What is checked.** Web addresses must start with `http://` or `https://` and name a server. The email server is a bare host name (`smtp.gmail.com`, with no `http://` and no port). The port is a number from 1 to 65535. Every From and Send to address must look like `name@example.com`. Email needs a username and a password together, or neither. Tokens and keys cannot contain spaces or line breaks. A Telegram chat ID is a number (groups start with a minus sign) or an `@channel` name. The page shows what is wrong under the field. The server refuses the same mistakes if you use the API directly.

## Push to this device

Push sends notifications to a phone or computer through its own browser, as a regular app does. You install nothing and need no account.

1. Open Mediarium **on the device** that should get the notifications, at its secure address (https). Browsers allow push only on secure pages, or at `localhost` on the server itself. If you open Mediarium at `http://192.168.x.x:8264`, first put it behind a reverse proxy (a web server in front of Mediarium that adds https).
2. **iPhone and iPad** (iOS 16.4 or later): tap Share > **Add to Home Screen**, then open Mediarium from the new icon. Push only works from there, not in Safari itself.
3. Go to **Settings > Media servers and apps > Notifications**, choose **Push to this device**, press **Allow notifications on this device** and allow it when the browser asks. Mediarium fills in the name with the kind of device, such as "iPhone". You can change it.
4. Pick when it should tell you, press **Send a test**, then press the add button.

Do this on each device that you want to notify. Each device is its own entry in the list. When you tap a notification, Mediarium opens at that title if **Link in messages** is set. If not, it opens at the dashboard.

Mediarium encrypts the messages for that device alone before they leave your server. The push service of the browser maker (Google, Apple, Mozilla or Microsoft) passes them on but cannot read them. Your server signs them with its own key. Mediarium makes the key the first time it starts and keeps it encrypted with the other settings. So no one else can send to your devices.

A device can stop getting messages, for example after you remove the Home Screen icon or switch notifications off in its settings. Then the next message fails with "this device isn't subscribed any more". Remove the device from the list and allow notifications on the device again.

## Weekly summary

Once a week, Mediarium can send one short message about the week. It says how many downloads arrived (movies, shows, albums, books), how many failed, how many subtitles were added, how many movies and episodes are still missing, and how many downloads are waiting in the queue. It leaves out counts of zero. A quiet week gets one line that says so.

The summary is off until you choose a day. On the Notifications page, under **Weekly summary**, pick the day and the hour (server time). If you pick a day but no hour, Mediarium uses 9:00. The summary goes to the notifications that have **Weekly summary** ticked. Tick it on the ones you want. It is not ticked on the notifications that you already have. **Send one now** sends a summary at once, so you can see what it looks like. That one does not count, so the scheduled one still comes on its day. Mediarium sends the summary once a week, even if Mediarium restarted. Stored as `notify.digest_day` (0 is Sunday) and `notify.digest_hour`. Scripts use `digestDay` (-1 for none) and `digestHour` in `PUT /api/settings`. `POST /api/notifications/digest` sends one now.

## Changing or removing one

**Edit** opens the same form with your values filled in. Mediarium stores passwords, tokens, keys, webhook addresses and ntfy topics encrypted and never shows them again. Their fields say "Saved. Leave empty to keep it." So you do not need to type them again to keep them. **Save changes** saves your edits. A test from the edit form uses what is in the form.

## Connection watch

Every half hour, Mediarium checks that your Usenet provider and indexers still accept your login. It logs in to Usenet providers every time. It asks indexers much less often, because many free ones allow only a few requests a day. Mediarium skips an indexer when a search or feed read has worked since the last check. It asks an indexer at most once every 6 hours. The check is the small "capabilities" question that indexers answer. It is not a search. Mediarium does not ask an indexer that has used up its daily limit ([Daily limits](./indexers.md#daily-limits)). The **Test** button on an indexer in Settings still does a real search. **Check now** runs the check at once and asks every indexer. If one stops working, Mediarium tells you once, and again when it works again. Turn on **Something is wrong** on a notification to get these messages. The box **Check every … minutes** sets how often the check runs. Use 5 or more, or 0 to turn the checks off, and press **Save**. Scripts use `monitorIntervalMinutes` in `PUT /api/settings`. It is stored as `monitor.interval_minutes`.

## Errors

Turn on **Tell me when an error happens** at the bottom of **Settings > System > Logs and errors**. Then, each time a new error is added to that page, you get a message through the notifications that have **Something is wrong** ticked. Mediarium does not send warnings. This is off by default. See [Logs and errors](logs-and-errors.md#messages-about-errors).

## New versions

Once a day (see [INSTALL.md](./INSTALL.md#knowing-when-there-is-a-new-version)), Mediarium checks whether a newer release is out. When there is one, it sends one message for that version to every notification that has **New version** ticked. It does not send more messages for the same version. Notifications that you made before this event existed do not have it ticked. Edit them to add it.

## For scripts

`GET /api/notifications`, `POST /api/notifications`, `PUT /api/notifications/{id}` (also used by the on/off switch), `DELETE /api/notifications/{id}`, `POST /api/notifications/test` (send the form as it stands, or just `{id}` for a saved one), `GET /api/notifications/types` (the methods and their fields) and `GET /api/notifications/events` (the events you can choose) are listed in [reference/api.md](./reference/api.md). All are administrator-only.

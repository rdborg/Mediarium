# Mediarium on a QNAP NAS

Mediarium runs on a QNAP NAS with **Container Station** (the QNAP app that runs Docker containers). It uses the same compose file as every other Docker install. The [install guide](./INSTALL.md) has the general background (folders, hardlinks, updating).

## What you need

- **Container Station 3.** To install it, open App Center, search for "Container Station" and press Install.
- A QNAP with an Intel/AMD or 64-bit ARM processor. Mediarium's image is built for `amd64` and `arm64`.

## Step 1: Find your PUID and PGID

Mediarium writes files as a user and group that you choose, by number. These are your `PUID` (user) and `PGID` (group).

- **Already run Radarr, Sonarr or SABnzbd in Container Station?** Open that container's details and use its `PUID` and `PGID`.
- **Otherwise, over SSH:** go to **Control Panel > Network & File Services > Telnet / SSH** and allow SSH. Connect from your computer with `ssh youradmin@<nas-ip>`. Then run `id youruser` (the user that owns your media). The `uid` number is your `PUID`, and the `gid` number is your `PGID`.

## Step 2: Folders

Use **one shared folder** for downloads, movies and TV, so finished downloads are hardlinked. A hardlink is a second name for the same file, so it is instant and uses no extra space. A hardlink cannot cross from one shared folder to another.

```
Shared folder "data"  (/share/data)          ->  mapped as /data
├── downloads/
├── movies/
├── tv/
└── music/                                   only if you use music
Shared folder "Container" (/share/Container)
└── mediarium/                               ->  mapped as /config
```

1. Go to **Control Panel > Privilege > Shared Folders > Create** and make a shared folder named `data` (or use the one you already have). Give your user **Read/Write**.
2. In **File Station**, create a folder `mediarium` inside the `Container` shared folder (Container Station creates `Container` for you). Also create `downloads`, `movies` and `tv` (and `music`) inside `data`. **Create every folder you map before you start the application.** Otherwise Container Station stops with an error like `Bind mount failed: '/share/data/downloads' does not exist`.
3. `/share/data` is QNAP's shortcut to the shared folder, wherever it lives. If you are unsure, right-click the folder in File Station and choose **Properties** to see the path.

## Step 3: Create the application

1. Open **Container Station > Applications > Create**.
2. **Application name:** `mediarium`.
3. Paste this into the YAML editor and change the marked values:

```yaml
services:
  mediarium:
    image: ghcr.io/rdborg/mediarium:latest
    container_name: mediarium
    restart: unless-stopped
    ports:
      - "8264:8264"
      # Optional torrent port. Delete these two lines if you only use Usenet.
      - "58264:58264/tcp"
      - "58264:58264/udp"
    environment:
      - PUID=1000          # CHANGE: your uid from step 1
      - PGID=100           # CHANGE: your gid from step 1
      - TZ=Europe/London   # CHANGE: your timezone
      - DOWNLOADS_DIR=/data/downloads
      - MOVIES_DIR=/data/movies
      - TV_DIR=/data/tv
      # Optional folders. Take off the # to use one (see "Optional folders" below).
      # - MUSIC_DIR=/data/music
      # - EBOOKS_DIR=/data/ebooks
      # - AUDIOBOOKS_DIR=/data/audiobooks
    volumes:
      - /share/Container/mediarium:/config
      - /share/data:/data
```

   Already have a library? Point `MOVIES_DIR` and `TV_DIR` at it inside `/data` (for example `/data/media/movies`). If other download apps use `/data/downloads`, give Mediarium its own folder: `DOWNLOADS_DIR=/data/downloads/mediarium`. See [Choosing your folders](./INSTALL.md#choosing-your-folders).
4. Click **Validate** to check the YAML, then **Create**. Container Station downloads the image and starts Mediarium.
5. Open `http://<nas-ip>:8264` and follow the setup wizard.

## Optional folders: music, ebooks and audiobooks

Music, ebooks and audiobooks each switch on under **Settings > Basics > Media types**.

- **Inside `data`:** create the folder (for example `music`), then remove the `#` in front of the matching `environment` line above. Nothing else needs mapping.
- **In another shared folder:** add a line under `volumes:`, for example `- /share/music:/music` (or `/ebooks`, `/audiobooks` on the right). You don't need an `environment` line when the right side keeps those names.

To add one later, edit the application's YAML, then save it with **Update** so the container is recreated. In Mediarium, switch the type on and check the folder under **Settings > Library and files > Folders**.

## Updating

1. Over SSH, download the newest image: `docker pull ghcr.io/rdborg/mediarium:latest`.
2. In **Container Station > Applications**, open **mediarium**'s actions menu and choose **Edit**. Save it with **Update** so the container is recreated with the new image.

If your Container Station version has no such option, delete the application (your mapped folders are kept) and create it again with the same YAML. It then uses the newest image. Your settings and library stay, because they live in the folders you mapped. The menu names above can differ slightly between Container Station versions.

When a new version is out, administrators see a card on the dashboard and on **Settings > Basics > General**. If the release is signed, the card also has an **Update now** button. See [Update now](./INSTALL.md#update-now-docker-image).

## Backing up

Back up `/share/Container/mediarium` (`app.db` and `secret.key`) with Hybrid Backup Sync. Keep the two files together. You can also use **Settings > System > Backup and restore** in Mediarium to download a backup zip.

## Troubleshooting

- **A folder is "not writable":** `PUID`/`PGID` do not match a user with Read/Write on the shared folder. Check the numbers again, and check the shared folder's permissions (**Control Panel > Privilege > Shared Folders > Edit Shared Folder Permissions**).
- **"Finished downloads will be copied, not moved" in the setup wizard:** downloads and library are in different shared folders or mapped as separate lines. Everything works, but each file is copied. To make moves instant, use one shared folder mapped once as `/data`.
- **`Bind mount failed ... does not exist`:** a folder on the left of a `volumes` line doesn't exist. Create it in File Station with exactly that name, then start the application again.
- **The wizard shows `/movies`, `/tv` and `/downloads`, or "This folder isn't mapped to your server yet":** the folder lines in `environment` are missing, or you changed them after the first start. Fix them and update the application.
- **The page does not open:** check that the application is running and read its log in Container Station. It should say `Mediarium listening on :8264`. QNAP's firewall (QuFirewall) may need a rule for port 8264. If another app uses 8264, change the left number, for example `"8265:8264"`.
- **Container Station rejects the YAML:** click **Validate**. The cause is usually indentation that was lost while pasting.

More answers: [INSTALL.md troubleshooting](./INSTALL.md#troubleshooting).

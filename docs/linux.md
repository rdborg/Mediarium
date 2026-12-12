# Mediarium on Linux

On a Linux server (Debian, Ubuntu, Fedora, Raspberry Pi OS 64-bit, and so on) Mediarium runs in Docker. There is no installer without Docker for now (see [What runs where](./PLATFORMS.md)).

This page is the short version, with Linux tips. The full steps are in the [install guide](./INSTALL.md).

## 1. Install Docker

Follow [docs.docker.com/engine/install](https://docs.docker.com/engine/install/) for your distribution. Then check that Compose works:

```bash
docker compose version
```

To run `docker` without `sudo`, add yourself to the `docker` group: run `sudo usermod -aG docker $USER`, then log out and in again.

## 2. Make the folders

Use one parent folder for downloads, movies and TV, so finished downloads are hardlinked (a hardlink is a second name for the same file: it is instant and uses no extra space). Also make a small folder for Mediarium's settings. For example:

```bash
sudo mkdir -p /srv/data/downloads /srv/data/movies /srv/data/tv /opt/mediarium/config
sudo chown -R $(id -u):$(id -g) /srv/data /opt/mediarium
id
```

The last command prints your `uid` and `gid`. Those are your `PUID` and `PGID`.

Do you want music too? Make the folder inside `/srv/data`. For example, run `sudo mkdir -p /srv/data/music` and `sudo chown $(id -u):$(id -g) /srv/data/music`. Then remove the `#` in front of `MUSIC_DIR=/data/music` in the compose file. Ebooks and audiobooks (`EBOOKS_DIR`, `AUDIOBOOKS_DIR`) work the same way. Nothing more needs mapping. To add one later, create the folder, add the line and run `docker compose up -d` again.

## 3. Create the compose file and start

```bash
cd /opt/mediarium
nano docker-compose.yml
```

Paste [the compose file from the install guide](./INSTALL.md#the-compose-file), then change:

- `PUID` and `PGID` to the numbers from `id`, and `TZ` to your timezone.
- The two `volumes` lines to `/opt/mediarium/config:/config` and `/srv/data:/data`. If a folder in the compose file doesn't exist, Docker creates it as `root`. So make your folders first, as above.

Save (Ctrl+O, Enter, Ctrl+X in nano) and start it:

```bash
docker compose up -d
docker compose logs -f mediarium
```

When the log says `Mediarium listening on :8264`, open `http://<server-ip>:8264` and follow the setup wizard. (Press Ctrl+C to stop watching the log. Mediarium keeps running.)

## Updating

```bash
cd /opt/mediarium
docker compose pull
docker compose up -d
```

When a new version is out, administrators see a card on the dashboard and on **Settings > Basics > General**. If the release is signed, the card also has an **Update now** button. See [Update now](./INSTALL.md#update-now-docker-image).

## Starting at boot

You don't need to do anything. Docker starts at boot, and `restart: unless-stopped` in the compose file starts Mediarium with it.

## Raspberry Pi

- Use a **64-bit** system. `uname -m` must print `aarch64`. Raspberry Pi 3, 4 and 5 can run the 64-bit Raspberry Pi OS. 32-bit systems (`armv7l`) are not supported.
- Keep `/config` and your media on a USB SSD or hard disk formatted **ext4**. Do not use the SD card, and do not use exFAT or FAT, which cannot hardlink.
- A small Pi is slow at unpacking and repairing large downloads, but it works.

## Firewall

If you use `ufw` (a simple Linux firewall), run `sudo ufw allow 8264/tcp`. If you publish the torrent port, also run `sudo ufw allow 58264`. Do not open port 8264 on your router. To reach Mediarium from outside, use a VPN or a reverse proxy with HTTPS (a web server in front of Mediarium that adds HTTPS).

## Troubleshooting

See [INSTALL.md troubleshooting](./INSTALL.md#troubleshooting). The most common Linux problem is file ownership. `ls -ln /srv/data` shows the owner numbers. They must match `PUID`/`PGID`.

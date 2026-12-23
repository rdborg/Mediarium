# Cross-seeding

Cross-seeding means seeding the same files on more than one tracker. (Seeding is uploading files you already have to other people.) You download a release from tracker A. The same files are also on tracker B. You add tracker B's `.torrent` file to your client and point it at the files you already have. The client checks them, and you seed on both trackers from one copy on the disk. On private trackers this is a good way to build ratio without downloading anything again.

**Mediarium doesn't do cross-seeding itself.** It would need your logins on every tracker. It would also need an exact match by size and file layout. A wrong match makes the client download again or report a bad hash, and some trackers punish that. Each tracker also has its own rules about cross-seeding. Programs made only for this job already do it well, and they work next to Mediarium when you use a torrent client of your own (see [Download clients](downloads.md#download-clients-qbittorrent-transmission-rdt-client-decypharr)). This page shows how to set that up so the programs do not get in each other's way.

## What you need

- **A download client you run yourself.** qBittorrent is what the cross-seed programs know best. Transmission and Deluge work with some of them. Torrents in Mediarium's built-in torrent client can't be cross-seeded by another program.
- **A cross-seed program**, run next to Mediarium and the client. Two good ones:
  - [Qui](https://github.com/autobrr/qui) is a web page for qBittorrent that includes cross-seeding.
  - [cross-seed](https://www.cross-seed.org/) checks finished torrents against your indexers (the sites that list releases). It can use the same Prowlarr or Jackett you give Mediarium.
- **The same folder for all of them**, with the same path in each container. Cross-seeding only works when the client, the cross-seed program and Mediarium all see the files at the paths the client uses.

## Setting it up with Mediarium

1. In Mediarium, set up your torrent client under **Settings > Downloading > Torrents > Use your own torrent client**. Give it a category. Add a **path mapping** if the client sees its folder under a different path.
2. Keep **Remove from the client after import** switched **off**. The torrent has to stay in the client and keep seeding, so a cross-seed can be added next to it.
3. Let the library import be a **hardlink**. A hardlink is a second name for the same file on the disk, so no space is used twice. It is the default when the library and the client's folder are on the same disk (see [Why one /data folder?](INSTALL.md#why-one-data-folder-hardlinks)). The library gets its own name for the file and the client keeps seeding the original. If the import has to **copy** instead, the copy is yours to keep and the cross-seed still works, but it uses space twice.
4. In the cross-seed program, give it your client (its address and login), your trackers or your Prowlarr/Jackett address, and the folder the client downloads to. Choose to add matches to the client **paused or with a recheck**, so a bad match is caught before it seeds. In cross-seed, the options are `action: "inject"` and `linkDirs` for the links it makes. With Qui, use the cross-seed page.
5. Don't let the program rename files. The cross-seeded torrent has to point at the same files as the first one, under the same names. Mediarium's own renaming only touches the **library's copy** (the hardlink), not the client's file, so it doesn't break seeding.

## Things to keep in mind

- **Check the rules of each tracker.** Some don't allow cross-seeding. Some only allow it with a minimum seed time. Some want the torrent to be unmodified. The program can't know this, so you have to check.
- **A release that Mediarium upgrades.** When a better version replaces a movie file, the old file goes to the recycle bin, but the client's copy stays. If you seed it, that is the hardlink's other name, still there. If you remove the torrent from the client, the data goes with it, unless it is also linked from somewhere else.
- **Removing a movie from Mediarium** with "also delete the files" removes the library's name for the file. With a hardlink, the client's copy stays and keeps seeding.
- **Privacy.** The cross-seed program talks to your trackers with your account. Mediarium never sees those logins.

## Will Mediarium do it itself later?

It might, but only if enough people ask for it. The plan is a small, careful version for qBittorrent. It would be off by default, and it would show what it matches before it adds anything. If you want it, say so on [GitHub](https://github.com/rdborg/Mediarium/issues) and say which client and trackers you use. Until then, Qui or cross-seed next to Mediarium is the better way.

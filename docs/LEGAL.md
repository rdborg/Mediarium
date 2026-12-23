# Legal notice and disclaimer

> **This page is a plain notice written by the project. It is not legal advice.** See the last section.

## What Mediarium is

Mediarium is a general-purpose automation and organization tool for media files. It talks to services that **you** configure (metadata sites, search indexers, Usenet providers, torrent networks, subtitle sites, VPN providers), and it renames and files what you download into your own library folders.

## What Mediarium is not

- Mediarium does **not** host, store, index, upload, stream or provide any media content.
- Mediarium does **not** ship with any indexer, tracker or content source, and does not recommend or endorse any. You add your own accounts. Some forms offer a short list of names: a few well-known indexers, the server addresses of Usenet providers, or the community list of torrent sites. The list is only there to save you typing. Being on it is not an endorsement.
- Mediarium is **not** a service. There is no Mediarium server that handles your downloads or sees your library. The software runs on your own computer.

## Your responsibility

You alone are responsible for:

- what you search for, download, store, share or seed with it;
- complying with the copyright and other laws of the country you live in (and any other country that applies to you);
- following the terms of service of every provider you connect (your Usenet provider, indexers, VPN provider, TMDB, OpenSubtitles, Trakt, Simkl and so on).

Mediarium is meant for content you have the legal right to get. Examples are public-domain works, backups of media you own, and freely or openly licensed content. If the law in your country does not allow you to download or copy something, do not use Mediarium for it.

Torrent traffic shows your IP address to the other people sharing the same torrent (the swarm). The optional built-in VPN is a privacy tool. It is not a legal shield, and it does not replace making lawful choices.

## No affiliation, third-party names

Mediarium has no ads, no sponsored placements and no affiliate or referral links. The providers it knows (Usenet servers, indexers, VPNs) are listed because they work with it, not because anyone pays for it. Mediarium is an independent project. It is **not** affiliated with, sponsored by or endorsed by TMDB, Trakt, Simkl, OpenSubtitles, or any indexer, Usenet provider, VPN provider, or any other service or company it can connect to. Radarr, Sonarr, Prowlarr, SABnzbd, Bazarr, Plex, Jellyfin, Emby, Synology, Unraid, QNAP and all other product names, logos and trademarks mentioned in this repository belong to their respective owners and are used only to describe compatibility or comparison.

### TMDB attribution

> This product uses the TMDB API but is not endorsed or certified by TMDB.

Movie and show metadata and images come from [The Movie Database (TMDB)](https://www.themoviedb.org/). Posters, backdrops and pictures of people are fetched by your server and sent on to your browsers (see [artwork.md](./artwork.md)); only with **Load artwork through Mediarium** switched off does a browser contact TMDB's picture host itself. The in-app About page carries this notice and the TMDB logo. TMDB's own terms of use decide exactly how attribution must look; check their current terms if you redistribute or modify the app.

### Other services

Mediarium contacts these services. Each one has its own terms and API rules.

- **OpenSubtitles** for subtitles, and **Trakt** for public list import.
- **Simkl**: your own lists are read from [Simkl](https://simkl.com) only when you add a Simkl list and connect your account.
- **Plex**: **Sign in with Plex** talks to plex.tv, only when you use it.
- **Knaben**, a public torrent search engine, is asked only if you add it from the site list.
- **Torrent sites:** the list comes from the community [Prowlarr/Indexers](https://github.com/Prowlarr/Indexers) definitions, which your server downloads when you open the site list.
- **Music:** information comes from [MusicBrainz](https://musicbrainz.org) (open data, CC0), album covers from the [Cover Art Archive](https://coverartarchive.org), and the popular and new-release lists from [ListenBrainz](https://listenbrainz.org).
- **Books:** details, series and covers come from [Open Library](https://openlibrary.org), a project of the Internet Archive. Audiobook narrators and running times come from [Audnexus](https://audnex.us), which reads Audible's catalogue, after Audible's public catalogue search has found the book. With your own token, [Hardcover](https://hardcover.app) adds more series and release dates. It is only contacted when you save a token.
- **Scores and episodes:** with your own key, [OMDb](https://www.omdbapi.com) gives the IMDb, Rotten Tomatoes and Metacritic scores, and [TheTVDB](https://thetvdb.com) gives the seasons and episodes a show is missing on TMDB. Each is only contacted when you save a key, and only a title's id is sent.
- **The ebook reader** uses [epub.js](https://github.com/futurepress/epub.js) (BSD-2-Clause).
- **Optional second sources and helpers** are used only when you set them up: [SubDL](https://subdl.com) for subtitles, [MDBList](https://mdblist.com) for lists, and Real-Debrid, TorBox and Premiumize for torrents. premiumize.me is only contacted when you pick Premiumize and save its API key.
- **Lyrics** come from [LRCLIB](https://lrclib.net).
- **Google Books:** [Google Books](https://books.google.com) is asked for a missing book cover or description, after Open Library and Hardcover have been asked. It needs no key. You can save your own key.
- **Trailers:** a trailer plays in a player from [YouTube](https://www.youtube.com) (the privacy-enhanced address, youtube-nocookie.com). Your browser loads it, only when you open a trailer.
- **Soulseek:** Mediarium never connects to [Soulseek](https://www.slsknet.org) itself. It talks to your own [slskd](https://github.com/slskd/slskd) server, and slskd connects to Soulseek. This is only used when you set up slskd.
- **mediarium.app:** the project's website receives a problem report only when you press send in the report window. It receives the anonymous usage numbers only when you answered **Yes** in the window that asks (see [Anonymous usage numbers](./usage-stats.md)).
- **Episode air times** come from [TVmaze](https://www.tvmaze.com) (CC BY-SA 4.0). Only a show's ids, or its name and year, are sent. You can switch this off under **Settings > Library and files > Movie and show info**.
- **Scene and anime numbering** comes from [TheXEM](https://thexem.info), [AniList](https://anilist.co) and [Fribb's anime-lists](https://github.com/Fribb/anime-lists).
- **GitHub:** once a day Mediarium asks GitHub for the newest release and sends only its own name and version. You can switch this off under **Settings > Basics > General**.

All of them are credited on the About page in the app, in cards grouped by what they are used for. An official build may contain the maintainer's own API identifiers for these services. If you build from source, you use your own.

## License and warranty

Mediarium is free software under the [GNU Affero General Public License v3.0](../LICENSE). The software is provided **"as is", without warranty of any kind**, express or implied, and the authors and contributors are not liable for any claim, damages or other liability arising from its use. The license text has the exact terms. Back up your data: Mediarium can rename, move and (when you ask it to) delete files.

Mediarium is built on other people's open-source work. [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md) lists every library, font and tool it ships with, with their licences; the same file is in the Docker images at `/usr/share/doc/mediarium/` and in the download archives.

## What this notice cannot do

A notice like this one does not, by itself, protect the maintainer, contributors or users from legal risk. Whether a tool that automates downloading is lawful depends on the country. It also depends on facts such as how the project is described, what it links to and what it ships with. A notice does not bind courts, rights holders or hosting platforms.

This page is written by the project. It is not legal advice, and no lawyer has reviewed it. If you distribute Mediarium, run it as a service for other people, or add links or payments to a version of your own, talk to a lawyer who knows software and copyright law where you live.

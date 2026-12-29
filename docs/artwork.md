# Artwork and privacy

Posters, backdrops and the photos of actors and directors come from TMDB. By default Mediarium fetches them for you, instead of letting every browser do it. Your browsers only talk to Mediarium, and TMDB only sees your server.

## What it does

- Each picture is fetched from TMDB's picture host once per size. It is kept in the `img-cache` folder inside your config folder and sent from there.
- A page asks for the size it needs. A poster card on a phone gets a picture about 342 pixels wide, not the 2000-pixel original. A title page backdrop comes in 780 or 1280 pixels wide, depending on the screen. The sizes are 92, 154, 185, 342, 500, 780, 1280 and the original. A picture is never made bigger than it is.
- A browser that reads AVIF (a small image format) is sent AVIF. Every other browser gets JPEG, and a transparent PNG logo stays PNG. The first time an AVIF is asked for, the JPEG is sent at once and the AVIF is made in the background. The next visit gets the smaller file. At most two AVIF files are made at a time, so artwork never takes CPU away from downloads and imports.
- A poster card asks for its picture about two screens before you scroll to it. A long page does not ask for all of its posters at once.
- Browsers keep each picture for a week. After that, they ask Mediarium if it changed (`304 Not Modified`) and do not download it again.
- Only signed-in accounts can use it. Someone who is not signed in cannot use your server to fetch pictures.

WebP is not made, because Mediarium has no WebP writer. A browser that reads WebP but not AVIF gets JPEG.

## Which pictures can be asked for

- Only pictures on TMDB's picture host (`image.tmdb.org`).
- Only at one of the sizes above.
- Only by a plain file name such as `abc123.jpg`.

Mediarium never fetches an address that a browser sends it. So nobody can use the picture route to reach other machines on your network. The connection to TMDB also refuses private and local addresses, and it does not follow redirects. A picture over 15 MB or over 25 million pixels is refused.

If TMDB does not have a picture, Mediarium remembers that for ten minutes. A failed download is remembered for 15 seconds. This way a page with many missing posters does not send TMDB a flood of requests.

## The size of the cache

The cache holds up to 1 GB. When it grows past that, Mediarium deletes the pictures that were not used for the longest time, until the cache is at 90% of the limit. You can delete the `img-cache` folder at any time. Pictures are fetched again when a page needs them.

## Switching it off

**Settings > Library and files > Movie and show info > Artwork from TMDB > Load artwork through Mediarium.** It is on by default. When you switch it off, every browser loads posters and backdrops from `image.tmdb.org` itself, as in older versions. Pages that are already open change the next time they load. Only administrators can change it.

## What Mediarium contacts

For artwork, your server contacts `image.tmdb.org`. Your browser contacts only Mediarium. With the switch off, the browser contacts `image.tmdb.org` too, and TMDB then sees your browser's address.

Book and music covers were already fetched by the server. They have their own caches (`book-covers`, `music-covers`). Trailers are the one thing a browser still loads from outside, from YouTube. That only happens if you leave **Play the trailer behind movie and show pages** on. The full list of services Mediarium talks to is in [LEGAL.md](./LEGAL.md).

## For scripts

`GET /api/img/{kind}/{size}/{file}` serves one picture (any signed-in account). `kind` is `tmdb`, `size` is one of `w92`, `w154`, `w185`, `w342`, `w500`, `w780`, `w1280` or `original`, and `file` is the plain file name, such as `abc123.jpg`. Add `?f=jpg` to always get JPEG. Anything else is answered with `404`. The setting is `ui.artwork_proxy` (`artworkProxy` in `GET`/`PUT /api/settings`). It is on unless set to `0`.

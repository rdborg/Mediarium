# Languages

Mediarium's screens come in **English, Spanish (Español), German (Deutsch), French (Français), Italian (Italiano), Dutch (Nederlands), Polish (Polski), Brazilian Portuguese (Português do Brasil), European Portuguese (Português de Portugal), Russian (Русский), Ukrainian (Українська) and Simplified Chinese (简体中文)**.

## Choosing a language

- **Settings > Basics > General > App language** changes the language for the browser you are using. So does **App language** in the profile menu. The page reloads in the new language. It only changes the language of the app itself, not the audio or subtitle language.
- The sign-in page and the first step of setup have the same list, so you can switch before you sign in.
- Until you pick one, Mediarium follows your browser's language if it has a translation, and uses English if not. A browser set to Portuguese from Portugal gets European Portuguese. Any other Portuguese gets Brazilian Portuguese. Any Chinese setting gets Simplified Chinese until a Traditional Chinese translation exists.

The choice is saved per browser, so a phone and a laptop can use different languages. Dates and numbers follow the language too.

## Titles and descriptions in your language

The language for movie and show information is a separate choice from the screen language. You can read Mediarium in English and still want film titles in Portuguese.

- Pick it under **Settings > Library and files > Movie and show info > Language for movie and show info**, or in the **Connect your services** step of setup. There are about thirty languages. If you have set a screen language, a button offers the matching one.
- Release dates on a movie page and in the calendar are the dates for one country. In the same card, pick your country under **Country for release dates** (India, for example, while you read in English). **Same as the info language** takes the country from the language above, so English means the US.
- It changes the titles, descriptions, genres and posters on **Discover, search results and title pages**. Where TMDB has no translation, you see the English text.
- The same language is used for the **title, poster and description of a movie or show already in your library**. That covers the Library, the Dashboard, Activity (a download and the waiting list), the calendar, reports, requests, statistics, and the title and poster in a notification. The description is the one on the title's own page.
  - Mediarium reads these from what it has already saved. A background job asks TMDB for them, a few dozen at a time. It runs right after a title is added or refreshed, and again for the rest of the library.
  - Until Mediarium saves a title's translation, you see the English one.
  - On a show's page, the description is the one TMDB returns for that page, already in this language. It comes in the same request as the tagline.
  - Where TMDB has no translation, poster or description in that language, Mediarium keeps the English one.
  - If you change the info language, the job starts again for the new language. The English title stays saved.
  - An episode's own name and description stay as Mediarium saved them.
- **New movie and show folders and file names can use the title in this language.** This is off until you switch on **Name new movie and show folders in this language**, in the same card. With it on, the folder shown on a title's page, and the folder and file a download is saved as, use the title you see there (or the English title when TMDB has no translation).
  - Plex and Jellyfin match by folder name, so check your library after you switch it on.
  - A title that already has files keeps the folder those files are in, so changing the language never moves anything.
  - The title that is searched for on your indexers, and the matching of downloads, stay in English.
  - With **Keep the original file names** on, a file keeps the name it came with.

## What stays in English

- Log lines. Also the server messages that Mediarium has no translation for: a message made of several pieces, or a detail that another program sent, such as the error text of a provider. Emails and push messages are in English too. The title and poster of a film or show in them follow the info language.
- Names of other apps and services (Plex, Jellyfin, TMDB, OpenSubtitles...), release names, and quality names such as 1080p. New movie and show folders and file names stay in English unless you switch on the option described above.
- Button and menu names of other apps' own websites in setup steps (for example where to find a key on TMDB), so they match what you see there.
- Music and book details. They come from MusicBrainz and Open Library as those services give them. (Movie and show details can be read in your language, as described above.)

## Helping with a translation

The text lives in `web/src/locales/`, one file per language: `es.json`, `de.json`, `fr.json`, `it.json`, `nl.json`, `pl.json`, `pt.json` (Brazil), `pt-PT.json` (Portugal), `ru.json`, `uk.json` and `zh-CN.json` (Simplified Chinese; Chinese has no plural forms, so only one phrase is translated). Each line pairs the English phrase with its translation:

```json
"Add to library": "Añadir a la biblioteca",
"{n} movies": "{n} películas"
```

- Keep the words in braces (`{n}`, `{title}`) exactly as they are. Mediarium fills them in when it shows the text. `node tools/i18n-check.mjs` warns you when a translation has different braces than the English.
- Polish, Russian and Ukrainian have three forms for a count: 1 (`"{n} movie"`), 2 to 4, and 5 or more. The first and the last are the two phrases the code gives (`"{n} movie"`, `"{n} movies"`). The form for 2 to 4 is an extra line with `|few` after the plural phrase, for example `"{n} movies|few": "{n} фильма"`.
- The sentences the server sends (`"That quality is not allowed."`) are in the same files. Where the server puts in a name or a number, the phrase has `{0}`, `{1}` and so on. Keep every number. You may move it to where your language wants it. `go run ./tools/msgextract` rewrites the list of these sentences (`web/src/serverText.json`) from the code.
- A key like `"noun|Search"` is the same English word used in a different place (here the page title, not the button), so it can be translated differently.
- A missing phrase shows in English, so nothing goes blank.
- `npm run i18n` (in `web/`) lists the phrases a language does not have yet. `node tools/i18n-check.mjs --strict` fails when any are missing.

In the code, text goes through `t('...')`, `tx('...')` (a sentence with a link or a bold word inside), `plural(n, '{n} file', '{n} files')` or `tc('context', '...')`. Always write the English out in full, never build it from pieces.

Corrections and new languages are welcome: open an issue or a pull request on GitHub.

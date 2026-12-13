-- Optional folder name of a music artist under the music folder. Empty = the
-- folder is named after the artist, as before. Lets two artists of the same
-- name (or a folder named by hand) have their own folders.
ALTER TABLE artists ADD COLUMN folder_name TEXT NOT NULL DEFAULT '';

-- Optional per-profile setting: among releases that are equal in every other
-- way, take the smallest file. 0 = off, nothing changes.
ALTER TABLE quality_profiles ADD COLUMN prefer_smallest INTEGER NOT NULL DEFAULT 0;

-- Optional per-profile setting: inside one quality (or one quality group) the
-- custom-format score is compared before the built-in quality order. 0 = off,
-- the order stays as before.
ALTER TABLE quality_profiles ADD COLUMN score_before_sub INTEGER NOT NULL DEFAULT 0;

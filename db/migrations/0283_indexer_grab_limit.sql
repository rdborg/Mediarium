-- Daily grab limits. Some indexers allow unlimited searches but only a number
-- of downloads (grabs) a day.
--   grabs_per_day  the most releases Mediarium grabs from the indexer on its
--                  own in a UTC day; 0 = no limit
-- The grabs of the day are already counted in indexer_stats.grabs.
--   manual_only    1 = the indexer is only asked by searches a person starts;
--                  automatic searches, the check for new releases and IRC
--                  announces leave it alone
ALTER TABLE indexers ADD COLUMN grabs_per_day INTEGER NOT NULL DEFAULT 0;
ALTER TABLE indexers ADD COLUMN manual_only INTEGER NOT NULL DEFAULT 0;

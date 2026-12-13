-- Rolling window: keep this many episodes after the last one watched
-- monitored and wanted, and stop monitoring the rest of the ones that have no
-- file yet. 0 = off (the default).
ALTER TABLE series ADD COLUMN rolling_window INTEGER NOT NULL DEFAULT 0;

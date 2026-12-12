-- The Activity page shows the newest lines that are not a title's own history
-- (item_only = 0). Most rows in the table are the per-title kind, so reading
-- the table newest first for the lines that count went through them all, and a
-- text search on the page read every row. This index holds only the lines the
-- page shows, newest first.
CREATE INDEX IF NOT EXISTS idx_activity_feed ON activity (created_at) WHERE item_only = 0;

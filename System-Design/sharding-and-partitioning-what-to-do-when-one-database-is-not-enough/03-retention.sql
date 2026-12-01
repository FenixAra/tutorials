\timing on
-- Option A: delete a month of rows. Rolled back so we can try option B.
SELECT pg_current_wal_lsn() AS before \gset
BEGIN;
DELETE FROM events WHERE created_at < '2026-10-01';
ROLLBACK;
SELECT pg_size_pretty(pg_current_wal_lsn() - :'before') AS wal_for_delete;

-- Option B: detach the partition and drop it. CONCURRENTLY needs no
-- default partition, so get rid of that first (it is empty now).
DROP TABLE events_default;
SELECT pg_current_wal_lsn() AS before \gset
ALTER TABLE events DETACH PARTITION events_2026_09 CONCURRENTLY;
DROP TABLE events_2026_09;
SELECT pg_size_pretty(pg_current_wal_lsn() - :'before') AS wal_for_drop;

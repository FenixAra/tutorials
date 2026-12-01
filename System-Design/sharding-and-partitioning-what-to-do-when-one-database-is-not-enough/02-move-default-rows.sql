-- December rows landed in the default partition because there was no
-- December partition yet. Move them into a proper one.
BEGIN;
ALTER TABLE events DETACH PARTITION events_default;
CREATE TABLE events_2026_12 PARTITION OF events FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
INSERT INTO events (id, customer_id, kind, created_at, payload)
    OVERRIDING SYSTEM VALUE   -- keep the original ids
    SELECT id, customer_id, kind, created_at, payload FROM events_default
    WHERE created_at >= '2026-12-01' AND created_at < '2027-01-01';
DELETE FROM events_default WHERE created_at >= '2026-12-01' AND created_at < '2027-01-01';
ALTER TABLE events ATTACH PARTITION events_default DEFAULT;
COMMIT;

SELECT tableoid::regclass AS partition, count(*) FROM events GROUP BY 1 ORDER BY 1;

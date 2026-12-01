\timing on
CREATE TABLE clicks_few  (LIKE clicks INCLUDING DEFAULTS);
CREATE TABLE clicks_many (LIKE clicks INCLUDING DEFAULTS);
ALTER TABLE clicks_few  ADD PRIMARY KEY (id);
ALTER TABLE clicks_many ADD PRIMARY KEY (id);
CREATE INDEX ON clicks_few  (link_id, clicked_at);
CREATE INDEX ON clicks_many (link_id, clicked_at);
CREATE INDEX ON clicks_many (clicked_at);
CREATE INDEX ON clicks_many (country);
CREATE INDEX ON clicks_many (country, clicked_at);
CREATE INDEX ON clicks_many (link_id, country);
CREATE INDEX ON clicks_many (clicked_at, link_id);

INSERT INTO clicks_few  (id, link_id, clicked_at, country)
SELECT g, (random() * 199999)::int + 1, now() - random() * interval '90 days', 'IN'
FROM generate_series(1, 500000) g;
INSERT INTO clicks_many (id, link_id, clicked_at, country)
SELECT g, (random() * 199999)::int + 1, now() - random() * interval '90 days', 'IN'
FROM generate_series(1, 500000) g;

SELECT relname,
       pg_size_pretty(pg_relation_size(relid))       AS table_size,
       pg_size_pretty(pg_indexes_size(relid))        AS index_size
FROM pg_stat_user_tables WHERE relname LIKE 'clicks_%' ORDER BY relname;

-- which indexes nobody uses
SELECT relname, indexrelname, idx_scan,
       pg_size_pretty(pg_relation_size(indexrelid)) AS size
FROM pg_stat_user_indexes
WHERE idx_scan = 0 AND schemaname = 'public'
ORDER BY pg_relation_size(indexrelid) DESC;

DROP TABLE clicks_few, clicks_many;

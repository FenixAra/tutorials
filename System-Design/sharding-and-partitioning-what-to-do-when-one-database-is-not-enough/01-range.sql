-- Range partitioning by month. Postgres 18.
DROP TABLE IF EXISTS events;

CREATE TABLE events (
    id          bigint GENERATED ALWAYS AS IDENTITY,
    customer_id bigint      NOT NULL,
    kind        text        NOT NULL,
    created_at  timestamptz NOT NULL,
    payload     jsonb       NOT NULL DEFAULT '{}',
    PRIMARY KEY (id, created_at)          -- must include the partition key
) PARTITION BY RANGE (created_at);

CREATE TABLE events_2026_09 PARTITION OF events FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE events_2026_10 PARTITION OF events FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
CREATE TABLE events_2026_11 PARTITION OF events FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE events_default PARTITION OF events DEFAULT;

-- Indexes on the parent are created on every partition.
CREATE INDEX ON events (customer_id, created_at);

-- 1.8 million rows over three months.
INSERT INTO events (customer_id, kind, created_at)
SELECT (random() * 9999)::int + 1,
       (ARRAY['view','click','order'])[1 + (g % 3)],
       timestamptz '2026-09-01' + (g * interval '1 second' * 4.4)
FROM generate_series(1, 1800000) g;

ANALYZE events;

SELECT tableoid::regclass AS partition, count(*) FROM events GROUP BY 1 ORDER BY 1;

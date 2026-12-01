-- shorty-style tables for the index design post
DROP TABLE IF EXISTS clicks;
DROP TABLE IF EXISTS links;

CREATE TABLE links (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code       text        NOT NULL,
    url        text        NOT NULL,
    owner_id   bigint      NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE clicks (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    link_id    bigint      NOT NULL REFERENCES links(id),
    clicked_at timestamptz NOT NULL,
    country    text        NOT NULL
);

-- 200k links from 5k owners, about 1 in 10 soft deleted
INSERT INTO links (code, url, owner_id, created_at, deleted_at)
SELECT
    substr(md5(g::text), 1, 10),
    'https://example.com/page/' || g,
    (random() * 4999)::int + 1,
    now() - (random() * interval '365 days'),
    CASE WHEN random() < 0.1 THEN now() - (random() * interval '30 days') END
FROM generate_series(1, 200000) AS g;

-- 2M clicks over the last 90 days
INSERT INTO clicks (link_id, clicked_at, country)
SELECT
    (random() * 199999)::int + 1,
    now() - (random() * interval '90 days'),
    (ARRAY['IN','US','GB','DE','SG'])[(random() * 4)::int + 1]
FROM generate_series(1, 2000000);

VACUUM ANALYZE links;
VACUUM ANALYZE clicks;

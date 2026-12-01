-- shorty's links table, plus a jsonb column for the "document" part.
DROP TABLE IF EXISTS clicks, links;

CREATE TABLE links (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code       TEXT        NOT NULL UNIQUE,
    url        TEXT        NOT NULL,
    owner_id   BIGINT      NOT NULL,
    settings   JSONB       NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX links_owner ON links (owner_id, created_at DESC);
CREATE INDEX links_settings ON links USING gin (settings jsonb_path_ops);

CREATE TABLE clicks (
    link_id BIGINT      NOT NULL REFERENCES links (id),
    at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    country TEXT        NOT NULL
);
CREATE INDEX clicks_link_at ON clicks (link_id, at);

INSERT INTO links (code, url, owner_id, settings) VALUES
    ('go-docs', 'https://go.dev/doc/', 1, '{"utm": {"source": "blog"}, "expires": "2027-01-01"}'),
    ('pg18', 'https://www.postgresql.org/docs/18/', 1, '{"password": true}'),
    ('abc123', 'https://example.com/a/very/long/path', 2, '{}');

INSERT INTO clicks (link_id, country)
SELECT 1 + (g % 3), (ARRAY['IN', 'US', 'DE'])[1 + (g / 4) % 3]
FROM generate_series(1, 30) g;

-- Pattern 1: get one link by code (the redirect).
SELECT url FROM links WHERE code = 'go-docs';

-- Pattern 2: list my links, newest first.
SELECT code, url FROM links WHERE owner_id = 1 ORDER BY created_at DESC LIMIT 20;

-- Pattern 3: an ad hoc report nobody planned for.
SELECT l.code, c.country, count(*)
FROM clicks c JOIN links l ON l.id = c.link_id
GROUP BY 1, 2 ORDER BY 1, 3 DESC;

-- Pattern 4: query inside the document part.
SELECT code FROM links WHERE settings @> '{"utm": {"source": "blog"}}';

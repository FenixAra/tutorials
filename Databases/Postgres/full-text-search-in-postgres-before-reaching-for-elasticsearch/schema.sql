DROP TABLE IF EXISTS t;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE posts (
  id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  slug   text NOT NULL UNIQUE,
  title  text NOT NULL,
  body   text NOT NULL,
  search tsvector GENERATED ALWAYS AS (
    setweight(to_tsvector('english', title), 'A') ||
    setweight(to_tsvector('english', body), 'B')
  ) STORED
);

CREATE INDEX posts_search_idx ON posts USING gin (search);

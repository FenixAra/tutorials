CREATE TABLE IF NOT EXISTS users (
    id             bigint PRIMARY KEY,
    name           text   NOT NULL,
    follower_count int    NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS follows (
    follower_id bigint NOT NULL REFERENCES users (id),
    followee_id bigint NOT NULL REFERENCES users (id),
    PRIMARY KEY (follower_id, followee_id)
);
-- "who follows X" is the fan-out query, so it needs its own index.
CREATE INDEX IF NOT EXISTS follows_followee ON follows (followee_id, follower_id);

CREATE TABLE IF NOT EXISTS posts (
    id         bigserial   PRIMARY KEY,
    author_id  bigint      NOT NULL REFERENCES users (id),
    body       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
-- "latest posts by these authors" is the fan-out on read query.
CREATE INDEX IF NOT EXISTS posts_author_id ON posts (author_id, id DESC);

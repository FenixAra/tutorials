-- The same small blog in Postgres, for comparison with the Mongo version.
DROP TABLE IF EXISTS comments, post_tags, posts, authors;

CREATE TABLE authors (
    id    bigint PRIMARY KEY,
    name  text NOT NULL,
    email text NOT NULL UNIQUE
);

CREATE TABLE posts (
    id           bigint PRIMARY KEY,
    author_id    bigint NOT NULL REFERENCES authors (id),
    title        text   NOT NULL,
    published_at timestamptz NOT NULL
);
CREATE INDEX ON posts (author_id, published_at DESC);

CREATE TABLE post_tags (
    post_id bigint NOT NULL REFERENCES posts (id),
    tag     text   NOT NULL,
    PRIMARY KEY (post_id, tag)
);
CREATE INDEX ON post_tags (tag);

CREATE TABLE comments (
    id      bigserial PRIMARY KEY,
    post_id bigint NOT NULL REFERENCES posts (id),
    name    text   NOT NULL,
    body    text   NOT NULL
);

INSERT INTO authors VALUES
    (1, 'Aravindhan', 'ara@example.com'),
    (2, 'Guest Writer', 'guest@example.com');

INSERT INTO posts VALUES
    (10, 1, 'MongoDB setup in AWS instance', '2019-09-13'),
    (11, 1, 'Golang: Connecting to postgres using ssl', '2021-02-10'),
    (12, 2, 'Indexes in MongoDB', '2026-12-01');

INSERT INTO post_tags VALUES
    (10, 'mongodb'), (10, 'aws'), (11, 'golang'), (11, 'postgres'), (12, 'mongodb');

INSERT INTO comments (post_id, name, body) VALUES
    (10, 'ravi', 'Which port did you use?'),
    (10, 'meena', 'Worked on Ubuntu too'),
    (12, 'ravi', 'Nice one');

-- One page of "posts tagged mongodb, newest first, with author and comment count".
SELECT p.title, a.name AS author, count(c.id) AS comments
FROM posts p
JOIN post_tags t ON t.post_id = p.id AND t.tag = 'mongodb'
JOIN authors a ON a.id = p.author_id
LEFT JOIN comments c ON c.post_id = p.id
GROUP BY p.id, a.name
ORDER BY p.published_at DESC;

-- Posts per tag.
SELECT tag, count(*) FROM post_tags GROUP BY tag ORDER BY count(*) DESC, tag;

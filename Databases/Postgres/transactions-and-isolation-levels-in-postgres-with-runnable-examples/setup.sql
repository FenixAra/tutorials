DROP TABLE IF EXISTS link_stats, links_t;
CREATE TABLE link_stats (
    code   text PRIMARY KEY,
    clicks int  NOT NULL
);
INSERT INTO link_stats VALUES ('abc123', 10);

-- free plan: at most 3 active links per owner
CREATE TABLE links_t (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id bigint NOT NULL,
    code     text   NOT NULL UNIQUE
);
INSERT INTO links_t (owner_id, code) VALUES (7, 'a1'), (7, 'a2');

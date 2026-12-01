-- Local dev seed data. Safe to run many times.
INSERT INTO links (code, url) VALUES
    ('golang', 'https://go.dev/doc/'),
    ('pgx',    'https://github.com/jackc/pgx'),
    ('sqlc',   'https://docs.sqlc.dev/'),
    ('blog',   'https://fenixara.com/')
ON CONFLICT (code) DO NOTHING;

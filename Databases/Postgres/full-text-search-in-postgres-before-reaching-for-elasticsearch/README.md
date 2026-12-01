# Full-text search in Postgres before reaching for Elasticsearch

Code for the fenixara.com tutorial: https://fenixara.com/full-text-search-in-postgres-before-reaching-for-elasticsearch/

Checked 2026-11-19 on postgres:18 (18.7), pgx v5.13.0, Go 1.27.3.
  docker run -d --name fts-pg -e POSTGRES_PASSWORD=secret postgres:18
  python3 make_posts_sql.py ../.. > posts.sql
  docker exec -i fts-pg psql -U postgres < schema.sql ; ... < posts.sql
  then search_words + trigram index (see content.md), searchdemo built for linux and docker cp'd in.
Results: 10,108 rows / 100 MB table, 10 MB GIN; 'supertrend' GIN 0.38 ms, seq scan on stored column 20.9 ms,
seq scan computing to_tsvector on the fly 6.0 s. Virtual generated column (PG18 default) can't be indexed.

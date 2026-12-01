-- top queries by total time spent
SELECT queryid,
       calls,
       round(total_exec_time::numeric, 0)  AS total_ms,
       round(mean_exec_time::numeric, 2)   AS mean_ms,
       round((100 * total_exec_time / sum(total_exec_time) OVER ())::numeric, 1) AS pct,
       rows,
       left(regexp_replace(query, '\s+', ' ', 'g'), 60) AS query
FROM pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_database WHERE datname = current_database())
ORDER BY total_exec_time DESC
LIMIT 6;

-- same queries, by blocks read: who is reading the most data
SELECT left(regexp_replace(query, '\s+', ' ', 'g'), 50) AS query,
       calls,
       shared_blks_hit + shared_blks_read                         AS blocks,
       (shared_blks_hit + shared_blks_read) / calls               AS blocks_per_call,
       round(100.0 * shared_blks_hit / nullif(shared_blks_hit + shared_blks_read, 0), 1) AS hit_pct
FROM pg_stat_statements
WHERE dbid = (SELECT oid FROM pg_database WHERE datname = current_database())
ORDER BY blocks DESC
LIMIT 4;

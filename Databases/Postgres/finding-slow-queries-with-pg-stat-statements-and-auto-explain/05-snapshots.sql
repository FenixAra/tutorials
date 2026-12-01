CREATE TABLE IF NOT EXISTS pgss_snapshot AS
SELECT now() AS taken_at, queryid, dbid, userid, calls, total_exec_time, rows, query
FROM pg_stat_statements WITH NO DATA;

INSERT INTO pgss_snapshot
SELECT now(), queryid, dbid, userid, calls, total_exec_time, rows, query
FROM pg_stat_statements;

-- what changed between the last two snapshots
WITH s AS (
    SELECT DISTINCT taken_at FROM pgss_snapshot ORDER BY taken_at DESC LIMIT 2
), cur AS (
    SELECT * FROM pgss_snapshot WHERE taken_at = (SELECT max(taken_at) FROM s)
), prev AS (
    SELECT * FROM pgss_snapshot WHERE taken_at = (SELECT min(taken_at) FROM s)
)
SELECT cur.calls - coalesce(prev.calls, 0)                       AS calls,
       round((cur.total_exec_time - coalesce(prev.total_exec_time, 0))::numeric, 0) AS ms,
       left(regexp_replace(cur.query, '\s+', ' ', 'g'), 50)     AS query
FROM cur
LEFT JOIN prev USING (queryid, dbid, userid)
WHERE cur.calls - coalesce(prev.calls, 0) > 0
ORDER BY ms DESC
LIMIT 5;

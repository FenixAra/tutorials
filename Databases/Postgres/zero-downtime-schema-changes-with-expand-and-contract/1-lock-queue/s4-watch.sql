\set QUIET on
SELECT pg_sleep(2) \g /dev/null
SELECT pid, wait_event_type, wait_event, pg_blocking_pids(pid) AS blocked_by, left(query, 40) AS query
FROM pg_stat_activity
WHERE datname = 'shorty4' AND state <> 'idle' AND pid <> pg_backend_pid()
ORDER BY pid;

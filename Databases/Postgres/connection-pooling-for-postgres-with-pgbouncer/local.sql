BEGIN;
SET LOCAL statement_timeout = '50ms';
SELECT pg_sleep(0.2);
ROLLBACK;
SHOW statement_timeout;

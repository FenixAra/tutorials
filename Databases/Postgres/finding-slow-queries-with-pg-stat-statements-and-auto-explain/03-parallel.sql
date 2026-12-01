SELECT left(regexp_replace(query, '\s+', ' ', 'g'), 40) AS query, calls,
       parallel_workers_to_launch AS to_launch,
       parallel_workers_launched  AS launched
FROM pg_stat_statements
WHERE parallel_workers_to_launch > 0;
SHOW max_parallel_workers;

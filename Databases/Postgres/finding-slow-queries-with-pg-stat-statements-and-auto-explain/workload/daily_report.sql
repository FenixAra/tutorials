SELECT date_trunc('day', clicked_at) AS day, count(*)
FROM clicks WHERE clicked_at > now() - interval '7 days'
GROUP BY 1 ORDER BY 1;

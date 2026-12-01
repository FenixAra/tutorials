-- Run daily. Published rows are only kept for debugging and replays.
DELETE FROM outbox WHERE published_at < now() - interval '7 days';

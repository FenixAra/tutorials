CREATE TABLE IF NOT EXISTS orders (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id bigint NOT NULL,
    total_paise bigint NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS outbox (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),  -- Postgres 18+, time ordered
    aggregate_id text NOT NULL,                      -- e.g. the order id
    event_type   text NOT NULL,
    payload      jsonb NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

-- The relay only ever looks at unpublished rows. Keep that index tiny.
CREATE INDEX IF NOT EXISTS outbox_unpublished ON outbox (id) WHERE published_at IS NULL;

-- Consumer side: one row per message already handled.
CREATE TABLE IF NOT EXISTS processed_messages (
    message_id   uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS loyalty_points (
    customer_id bigint PRIMARY KEY,
    points      bigint NOT NULL DEFAULT 0
);

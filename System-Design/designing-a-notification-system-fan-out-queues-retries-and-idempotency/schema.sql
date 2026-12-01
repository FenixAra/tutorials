-- Which channels each user has and wants.
CREATE TABLE IF NOT EXISTS user_channels (
    user_id  bigint  NOT NULL,
    channel  text    NOT NULL CHECK (channel IN ('email', 'push', 'sms')),
    address  text    NOT NULL,          -- email address, device token, phone number
    enabled  boolean NOT NULL DEFAULT true,
    PRIMARY KEY (user_id, channel)
);

-- One row per message to one user on one channel. This table is the queue.
CREATE TABLE IF NOT EXISTS notifications (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    dedupe_key      text NOT NULL UNIQUE,     -- event id + user + channel
    user_id         bigint NOT NULL,
    channel         text NOT NULL,
    address         text NOT NULL,
    template        text NOT NULL,
    payload         jsonb NOT NULL,
    status          text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'sent', 'dead')),
    attempts        int NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error      text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    sent_at         timestamptz
);

-- Workers only look for due, pending rows of their channel.
CREATE INDEX IF NOT EXISTS notifications_due
    ON notifications (channel, next_attempt_at) WHERE status = 'pending';

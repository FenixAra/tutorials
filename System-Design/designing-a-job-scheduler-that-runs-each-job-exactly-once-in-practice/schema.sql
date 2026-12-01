-- One row per recurring job. next_run_at is the next slot that has not been
-- turned into a run yet.
CREATE TABLE IF NOT EXISTS schedules (
    name        text PRIMARY KEY,
    every       interval    NOT NULL,
    next_run_at timestamptz NOT NULL,
    catch_up    text        NOT NULL DEFAULT 'latest'
                CHECK (catch_up IN ('all', 'latest'))
);

-- One row per (job, slot). The unique key is what makes "once" true:
-- however many schedulers see the same slot, only one insert wins.
CREATE TABLE IF NOT EXISTS job_runs (
    id            bigserial PRIMARY KEY,
    name          text        NOT NULL REFERENCES schedules (name),
    scheduled_for timestamptz NOT NULL,
    status        text        NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'running', 'done', 'failed')),
    attempts      int         NOT NULL DEFAULT 0,
    locked_by     text,
    locked_until  timestamptz,
    finished_at   timestamptz,
    UNIQUE (name, scheduled_for)
);

CREATE INDEX IF NOT EXISTS job_runs_claimable
    ON job_runs (scheduled_for)
    WHERE status IN ('pending', 'running');

-- The side effect of the demo job. The run key makes the handler idempotent.
CREATE TABLE IF NOT EXISTS daily_reports (
    run_key    text PRIMARY KEY,
    created_by text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

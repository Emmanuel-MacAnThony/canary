ALTER TABLE url_schedule
    ADD COLUMN threshold_value INTEGER NOT NULL DEFAULT 3;

CREATE TABLE ping_results (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    url_id          UUID        NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    reachable       BOOLEAN     NOT NULL,
    status_code     INTEGER     NOT NULL,
    response_time_ms INTEGER    NOT NULL,
    timed_out       BOOLEAN     NOT NULL,
    checked_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ping_results_url_id_checked_at ON ping_results (url_id, checked_at DESC);

CREATE TABLE alerts (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    url_id              UUID        NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    old_status          TEXT        NOT NULL,
    new_status          TEXT        NOT NULL,
    sent_at             TIMESTAMPTZ,
    attempts            INTEGER     NOT NULL DEFAULT 0,
    last_attempted_at   TIMESTAMPTZ,
    error               TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_alerts_unsent ON alerts (created_at) WHERE sent_at IS NULL;

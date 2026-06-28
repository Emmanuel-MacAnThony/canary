ALTER TABLE urls
    ADD COLUMN response_time_threshold_ms INTEGER NOT NULL DEFAULT 1000,
    ADD COLUMN ping_timeout_ms            INTEGER NOT NULL DEFAULT 10000;

CREATE TABLE url_schedule (
    id                       UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    url_id                   UUID        NOT NULL REFERENCES urls(id) ON DELETE CASCADE,
    next_ping_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    in_flight                BOOLEAN     NOT NULL DEFAULT false,
    in_flight_since          TIMESTAMPTZ,
    last_pinged_at           TIMESTAMPTZ,
    consecutive_failures     INTEGER     NOT NULL DEFAULT 0,
    interval                 INTEGER     NOT NULL,
    response_time_threshold_ms INTEGER   NOT NULL,
    ping_timeout_ms          INTEGER     NOT NULL,
    CONSTRAINT url_schedule_url_id_unique UNIQUE (url_id)
);

CREATE INDEX idx_url_schedule_next_ping_at ON url_schedule (next_ping_at);
CREATE INDEX idx_url_schedule_in_flight_since ON url_schedule (in_flight_since)
    WHERE in_flight = true;

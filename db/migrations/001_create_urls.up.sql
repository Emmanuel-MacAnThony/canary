CREATE TABLE urls (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    address          TEXT NOT NULL UNIQUE,
    interval         INTEGER NOT NULL DEFAULT 30,
    threshold_value  INTEGER NOT NULL DEFAULT 3,
    current_status   TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

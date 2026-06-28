DROP TABLE IF EXISTS url_schedule;

ALTER TABLE urls
    DROP COLUMN IF EXISTS response_time_threshold_ms,
    DROP COLUMN IF EXISTS ping_timeout_ms;

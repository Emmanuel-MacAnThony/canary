DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS ping_results;

ALTER TABLE url_schedule
    DROP COLUMN IF EXISTS threshold_value;

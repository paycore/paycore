-- Reverses 0002. Any ONE_TIME plans must be removed first, or the restored
-- constraint will reject them.

BEGIN;

ALTER TABLE plans DROP CONSTRAINT plans_one_time_has_no_trial;

ALTER TABLE plans DROP CONSTRAINT plans_interval_valid;

ALTER TABLE plans ADD CONSTRAINT plans_interval_valid
    CHECK (billing_interval IN ('DAY', 'WEEK', 'MONTH', 'YEAR'));

COMMIT;

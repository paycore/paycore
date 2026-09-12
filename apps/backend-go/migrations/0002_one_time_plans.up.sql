-- Allow a plan to be a package bought once rather than a subscription.
--
-- ONE_TIME plans have no period arithmetic: activating one grants the
-- entitlement outright, leaving current_period_end and next_billing_at null so
-- no renewal job will ever pick it up.

BEGIN;

ALTER TABLE plans DROP CONSTRAINT plans_interval_valid;

ALTER TABLE plans ADD CONSTRAINT plans_interval_valid
    CHECK (billing_interval IN ('ONE_TIME', 'DAY', 'WEEK', 'MONTH', 'YEAR'));

-- A one-time plan cannot have a trial: there is no renewal for a trial to
-- convert into.
ALTER TABLE plans ADD CONSTRAINT plans_one_time_has_no_trial
    CHECK (billing_interval <> 'ONE_TIME' OR trial_days = 0);

COMMIT;

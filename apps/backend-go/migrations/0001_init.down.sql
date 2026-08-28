-- Reverses 0001_init.
--
-- Down migrations exist for development and for aborting a bad deploy before
-- it takes traffic. Never run this against a production database holding
-- settled payments: financial records are not recreatable.

BEGIN;

DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS idempotency_keys;
DROP TABLE IF EXISTS provider_events;
DROP TABLE IF EXISTS payment_attempts;
DROP TABLE IF EXISTS payments;
DROP TABLE IF EXISTS subscription_events;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS plans;
DROP TABLE IF EXISTS customers;

COMMIT;

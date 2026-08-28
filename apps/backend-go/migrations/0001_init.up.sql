-- Initial schema for the payment and subscription platform.
--
-- Conventions used throughout:
--   * Money is (amount_minor BIGINT, currency CHAR(3)). Never a float, and the
--     currency always travels with the amount (DOCUMENTATION section 24).
--   * Timestamps are TIMESTAMPTZ and written in UTC.
--   * Business invariants are enforced by constraints, not by application
--     code alone (DOCUMENTATION section 28).
--   * Financial rows are append-only or update-in-place; nothing deletes them.

BEGIN;

-- ---------------------------------------------------------------------------
-- Customers
-- ---------------------------------------------------------------------------
CREATE TABLE customers (
    id               TEXT PRIMARY KEY,
    -- References the identity platform. This service is not the identity
    -- service (DOCUMENTATION section 5.1).
    external_user_id TEXT        NOT NULL,
    email            TEXT,
    phone            TEXT,
    country          CHAR(2),
    currency         CHAR(3),
    status           TEXT        NOT NULL,
    metadata         JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT customers_status_valid CHECK (status IN ('ACTIVE', 'INACTIVE', 'BLOCKED')),
    -- A customer must be reachable somehow: providers collect against a phone
    -- number and receipts go to an address.
    CONSTRAINT customers_contactable CHECK (email IS NOT NULL OR phone IS NOT NULL),
    -- One billing customer per identity subject.
    CONSTRAINT customers_external_user_id_unique UNIQUE (external_user_id)
);

CREATE INDEX customers_email_idx ON customers (lower(email)) WHERE email IS NOT NULL;
CREATE INDEX customers_phone_idx ON customers (phone) WHERE phone IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Plans
-- ---------------------------------------------------------------------------
CREATE TABLE plans (
    id                     TEXT PRIMARY KEY,
    name                   TEXT        NOT NULL,
    description            TEXT,
    amount_minor           BIGINT      NOT NULL,
    currency               CHAR(3)     NOT NULL,
    billing_interval       TEXT        NOT NULL,
    billing_interval_count INTEGER     NOT NULL DEFAULT 1,
    trial_days             INTEGER     NOT NULL DEFAULT 0,
    active                 BOOLEAN     NOT NULL DEFAULT FALSE,
    metadata               JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT plans_amount_non_negative CHECK (amount_minor >= 0),
    CONSTRAINT plans_interval_valid CHECK (billing_interval IN ('DAY', 'WEEK', 'MONTH', 'YEAR')),
    CONSTRAINT plans_interval_count_positive CHECK (billing_interval_count > 0),
    CONSTRAINT plans_trial_days_non_negative CHECK (trial_days >= 0)
);

CREATE INDEX plans_active_idx ON plans (active) WHERE active;

-- ---------------------------------------------------------------------------
-- Subscriptions
-- ---------------------------------------------------------------------------
CREATE TABLE subscriptions (
    id                   TEXT PRIMARY KEY,
    customer_id          TEXT        NOT NULL REFERENCES customers (id),
    plan_id              TEXT        NOT NULL REFERENCES plans (id),
    status               TEXT        NOT NULL,

    started_at           TIMESTAMPTZ,
    current_period_start TIMESTAMPTZ,
    current_period_end   TIMESTAMPTZ,
    next_billing_at      TIMESTAMPTZ,
    trial_end_at         TIMESTAMPTZ,

    cancel_at_period_end BOOLEAN     NOT NULL DEFAULT FALSE,
    canceled_at          TIMESTAMPTZ,
    -- When a PAST_DUE subscription stops being entitled.
    grace_ends_at        TIMESTAMPTZ,

    metadata             JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT subscriptions_status_valid CHECK (status IN (
        'INCOMPLETE', 'TRIALING', 'ACTIVE', 'PAST_DUE',
        'CANCELED', 'EXPIRED', 'PAUSED', 'UNPAID', 'SUSPENDED'
    )),
    CONSTRAINT subscriptions_period_ordered CHECK (
        current_period_start IS NULL
        OR current_period_end IS NULL
        OR current_period_end > current_period_start
    )
);

CREATE INDEX subscriptions_customer_id_idx ON subscriptions (customer_id);
CREATE INDEX subscriptions_status_idx ON subscriptions (status);
-- The renewal worker's query: due, not cancelling, still billable.
CREATE INDEX subscriptions_next_billing_idx ON subscriptions (next_billing_at)
    WHERE next_billing_at IS NOT NULL AND cancel_at_period_end IS NOT TRUE;
CREATE INDEX subscriptions_grace_idx ON subscriptions (grace_ends_at)
    WHERE status = 'PAST_DUE' AND grace_ends_at IS NOT NULL;

-- Audit trail of every subscription state change. Append-only.
CREATE TABLE subscription_events (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id TEXT        NOT NULL REFERENCES subscriptions (id),
    event_type      TEXT        NOT NULL,
    previous_status TEXT,
    new_status      TEXT        NOT NULL,
    metadata        JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX subscription_events_subscription_idx
    ON subscription_events (subscription_id, created_at DESC);

-- ---------------------------------------------------------------------------
-- Payments
-- ---------------------------------------------------------------------------
CREATE TABLE payments (
    id                 TEXT PRIMARY KEY,
    customer_id        TEXT        NOT NULL REFERENCES customers (id),
    -- NULL for one-off payments: a payment is modeled independently of any
    -- subscription (DOCUMENTATION section 8).
    subscription_id    TEXT        REFERENCES subscriptions (id),
    amount_minor       BIGINT      NOT NULL,
    currency           CHAR(3)     NOT NULL,
    status             TEXT        NOT NULL,
    payment_type       TEXT        NOT NULL,
    provider           TEXT        NOT NULL,
    provider_reference TEXT,
    description        TEXT,
    failure_code       TEXT,
    failure_message    TEXT,
    attempt_count      INTEGER     NOT NULL DEFAULT 0,
    next_retry_at      TIMESTAMPTZ,
    metadata           JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at       TIMESTAMPTZ,
    failed_at          TIMESTAMPTZ,

    CONSTRAINT payments_amount_positive CHECK (amount_minor > 0),
    CONSTRAINT payments_status_valid CHECK (status IN (
        'PENDING', 'PROCESSING', 'SUCCEEDED', 'FAILED',
        'CANCELED', 'EXPIRED', 'REFUNDED', 'PARTIALLY_REFUNDED'
    )),
    CONSTRAINT payments_type_valid CHECK (payment_type IN (
        'INITIAL_SUBSCRIPTION', 'RENEWAL', 'ONE_TIME', 'UPGRADE', 'DOWNGRADE', 'MANUAL'
    )),
    -- A subscription payment must name its subscription.
    CONSTRAINT payments_subscription_required CHECK (
        payment_type NOT IN ('INITIAL_SUBSCRIPTION', 'RENEWAL', 'UPGRADE', 'DOWNGRADE')
        OR subscription_id IS NOT NULL
    ),
    -- A settled payment must record when it settled.
    CONSTRAINT payments_completed_at_present CHECK (
        status <> 'SUCCEEDED' OR completed_at IS NOT NULL
    )
);

-- One payment per provider reference: the provider's own identifier can never
-- point at two of our records (DOCUMENTATION section 28).
CREATE UNIQUE INDEX payments_provider_reference_unique
    ON payments (provider, provider_reference)
    WHERE provider_reference IS NOT NULL;

CREATE INDEX payments_customer_id_idx ON payments (customer_id, created_at DESC);
CREATE INDEX payments_subscription_id_idx ON payments (subscription_id, created_at DESC)
    WHERE subscription_id IS NOT NULL;
CREATE INDEX payments_status_idx ON payments (status);
-- The reconciliation worker's query: still in flight and going stale.
CREATE INDEX payments_in_flight_idx ON payments (updated_at)
    WHERE status IN ('PENDING', 'PROCESSING');
-- The retry worker's query.
CREATE INDEX payments_retry_idx ON payments (next_retry_at)
    WHERE status = 'FAILED' AND next_retry_at IS NOT NULL;

-- Every attempt at collecting a payment. Append-only: retries add rows, they
-- never overwrite the previous outcome (DOCUMENTATION section 9).
CREATE TABLE payment_attempts (
    id                 TEXT PRIMARY KEY,
    payment_id         TEXT        NOT NULL REFERENCES payments (id),
    attempt_number     INTEGER     NOT NULL,
    provider           TEXT        NOT NULL,
    provider_reference TEXT,
    status             TEXT        NOT NULL,
    failure_code       TEXT,
    failure_message    TEXT,
    requested_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at       TIMESTAMPTZ,

    CONSTRAINT payment_attempts_number_positive CHECK (attempt_number > 0),
    CONSTRAINT payment_attempts_unique_number UNIQUE (payment_id, attempt_number)
);

CREATE INDEX payment_attempts_payment_id_idx ON payment_attempts (payment_id, attempt_number);

-- ---------------------------------------------------------------------------
-- Provider events (webhook deduplication)
-- ---------------------------------------------------------------------------
CREATE TABLE provider_events (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider          TEXT        NOT NULL,
    provider_event_id TEXT        NOT NULL,
    event_type        TEXT,
    payload           BYTEA       NOT NULL,
    received_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at      TIMESTAMPTZ,
    error             TEXT,

    -- This constraint is what makes duplicate webhook deliveries harmless
    -- (DOCUMENTATION section 13).
    CONSTRAINT provider_events_unique UNIQUE (provider, provider_event_id)
);

CREATE INDEX provider_events_unprocessed_idx ON provider_events (received_at)
    WHERE processed_at IS NULL;

-- ---------------------------------------------------------------------------
-- Idempotency
-- ---------------------------------------------------------------------------
CREATE TABLE idempotency_keys (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    scope           TEXT        NOT NULL,
    key             TEXT        NOT NULL,
    -- Detects a key replayed with a different request body.
    request_hash    TEXT        NOT NULL,
    state           TEXT        NOT NULL DEFAULT 'IN_PROGRESS',
    response_status INTEGER,
    response_body   BYTEA,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at    TIMESTAMPTZ,
    expires_at      TIMESTAMPTZ NOT NULL,

    CONSTRAINT idempotency_keys_state_valid CHECK (state IN ('IN_PROGRESS', 'COMPLETED')),
    CONSTRAINT idempotency_keys_unique UNIQUE (scope, key)
);

CREATE INDEX idempotency_keys_expiry_idx ON idempotency_keys (expires_at);

-- ---------------------------------------------------------------------------
-- Transactional outbox
-- ---------------------------------------------------------------------------
CREATE TABLE outbox_events (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id        TEXT        NOT NULL UNIQUE,
    event_type      TEXT        NOT NULL,
    aggregate_type  TEXT        NOT NULL,
    aggregate_id    TEXT        NOT NULL,
    correlation_id  TEXT,
    payload         BYTEA       NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'PENDING',
    attempts        INTEGER     NOT NULL DEFAULT 0,
    last_error      TEXT,
    next_attempt_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ,

    CONSTRAINT outbox_events_status_valid CHECK (status IN ('PENDING', 'PUBLISHED', 'FAILED'))
);

-- The outbox worker's claim query.
CREATE INDEX outbox_events_pending_idx ON outbox_events (created_at)
    WHERE status = 'PENDING';
CREATE INDEX outbox_events_aggregate_idx ON outbox_events (aggregate_type, aggregate_id);

COMMIT;

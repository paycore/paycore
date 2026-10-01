# paycore API Documentation

Reference for the paycore REST API (`/api/v1`), the provider webhook endpoint,
and the domain events paycore publishes.

- The machine-readable contract is
  [`apps/backend-go/api/openapi/openapi.yaml`](apps/backend-go/api/openapi/openapi.yaml).
  This document follows the handlers in the code and adds behaviour the spec
  does not capture.
- For how the system works internally, see
  [FULL_ARCHITECTURE.md](FULL_ARCHITECTURE.md).
- For running locally and the integration walkthrough, see
  [README.md](README.md).

---

## Contents

- [Overview](#overview)
- [Authentication](#authentication)
- [Conventions](#conventions)
- [Idempotency](#idempotency)
- [Errors](#errors)
- [Rate limiting](#rate-limiting)
- [Health](#health)
- [Customers](#customers)
- [Plans](#plans)
- [Subscriptions](#subscriptions)
- [Payments](#payments)
- [Webhooks (inbound)](#webhooks-inbound)
- [Events (outbound)](#events-outbound)
- [Integration recipes](#integration-recipes)
- [Error codes](#error-codes)
- [Current limitations](#current-limitations)

---

## Overview

| | |
| --- | --- |
| **Base URL (local)** | `http://localhost:8080/api/v1` |
| **Base URL (production)** | `https://<your-host>/api/v1` |
| **Format** | JSON request and response bodies, UTF-8 |
| **Auth** | `X-Api-Key` or `Authorization: Bearer <JWT>` |
| **Version** | `v1`. Breaking changes ship as `/api/v2`. |

### Endpoint summary

| Method | Path | Scope | Idempotency-Key |
| --- | --- | --- | --- |
| `POST` | `/customers` | `customers:write` | optional |
| `GET` | `/customers` | `customers:read` | — |
| `GET` | `/customers/{customerID}` | `customers:read` | — |
| `PATCH` | `/customers/{customerID}` | `customers:write` | — |
| `GET` | `/customers/{customerID}/subscriptions` | `subscriptions:read` | — |
| `GET` | `/customers/{customerID}/payments` | `payments:read` | — |
| `POST` | `/plans` | `plans:write` | not supported |
| `GET` | `/plans` | `plans:read` | — |
| `GET` | `/plans/{planID}` | `plans:read` | — |
| `PATCH` | `/plans/{planID}` | `plans:write` | — |
| `POST` | `/subscriptions` | `subscriptions:write` | optional, **strongly recommended** |
| `GET` | `/subscriptions/{subscriptionID}` | `subscriptions:read` | — |
| `POST` | `/subscriptions/{subscriptionID}/cancel` | `subscriptions:write` | — |
| `POST` | `/subscriptions/{subscriptionID}/reactivate` | `subscriptions:write` | — |
| `POST` | `/subscriptions/{subscriptionID}/change-plan` | `subscriptions:write` | — |
| `POST` | `/payments` | `payments:write` | **required** |
| `GET` | `/payments/{paymentID}` | `payments:read` | — |
| `GET` | `/payments/{paymentID}/attempts` | `payments:read` | — |
| `POST` | `/webhooks/lipila` | signature | — |
| `GET` | `/healthz`, `/readyz` (no `/api/v1` prefix) | none | — |

---

## Authentication

paycore is a **back-office API**. Call it from your server, never from a
browser or mobile app. There is no CORS support.

Every `/api/v1` endpoint except the webhook requires one of:

### API key

```http
X-Api-Key: paycore-dev-key
```

- Configured as `API_KEYS=name=<sha256-hex-of-key>,…`. paycore stores only the
  digest; mint one with `printf 'your-key' | shasum -a 256`.
- The development `.env` accepts `paycore-dev-key`.
- **An API key currently has full access** (scope `*`).
- If both headers are sent, `X-Api-Key` wins.

### JWT bearer token

```http
Authorization: Bearer eyJhbGciOiJSUzI1NiIs…
```

Tokens are minted by your identity provider; paycore only verifies them.

| Check | Rule |
| --- | --- |
| Algorithm | `RS256`, `RS512`, `ES256` or `EdDSA`, verified with `JWT_PUBLIC_KEY` |
| `exp` | Required |
| `iss` | Must equal `JWT_ISSUER` when configured |
| `aud` | Must contain `JWT_AUDIENCE` when configured |
| `sub` | Required; becomes the principal |
| `scope` | Space-separated string or string array; `*` grants everything |
| `typ` | `"service"` marks a service principal; anything else is a user |

### Scopes

| Scope | Grants |
| --- | --- |
| `customers:read` / `customers:write` | Read / create and update customers |
| `plans:read` / `plans:write` | Read / create and update plans |
| `subscriptions:read` / `subscriptions:write` | Read / create, cancel, reactivate, change plan |
| `payments:read` / `payments:write` | Read payments and attempts / create payments |
| `*` | All of the above |

Missing or invalid credentials → `401`. Valid credentials without the scope →
`403 insufficient_scope`.

---

## Conventions

### Money

Amounts are **integers in minor units**, always paired with an ISO 4217
currency. `{"amount": 25000, "currency": "ZMW"}` is K250.00. Never send a
decimal; a float in the body is rejected as invalid JSON for an integer field.

### Identifiers

Resource IDs are opaque strings with a type prefix and a ULID:
`cus_…`, `plan_…`, `sub_…`, `pay_…`, `att_…`. Treat them as opaque.

### Timestamps

RFC 3339 in UTC with second precision: `2026-09-28T15:30:48Z`.

### Absent fields

Optional fields with no value are **omitted** from responses rather than sent
as `null` or `""` — for example `next_billing_at` on a one-time purchase, or
`failure_code` on a successful payment. Treat a missing key as "not set".

### Request bodies

- `Content-Type` must be `application/json` (or omitted).
- Maximum body size is 1 MiB.
- **Unknown fields are rejected** with `400 invalid_request_body`. A payment
  API should never silently ignore a field you believed you sent.
- A body must contain exactly one JSON object.

### Pagination

List endpoints take `limit` and `offset` query parameters and return:

```json
{ "data": [ … ] }
```

| Param | Default | Notes |
| --- | --- | --- |
| `limit` | 50 | Values outside `1..100` fall back to 50 |
| `offset` | 0 | |

Results are ordered newest first (`created_at DESC`). There is no total count
or cursor; request the next page until `data` has fewer than `limit` items.

### Request tracing headers

| Header | Direction | Meaning |
| --- | --- | --- |
| `X-Request-Id` | response (and optional request) | Unique per request. Quote it in support requests. |
| `X-Correlation-Id` | request and response | Ties a chain of calls together. Send your own to propagate it into paycore's logs and the `correlation_id` of resulting events. |

### Security response headers

Every response carries `X-Content-Type-Options: nosniff`,
`X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` and
`Cache-Control: no-store`.

---

## Idempotency

Send `Idempotency-Key: <your-stable-id>` (max 255 chars) on create requests and
**reuse the same key when retrying**. Use an identifier you already have — an
order ID or a cart ID — not a fresh random value per attempt.

| Endpoint | Key |
| --- | --- |
| `POST /payments` | Required (`400 idempotency_key_required` without it) |
| `POST /subscriptions` | Optional; without it, a retry can create a second subscription |
| `POST /customers` | Optional; creation is also idempotent on `external_user_id` |
| Everything else | Not applied |

### Behaviour

| Situation | Response |
| --- | --- |
| First request with key | Runs normally. A `2xx` response is stored for 24 hours. |
| Same key, same body, after success | The stored response is replayed verbatim with header `Idempotent-Replay: true`. Nothing runs again. |
| Same key, different body | `409 idempotency_key_reused` — use a new key. |
| Same key while the first request is still running | `409 idempotency_request_in_progress` with `Retry-After: 1`. |
| Same key after a non-`2xx` response | The key is released and the request runs again. |

The last row is where the second layer matters. For subscriptions and payments
the **service also remembers which resource a key produced**, so retrying after
a `503` returns the subscription or payment that was already created instead of
making another one. See
[Retrying after a provider error](#retrying-after-a-provider-error).

The body fingerprint is the SHA-256 of the raw request bytes, so a retry must
send byte-identical JSON.

---

## Errors

Every error uses the same envelope:

```json
{
  "error": {
    "type": "conflict",
    "code": "subscription_invalid_transition",
    "message": "A subscription cannot move from CANCELED to CANCELED.",
    "details": { "from": "CANCELED", "to": "CANCELED" },
    "request_id": "req_01M14FXES2M16X2ZKHCXFVK5VH"
  }
}
```

| Field | Meaning |
| --- | --- |
| `type` | Broad category; maps to the HTTP status below |
| `code` | **Stable identifier to branch on.** See [Error codes](#error-codes). |
| `message` | Human-readable; may change; do not parse |
| `details` | Optional, safe context (never secrets) |
| `request_id` | Same as the `X-Request-Id` header |

| `type` | HTTP | Retry? |
| --- | --- | --- |
| `invalid_request` | 400 | No — fix the request |
| `unauthorized` | 401 | No — fix credentials |
| `forbidden` | 403 | No |
| `not_found` | 404 | No |
| `conflict` | 409 | No — the resource is in the wrong state (except `*_in_progress`) |
| `rate_limited` | 429 | Yes, after `Retry-After` |
| `provider_error` / `unavailable` | 503 | Yes, with the **same** Idempotency-Key |
| `internal` | 500 | Yes, with the same Idempotency-Key; details are withheld |

---

## Rate limiting

Authenticated `/api/v1` routes are limited per client IP to
`HTTP_RATE_LIMIT_PER_MINUTE` (default 600) in a fixed one-minute window.
Exceeding it returns `429 rate_limited` with `Retry-After: 60`.

The client IP is the left-most `X-Forwarded-For` entry, then `X-Real-Ip`, then
the socket address. The limiter is in-memory per API replica. Webhooks are not
rate-limited.

---

## Health

Not under `/api/v1` and not authenticated.

### `GET /healthz`

Liveness. Always `200 {"status":"ok"}` while the process is serving.

### `GET /readyz`

Readiness. Pings Postgres, Redis and RabbitMQ (3 second budget).

```json
200 OK
{ "status": "ok", "checks": { "postgres": "ok", "redis": "ok", "rabbitmq": "ok" } }
```

```json
503 Service Unavailable
{ "status": "degraded", "checks": { "postgres": "ok", "redis": "unavailable", "rabbitmq": "ok" } }
```

The worker exposes the same two probes on `METRICS_PORT` (default 9090).

---

## Customers

A customer is a **billing account**, linked to a user in your own identity
system by `external_user_id`. paycore does not handle login.

### Customer object

```json
{
  "id": "cus_01M14FXCSVTFF85MT0XDWB8BSK",
  "external_user_id": "user_42",
  "email": "ada@example.com",
  "phone": "+260970000042",
  "country": "ZM",
  "currency": "ZMW",
  "status": "ACTIVE",
  "metadata": { "plan_source": "web" },
  "created_at": "2026-08-28T15:30:40Z",
  "updated_at": "2026-08-28T15:30:40Z"
}
```

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string | `cus_…` |
| `external_user_id` | string | Unique. Your user ID. |
| `email` | string? | At least one of `email`/`phone` is always present |
| `phone` | string? | The mobile-money number collections are made against |
| `country` | string? | ISO 3166-1 alpha-2 |
| `currency` | string? | ISO 4217; defaults to `BILLING_DEFAULT_CURRENCY` (`ZMW`) |
| `status` | enum | `ACTIVE`, `INACTIVE`, `BLOCKED`. Only `ACTIVE` customers can be charged or subscribe. |
| `metadata` | object? | String → string |
| `created_at`, `updated_at` | timestamp | |

### `POST /customers` — create a customer

**Idempotent on `external_user_id`:** if a customer already exists for that
ID, it is returned unchanged (still `201`) and no event is emitted. That makes
it safe to call lazily, e.g. on first checkout.

```bash
curl -s localhost:8080/api/v1/customers \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"external_user_id":"user_42","email":"ada@example.com",
       "phone":"+260970000042","country":"ZM","currency":"ZMW"}'
```

| Body field | Required | Notes |
| --- | --- | --- |
| `external_user_id` | yes | |
| `email` | one of email/phone | Validated |
| `phone` | one of email/phone | |
| `country` | no | ISO 3166-1 alpha-2 |
| `currency` | no | ISO 4217 |
| `metadata` | no | String → string |

**`201 Created`** → Customer. Emits `customer.created` (new customers only).

**Errors:** `400` `customer_external_user_id_required`,
`customer_contact_required`, `customer_email_invalid`,
`customer_country_invalid`, `customer_currency_invalid`;
`409` `customer_already_exists` (concurrent creates for the same ID).

### `GET /customers` — list customers

Query: `limit`, `offset`. **`200`** → `{"data": [Customer]}`.

### `GET /customers/{customerID}` — retrieve a customer

**`200`** → Customer. **`404`** `customer_not_found`.

### `PATCH /customers/{customerID}` — update a customer

All fields optional; only those present change. `external_user_id` cannot be
changed.

```json
{ "phone": "+260970000099", "status": "BLOCKED" }
```

| Field | Notes |
| --- | --- |
| `email`, `phone` | Cannot leave the customer with neither |
| `country`, `currency` | Validated as on create |
| `status` | `ACTIVE`, `INACTIVE`, `BLOCKED` |
| `metadata` | Replaces the metadata |

**`200`** → Customer. Emits `customer.updated`.
**Errors:** `400` validation codes above plus `customer_status_invalid`;
`404` `customer_not_found`.

---

## Plans

A plan is a **package**. With a recurring `billing_interval` it is a
subscription; with `ONE_TIME` it is bought once and never renews.

### Plan object

```json
{
  "id": "plan_01M14FXCT0ZFRKZBCWZQEMH8H4",
  "name": "Standard monthly",
  "description": "Everything in Basic, plus priority support",
  "amount": 25000,
  "currency": "ZMW",
  "billing_interval": "MONTH",
  "billing_interval_count": 1,
  "trial_days": 0,
  "active": true,
  "created_at": "2026-08-28T15:30:41Z",
  "updated_at": "2026-08-28T15:30:41Z"
}
```

| Field | Notes |
| --- | --- |
| `amount`, `currency` | Price in minor units. **Immutable.** |
| `billing_interval` | `ONE_TIME`, `DAY`, `WEEK`, `MONTH`, `YEAR`. **Immutable.** |
| `billing_interval_count` | `3` + `MONTH` = quarterly. Always `1` for `ONE_TIME`. |
| `trial_days` | `0` for `ONE_TIME` |
| `active` | Only active plans accept new subscriptions or plan changes |

Monthly and yearly periods clamp to month end: a subscription started on
31 January renews on the last day of February, then on 31 March.

### `POST /plans` — create a plan

```bash
# Recurring: K250.00 a month
curl -s localhost:8080/api/v1/plans \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"name":"Standard monthly","amount":25000,"currency":"ZMW",
       "billing_interval":"MONTH","billing_interval_count":1,"active":true}'

# One-off: K50.00
curl -s localhost:8080/api/v1/plans \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"name":"Day pass","amount":5000,"currency":"ZMW",
       "billing_interval":"ONE_TIME","active":true}'
```

| Body field | Required | Default |
| --- | --- | --- |
| `name` | yes | |
| `amount` | yes | ≥ 0 (see [limitations](#current-limitations) on 0) |
| `currency` | yes | |
| `billing_interval` | yes | |
| `billing_interval_count` | no | `1` |
| `trial_days` | no | `0` |
| `active` | no | **`false`** — publish deliberately |
| `description`, `metadata` | no | |

**`201`** → Plan. Not idempotent: a retried create makes a second plan.
**Errors:** `400` `plan_name_required`, `plan_price_invalid`,
`plan_interval_invalid`, `plan_trial_days_invalid`, `plan_trial_not_supported`.

### `GET /plans` — list plans

| Query | Notes |
| --- | --- |
| `active=true` | Only plans open for new subscriptions. Any other value returns all plans. |
| `limit`, `offset` | |

**`200`** → `{"data": [Plan]}`.

### `GET /plans/{planID}` — retrieve a plan

**`200`** → Plan. **`404`** `plan_not_found`.

### `PATCH /plans/{planID}` — update a plan

Only `name`, `description`, `trial_days`, `active` and `metadata` can change.
To change price or interval, create a new plan and move subscribers with
[change-plan](#post-subscriptionssubscriptionidchange-plan--move-to-another-plan).
Sending `amount` or `billing_interval` is rejected as an unknown field.

```json
{ "active": false }
```

**`200`** → Plan. **Errors:** `400` `plan_name_required`,
`plan_trial_days_invalid`; `404` `plan_not_found`.

---

## Subscriptions

A subscription is a customer's agreement to a plan. For a `ONE_TIME` plan it
represents the purchase.

### Subscription object

```json
{
  "id": "sub_01M14FXCT5P73985YBSW53011S",
  "customer_id": "cus_01M14FXCSVTFF85MT0XDWB8BSK",
  "plan_id": "plan_01M14FXCT0ZFRKZBCWZQEMH8H4",
  "status": "ACTIVE",
  "entitled": true,
  "started_at": "2026-08-28T15:30:48Z",
  "current_period_start": "2026-08-28T15:30:48Z",
  "current_period_end": "2026-09-28T15:30:48Z",
  "next_billing_at": "2026-09-28T15:30:48Z",
  "cancel_at_period_end": false,
  "created_at": "2026-08-28T15:30:46Z",
  "updated_at": "2026-08-28T15:30:48Z"
}
```

| Field | Notes |
| --- | --- |
| `status` | See the lifecycle below |
| `entitled` | **The field to gate access on.** `true` for `ACTIVE`, `TRIALING`, `PAST_DUE`. |
| `current_period_start` / `_end` | The paid-for period. Absent for one-time purchases and before activation. |
| `next_billing_at` | When the renewal job will charge. Absent for one-time purchases and once cancellation is scheduled. |
| `trial_end_at` | Present while trialing |
| `cancel_at_period_end` | `true` once a cancellation is scheduled |
| `canceled_at` | Set when the subscription is actually `CANCELED` |
| `grace_ends_at` | Set while `PAST_DUE`; access ends then unless a retry succeeds |

### Lifecycle

| Status | Meaning | `entitled` |
| --- | --- | --- |
| `INCOMPLETE` | Created; first payment not yet confirmed (or it failed) | no |
| `TRIALING` | In a free trial; charged when `trial_end_at` arrives | yes |
| `ACTIVE` | Paid and current | yes |
| `PAST_DUE` | A renewal failed; retries running until `grace_ends_at` | yes |
| `CANCELED` | Ended by request. Terminal. | no |
| `EXPIRED` | Grace ran out. Terminal. | no |
| `PAUSED`, `UNPAID`, `SUSPENDED` | Reserved; not currently reachable | no |

```
INCOMPLETE ──payment confirmed──► ACTIVE ──renewal failed──► PAST_DUE ──grace over──► EXPIRED
     │                              ▲   ◄──────retry succeeded───────┘
TRIALING ──trial charge ok──────────┘
any non-terminal ──cancel now──► CANCELED
```

### `POST /subscriptions` — subscribe or purchase

Creates the subscription and starts the first payment.

```bash
curl -s localhost:8080/api/v1/subscriptions \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: checkout-order-8812' \
  -d '{"customer_id":"cus_01M14…","plan_id":"plan_01M14…"}'
```

| Body field | Required |
| --- | --- |
| `customer_id` | yes — must be `ACTIVE` |
| `plan_id` | yes — must be `active` |
| `metadata` | no |

**`201 Created`**

```json
{
  "subscription": {
    "id": "sub_01M14FXCT5P73985YBSW53011S",
    "status": "INCOMPLETE",
    "entitled": false,
    "cancel_at_period_end": false,
    "…": "…"
  },
  "payment_id": "pay_01M14FXCTBKY0GMQRBM6QNM3EY"
}
```

**`INCOMPLETE` is not a failure.** Nobody is entitled until the provider
confirms the money moved. Show "confirming payment", not "welcome". The
customer typically approves the charge on their handset; the webhook then moves
the subscription to `ACTIVE`.

| Plan | Initial status | `payment_id` | Payment type |
| --- | --- | --- | --- |
| Recurring, no trial | `INCOMPLETE` | present | `INITIAL_SUBSCRIPTION` |
| Recurring, with trial | `TRIALING` | **absent** | — (charged at trial end as `RENEWAL`) |
| `ONE_TIME` | `INCOMPLETE` | present | `ONE_TIME` |

On confirmation, a recurring subscription gets `current_period_*` and
`next_billing_at`; a one-time purchase becomes `ACTIVE` with neither, and is
never charged again.

Emits `subscription.created`, then `payment.created`, `payment.processing`,
and later `payment.succeeded` + `subscription.activated` (or
`payment.failed` + `subscription.payment_failed`).

**Errors**

| Status | Code | Meaning |
| --- | --- | --- |
| 400 | `subscription_customer_required`, `subscription_plan_required` | Missing field |
| 400 | `plan_inactive` | Plan not open for new subscriptions |
| 400 | `subscription_reference_invalid` | Customer or plan does not exist |
| 400 | `payment_rejected` | Provider permanently rejected the first payment. `details.payment_id` is set. **The subscription was created** (`INCOMPLETE`). |
| 403 | `customer_cannot_transact` | Customer is not `ACTIVE` |
| 404 | `plan_not_found`, `customer_not_found` | |
| 409 | `subscription_in_progress` | Same key, first request still running |
| 503 | `payment_provider_unavailable` | Provider unreachable. **The subscription was created** and the payment is scheduled for retry. `details.payment_id` is set. |

#### Retrying after a provider error

After a `503`, retry with the **same** `Idempotency-Key`. You receive `201`
with the subscription that already exists — not a second one. That replay does
not include `payment_id`; the payment created on the first attempt is already
scheduled for automatic retry. Follow progress via the subscription's `status`
or events.

### `GET /subscriptions/{subscriptionID}`

**`200`** → Subscription. **`404`** `subscription_not_found`.

### `GET /customers/{customerID}/subscriptions`

Query: `limit`, `offset`. **`200`** → `{"data": [Subscription]}`. An unknown
customer returns an empty list.

### `POST /subscriptions/{subscriptionID}/cancel`

Body optional:

```json
{ "at_period_end": true, "reason": "too_expensive" }
```

| Field | Default | Effect |
| --- | --- | --- |
| `at_period_end` | `true` | `true`: keep access until `current_period_end`, stop renewing. Status unchanged; `cancel_at_period_end` becomes `true`; `next_billing_at` cleared. `false`: cancel now → `CANCELED`. **No refund either way.** |
| `reason` | `requested_by_customer` | Stored on the audit trail |

**`200`** → Subscription. Emits `subscription.canceled` in both cases — check
`status` and `cancel_at_period_end` in the event data to tell them apart.

**Errors:** `409` `subscription_invalid_transition` (already terminal),
`409` `subscription_no_current_period` (`at_period_end: true` on something with
no period — an `INCOMPLETE` subscription or a one-time purchase; send
`at_period_end: false`); `404` `subscription_not_found`.

### `POST /subscriptions/{subscriptionID}/reactivate`

Undoes a **scheduled** cancellation: clears `cancel_at_period_end` and restores
`next_billing_at` to `current_period_end`. No body.

**`200`** → Subscription. Emits `subscription.activated`.
**Errors:** `409` `subscription_terminal` (already `CANCELED`/`EXPIRED` — create
a new subscription), `409` `subscription_not_scheduled_for_cancellation`;
`404` `subscription_not_found`.

### `POST /subscriptions/{subscriptionID}/change-plan` — move to another plan

```json
{ "plan_id": "plan_01M1PREMIUM…" }
```

The new plan's price applies **from the next renewal**. The current period is
not prorated and no charge is made now.

**`200`** → Subscription. Emits `subscription.plan_changed`.
**Errors:** `400` `subscription_plan_required`, `plan_inactive`,
`subscription_plan_unchanged`; `404` `plan_not_found`,
`subscription_not_found`; `409` `subscription_terminal`.

---

## Payments

Most integrations never call `POST /payments` directly: subscriptions create
their own payments. Use it for ad-hoc charges.

### Payment object

```json
{
  "id": "pay_01M14FXCTBKY0GMQRBM6QNM3EY",
  "customer_id": "cus_01M14FXCSVTFF85MT0XDWB8BSK",
  "subscription_id": "sub_01M14FXCT5P73985YBSW53011S",
  "amount": 25000,
  "currency": "ZMW",
  "status": "SUCCEEDED",
  "payment_type": "INITIAL_SUBSCRIPTION",
  "provider": "lipila",
  "provider_reference": "LP-7F3K29",
  "description": "Subscription sub_01M14FXCT5P73985YBSW53011S",
  "attempt_count": 1,
  "created_at": "2026-08-28T15:30:46Z",
  "completed_at": "2026-08-28T15:30:48Z"
}
```

| Field | Notes |
| --- | --- |
| `status` | `PENDING`, `PROCESSING`, `SUCCEEDED`, `FAILED`, `CANCELED`, `EXPIRED`, `REFUNDED`, `PARTIALLY_REFUNDED` |
| `payment_type` | `INITIAL_SUBSCRIPTION`, `RENEWAL`, `ONE_TIME`, `UPGRADE`, `DOWNGRADE`, `MANUAL` |
| `provider_reference` | The provider's transaction ID, kept for the life of the record |
| `failure_code`, `failure_message` | On `FAILED`/`CANCELED`/`EXPIRED`. `failure_code` is the provider's own code. |
| `attempt_count` | Which attempt in the retry sequence this payment is |
| `next_retry_at` | Set on a `FAILED` payment that will be retried automatically |
| `completed_at` / `failed_at` | Settlement / failure time |

| Status | Terminal | Meaning |
| --- | --- | --- |
| `PENDING` | no | Recorded, not yet accepted by the provider |
| `PROCESSING` | no | Provider accepted; waiting for the customer / rails |
| `SUCCEEDED` | yes* | Money moved (*can later become refunded) |
| `FAILED` | yes | Did not succeed. A retry, if scheduled, is a **new payment**. |
| `CANCELED` / `EXPIRED` | yes | Customer aborted or never approved |

### `POST /payments` — create a payment

`Idempotency-Key` is **required**.

```bash
curl -s localhost:8080/api/v1/payments \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: invoice-2026-0042' \
  -d '{"customer_id":"cus_01M14…","amount":5000,"currency":"ZMW",
       "payment_type":"ONE_TIME","description":"Top-up"}'
```

| Body field | Required | Notes |
| --- | --- | --- |
| `customer_id` | yes | Must be `ACTIVE` |
| `amount` | yes | Minor units, > 0 |
| `currency` | yes | |
| `payment_type` | no | Default `ONE_TIME` |
| `subscription_id` | for subscription types | Required for `INITIAL_SUBSCRIPTION`, `RENEWAL`, `UPGRADE`, `DOWNGRADE` |
| `description` | no | |
| `provider` | no | Overrides default routing (only `lipila` today) |
| `metadata` | no | |

**`201 Created`** → Payment, normally `PROCESSING`. Poll it or consume events
for the outcome.

> Creating a subscription-typed payment with `subscription_id` **does** feed
> its outcome into that subscription (activation, renewal, `PAST_DUE`). Prefer
> letting subscriptions create their own payments.

**Errors**

| Status | Code |
| --- | --- |
| 400 | `idempotency_key_required`, `payment_amount_invalid`, `payment_customer_required`, `payment_type_invalid`, `payment_subscription_required`, `payment_provider_unknown` |
| 400 | `payment_rejected` — provider permanently rejected it; `details.payment_id` points at the `FAILED` record |
| 403 | `customer_cannot_transact` |
| 404 | `customer_not_found` |
| 409 | `idempotency_key_reused`, `idempotency_request_in_progress`, `payment_in_progress`, `payment_duplicate` |
| 503 | `payment_provider_unavailable` — payment recorded and scheduled for retry; retry the request with the same key to get it back |

### `GET /payments/{paymentID}`

**`200`** → Payment. **`404`** `payment_not_found`.

Polling guidance: poll every 1–2 seconds while a customer is waiting on their
handset, until `status` is terminal; stop after ~2 minutes and rely on events.

### `GET /payments/{paymentID}/attempts`

Provider calls made for this payment, oldest first.

```json
{
  "data": [
    {
      "id": "att_01M14FXCTD…",
      "payment_id": "pay_01M14FXCTBKY0GMQRBM6QNM3EY",
      "attempt_number": 1,
      "provider": "lipila",
      "provider_reference": "LP-7F3K29",
      "status": "SUCCEEDED",
      "requested_at": "2026-08-28T15:30:46Z",
      "completed_at": "2026-08-28T15:30:48Z"
    }
  ]
}
```

Because each automatic retry is a separate payment, this list normally holds a
single attempt. To see a full retry history, list the customer's payments.

### `GET /customers/{customerID}/payments`

Newest first. Query: `limit`, `offset`. **`200`** → `{"data": [Payment]}`.

### Automatic retries

A failed payment is retried only if the failure is not permanent:

| Lipila failure code | Class | Retried |
| --- | --- | --- |
| `INVALID_PHONE_NUMBER`, `INVALID_ACCOUNT`, `ACCOUNT_NOT_FOUND`, `ACCOUNT_CLOSED`, `CUSTOMER_NOT_FOUND`, `INVALID_AMOUNT`, `INVALID_CURRENCY`, `UNSUPPORTED_OPERATION`, `DUPLICATE_REFERENCE`, `TRANSACTION_DECLINED`, `LIMIT_EXCEEDED` | permanent | never |
| `INSUFFICIENT_FUNDS`, `TIMEOUT`, `NETWORK_ERROR`, `PROVIDER_UNAVAILABLE`, `SERVICE_UNAVAILABLE`, `TEMPORARY_FAILURE`, `RATE_LIMITED`, `SWITCH_ERROR` | transient | up to 6 attempts |
| anything else | unknown | up to 3 attempts |

Default schedule after each failure: immediately, +1m, +5m, +30m, +6h, +24h
(`PAYMENT_RETRY_BACKOFF`). Each retry creates a new payment and emits
`payment.created` with `retry_of` set to the previous payment ID.

---

## Webhooks (inbound)

### `POST /api/v1/webhooks/lipila`

Called **by Lipila**, not by integrators. Documented so operators can configure
and test it.

**Authentication:** HMAC-SHA256 of the **raw request body** with
`LIPILA_WEBHOOK_SECRET`, hex-encoded, in `X-Lipila-Signature` (fallback:
`X-Signature`). A `sha256=` prefix is accepted. No user credentials; not rate
limited. If no secret is configured, every webhook is rejected.

```json
{
  "event_id": "lev_9a8b7c",
  "event_type": "collection.completed",
  "transaction_id": "LP-7F3K29",
  "reference": "pay_01M14FXCTBKY0GMQRBM6QNM3EY",
  "status": "SUCCESSFUL",
  "amount": 25000,
  "currency": "ZMW",
  "failure_code": "",
  "failure_message": "",
  "timestamp": "2026-08-28T15:30:48Z"
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `event_id` | yes | Deduplication key |
| `transaction_id` or `reference` | at least one | `reference` is the paycore payment ID sent at collection |
| `status` | yes | Unrecognised statuses are treated as *unknown* and left for reconciliation — never as failed |

| Response | When | Provider should |
| --- | --- | --- |
| `200 {"received":true,"duplicate":false,"event_id":"…"}` | Applied | Stop |
| `200 {"received":true,"duplicate":true,"event_id":"…"}` | Already processed | Stop |
| `400 webhook_payload_invalid` / `webhook_body_unreadable` | Bad JSON, missing `event_id` or reference | Not redeliver |
| `401 webhook_signature_invalid` | Signature failed | Not redeliver |
| `404 webhook_provider_unknown` / `payment_not_found` | Unknown provider or payment | Not redeliver |
| `5xx` | Transient processing failure | **Redeliver** |

Test locally with a signed request:

```bash
BODY='{"event_id":"test-1","transaction_id":"LP-1","reference":"pay_…","status":"SUCCESSFUL"}'
SIG=$(printf '%s' "$BODY" | openssl dgst -sha256 -hmac 'stub-webhook-secret' -hex | sed 's/^.* //')
curl -s localhost:8080/api/v1/webhooks/lipila \
  -H "X-Lipila-Signature: $SIG" -H 'Content-Type: application/json' -d "$BODY"
```

Even without webhooks, a reconciliation job asks Lipila about any payment still
in flight after 2 minutes, every 5 minutes.

---

## Events (outbound)

paycore publishes domain events to RabbitMQ. This is how your backend learns
about activations, renewals and failures without polling.

### Transport

| | |
| --- | --- |
| Broker | RabbitMQ |
| Exchange | `paycore.events` (durable, type `topic`) |
| Routing key | The event type, e.g. `subscription.activated` |
| Content | JSON envelope (below) |
| AMQP `message_id` | `event_id` |
| AMQP `correlation_id` | `correlation_id` |
| Headers | `event_type`, `schema_version`, `aggregate_type`, `aggregate_id` |

Bind a durable queue you own:

| Binding key | Receives |
| --- | --- |
| `subscription.*` | All subscription events |
| `payment.succeeded` | Only successful payments |
| `#` | Everything |

### Envelope

```json
{
  "event_id": "evt_01M14FXESCRJTD4ESFKF9W60Y8",
  "event_type": "subscription.activated",
  "version": 1,
  "occurred_at": "2026-08-28T15:30:48.748034Z",
  "correlation_id": "cor_01M14FXES2M16X2ZKHCXFVK5VH",
  "aggregate_type": "subscription",
  "aggregate_id": "sub_01M14FXCT5P73985YBSW53011S",
  "data": { … }
}
```

The schema is also published as protobuf in
`shared/proto/paycore/events/v1/events.proto`.

### Consumer rules

1. **Deduplicate on `event_id`.** Delivery is at least once.
2. **Tolerate unknown fields.** Fields are added without bumping `version`;
   only removals or changes of meaning do.
3. **Do not assume order.** `payment.succeeded` and `subscription.activated`
   are separate events. Read the API when you need current truth.

### Catalog

**Customer events** — `data`: `customer_id`, `external_user_id`, `status`,
`country`, `currency`, `updated_at`. Email and phone are not included; read the
customer from the API if you need them.

| Type | When |
| --- | --- |
| `customer.created` | A new customer is created |
| `customer.updated` | A customer is updated |

**Subscription events** — `data` always has `subscription_id`, `customer_id`,
`plan_id`, `status`, and `current_period_start` / `current_period_end` when set.

| Type | When | Extra `data` |
| --- | --- | --- |
| `subscription.created` | Subscription created | — |
| `subscription.activated` | First payment confirmed, one-time purchase confirmed, or scheduled cancellation undone | `payment_id` (not on reactivate) |
| `subscription.renewal_due` | Renewal job is about to charge | `plan_id` |
| `subscription.renewed` | Renewal payment confirmed; period extended | `payment_id` |
| `subscription.payment_failed` | A payment for the subscription failed (including the first) | `payment_id`, `failure_code` |
| `subscription.past_due` | A renewal failure opened the grace period | `payment_id` |
| `subscription.canceled` | Cancelled now **or** cancellation scheduled | — |
| `subscription.expired` | Grace period ended without payment | — |
| `subscription.plan_changed` | Plan changed (applies next period) | — |

**Payment events** — `data` always has `payment_id`, `customer_id`, `amount`,
`currency`, `status`, `payment_type`, `provider`, and `subscription_id` /
`provider_reference` when set.

| Type | When | Extra `data` |
| --- | --- | --- |
| `payment.created` | Payment recorded (including each automatic retry) | `retry_of` on retries |
| `payment.processing` | Provider accepted the collection | `source` |
| `payment.succeeded` | Money moved | `source` (`webhook`, `provider_response`, `reconciliation`) |
| `payment.failed` | Payment failed | `failure_code`, `failure_message`, `failure_class` or `source` |
| `payment.canceled` | Payment canceled **or expired** | `source`, `failure_code` |

`payment.refunded` is reserved; nothing emits it yet.

---

## Integration recipes

### Selling a package (checkout)

1. Ensure a customer: `POST /customers` with your user ID (safe to call every
   time).
2. `POST /subscriptions` with `Idempotency-Key: checkout-<order-id>`.
3. Show "confirm on your phone". Poll `GET /payments/{payment_id}` for a few
   seconds while the customer waits.
4. Grant access when the subscription is `entitled` — learned from
   `subscription.activated`, or by reading the subscription.

### Checking entitlement

```http
GET /api/v1/customers/{customer_id}/subscriptions
```

Allow access if any subscription has `entitled: true` for the plan in question.
Cache per customer and invalidate on `subscription.*` events; do not call
paycore on every request in a hot path.

`PAST_DUE` is entitled by design (grace period). If your product should cut
access immediately on a failed renewal, check `status == "ACTIVE" ||
status == "TRIALING"` instead.

### Handling a failed renewal

1. You receive `subscription.payment_failed` and `subscription.past_due`.
   Notify the customer (top up their wallet; check the number).
2. paycore retries on its own schedule. On success you receive
   `payment.succeeded` and `subscription.renewed`; status returns to `ACTIVE`.
3. If `grace_ends_at` passes first, you receive `subscription.expired`.

### Letting a customer cancel

`POST /subscriptions/{id}/cancel` with no body schedules cancellation at period
end. Offer "Undo" with `POST /subscriptions/{id}/reactivate` while
`cancel_at_period_end` is `true`.

### Upgrading or downgrading

`POST /subscriptions/{id}/change-plan` with the new `plan_id`. The new price is
charged at the next renewal.

### Exercising failure paths locally

With the Lipila stub (`make run-stub`), the amount decides the outcome:

| Amount ends in | Result |
| --- | --- |
| `99` | Transient failure → retried |
| `98` | Permanent failure → not retried |
| `97` | Never confirmed → resolved by reconciliation |
| anything else | Succeeds after `STUB_CONFIRM_DELAY` (2s) |

---

## Error codes

Stable `error.code` values, grouped by status.

### 400 `invalid_request`

| Code | Meaning |
| --- | --- |
| `invalid_request_body` | Body is not a single valid JSON object, or contains an unknown field |
| `request_body_too_large` | Body exceeds 1 MiB |
| `unsupported_content_type` | `Content-Type` is not JSON |
| `idempotency_key_required` | `POST /payments` without `Idempotency-Key` |
| `customer_external_user_id_required` | |
| `customer_contact_required` | Neither email nor phone |
| `customer_email_invalid` | |
| `customer_country_invalid` | Not ISO 3166-1 alpha-2 |
| `customer_currency_invalid` | Not ISO 4217 |
| `customer_status_invalid` | |
| `plan_name_required` | |
| `plan_price_invalid` | Negative amount or bad currency |
| `plan_interval_invalid` | |
| `plan_trial_days_invalid` | Negative |
| `plan_trial_not_supported` | Trial on a `ONE_TIME` plan |
| `plan_inactive` | Plan not available for new subscriptions / changes |
| `subscription_customer_required` | |
| `subscription_plan_required` | |
| `subscription_plan_unchanged` | Already on that plan |
| `subscription_reference_invalid` | Customer or plan does not exist |
| `payment_customer_required` | |
| `payment_amount_invalid` | Not > 0, or bad currency |
| `payment_type_invalid` | |
| `payment_subscription_required` | Subscription payment type without `subscription_id` |
| `payment_provider_unknown` | |
| `payment_rejected` | Provider permanently rejected the payment |
| `webhook_body_unreadable` | |
| `webhook_payload_invalid` | |

### 401 `unauthorized`

| Code | Meaning |
| --- | --- |
| `unauthenticated` | No credential |
| `invalid_credentials` | Unknown API key, or JWT not configured |
| `invalid_token` | JWT signature, expiry, issuer, audience or `sub` check failed |
| `webhook_signature_invalid` | Webhook signature missing or wrong |

### 403 `forbidden`

| Code | Meaning |
| --- | --- |
| `insufficient_scope` | Credential lacks the route's scope |
| `customer_cannot_transact` | Customer is `INACTIVE` or `BLOCKED` |

### 404 `not_found`

`customer_not_found`, `plan_not_found`, `subscription_not_found`,
`payment_not_found`, `payment_attempt_not_found`, `webhook_provider_unknown`,
`webhook_event_not_found`

### 409 `conflict`

| Code | Meaning |
| --- | --- |
| `idempotency_key_reused` | Same key, different body |
| `idempotency_request_in_progress` | Same key still running; retry after 1s |
| `customer_already_exists` | Concurrent create for the same `external_user_id` |
| `subscription_invalid_transition` | Status change not allowed from the current status (`details.from`, `details.to`) |
| `subscription_terminal` | Canceled/expired subscription cannot be reactivated or changed |
| `subscription_no_current_period` | Cancel-at-period-end with no period |
| `subscription_not_scheduled_for_cancellation` | Reactivate when nothing is scheduled |
| `subscription_in_progress`, `subscription_duplicate` | Idempotent subscription create still in progress / collided |
| `payment_in_progress`, `payment_duplicate` | Idempotent payment create still in progress / collided |
| `payment_invalid_transition` | Payment status change not allowed |

Internal-only codes you will not normally see over HTTP:
`subscription_cancels_at_period_end`, `subscription_grace_not_expired`,
`payment_not_retryable`, `payment_retries_exhausted`,
`payment_attempt_duplicate`, `plan_already_exists`.

### 429 `rate_limited`

`rate_limited`

### 503 `unavailable` / `provider_error`

`payment_provider_unavailable` — retry with the same `Idempotency-Key`.

### 500 `internal`

`internal_error`, `panic`, `idempotency_unavailable`, `payment_failed`.
Details are withheld; quote `request_id`.

---

## Current limitations

| Limitation | What to do |
| --- | --- |
| **Scheduled cancellations do not finalise.** A subscription with `cancel_at_period_end: true` stays `ACTIVE`/`entitled: true` after `current_period_end`. | Treat `cancel_at_period_end && current_period_end < now` as not entitled. |
| **Retries are new payments.** The `payment_id` from `POST /subscriptions` can stay `FAILED` while a later retry succeeds. | Follow the subscription's status or `payment.*` events with the same `subscription_id`; list `/customers/{id}/payments`. |
| **Free plans cannot activate.** `amount: 0` is accepted on plans but rejected on payments. | Use a trial, or give free access outside paycore. |
| **No refunds endpoint.** | — |
| **No outbound HTTP webhooks.** Events go to RabbitMQ only. | Consume from the broker or poll. |
| **API keys have full access.** | Use JWTs with scopes for least privilege. |
| **`POST /plans` is not idempotent.** | Create plans from an admin tool or migration, not a retrying client. |
| **No list endpoint for all subscriptions or payments.** | List per customer. |

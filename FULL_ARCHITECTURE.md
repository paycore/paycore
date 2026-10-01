# paycore — Full Architecture

This document describes the system **as it is built today**. It is the companion
to three other documents:

| Document | What it is |
| --- | --- |
| [DOCUMENTATION.md](DOCUMENTATION.md) | The design specification: what the platform should be and why. |
| [README.md](README.md) | How to run it, try it and integrate with it. |
| [API_DOCUMENTATION.md](API_DOCUMENTATION.md) | The HTTP API, webhooks and event reference. |
| This file | How the code actually works: processes, contexts, data, flows and guarantees. |

Where the implementation differs from the specification, this document says so
(see [§15 Known gaps](#15-known-gaps-and-divergences)).

---

## Contents

1. [System overview](#1-system-overview)
2. [Repository layout](#2-repository-layout)
3. [Runtime topology](#3-runtime-topology)
4. [Backend internal architecture](#4-backend-internal-architecture)
5. [Bounded contexts](#5-bounded-contexts)
6. [Domain model and state machines](#6-domain-model-and-state-machines)
7. [Data model](#7-data-model)
8. [Core flows](#8-core-flows)
9. [Payment providers](#9-payment-providers)
10. [Events and the transactional outbox](#10-events-and-the-transactional-outbox)
11. [Background jobs](#11-background-jobs)
12. [Correctness guarantees](#12-correctness-guarantees)
13. [Security](#13-security)
14. [Observability](#14-observability)
15. [Known gaps and divergences](#15-known-gaps-and-divergences)
16. [Build, test and deploy](#16-build-test-and-deploy)
17. [Configuration reference](#17-configuration-reference)
18. [Client applications](#18-client-applications)
19. [Extending the system](#19-extending-the-system)

---

## 1. System overview

paycore is a **payment and subscription back-office service**. It manages
billing customers, plans (packages), subscriptions and payments, collects money
through the Lipila mobile-money provider, and publishes domain events for other
services.

It is deliberately small and deliberately correct. The design goals, in
priority order:

1. **Correctness of money.** Integer minor units, append-only financial
   records, every state change in a transaction.
2. **Idempotency everywhere.** Any operation that can be retried by a client,
   a provider, or a worker is safe to repeat.
3. **Provider independence.** Lipila is an adapter behind a port; nothing else
   in the codebase knows it exists.
4. **Extractable boundaries.** Contexts live in one deployable today, but
   communicate through ports so any of them can become a separate service.

What paycore is **not**: an identity service (no passwords or sessions), a
ledger, a tax engine, or a client-facing API. Your application's backend calls
paycore; end-user devices never do.

```mermaid
flowchart LR
    subgraph Clients["Your product"]
        U[Browser / mobile app] -->|own session| B[Your backend]
    end

    B -->|"REST /api/v1<br/>X-Api-Key or JWT"| API[paycore API]
    API --> PG[(PostgreSQL)]
    API -->|collection| L[Lipila]
    L -->|signed webhook| API

    W[paycore worker] --> PG
    W --> R[(Redis)]
    W -->|status lookup| L

    API & W -->|outbox drain| MQ[[RabbitMQ<br/>paycore.events]]
    MQ -->|domain events| B
    MQ --> O[Other services]
```

---

## 2. Repository layout

paycore is a monorepo orchestrated by **Bazel (bzlmod)**, with a Go workspace
for the backend and **bun** workspaces for the JavaScript apps.

```
paycore/
├── apps/
│   ├── backend-go/          Go service: API, worker, migrator, Lipila stub
│   ├── web-client/          Next.js 16 marketing/landing site (shadcn/ui)
│   ├── mobile-app/          Expo (React Native) app, boilerplate + onboarding
│   └── Paycore/             SwiftUI iOS client (sample-data driven)
├── packages/                Shared TypeScript packages (bun workspaces, empty)
├── shared/proto/paycore/    Language-neutral contracts (protobuf)
│   ├── common/v1            Money
│   ├── customer/v1          Customer
│   ├── billing/v1           Plan, Subscription
│   ├── payment/v1           Payment, PaymentAttempt
│   └── events/v1            EventEnvelope, EventType
├── tools/bun/               Bazel wrappers that shell out to the pinned bun
├── MODULE.bazel             Bazel dependency graph (rules_go, rules_oci, …)
├── go.work                  Go workspace
├── docker-compose.yml       Local Postgres, Redis, RabbitMQ, OTel collector
├── Makefile                 Short names for common commands
└── .github/workflows/ci.yml CI: Bazel build/test, lint, integration, images
```

Inside `apps/backend-go`:

```
cmd/
├── api/            HTTP API process (+ outbox drain)
├── worker/         Job server, scheduler, outbox drain, health probes
├── migrate/        Embedded SQL migrations: up | down | status
└── lipila-stub/    Local stand-in for Lipila (signs webhooks like the real one)
internal/
├── customers/      ┐
├── billing/        │ bounded contexts:
├── subscriptions/  │ domain/ ports/ services/ adapters/{http,postgres}
├── payments/       ┘
├── webhooks/       inbound provider callbacks (ports, services, adapters)
├── providers/      PaymentProvider port, Registry, lipila/ adapter
├── events/         Envelope, catalog, outbox/ store + worker
├── idempotency/    Store interface, Postgres store, HTTP middleware
├── jobs/           asynq client, server (handlers), scheduler, task types
├── reconciliation/ provider state vs. our state
├── infrastructure/ config, httpx, logging, observability, postgres, rabbitmq, redis
├── shared/         apperr (error vocabulary), clock, ids, money
└── app/            composition root: wiring, router, cross-context adapters
migrations/         0001_init, 0002_one_time_plans (embedded with go:embed)
api/openapi/        openapi.yaml — the external REST contract
tests/integration/  end-to-end tests behind the `integration` build tag
docker/             Dockerfiles + rules_oci image targets
configs/            OpenTelemetry collector config
```

---

## 3. Runtime topology

The API and the worker are **the same Go code** wired by the same container
(`internal/app.Container`), deployed as separate processes that differ only in
what they run.

| Process | Binary | Runs | Listens |
| --- | --- | --- | --- |
| **API** | `cmd/api` | chi HTTP router; outbox drain loop | `HTTP_PORT` (8080): `/healthz`, `/readyz`, `/api/v1/*` |
| **Worker** | `cmd/worker` | asynq job server; asynq scheduler; outbox drain loop; probe server | `METRICS_PORT` (9090): `/healthz`, `/readyz` |
| **Migrator** | `cmd/migrate` | `up` / `down` / `status` against `DATABASE_URL`, then exits | — |
| **Lipila stub** | `cmd/lipila-stub` | Fake `POST /v1/collections`, `GET /v1/transactions/{ref}`; calls back signed webhooks | `STUB_PORT` (9095) — development only |

Infrastructure dependencies:

| Component | Role | Source of truth? |
| --- | --- | --- |
| **PostgreSQL 17** | All business state, idempotency keys, provider events, outbox | **Yes** — the only one |
| **Redis 7** | asynq job queues and schedules; distributed locks (`lock:*`) | No — recoverable |
| **RabbitMQ 4** | Durable topic exchange `paycore.events`; publisher confirms | No — fed from the outbox |
| **OTel collector** | Receives OTLP traces/metrics | No |

### Deployment shape

```mermaid
flowchart TB
    LB[Load balancer] --> A1[api #1] & A2[api #2]
    A1 & A2 --> PG[(Postgres)]
    W1[worker #1] & W2[worker #2] --> PG
    A1 & A2 & W1 & W2 --> R[(Redis)]
    A1 & A2 & W1 & W2 --> MQ[[RabbitMQ]]
    M[migrate job] -.runs before rollout.-> PG
```

- API and worker replicas scale independently.
- Every outbox drainer uses `FOR UPDATE SKIP LOCKED`, so running it in every API
  and worker replica is safe.
- Running several schedulers only enqueues duplicate scans; per-aggregate locks
  and idempotency keys make that harmless.
- The in-memory rate limiter is **per replica** — enforce the real budget at the
  gateway once there is more than one API instance.

### Startup and shutdown

`app.New` builds dependencies in order — telemetry → Postgres pool → Redis →
RabbitMQ publisher (declares the exchange, enables confirms) → asynq client →
repositories → provider registry → services → reconciler → outbox worker — and
registers a closer for each. `Close` runs closers in reverse. Both processes
trap `SIGINT`/`SIGTERM` and shut down gracefully within `HTTP_SHUTDOWN_TIMEOUT`.

Outside `development`, `config.Load` **refuses to start** without provider
credentials and a webhook secret: a deployment that silently cannot collect
money is worse than one that will not boot.

---

## 4. Backend internal architecture

### Hexagonal layering per context

Every bounded context follows the same four-layer shape:

```
domain/     Entities, value objects, state machines. Pure Go; no I/O.
ports/      Interfaces the context depends on (Repository, TxManager,
            EventRecorder, readers of other contexts).
services/   Use cases. Orchestrate domain + ports inside transactions.
adapters/   http/ (chi handlers, DTOs) and postgres/ (pgx, hand-written SQL).
```

Dependency direction is strictly inward: adapters → services → domain/ports.

### Contexts never import each other

A context that needs another context's data declares a narrow port in its own
`ports/` package and receives a *snapshot* type, never the other context's
domain entity. The translations live in one place: `internal/app/adapters.go`.

| Adapter (in `app/`) | Implements | Bridges |
| --- | --- | --- |
| `planReader` | `subscriptions/ports.PlanReader` | billing → subscriptions (`PlanSnapshot`, `PeriodEnd`) |
| `customerGate` | `subscriptions/ports.CustomerReader` | customers → subscriptions (`CanTransact`) |
| `customerSnapshots` | `payments/ports.CustomerReader` | customers → payments (`CustomerSnapshot`: phone, email, `CanTransact`) |
| `paymentInitiator` | `subscriptions/ports.PaymentInitiator` | subscriptions → payments (`CreatePayment`) |
| `subscriptionNotifier` | `payments/ports.SubscriptionNotifier` | payments → subscriptions (`PaymentSucceeded`/`PaymentFailed`) |
| `outcomeApplier` | webhooks + reconciliation ports | webhooks/reconciliation → payments (`ApplyOutcome`) |
| `eventPublisher` | outbox `Publisher` | outbox → RabbitMQ |

Payments and subscriptions reference each other (subscriptions request
payments; payments report outcomes). The cycle is broken by constructing both
and then calling `Payments.SetSubscriptionNotifier(...)`.

### Transactions

`postgres.TxManager.InTx(ctx, fn)` opens a transaction and stores it on the
context. Every repository, the outbox store and the idempotency store pull the
transaction from the context, so **all writes inside `fn` commit or roll back
together** — including the outbox row. Nested `InTx` calls join the outer
transaction. Transactions run at `READ COMMITTED` (with `InTxSerializable`
available) and are replayed automatically on transient serialization failures;
correctness under concurrency comes from `SELECT … FOR UPDATE` on the payment
and subscription rows being changed.

### HTTP pipeline

```mermaid
flowchart LR
    Req --> OT[otelhttp span] --> RID[RequestID<br/>X-Request-Id / X-Correlation-Id]
    RID --> REC[Recoverer] --> LOG[AccessLog] --> SEC[SecurityHeaders] --> TO[Timeout]
    TO --> H{route}
    H -->|/healthz /readyz| Health
    H -->|/api/v1/webhooks/*| WH[Webhook handler<br/>signature auth]
    H -->|/api/v1/*| RL[RateLimit] --> AUTH[Authenticate] --> SC[RequireScope] --> IDEM[Idempotency<br/>create routes only] --> Handler
```

- Request bodies are capped at 1 MiB and decoded with `DisallowUnknownFields`.
- All errors are `apperr.Error` values mapped to a status code by
  `httpx.StatusFor`; internal errors are logged in full and returned without
  detail.

### Error vocabulary

`internal/shared/apperr` defines the only error type that crosses a layer:

| Kind | HTTP | Retryable |
| --- | --- | --- |
| `invalid_request` | 400 | no |
| `unauthorized` | 401 | no |
| `forbidden` | 403 | no |
| `not_found` | 404 | no |
| `conflict` | 409 | no |
| `rate_limited` | 429 | yes |
| `provider_error`, `unavailable` | 503 | yes |
| `internal` | 500 | yes |

Each error also carries a stable `code` (e.g. `subscription_invalid_transition`)
— the full catalog is in [API_DOCUMENTATION.md](API_DOCUMENTATION.md#error-codes).

---

## 5. Bounded contexts

| Context | Owns | Key use cases | Emits |
| --- | --- | --- | --- |
| **customers** | `customers` | Create (idempotent on `external_user_id`), get, list, update | `customer.created`, `customer.updated` |
| **billing** | `plans` | Create, get, list, update (name, description, trial, active, metadata only); period arithmetic | — |
| **subscriptions** | `subscriptions`, `subscription_events` | Create (+ first payment), cancel, reactivate, change plan, apply payment outcome, renew, expire grace | `subscription.*` |
| **payments** | `payments`, `payment_attempts` | Create + collect, `ApplyOutcome`, retry, list attempts, find stuck/due payments | `payment.*` |
| **webhooks** | `provider_events` | Verify → parse → dedupe → apply → mark processed; replay | — (via payments) |
| **providers** | — | `PaymentProvider` port, `Registry`, Lipila adapter | — |
| **reconciliation** | — | Compare in-flight payments with provider state | — (via payments) |
| **idempotency** | `idempotency_keys` | HTTP replay middleware; service-level key reservation | — |
| **events/outbox** | `outbox_events` | Record envelopes in-transaction; drain to RabbitMQ | everything |
| **jobs** | Redis queues | Renewals, retries, grace expiry, reconciliation, cleanup | — |

### Identity is out of scope

A **customer is a billing account**, linked to an external identity by
`external_user_id`. paycore verifies JWTs minted elsewhere but issues none. A
future `internal/identity` context would be a deliberate addition, not a change
to this one.

---

## 6. Domain model and state machines

### Money

`shared/money.Money{Amount int64, Currency string}` — integer minor units and an
ISO 4217 code that always travel together. `25000 ZMW` is K250.00. There is no
floating-point money anywhere in the codebase or schema.

### Identifiers

IDs are prefixed, sortable strings: `<prefix>_<ULID>`.

| Prefix | Entity | Prefix | Entity |
| --- | --- | --- | --- |
| `cus_` | Customer | `evt_` | Domain event |
| `plan_` | Plan | `pev_` | Provider event |
| `sub_` | Subscription | `req_` | Request ID |
| `pay_` | Payment | `cor_` | Correlation ID |
| `att_` | Payment attempt | `job_` | Job |
| `ref_` | Refund (reserved) | | |

### Customer

Status `ACTIVE | INACTIVE | BLOCKED`. Only `ACTIVE` customers can transact.
Must have an email or a phone (enforced in the domain and by a `CHECK`).
Country is ISO 3166-1 alpha-2; currency defaults to `BILLING_DEFAULT_CURRENCY`.

### Plan

| Field | Rule |
| --- | --- |
| `billing_interval` | `ONE_TIME`, `DAY`, `WEEK`, `MONTH`, `YEAR` |
| `billing_interval_count` | ≥ 1; `3 × MONTH` is quarterly |
| `amount`, `currency` | **Immutable** after creation |
| `trial_days` | ≥ 0; must be 0 for `ONE_TIME` |
| `active` | Defaults to `false`; only active plans accept new subscriptions |

**Period arithmetic** (`Interval.Advance`) clamps month-end dates instead of
overflowing: a subscription billed on 31 January renews on 28/29 February and
returns to the 31st afterwards. `ONE_TIME` has no next period.

### Subscription state machine

The entire transition table lives in `subscriptions/domain/status.go`. Status is
never assigned directly — only through domain methods that consult it.

```mermaid
stateDiagram-v2
    [*] --> INCOMPLETE: created (paid plan)
    [*] --> TRIALING: created (plan has trial)
    INCOMPLETE --> ACTIVE: first payment succeeded
    INCOMPLETE --> CANCELED
    INCOMPLETE --> EXPIRED
    TRIALING --> ACTIVE: trial-end charge succeeded
    TRIALING --> PAST_DUE
    TRIALING --> CANCELED
    ACTIVE --> PAST_DUE: renewal failed
    ACTIVE --> CANCELED
    ACTIVE --> PAUSED
    PAST_DUE --> ACTIVE: retry succeeded
    PAST_DUE --> EXPIRED: grace period ran out
    PAST_DUE --> CANCELED
    PAST_DUE --> UNPAID
    PAUSED --> ACTIVE
    PAUSED --> CANCELED
    UNPAID --> ACTIVE
    UNPAID --> CANCELED
    UNPAID --> EXPIRED
    CANCELED --> [*]
    EXPIRED --> [*]
```

`PAUSED`, `UNPAID` and `SUSPENDED` are reserved: they are in the table but no
use case drives a subscription into them yet.

**Entitlement** (`Status.IsEntitled`) is `true` for `ACTIVE`, `TRIALING` and
`PAST_DUE` — a customer inside the grace period keeps access while retries run.

Rules worth knowing:

- A **failed first payment** leaves the subscription `INCOMPLETE` (an audit row
  `initial_payment_failed` is appended). `PAST_DUE` is reserved for an
  established agreement whose renewal failed.
- A **one-time plan** activates via `ActivateOneTime`: `ACTIVE` with no
  `current_period_end` and no `next_billing_at`, so no renewal ever picks it up.
- **Cancel at period end** sets `cancel_at_period_end = true` and clears
  `next_billing_at`; status is unchanged. **Cancel now** transitions to
  `CANCELED` and does not refund.
- **Reactivate** only clears a scheduled cancellation; terminal subscriptions
  cannot be reactivated.
- **Change plan** swaps `plan_id`; the new price applies from the next renewal,
  with no proration.

### Payment state machine

```mermaid
stateDiagram-v2
    [*] --> PENDING
    PENDING --> PROCESSING: provider accepted
    PENDING --> SUCCEEDED
    PENDING --> FAILED
    PENDING --> CANCELED
    PENDING --> EXPIRED
    PROCESSING --> SUCCEEDED
    PROCESSING --> FAILED
    PROCESSING --> CANCELED
    PROCESSING --> EXPIRED
    SUCCEEDED --> REFUNDED
    SUCCEEDED --> PARTIALLY_REFUNDED
    PARTIALLY_REFUNDED --> REFUNDED
    FAILED --> [*]
    CANCELED --> [*]
    EXPIRED --> [*]
    REFUNDED --> [*]
```

`FAILED → SUCCEEDED` is deliberately impossible: a terminal financial record is
never rewritten. A retry produces a **new payment row** (see §8.5).

Payment types: `INITIAL_SUBSCRIPTION`, `RENEWAL`, `ONE_TIME`, `UPGRADE`,
`DOWNGRADE`, `MANUAL`. Subscription types must carry a `subscription_id`
(enforced by a `CHECK` constraint).

### Payment attempts

Every provider call is recorded as a `payment_attempts` row with a
monotonically increasing `attempt_number`, the provider reference, outcome and
failure code. Attempts are append-only.

---

## 7. Data model

All tables live in one Postgres database. Money columns are
`(amount_minor BIGINT, currency CHAR(3))`; timestamps are `TIMESTAMPTZ` in UTC;
`metadata` is `JSONB`.

```mermaid
erDiagram
    customers ||--o{ subscriptions : owns
    customers ||--o{ payments : pays
    plans ||--o{ subscriptions : "priced by"
    subscriptions ||--o{ subscription_events : "audited by"
    subscriptions ||--o{ payments : "billed by"
    payments ||--o{ payment_attempts : "tried by"

    customers { text id PK
        text external_user_id UK
        text email
        text phone
        char country
        char currency
        text status }
    plans { text id PK
        text name
        bigint amount_minor
        char currency
        text billing_interval
        int billing_interval_count
        int trial_days
        bool active }
    subscriptions { text id PK
        text customer_id FK
        text plan_id FK
        text status
        timestamptz current_period_end
        timestamptz next_billing_at
        bool cancel_at_period_end
        timestamptz grace_ends_at }
    subscription_events { bigint id PK
        text subscription_id FK
        text event_type
        text previous_status
        text new_status }
    payments { text id PK
        text customer_id FK
        text subscription_id FK
        bigint amount_minor
        text status
        text payment_type
        text provider
        text provider_reference
        int attempt_count
        timestamptz next_retry_at }
    payment_attempts { text id PK
        text payment_id FK
        int attempt_number
        text status
        text failure_code }
```

Standalone tables: `provider_events`, `idempotency_keys`, `outbox_events`.

### Invariants enforced by the database

| Constraint | Protects |
| --- | --- |
| `customers_external_user_id_unique` | One billing customer per identity subject |
| `customers_contactable` | Email or phone present |
| `plans_one_time_has_no_trial` | No trial on a `ONE_TIME` plan |
| `subscriptions_period_ordered` | `current_period_end > current_period_start` |
| `payments_amount_positive` | No zero/negative charges |
| `payments_subscription_required` | Subscription payments name their subscription |
| `payments_completed_at_present` | `SUCCEEDED` implies `completed_at` |
| `payments_provider_reference_unique` (partial) | One payment per `(provider, provider_reference)` |
| `payment_attempts_unique_number` | One row per `(payment_id, attempt_number)` |
| `provider_events_unique` | One row per `(provider, provider_event_id)` — webhook dedupe |
| `idempotency_keys_unique` | One row per `(scope, key)` |
| `outbox_events.event_id UNIQUE` | One outbox row per event |

### Worker-query indexes

| Index | Serves |
| --- | --- |
| `subscriptions_next_billing_idx` (partial: not cancelling) | Renewal scan |
| `subscriptions_grace_idx` (partial: `PAST_DUE`) | Grace-expiry scan |
| `payments_in_flight_idx` (partial: `PENDING`/`PROCESSING`) | Reconciliation scan |
| `payments_retry_idx` (partial: `FAILED` with `next_retry_at`) | Retry scan |
| `outbox_events_pending_idx` (partial: `PENDING`) | Outbox claim |
| `provider_events_unprocessed_idx` | Stale-webhook inspection |

### Migrations

SQL files in `apps/backend-go/migrations` are embedded with `go:embed` and run
by `cmd/migrate` (`up`, `down`, `status`). Each migration is wrapped in
`BEGIN … COMMIT`. `migrations_test.go` checks that every migration loads and is
reversible, and that versions are contiguous from 1.

---

## 8. Core flows

### 8.1 Create a subscription

```mermaid
sequenceDiagram
    autonumber
    participant C as Client backend
    participant API as API (idempotency MW)
    participant S as subscriptions.Service
    participant P as payments.Service
    participant DB as Postgres
    participant L as Lipila

    C->>API: POST /subscriptions (Idempotency-Key: k)
    API->>DB: reserve (subscription.create, k)
    API->>S: Create
    S->>DB: lookup (subscription.provision, k) → none
    S->>S: plan active? customer ACTIVE?
    rect rgb(235,245,255)
    note over S,DB: TX 1
    S->>DB: INSERT subscription (INCOMPLETE or TRIALING)
    S->>DB: INSERT subscription_events
    S->>DB: reserve (subscription.provision, k) → sub_id
    S->>DB: INSERT outbox subscription.created
    end
    alt trialing
        S-->>API: subscription, no payment
    else paid plan
        S->>P: CreatePayment(key = k or "sub-initial:<sub_id>")
        rect rgb(235,245,255)
        note over P,DB: TX 2
        P->>DB: INSERT payment PENDING + attempt #1
        P->>DB: reserve (payment.collect, key) → pay_id
        P->>DB: INSERT outbox payment.created
        end
        P->>L: POST /v1/collections (reference = pay_id)
        L-->>P: transaction_id, status
        rect rgb(235,245,255)
        note over P,DB: TX 3
        P->>DB: attempt accepted; payment PROCESSING
        P->>DB: INSERT outbox payment.processing
        end
        S-->>API: subscription + payment_id
    end
    API->>DB: store response for (subscription.create, k)
    API-->>C: 201 {subscription, payment_id}
```

Key decisions:

- **The subscription is committed before the provider is called.** If Lipila
  times out, a record exists to retry and reconcile against; money never moves
  with nothing written down.
- **Two idempotency layers.** The HTTP middleware replays the stored response
  for an identical request. The service-level `subscription.provision` and
  `payment.collect` scopes catch the case the middleware cannot: a request
  that *failed* (so the middleware released its key) and is then retried — it
  returns the subscription/payment that already exists instead of creating a
  second one.
- If the provider call fails, the subscription stays `INCOMPLETE`, the payment
  is `FAILED` with a `next_retry_at` (for transient failures), and the client
  receives `503 payment_provider_unavailable` or `400 payment_rejected`.

### 8.2 Payment outcome — the single path

Every terminal outcome — from a webhook, from a synchronous provider response,
or from reconciliation — goes through **one function**,
`payments.Service.ApplyOutcome`. That is why duplicates are harmless.

```mermaid
flowchart TD
    WH[Webhook] --> AO
    PR[Synchronous provider response] --> AO
    RC[Reconciliation] --> AO
    AO["ApplyOutcome (one TX)"] --> LK[SELECT payment FOR UPDATE]
    LK --> T{payment terminal?}
    T -->|yes| NOOP[ignore, return OK]
    T -->|no| ST{reported status}
    ST -->|SUCCEEDED| S1[payment SUCCEEDED<br/>attempt SUCCEEDED]
    ST -->|FAILED| F1[classify failure → next_retry_at<br/>payment FAILED]
    ST -->|CANCELED / EXPIRED| C1[payment CANCELED / EXPIRED]
    ST -->|PENDING / PROCESSING| P1[payment PROCESSING]
    ST -->|UNKNOWN| U1[leave in flight for reconciliation]
    S1 & F1 & C1 & P1 --> OB[outbox payment.*]
    OB --> N{subscription payment?}
    N -->|SUCCEEDED| SS[HandlePaymentSucceeded:<br/>activate / renew / activate one-time]
    N -->|FAILED/CANCELED/EXPIRED| SF[HandlePaymentFailed:<br/>INCOMPLETE stays, else PAST_DUE + grace]
```

Because `HandlePaymentSucceeded/Failed` run in the **same transaction** as the
payment update, the payment row, its attempt, the subscription, the
subscription audit row and every outbox event commit together or not at all.

`HandlePaymentSucceeded` decides what a success means:

| Plan | Payment type | Subscription status | Result |
| --- | --- | --- | --- |
| `ONE_TIME` | any | any | `ActivateOneTime` → `ACTIVE`, no period |
| recurring | `RENEWAL` | not `INCOMPLETE` | `Renew` → period extends from old `current_period_end`; `subscription.renewed` |
| recurring | otherwise | — | `Activate` → period starts now; `subscription.activated` |

### 8.3 Webhook processing

```mermaid
sequenceDiagram
    participant L as Lipila
    participant H as Webhook handler
    participant WP as webhooks.Processor
    participant DB as Postgres

    L->>H: POST /api/v1/webhooks/lipila<br/>X-Lipila-Signature: hex(HMAC-SHA256(body))
    H->>WP: Process(raw body, signature)
    WP->>WP: VerifyWebhook — constant-time HMAC, fail closed
    alt invalid
        WP-->>L: 401 webhook_signature_invalid
    end
    WP->>WP: ParseWebhook (event_id + transaction ref required)
    rect rgb(235,245,255)
    note over WP,DB: one TX
    WP->>DB: INSERT provider_events ON CONFLICT DO NOTHING
    alt already present
        WP-->>L: 200 {duplicate: true}
    else new
        WP->>DB: ApplyOutcome(...) (see 8.2)
        WP->>DB: mark processed_at
    end
    end
    alt processing failed
        WP->>DB: mark error (outside rolled-back TX)
        WP-->>L: 5xx → provider redelivers
    end
    WP-->>L: 200 {received: true, duplicate: false}
```

Nothing is stored or acted upon until the signature verifies. A failed event is
recorded with its error so `Processor.Replay` can reprocess it (operator
action; not exposed over HTTP).

### 8.4 Renewal

```mermaid
sequenceDiagram
    participant Sch as Scheduler
    participant Q as asynq (Redis)
    participant W as Worker
    participant S as subscriptions.Service
    participant P as payments.Service

    Sch->>Q: subscription:scan_renewals (every 1m, critical)
    Q->>W: scan
    W->>S: DueForRenewal(limit) — next_billing_at <= now, not cancelling
    loop each subscription
        W->>Q: subscription:renew (TaskID "renew:<sub_id>")
    end
    Q->>W: renew
    W->>W: Redis lock "subscription-renewal:<sub_id>"
    W->>S: ProcessRenewal
    S->>S: still due? customer ACTIVE?
    S->>S: outbox subscription.renewal_due
    S->>P: CreatePayment(RENEWAL,<br/>key "sub-renewal:<sub_id>:<period_end>")
```

Three layers stop a double charge, and only the last one is load-bearing:

1. asynq `TaskID("renew:<id>")` refuses a second queued renewal.
2. The Redis lock serialises workers (a lost race is treated as success).
3. **The idempotency key is derived from the period being paid for**, so any
   retry of the same renewal collapses onto the same payment.

Trials ride the same path: a `TRIALING` subscription has
`next_billing_at = trial_end_at`, so the renewal scan charges it when the trial
ends, and success moves it to `ACTIVE`.

### 8.5 Failure, retry and grace

```mermaid
flowchart LR
    F[Payment FAILED] --> CL{failure class}
    CL -->|PERMANENT| NR[no retry]
    CL -->|TRANSIENT| BO[next_retry_at = now + backoff attempt_count]
    CL -->|UNKNOWN| UB{attempt_count < 3?}
    UB -->|yes| BO
    UB -->|no| NR
    BO --> SCAN[payment:scan_retries every 1m]
    SCAN --> RT["payment:retry (lock payment-retry:&lt;id&gt;)"]
    RT --> NEW[new payment row<br/>attempt_count+1<br/>original next_retry_at cleared]
    NEW --> COL[collect via provider]
```

- **Backoff** (`PAYMENT_RETRY_BACKOFF`): `0, 1m, 5m, 30m, 6h, 24h`. Its length
  (6) is the maximum number of attempts.
- **Classification** is owned by the adapter (`lipila.ClassifyFailure`):
  invalid account/phone/amount, declined, limit exceeded → permanent;
  timeouts, outages, rate limiting, `INSUFFICIENT_FUNDS` → transient; anything
  else → unknown (max 3 attempts).
- **A retry is a new payment record** carrying the same subscription, amount
  and type. The failed payment stays exactly as it was.
- **Grace:** the first failed renewal moves the subscription to `PAST_DUE` with
  `grace_ends_at = now + BILLING_GRACE_PERIOD` (72h). It stays entitled. A
  successful retry returns it to `ACTIVE`. The
  `subscription:expire_grace` scan (every `RECONCILE_INTERVAL`) moves
  subscriptions past their grace end to `EXPIRED`.

### 8.6 Reconciliation

Every `RECONCILE_INTERVAL` (5m), `payment:reconcile` loads up to
`OUTBOX_BATCH_SIZE` payments that are `PENDING`/`PROCESSING` and older than
`RECONCILE_MIN_AGE` (2m), and asks the owning provider via `GetTransaction`
(using `provider_reference`, falling back to our payment ID). Terminal results
are applied through `ApplyOutcome` with `source = "reconciliation"`;
non-terminal ones are left for the next pass. Each resolution increments
`reconciliation_discrepancies_total`.

---

## 9. Payment providers

### The port

```go
type PaymentProvider interface {
    Name() string
    CreateCollection(ctx, CollectionRequest) (CollectionResponse, error)
    GetTransaction(ctx, reference string) (Transaction, error)
    VerifyWebhook(ctx, payload []byte, signature string) error
    ParseWebhook(ctx, payload []byte) (WebhookEvent, error)
}
```

All types on the port are provider-neutral: `providers.Status`
(`PENDING`, `PROCESSING`, `SUCCEEDED`, `FAILED`, `CANCELED`, `EXPIRED`,
`UNKNOWN`) and `providers.Error{Code, Message, Class}` where `Class` is
`TRANSIENT | PERMANENT | UNKNOWN`.

The `Registry` holds every adapter plus a default routing target. Each payment
records the provider that executed it, so reconciliation and retries always go
back to the same provider.

### Lipila adapter (`internal/providers/lipila`)

| Concern | Behaviour |
| --- | --- |
| Collect | `POST {LIPILA_BASE_URL}/v1/collections` with amount (minor units), currency, phone, email, name, `reference = payment_id`, callback URL |
| Lookup | `GET /v1/transactions/{reference}` |
| Webhook auth | HMAC-SHA256 over raw body with `LIPILA_WEBHOOK_SECRET` (falls back to `LIPILA_SECRET`); accepts bare hex or `sha256=<hex>`; constant-time compare; **no secret → reject everything** |
| Status mapping | Many Lipila spellings mapped to neutral statuses; **unrecognised → `UNKNOWN`, never `FAILED`** |
| Failure classes | `ClassifyFailure(code)` — see §8.5 |

### Lipila stub (`cmd/lipila-stub`)

Speaks the same API and signs webhooks the same way, so development exercises
the real adapter, signature check and webhook path. Outcome is chosen by amount:

| Amount ends in | Behaviour |
| --- | --- |
| `99` | Fails transiently → retried |
| `98` | Fails permanently → not retried |
| `97` | Never confirmed → reconciliation finds it |
| other | Succeeds after `STUB_CONFIRM_DELAY` |

---

## 10. Events and the transactional outbox

### Envelope

```json
{
  "event_id": "evt_…",
  "event_type": "subscription.activated",
  "version": 1,
  "occurred_at": "2026-08-28T15:30:48.748034Z",
  "correlation_id": "cor_…",
  "aggregate_type": "subscription",
  "aggregate_id": "sub_…",
  "data": { … }
}
```

The schema of record is `shared/proto/paycore/events/v1/events.proto`; the wire
format is JSON. Additive payload changes do not bump `version`.

### Catalog

| Aggregate | Events emitted today |
| --- | --- |
| customer | `customer.created`, `customer.updated` |
| subscription | `subscription.created`, `.activated`, `.renewal_due`, `.renewed`, `.payment_failed`, `.past_due`, `.canceled`, `.expired`, `.plan_changed` |
| payment | `payment.created`, `.processing`, `.succeeded`, `.failed`, `.canceled` |

`payment.refunded` is defined in the catalog but nothing emits it yet (no refund
flow). `payment.canceled` is emitted for both `CANCELED` and `EXPIRED`
payments.

### Outbox pipeline

```mermaid
flowchart LR
    subgraph TX[Business transaction]
        W1[state change] --> W2[INSERT outbox_events PENDING]
    end
    TX -->|COMMIT| D
    D["Outbox worker (api + worker)<br/>SELECT … FOR UPDATE SKIP LOCKED<br/>batch OUTBOX_BATCH_SIZE"] --> PUB[Publish with confirm<br/>routing key = event_type]
    PUB -->|ack| OK[status PUBLISHED]
    PUB -->|nack/error| RETRY[attempts++, next_attempt_at = 5s·2ⁿ ≤ 1h]
    RETRY -->|after 10 attempts| PARK[status FAILED — manual replay]
```

- **Exchange:** durable topic exchange `RABBITMQ_EXCHANGE` (`paycore.events`).
- **Message properties:** `MessageId = event_id`, `CorrelationId`,
  `Timestamp`, headers `event_type`, `schema_version`, `aggregate_type`,
  `aggregate_id`.
- **Delivery is at least once.** If the broker confirms but the transaction
  marking the row published fails, the event is sent again. Consumers must
  deduplicate on `event_id`.
- **No ordering guarantee** across events.
- A corrupt payload is parked immediately rather than blocking the queue.

---

## 11. Background jobs

Jobs run on **asynq** (Redis-backed), so they survive deploys, crashes and
multiple replicas. Queues are weighted `critical=6, default=3, low=1`.

| Task type | Queue | Scheduled | Does | Lock |
| --- | --- | --- | --- | --- |
| `subscription:scan_renewals` | critical | every 1m | Enqueue `subscription:renew` per due subscription | — |
| `subscription:renew` | critical | on demand (TaskID `renew:<id>`, MaxRetry 5) | `ProcessRenewal` | `subscription-renewal:<id>` |
| `payment:scan_retries` | default | every 1m | Enqueue `payment:retry` per due payment | — |
| `payment:retry` | default | on demand (TaskID `retry:<id>`, MaxRetry 3) | `RetryPayment` | `payment-retry:<id>` |
| `subscription:expire_grace` | default | every `RECONCILE_INTERVAL` | Expire each `PAST_DUE` past its grace end | `subscription-expiry:<id>` |
| `payment:reconcile` | default | every `RECONCILE_INTERVAL` | `Reconciler.RunOnce` | — |
| `maintenance:clean_idempotency` | low | every 1h | Delete idempotency keys older than 24h | — |

Locks are Redis `SET NX` with a random token and a TTL (`REDIS_LOCK_TTL`,
default 5m) so a crashed worker cannot block forever; release and extend are
Lua scripts that check the token. Jobs never delete financial records.

---

## 12. Correctness guarantees

These are the rules the codebase enforces (DOCUMENTATION §40), and where each
one is enforced.

| # | Rule | Enforced by |
| --- | --- | --- |
| 1 | Money is never a float | `money.Money`; `BIGINT` + `CHAR(3)` columns |
| 2 | Entitlement follows a confirmed payment | Subscriptions start `INCOMPLETE`; only `ApplyOutcome` activates; the API has no "mark paid" endpoint |
| 3 | Externally retried operations are idempotent | `UNIQUE(provider, provider_event_id)`, `UNIQUE(scope, key)`, derived renewal keys |
| 4 | State changes go through the domain | Transition tables in `status.go`; repositories persist entities, never raw statuses |
| 5 | Critical writes are one transaction | `TxManager.InTx` joins payment, attempt, subscription, audit and outbox writes |
| 6 | Events go through the outbox | Services depend on `EventRecorder` (outbox), never on the broker |
| 7 | Financial records are append-only | Attempts accumulate; terminal payments ignored by `ApplyOutcome`; retries create new rows |
| 8 | Provider specifics stay in the adapter | `providers.PaymentProvider` port; neutral statuses and error classes |
| 9 | Webhooks verify before acting | `VerifyWebhook` runs before anything is stored |
| 10 | Unknown ≠ failed | Unrecognised provider status → `UNKNOWN` → left for reconciliation |

### Failure scenarios

| Scenario | Outcome |
| --- | --- |
| Lipila down during create | Payment `FAILED` (transient) with `next_retry_at`; subscription `INCOMPLETE`; client gets 503 and may retry with the same key |
| Webhook delivered twice | Second insert conflicts on `provider_events`; 200 `duplicate: true`; nothing applied |
| Webhook arrives before API response | `ApplyOutcome` locks the payment row; whichever lands second sees the state the first left |
| Webhook lost | Reconciliation finds the payment after `RECONCILE_MIN_AGE` |
| DB fails mid-webhook | Transaction rolls back; 5xx; provider redelivers; event marked with error |
| RabbitMQ down | Events wait in `outbox_events`; drained with backoff when the broker returns |
| Worker crash | asynq re-delivers the task; Redis lock expires after its TTL |
| Two renewal workers | Lock + derived idempotency key → one payment |

---

## 13. Security

| Area | Implementation |
| --- | --- |
| **API authentication** | `X-Api-Key` (SHA-256 digest compared in constant time against every configured key) **or** `Authorization: Bearer <JWT>` (RS256/RS512/ES256/EdDSA; `exp` required; `iss`/`aud` checked when configured) |
| **Authorization** | Per-route scopes (`customers:read`, `payments:write`, …). JWT `scope` claim (space-separated string or array). API keys currently receive `*` |
| **Webhook authentication** | Provider signature only; webhooks sit outside the authenticated route tree and the rate limiter |
| **Secrets** | Environment only; `.env` is git-ignored; API keys stored as digests; `config.Redacted()` is what gets logged |
| **Input** | 1 MiB body cap; unknown JSON fields rejected; `Content-Type` must be JSON |
| **Responses** | `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Cache-Control: no-store`; internal error details never returned |
| **Rate limiting** | Fixed window per client IP (`HTTP_RATE_LIMIT_PER_MINUTE`, 600), in-memory per replica |
| **CORS** | None, deliberately: the API is not for browsers |
| **Boundary** | API keys are full-access; they must live on the integrating backend, never on a device |

---

## 14. Observability

**Correlation.** Every request gets `X-Request-Id` and `X-Correlation-Id`
(adopted from the caller when present). Both flow into every log line, every
error body (`request_id`) and every outbox envelope (`correlation_id`), and
asynq handlers restore the correlation ID for background work.

**Logs.** `log/slog` — text in development, JSON elsewhere — with `service`,
`version`, `env`, `request_id`, `correlation_id` and `trace_id`.

**Traces.** OpenTelemetry; `otelhttp` creates the server span. Exported via OTLP
to `OTEL_EXPORTER_OTLP_ENDPOINT` with `OTEL_TRACE_SAMPLE_RATIO`. Leaving the
endpoint empty disables export.

**Metrics** (OpenTelemetry instruments):

| Metric | Type |
| --- | --- |
| `payments_created_total`, `payments_succeeded_total`, `payments_failed_total` | counter |
| `payment_processing_duration` | histogram (s) |
| `webhooks_received_total`, `webhooks_duplicate_total`, `webhooks_failed_total` | counter |
| `subscription_renewals_total`, `subscription_renewals_failed_total` | counter |
| `provider_request_duration` | histogram (s) |
| `provider_errors_total` | counter |
| `outbox_events_pending_total`, `outbox_events_published_total` | counter |
| `job_failures_total` | counter |
| `reconciliation_discrepancies_total` | counter |

**Health.** `/healthz` is liveness (always 200). `/readyz` pings Postgres,
Redis and RabbitMQ with a 3s budget and returns 503 `degraded` with per-check
results if any fail.

---

## 15. Known gaps and divergences

Things worth knowing before designing around the current implementation.

### Behavioural gaps

| Gap | Effect | Where |
| --- | --- | --- |
| **Scheduled cancellations never finalise.** No job moves a `cancel_at_period_end` subscription to `CANCELED` when its period ends. | Status stays `ACTIVE` and `entitled: true` after the paid period. Consumers should treat `cancel_at_period_end && current_period_end < now` as not entitled until this is fixed. | `subscriptions/services`, `jobs` |
| **Retries create a new payment ID.** | Polling the `payment_id` returned by `POST /subscriptions` shows `FAILED` even if a later retry succeeds. Track subscription status or events, or list `/customers/{id}/payments`. `/payments/{id}/attempts` shows only that row's attempt. | `payments/services.RetryPayment` |
| **Idempotent replay of a failed subscription create omits `payment_id`.** | A retry with the same key after a provider error returns the subscription without the payment ID. | `subscriptions/services.Create` |
| **No refunds.** | `REFUNDED` statuses, `ScopeRefundCreate`, the `ref_` prefix and `payment.refunded` exist; no endpoint or flow uses them. | — |
| **No outbound webhooks.** | Integrators must consume RabbitMQ or poll. | — |
| **API keys are all-or-nothing.** | Every API key gets scope `*`. | `httpx/auth.go` |
| **Free plans cannot activate.** Plans allow `amount: 0`, but payments require `amount > 0`. | Subscribing to a free plan without a trial creates an `INCOMPLETE` subscription and fails with `payment_amount_invalid`. | `billing/domain`, `payments/domain` |
| **Plan changes emit no events and plans have no idempotency.** | `POST /plans` retried twice creates two plans. | `billing` |
| **Reserved statuses unreachable.** | `PAUSED`, `UNPAID`, `SUSPENDED` cannot be entered. | `subscriptions/domain` |
| **Webhook replay is code-only.** | `Processor.Replay` exists with no HTTP or CLI entry point. | `webhooks/services` |
| **Rate limiter is per replica.** | Effective limit is N × configured with N API replicas. | `httpx/middleware.go` |

### Divergences from DOCUMENTATION.md

| Spec says | Implementation does | Why |
| --- | --- | --- |
| pgx + **sqlc** | pgx with hand-written SQL in `adapters/postgres` | Keeps `FOR UPDATE`, `SKIP LOCKED`, `ON CONFLICT` visible next to the code that relies on them; sqlc is a mechanical later change |
| BullMQ / generic Redis jobs | asynq | Go-native equivalent |
| A payment has many attempts | A retry creates a new payment row (each with its own attempt) | Keeps terminal records immutable; see gap above |
| Separate webhook/reconciliation worker deployments | One worker process runs all task types | Can be split by queue later |

### Minor code-level notes

- `payments/services/retry.go` imports `providers/lipila` to call
  `ClassifyFailure` — the one place outside the adapter that names Lipila.
  Moving classification onto the port (e.g. `ClassifyFailure(code)` on
  `PaymentProvider`) would close it.
- List endpoints treat `limit > 100` as the default (50) rather than clamping
  to 100.

---

## 16. Build, test and deploy

### Bazel

Bazel 9 (bzlmod) builds the whole repository: Go binaries (`rules_go` +
Gazelle-generated BUILD files), protobuf (`rules_proto`), and container images
(`rules_oci`, daemonless and reproducible). Go and protobuf are hermetic; the
JavaScript targets shell out to the bun version pinned in `.bun-version`,
because there is no bun ruleset in the BCR yet.

```bash
bazel build //...                                 # everything
bazel test //...                                  # unit tests
bazel run //apps/backend-go/docker:api_load       # load image into Docker
bazel run //apps/backend-go/docker:api_push       # publish image
```

`go.work` and `MODULE.bazel` read the same `go.mod`, so `go build`/`go test`
also work for a fast inner loop (`make go-build`, `make go-test`).

### Tests

| Layer | Location | Covers |
| --- | --- | --- |
| Unit | `*_test.go` beside the code | State machines, interval arithmetic, money, retry policy, webhook signatures, config, middleware, migrations pairing |
| Integration | `tests/integration` (`-tags integration`) | Activation on confirmed payment; duplicate webhook is a no-op; unverified webhook rejected; failed renewal → `PAST_DUE` with grace; failed first payment stays `INCOMPLETE`; retry after outage returns the same subscription |

Integration tests truncate every table and refuse to run unless
`TEST_DATABASE_URL` names a database ending in `_test`.

### CI (`.github/workflows/ci.yml`)

| Job | Runs |
| --- | --- |
| `build` | `bazel build` + `bazel test` (`--config=ci`) |
| `lint` | `gofmt`, `go vet`, Buildifier, Gazelle drift check |
| `integration` | Go integration tests against Postgres/Redis/RabbitMQ service containers |
| `images` | Builds `api_image`, `worker_image`, `migrate_image` |

### Local development

```bash
make setup        # .env, docker compose up, migrate
make run-stub     # Lipila stand-in on :9095
make run-api      # :8080
make run-worker   # jobs, scheduler, outbox, probes on :9090
```

Postgres is published on host port **5467**. RabbitMQ's management UI is on
`:15672`. `docker compose --profile app up -d` runs migrate, api and worker in
containers too.

---

## 17. Configuration reference

All configuration comes from environment variables (`.env.example` documents
defaults).

| Group | Variables |
| --- | --- |
| App | `APP_ENV` (`development`/`staging`/`production`/`test`), `APP_NAME`, `APP_VERSION`, `LOG_LEVEL` |
| HTTP | `HTTP_PORT`, `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT` (also the handler timeout), `HTTP_IDLE_TIMEOUT`, `HTTP_SHUTDOWN_TIMEOUT`, `HTTP_RATE_LIMIT_PER_MINUTE` |
| Postgres | `DATABASE_URL`, `DATABASE_MAX_CONNS`, `DATABASE_MIN_CONNS`, `DATABASE_STATEMENT_TIMEOUT`, `TEST_DATABASE_URL` |
| Redis | `REDIS_URL`, `REDIS_LOCK_TTL` |
| RabbitMQ | `RABBITMQ_URL`, `RABBITMQ_EXCHANGE`, `RABBITMQ_PUBLISH_TIMEOUT` |
| Lipila | `LIPILA_BASE_URL`, `LIPILA_API_KEY`, `LIPILA_SECRET`, `LIPILA_WEBHOOK_SECRET`, `LIPILA_TIMEOUT`, `LIPILA_CALLBACK_URL` |
| Stub | `STUB_PORT`, `STUB_CONFIRM_DELAY` |
| Auth | `JWT_ISSUER`, `JWT_AUDIENCE`, `JWT_PUBLIC_KEY` (PEM, `\n`-escaped), `API_KEYS` (`name=sha256hex,…`) |
| Jobs | `JOBS_CONCURRENCY`, `JOBS_QUEUES`, `OUTBOX_POLL_INTERVAL`, `OUTBOX_BATCH_SIZE`, `RECONCILE_INTERVAL`, `RECONCILE_MIN_AGE` |
| Billing | `BILLING_GRACE_PERIOD`, `BILLING_DEFAULT_CURRENCY`, `PAYMENT_RETRY_BACKOFF` |
| Observability | `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_TRACE_SAMPLE_RATIO`, `METRICS_ENABLED`, `METRICS_PORT` |

---

## 18. Client applications

None of the client apps call the paycore API directly, by design: an API key is
a full-access credential and must stay on a server.

| App | Stack | State |
| --- | --- | --- |
| `apps/web-client` | Next.js 16 (App Router), React 19, Tailwind 4, shadcn/ui, Motion | Marketing/landing page: hero, how it works, packages, merchants, developers, guarantees, FAQ |
| `apps/mobile-app` | Expo 57, expo-router (typed routes), React Native 0.86 | Template app with an onboarding flow and persisted storage hooks |
| `apps/Paycore` | SwiftUI, Observation (`@Observable`) | iOS client modelled on the API's shapes (customer, plans, subscriptions, payments) using `SampleData`; `PaycoreStore.load*` are the seams where calls to *your* backend go |

Run them with `bazel run //apps/web-client:dev`, `bazel run
//apps/mobile-app:start`, or open `apps/Paycore/Paycore.xcodeproj` in Xcode.

---

## 19. Extending the system

### Add a payment provider

1. Create `internal/providers/<name>/` implementing `providers.PaymentProvider`
   (neutral statuses, classified `providers.Error`s, fail-closed webhook
   verification).
2. Register it in `internal/app/app.go`:
   ```go
   c.Providers = providers.NewRegistry(lipila.NewProvider(...), newprovider.NewProvider(...))
   ```
3. Add a webhook route in `webhooks/adapters/http/handler.go`:
   `r.Post("/<name>", h.handle(<name>.Name, "<Signature-Header>"))`.
4. Add its failure codes to `classifyFor` in `payments/services/retry.go`
   (or, better, move classification onto the port).

Existing payments keep reconciling against their original provider.

### Add a bounded context

Create `internal/<context>/{domain,ports,services,adapters}`, depend on other
contexts only through ports declared in your own `ports/`, write the
translations in `internal/app/adapters.go`, record events through
`EventRecorder`, and mount routes in `app/router.go`.

### Add an event type

Add the constant in `internal/events/catalog.go`, mirror it in
`shared/proto/paycore/events/v1/events.proto`, and record it inside the same
transaction as the state change that causes it.

### Add a migration

Add `NNNN_name.up.sql` and `NNNN_name.down.sql` to
`apps/backend-go/migrations`, wrapped in `BEGIN … COMMIT`, then `make migrate`.

### Extract a context into its own service

Because contexts already communicate through ports, extraction means replacing
the in-process adapter in `app/adapters.go` with a network client (REST/gRPC
against the proto contracts) and moving the context's tables. Do it when there
is an operational reason, not before.

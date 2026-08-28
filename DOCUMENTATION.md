# Payment & Subscription Microservice

## 1. Overview

This service is the foundation of a future fintech/payment platform. It
is designed to begin with recurring subscriptions and Lipila payment
processing while remaining extensible toward a Stripe/Dodo
Payments-style financial infrastructure platform.

The service is implemented in **Go** and follows a domain-oriented,
event-driven architecture.

### Primary goals

-   Manage subscription plans and subscription lifecycles.
-   Initiate and track payments through Lipila.
-   Process and verify Lipila webhooks.
-   Support recurring billing and payment retries.
-   Maintain an auditable payment history.
-   Publish domain events for other platform services.
-   Provide idempotent payment and webhook processing.
-   Support future payment providers without coupling the core domain to
    Lipila.
-   Provide a foundation for future billing, ledger, risk, payout, and
    financial infrastructure services.

### Non-goals for the first version

The initial service will not attempt to implement:

-   A complete general ledger.
-   Card issuing.
-   Banking/KYC infrastructure.
-   Fraud/ML infrastructure.
-   Multi-provider payment orchestration.
-   Tax calculation.
-   Foreign exchange.
-   Complex marketplace payouts.

These can be introduced as separate bounded contexts/services as the
platform grows.

------------------------------------------------------------------------

# 2. Architecture

``` text
                         API Gateway
                              |
                    +---------+---------+
                    |                   |
                    v                   v
              Subscription         Payment API
                 Domain                 |
                    |                   v
                    |             Payment Domain
                    |                   |
                    +---------+---------+
                              |
                        PostgreSQL
                              |
                 +------------+------------+
                 |                         |
               Redis                   RabbitMQ
                 |                         |
           BullMQ / Locks             Domain Events
                                           |
                       +-------------------+------------------+
                       |                   |                  |
                       v                   v                  v
                  Notification         Analytics        Future Services


                         Payment Service
                              |
                         Provider Port
                              |
                              v
                         Lipila Adapter
                              |
                              v
                            Lipila
                              |
                              | Webhook
                              v
                       Webhook Endpoint
                              |
                              v
                       Payment Service
```

## Architectural principles

1.  **Domain first** --- core business logic must not depend directly on
    Lipila.
2.  **Provider abstraction** --- Lipila is a payment-provider adapter.
3.  **PostgreSQL is the source of truth** for subscription and payment
    records.
4.  **Events are asynchronous** where immediate consistency is not
    required.
5.  **All externally retried operations are idempotent.**
6.  **Financial records are auditable and never silently overwritten.**
7.  **Services communicate through language-neutral contracts.**
8.  **The architecture must remain polyglot-compatible.**

------------------------------------------------------------------------

# 3. Technology Stack

  -----------------------------------------------------------------------
  Component               Technology              Purpose
  ----------------------- ----------------------- -----------------------
  Language                Go                      Core service
                                                  implementation

  HTTP                    Go HTTP stack / Gin or  REST API and webhooks
                          Chi                     

  Database                PostgreSQL              Durable transactional
                                                  state

  Database access         pgx + sqlc              Type-safe SQL and
                                                  predictable queries

  Cache                   Redis                   Locks, idempotency and
                                                  ephemeral state

  Job queue               Asynq or equivalent     Scheduled/background
                          Redis-backed worker     work
                          system                  

  Message broker          RabbitMQ initially      Domain events and
                                                  asynchronous
                                                  communication

  Serialization           JSON externally,        Language-neutral
                          Protobuf internally     contracts
                          where appropriate       

  API contract            OpenAPI                 External API contract

  Containers              Docker                  Deployment

  Observability           OpenTelemetry           Traces, metrics and
                                                  logs

  Logging                 Structured JSON logs    Production diagnostics

  Testing                 Go test + integration   Quality assurance
                          tests                   

  CI/CD                   GitHub Actions          Build, test and
                                                  deployment automation
  -----------------------------------------------------------------------

### Database access recommendation

Use **pgx + sqlc** rather than making the ORM the center of the
architecture.

The payment system needs explicit control over:

-   transactions
-   locking
-   unique constraints
-   isolation
-   SQL queries
-   indexes
-   financial consistency

------------------------------------------------------------------------

# 4. Service Boundaries

The initial deployment may be one Go application, but the internal code
should already have clear bounded contexts.

``` text
internal/
├── payments/
├── subscriptions/
├── billing/
├── customers/
├── webhooks/
├── providers/
│   └── lipila/
├── events/
├── idempotency/
├── jobs/
├── reconciliation/
└── infrastructure/
```

Do not split every package into a separate network microservice
immediately.

A logical boundary should become a physical microservice only when there
is a clear operational or scaling reason.

------------------------------------------------------------------------

# 5. Core Domains

## 5.1 Customers

Represents a customer who can own subscriptions and make payments.

Example:

``` text
Customer
--------
id
external_user_id
email
phone
country
currency
status
created_at
updated_at
```

The service should not become the primary identity service.
`external_user_id` should reference the identity/customer platform.

------------------------------------------------------------------------

## 5.2 Plans

A plan defines what a customer subscribes to.

``` text
Plan
----
id
name
description
amount
currency
billing_interval
billing_interval_count
trial_days
active
created_at
updated_at
```

Examples:

``` text
Basic      K150 / month
Standard   K250 / month
Premium    K300 / month
```

Amounts must be represented using integer minor units where applicable.

Never use floating-point values for money.

Bad:

``` go
amount := 250.50
```

Preferred:

``` go
amountMinor := int64(25050)
```

------------------------------------------------------------------------

# 6. Subscription Model

A subscription represents the customer's agreement to receive a plan and
its associated entitlements.

``` text
Subscription
------------
id
customer_id
plan_id
status

started_at
current_period_start
current_period_end
next_billing_at

cancel_at_period_end
canceled_at

created_at
updated_at
```

## Subscription states

Initial state machine:

``` text
INCOMPLETE
    |
    v
ACTIVE <--------+
    |            |
    v            |
PAST_DUE -------+
    |
    v
CANCELED

TRIALING -> ACTIVE
TRIALING -> CANCELED
```

Potential future states:

``` text
PAUSED
EXPIRED
UNPAID
SUSPENDED
```

State transitions must be explicit and validated.

Do not allow arbitrary updates such as:

``` sql
UPDATE subscriptions SET status = 'ACTIVE'
```

without applying the domain transition rules.

------------------------------------------------------------------------

# 7. Billing Lifecycle

A normal monthly subscription lifecycle:

``` text
Customer selects plan
        |
        v
Create subscription
        |
        v
Create payment request
        |
        v
Lipila collection
        |
        +------ payment failed ------> PAST_DUE
        |
        v
Payment successful
        |
        v
Activate subscription
        |
        v
Current billing period
        |
        v
Renewal due
        |
        v
Create renewal payment
        |
        +------ failed ------> Retry / Grace Period
        |
        v
Payment successful
        |
        v
Extend billing period
        |
        v
Publish subscription.renewed
```

The payment provider confirms payment status. The subscription service
decides what that payment means for subscription state.

------------------------------------------------------------------------

# 8. Payment Domain

A payment should be modeled independently from a subscription.

``` text
Payment
-------
id
customer_id
subscription_id
amount
currency
status
payment_type
provider
provider_reference
created_at
completed_at
failed_at
```

## Payment statuses

``` text
PENDING
PROCESSING
SUCCEEDED
FAILED
CANCELED
EXPIRED
REFUNDED
PARTIALLY_REFUNDED
```

## Payment types

``` text
INITIAL_SUBSCRIPTION
RENEWAL
ONE_TIME
UPGRADE
DOWNGRADE
MANUAL
```

------------------------------------------------------------------------

# 9. Payment Attempts

A payment can have multiple attempts.

``` text
Payment
  |
  +-- Attempt 1 -> FAILED
  |
  +-- Attempt 2 -> FAILED
  |
  +-- Attempt 3 -> SUCCEEDED
```

Model attempts separately:

``` text
PaymentAttempt
--------------
id
payment_id
attempt_number
provider
provider_reference
status
failure_code
failure_message
requested_at
completed_at
```

This is required for reliable retries and financial auditing.

------------------------------------------------------------------------

# 10. Lipila Integration

Lipila is the initial payment provider.

The core application must not contain Lipila-specific logic throughout
the codebase.

Use a provider interface:

``` go
type PaymentProvider interface {
    CreateCollection(ctx context.Context, request CollectionRequest) (CollectionResponse, error)
    GetTransaction(ctx context.Context, reference string) (Transaction, error)
    VerifyWebhook(ctx context.Context, payload []byte, signature string) error
}
```

The concrete implementation:

``` text
PaymentProvider
      |
      +---- LipilaProvider
      |
      +---- FutureProvider
      |
      +---- FutureProvider
```

The business domain should depend on `PaymentProvider`, not
`LipilaProvider`.

------------------------------------------------------------------------

# 11. Lipila Webhooks

Webhook processing is a critical part of the payment system.

Flow:

``` text
Lipila
   |
   | webhook
   v
POST /webhooks/lipila
   |
   v
Authenticate / Verify
   |
   v
Extract provider event/reference
   |
   v
Check idempotency
   |
   +---- already processed ---> return success
   |
   v
Begin DB transaction
   |
   +--> update payment
   +--> create payment event
   +--> update subscription where appropriate
   |
   v
Commit
   |
   v
Publish domain event
```

Never perform non-idempotent business operations simply because a
webhook was received.

------------------------------------------------------------------------

# 12. Idempotency

Idempotency is mandatory for:

-   payment creation
-   subscription creation
-   webhook processing
-   renewal processing
-   refund operations
-   provider callbacks
-   message consumers

## Idempotency table

``` text
idempotency_keys
----------------
id
key
scope
request_hash
response_status
response_body
created_at
expires_at
```

The combination of:

``` text
scope + key
```

should be unique.

Example:

``` text
scope = payment.create
key   = req_01JXYZ...
```

Repeated requests with the same key must return the original result
rather than creating another payment.

------------------------------------------------------------------------

# 13. Provider Event Deduplication

Provider events should have a unique provider identifier.

``` text
provider_events
---------------
id
provider
provider_event_id
event_type
payload
received_at
processed_at
```

Constraint:

``` sql
UNIQUE(provider, provider_event_id)
```

This protects against duplicate webhooks.

------------------------------------------------------------------------

# 14. Transactions and Consistency

Critical state transitions must occur inside PostgreSQL transactions.

Example:

``` text
Payment succeeded
       |
       v
BEGIN
       |
       +--> update payment
       |
       +--> create payment event
       |
       +--> update subscription
       |
       +--> create subscription event
       |
COMMIT
```

If any operation fails:

``` text
ROLLBACK
```

Do not update the payment and subscription independently without a
consistency strategy.

------------------------------------------------------------------------

# 15. Event-Driven Architecture

Publish domain events through RabbitMQ.

Initial event catalog:

``` text
payment.created
payment.processing
payment.succeeded
payment.failed
payment.canceled
payment.refunded

subscription.created
subscription.activated
subscription.renewal_due
subscription.renewed
subscription.payment_failed
subscription.past_due
subscription.canceled
subscription.expired

customer.created
customer.updated
```

Example event:

``` json
{
  "event_id": "evt_123",
  "event_type": "payment.succeeded",
  "version": 1,
  "occurred_at": "2026-08-28T10:00:00Z",
  "data": {
    "payment_id": "pay_123",
    "customer_id": "cus_123",
    "subscription_id": "sub_123",
    "amount": 25000,
    "currency": "ZMW"
  }
}
```

Every event must have:

-   event ID
-   event type
-   schema version
-   timestamp
-   correlation ID
-   payload

------------------------------------------------------------------------

# 16. Outbox Pattern

Do not publish RabbitMQ events directly inside a database transaction
and assume both systems succeed.

Use a transactional outbox.

``` text
BEGIN
   |
   +--> update payment
   |
   +--> insert outbox event
   |
COMMIT
   |
   v
Outbox Worker
   |
   v
RabbitMQ
```

Database:

``` text
outbox_events
-------------
id
event_type
aggregate_type
aggregate_id
payload
status
created_at
published_at
```

This prevents the failure scenario:

``` text
Database updated
      |
      X
RabbitMQ publish failed
```

without leaving a recoverable event.

------------------------------------------------------------------------

# 17. Recurring Billing Jobs

Use background workers for:

-   renewal scheduling
-   payment retries
-   trial expiration
-   subscription expiration
-   grace-period expiration
-   reconciliation
-   webhook retry
-   notification triggers

Example:

``` text
next_billing_at
      |
      v
Renewal Worker
      |
      v
Create Payment
      |
      v
Lipila
```

Do not rely on one application process running an in-memory timer.

Jobs must survive:

-   deployments
-   crashes
-   restarts
-   multiple replicas

------------------------------------------------------------------------

# 18. Distributed Locks

Renewals must be protected against duplicate workers.

Example lock:

``` text
subscription-renewal:{subscription_id}
```

Flow:

``` text
Worker A ---> acquire lock ---> SUCCESS
Worker B ---> acquire lock ---> DENIED

Worker A processes renewal
Worker B exits
```

Locks should have expiration/lease behavior so crashed workers do not
permanently block processing.

------------------------------------------------------------------------

# 19. Retry Strategy

Retries must use exponential backoff.

Example:

``` text
Attempt 1 -> immediately
Attempt 2 -> +1 minute
Attempt 3 -> +5 minutes
Attempt 4 -> +30 minutes
Attempt 5 -> +6 hours
Attempt 6 -> +24 hours
```

The exact policy will be configurable.

Do not retry permanent failures indefinitely.

Classify failures:

``` text
Transient
Permanent
Unknown
```

Examples of transient failures:

-   timeout
-   temporary provider outage
-   network failure

Examples of permanent failures:

-   invalid customer information
-   invalid request
-   unsupported operation

------------------------------------------------------------------------

# 20. Grace Periods

A failed renewal should not necessarily immediately cancel the
subscription.

Example:

``` text
Renewal date
    |
    v
Payment failed
    |
    v
PAST_DUE
    |
    | grace period
    v
Retry payment
    |
    +---- success ---> ACTIVE
    |
    +---- failure ---> retry
                         |
                         v
                    subscription
                       canceled
```

Grace-period length should be configurable by plan or platform policy.

------------------------------------------------------------------------

# 21. Reconciliation

Never assume webhooks are the only source of truth.

Create reconciliation jobs that periodically compare:

``` text
Internal payment records
        vs
Lipila transaction state
```

Example:

``` text
Every N minutes
      |
      v
Find PROCESSING payments
      |
      v
Query Lipila
      |
      +--> SUCCEEDED
      |
      +--> FAILED
      |
      +--> STILL PROCESSING
```

This protects against:

-   lost webhooks
-   network failures
-   temporary application downtime
-   webhook delivery problems

------------------------------------------------------------------------

# 22. API Design

External APIs should be RESTful and versioned.

Base:

``` text
/api/v1
```

## Plans

``` http
GET    /api/v1/plans
GET    /api/v1/plans/:id
POST   /api/v1/plans
PATCH  /api/v1/plans/:id
```

## Subscriptions

``` http
POST   /api/v1/subscriptions
GET    /api/v1/subscriptions/:id
GET    /api/v1/customers/:id/subscriptions
POST   /api/v1/subscriptions/:id/cancel
POST   /api/v1/subscriptions/:id/reactivate
POST   /api/v1/subscriptions/:id/change-plan
```

## Payments

``` http
POST   /api/v1/payments
GET    /api/v1/payments/:id
GET    /api/v1/payments/:id/attempts
```

## Webhooks

``` http
POST /api/v1/webhooks/lipila
```

Webhook endpoints must not use normal user authentication.

They must use provider-specific verification mechanisms.

------------------------------------------------------------------------

# 23. Authentication and Authorization

The service should support:

### User/API authentication

-   JWT or service credentials
-   API keys for platform clients
-   role-based authorization where required

### Service-to-service authentication

Preferred future model:

``` text
API Gateway
     |
     | authenticated service request
     v
Payment Service
```

Services should not trust arbitrary internal network traffic.

------------------------------------------------------------------------

# 24. Money Handling

Never use floating point for financial amounts.

Use:

``` go
type Money struct {
    Amount   int64
    Currency string
}
```

Example:

``` text
25000 ZMW minor units
```

Currency must always be stored with the amount.

Never store:

``` text
amount = 250
```

without knowing:

``` text
currency = ZMW
```

------------------------------------------------------------------------

# 25. Auditability

Financial state changes must be traceable.

Record:

-   who initiated the operation
-   what changed
-   when it changed
-   previous state
-   new state
-   provider reference
-   request/correlation ID
-   event ID

Example:

``` text
subscription_events
-------------------
id
subscription_id
event_type
previous_status
new_status
metadata
created_at
```

Never delete financial records merely because they are old.

Use retention and archival policies instead.

------------------------------------------------------------------------

# 26. Observability

Every request should have:

``` text
request_id
correlation_id
trace_id
```

Metrics should include:

``` text
payments_created_total
payments_succeeded_total
payments_failed_total

payment_processing_duration

webhooks_received_total
webhooks_duplicate_total
webhooks_failed_total

subscription_renewals_total
subscription_renewals_failed_total

provider_request_duration
provider_errors_total

queue_depth
job_failures_total
```

Important dashboards:

1.  Payment success rate.
2.  Lipila API latency.
3.  Webhook processing failures.
4.  Subscription renewal success rate.
5.  Payment retry volume.
6.  Reconciliation discrepancies.
7.  Queue depth.
8.  Database performance.

------------------------------------------------------------------------

# 27. Security

Minimum requirements:

-   TLS everywhere.
-   Secrets stored outside source control.
-   Encrypt sensitive data at rest where required.
-   Verify webhook authenticity.
-   Validate all external input.
-   Apply request rate limits.
-   Avoid logging sensitive payment information.
-   Use least-privilege database credentials.
-   Rotate API credentials.
-   Maintain audit logs.
-   Separate production and non-production environments.

Never log:

``` text
API secrets
authentication tokens
private keys
full sensitive payment credentials
```

------------------------------------------------------------------------

# 28. Database Strategy

The initial system can use PostgreSQL.

Recommended indexes include:

``` text
subscriptions.customer_id
subscriptions.status
subscriptions.next_billing_at

payments.customer_id
payments.subscription_id
payments.status
payments.provider_reference

payment_attempts.payment_id

provider_events.provider_event_id
outbox_events.status
outbox_events.created_at
```

Use unique constraints aggressively for business invariants.

Examples:

``` text
UNIQUE(provider, provider_reference)
UNIQUE(provider, provider_event_id)
UNIQUE(scope, idempotency_key)
```

------------------------------------------------------------------------

# 29. Deployment

Initial deployment:

``` text
                    Load Balancer
                         |
                 +-------+-------+
                 |               |
                 v               v
             Go API #1       Go API #2
                 |               |
                 +-------+-------+
                         |
                    PostgreSQL
                         |
              +----------+----------+
              |                     |
            Redis               RabbitMQ
```

Workers should be independently scalable:

``` text
API replicas
Worker replicas
Webhook workers
Reconciliation workers
```

The API and workers may use the same Go codebase initially while being
deployed as separate processes/containers.

------------------------------------------------------------------------

# 30. Container Structure

Example:

``` text
docker/
├── api.Dockerfile
├── worker.Dockerfile
└── migrate.Dockerfile
```

Production components:

``` text
payment-api
payment-worker
payment-webhook-worker
payment-reconciliation-worker
postgres
redis
rabbitmq
```

Managed infrastructure should be preferred as the platform grows.

------------------------------------------------------------------------

# 31. Recommended Go Project Structure

``` text
payment-platform/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── migrate/
│       └── main.go
│
├── internal/
│   ├── payments/
│   ├── subscriptions/
│   ├── billing/
│   ├── customers/
│   ├── webhooks/
│   ├── providers/
│   │   └── lipila/
│   ├── reconciliation/
│   ├── idempotency/
│   ├── events/
│   ├── jobs/
│   └── infrastructure/
│       ├── postgres/
│       ├── redis/
│       ├── rabbitmq/
│       └── observability/
│
├── api/
│   └── openapi/
│
├── proto/
│
├── migrations/
│
├── configs/
│
├── tests/
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── DOCUMENTATION.md
```

------------------------------------------------------------------------

# 32. Polyglot Architecture

Go is the initial core language, but the platform must not become
Go-dependent.

Use language-neutral contracts:

``` text
                    Domain Contracts
                          |
             +------------+------------+
             |            |            |
            Go          Java        Python
             |            |            |
             +------------+------------+
                          |
                    Event Platform
```

Use:

-   REST/OpenAPI for external APIs.
-   Protobuf/gRPC for internal synchronous APIs where appropriate.
-   Versioned JSON/Protobuf events for asynchronous communication.

A future service can therefore be written in:

``` text
Go
Java
Rust
Python
TypeScript
Kotlin
```

without requiring changes to unrelated services.

------------------------------------------------------------------------

# 33. Future Service Roadmap

The initial payment/subscription service should eventually evolve into
separate domains.

## Stage 1

``` text
Payments
Subscriptions
Customers
Lipila
Webhooks
```

## Stage 2

``` text
Billing
Invoices
Entitlements
Refunds
Reconciliation
Notifications
```

## Stage 3

``` text
Ledger
Balances
Payouts
Merchant Accounts
Payment Methods
Risk
Fraud
```

## Stage 4

``` text
Multi-provider routing
FX
Tax
Marketplace payments
Developer platform
Embedded payments
Financial accounts
```

Potential future architecture:

``` text
                         Platform
                            |
       +--------------------+--------------------+
       |                    |                    |
       v                    v                    v
   Payments              Billing              Identity
       |                    |                    |
       v                    v                    v
   Providers            Invoices             Customers
       |
 +-----+-------+----------------+
 |             |                |
 v             v                v
Lipila      Provider B       Provider C

       +------------------------+
       |
       v
     Ledger
       |
 +-----+---------+----------+
 |               |          |
 v               v          v
Balances       Payouts     Reconciliation

       |
       v
      Risk
       |
       v
     Fraud
```

------------------------------------------------------------------------

# 34. Provider Abstraction

The first provider is Lipila.

The long-term design should support:

``` text
PaymentProvider
     |
     +-- Lipila
     +-- Provider B
     +-- Provider C
     +-- Card Processor
     +-- Bank Transfer Provider
```

Provider-specific details must remain inside provider adapters.

Do not expose Lipila-specific types to the subscription domain.

Bad:

``` go
subscription.LipilaTransaction
```

Preferred:

``` go
payment.Payment
payment.ProviderReference
payment.PaymentStatus
```

------------------------------------------------------------------------

# 35. Testing Strategy

## Unit tests

Test:

-   subscription state transitions
-   billing-period calculations
-   retry policy
-   idempotency behavior
-   payment state transitions
-   provider error classification

## Integration tests

Test against:

-   PostgreSQL
-   Redis
-   RabbitMQ

## Provider tests

Use mocked/sandbox Lipila interactions where available.

Test:

``` text
successful payment
failed payment
duplicate webhook
invalid webhook
timeout
provider error
delayed payment
unknown payment status
```

## End-to-end tests

Example:

``` text
Create customer
    |
Create subscription
    |
Create Lipila collection
    |
Receive webhook
    |
Process payment
    |
Activate subscription
    |
Advance billing period
    |
Renew
    |
Receive renewal webhook
    |
Extend subscription
```

------------------------------------------------------------------------

# 36. Failure Scenarios

The system must explicitly handle:

### Lipila unavailable

``` text
Payment request
     |
     X
Lipila unavailable
     |
     v
Retry / mark provider error
```

### Webhook arrives twice

``` text
Webhook
   |
Check event ID
   |
Already processed
   |
Return success
```

### Webhook arrives before API response

The webhook must be safely processable even if the original request is
still pending.

### Database failure

Do not acknowledge an event until durable processing is complete.

### RabbitMQ failure

Use the outbox pattern and retry publication.

### Worker crash

Jobs must be recoverable.

### Duplicate renewal worker

Distributed locking + idempotency must prevent duplicate charges.

------------------------------------------------------------------------

# 37. Development Environment

Required local dependencies:

``` text
Go
PostgreSQL
Redis
RabbitMQ
Docker
```

Recommended local environment:

``` text
docker compose up -d
```

Services:

``` text
postgres
redis
rabbitmq
```

Run API:

``` bash
go run ./cmd/api
```

Run worker:

``` bash
go run ./cmd/worker
```

Run migrations:

``` bash
go run ./cmd/migrate
```

Run tests:

``` bash
go test ./...
```

------------------------------------------------------------------------

# 38. Environment Variables

Example:

``` env
APP_ENV=development
HTTP_PORT=8080

DATABASE_URL=postgres://...
REDIS_URL=redis://...
RABBITMQ_URL=amqp://...

LIPILA_BASE_URL=...
LIPILA_API_KEY=...
LIPILA_SECRET=...

JWT_ISSUER=...
JWT_PUBLIC_KEY=...

OTEL_EXPORTER_OTLP_ENDPOINT=...
```

Secrets must never be committed to Git.

Provide:

``` text
.env.example
```

with placeholder values only.

------------------------------------------------------------------------

# 39. API Versioning

All public APIs should be versioned:

``` text
/api/v1
```

Breaking changes should create:

``` text
/api/v2
```

Internal events should also have versions:

``` json
{
  "event_type": "payment.succeeded",
  "version": 1
}
```

Consumers must be able to tolerate compatible additions to event
payloads.

------------------------------------------------------------------------

# 40. Financial Safety Rules

These rules are mandatory:

1.  Never use floating point for money.
2.  Never delete successful payment records.
3.  Never process a webhook without idempotency protection.
4.  Never trust a client-provided payment status.
5.  Never activate a paid subscription solely because a frontend says
    payment succeeded.
6.  Never assume a provider response is the only source of truth.
7.  Always preserve provider references.
8.  Always preserve payment attempts.
9.  Always use database transactions for critical state changes.
10. Always reconcile provider state.
11. Never silently change financial records.
12. Keep an audit trail.

------------------------------------------------------------------------

# 41. Initial MVP

The first production milestone should implement only:

### Customers

-   Create customer
-   Retrieve customer

### Plans

-   Create plan
-   List plans
-   Update plan
-   Activate/deactivate plan

### Subscriptions

-   Create subscription
-   Retrieve subscription
-   Cancel subscription
-   Change plan
-   Calculate billing period

### Payments

-   Create payment
-   Track payment
-   Lipila integration
-   Payment attempts
-   Payment status

### Webhooks

-   Lipila webhook endpoint
-   Signature/security verification
-   Idempotent processing
-   Event persistence

### Infrastructure

-   PostgreSQL
-   Redis
-   RabbitMQ
-   Background workers
-   Outbox
-   Observability

Do not build the full fintech platform before validating the core
payment/subscription lifecycle.

------------------------------------------------------------------------

# 42. Definition of Done for MVP

The MVP is ready for production when:

-   A customer can subscribe to a plan.
-   A Lipila payment can be initiated.
-   A successful Lipila payment activates the subscription.
-   Failed payments move the subscription into the correct state.
-   Duplicate webhooks do not duplicate effects.
-   Renewal jobs cannot charge a subscription twice.
-   Payment history is auditable.
-   Provider references are persisted.
-   Events are published reliably.
-   Failed jobs can be retried.
-   Provider state can be reconciled.
-   Metrics and logs allow payment failures to be diagnosed.
-   Secrets are not stored in source control.
-   Critical workflows have automated integration tests.

------------------------------------------------------------------------

# 43. Long-Term Vision

This service is not intended to remain a simple subscription API.

The long-term objective is to evolve the platform into a financial
infrastructure layer comparable in architectural ambition to Stripe or
Dodo Payments.

The evolution should be:

``` text
Subscription API
       |
       v
Billing Platform
       |
       v
Payment Platform
       |
       v
Financial Infrastructure
       |
       +---- Payments
       +---- Billing
       +---- Ledger
       +---- Balances
       +---- Payouts
       +---- Risk
       +---- Fraud
       +---- Reconciliation
       +---- Developer Platform
       +---- Multi-provider Routing
```

The initial Go implementation should therefore optimize for:

-   correctness
-   clear domain boundaries
-   provider independence
-   idempotency
-   observability
-   auditability
-   horizontal scalability
-   strong API contracts
-   eventual polyglot support

The objective is not to build a large number of microservices
immediately.

The objective is to build a **small, correct financial core that can
safely become a much larger financial platform.**

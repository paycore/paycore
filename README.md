# paycore

A payment and subscription platform built to start small and stay correct: it
begins with recurring subscriptions and Lipila collections, and is structured
so it can grow into billing, ledger, payouts and multi-provider routing without
rewriting the core.

The design is specified in [DOCUMENTATION.md](DOCUMENTATION.md); the repository
layout follows [articture.md](articture.md). This README covers how to run and
work on it.

## Layout

```
paycore/
├── apps/
│   ├── backend-go/           the Go payment & subscription service
│   ├── web-client/           Next.js web app (bun)
│   └── mobile-app/           Expo React Native app (bun)
├── packages/                 shared TypeScript packages (bun workspaces)
├── shared/proto/             language-neutral contracts (protobuf)
├── tools/bun/                bun wrappers for the JS apps
├── MODULE.bazel              Bazel (bzlmod) dependency graph
├── go.work                   Go workspace
└── Makefile                  short names for the common commands
```

Inside `apps/backend-go`:

```
cmd/{api,worker,migrate}      the three deployable processes
internal/
├── customers/                bounded context: who pays
├── billing/                  bounded context: plans and pricing
├── subscriptions/            bounded context: the agreement and its lifecycle
├── payments/                 bounded context: moving money
├── webhooks/                 inbound provider callbacks
├── providers/                the PaymentProvider port + the Lipila adapter
├── events/                   event envelope, catalog and transactional outbox
├── idempotency/              idempotency keys and the HTTP middleware
├── jobs/                     background work (renewals, retries, reconciliation)
├── reconciliation/           provider state vs. our state
├── infrastructure/           postgres, redis, rabbitmq, http, config, telemetry
├── shared/                   money, ids, clock, error vocabulary
└── app/                      the composition root
migrations/                   embedded SQL schema migrations
api/openapi/                  the external API contract
```

Each bounded context is organised as `domain/` (entities and rules),
`ports/` (the interfaces it depends on), `services/` (use cases) and
`adapters/` (postgres, http, provider). Contexts never import each other's
domains; the translations live in `internal/app/adapters.go`.

## Getting started

Prerequisites: Bazel 9.2 — either [Bazelisk](https://github.com/bazelbuild/bazelisk)
(which reads `.bazelversion`) or `brew install bazel` — plus Docker, and, for
the go-tool shortcuts, Go 1.27 and bun.

```bash
make setup       # writes .env, starts postgres/redis/rabbitmq, runs migrations
```

Then three processes, one per terminal:

```bash
make run-stub    # stands in for Lipila until you have credentials
make run-api     # http://localhost:8080
make run-worker  # renewals, retries, reconciliation, outbox drain
```

Check it is alive:

```bash
curl localhost:8080/healthz
curl localhost:8080/readyz    # also checks postgres, redis and rabbitmq
```

`make help` lists every target.

## Trying it end to end

Every request needs a credential. `.env` ships a development API key, so send
it as `X-Api-Key: paycore-dev-key`. It is a SHA-256 digest in config, never the
raw key — mint another with `printf 'your-key' | shasum -a 256`.

**Create an account.** A customer is the account: it owns subscriptions and
payments. `external_user_id` points at whatever identity system you use — this
service verifies tokens but does not issue them, so it is not where people log
in (see *Accounts and login* below).

```bash
curl -s localhost:8080/api/v1/customers \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"external_user_id":"user_42","email":"ada@example.com",
       "phone":"+260970000042","country":"ZM","currency":"ZMW"}'
```

**Create packages.** A plan is a package. It is recurring when it has an
interval, and a one-off when its interval is `ONE_TIME`.

```bash
# Recurring: K250.00 a month. Amounts are integer minor units.
curl -s localhost:8080/api/v1/plans \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"name":"Standard monthly","amount":25000,"currency":"ZMW",
       "billing_interval":"MONTH","billing_interval_count":1,"active":true}'

# One-off: K50.00, bought once, never renews.
curl -s localhost:8080/api/v1/plans \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -d '{"name":"Day pass","amount":5000,"currency":"ZMW",
       "billing_interval":"ONE_TIME","active":true}'
```

A plan is created inactive unless you pass `active: true`, so a
half-configured package cannot be subscribed to by accident. Price and
interval are immutable afterwards: changing what an existing subscriber is
charged would rewrite the terms they agreed to, so publish a new plan instead.

**Subscribe, or buy.** The same call covers both — the plan decides which it
is:

```bash
curl -s localhost:8080/api/v1/subscriptions \
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: sub-001' \
  -d '{"customer_id":"cus_...","plan_id":"plan_..."}'
```

It comes back `INCOMPLETE` with a `payment_id`. That is the point: nobody is
entitled to anything until the provider confirms payment. A couple of seconds
later the stub calls the webhook back and the subscription becomes `ACTIVE`:

```bash
curl -s localhost:8080/api/v1/customers/cus_.../subscriptions \
  -H 'X-Api-Key: paycore-dev-key'
```

A recurring subscription lands with a `current_period_end` and a
`next_billing_at`. A one-off purchase lands with neither — it is entitled
outright and no renewal will ever pick it up.

Always send `Idempotency-Key` on a create, and reuse the same key when
retrying: that is what stops a dropped connection from charging twice.

### Making payments fail on purpose

The stub picks its outcome from the amount, so you can exercise the unhappy
paths without touching configuration:

| Amount ends in | What happens                                            |
| -------------- | ------------------------------------------------------- |
| `99`           | fails transiently; the payment is scheduled for a retry  |
| `98`           | fails permanently; no retry is scheduled                 |
| `97`           | never confirmed, so reconciliation has something to find |
| anything else  | succeeds after `STUB_CONFIRM_DELAY`                      |

A failed *first* payment leaves the subscription `INCOMPLETE`, not `PAST_DUE`:
it was never active, so there is no entitlement to keep alive.

### Switching to real Lipila

Point `LIPILA_BASE_URL`, `LIPILA_API_KEY`, `LIPILA_SECRET` and
`LIPILA_WEBHOOK_SECRET` at the real thing and stop running the stub. Nothing
else changes — the stub speaks the same API and signs webhooks the same way,
so the adapter, the signature check and the webhook path are already the ones
you will use in production. `LIPILA_CALLBACK_URL` has to be reachable from
Lipila, so in development that means a tunnel.

## Accounts and login

This service is deliberately **not** the identity service (DOCUMENTATION
section 5.1). It has no passwords, no sign-up and no session:

- **Platform clients** — your own web and mobile apps talking to this backend
  — authenticate with an API key or a JWT.
- **People** authenticate against your identity provider, which mints a JWT.
  Set `JWT_ISSUER`, `JWT_AUDIENCE` and `JWT_PUBLIC_KEY` and this service
  verifies those tokens; the `sub` claim becomes the principal, and `scope`
  becomes the permissions.
- **A customer record is the billing account.** Create one per identity
  subject with `external_user_id` set to that subject.

If you want sign-up and login inside this repository, that is a new bounded
context (`internal/identity`) rather than a change to this one — worth doing
deliberately, not by accident.

## Building

Bazel is the build orchestrator for the whole repository:

```bash
bazel build //...      # everything: Go binaries, protobuf, images
bazel test //...       # unit tests
make gazelle           # regenerate BUILD files after adding Go files
make deps              # after changing go.mod: tidy, mod tidy, gazelle
```

The Go tool still works normally for a fast inner loop
(`make go-build`, `make go-test`), because `go.work` and `MODULE.bazel` read
the same `go.mod`.

Container images are built hermetically, without a Docker daemon:

```bash
bazel run //apps/backend-go/docker:api_load    # load into local Docker
bazel run //apps/backend-go/docker:api_push    # publish
```

The Dockerfiles under `apps/backend-go/docker/` build the same binaries for
anyone without Bazel.

### The JavaScript apps

Both frontends are scaffolded and left as boilerplate — `web-client` is
Next.js (App Router, TypeScript, Tailwind), `mobile-app` is Expo with
expo-router and typed routes:

```bash
bazel run //:bun_install            # install workspace dependencies
bazel run //apps/web-client:dev     # http://localhost:3000
bazel run //apps/mobile-app:start   # Expo dev server
```

Every package.json script has a matching `bazel run` target. This part is
deliberately **not** hermetic: there is no bun ruleset in the Bazel Central
Registry yet, so those targets shell out to the bun pinned in `.bun-version`.
Go and protobuf are fully hermetic.

## Testing

```bash
bazel test //...          # unit tests: state machines, money, retries, webhooks
make test-integration     # end-to-end against the local stack
```

The integration tests live in `apps/backend-go/tests/integration` behind the
`integration` build tag. They truncate every table between runs, so they refuse
to start unless `TEST_DATABASE_URL` names a database ending in `_test`;
`make test-integration` creates `paycore_test` for you.

They cover the workflows the MVP is judged on: a subscription activating on a
confirmed payment, a duplicate webhook changing nothing, an unverified webhook
being rejected, a failed renewal moving a subscription to `PAST_DUE` with its
grace period open, a failed *first* payment leaving it `INCOMPLETE` rather than
`PAST_DUE`, and a retry after a provider outage returning the same subscription
instead of creating a second one.

### Local ports

Postgres is published on host port **5467**, not 5432, so it does not clash
with a system postgres. `DATABASE_URL` in `.env` points there; inside the
compose network the services still use `postgres:5432`.

## How the money flows

```
POST /subscriptions
      │
      ├── subscription persisted as INCOMPLETE
      │
      └── payment created ──► Lipila collection ──► PROCESSING
                                     │
                       ┌─────────────┴───────────────┐
                  webhook                    reconciliation job
                       │                             │
                       └────────► ApplyOutcome ◄─────┘
                                     │
                        ┌────────────┴────────────┐
                   SUCCEEDED                   FAILED
                        │                         │
              subscription ACTIVE       subscription PAST_DUE
                        │                         │
                  outbox event              retry schedule
                        │                         │
                    RabbitMQ                  grace period
```

A payment reaches a terminal state through exactly one function,
`payments.Service.ApplyOutcome`, whether the news arrives by webhook, in the
provider's response, or from reconciliation. That is why a duplicate webhook is
harmless.

## The rules this codebase enforces

These come from DOCUMENTATION section 40 and are worth knowing before changing
anything:

1. **Money is never a float.** `money.Money` is an integer of minor units plus
   a currency, and the two always travel together.
2. **Entitlement follows a confirmed payment**, never a client assertion. A
   subscription is created `INCOMPLETE` and activated by the provider.
3. **Every externally retried operation is idempotent.** Webhooks deduplicate
   on `(provider, provider_event_id)`; payment creation deduplicates on
   `(scope, idempotency_key)`. Both are database constraints, not application
   checks.
4. **State changes go through the domain.** `subscriptions/domain/status.go`
   holds the whole transition table; a status is never assigned directly.
5. **Critical writes are one transaction.** Updating a payment, appending its
   attempt, updating the subscription and writing the outbox row commit
   together or not at all.
6. **Events go through the outbox.** Nothing publishes to RabbitMQ inside a
   database transaction; a worker drains `outbox_events` afterwards. Delivery
   is at least once, so consumers deduplicate on `event_id`.
7. **Financial records are append-only.** Attempts accumulate, terminal
   payments are not rewritten, and no job deletes them.
8. **Provider specifics stay in the adapter.** Nothing outside
   `internal/providers/lipila` knows Lipila exists.

## Adding a payment provider

Implement `providers.PaymentProvider` in a new package under
`internal/providers/`, then register it in `internal/app/app.go`:

```go
c.Providers = providers.NewRegistry(
    lipila.NewProvider(...),   // default routing target
    newprovider.NewProvider(...),
)
```

Payments record the provider that executed them, so an existing payment is
always reconciled against the provider that owns it. Nothing else changes.

## Configuration

Every setting comes from the environment; `.env.example` documents all of them
with the defaults. Secrets are never committed, and `config.Redacted()` is what
gets logged. Outside development the service refuses to start without provider
credentials and a webhook secret — a deployment that silently cannot collect
money is worse than one that will not boot.

## Contracts

- `apps/backend-go/api/openapi/openapi.yaml` — the external REST API.
- `shared/proto/paycore/**` — the language-neutral definitions: money, the
  domain entities, and the event envelope. Events are published as versioned
  JSON matching those schemas, so a future service in another language can
  consume them without touching Go.

## Notes on two deliberate choices

**Hand-written SQL rather than sqlc.** DOCUMENTATION recommends pgx + sqlc. The
repositories here use pgx directly with SQL in the adapter, which keeps the
`FOR UPDATE`, `SKIP LOCKED` and `ON CONFLICT` clauses that carry the
correctness argument visible next to the code that depends on them. Introducing
sqlc later is a mechanical change confined to `adapters/postgres`.

**Contexts, not services.** The bounded contexts are separate packages in one
deployable, as DOCUMENTATION section 4 prescribes. They talk through ports and
never import each other's domains, so any of them can be extracted into its own
service when there is an operational reason — not before.

/**
 * The documentation, as data.
 *
 * Written as a structure rather than as Markdown because the pieces here are
 * a small, closed set — a paragraph, a heading, a request, a table, a caution
 * — and rendering a known set directly is both cheaper and more precise than
 * parsing a general format to recover it. No Markdown runtime ships to the
 * browser for a page that never changes.
 *
 * Backticks in `text` become `<code>`. Nothing else is interpreted, so
 * nothing can be injected.
 */

export type Block =
  | { t: "p"; text: string }
  | { t: "h2"; text: string }
  | { t: "h3"; text: string }
  | { t: "code"; label?: string; code: string }
  | { t: "note"; tone?: "note" | "caution"; title: string; text: string }
  | { t: "list"; ordered?: boolean; items: string[] }
  | { t: "definitions"; items: Array<{ term: string; text: string }> }
  | { t: "table"; head: string[]; rows: string[][] };

export interface Doc {
  slug: string;
  title: string;
  summary: string;
  blocks: Block[];
}

export interface DocGroup {
  heading: string;
  items: Array<{ href: string; label: string }>;
}

export const docsGroups: DocGroup[] = [
  {
    heading: "Start here",
    items: [
      { href: "/docs", label: "Overview" },
      { href: "/docs/quickstart", label: "Quickstart" },
      { href: "/docs/authentication", label: "Authentication" },
    ],
  },
  {
    heading: "The model",
    items: [
      { href: "/docs/customers", label: "Customers" },
      { href: "/docs/plans", label: "Packages" },
      { href: "/docs/subscriptions", label: "Subscriptions" },
      { href: "/docs/payments", label: "Payments" },
    ],
  },
  {
    heading: "Working with it",
    items: [
      { href: "/docs/idempotency", label: "Idempotency" },
      { href: "/docs/events", label: "Events" },
      { href: "/docs/errors", label: "Errors" },
      { href: "/docs/money", label: "Money" },
      { href: "/docs/console", label: "The console" },
    ],
  },
];

export const docs: Doc[] = [
  // -------------------------------------------------------------------------
  {
    slug: "quickstart",
    title: "Quickstart",
    summary: "From an empty database to a subscription that is ACTIVE.",
    blocks: [
      {
        t: "p",
        text: "paycore runs as three processes — an API, a background worker, and a migration step — against Postgres, Redis and RabbitMQ. Everything below works against the local stack the repository ships.",
      },
      { t: "h2", text: "Bring the stack up" },
      {
        t: "code",
        label: "terminal",
        code: `docker compose -f docker-compose.yml -f docker-compose.local.yml \\
  --profile app up -d --build`,
      },
      {
        t: "p",
        text: "That applies the migrations, starts the API, the worker and a local Lipila stand-in, and publishes the API on port 8090. The stub answers collections exactly as the provider would, so the whole lifecycle can be exercised without credentials.",
      },
      {
        t: "code",
        label: "check it is alive",
        code: `curl localhost:8090/healthz
curl localhost:8090/readyz   # also checks postgres, redis and rabbitmq`,
      },
      { t: "h2", text: "Four calls" },
      {
        t: "p",
        text: "Every request carries the development key. It is a SHA-256 digest in config — the raw value is what you send.",
      },
      {
        t: "code",
        label: "1 — a customer, which is the billing account",
        code: `curl -s localhost:8090/api/v1/customers \\
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \\
  -d '{"external_user_id":"user_42","email":"ada@example.com",
       "country":"ZM","currency":"ZMW"}'`,
      },
      {
        t: "code",
        label: "2 — a package",
        code: `curl -s localhost:8090/api/v1/plans \\
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \\
  -d '{"name":"Standard monthly","amount":25000,"currency":"ZMW",
       "billing_interval":"MONTH","billing_interval_count":1,"active":true}'`,
      },
      {
        t: "code",
        label: "3 — subscribe, which also starts the first payment",
        code: `curl -s localhost:8090/api/v1/subscriptions \\
  -H 'X-Api-Key: paycore-dev-key' -H 'Content-Type: application/json' \\
  -H 'Idempotency-Key: checkout-8f21' \\
  -d '{"customer_id":"cus_...","plan_id":"plan_..."}'`,
      },
      {
        t: "note",
        tone: "caution",
        title: "INCOMPLETE is not a failure",
        text: "The response is `INCOMPLETE` with a `payment_id`. Nobody is entitled to anything until the provider confirms the money moved. Say “confirming payment”, not “welcome”.",
      },
      {
        t: "code",
        label: "4 — poll until it is terminal",
        code: `curl -s localhost:8090/api/v1/payments/pay_... \\
  -H 'X-Api-Key: paycore-dev-key'`,
      },
      {
        t: "p",
        text: "A couple of seconds later the stub signs a webhook back, the payment reaches `SUCCEEDED`, and the subscription becomes `ACTIVE` with a `current_period_end` and a `next_billing_at`.",
      },
      { t: "h2", text: "Making it fail on purpose" },
      {
        t: "p",
        text: "The stub picks its outcome from the last two digits of the amount, so the unhappy paths need no configuration.",
      },
      {
        t: "table",
        head: ["Amount ends in", "What happens"],
        rows: [
          ["`99`", "fails transiently; a retry is scheduled"],
          ["`98`", "fails permanently; no retry"],
          ["`97`", "never confirmed, so reconciliation has something to find"],
          ["anything else", "succeeds after `STUB_CONFIRM_DELAY`"],
        ],
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "authentication",
    title: "Authentication",
    summary: "API keys and bearer tokens, and what each one is for.",
    blocks: [
      {
        t: "p",
        text: "Two credential types are accepted, and both are checked on every request. There is no session, no refresh token and no cookie issued by the API itself.",
      },
      {
        t: "code",
        label: "API key",
        code: `X-Api-Key: paycore-dev-key`,
      },
      {
        t: "code",
        label: "Bearer token",
        code: `Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...`,
      },
      { t: "h2", text: "API keys are for machines" },
      {
        t: "p",
        text: "An API key belongs to your application's backend, never to a browser or a mobile binary. The value you configure is a SHA-256 digest: mint one with `printf 'your-key' | shasum -a 256` and put the digest in `API_KEYS`.",
      },
      {
        t: "note",
        tone: "caution",
        title: "A key is a full-capability credential",
        text: "It is not scoped down yet. The scope machinery exists — `payments:write`, `subscriptions:read` and so on — and bearer tokens carry scopes properly, but a key grants everything. Treat it like a database password.",
      },
      { t: "h2", text: "Bearer tokens are for people" },
      {
        t: "p",
        text: "Set `JWT_ISSUER`, `JWT_AUDIENCE` and `JWT_PUBLIC_KEY` and the service verifies tokens your identity provider minted. The `sub` claim becomes the principal and `scope` becomes the permissions.",
      },
      {
        t: "p",
        text: "paycore deliberately does not issue tokens. Sign-up and login belong to your identity provider; a customer record is the billing account, linked by `external_user_id`.",
      },
      { t: "h2", text: "What happens when it is wrong" },
      {
        t: "list",
        items: [
          "No credential at all — `401` with `type: unauthorized`.",
          "A credential that does not match — `401`, identically shaped, so a wrong key cannot be told apart from a missing one.",
          "A valid credential asking for something outside its scopes — `403` with `type: forbidden`.",
          "More than `HTTP_RATE_LIMIT_PER_MINUTE` requests in a minute — `429`.",
        ],
      },
      {
        t: "p",
        text: "The console you are reading follows exactly this: it stores what you paste in an httpOnly cookie on its own origin and attaches it to every request, so the browser never holds the key itself.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "customers",
    title: "Customers",
    summary: "The billing account, and how identity maps onto it.",
    blocks: [
      {
        t: "p",
        text: "A customer is the account. It owns subscriptions and payments. It is not a user record — it points at one.",
      },
      {
        t: "code",
        label: "POST /api/v1/customers",
        code: `{
  "external_user_id": "user_42",
  "email": "ada@example.com",
  "phone": "+260970000042",
  "country": "ZM",
  "currency": "ZMW"
}`,
      },
      {
        t: "definitions",
        items: [
          {
            term: "external_user_id",
            text: "Whatever your system already uses as an identifier. It is the join key, and creation is idempotent on it.",
          },
          { term: "email or phone", text: "At least one is required — the collector dials the phone." },
          { term: "currency", text: "What this customer is billed in. Collections happen in it." },
        ],
      },
      { t: "h2", text: "Create it lazily" },
      {
        t: "p",
        text: "Because creation is idempotent on `external_user_id`, calling it again returns the existing customer rather than a duplicate. That makes it safe to call on first checkout instead of backfilling every user you have ever had.",
      },
      {
        t: "code",
        label: "the same body, twice",
        code: `POST /api/v1/customers   →  201  cus_01M3T759C4Y1YB45J4JZKP7R3P
POST /api/v1/customers   →  201  cus_01M3T759C4Y1YB45J4JZKP7R3P  (the same one)`,
      },
      { t: "h2", text: "Status" },
      {
        t: "table",
        head: ["Status", "Meaning"],
        rows: [
          ["`ACTIVE`", "the default; can hold subscriptions and be collected from"],
          ["`INACTIVE`", "retained, but not offered to new subscriptions"],
          ["`BLOCKED`", "collections are refused; existing records are untouched"],
        ],
      },
      {
        t: "p",
        text: "Update with `PATCH /api/v1/customers/{id}`. Nothing about a customer rewrites history: subscriptions and payments keep the ids they were created with.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "plans",
    title: "Packages",
    summary: "What you sell: recurring subscriptions and one-off purchases.",
    blocks: [
      {
        t: "p",
        text: "A plan is a package. It is recurring when it has an interval, and a one-off purchase when that interval is `ONE_TIME`. The plan decides which one `POST /subscriptions` performs.",
      },
      {
        t: "code",
        label: "recurring — K250.00 a month",
        code: `{
  "name": "Standard monthly",
  "amount": 25000,
  "currency": "ZMW",
  "billing_interval": "MONTH",
  "billing_interval_count": 1,
  "active": true
}`,
      },
      {
        t: "code",
        label: "one-off — K50.00, bought once",
        code: `{
  "name": "Day pass",
  "amount": 5000,
  "currency": "ZMW",
  "billing_interval": "ONE_TIME",
  "active": true
}`,
      },
      { t: "h2", text: "Inactive until you say otherwise" },
      {
        t: "p",
        text: "A plan is created inactive unless you pass `active: true`, so a half-configured package cannot be subscribed to by accident. Publishing is an explicit act.",
      },
      { t: "h2", text: "Price and interval are immutable" },
      {
        t: "note",
        tone: "caution",
        title: "Do not edit a price in place",
        text: "Changing what an existing subscriber is charged would rewrite the terms they agreed to. Publish a new plan and move subscribers to it with `POST /subscriptions/{id}/change-plan` instead — the new terms take effect from the next billing period, with no proration.",
      },
      { t: "h2", text: "What can change" },
      {
        t: "table",
        head: ["Field", "Mutable"],
        rows: [
          ["`name`, `description`", "yes"],
          ["`active`", "yes — unpublish without touching existing subscribers"],
          ["`trial_days`", "yes, for future subscribers"],
          ["`amount`, `currency`, `billing_interval`", "never"],
        ],
      },
      {
        t: "p",
        text: "`billing_interval_count` is the multiplier: `3` with `MONTH` bills quarterly, `1` with `YEAR` bills annually. It is ignored for `ONE_TIME`.",
      },
      {
        t: "note",
        title: "Trials",
        text: "`trial_days` is ignored on a `ONE_TIME` plan — there is no renewal for it to convert into. A trial starts the subscription at `TRIALING` with no payment taken.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "subscriptions",
    title: "Subscriptions",
    summary: "The agreement, its states, and the transitions the API allows.",
    blocks: [
      {
        t: "p",
        text: "A subscription is the agreement: which customer, which package, and where it is in its life. Its status only ever changes through the domain — there is no endpoint that assigns one.",
      },
      { t: "h2", text: "Creating one" },
      {
        t: "code",
        label: "POST /api/v1/subscriptions",
        code: `Idempotency-Key: checkout-8f21

{ "customer_id": "cus_...", "plan_id": "plan_..." }`,
      },
      {
        t: "code",
        label: "201",
        code: `{
  "subscription": { "id": "sub_...", "status": "INCOMPLETE", "entitled": false, ... },
  "payment_id": "pay_..."
}`,
      },
      {
        t: "p",
        text: "`payment_id` is absent when the plan is in a trial. Everything else is the same.",
      },
      { t: "h2", text: "The states" },
      {
        t: "table",
        head: ["Status", "Entitled", "How it is reached"],
        rows: [
          ["`INCOMPLETE`", "no", "created; the first payment has not confirmed"],
          ["`TRIALING`", "yes", "a plan with `trial_days`, before anything is collected"],
          ["`ACTIVE`", "yes", "the provider confirmed a payment"],
          ["`PAST_DUE`", "yes", "a renewal failed and the grace period is open"],
          ["`CANCELED`", "no", "cancelled, immediately or at period end"],
          ["`EXPIRED` / `PAUSED` / `UNPAID` / `SUSPENDED`", "no", "later transitions of the same machine"],
        ],
      },
      {
        t: "note",
        title: "A failed first payment is not PAST_DUE",
        text: "It stays `INCOMPLETE`. The subscription was never active, so there is no entitlement to keep alive. That distinction is the whole reason the two states exist separately.",
      },
      { t: "h2", text: "Reading entitlement" },
      {
        t: "code",
        label: "GET /api/v1/customers/{id}/subscriptions",
        code: `{
  "data": [{
    "status": "ACTIVE",
    "entitled": true,
    "current_period_end": "2026-10-30T22:33:14Z",
    "next_billing_at":    "2026-10-30T22:33:14Z"
  }]
}`,
      },
      {
        t: "p",
        text: "`entitled` is the question your product actually asks — “may this user use the thing”. It is true for `ACTIVE`, `TRIALING` and `PAST_DUE` inside its grace period, so a customer whose renewal is being retried keeps working. Read `status` when you need to tell those apart.",
      },
      { t: "h2", text: "Ending or changing one" },
      {
        t: "definitions",
        items: [
          {
            term: "`POST /subscriptions/{id}/cancel`",
            text: "Defaults to `at_period_end: true`, which keeps the customer entitled to what they already paid for. `false` cancels immediately and does not refund.",
          },
          {
            term: "`POST /subscriptions/{id}/reactivate`",
            text: "Clears a scheduled cancellation.",
          },
          {
            term: "`POST /subscriptions/{id}/change-plan`",
            text: "Moves it to another plan from the next billing period.",
          },
        ],
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "payments",
    title: "Payments",
    summary: "How money moves, and how you learn that it did.",
    blocks: [
      {
        t: "p",
        text: "A payment reaches a terminal state through exactly one function — `payments.Service.ApplyOutcome` — whether the news arrives by webhook, from the provider's response, or from the reconciliation job. That is why a duplicate webhook changes nothing.",
      },
      { t: "h2", text: "Two ways in" },
      {
        t: "list",
        items: [
          "A subscription creates its own first payment, and renewals create theirs. You never have to ask for them.",
          "`POST /api/v1/payments` takes a one-off charge directly. It requires an `Idempotency-Key`.",
        ],
      },
      {
        t: "code",
        label: "POST /api/v1/payments",
        code: `Idempotency-Key: invoice-1042

{
  "customer_id": "cus_...",
  "amount": 4995,
  "currency": "ZMW",
  "payment_type": "ONE_TIME",
  "description": "Invoice 1042 — POS rental, September"
}`,
      },
      { t: "h2", text: "Statuses" },
      {
        t: "table",
        head: ["Status", "Terminal", "Notes"],
        rows: [
          ["`PENDING`", "no", "accepted, not yet sent"],
          ["`PROCESSING`", "no", "sent to the provider, no answer yet"],
          ["`SUCCEEDED`", "yes", "money moved"],
          ["`FAILED`", "yes", "the provider said no"],
          ["`CANCELED` / `EXPIRED`", "yes", "stopped before it could settle"],
          ["`REFUNDED` / `PARTIALLY_REFUNDED`", "yes", "returned after settling"],
        ],
      },
      { t: "h2", text: "Attempts are append-only" },
      {
        t: "p",
        text: "A payment that failed twice and succeeded on the third try keeps all three records. Read them with `GET /api/v1/payments/{id}/attempts`.",
      },
      {
        t: "code",
        label: "GET /api/v1/payments/pay_.../attempts",
        code: `{
  "data": [
    { "attempt_number": 1, "status": "FAILED",    "failure_code": "TEMPORARY_FAILURE" },
    { "attempt_number": 2, "status": "FAILED",    "failure_code": "TEMPORARY_FAILURE" },
    { "attempt_number": 3, "status": "SUCCEEDED" }
  ]
}`,
      },
      {
        t: "p",
        text: "While a transient failure is being retried the payment carries `next_retry_at`. Nothing deletes it: financial records are append-only, and terminal payments are not rewritten.",
      },
      { t: "h2", text: "Learning the outcome" },
      {
        t: "p",
        text: "Poll `GET /api/v1/payments/{id}` for the screen a customer is looking at, and consume events for everything else. Never take the client's word for a payment — the API will not either.",
      },
      {
        t: "note",
        tone: "caution",
        title: "Reconciliation closes the gaps",
        text: "A payment whose answer never arrives is found by the reconciliation job, which compares provider state against ours. An amount ending in `97` in the local stub is how you produce one on purpose.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "idempotency",
    title: "Idempotency",
    summary: "Why a retry is safe, and which key to use.",
    blocks: [
      {
        t: "p",
        text: "A dropped connection must not turn one checkout into two subscriptions. Every mutating endpoint takes an `Idempotency-Key`; `POST /payments` requires one.",
      },
      {
        t: "code",
        label: "the same request, twice",
        code: `curl -s localhost:8090/api/v1/subscriptions \\
  -H 'Idempotency-Key: checkout-8f21' -d '{...}'
# → 201, the subscription

curl -s localhost:8090/api/v1/subscriptions \\
  -H 'Idempotency-Key: checkout-8f21' -d '{...}'
# → 201, the *same* subscription — nothing was created`,
      },
      { t: "h2", text: "Choose the key by operation" },
      {
        t: "table",
        head: ["Operation", "Key"],
        rows: [
          ["checkout", "your cart or order id — stable across retries"],
          ["one-off invoice", "your invoice number"],
          ["creating a customer", "optional; creation is already idempotent on `external_user_id`"],
        ],
      },
      {
        t: "note",
        title: "Reuse on retry, rotate on change",
        text: "The key identifies the operation, not the HTTP request. Retrying the same logical operation reuses it; starting a different one mints a new key.",
      },
      { t: "h2", text: "What is protected" },
      {
        t: "list",
        ordered: true,
        items: [
          "`POST /api/v1/customers`",
          "`POST /api/v1/subscriptions`",
          "`POST /api/v1/payments`",
        ],
      },
      {
        t: "p",
        text: "Webhooks are idempotent too, but on a different key: the provider's own `event_id`, enforced by a database constraint on `(provider, provider_event_id)` rather than by an application check. A redelivered event returns `200` with `duplicate: true` and changes nothing.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "events",
    title: "Events",
    summary: "The RabbitMQ stream, its envelope, and the three rules for consumers.",
    blocks: [
      {
        t: "p",
        text: "paycore publishes to the `paycore.events` topic exchange with the event type as the routing key. There are no outbound webhooks: if your application cannot reach the broker, it has to poll.",
      },
      { t: "h2", text: "Subscribing" },
      {
        t: "code",
        label: "bind a durable queue",
        code: `routing key: subscription.*   # one kind of event
routing key: #                # everything`,
      },
      { t: "h2", text: "The envelope" },
      {
        t: "code",
        label: "application/json",
        code: `{
  "event_id": "evt_01M14FXESCRJTD4ESFKF9W60Y8",
  "event_type": "subscription.activated",
  "version": 1,
  "occurred_at": "2026-08-28T15:30:48.748034Z",
  "correlation_id": "cor_01M14FXES2M16X2ZKHCXFVK5VH",
  "aggregate_type": "subscription",
  "aggregate_id": "sub_01M14FXCT5P73985YBSW53011S",
  "data": { "subscription_id": "sub_...", "status": "ACTIVE", ... }
}`,
      },
      { t: "h2", text: "Three rules, none optional" },
      {
        t: "list",
        ordered: true,
        items: [
          "Deduplicate on `event_id`. Delivery is at least once — a crash between publishing and recording the publish replays the event.",
          "Tolerate unknown fields. New fields are added without bumping `version`; only a removal or a change of meaning does that.",
          "Do not assume order. `payment.succeeded` and `subscription.activated` are separate messages. If you need the current truth, read the API.",
        ],
      },
      { t: "h2", text: "How they get there" },
      {
        t: "p",
        text: "Nothing publishes to RabbitMQ inside a database transaction. Domain changes write an outbox row in the same transaction as the state change, and a worker drains `outbox_events` afterwards — which is why an event can arrive twice and can never arrive for something that did not commit.",
      },
      {
        t: "p",
        text: "The catalog lives in `shared/proto/paycore/events/v1`, so a service in another language can generate types from it.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "errors",
    title: "Errors",
    summary: "The envelope, the types, and the status codes behind them.",
    blocks: [
      {
        t: "p",
        text: "Every failure has the same shape. Branch on `code`, show `message`, and quote `request_id` if you ever need to find it in the logs.",
      },
      {
        t: "code",
        label: "409",
        code: `{
  "error": {
    "type": "conflict",
    "code": "subscription_invalid_transition",
    "message": "A CANCELED subscription cannot be cancelled again.",
    "request_id": "req_01M3T74XC2RJSTAYRQDTSD0DA6"
  }
}`,
      },
      { t: "h2", text: "Types" },
      {
        t: "table",
        head: ["type", "Status", "What to do"],
        rows: [
          ["`invalid_request`", "400", "fix the payload; `details` says which field"],
          ["`unauthorized`", "401", "the credential is missing or rejected"],
          ["`forbidden`", "403", "the credential is valid but not permitted"],
          ["`not_found`", "404", "no such resource"],
          ["`conflict`", "409", "the operation disagrees with current state"],
          ["`rate_limited`", "429", "back off; the limit is `HTTP_RATE_LIMIT_PER_MINUTE`"],
          ["`provider_error`", "502/503", "retry the *same* request with the *same* key"],
          ["`unavailable`", "503", "a dependency is down; safe to retry"],
          ["`internal`", "500", "quote `request_id` — this one is ours"],
        ],
      },
      {
        t: "note",
        title: "409 is usually the client's mistake",
        text: "Most conflicts are a transition that the state machine does not allow — cancelling twice, reactingivating something already active. Read `code` rather than parsing `message`.",
      },
      { t: "h2", text: "Correlation" },
      {
        t: "p",
        text: "Every response carries `X-Request-Id` and `X-Correlation-Id`. Send `X-Correlation-Id` yourself to tie a chain of calls together; quote `X-Request-Id` in support requests.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "money",
    title: "Money",
    summary: "Integer minor units, and the rules that keep them that way.",
    blocks: [
      {
        t: "p",
        text: "Money is an integer count of minor units plus an ISO 4217 currency, and the two always travel together. `25000` with `ZMW` is K250.00.",
      },
      {
        t: "code",
        label: "on the wire",
        code: `{
  "amount": 25000,
  "currency": "ZMW"
}`,
      },
      { t: "h2", text: "Why not a decimal" },
      {
        t: "p",
        text: "Because `0.1 + 0.2` is not `0.3`, and a ledger that is wrong by a ngwee per row is wrong. Every arithmetic step in this system — sums, retries, proration-free period boundaries — is integer arithmetic.",
      },
      { t: "h2", text: "Formatting is a display concern" },
      {
        t: "list",
        items: [
          "Split the integer into digits with string operations; do not divide by 100 to format.",
          "Minor-unit digits are 2 for almost every currency, and 3 for `KWD`, `BHD`, `IQD`, `JOD`, `OMR` and `TND`.",
          "Round only when you are deliberately deriving an estimate — a monthly equivalent, an average — and say so where it is shown.",
        ],
      },
      {
        t: "code",
        label: "exact formatting, no floats",
        code: `const digits = String(Math.abs(amount)).padStart(minorDigits + 1, "0");
const major  = digits.slice(0, digits.length - minorDigits)
                     .replace(/\\B(?=(\\d{3})+(?!\\d))/g, ",");
const minor  = digits.slice(digits.length - minorDigits);

formatMoney(250001, "ZMW")  // "K2,500.01"`,
      },
      { t: "h2", text: "Never sent as a float" },
      {
        t: "note",
        tone: "caution",
        title: "Round-tripping through a float is how drift starts",
        text: "A number that has been a float, even once, is no longer guaranteed to be the exact minor-unit count you started with. Keep it an integer from the database to the wire and from the wire to the screen.",
      },
      {
        t: "p",
        text: "The console follows this rule: every amount is split into digits with string operations, and the only division in its derived figures is integer division on integer inputs.",
      },
    ],
  },

  // -------------------------------------------------------------------------
  {
    slug: "console",
    title: "The console",
    summary: "What the dashboard, the admin screens and onboarding actually do.",
    blocks: [
      {
        t: "p",
        text: "The console is a client of this API and nothing more. There is no private endpoint behind it: anything it shows, an integration could show too.",
      },
      { t: "h2", text: "Where each screen sits" },
      {
        t: "definitions",
        items: [
          {
            term: "`/onboarding`",
            text: "A guided first run — credential, billing details, first package, first customer, first subscription — with each step calling the real endpoint.",
          },
          {
            term: "`/dashboard`",
            text: "The day-to-day: overview metrics, customers, packages, subscriptions, payments and settings.",
          },
          {
            term: "`/admin`",
            text: "The platform: readiness across Postgres, Redis and RabbitMQ, broker queue depth, and the credential in use.",
          },
        ],
      },
      { t: "h2", text: "How it talks to the API" },
      {
        t: "list",
        items: [
          "Server components call the API directly with the credential from the session cookie — no second HTTP hop.",
          "Everything the browser does goes through `/api/v1` on its own origin, which swaps the httpOnly cookie for the real credential. The API serves no CORS headers, on purpose.",
          "The credential is never readable by JavaScript, so an injected script cannot take it.",
        ],
      },
      { t: "h2", text: "What it does not have" },
      {
        t: "note",
        tone: "caution",
        title: "Honest limits",
        text: "The API lists no platform-wide subscriptions or payments, so the console fans out across customers to assemble them. There is also no endpoint for outbox depth, rate-limit configuration or audit history, so the admin screens do not pretend to show one.",
      },
      {
        t: "p",
        text: "If you add an endpoint, the shape to follow is in `src/lib/api/queries.ts`: one function per endpoint, aggregation kept beside it, and no business rules invented on the client.",
      },
    ],
  },
];

export const docsBySlug = new Map(docs.map((doc) => [doc.slug, doc]));

export function docSlugs(): string[] {
  return docs.map((doc) => doc.slug);
}

export function neighbours(slug: string): { previous?: Doc; next?: Doc } {
  const index = docs.findIndex((doc) => doc.slug === slug);
  if (index === -1) return {};
  return { previous: docs[index - 1], next: docs[index + 1] };
}

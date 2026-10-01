# web-client

The Next.js web application: the marketing site, the documentation, and the
console (dashboard, admin and onboarding) that talks to the Go API.

App Router, TypeScript, Tailwind CSS v4, shadcn/ui and ESLint. Forms are
React Hook Form + Zod, per `AGENTS.md`.

## Running it

```bash
# one terminal: the API stack (see the repository README)
docker compose -f docker-compose.yml -f docker-compose.local.yml \
  --profile app up -d --build

# another: the web app
cd apps/web-client
cp .env.example .env.local     # then point PAYCORE_API_URL at the API
bun install
bun run dev                     # http://localhost:3000
```

`docker-compose.local.yml` is a local override: host port 8080 is often
taken, so it publishes the API on 8090 and adds the Lipila stub as a
container. Without the stub every subscription stops at `INCOMPLETE`,
because nothing ever confirms the payment.

Available scripts — each one both a `package.json` script and a
`bazel run //apps/web-client:<name>` target:

| script      | what it does                                  |
| ----------- | --------------------------------------------- |
| `dev`       | dev server                                    |
| `build`     | production build                              |
| `start`     | serve the production build                    |
| `lint`      | ESLint                                        |
| `typecheck` | `tsc --noEmit`                                |
| `seed`      | fill the local API with data worth looking at |

## Routes

```
/                     the marketing site
/docs, /docs/[slug]   documentation
/sign-in              credential entry
/onboarding           guided first run: credential → package → customer → subscription
/dashboard            console: overview, customers, packages, subscriptions, payments, settings
/admin                platform: overview, health, credentials
/api/v1/[...path]     same-origin proxy to the Go API
/api/session          sign in / sign out
/api/status           readiness and broker queue depth
```

## How it talks to the API

Two transports, one call shape:

- **Server components** call the API directly with the credential from the
  session cookie (`src/lib/api/server.ts`) — no second HTTP hop.
- **The browser** only ever talks to this origin. Requests go out through
  `/api/v1`, which swaps the httpOnly cookie for the real credential and
  forwards (`src/app/api/v1/[...path]/route.ts`).

The API serves no CORS headers, on purpose: it is a back-office service, not
a browser API. Routing through our own origin is what makes a browser client
possible at all, and it means the key never reaches `window`.

`src/lib/api/queries.ts` holds the aggregation. The API lists customers and
plans, and then only ever a *single* customer's subscriptions or payments —
right for an integration, not for a console — so the platform-wide views fan
out there, concurrently, on the server.

## Talking to the API yourself

The backend contract is `apps/backend-go/api/openapi/openapi.yaml`:

```bash
bunx openapi-typescript ../backend-go/api/openapi/openapi.yaml \
  -o src/lib/api/schema.ts
```

Two rules matter on the client side:

- **Money is an integer of minor units.** `{"amount": 25000, "currency":
  "ZMW"}` is K250.00. Format it for display; never do arithmetic in floats,
  and never round-trip it through one. `src/lib/format.ts` splits digits
  with string operations for exactly this reason.
- **Never treat a client-side signal as proof of payment.** After starting a
  payment, poll `GET /api/v1/payments/{id}` until it reaches a terminal
  status. The onboarding wizard does this and so should any checkout you
  build: the subscription becomes `ACTIVE` only when the provider confirms.

Send an `Idempotency-Key` on every mutating request, and reuse the same key
when retrying one — that is what stops a flaky connection from creating two
subscriptions.

## Seeding local data

```bash
bun run seed
```

It goes through the public API only, so it exercises the same paths an
integration would. Two states need the provider to be deliberately absent:

```bash
docker compose -f docker-compose.yml -f docker-compose.local.yml stop stub
bun run seed --incomplete
docker compose -f docker-compose.yml -f docker-compose.local.yml start stub
```

# web-client

The Next.js web application, generated with `create-next-app` and left as
boilerplate: App Router, TypeScript, Tailwind CSS v4 and ESLint. There is no
product code in it yet beyond the default landing page.

## Running it

```bash
bazel run //:bun_install          # once, from the repository root
bazel run //apps/web-client:dev   # http://localhost:3000
```

Or straight through bun, from the repository root:

```bash
bun install
bun run web            # or: bun --filter web-client dev
```

Available targets: `dev`, `build`, `start`, `lint`, `typecheck` — each one both
a package.json script and a `bazel run //apps/web-client:<name>` target. They
shell out to the bun pinned in `//:.bun-version`; see `tools/bun/defs.bzl` for
why this part of the repo is not hermetic.

## Talking to the API

The backend contract is `apps/backend-go/api/openapi/openapi.yaml`. Generate a
typed client from it rather than hand-writing fetch calls:

```bash
bunx openapi-typescript ../backend-go/api/openapi/openapi.yaml \
  -o ../../packages/api-client/src/schema.ts
```

Point the app at the API with `NEXT_PUBLIC_API_URL` in `apps/web-client/.env.local`
(git-ignored); the backend serves `http://localhost:8080/api/v1` locally.

Two rules matter on the client side:

- **Money is an integer of minor units.** `{"amount": 25000, "currency": "ZMW"}`
  is K250.00. Format it for display; never do arithmetic in floats, and never
  round-trip it through one.
- **Never treat a client-side signal as proof of payment.** After starting a
  payment, poll `GET /api/v1/payments/{id}` until it reaches a terminal status.
  The subscription becomes `ACTIVE` only when the provider confirms — the
  backend will not take the browser's word for it.

Send an `Idempotency-Key` on every mutating request, and reuse the same key
when retrying one: that is what stops a flaky connection from creating two
subscriptions.

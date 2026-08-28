# web-client

The Next.js web application. **Not generated yet** — this directory is the
placeholder the workspace expects.

## Generate it

From the repository root:

```bash
bunx create-next-app@latest apps/web-client --ts --app --use-bun
```

Then set `"name": "web-client"` in `apps/web-client/package.json` so the root
workspace and the `bun --filter` scripts pick it up, and run `bun install` at
the root.

## Wire it into Bazel

Create `apps/web-client/BUILD.bazel`:

```python
load("//tools/bun:defs.bzl", "bun_install", "bun_task")

bun_install(name = "install")
bun_task(name = "dev", script = "dev")
bun_task(name = "build", script = "build")
bun_task(name = "test", script = "test")
```

Then `bazel run //apps/web-client:dev` runs the app. These targets shell out to
the bun pinned in `//:.bun-version`; see `tools/bun/defs.bzl` for why the JS
side is not hermetic yet.

## Talking to the API

The backend contract is `apps/backend-go/api/openapi/openapi.yaml`. Generate a
typed client from it rather than hand-writing fetch calls:

```bash
bunx openapi-typescript apps/backend-go/api/openapi/openapi.yaml \
  -o packages/api-client/src/schema.ts
```

Two rules matter on the client side:

- **Money is an integer of minor units.** `{"amount": 25000, "currency": "ZMW"}`
  is K250.00. Format for display; never do arithmetic in floats.
- **Never treat a client-side signal as proof of payment.** The UI polls
  `GET /api/v1/payments/{id}` or waits for a push; the subscription becomes
  `ACTIVE` only when the provider confirms.

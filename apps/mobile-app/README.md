# mobile-app

The React Native application. **Not generated yet** — this directory is the
placeholder the workspace expects.

## Generate it

From the repository root:

```bash
bunx create-expo-app@latest apps/mobile-app
```

Then set `"name": "mobile-app"` in `apps/mobile-app/package.json` so the root
workspace and the `bun --filter` scripts pick it up, and run `bun install` at
the root.

> React Native and Metro do not always resolve symlinked workspace packages
> cleanly. If Metro cannot find a shared package from `packages/`, add the
> workspace root to `watchFolders` in `metro.config.js`.

## Wire it into Bazel

Create `apps/mobile-app/BUILD.bazel`:

```python
load("//tools/bun:defs.bzl", "bun_install", "bun_task")

bun_install(name = "install")
bun_task(name = "start", script = "start")
bun_task(name = "ios", script = "ios")
bun_task(name = "android", script = "android")
```

## Talking to the API

The backend contract is `apps/backend-go/api/openapi/openapi.yaml`; generate a
typed client from it into `packages/api-client` and share it with the web app.

Two rules matter on the client side:

- **Money is an integer of minor units.** `{"amount": 25000, "currency": "ZMW"}`
  is K250.00. Format for display; never do arithmetic in floats.
- **Never treat a client-side signal as proof of payment.** Mobile-money
  collections complete out of band: after starting a payment, poll
  `GET /api/v1/payments/{id}` until it reaches a terminal status. The
  subscription becomes `ACTIVE` only when the provider confirms.

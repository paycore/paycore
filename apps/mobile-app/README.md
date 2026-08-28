# mobile-app

The Expo React Native application, generated with `bun create expo-app` on the
default template and left as boilerplate: expo-router with file-based routing,
typed routes, themed components and a two-tab starter screen. No product code
yet.

App identity lives in `app.json`: it is **Paycore**, slug `paycore-mobile`,
bundle id `com.paycore.mobile`, URL scheme `paycore` — the scheme is what a
payment flow deep-links back into.

Routes are `src/app/`, everything else is under `src/` behind the `@/*` alias.
`bun run reset-project` returns the app to a blank slate when you want the
starter screens gone.

## Onboarding

`src/app/onboarding.tsx` is a four-step introduction shown once, before the
tabs. `src/app/(tabs)/_layout.tsx` gates on it: the check reads synchronously
from storage, so the decision happens on the first render and nobody sees a
flash of the tab bar first.

Everything on the screen is driven by one shared value — the pager's
fractional scroll position — so the progress segments, the artwork and the
copy all track the finger rather than snapping when a swipe ends. The artwork
parallaxes further than the text, which reads as depth. The four visuals in
`src/components/onboarding/onboarding-visual.tsx` are drawn from views rather
than images: they stay crisp at any density, invert cleanly between light and
dark, and add nothing to the bundle. They respect the system reduce-motion
setting, holding still instead of looping.

To see it again during development:

```ts
import { useOnboarding } from '@/hooks/use-onboarding';

const { reset } = useOnboarding();
```

## Colour

The palette is strictly monochrome — pure black and white with neutral greys,
no hue anywhere, defined in `src/constants/theme.ts`. Emphasis comes from
contrast, weight and space. `accent` is the high-contrast surface (black on
light, white on dark) and `onAccent` is what sits on it, so a primary control
reads correctly in both schemes without branching at the call site.

## Running it

```bash
bazel run //:bun_install            # once, from the repository root
bazel run //apps/mobile-app:start   # Expo dev server
```

Or straight through bun, from the repository root:

```bash
bun install
bun run mobile        # or: bun --filter mobile-app start
```

Available targets: `start`, `ios`, `android`, `web`, `lint`, `typecheck` — each
one both a package.json script and a `bazel run //apps/mobile-app:<name>`
target. `ios` and `android` need the platform toolchains installed locally, and
`lint` installs an ESLint config on its first run.

> **Typecheck needs the dev server to have run once.** Expo generates
> `expo-env.d.ts` and `.expo/types/router.d.ts` — which supply the CSS-module
> and typed-route declarations — when the dev server starts, and its own
> .gitignore keeps them out of the repository. On a fresh clone, run
> `bun run mobile` once before `bun run typecheck`.

> Metro does not always resolve symlinked workspace packages cleanly. If it
> cannot find a shared package from `packages/`, add the workspace root to
> `watchFolders` in a `metro.config.js`.

## Talking to the API

The backend contract is `apps/backend-go/api/openapi/openapi.yaml`; generate a
typed client from it into `packages/api-client` and share it with the web app.

Note that `localhost` is the device, not your machine: on a simulator use your
LAN address for the API, and on a physical device a tunnel.

Two rules matter on the client side:

- **Money is an integer of minor units.** `{"amount": 25000, "currency": "ZMW"}`
  is K250.00. Format it for display; never do arithmetic in floats.
- **Never treat a client-side signal as proof of payment.** This matters more
  here than on the web: mobile-money collections complete out of band, on the
  customer's handset, and the app never sees them. After starting a payment,
  poll `GET /api/v1/payments/{id}` until it reaches a terminal status. The
  subscription becomes `ACTIVE` only when the provider confirms.

Send an `Idempotency-Key` on every mutating request, and reuse the same key
when retrying one — mobile networks drop requests, and a retry must not create
a second subscription.

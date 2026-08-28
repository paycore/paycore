# packages

Shared TypeScript packages consumed by the apps in `apps/`, managed as bun
workspaces.

The first one to create is likely `api-client`: types and a fetch wrapper
generated from `apps/backend-go/api/openapi/openapi.yaml`, so the web and
mobile apps share one definition of the API rather than drifting apart.

```bash
mkdir -p packages/api-client/src
cd packages/api-client && bun init -y
bunx openapi-typescript ../../apps/backend-go/api/openapi/openapi.yaml -o src/schema.ts
```

Cross-language contracts (events, and any internal gRPC APIs) live in
`//shared/proto` instead — those are the definitions non-TypeScript services
also need.

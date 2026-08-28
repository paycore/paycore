# The worker shares its codebase with the API and runs the background jobs.
#
# Build context is the repository root, so the Go workspace is available.
#
#   docker build -f apps/backend-go/docker/worker.Dockerfile -t paycore-worker .
#
# Bazel builds the same binary hermetically:
#   bazel run //apps/backend-go/docker:worker_image_load

FROM golang:1.27-alpine AS build

WORKDIR /src

# Dependencies are cached in their own layer: source edits do not re-download
# the module graph.
COPY go.work ./
COPY apps/backend-go/go.mod apps/backend-go/go.sum ./apps/backend-go/
RUN --mount=type=cache,target=/go/pkg/mod \
    go work sync

COPY apps/backend-go ./apps/backend-go

# CGO off and a trimmed path produce a static, reproducible binary.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/worker \
        ./apps/backend-go/cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/worker /worker

# Never run as root; distroless "nonroot" is uid 65532.
USER nonroot:nonroot
# Liveness and readiness probes for the orchestrator.
EXPOSE 9090

ENTRYPOINT ["/worker"]

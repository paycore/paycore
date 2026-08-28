# Build context is the repository root, so the Go workspace is available.
#
#   docker build -f apps/backend-go/docker/api.Dockerfile -t paycore-api .
#
# Bazel builds the same binary hermetically:
#   bazel run //apps/backend-go/docker:api_image_load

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
        -o /out/api \
        ./apps/backend-go/cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/api /api

# Never run as root; distroless "nonroot" is uid 65532.
USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/api"]

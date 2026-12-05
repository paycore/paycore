# The local Lipila stand-in, so the full payment lifecycle can run in
# containers alongside the API. This is a development tool and, like the
# stub itself, is not part of any production image.
#
#   docker build -f apps/backend-go/docker/stub.Dockerfile -t paycore-stub .
#
# Build context is the repository root, so the Go workspace is available.

FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.work ./
COPY apps/backend-go/go.mod apps/backend-go/go.sum ./apps/backend-go/
RUN --mount=type=cache,target=/go/pkg/mod \
    go work sync

COPY apps/backend-go ./apps/backend-go

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w" \
        -o /out/lipila-stub \
        ./apps/backend-go/cmd/lipila-stub

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/lipila-stub /lipila-stub

USER nonroot:nonroot
EXPOSE 9095

ENTRYPOINT ["/lipila-stub"]

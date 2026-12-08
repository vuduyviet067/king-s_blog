# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27

# ---- base: module cache ------------------------------------------------------
FROM golang:${GO_VERSION}-alpine AS base
WORKDIR /app
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# ---- dev: hot reload with air (source is bind-mounted) -----------------------
FROM base AS dev
RUN go install github.com/air-verse/air@v1.67.5
EXPOSE 8081
CMD ["air", "-c", ".air.toml"]

# ---- build: static binary ----------------------------------------------------
FROM base AS build
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- runtime: distroless, non-root -------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8081
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 CMD ["/api", "healthcheck"]
ENTRYPOINT ["/api"]
CMD ["serve"]

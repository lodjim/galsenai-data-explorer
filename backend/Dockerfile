# syntax=docker/dockerfile:1.7

# Targets:
#   api      HTTP API server (default)
#   worker   Scheduled Hugging Face catalog sync
#   migrate  goose + SQL migrations, for one-off release/dev migration runs

ARG GO_VERSION=1.24
# goose v3.30+ requires a newer toolchain than the module's minimum.
ARG GOOSE_GO_VERSION=1.26
ARG ALPINE_VERSION=3.21

FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
ARG COMMIT=unknown
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT}" \
      -o /out/ ./cmd/api ./cmd/worker

FROM golang:${GOOSE_GO_VERSION}-alpine AS goose
ARG GOOSE_VERSION=v3.30.2
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOBIN=/out go install -trimpath -ldflags="-s -w" \
      github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

FROM alpine:${ALPINE_VERSION} AS base
RUN addgroup -S app && adduser -S -G app -u 10001 app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
USER app

FROM base AS migrate
COPY --from=goose /out/goose /usr/local/bin/goose
COPY migrations /migrations
ENV GOOSE_DRIVER=postgres \
    GOOSE_MIGRATION_DIR=/migrations
# GOOSE_DBSTRING must be supplied at runtime (never baked into the image).
ENTRYPOINT ["/usr/local/bin/goose"]
CMD ["up"]

FROM base AS worker
COPY --from=build /out/worker /usr/local/bin/worker
ENV APP_ENV=production
ENTRYPOINT ["/usr/local/bin/worker"]

FROM base AS api
COPY --from=build /out/api /usr/local/bin/api
EXPOSE 8080
ENV APP_ENV=production
ENTRYPOINT ["/usr/local/bin/api"]

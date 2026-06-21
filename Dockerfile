# syntax=docker/dockerfile:1

# Build stage: compile a static binary. The pure-Go SQLite driver keeps CGO off,
# so there's no C toolchain to install and the result runs on a scratch image.
FROM golang:1.25-alpine AS build
WORKDIR /src

# Download modules first so this layer caches unless go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Pre-create the data directory owned by the nonroot user. When a fresh named
# volume mounts here, Docker seeds it with this ownership, so the app can write.
RUN mkdir -p /data && chown 65532:65532 /data

# Runtime stage: distroless static, no shell, runs as nonroot.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build --chown=65532:65532 /data /data

ENV HTTP_ADDR=:8080 \
    DB_PATH=/data/deployments.db \
    LOG_LEVEL=info

EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/app/server"]

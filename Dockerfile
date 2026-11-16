# syntax=docker/dockerfile:1

# ---------------------------------------------------------------------------
# Build stage: compile a static, cgo-free binary with the front-end embedded.
# ---------------------------------------------------------------------------
FROM golang:1.24-alpine AS build

WORKDIR /src

# Dependencies first so the module cache survives source-only changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/textai .

# ---------------------------------------------------------------------------
# Runtime stage: minimal image, non-root user, only the binary and the data dir.
# ---------------------------------------------------------------------------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 textai

WORKDIR /app
COPY --from=build /out/textai /usr/local/bin/textai

RUN mkdir -p /app/data && chown -R textai:textai /app
USER textai

ENV TEXTAI_ADDR=:8080 \
    TEXTAI_DB_PATH=/app/data/textai.db \
    TEXTAI_ENV=production

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null || exit 1

ENTRYPOINT ["textai"]

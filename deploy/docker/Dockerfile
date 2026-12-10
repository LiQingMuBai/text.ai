# syntax=docker/dockerfile:1
# ---------------------------------------------------------------------------
# TextAI runtime image.
#
# The deployment package already ships a statically linked linux/amd64 binary,
# so this image needs no Go toolchain — it only carries the binary and a data
# directory. Build context is the package root (see docker-compose.yml).
# ---------------------------------------------------------------------------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 textai

WORKDIR /app
COPY bin/textai /usr/local/bin/textai

RUN mkdir -p /app/data && chown -R textai:textai /app
USER textai

ENV TEXTAI_ADDR=:8090 \
    TEXTAI_DB_PATH=/app/data/textai.db \
    TEXTAI_ENV=production

EXPOSE 8090
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8090/api/v1/health >/dev/null || exit 1

ENTRYPOINT ["textai"]

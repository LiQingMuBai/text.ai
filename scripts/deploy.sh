#!/usr/bin/env sh
#
# TextAI one-command deployment.
#
#   ./scripts/deploy.sh            # local single-binary deployment
#   ./scripts/deploy.sh docker     # docker compose deployment
#   ./scripts/deploy.sh stop       # stop whichever mode is running locally
#
# The script never touches a remote host: it builds and runs on this machine.

set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
BINARY="$ROOT_DIR/textai"
PID_FILE="$ROOT_DIR/data/textai.pid"
LOG_FILE="$ROOT_DIR/data/textai.log"
MODE=${1:-local}

log() { printf '[deploy] %s\n' "$*"; }

require_env() {
    if [ ! -f "$ROOT_DIR/.env" ]; then
        log "no .env found - creating one from .env.example"
        cp "$ROOT_DIR/.env.example" "$ROOT_DIR/.env"
        log "edit $ROOT_DIR/.env (at least TEXTAI_JWT_SECRET) before public use"
    fi
}

stop_local() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE")
        if kill -0 "$pid" 2>/dev/null; then
            log "stopping textai (pid $pid)"
            kill "$pid"
            sleep 1
        fi
        rm -f "$PID_FILE"
    fi
}

start_local() {
    require_env
    log "building $BINARY"
    (cd "$ROOT_DIR" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$BINARY" .)
    mkdir -p "$ROOT_DIR/data"
    log "starting textai, logs -> $LOG_FILE"
    # Use setsid to fully detach from the controlling terminal so the
    # process survives shell/terminal teardown. On macOS setsid is not
    # available, so fall back to perl's POSIX::setsid.
    if command -v setsid >/dev/null 2>&1; then
        (cd "$ROOT_DIR" && setsid ./textai </dev/null >>"$LOG_FILE" 2>&1 & echo $! >"$PID_FILE")
    else
        (cd "$ROOT_DIR" && perl -MPOSIX -e 'setsid or die "setsid: $!"; exec @ARGV' ./textai </dev/null >>"$LOG_FILE" 2>&1 & echo $! >"$PID_FILE")
    fi
    sleep 1
    if kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
        log "textai is running (pid $(cat "$PID_FILE"))"
    else
        log "textai failed to start - check $LOG_FILE"
        exit 1
    fi
}

case "$MODE" in
    local)
        stop_local
        start_local
        ;;
    docker)
        require_env
        log "building and starting via docker compose"
        (cd "$ROOT_DIR" && docker compose up -d --build)
        log "done - check status with: docker compose ps"
        ;;
    stop)
        stop_local
        if command -v docker >/dev/null 2>&1; then
            (cd "$ROOT_DIR" && docker compose down) || true
        fi
        ;;
    *)
        log "unknown mode '$MODE' (expected: local | docker | stop)"
        exit 1
        ;;
esac

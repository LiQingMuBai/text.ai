#!/usr/bin/env bash
# ---------------------------------------------------------------------------
# Shared helpers for the TextAI deployment toolkit.
# This file is meant to be sourced by the other scripts, never run directly.
# ---------------------------------------------------------------------------

set -euo pipefail

# Package root: the directory that contains install.sh and bin/.
PKG_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Where the service is installed. Override with TEXTAI_DIR=... if needed.
INSTALL_DIR="${TEXTAI_DIR:-/opt/textai}"

SERVICE_NAME="textai"
HEALTH_PATH="/api/v1/health"
DEFAULT_PORT="8090"

# Colors: magenta is used for errors instead of red (project-wide design rule),
# yellow for warnings. Disabled automatically when stdout is not a terminal.
if [ -t 1 ]; then
    C_RESET=$'\033[0m'
    C_BOLD=$'\033[1m'
    C_OK=$'\033[32m'
    C_WARN=$'\033[33m'
    C_ERR=$'\033[35m'
    C_INFO=$'\033[36m'
else
    C_RESET=""; C_BOLD=""; C_OK=""; C_WARN=""; C_ERR=""; C_INFO=""
fi

info() { printf '%s[ info ]%s %s\n' "$C_INFO" "$C_RESET" "$*"; }
ok()   { printf '%s[  ok  ]%s %s\n' "$C_OK"   "$C_RESET" "$*"; }
warn() { printf '%s[ warn ]%s %s\n' "$C_WARN" "$C_RESET" "$*" >&2; }
fail() { printf '%s[ FAIL ]%s %s\n' "$C_ERR"  "$C_RESET" "$*" >&2; exit 1; }
step() { printf '\n%s==> %s%s\n' "$C_BOLD$C_INFO" "$*" "$C_RESET"; }

# command exists?
have() { command -v "$1" >/dev/null 2>&1; }

# Refuse to continue unless running as root.
require_root() {
    [ "$(id -u)" -eq 0 ] || fail "需要 root 权限，请使用 sudo 重新执行本脚本。"
}

# Portable in-place sed: GNU sed and BSD/macOS sed take different -i syntax.
sed_i() {
    if sed --version >/dev/null 2>&1; then
        sed -i "$@"
    else
        sed -i '' "$@"
    fi
}

# Read a single key from the .env file without sourcing it (values may contain
# characters that are unsafe to evaluate).
env_value() {
    local key="$1" file="${2:-${WORK_DIR:-$INSTALL_DIR}/.env}" line
    [ -f "$file" ] || return 0
    line="$(grep -E "^[[:space:]]*(export[[:space:]]+)?${key}=" "$file" | tail -n 1)" || return 0
    line="${line#*=}"
    line="${line%\"}"; line="${line#\"}"
    line="${line%\'}"; line="${line#\'}"
    printf '%s' "$line"
}

# Build the local health-check URL from TEXTAI_ADDR.
health_url() {
    local addr port
    addr="$(env_value TEXTAI_ADDR)"
    [ -n "$addr" ] || addr=":${DEFAULT_PORT}"
    port="${addr##*:}"
    printf 'http://127.0.0.1:%s%s' "$port" "$HEALTH_PATH"
}

# Wait until the health endpoint answers or the timeout expires.
wait_health() {
    local url="$1" timeout="${2:-30}" i=0
    while [ "$i" -lt "$timeout" ]; do
        if curl -fsS -o /dev/null "$url" 2>/dev/null; then
            return 0
        fi
        i=$((i + 1))
        sleep 1
    done
    return 1
}

# Point WORK_DIR at the directory that owns the .env file for a given mode.
set_work_dir() {
    case "${1:-}" in
        docker) WORK_DIR="$PKG_DIR" ;;
        *)      WORK_DIR="$INSTALL_DIR" ;;
    esac
    export WORK_DIR
}

# Print the SHA256 of a file (GNU coreutils or BSD shasum).
sha256_of() {
    if have sha256sum; then
        sha256sum "$1" | awk '{print $1}'
    else
        shasum -a 256 "$1" | awk '{print $1}'
    fi
}

# Verify a file against SHA256SUMS in the package root.
verify_sha256() {
    local file="$1" expected actual
    [ -f "$PKG_DIR/SHA256SUMS" ] || return 0
    expected="$(grep -E "bin/textai$" "$PKG_DIR/SHA256SUMS" | awk '{print $1}' | head -n 1)" || return 0
    [ -n "$expected" ] || return 0
    actual="$(sha256_of "$file")"
    if [ "$actual" != "$expected" ]; then
        fail "校验失败：$file 的 SHA256 与 SHA256SUMS 不一致（期望 $expected，实际 $actual）。"
    fi
    ok "SHA256 校验通过"
}

# Detect how the service is currently managed, so update/backup/uninstall work
# for whichever mode the operator chose at install time.
detect_mode() {
    if have systemctl && systemctl list-unit-files "${SERVICE_NAME}.service" >/dev/null 2>&1 \
        && systemctl cat "${SERVICE_NAME}.service" >/dev/null 2>&1; then
        printf 'systemd'
    elif have pm2 && pm2 describe "$SERVICE_NAME" >/dev/null 2>&1; then
        printf 'pm2'
    elif have docker && docker ps -a --format '{{.Names}}' 2>/dev/null | grep -qx "$SERVICE_NAME"; then
        printf 'docker'
    else
        printf 'unknown'
    fi
}

# Restart the service for the given mode.
restart_service() {
    case "$1" in
        systemd) systemctl restart "$SERVICE_NAME" ;;
        pm2)     ( cd "$INSTALL_DIR" && pm2 restart "$SERVICE_NAME" --update-env ) ;;
        docker)  docker restart "$SERVICE_NAME" ;;
        *)       fail "无法识别服务托管方式，请手动重启服务。" ;;
    esac
}

# Stop the service for the given mode.
stop_service() {
    case "$1" in
        systemd) systemctl stop "$SERVICE_NAME" ;;
        pm2)     ( cd "$INSTALL_DIR" && pm2 stop "$SERVICE_NAME" ) ;;
        docker)  docker stop "$SERVICE_NAME" ;;
        *)       return 0 ;;
    esac
}

# Start the service for the given mode.
start_service() {
    case "$1" in
        systemd) systemctl start "$SERVICE_NAME" ;;
        pm2)     ( cd "$INSTALL_DIR" && pm2 start "$SERVICE_NAME" ) ;;
        docker)  docker start "$SERVICE_NAME" ;;
        *)       fail "无法识别服务托管方式，请手动启动服务。" ;;
    esac
}

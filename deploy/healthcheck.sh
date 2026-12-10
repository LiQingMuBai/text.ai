#!/usr/bin/env bash
#
# TextAI 健康巡检。可直接执行，也可加入 crontab 定时检查。
#
#   sudo ./healthcheck.sh
#   */5 * * * * /opt/textai-kit/healthcheck.sh >/dev/null 2>&1 || echo "textai down" | mail -s alert you@example.com
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

MODE="$(detect_mode)"
set_work_dir "$MODE"
URL="$(health_url)"

printf '托管方式 : %s\n' "$MODE"
printf '检查地址 : %s\n' "$URL"

if OUT="$(curl -fsS --max-time 5 "$URL" 2>/dev/null)"; then
    ok "服务正常"
    printf '响应内容 : %s\n' "$OUT"
    exit 0
fi

warn "服务无响应，进程状态如下："
case "$MODE" in
    systemd) systemctl status "$SERVICE_NAME" --no-pager -n 5 2>/dev/null || true ;;
    pm2)     pm2 describe "$SERVICE_NAME" 2>/dev/null | head -n 12 || true ;;
    docker)  docker ps -a --filter "name=$SERVICE_NAME" || true ;;
esac
fail "健康检查失败。"

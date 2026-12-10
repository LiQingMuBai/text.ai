#!/usr/bin/env bash
#
# 从备份恢复 TextAI 数据。会先停止服务，覆盖数据库，再重新启动。
#
#   sudo ./restore.sh backups/textai-backup-20260101-120000.tar.gz
#
# 说明: 只恢复 data/ 目录（数据库）。备份包中的 .env 不会被自动覆盖，
#       如需恢复配置请手动执行:
#         tar xzf <备份包> .env -C /opt/textai
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

ARCHIVE="${1:-}"
[ -n "$ARCHIVE" ] || fail "用法: sudo ./restore.sh <备份文件.tar.gz>"
[ -f "$ARCHIVE" ] || fail "找不到备份文件: $ARCHIVE"
ARCHIVE="$(cd "$(dirname "$ARCHIVE")" && pwd)/$(basename "$ARCHIVE")"

require_root
MODE="$(detect_mode)"
[ "$MODE" != "unknown" ] || fail "未识别到已安装的服务，请先执行 install.sh。"
set_work_dir "$MODE"

step "1/3 停止服务"
stop_service "$MODE" || true
ok "服务已停止"

step "2/3 恢复数据"
case "$MODE" in
    docker)
        docker run --rm \
            -v textai-data:/app/data \
            -v "$ARCHIVE:/restore.tar.gz:ro" \
            alpine sh -c "rm -rf /app/data/* && tar xzf /restore.tar.gz -C /app data"
        ;;
    *)
        rm -f "$INSTALL_DIR"/data/textai.db*
        tar xzf "$ARCHIVE" -C "$INSTALL_DIR" data
        chown -R "$SERVICE_NAME:$SERVICE_NAME" "$INSTALL_DIR/data" 2>/dev/null || true
        ;;
esac
ok "数据已恢复"

step "3/3 启动并检查"
start_service "$MODE"
URL="$(health_url)"
if wait_health "$URL" 45; then
    ok "恢复完成，服务运行正常"
else
    fail "恢复后健康检查未通过，请检查日志。"
fi

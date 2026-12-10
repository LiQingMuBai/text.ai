#!/usr/bin/env bash
#
# 卸载 TextAI 服务。
#
#   sudo ./uninstall.sh              # 停止并移除服务，保留数据与配置
#   sudo ./uninstall.sh --purge      # 连同数据与配置一并删除（不可恢复）
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

PURGE=0
if [ "${1:-}" = "--purge" ]; then
    PURGE=1
fi

require_root
MODE="$(detect_mode)"
set_work_dir "$MODE"

step "1/2 停止并移除服务（$MODE）"
case "$MODE" in
    systemd)
        systemctl disable --now "$SERVICE_NAME" >/dev/null 2>&1 || true
        rm -f "/etc/systemd/system/${SERVICE_NAME}.service"
        systemctl daemon-reload
        ;;
    pm2)
        ( cd "$INSTALL_DIR" 2>/dev/null && pm2 delete "$SERVICE_NAME" ) || true
        pm2 save >/dev/null 2>&1 || true
        ;;
    docker)
        ( cd "$PKG_DIR" && docker compose -f docker/docker-compose.yml down ) || true
        ;;
    *)
        warn "未识别到已安装的服务，跳过这一步。"
        ;;
esac
ok "服务已移除"

step "2/2 清理文件"
if [ "$PURGE" -eq 1 ]; then
    warn "即将删除全部数据与配置（不可恢复）"
    if [ "$MODE" = "docker" ]; then
        docker volume rm textai-data >/dev/null 2>&1 || true
    fi
    rm -rf "$INSTALL_DIR"
    ok "已彻底清理"
else
    info "数据与配置已保留在 $INSTALL_DIR"
    info "如需彻底清理请执行: sudo ./uninstall.sh --purge"
fi

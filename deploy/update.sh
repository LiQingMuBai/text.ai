#!/usr/bin/env bash
#
# 更新 TextAI 二进制（幂等，可反复执行）。
#
#   sudo ./update.sh                    # 使用部署包内的 bin/textai
#   sudo ./update.sh /path/to/textai    # 使用指定的新二进制
#
# 流程: 校验 -> 备份旧版本 -> 替换 -> 重启 -> 健康检查 + 版本比对
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

NEW_BIN="${1:-$PKG_DIR/bin/textai}"

require_root
[ -f "$NEW_BIN" ] || fail "找不到新的二进制文件: $NEW_BIN"

MODE="$(detect_mode)"
[ "$MODE" != "unknown" ] || fail "未识别到已安装的服务，请先执行 install.sh。"
set_work_dir "$MODE"

step "1/4 校验新版本"
if [ "$NEW_BIN" = "$PKG_DIR/bin/textai" ]; then
    verify_sha256 "$NEW_BIN"
else
    info "使用外部二进制，跳过 SHA256SUMS 比对"
fi
NEW_SHA="$(sha256_of "$NEW_BIN")"
info "新版本 SHA256: $NEW_SHA"

step "2/4 备份当前版本"
TS="$(date +%Y%m%d%H%M%S)"
if [ "$MODE" != "docker" ] && [ -f "$INSTALL_DIR/textai" ]; then
    cp -a "$INSTALL_DIR/textai" "$INSTALL_DIR/textai.bak.$TS"
    ok "旧版本已备份: $INSTALL_DIR/textai.bak.$TS"
else
    info "无可备份的旧版本（首次部署或 docker 模式）"
fi

step "3/4 部署新版本并重启"
case "$MODE" in
    systemd|pm2)
        install -m 0755 "$NEW_BIN" "$INSTALL_DIR/textai"
        chown "$SERVICE_NAME:$SERVICE_NAME" "$INSTALL_DIR/textai" 2>/dev/null || true
        restart_service "$MODE"
        ok "服务已重启"
        ;;
    docker)
        ( cd "$PKG_DIR" && docker compose -f docker/docker-compose.yml up -d --build )
        ok "镜像已重建，容器已重启"
        ;;
esac

step "4/4 健康检查"
URL="$(health_url)"
if ! wait_health "$URL" 45; then
    warn "健康检查超时，请查看日志排查。"
    case "$MODE" in
        systemd) warn "  journalctl -u $SERVICE_NAME -n 80 --no-pager" ;;
        pm2)     warn "  pm2 logs $SERVICE_NAME" ;;
        docker)  warn "  docker logs $SERVICE_NAME --tail 80" ;;
    esac
    fail "更新未通过健康检查，可回滚到 $INSTALL_DIR/textai.bak.$TS"
fi
ok "健康检查通过"

# Confirm the running artifact really is the new one.
case "$MODE" in
    systemd|pm2) RUN_SHA="$(sha256_of "$INSTALL_DIR/textai")" ;;
    docker)      RUN_SHA="$(docker exec "$SERVICE_NAME" sha256sum /usr/local/bin/textai 2>/dev/null | awk '{print $1}')" ;;
    *)           RUN_SHA="" ;;
esac
if [ -n "$RUN_SHA" ] && [ "$RUN_SHA" = "$NEW_SHA" ]; then
    ok "线上版本与本地产物一致"
elif [ -n "$RUN_SHA" ]; then
    warn "线上版本 SHA256($RUN_SHA) 与预期($NEW_SHA) 不一致，请人工确认。"
fi

printf '\n%s更新完成%s\n\n' "$C_BOLD$C_OK" "$C_RESET"

#!/usr/bin/env bash
#
# TextAI one-click installer.
#
#   sudo ./install.sh            # systemd (recommended, no extra dependencies)
#   sudo ./install.sh pm2        # PM2 process manager (requires Node.js)
#   sudo ./install.sh docker     # Docker Compose (requires Docker Engine)
#
# Override the install directory with:  sudo TEXTAI_DIR=/srv/textai ./install.sh
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

MODE="${1:-systemd}"

usage() {
    cat <<'EOF'
TextAI 部署脚本

用法:
  sudo ./install.sh [systemd|pm2|docker]

  systemd   使用 Linux 原生服务（推荐，零额外依赖，开机自启 + 崩溃自愈）
  pm2       使用 PM2 进程管理器（需预装 Node.js + npm）
  docker    使用 Docker Compose（需预装 Docker Engine + compose 插件）

可选环境变量:
  TEXTAI_DIR   安装目录，默认 /opt/textai（docker 模式忽略此项）
  TEXTAI_PORT  仅用于提示，实际端口以 .env 中的 TEXTAI_ADDR 为准

EOF
}

# --- helpers ----------------------------------------------------------------

random_hex() {
    if have openssl; then
        openssl rand -hex "${1:-32}"
    else
        head -c "$(( ${1:-32} * 2 ))" /dev/urandom | od -An -tx1 | tr -d ' \n'
    fi
}

random_password() {
    local raw
    if have openssl; then
        raw="$(openssl rand -base64 24)"
    else
        raw="$(head -c 24 /dev/urandom | base64)"
    fi
    printf '%s' "$raw" | tr -dc 'A-Za-z0-9' | cut -c1-16
}

generated_admin_password=""

configure_env() {
    local fresh=0

    if [ -f "$ENV_FILE" ]; then
        ok "已存在 $ENV_FILE，保留现有配置（如需重置请先删除该文件）"
    else
        cp "$PKG_DIR/.env.example" "$ENV_FILE"
        fresh=1
        info "已根据模板生成 $ENV_FILE"
    fi

    # Replace the placeholder JWT secret with a real random value.
    local secret
    secret="$(env_value TEXTAI_JWT_SECRET "$ENV_FILE")"
    if [ -z "$secret" ] || [ "${secret#CHANGE_ME}" != "$secret" ]; then
        sed_i "s|^TEXTAI_JWT_SECRET=.*|TEXTAI_JWT_SECRET=$(random_hex 32)|" "$ENV_FILE"
        ok "已生成随机 JWT 密钥"
    fi

    # Interactive wizard: only on a real terminal and only for a fresh file.
    if [ "$fresh" -eq 1 ] && [ -t 0 ]; then
        local domain pass origins
        printf '\n%s请按提示填写（直接回车 = 保留模板默认值）:%s\n' "$C_BOLD" "$C_RESET"
        read -r -p "  1) 对外访问域名   [https://chat.example.com]: " domain  || true
        read -r -p "  2) 后台管理员密码 [留空自动生成]           : " pass    || true
        read -r -p "  3) 允许嵌入挂件的站点(逗号分隔) [可留空]    : " origins || true
        [ -n "${domain:-}" ]  && sed_i "s|^TEXTAI_PUBLIC_URL=.*|TEXTAI_PUBLIC_URL=${domain}|" "$ENV_FILE"
        [ -n "${origins:-}" ] && sed_i "s|^TEXTAI_ALLOWED_ORIGINS=.*|TEXTAI_ALLOWED_ORIGINS=${origins}|" "$ENV_FILE"
        [ -n "${pass:-}" ]    && sed_i "s|^TEXTAI_ADMIN_PASSWORD=.*|TEXTAI_ADMIN_PASSWORD=${pass}|" "$ENV_FILE"
    fi

    # Still a placeholder password? Generate one and show it at the end.
    local pw
    pw="$(env_value TEXTAI_ADMIN_PASSWORD "$ENV_FILE")"
    if [ -z "$pw" ] || [ "${pw#CHANGE_ME}" != "$pw" ]; then
        pw="$(random_password)"
        sed_i "s|^TEXTAI_ADMIN_PASSWORD=.*|TEXTAI_ADMIN_PASSWORD=${pw}|" "$ENV_FILE"
        generated_admin_password="$pw"
    fi

    chmod 600 "$ENV_FILE"

    local pub
    pub="$(env_value TEXTAI_PUBLIC_URL "$ENV_FILE")"
    case "$pub" in
        *example.com*) warn "TEXTAI_PUBLIC_URL 仍是示例域名，正式上线前请改为真实域名。" ;;
    esac
    ok "配置文件就绪: $ENV_FILE"
}

install_systemd() {
    if ! id -u "$SERVICE_NAME" >/dev/null 2>&1; then
        local nologin=""
        if [ -x /usr/sbin/nologin ]; then nologin=/usr/sbin/nologin; elif [ -x /sbin/nologin ]; then nologin=/sbin/nologin; fi
        if [ -n "$nologin" ]; then
            useradd --system --no-create-home --shell "$nologin" "$SERVICE_NAME"
        else
            useradd --system --no-create-home "$SERVICE_NAME"
        fi
        ok "已创建系统用户 $SERVICE_NAME"
    fi

    chown -R "$SERVICE_NAME:$SERVICE_NAME" "$INSTALL_DIR"
    chmod 600 "$ENV_FILE"

    sed "s|/opt/textai|$INSTALL_DIR|g" "$PKG_DIR/systemd/textai.service" \
        > "/etc/systemd/system/${SERVICE_NAME}.service"
    chmod 0644 "/etc/systemd/system/${SERVICE_NAME}.service"

    systemctl daemon-reload
    systemctl enable "$SERVICE_NAME" >/dev/null 2>&1 || true
    systemctl restart "$SERVICE_NAME"
    ok "systemd 服务已启用并启动"
}

install_pm2() {
    have pm2 || { info "未检测到 pm2，正在全局安装..."; npm install -g pm2; }
    mkdir -p "$INSTALL_DIR/data"
    sed "s|/opt/textai|$INSTALL_DIR|g" "$PKG_DIR/pm2/ecosystem.config.js" \
        > "$INSTALL_DIR/ecosystem.config.js"
    ( cd "$INSTALL_DIR" && pm2 startOrReload ecosystem.config.js )
    pm2 save >/dev/null 2>&1 || true
    ok "pm2 应用已启动"

    if have systemctl; then
        if pm2 startup systemd -u root --hp /root >/dev/null 2>&1; then
            pm2 save >/dev/null 2>&1 || true
            ok "已配置 pm2 开机自启"
        else
            warn "开机自启配置失败，请手动执行: pm2 startup && pm2 save"
        fi
    fi
}

install_docker() {
    ( cd "$PKG_DIR" && docker compose -f docker/docker-compose.yml up -d --build )
    ok "docker 容器已启动"
}

print_summary() {
    local pub user
    pub="$(env_value TEXTAI_PUBLIC_URL)"
    user="$(env_value TEXTAI_ADMIN_USER)"

    printf '\n%s============================================================%s\n' "$C_BOLD$C_OK" "$C_RESET"
    printf '%s  部署完成%s\n' "$C_BOLD$C_OK" "$C_RESET"
    printf '%s============================================================%s\n' "$C_BOLD$C_OK" "$C_RESET"
    printf '  运行方式   : %s\n' "$MODE"
    printf '  对外地址   : %s\n' "$pub"
    printf '  后台入口   : %s/admin/\n' "${pub%/}"
    printf '  管理员账号 : %s\n' "${user:-admin}"
    if [ -n "$generated_admin_password" ]; then
        printf '  管理员密码 : %s%s%s   <-- 请立即妥善保存\n' "$C_WARN" "$generated_admin_password" "$C_RESET"
    else
        printf '  管理员密码 : 见配置文件\n'
    fi
    printf '  配置文件   : %s\n' "$ENV_FILE"
    printf '\n  下一步: 按 README.md 第 6 节配置 Nginx 反向代理与 HTTPS。\n\n'
}

# --- main -------------------------------------------------------------------

case "$MODE" in
    systemd|pm2|docker) ;;
    -h|--help|help) usage; exit 0 ;;
    *) usage; fail "未知的运行方式 '$MODE'" ;;
esac

case "$MODE" in
    docker) WORK_DIR="$PKG_DIR" ;;
    *)      WORK_DIR="$INSTALL_DIR" ;;
esac
ENV_FILE="$WORK_DIR/.env"
export WORK_DIR

require_root

step "1/5 环境自检"
[ -f "$PKG_DIR/bin/textai" ] || fail "缺少程序文件 $PKG_DIR/bin/textai"
verify_sha256 "$PKG_DIR/bin/textai"
case "$MODE" in
    systemd) have systemctl || fail "当前系统没有 systemd，请改用 pm2 或 docker 模式。" ;;
    pm2)     have node || fail "未检测到 Node.js，请先安装 Node.js 后再试。" ;;
    docker)  have docker || fail "未检测到 Docker，请先安装 Docker Engine 后再试。"
             docker compose version >/dev/null 2>&1 || fail "未检测到 docker compose 插件（Docker Compose v2）。" ;;
esac
ok "运行方式: $MODE"

step "2/5 准备程序文件"
if [ "$MODE" = "docker" ]; then
    info "docker 模式直接在 $PKG_DIR 构建镜像，无需落盘到 $INSTALL_DIR"
else
    mkdir -p "$INSTALL_DIR/data"
    install -m 0755 "$PKG_DIR/bin/textai" "$INSTALL_DIR/textai"
    cp -f "$PKG_DIR/.env.example" "$INSTALL_DIR/.env.example"
    ok "程序已部署到 $INSTALL_DIR"
fi

step "3/5 生成配置文件"
configure_env

step "4/5 安装并启动服务（$MODE）"
case "$MODE" in
    systemd) install_systemd ;;
    pm2)     install_pm2 ;;
    docker)  install_docker ;;
esac

step "5/5 健康检查"
url="$(health_url)"
if wait_health "$url" 45; then
    ok "服务响应正常: $url"
else
    warn "健康检查超时，请按以下命令查看日志："
    case "$MODE" in
        systemd) warn "  journalctl -u $SERVICE_NAME -n 80 --no-pager" ;;
        pm2)     warn "  pm2 logs $SERVICE_NAME" ;;
        docker)  warn "  docker logs $SERVICE_NAME" ;;
    esac
fi

print_summary

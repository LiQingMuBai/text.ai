#!/usr/bin/env bash
#
# 备份 TextAI 数据（SQLite 数据库 + 配置文件）。
#
#   sudo ./backup.sh                  # 备份到 ./backups/
#   sudo ./backup.sh /mnt/backup      # 备份到指定目录
#
# 备份内容: data/ 目录（含 textai.db 及 WAL 文件）与 .env 配置文件。
# 注意: 运行中备份为「文件级快照」。对一致性要求极高的场景，建议先停服再备份。
#
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

DEST="${1:-$PKG_DIR/backups}"
MODE="$(detect_mode)"
TS="$(date +%Y%m%d%H%M%S)"
NAME="textai-backup-$TS.tar.gz"

require_root
mkdir -p "$DEST"
DEST="$(cd "$DEST" && pwd)"

step "开始备份（$MODE 模式）"
if [ "$MODE" = "docker" ]; then
    docker run --rm \
        -v textai-data:/app/data:ro \
        -v "$PKG_DIR/.env:/app/.env:ro" \
        -v "$DEST:/backup" \
        alpine sh -c "tar czf /backup/$NAME -C /app data .env"
else
    [ -d "$INSTALL_DIR/data" ] || fail "找不到数据目录 $INSTALL_DIR/data"
    TARGETS="data"
    [ -f "$INSTALL_DIR/.env" ] && TARGETS="data .env"
    # shellcheck disable=SC2086
    tar czf "$DEST/$NAME" -C "$INSTALL_DIR" $TARGETS
fi

ok "备份完成: $DEST/$NAME"
printf '文件大小: %s\n' "$(du -h "$DEST/$NAME" | awk '{print $1}')"

printf '\n恢复方法: sudo ./restore.sh %s\n\n' "$DEST/$NAME"

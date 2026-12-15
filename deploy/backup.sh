#!/usr/bin/env bash
#
# 备份 TextAI 数据（SQLite 数据库 + 配置文件）。
#
#   sudo ./backup.sh                  # 备份到 ./backups/
#   sudo ./backup.sh /mnt/backup      # 备份到指定目录
#
# 备份内容: data/ 目录（含 textai.db、各公司 SQLite 文件及 WAL）与 .env 配置文件。
# 注意: 运行中备份为「文件级快照」。对一致性要求极高的场景，建议先停服再备份。
#
# 独立数据库（BYODB）: 已切换到公司自有 PostgreSQL / MySQL 的公司，其本机
# SQLite 文件是切换后留下的历史残留，真实数据在外部库（备份责任归平台/客户）。
# 本脚本读取租户 registry 识别的这些公司，并在打包时跳过其 <label>.db* 文件，
# 但仍会备份它们的附件目录（附件始终存放在平台磁盘上）。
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
set_work_dir "$MODE"

# external_tenant_labels prints the labels of companies whose data lives in a
# dedicated database. Those companies carry a "dbDriver" in the registry; local
# companies omit it. The registry is a flat JSON array (one object per company,
# keys on their own lines), so a line-oriented awk parse is enough and avoids a
# jq dependency.
external_tenant_labels() {
    local reg="$1"
    [ -f "$reg" ] || return 0
    awk '
        /"label"[[:space:]]*:/    { l=$0; sub(/.*:[[:space:]]*"/,"",l); sub(/".*/,"",l); label=l }
        /"dbDriver"[[:space:]]*:/ { d=$0; sub(/.*:[[:space:]]*"/,"",d); sub(/".*/,"",d); if (d != "") keep=1 }
        /^[[:space:]]*}[,]?[[:space:]]*$/ { if (keep && label != "") print label; keep=0; label="" }
    ' "$reg"
}

# Turn a registry path/dir into a path relative to the archive root, or empty
# when it points outside the backed-up tree (nothing to exclude then).
rel_within() {
    local p="$1" root="$2"
    case "$p" in
        "$root"/*) printf '%s' "${p#"$root"/}" ;;
        /*)        printf '%s' "" ;;
        ./*)       printf '%s' "${p#./}" ;;
        *)         printf '%s' "$p" ;;
    esac
}

TENANTS_FILE_CFG="$(env_value TEXTAI_TENANTS_FILE)"
TENANTS_DIR_CFG="$(env_value TEXTAI_TENANTS_DIR)"
[ -n "$TENANTS_FILE_CFG" ] || TENANTS_FILE_CFG="./data/tenants.json"
[ -n "$TENANTS_DIR_CFG" ]  || TENANTS_DIR_CFG="./data/tenants"

EXCLUDES=()
SKIPPED=()

step "开始备份（$MODE 模式）"
if [ "$MODE" = "docker" ]; then
    REL_DIR="$(rel_within "$TENANTS_DIR_CFG" /app)"
    REG_FILE="$(mktemp)"
    # Read the registry out of the data volume so we can learn which companies
    # use a dedicated database before packing the volume.
    docker run --rm -v textai-data:/app/data:ro alpine \
        cat "/app/$(rel_within "$TENANTS_FILE_CFG" /app)" >"$REG_FILE" 2>/dev/null || true
    while IFS= read -r label; do
        [ -n "$label" ] || continue
        SKIPPED+=("$label")
        EXCLUDES+=(--exclude="${REL_DIR:-data/tenants}/$label.db" \
                   --exclude="${REL_DIR:-data/tenants}/$label.db-wal" \
                   --exclude="${REL_DIR:-data/tenants}/$label.db-shm")
    done < <(external_tenant_labels "$REG_FILE")
    rm -f "$REG_FILE"

    EXCLUDE_FLAGS=""
    if [ "${#EXCLUDES[@]}" -gt 0 ]; then EXCLUDE_FLAGS="${EXCLUDES[*]}"; fi
    # shellcheck disable=SC2086
    docker run --rm \
        -v textai-data:/app/data:ro \
        -v "$PKG_DIR/.env:/app/.env:ro" \
        -v "$DEST:/backup" \
        alpine sh -c "tar czf /backup/$NAME $EXCLUDE_FLAGS -C /app data .env"
else
    [ -d "$INSTALL_DIR/data" ] || fail "找不到数据目录 $INSTALL_DIR/data"
    TARGETS="data"
    [ -f "$INSTALL_DIR/.env" ] && TARGETS="data .env"
    REG_PATH="$(rel_within "$TENANTS_FILE_CFG" "$INSTALL_DIR")"
    [ -n "$REG_PATH" ] || REG_PATH="$INSTALL_DIR/${TENANTS_FILE_CFG#./}"
    REL_DIR="$(rel_within "$TENANTS_DIR_CFG" "$INSTALL_DIR")"
    [ -n "$REL_DIR" ] || REL_DIR="${TENANTS_DIR_CFG#./}"
    while IFS= read -r label; do
        [ -n "$label" ] || continue
        SKIPPED+=("$label")
        EXCLUDES+=(--exclude="$REL_DIR/$label.db" \
                   --exclude="$REL_DIR/$label.db-wal" \
                   --exclude="$REL_DIR/$label.db-shm")
    done < <(external_tenant_labels "$REG_PATH")
    # shellcheck disable=SC2086
    tar czf "$DEST/$NAME" ${EXCLUDES[@]+"${EXCLUDES[@]}"} -C "$INSTALL_DIR" $TARGETS
fi

if [ "${#SKIPPED[@]}" -gt 0 ]; then
    warn "已跳过 ${#SKIPPED[@]} 家使用独立数据库的公司（数据在外部库，另行备份）: ${SKIPPED[*]}"
fi

ok "备份完成: $DEST/$NAME"
printf '文件大小: %s\n' "$(du -h "$DEST/$NAME" | awk '{print $1}')"

printf '\n恢复方法: sudo ./restore.sh %s\n\n' "$DEST/$NAME"

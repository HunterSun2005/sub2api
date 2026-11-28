#!/bin/sh
set -e

# Fix data directory permissions when running as root.
# Docker named volumes / host bind-mounts may be owned by root,
# preventing the non-root sub2api user from writing files.
if [ "$(id -u)" = "0" ]; then
    mkdir -p /app/data
    # Use || true to avoid failure on read-only mounted files (e.g. config.yaml:ro)
    chown -R sub2api:sub2api /app/data 2>/dev/null || true
    # Re-invoke this script as sub2api so the flag-detection below
    # also runs under the correct user.
    exec su-exec sub2api "$0" "$@"
fi

# Compatibility: if the first arg looks like a flag (e.g. --help),
# prepend the default binary so it behaves the same as the old
# ENTRYPOINT ["/app/sub2api"] style.
if [ "${1#-}" != "$1" ]; then
    set -- /app/sub2api "$@"
fi

# fork: 在线更新的二进制持久化到数据卷，容器重建后仍然生效。
# 后台点击"更新"后新二进制写入 $SUB2API_UPDATE_TARGET，并在旁边记录当时镜像二进制的 sha256。
# 启动时仅当镜像未变化才使用它；管理员换了镜像则以新镜像为准（以最后一次操作为准）。
SUB2API_IMAGE_BINARY="${SUB2API_IMAGE_BINARY:-/app/sub2api}"
SUB2API_UPDATE_TARGET="${SUB2API_UPDATE_TARGET:-/app/data/runtime/sub2api}"
export SUB2API_IMAGE_BINARY SUB2API_UPDATE_TARGET
if [ "$1" = "$SUB2API_IMAGE_BINARY" ] && [ -e "$SUB2API_UPDATE_TARGET" ]; then
    marker="$(dirname "$SUB2API_UPDATE_TARGET")/image.sha256"
    image_sum="$(sha256sum "$SUB2API_IMAGE_BINARY" | cut -d' ' -f1)"
    if [ -x "$SUB2API_UPDATE_TARGET" ] && [ -f "$marker" ] && [ "$(cat "$marker")" = "$image_sum" ]; then
        echo "[entrypoint] using online-updated binary: $SUB2API_UPDATE_TARGET"
        shift
        set -- "$SUB2API_UPDATE_TARGET" "$@"
    else
        echo "[entrypoint] image changed (or no update record); using image binary and discarding $SUB2API_UPDATE_TARGET"
        rm -f "$SUB2API_UPDATE_TARGET" "$SUB2API_UPDATE_TARGET.backup" "$marker"
    fi
fi

exec "$@"

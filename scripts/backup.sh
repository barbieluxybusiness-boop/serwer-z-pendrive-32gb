#!/usr/bin/env bash
set -Eeuo pipefail

BACKUP_DIR=${SERVER_BACKUP_DIR:-/var/lib/serwer/backups}
DATA_DIR=${SERVER_DATA_DIR:-/var/lib/serwer/data}
mkdir -p "$BACKUP_DIR"
NAME="server-$(date -u +%Y%m%dT%H%M%SZ).tar.gz"

tar --exclude='.git' --exclude='*.env' -C "$DATA_DIR" -czf "$BACKUP_DIR/$NAME" .

find "$BACKUP_DIR" -maxdepth 1 -type f -name 'server-*.tar.gz' -printf '%T@ %p\n' \
  | sort -nr | tail -n +21 | cut -d' ' -f2- | xargs -r rm -f

printf '%s\n' "$BACKUP_DIR/$NAME"

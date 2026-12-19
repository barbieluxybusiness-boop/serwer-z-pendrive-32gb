#!/usr/bin/env bash
set -Eeuo pipefail

URL=${SERVER_HEALTH_URL:-http://127.0.0.1:8080/health/live}
curl --fail --silent --show-error --max-time 3 "$URL" >/dev/null

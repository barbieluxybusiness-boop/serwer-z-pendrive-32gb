#!/bin/sh
# Bezpieczny start harness. Bez SERVICE_COMMAND skrypt tylko sprawdza gotowość.
set -eu

HARNESS_DIR=${HARNESS_DIR:-$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)}
export HARNESS_DIR

sh "$HARNESS_DIR/healthcheck.sh"

if [ -z "${SERVICE_COMMAND:-}" ]; then
echo "Gotowe. Ustaw SERVICE_COMMAND lokalnie, aby uruchomić własną usługę."
echo "Przykład: SERVICE_COMMAND='python3 -m http.server 8080' sh harness/start.sh"
exit 0
fi

echo "Uruchamiam usługę z lokalnej zmiennej SERVICE_COMMAND..."
exec sh -c "$SERVICE_COMMAND"

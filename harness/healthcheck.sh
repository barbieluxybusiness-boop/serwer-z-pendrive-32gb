#!/bin/sh
# Kontrola stanu harness. Skrypt niczego nie usuwa i nie wypisuje sekretów.
set -eu

HARNESS_DIR=${HARNESS_DIR:-$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)}
MIN_FREE_MB=${MIN_FREE_MB:-512}

if [ ! -d "$HARNESS_DIR" ]; then
echo "BŁĄD: brak katalogu harness: $HARNESS_DIR" >&2
exit 1
fi

if [ ! -w "$HARNESS_DIR" ]; then
echo "BŁĄD: katalog harness nie jest zapisywalny: $HARNESS_DIR" >&2
exit 1
fi

FREE_KB=$(df -Pk "$HARNESS_DIR" | awk 'NR==2 {print $4}')
FREE_MB=$((FREE_KB / 1024))

echo "Harness: $HARNESS_DIR"
echo "Wolne miejsce: ${FREE_MB} MB (minimum: ${MIN_FREE_MB} MB)"

if [ "$FREE_MB" -lt "$MIN_FREE_MB" ]; then
echo "BŁĄD: za mało wolnego miejsca na pendrive." >&2
exit 1
fi

if [ -f "$HARNESS_DIR/config.env" ]; then
echo "Uwaga: znaleziono lokalny config.env — nie commituj go do repozytorium."
fi

echo "OK: harness gotowy."

#!/usr/bin/env bash
set -Eeuo pipefail

URL=${SERVER_URL:-http://127.0.0.1:8080}
DATA_DIR=${SERVER_DATA_DIR:-./data}
SAMPLES=${BENCHMARK_SAMPLES:-100}
mkdir -p "$DATA_DIR"

echo "Serwer 32 GB - benchmark"
printf 'Host: '; uname -n
printf 'CPU: '; grep -m1 'model name' /proc/cpuinfo | cut -d: -f2-
printf 'RAM: '; grep MemTotal /proc/meminfo

echo "HTTP health: $SAMPLES prob"
sum=0
for ((i=0;i<SAMPLES;i++)); do
  ms=$(curl --fail --silent --output /dev/null --write-out '%{time_total}' "$URL/health/live")
  sum=$(awk "BEGIN { print $sum + $ms }")
done
awk "BEGIN { printf \"Srednia latency: %.3f ms\\n\", ($sum/$SAMPLES)*1000 }"

if [[ -r /proc/self/mounts ]]; then
  echo "Endpoint benchmark:"
  curl --fail --silent --request POST "$URL/api/benchmark"
  echo
fi

TEST_FILE="$DATA_DIR/.benchmark-$(date +%s)"
echo "Zapis 16 MiB:"
dd if=/dev/zero of="$TEST_FILE" bs=1M count=16 status=none conv=fsync
sync
rm -f "$TEST_FILE"

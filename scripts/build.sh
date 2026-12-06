#!/usr/bin/env bash
# Үш образды жинап, көлемін шығарады. Тег саясаты: семантикалық нұсқа (1.0.0), "latest" қолданылмайды.
set -euo pipefail
cd "$(dirname "$0")/.."
V="${VERSION:-1.0.0}"
for c in app proxy cache; do
  docker build -t "visitcounter/$c:$V" "./$c"
done
docker images --format 'table {{.Repository}}\t{{.Tag}}\t{{.Size}}' | grep -E 'REPOSITORY|visitcounter'

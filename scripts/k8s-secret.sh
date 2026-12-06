#!/usr/bin/env bash
# Secret қолмен жасалады және репозиторийге түспейді (манифестте мән жоқ).
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f secrets/redis_password.txt ] || { umask 077; head -c 24 /dev/urandom | base64 | tr -d '\n=+/' > secrets/redis_password.txt; }
kubectl create namespace visitcounter --dry-run=client -o yaml | kubectl apply -f -
kubectl -n visitcounter create secret generic redis-password \
  --from-file=redis_password=secrets/redis_password.txt --dry-run=client -o yaml | kubectl apply -f -

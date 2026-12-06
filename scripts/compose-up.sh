#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ ! -f secrets/redis_password.txt ]; then
  umask 077
  head -c 24 /dev/urandom | base64 | tr -d '\n=+/' > secrets/redis_password.txt
  echo "secrets/redis_password.txt жасалды (git-ке түспейді)"
fi
chmod 644 secrets/redis_password.txt
docker compose up -d --build "$@"
docker compose ps

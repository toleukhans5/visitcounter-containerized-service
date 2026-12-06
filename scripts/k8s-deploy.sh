#!/usr/bin/env bash
# kind кластері: scripts/build.sh → бұл скрипт. NetworkPolicy-ді орындау CNI-ға байланысты: кластерде қолдауын алдын ала тексеріңіз (Calico/Cilium).
set -euo pipefail
cd "$(dirname "$0")/.."
V="${VERSION:-1.0.0}"
command -v kind >/dev/null && for c in app proxy cache; do kind load docker-image "visitcounter/$c:$V" --name visitcounter; done
scripts/k8s-secret.sh
kubectl apply -k k8s/
kubectl -n visitcounter rollout status statefulset/cache --timeout=120s
kubectl -n visitcounter rollout status deploy/app deploy/proxy --timeout=120s
kubectl -n visitcounter get pods,svc,networkpolicy
echo "Қатынау: kubectl -n visitcounter port-forward svc/proxy 8080:80 → curl localhost:8080/"

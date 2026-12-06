#!/usr/bin/env bash
# Осалдықтарды сканерлеу (Trivy) және SBOM (Syft, SPDX JSON). Нәтиже reports/ және sbom/ ішіне түседі.
set -euo pipefail
cd "$(dirname "$0")/.."
V="${VERSION:-1.0.0}"
mkdir -p reports sbom
for c in app proxy cache; do
  img="visitcounter/$c:$V"
  trivy image --severity HIGH,CRITICAL --exit-code 0 "$img" | tee "reports/trivy-$c.txt"
  syft "$img" -o spdx-json > "sbom/$c.spdx.json"
  echo "$c: SBOM пакеттері: $(python3 -c "import json,sys; print(len(json.load(open(sys.argv[1]))[\"packages\"]))" sbom/$c.spdx.json)"
done
# Жарияламас бұрын: СЫНИ осалдық болса, құбыр құлайды
for c in app proxy cache; do trivy image --severity CRITICAL --exit-code 1 "visitcounter/$c:$V"; done

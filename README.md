# visitcounter — контейнерленген сервис (СӨЖ №2)

Үш компонент: **proxy** (nginx) → **app** (Go, кіру санағышы) → **cache** (Redis, пароль + AOF).

```
клиент ─► proxy:8080 ─► app:8080 ─► cache:6379
          (frontend+backend)  (backend, internal)
                   ▲ /metrics → Prometheus → Grafana
```

| Эндпоинт | Мақсаты |
|---|---|
| `GET /` | Redis-те `INCR hits`, JSON қайтарады |
| `/healthz` | liveness — тек процесс |
| `/readyz` | readiness — Redis-ке PING |
| `/metrics` | Prometheus форматы (proxy сыртқа бермейді) |

## Құрылым
`app/ proxy/ cache/` — Dockerfile + `.dockerignore` · `compose.yaml` · `k8s/` — манифесттер ·
`monitoring/` — Prometheus, ережелер, Grafana дашборды · `scripts/` — build/scan/check · `docs/metrics.md` — негіздеме.

## Талаптар
Docker 24+ (Compose v2), Trivy, Syft; Kubernetes үшін kind/minikube + kubectl (NetworkPolicy қолдайтын CNI).

## Жинау және жергілікті іске қосу
```bash
scripts/build.sh                      # 3 образ, көлемі шығады
scripts/compose-up.sh                 # secrets/redis_password.txt жасайды, стекті көтереді
curl localhost:8088/                  # {"hits":"1",...}
docker compose logs -f app            # журналдар
docker compose --profile observability up -d   # Grafana: http://localhost:3000
scripts/scan.sh                       # Trivy + SBOM → reports/, sbom/
scripts/check-security.sh             # 11-дәріс чек-парағының 7 тармағы
```

## Kubernetes
```bash
scripts/k8s-deploy.sh                 # образдарды жүктеу, Secret, kubectl apply -k k8s/
kubectl -n visitcounter port-forward svc/proxy 8080:80
```

## Қауіпсіздік шешімдері (қысқаша)
- Барлық образ root емес (app 65532, nginx 101, redis 999); түбір файлдық жүйе тек оқуға; `cap_drop: ALL`; `no-new-privileges`.
- Құпия — файл (Compose secrets / K8s Secret томы); образда да, env-те де жоқ. Манифестте мән жоқ.
- `backend` желісі `internal: true`; K8s-те default-deny + нақты рұқсаттар (proxy→app→cache).
- app тек stdlib қолданады → SBOM-да сыртқы тәуелділік жоқ; distroless базасы.

## Белгілі шектеулер (қорғауда айту керек)
- Базалық образдар нұсқа тегімен бекітілген, **дайджестпен емес** — жинау ортасында `docker buildx imagetools inspect` арқылы дайджест алып, `FROM image@sha256:…` қою керек.
- Образға қол қою (cosign) жасалмаған; тек сканерлеу және SBOM.
- Redis — бір дана (StatefulSet, replicas=1): жоғары қолжетімділік жоқ.
- proxy–app арасы TLS-сіз (кластер ішінде); өндірісте mTLS/service mesh керек.

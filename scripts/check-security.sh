#!/usr/bin/env bash
# 11-дәрістегі чек-парақтың 7 тармағын жұмыс істеп тұрған Compose-стекке қарсы тексереді.
# Алдын ала: scripts/compose-up.sh
set -uo pipefail
cd "$(dirname "$0")/.."
V="${VERSION:-1.0.0}"
pass(){ echo "  [OK]   $*"; }; fail(){ echo "  [FAIL] $*"; RC=1; }
RC=0
CS=$(docker compose ps -q)

echo "1) Образ: сыни осалдықтар жоқ, қабаттарда құпия жоқ"
for c in app proxy cache; do
  trivy image -q --severity CRITICAL --exit-code 1 "visitcounter/$c:$V" >/dev/null && pass "$c: CRITICAL жоқ" || fail "$c: CRITICAL бар"
  docker history --no-trunc "visitcounter/$c:$V" | grep -qiE '(password|secret|token|api[_-]?key)=' && fail "$c: қабатта құпияға ұқсас жол" || pass "$c: қабаттарда құпия жоқ"
done

echo "2) Жинау: көп кезеңді, минималды база, нұсқалар бекітілген"
grep -c '^FROM' app/Dockerfile | xargs -I{} echo "  app/Dockerfile: FROM саны = {} (көп кезеңді)"
grep -hE '^FROM .*:latest' */Dockerfile && fail ":latest табылды" || pass ":latest жоқ"
docker images --format '  {{.Repository}}:{{.Tag}} {{.Size}}' | grep visitcounter

echo "3) Құқықтар: root емес, capabilities тасталған"
for id in $CS; do
  n=$(docker inspect -f '{{.Name}}' "$id"); u=$(docker inspect -f '{{.Config.User}}' "$id")
  caps=$(docker inspect -f '{{.HostConfig.CapDrop}}' "$id")
  [ -n "$u" ] && [ "$u" != "root" ] && [ "$u" != "0" ] && pass "$n USER=$u" || fail "$n root-тан"
  echo "$caps" | grep -q ALL && pass "$n cap_drop=ALL" || fail "$n cap_drop жоқ"
done

echo "4) Файлдық жүйе: түбір тек оқуға"
for id in $CS; do
  n=$(docker inspect -f '{{.Name}}' "$id")
  [ "$(docker inspect -f '{{.HostConfig.ReadonlyRootfs}}' "$id")" = true ] && pass "$n ReadonlyRootfs" || fail "$n жазуға ашық"
done
docker compose exec -T proxy sh -c 'touch /etc/x 2>&1 || true' | grep -qi 'read-only' && pass "proxy: /etc-ке жазу бұғатталған" || fail "proxy: жазу мүмкін"

echo "5) Желі: тек қажетті порттар"
docker compose ps --format '  {{.Service}}: {{.Ports}}'
docker network inspect visitcounter_backend -f '  backend internal={{.Internal}}'

echo "6) Ресурстар: жады/процессор лимиттері"
for id in $CS; do
  echo "  $(docker inspect -f '{{.Name}} mem={{.HostConfig.Memory}} nanoCpus={{.HostConfig.NanoCpus}}' "$id")"
  [ "$(docker inspect -f '{{.HostConfig.Memory}}' "$id")" != 0 ] && pass "лимит бар" || fail "жады лимиті жоқ"
done

echo "7) Құпиялар: образда да, env-те де жоқ"
PW=$(cat secrets/redis_password.txt)
for id in $CS; do
  docker inspect -f '{{json .Config.Env}}' "$id" | grep -qF "$PW" && fail "$id: пароль env-те" || pass "$(docker inspect -f '{{.Name}}' "$id"): env-те пароль жоқ"
done
for c in app proxy cache; do
  docker save "visitcounter/$c:$V" | tar -xO 2>/dev/null | grep -aqF "$PW" && fail "$c: пароль образда" || pass "$c: образда пароль жоқ"
done
exit $RC

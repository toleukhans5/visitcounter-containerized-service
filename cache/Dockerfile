# syntax=docker/dockerfile:1
FROM redis:7.4.12-alpine3.22
# Осал пакеттерді жаңарту және қолданылмайтын gosu-ды жою (60 осалдықтың көзі)
USER root
RUN apk upgrade --no-cache && rm -f /usr/local/bin/gosu
COPY redis.conf /etc/redis/redis.conf
COPY --chmod=755 entrypoint.sh /usr/local/bin/entrypoint.sh
USER redis
EXPOSE 6379
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD sh -c 'REDISCLI_AUTH="$(cat /run/secrets/redis_password)" redis-cli ping | grep -q PONG'
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

# syntax=docker/dockerfile:1

# 1-кезең: Redis конфигурациясы мен entrypoint дайындау
FROM alpine:3.22 AS config
WORKDIR /build
COPY redis.conf ./redis.conf
COPY entrypoint.sh ./entrypoint.sh
RUN chmod 755 entrypoint.sh

# 2-кезең: минималды Redis орындау ортасы
FROM redis:7.4.12-alpine3.22

USER root
RUN apk upgrade --no-cache \
    && rm -f /usr/local/bin/gosu

RUN mkdir -p /etc/redis && chmod 755 /etc/redis
COPY --from=config --chmod=644 /build/redis.conf /etc/redis/redis.conf
RUN chmod 644 /etc/redis/redis.conf && chmod 755 /etc/redis
COPY --from=config --chmod=755 /build/entrypoint.sh /usr/local/bin/entrypoint.sh

USER redis
EXPOSE 6379

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD sh -c 'REDISCLI_AUTH="$(cat /run/secrets/redis_password)" redis-cli ping | grep -q PONG'

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

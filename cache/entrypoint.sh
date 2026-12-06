#!/bin/sh
# Парольді құпия файлынан алып, tmpfs-тегі конфигқа жазады: образда да, env-те де жоқ.
set -eu
umask 077
PW="$(cat /run/secrets/redis_password)"
printf 'requirepass %s\n' "$PW" > /tmp/auth.conf
exec redis-server /etc/redis/redis.conf

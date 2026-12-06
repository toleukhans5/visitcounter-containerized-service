# syntax=docker/dockerfile:1
# nginx Alpine репозиториінен: жаңартулар apk арқылы келеді, Trivy дәл салыстырады.
FROM alpine:3.24.2
RUN apk upgrade --no-cache \
 && addgroup -S -g 10101 nginx \
 && adduser -S -D -H -u 10101 -G nginx -s /sbin/nologin nginx \
 && apk add --no-cache nginx
COPY nginx.conf /etc/nginx/nginx.conf
USER 10101
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD wget -qO- http://127.0.0.1:8080/nginx-health || exit 1
CMD ["nginx", "-e", "/dev/stderr", "-g", "daemon off;"]

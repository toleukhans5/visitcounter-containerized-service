# syntax=docker/dockerfile:1

# 1-кезең: Nginx конфигурациясын дайындау
FROM alpine:3.24.2 AS config
WORKDIR /build
COPY nginx.conf ./nginx.conf
RUN test -s nginx.conf

# 2-кезең: Nginx жұмыс ортасы
FROM alpine:3.24.2

RUN apk upgrade --no-cache \
    && addgroup -S -g 10101 nginx \
    && adduser -S -D -H -u 10101 -G nginx -s /sbin/nologin nginx \
    && apk add --no-cache nginx

COPY --from=config --chmod=644 /build/nginx.conf /etc/nginx/nginx.conf

USER 10101
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/nginx-health || exit 1

CMD ["nginx", "-e", "/dev/stderr", "-g", "daemon off;"]

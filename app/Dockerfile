# syntax=docker/dockerfile:1
# --- 1-кезең: жинау (компилятор қорытынды образға түспейді) ---
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/visitcounter .

# --- 2-кезең: орындау. distroless/static: shell да, пакет менеджері де жоқ ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/visitcounter /visitcounter
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD ["/visitcounter", "healthcheck"]
ENTRYPOINT ["/visitcounter"]

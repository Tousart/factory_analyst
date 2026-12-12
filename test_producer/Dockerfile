# Образ тестового продюсера. Контекст сборки - корень репозитория: модуль берёт пакет sensors
# из backend через replace (../backend), поэтому в образ копируются оба каталога.
# Что попадает в контекст - test_producer/Dockerfile.dockerignore.
FROM golang:1.27-alpine AS build

WORKDIR /build

COPY backend/go.mod backend/go.sum ./backend/
COPY test_producer/go.mod test_producer/go.sum ./test_producer/

WORKDIR /build/test_producer

RUN go mod download

COPY backend/pkg/api ../backend/pkg/api
COPY test_producer/*.go ./

RUN go build -o /build/producer .

FROM alpine:latest AS app

WORKDIR /app

COPY --from=build /build/producer ./producer

ENTRYPOINT ["/app/producer"]

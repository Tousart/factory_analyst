FROM golang:1.27-alpine AS build

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o main ./cmd/factory_analyst/main.go

FROM alpine:latest AS app

WORKDIR /app

COPY --from=build /build/main ./main

ENTRYPOINT ["/app/main"]

# Contexto de build: raiz do repositório
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal ./internal
COPY services/notification-service ./services/notification-service
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./services/notification-service/cmd

FROM alpine:3
RUN adduser -D -u 10001 app
USER app
COPY --from=build /out/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/ai_demo .

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/ai_demo /app/ai_demo
COPY web /app/web
COPY .config-local.ini.example /app/.config-local.ini
EXPOSE 8080
ENTRYPOINT ["/app/ai_demo", "server", "-e", "false", "-r", "/app/.config-local.ini"]

FROM golang:1.27.2 AS builer
WORKDIR /app
COPY . .
# Отключаем CGO для сборки статического бинарника
RUN CGO_ENABLED=0 go build -o main main.go
RUN apt-get update && apt-get install -y curl
RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.20.1/migrate.linux-amd64.tar.gz | tar xvz


FROM alpine:latest
WORKDIR /app
COPY --from=builer /app/main .
COPY --from=builer /app/migrate ./migrate
COPY app.env .
COPY start.sh .
COPY wait-for.sh .
COPY db/migration ./migration

RUN apk add --no-cache netcat-openbsd
RUN chmod +x /app/start.sh /app/wait-for.sh

EXPOSE 8080
CMD [ "/app/main" ]
ENTRYPOINT [ "/app/start.sh" ]
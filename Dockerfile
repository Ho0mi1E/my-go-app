FROM golang:1.27.2 AS builer
WORKDIR /app
COPY . .
# Отключаем CGO для сборки статического бинарника
RUN CGO_ENABLED=0 go build -o main main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builer /app/main .
COPY app.env .

EXPOSE 8080
CMD [ "/app/main" ]
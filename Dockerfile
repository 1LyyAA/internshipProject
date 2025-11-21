# этап сборки
FROM golang:1.25 AS builder
WORKDIR /app

# COPY src/go.mod src/go.sum ./
# RUN go mod download
COPY ./src/go.mod .
RUN go mod download


COPY ./src .
# RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o app main.go

# этап запуска
FROM alpine:latest
WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]

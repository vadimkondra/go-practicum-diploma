# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Устанавливаем зависимости для компиляции
RUN apk add --no-cache git

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/gophermart

# Stage 2: Run
FROM alpine:latest

WORKDIR /root/

# Устанавливаем CA-сертификаты (для HTTPS запросов)
RUN apk --no-cache add ca-certificates tzdata

# Копируем бинарник из builder
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

# Открываем порт
EXPOSE 8080

# Запускаем
CMD ["./server"]
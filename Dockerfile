FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем зависимости первыми для кэширования
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /main ./cmd

# Stage 2: Runtime
FROM alpine:3.19

WORKDIR /app

# Копируем бинарник и миграции
COPY --from=builder /main .
COPY migrations ./migrations
COPY .env .env

# Устанавливаем зависимости для работы с PostgreSQL
RUN apk add --no-cache postgresql-client

EXPOSE 8080

CMD ["./main"]
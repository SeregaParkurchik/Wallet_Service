# Этап сборки
FROM golang:1.24.1-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o wallet-app ./cmd/main.go

# Этап запуска
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/wallet-app .
COPY config.env .
EXPOSE 8080
CMD ["./wallet-app"]
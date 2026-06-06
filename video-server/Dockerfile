# Этап сборки
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server/main.go

# Финальный образ
FROM alpine:3.18

RUN apk add --no-cache ca-certificates tzdata ffmpeg   # <--- добавлено ffmpeg

WORKDIR /app

COPY --from=builder /app/server .

RUN mkdir -p /app/storage/videos

EXPOSE 8080

CMD ["./server"]
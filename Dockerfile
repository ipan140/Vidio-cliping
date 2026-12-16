# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/clipper-server ./cmd/server

# Runtime stage
FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates ffmpeg python3 py3-pip tzdata \
    && pip3 install --no-cache-dir --break-system-packages yt-dlp

COPY --from=builder /app/clipper-server /app/clipper-server
COPY .env.example /app/.env.example

RUN mkdir -p /app/storage/raw /app/storage/subtitles /app/storage/clips

EXPOSE 8080
CMD ["/app/clipper-server"]

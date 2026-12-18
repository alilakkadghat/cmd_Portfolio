FROM golang:1.24-alpine AS builder

WORKDIR /app

# Download dependencies first for better layer caching
COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/ssh-portfolio ./cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/ssh-portfolio /app/ssh-portfolio
COPY data/profile.json /app/data/profile.json

RUN mkdir -p /app/storage

ENV SSH_HOST=0.0.0.0
ENV SSH_PORT=2222
ENV SSH_HOST_KEY=/app/storage/id_ed25519
ENV PROFILE_PATH=/app/data/profile.json
ENV DB_PATH=/app/storage/portfolio.db

EXPOSE 2222

CMD ["/app/ssh-portfolio"]

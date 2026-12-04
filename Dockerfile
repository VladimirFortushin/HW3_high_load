FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /stream-analytics ./cmd/server

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /stream-analytics /app/stream-analytics

EXPOSE 8080

CMD ["/app/stream-analytics"]

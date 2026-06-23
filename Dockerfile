# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o stream-scout

# Runtime stage
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/stream-scout .
COPY --from=builder /app/.env .
COPY --from=builder /app/.env.local .
COPY templates ./templates

EXPOSE 8080

CMD ["./stream-scout"]

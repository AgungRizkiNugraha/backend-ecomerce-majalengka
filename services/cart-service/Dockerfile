FROM golang:1.25.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o cart-service ./cmd/main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/cart-service .
COPY .env .env

EXPOSE 8083

RUN adduser -D appuser
USER appuser

CMD ["./cart-service"]
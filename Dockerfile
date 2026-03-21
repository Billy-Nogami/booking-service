FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /booking-service ./cmd/api

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /booking-service /usr/local/bin/booking-service
COPY migrations /app/migrations

EXPOSE 8080

CMD ["booking-service"]

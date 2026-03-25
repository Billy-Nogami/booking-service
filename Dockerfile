FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /conference-mock ./cmd/conference-mock
RUN CGO_ENABLED=0 GOOS=linux go build -o /booking-service ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /booking-seed ./cmd/seed

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /conference-mock /usr/local/bin/conference-mock
COPY --from=builder /booking-service /usr/local/bin/booking-service
COPY --from=builder /booking-seed /usr/local/bin/booking-seed
COPY migrations /app/migrations

EXPOSE 8080

CMD ["booking-service"]

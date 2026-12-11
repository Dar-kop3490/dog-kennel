FROM golang:1.21-alpine AS builder
WORKDIR /app

COPY common/ ./common/

COPY payment-service/ ./payment-service/

WORKDIR /app/payment-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /payment-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /payment-service /payment-service
EXPOSE 8083
CMD ["/payment-service"]
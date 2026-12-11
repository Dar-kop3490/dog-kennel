FROM golang:1.21-alpine AS builder
WORKDIR /app

COPY common/ ./common/

COPY notification-service/ ./notification-service/

WORKDIR /app/notification-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /notification-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /notification-service /notification-service
EXPOSE 8084
CMD ["/notification-service"]
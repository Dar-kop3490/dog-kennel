FROM golang:1.21-alpine AS builder
WORKDIR /app

COPY common/ ./common/

COPY sales-service/ ./sales-service/

WORKDIR /app/sales-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /sales-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /sales-service /sales-service
EXPOSE 8082
CMD ["/sales-service"]
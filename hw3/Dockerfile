# Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o balance-service main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/balance-service .

RUN mkdir -p /app/data

# on my pc 8080 and 8081 was used
EXPOSE 8082

CMD ["./balance-service"]

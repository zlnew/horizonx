FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o event-worker .

FROM alpine:latest

RUN apk --no-cache add curl ca-certificates
WORKDIR /app
COPY --from=builder /app/event-worker .

EXPOSE 8003
CMD ["./event-worker"]

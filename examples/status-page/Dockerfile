FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o status-page .

FROM alpine:latest

RUN apk --no-cache add curl ca-certificates
WORKDIR /app
COPY --from=builder /app/status-page .

EXPOSE 8002
CMD ["./status-page"]

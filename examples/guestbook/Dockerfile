FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o guestbook .

FROM alpine:latest

RUN apk --no-cache add curl ca-certificates
WORKDIR /app
COPY --from=builder /app/guestbook .

EXPOSE 8001
CMD ["./guestbook"]

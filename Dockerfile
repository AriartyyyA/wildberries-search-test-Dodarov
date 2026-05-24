FROM golang:1.26.3-alpine3.23 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server   ./cmd/server
RUN CGO_ENABLED=0 go build -o producer ./cmd/producer

FROM alpine:3.21
WORKDIR /app
COPY --from=builder /app/server   .
COPY --from=builder /app/producer .
EXPOSE 8080
# Override CMD per service in docker-compose.yml
CMD ["./server"]

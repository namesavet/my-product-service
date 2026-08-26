FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o server ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/server /app/server
COPY config/config.yml /app/config/config.yml
EXPOSE 8080
ENTRYPOINT ["/app/server"]

FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/salestracker ./cmd/salestracker

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
COPY --from=builder /out/salestracker ./salestracker
COPY config.yaml ./config.yaml
COPY migrations ./migrations
COPY web ./web
USER app
EXPOSE 8080
ENTRYPOINT ["/app/salestracker", "--config", "/app/config.yaml", "--env", ""]

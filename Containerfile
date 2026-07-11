FROM golang:1.23-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download 2>/dev/null || true

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o hermes-backend .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates rclone curl

COPY --from=builder /build/hermes-backend /usr/local/bin/hermes-backend
COPY config.json /etc/hermes-backend/config.json

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/hermes-backend"]
CMD []

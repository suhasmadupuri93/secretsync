FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /secretsync ./cmd/secretsync/

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /secretsync /usr/local/bin/secretsync
ENTRYPOINT ["secretsync"]

# Build arg SERVICE: ingestion | processor | api | generator
FROM golang:1.22-alpine AS builder
ARG SERVICE
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /service ./cmd/${SERVICE}

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /service /app/service
ENTRYPOINT ["/app/service"]

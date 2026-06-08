# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/reminder-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/reminder-worker ./cmd/worker

FROM alpine:3.20
RUN adduser -D -H appuser && apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/reminder-api /app/reminder-api
COPY --from=builder /out/reminder-worker /app/reminder-worker
USER appuser
EXPOSE 8000
CMD ["/app/reminder-api"]

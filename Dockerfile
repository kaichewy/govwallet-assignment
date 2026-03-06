FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o govwallet ./cmd/cli

# ---- final stage ----
FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/govwallet .
COPY --from=builder /app/data ./data

ENTRYPOINT ["./govwallet"]

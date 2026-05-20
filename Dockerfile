# ---- State Builder ----
FROM golang:1.26.2-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o fincore-banking-server ./cmd/server

# ---- State Runner ----
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/fincore-banking-server .

EXPOSE 8080

CMD ["./fincore-banking-server"]
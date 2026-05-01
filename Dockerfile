# ── Stage 1: Build ───────────────────────────
FROM golang:1.21-alpine AS builder

WORKDIR /app

# cache deps first
COPY go.mod go.sum ./
RUN go mod download

# copy source
COPY . .

# build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/main.go

# ── Stage 2: Run (tiny image!) ───────────────
FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app/server .
COPY --from=builder /app/.env.example .env

EXPOSE 8080

CMD ["./server"]

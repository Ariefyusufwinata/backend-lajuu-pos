# =========================
# Stage 1: Build
# =========================
FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main .


# =========================
# Stage 2: Runtime
# =========================
FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/main .

COPY .env ./
COPY app/modules/config/authentication/*.pem ./app/modules/config/authentication/

EXPOSE 8080

CMD ["./main"]
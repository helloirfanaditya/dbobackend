# ---------- Builder ----------
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o main ./cmd/api

# ---------- Runtime ----------
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache tzdata
ENV TZ=UTC

COPY --from=builder /app/main .

COPY .env .

EXPOSE 8080
CMD ["./main"]

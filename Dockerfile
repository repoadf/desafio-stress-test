FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /stress-test .

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

COPY --from=builder /stress-test /stress-test

ENTRYPOINT ["/stress-test"]

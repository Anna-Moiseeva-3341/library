#syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app 

COPY go.mod go.sum ./

RUN go mod download 

COPY . .

RUN go build -o main ./cmd/main.go

FROM alpine:3.23

WORKDIR /app 

COPY --from=builder /app/main .

EXPOSE 9095

CMD ["./main"]
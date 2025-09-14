FROM golang:1.25.1-alpine AS builder

WORKDIR /spy-cat-agency

COPY . .

RUN go mod download
RUN go build -tags=viper_bind_struct -o server ./cmd

FROM alpine:latest

WORKDIR /root

COPY --from=builder /spy-cat-agency/server .

CMD ["./server"]

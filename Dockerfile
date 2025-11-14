FROM golang:1.24.8 as builder

WORKDIR /app

COPY . .

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /subscriptions

FROM alpine:latest

COPY --from=builder /subscriptions /subscriptions

COPY .env .env

CMD ["/subscriptions"]

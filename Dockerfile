FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
ENV GOPROXY=https://proxy.golang.org,direct                
RUN go mod download

COPY . .

RUN go build -o main ./cmd/reviews-svc/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8169

CMD ["./main"]
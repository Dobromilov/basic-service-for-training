.PHONY: build run test clean docker-build docker-run

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd

test:
	go test -v ./...

clean:
	rm -rf bin/

docker-build:
	docker build -t ticket-service .

docker-run:
	docker run -p 8169:8169 ticket-service

lint:
	golangci-lint run

deps:
	go mod download
	go mod tidy

test:
	go test ./internal/service/... -v
APP_NAME=profiles-svc-s06
PORT?=8205
IMAGE?=$(APP_NAME)

.PHONY: fmt lint test build run docker-build docker-run

fmt:
	gofmt -w ./cmd ./internal

lint:
	test -z "$$(gofmt -l ./cmd ./internal)"
	go vet ./...

test:
	go test -v ./...

build:
	CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o $(APP_NAME) ./cmd/main.go

run:
	PORT=$(PORT) go run ./cmd/main.go

docker-build: build
	docker build -t $(IMAGE) .

docker-run:
	docker run --rm --cpus=0.5 -p $(PORT):8205 -e PORT=8205 $(IMAGE)

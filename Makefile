BINARY_NAME=logs-service

build:
	go build -o $(BINARY_NAME) ./cmd/main.go

run:
	go run ./cmd/main.go

docker-build:
	docker build -t $(BINARY_NAME) .

docker-run:
	docker run -p 8219:8219 $(BINARY_NAME)

test:
	go test -v ./...
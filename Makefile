BINARY_NAME=orders-grpc-service

.PHONY: build run docker-build docker-run test proto

build:
	go build -o $(BINARY_NAME) ./cmd/main.go

run:
	go run ./cmd/main.go

docker-build:
	docker build -t $(BINARY_NAME) .

docker-run:
	docker run -p 8262:8262 $(BINARY_NAME)

test:
	go test -v ./...

# Генерация кода из .proto файла
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/orders/v1/service.proto
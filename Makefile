.PHONY: build run stop clean

build:
	docker-compose build

run:
	docker-compose up -d

stop:
	docker-compose down

clean:
	docker system prune -f

logs:
	docker-compose logs -f
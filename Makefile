.PHONY: build up down restart test lint fmt clean

up:
	docker compose up -d --build

down:
	docker compose down -v

restart: down up

test:
	go test -v -race ./...

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

clean:
	docker system prune -f
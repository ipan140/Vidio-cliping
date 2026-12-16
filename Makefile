.PHONY: run server worker build test tidy docker-build

APP_NAME=clipper-server

run:
	go run ./cmd/server

server:
	APP_MODE=server go run ./cmd/server

worker:
	APP_MODE=worker go run ./cmd/server

build:
	go build -o $(APP_NAME) ./cmd/server

test:
	go test -v ./...

tidy:
	go mod tidy

docker-build:
	docker build -t clipper-backend:latest .

swagger:
	swag init -g doc.go

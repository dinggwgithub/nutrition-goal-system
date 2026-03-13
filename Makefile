.PHONY: build run clean test swagger

APP_NAME=heterogeneous-group-nutrition
MAIN_PATH=./cmd/server

build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

run:
	go run $(MAIN_PATH)/main.go

clean:
	rm -rf bin/

test:
	go test -v ./...

swagger:
	swag init -g cmd/server/main.go -o docs

deps:
	go mod download
	go mod tidy

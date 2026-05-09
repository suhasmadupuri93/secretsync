.PHONY: build test lint run clean

BINARY=secretsync
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/secretsync/

test:
	go test -v -race -count=1 ./...

lint:
	golangci-lint run ./...

run: build
	./$(BUILD_DIR)/$(BINARY)

clean:
	rm -rf $(BUILD_DIR)

docker-build:
	docker build -t $(BINARY):latest -f deployments/Dockerfile .

docker-up:
	docker-compose -f deployments/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yml down

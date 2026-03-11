BINARY    := samcraw
BUILD_DIR := build
URL       := https://example.com
OUTPUT    := ./downloads

.PHONY: run build test lint format clean

run: build
	./$(BUILD_DIR)/$(BINARY) \
		-url "$(URL)" \
		-output "$(OUTPUT)" \
		-depth 15 \
		-concurrency 5 \
		-delay 500ms

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) .

test:
	go test ./... -count=1 -timeout 60s

lint:
	go tool staticcheck ./...
	go tool govulncheck ./...
	golangci-lint run ./...

format:
	go tool golines -w -m 120 .
	go fmt ./...

clean:
	rm -rf $(BUILD_DIR)

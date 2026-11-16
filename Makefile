BINARY  := textai
PKG     := github.com/masion/textai
LDFLAGS := -s -w

.PHONY: help build run dev test race vet fmt tidy clean docker docker-up docker-down

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## Compile the static single-file binary
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

run: build ## Build then start the server
	./$(BINARY)

dev: ## Start the server without building an artifact
	go run .

test: ## Run the full test suite
	go test ./...

race: ## Run the test suite under the race detector
	go test -race ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format every Go source file
	gofmt -w .

tidy: ## Synchronise go.mod / go.sum
	go mod tidy

clean: ## Remove build output and local runtime data
	rm -rf $(BINARY) data

docker: ## Build the container image
	docker build -t textai:latest .

docker-up: ## Start the stack in the background
	docker compose up -d --build

docker-down: ## Stop the stack
	docker compose down

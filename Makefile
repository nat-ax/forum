export CGO_ENABLED := 1

BINARY_DIR   := bin
BINARY_PATH  := $(BINARY_DIR)/forum
MAIN_PATH    := ./cmd/forum

.PHONY: run test vet fmt fmt-check build clean help check docker-build docker-run docker-stop

help:
	@echo "Literary Lions Forum - Make Commands:"
	@echo "  make run          - Run the app locally"
	@echo "  make test         - Run all tests"
	@echo "  make vet          - Inspect code for bugs"
	@echo "  make fmt          - Format Go code"
	@echo "  make fmt-check    - Check if code is formatted"
	@echo "  make build        - Compile binary to $(BINARY_PATH)"
	@echo "  make clean        - Remove build artifacts and local databases"
	@echo "  make check        - Run all checks (fmt-check, vet, test, build)"
	@echo "  make docker-build - Build Docker container image"
	@echo "  make docker-run   - Start application containers"
	@echo "  make docker-stop  - Stop and remove containers"

run:
	go run $(MAIN_PATH)

test:
	go test -v -race ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

fmt-check:
	test -z "$$(gofmt -l .)"

build:
	@mkdir -p $(BINARY_DIR)
	go build -v -o $(BINARY_PATH) $(MAIN_PATH)

clean:
	rm -rf $(BINARY_DIR) db/*.db*

check: fmt-check vet test build

docker-build:
	docker compose build

docker-run:
	docker compose up

docker-stop:
	docker compose down

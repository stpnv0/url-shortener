.PHONY: build run test lint fmt mocks docker-up docker-down clean

BINARY_NAME=shortener
CMD_PATH=./cmd/shortener
GOLANGCI_LINT_VERSION=v2.15.0
GOLANGCI_LINT_DIR=bin/tools/golangci-lint/$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT=$(GOLANGCI_LINT_DIR)/golangci-lint

build:
	go build -o bin/$(BINARY_NAME) $(CMD_PATH)

run: build
	./bin/$(BINARY_NAME)

test:
	go test ./... -count=1 -race

$(GOLANGCI_LINT):
	GOBIN="$(CURDIR)/$(GOLANGCI_LINT_DIR)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

lint: $(GOLANGCI_LINT)
	"$(GOLANGCI_LINT)" config verify
	"$(GOLANGCI_LINT)" fmt --diff ./...
	"$(GOLANGCI_LINT)" run ./...

fmt: $(GOLANGCI_LINT)
	"$(GOLANGCI_LINT)" fmt ./...

mocks:
	mockery

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down


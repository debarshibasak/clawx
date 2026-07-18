BINARY      := clawx
PKG         := ./...
FIXTURES    := ./testdata/packages
SERVER_PORT ?= 8080

.PHONY: all build test vet tidy fmt clean install smoke help

all: build

build:
	go build -o $(BINARY) .

test:
	go test $(PKG)

vet:
	go vet $(PKG)

tidy:
	go mod tidy

fmt:
	gofmt -s -w .

clean:
	rm -f $(BINARY)

install:
	go install .

# Run the bundled registry server for manual end-to-end testing.
# In another terminal: ./clawx add http://localhost:$(SERVER_PORT) --server
smoke: build
	./$(BINARY) server --dir $(FIXTURES) --port $(SERVER_PORT)

help:
	@echo "Targets:"
	@echo "  build    - compile ./$(BINARY)"
	@echo "  test     - go test $(PKG)"
	@echo "  vet      - go vet $(PKG)"
	@echo "  tidy     - go mod tidy"
	@echo "  fmt      - gofmt -s -w ."
	@echo "  clean    - remove built binary"
	@echo "  install  - go install ."
	@echo "  smoke    - run registry server on :$(SERVER_PORT) against $(FIXTURES)"

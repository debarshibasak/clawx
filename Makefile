BINARY      := clawx
PKG         := ./...
FIXTURES    := ./testdata/packages
SERVER_PORT ?= 8080
VERSION     ?= $(shell git describe --tags --always --dirty)
DIST        := dist
PLATFORMS   := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64

.PHONY: all build test vet tidy fmt clean install smoke release help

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
	rm -rf $(DIST)

install:
	go install .

# Run the bundled registry server for manual end-to-end testing.
# In another terminal: ./clawx add http://localhost:$(SERVER_PORT) --server
smoke: build
	./$(BINARY) server --dir $(FIXTURES) --port $(SERVER_PORT)

# Cross-compile release archives into $(DIST)/ with a checksums file.
release: test
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		out=$(DIST)/$(BINARY)_$(VERSION)_$${os}_$${arch}; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $$out/$(BINARY)$$ext . || exit 1; \
		tar -czf $$out.tar.gz -C $$out $(BINARY)$$ext; \
		rm -rf $$out; \
	done
	cd $(DIST) && shasum -a 256 *.tar.gz > checksums.txt
	@echo "release $(VERSION) written to $(DIST)/"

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
	@echo "  release  - cross-compile archives + checksums into $(DIST)/"

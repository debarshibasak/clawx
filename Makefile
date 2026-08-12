BINARY      := clawx
PKG         := ./...
FIXTURES    := ./testdata/packages
SERVER_PORT ?= 8080
VERSION     ?= $(shell git describe --tags --always --dirty)
DIST        := dist
PLATFORMS   := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64

# Build stamps linked into ./cmd and reported by "clawx version".
MODULE      := github.com/adaptive-scale/clawx
COMMIT      ?= $(shell git rev-parse --short=12 HEAD 2>/dev/null)
DATE        ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS     := -X $(MODULE)/cmd.version=$(VERSION) \
               -X $(MODULE)/cmd.commit=$(COMMIT) \
               -X $(MODULE)/cmd.date=$(DATE)

.PHONY: all build test vet tidy fmt clean install install-latest smoke release help

all: build

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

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
	go install -ldflags "$(LDFLAGS)" .

# Download and install the latest released binary (verifies checksums.txt).
install-latest:
	sh ./install.sh

# Run the bundled registry server for manual end-to-end testing.
# In another terminal: ./clawx add http://localhost:$(SERVER_PORT) --server
smoke: build
	./$(BINARY) server --dir $(FIXTURES) --port $(SERVER_PORT)

# Cross-compile release archives into $(DIST)/ with a checksums file,
# then publish them to a GitHub release for the $(VERSION) tag.
release: test
	@git rev-parse -q --verify "refs/tags/$(VERSION)" >/dev/null || { \
		echo "error: tag $(VERSION) does not exist locally."; \
		echo "create and push it first: git tag -m \"$(BINARY) $(VERSION)\" $(VERSION) && git push origin $(VERSION)"; \
		exit 1; }
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
		out=$(DIST)/$(BINARY)_$(VERSION)_$${os}_$${arch}; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "-s -w $(LDFLAGS)" -o $$out/$(BINARY)$$ext . || exit 1; \
		tar -czf $$out.tar.gz -C $$out $(BINARY)$$ext; \
		rm -rf $$out; \
	done
	cd $(DIST) && shasum -a 256 *.tar.gz > checksums.txt
	@if gh release view $(VERSION) >/dev/null 2>&1; then \
		echo "uploading assets to existing GitHub release $(VERSION)"; \
		gh release upload $(VERSION) $(DIST)/*.tar.gz $(DIST)/checksums.txt --clobber; \
	else \
		echo "creating GitHub release $(VERSION)"; \
		gh release create $(VERSION) $(DIST)/*.tar.gz $(DIST)/checksums.txt --title $(VERSION) --generate-notes; \
	fi
	@echo "release $(VERSION) published"

help:
	@echo "Targets:"
	@echo "  build    - compile ./$(BINARY)"
	@echo "  test     - go test $(PKG)"
	@echo "  vet      - go vet $(PKG)"
	@echo "  tidy     - go mod tidy"
	@echo "  fmt      - gofmt -s -w ."
	@echo "  clean    - remove built binary"
	@echo "  install  - go install ."
	@echo "  install-latest - download and install the latest GitHub release via install.sh"
	@echo "  smoke    - run registry server on :$(SERVER_PORT) against $(FIXTURES)"
	@echo "  release  - cross-compile archives + checksums into $(DIST)/ and upload to a GitHub release"

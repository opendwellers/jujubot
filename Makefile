.PHONY: run build mod test

# Golang Flags
GOFLAGS ?= $(GOFLAGS:)
GO=go

# Build info, injected into pkg/version. CI passes VERSION/COMMIT explicitly
# (the Docker build context has no .git); locally they come from git.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
VERSION_PKG = github.com/opendwellers/jujubot/pkg/version
GO_LINKER_FLAGS ?= -ldflags "-s -w -X $(VERSION_PKG).Version=$(VERSION) -X $(VERSION_PKG).Commit=$(COMMIT)"

mod:
	$(GO) mod download $(GOFLAGS)
	$(GO) mod tidy $(GOFLAGS)

build:
	CGO_ENABLED=0 $(GO) build $(GOFLAGS) $(GO_LINKER_FLAGS) -o bin/jujubot .

test:
	$(GO) vet ./...
	$(GO) test ./...

run:
	$(GO) run $(GOFLAGS) $(GO_LINKER_FLAGS) .

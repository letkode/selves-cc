# The command name and module path come from go.mod, so a rename only
# touches go.mod and cmd/<name>/.
MODULE  := $(shell sed -n 's|^module ||p' go.mod)
NAME    := $(notdir $(MODULE))
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X $(MODULE)/internal/buildinfo.Version=$(VERSION) -X $(MODULE)/internal/buildinfo.Commit=$(COMMIT)

.PHONY: build test vet lint vuln bats docker

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(NAME) ./cmd/$(NAME)
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(NAME).exe ./cmd/$(NAME)

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run

vuln:
	govulncheck ./...

# FILTER narrows the suite to the tests of the phases already done.
bats: build
	SELVES_BIN="$(CURDIR)/bin/$(NAME)" bats --filter-tags core $(if $(FILTER),--filter '$(FILTER)') tests/

# Runs make targets inside the dev container: make docker T="test lint vuln"
docker:
	docker compose run --rm dev make $(T)

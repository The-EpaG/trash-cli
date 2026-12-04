# It is mandatory to use make targets within a POSIX-compliant shell (e.g. bash, zsh, etc.)

ifeq ($(OS),Windows_NT)
# for Windows
	EXE := .exe
else
# for Unix / Unix-like systems
	EXE :=
endif

BUILD_DIR			= .
BINARY_NAME		= trash
BUILD_FILE 		= $(BUILD_DIR)/$(BINARY_NAME)$(EXE)
ENTRY_PKG			= .
BIN						= bin
DIST_DIR			= dist

HOOK_PRE_COMMIT 							= .git/hooks/pre-commit
HOOK_PREPARE_COMMIT_MSG				= .git/hooks/prepare-commit-msg
TOOL_WATCH 										= $(BIN)/CompileDaemon
TOOL_LINT											= $(BIN)/golangci-lint
TOOL_LINT_VERSION							= v2.15.0
# Override this to install golangci-lint from an internal/Forgejo mirror.
GOLANGCI_LINT_INSTALLER			?= https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh
VERSION_PKG										= forgejo.epag-home-internal.duckdns.org/epag/Trash-Cli/internal/version

# The git tag is the single source of truth for the version. When no tag is
# reachable, `git describe` falls back to the commit hash (or "dev").
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS = -X $(VERSION_PKG).Version=$(VERSION)

RELEASE_PLATFORMS = linux/amd64 linux/arm64

ENV_DEV = GO_ENV=dev
ENV_PROD = GO_ENV=prod

.PHONY: all build run tools hooks watch lint fmt check test release version clean deepclean

GO ?= go

all: watch

build:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BUILD_FILE) $(ENTRY_PKG)

run: build
	./$(BUILD_FILE)

watch: build $(TOOL_WATCH)
	$(ENV_DEV) ./$(TOOL_WATCH) -build="make build" -command="./$(BUILD_FILE) $(RUN_CMD)"

test:
	$(GO) test ./...

lint: $(TOOL_LINT)
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not formatted (run 'make fmt'):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	./$(TOOL_LINT) run ./...

fmt:
	gofmt -w .

check: lint test

release:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)
	@set -eu; \
	for platform in $(RELEASE_PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		echo "Building $(BINARY_NAME) $(VERSION) for $$os/$$arch"; \
		GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags "-s -w $(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME) $(ENTRY_PKG); \
		tar -C $(DIST_DIR) -czf $(DIST_DIR)/$(BINARY_NAME)_$(VERSION)_$${os}_$${arch}.tar.gz $(BINARY_NAME); \
		rm $(DIST_DIR)/$(BINARY_NAME); \
	done
	@cd $(DIST_DIR) && sha256sum *.tar.gz > SHA256SUMS

version:
	@echo $(VERSION)

tools: $(TOOL_WATCH) $(TOOL_LINT) hooks

$(TOOL_WATCH):
	@mkdir -p $(BIN)
	GOBIN=$(PWD)/$(BIN) $(GO) install github.com/githubnemo/CompileDaemon@latest

$(TOOL_LINT):
	@mkdir -p $(BIN)
	curl -sSfL $(GOLANGCI_LINT_INSTALLER) | sh -s -- -b $(PWD)/$(BIN) $(TOOL_LINT_VERSION)

hooks: $(HOOK_PRE_COMMIT) $(HOOK_PREPARE_COMMIT_MSG)

$(HOOK_PRE_COMMIT):
	cp pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit

$(HOOK_PREPARE_COMMIT_MSG):
	cp prepare-commit-msg .git/hooks/prepare-commit-msg
	chmod +x .git/hooks/prepare-commit-msg

clean:
	$(GO) clean
	rm -f $(BUILD_FILE)
	rm -rf $(DIST_DIR)

deepclean:
	$(GO) clean -testcache -cache -modcache
	rm -rf $(BIN) $(DIST_DIR) $(BUILD_FILE)

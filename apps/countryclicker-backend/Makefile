.PHONY: proto map check-map phrases check-phrases test test-api check-compile lint lint-ci tidy check-format check-go-format check-migrations setup-tools deadcode dBuild

TEST_TAG := testing

proto:
	@cd ../../countryclicker/proto && buf lint
	@cd proto && buf generate

MAP_DIR := ../../countryclicker/map
MAP_ASSET_DIR := generated/map

map:
	@test -n "$$(ls $(MAP_DIR)/boards/*/board-*.json 2>/dev/null)" || { echo "map: no $(MAP_DIR)/boards/<board>/board-<hash>.json" >&2; exit 1; }
	@rm -rf $(MAP_ASSET_DIR)/boards
	@cp -R $(MAP_DIR)/boards $(MAP_ASSET_DIR)/boards
	@find $(MAP_ASSET_DIR)/boards -type f | sort

check-map:
	@diff -r $(MAP_DIR)/boards $(MAP_ASSET_DIR)/boards >/dev/null || { \
		echo "$(MAP_ASSET_DIR)/boards is not $(MAP_DIR)/boards. Run 'make map'." >&2; \
		exit 1; \
	}

PHRASES_FROM := ../backend/internal/chat/internal/messages/banned.go
PHRASES_TO := generated/phrases/banned.txt

phrases:
	@go run ./cmd/phrases -from $(PHRASES_FROM) -to $(PHRASES_TO)

check-phrases:
	@go run ./cmd/phrases -check -from $(PHRASES_FROM) -to $(PHRASES_TO)

# BASE=<git revision>: also check against a database that ran every migration of that revision.
check-migrations:
	@go run ./cmd/migrationcheck $(if $(BASE),-base $(BASE))

dBuild:
	@docker build -t countryclicker-back:local .

REAPER := $(if $(GITHUB_ACTIONS),TESTCONTAINERS_RYUK_DISABLED=true,TESTCONTAINERS_RYUK_RECONNECTION_TIMEOUT=1m)
TEST := $(REAPER) go test -v -trimpath -vet=off -tags $(TEST_TAG)
PKGS := ./...

# bash -o pipefail, not .SHELLFLAGS: macOS ships GNU Make 3.81.
test:
	@bash -o pipefail -c '$(TEST) $(PKGS) | sed "/no test files/d"'

# These tests read deploy/ and countryclicker/proto/ outside the module, invisible to Go's test cache.
test-api:
	@$(TEST) -count=1 ./cmd/api

COMPILE_PKGS := ./cmd/...
check-compile:
	@go list -trimpath -buildvcs=false -export -test -tags $(TEST_TAG) $(COMPILE_PKGS) >/dev/null

DEADCODE := go run golang.org/x/tools/cmd/deadcode@v0.50.0

deadcode:
	@set -e; tagged=$$(grep -rl --include='*.go' '^//go:build .*$(TEST_TAG)' . | sed 's|^\./||'); \
	found=$$($(DEADCODE) ./...); \
	if [ -n "$$tagged" ]; then \
		with_tests=$$($(DEADCODE) -test -tags $(TEST_TAG) ./...); \
		for f in $$tagged; do \
			found=$$(printf '%s\n%s' "$$found" "$$(printf '%s\n' "$$with_tests" | grep "^$$f:" || true)"); \
		done; \
	fi; \
	found=$$(printf '%s\n' "$$found" | grep -v '^$$' || true); \
	if [ -n "$$found" ]; then \
		printf '%s\n' "$$found"; \
		echo; \
		echo 'dead code: delete it, or give it a caller.'; \
		exit 1; \
	fi

# CI's lint job reads the same two pins: the action takes .golangci-lint-version, setup-go takes go.mod's go line.
# The linter reads what that Go compiled, so another Go can make it fail or find other things.
GOLANGCI_LINT_VERSION := $(shell cat .golangci-lint-version)
GOLANGCI_LINT_BIN := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)
GOLANGCI_LINT := GOTOOLCHAIN=go$(shell sed -n 's/^go //p' go.mod) $(GOLANGCI_LINT_BIN)

# Reuse the pinned release across worktrees. Publish both the executable and the link
# by rename so concurrent format and lint checks only see complete installs.
$(GOLANGCI_LINT_BIN):
	@set -e; \
	cache="$${XDG_CACHE_HOME:-$$HOME/.cache}/clickplanet/$$(uname -s)-$$(uname -m)"; \
	mkdir -p bin "$$cache"; \
	tmp=$$(mktemp -d "$$cache/.install.XXXXXX"); trap 'rm -rf "$$tmp"' EXIT; \
	if [ ! -x "$$cache/$(@F)" ]; then \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_LINT_VERSION)/install.sh \
			-o "$$tmp/install.sh"; \
		sh "$$tmp/install.sh" -b "$$tmp" $(GOLANGCI_LINT_VERSION); \
		mv -f "$$tmp/golangci-lint" "$$cache/$(@F)"; \
	fi; \
	ln -s "$$cache/$(@F)" "$$tmp/link"; \
	mv -f "$$tmp/link" "$@"

setup-tools: $(GOLANGCI_LINT_BIN)

lint: $(GOLANGCI_LINT_BIN)
	@$(GOLANGCI_LINT) run --timeout=10m

lint-ci: $(GOLANGCI_LINT_BIN)
	@$(GOLANGCI_LINT) run --timeout=10m --allow-parallel-runners

tidy: $(GOLANGCI_LINT_BIN)
	@go mod tidy
	@$(GOLANGCI_LINT) fmt

FILES :=

# golangci-lint fmt --diff exits 0 either way, so test its output.
check-go-format: $(GOLANGCI_LINT_BIN)
	@out=$$($(GOLANGCI_LINT) fmt --diff $(FILES) 2>&1) || { printf '%s\n' "$$out"; exit 1; }; \
	if [ -n "$$out" ]; then \
		echo "These files are not formatted. Run 'make tidy':"; \
		printf '%s\n' "$$out" | grep '^diff ' | awk '{print "  " $$3}'; \
		exit 1; \
	fi

check-format: check-go-format
	@go mod tidy -diff || { \
		echo "go.mod or go.sum is not tidy. Run 'make tidy' and commit the result."; \
		exit 1; }

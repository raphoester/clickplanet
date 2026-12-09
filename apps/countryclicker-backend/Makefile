.PHONY: proto map check-map phrases check-phrases test lint lint-ci tidy check-format check-migrations setup-tools deadcode dBuild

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

# bash -o pipefail, not .SHELLFLAGS: macOS ships GNU Make 3.81.
test:
	@bash -o pipefail -c "TESTCONTAINERS_RYUK_RECONNECTION_TIMEOUT=1m go test -v -trimpath -vet=off -tags $(TEST_TAG) ./... | grep -v 'no test files'"

DEADCODE := go run golang.org/x/tools/cmd/deadcode@v0.50.0

deadcode:
	@tagged=$$(grep -rl --include='*.go' '^//go:build .*$(TEST_TAG)' . | sed 's|^\./||'); \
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

# Installs into a temporary directory first, because pre-push runs two targets that need it at once.
$(GOLANGCI_LINT_BIN):
	@mkdir -p bin
	@tmp=$$(mktemp -d bin/.install.XXXXXX) && \
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_LINT_VERSION)/install.sh \
		| sh -s -- -b $$tmp $(GOLANGCI_LINT_VERSION) && \
	mv $$tmp/golangci-lint $@ && rm -rf $$tmp

setup-tools: $(GOLANGCI_LINT_BIN)

lint: $(GOLANGCI_LINT_BIN)
	@$(GOLANGCI_LINT) run --timeout=10m

lint-ci: $(GOLANGCI_LINT_BIN)
	@$(GOLANGCI_LINT) run --timeout=10m --allow-parallel-runners

tidy: $(GOLANGCI_LINT_BIN)
	@go mod tidy
	@$(GOLANGCI_LINT) fmt

# golangci-lint fmt --diff exits 0 either way, so test its output.
check-format: $(GOLANGCI_LINT_BIN)
	@out=$$($(GOLANGCI_LINT) fmt --diff 2>&1); \
	if [ -n "$$out" ]; then \
		echo "These files are not formatted. Run 'make tidy':"; \
		printf '%s\n' "$$out" | grep '^diff ' | awk '{print "  " $$3}'; \
		exit 1; \
	fi
	@go mod tidy -diff || { \
		echo "go.mod or go.sum is not tidy. Run 'make tidy' and commit the result."; \
		exit 1; }

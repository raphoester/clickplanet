.PHONY: proto map check-map phrases check-phrases test lint tidy check-format check-migrations setup-tools deadcode dBuild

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
	@bash -o pipefail -c "go test -v -trimpath -tags $(TEST_TAG) ./... | grep -v 'no test files'"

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

GOLANGCI_LINT_VERSION := v2.13.1

lint:
	@golangci-lint run --timeout=10m

tidy:
	@go mod tidy
	@golangci-lint fmt

# golangci-lint fmt --diff exits 0 either way, so test its output.
check-format:
	@out=$$(golangci-lint fmt --diff 2>&1); \
	if [ -n "$$out" ]; then \
		echo "These files are not formatted. Run 'make tidy':"; \
		printf '%s\n' "$$out" | grep '^diff ' | awk '{print "  " $$3}'; \
		exit 1; \
	fi
	@go mod tidy -diff || { \
		echo "go.mod or go.sum is not tidy. Run 'make tidy' and commit the result."; \
		exit 1; }

setup-tools:
	@curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh \
		| sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION)

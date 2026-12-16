.PHONY: context-map proto map quiz flags moderation letters test test-api test-routes check-compile lint lint-ci check-conventions tidy check-format check-go-format check-quiz check-flags check-moderation check-migrations setup-tools deadcode dBuild vpn-lists disposable-domains historic-scripts fish zernio zernio-spec metrics

TEST_TAG := testing

# Every admin.proto, with its comments: the connector's tools are its methods, and a method's comment is its
# tool's description (internal/mcp).
ADMIN_PROTOS := $(wildcard ../../proto/*/*/admin.proto)

proto:
	@cd ../../proto && buf lint
	@cd proto && buf generate
	@buf build ../../proto $(addprefix --path ,$(ADMIN_PROTOS)) --as-file-descriptor-set -o generated/descriptors/admin.binpb

MAP_DIR := ../../map
MAP_ASSET_DIR := generated/map

map:
	@test -n "$$(ls $(MAP_DIR)/boards/*/board-*.json 2>/dev/null)" || { echo "map: no $(MAP_DIR)/boards/<board>/board-<hash>.json" >&2; exit 1; }
	@rm -rf generated/map/boards generated/map/carries
	@cp -R $(MAP_DIR)/boards $(MAP_ASSET_DIR)/boards
	@cp -R $(MAP_DIR)/carries $(MAP_ASSET_DIR)/carries
	@find $(MAP_ASSET_DIR)/boards $(MAP_ASSET_DIR)/carries -type f | sort

QUIZ_DIR := ../../quiz
QUIZ_ASSET_DIR := generated/quiz

quiz:
	@test -f $(QUIZ_DIR)/bank.json || { echo "quiz: no $(QUIZ_DIR)/bank.json" >&2; exit 1; }
	@mkdir -p $(QUIZ_ASSET_DIR)
	@cp $(QUIZ_DIR)/bank.json $(QUIZ_ASSET_DIR)/
	@ls $(QUIZ_ASSET_DIR)/bank.json

check-quiz:
	@cmp -s $(QUIZ_DIR)/bank.json $(QUIZ_ASSET_DIR)/bank.json || { \
		echo "$(QUIZ_ASSET_DIR)/bank.json is not $(QUIZ_DIR)/bank.json. Run 'make quiz'." >&2; \
		exit 1; \
	}

FLAGS_FILE := ../frontend/static/countries/countries.json
FLAGS_ASSET_DIR := generated/flags

# The flags the game ships with are the page's: the backend embeds a copy of its file.
flags:
	@test -f $(FLAGS_FILE) || { echo "flags: no $(FLAGS_FILE)" >&2; exit 1; }
	@cp $(FLAGS_FILE) $(FLAGS_ASSET_DIR)/countries.json
	@ls $(FLAGS_ASSET_DIR)/countries.json

check-flags:
	@cmp -s $(FLAGS_FILE) $(FLAGS_ASSET_DIR)/countries.json || { \
		echo "$(FLAGS_ASSET_DIR)/countries.json is not $(FLAGS_FILE). Run 'make flags'." >&2; \
		exit 1; \
	}

MODERATION_DOC := ../../docs/moderation.md
MODERATION_ASSET_DIR := generated/moderation

# The chat's judge sends the policy to Claude with every report: the copy it embeds is the doc's.
moderation:
	@test -f $(MODERATION_DOC) || { echo "moderation: no $(MODERATION_DOC)" >&2; exit 1; }
	@cp $(MODERATION_DOC) $(MODERATION_ASSET_DIR)/moderation.md
	@ls $(MODERATION_ASSET_DIR)/moderation.md

check-moderation:
	@cmp -s $(MODERATION_DOC) $(MODERATION_ASSET_DIR)/moderation.md || { \
		echo "$(MODERATION_ASSET_DIR)/moderation.md is not $(MODERATION_DOC). Run 'make moderation'." >&2; \
		exit 1; \
	}

# The network the vandal squad reads painted letters with, taught on fonts fetched once and on the letters players painted
# (docs/vandalsquad.md). About ten minutes.
letters:
	@go run ./cmd/letters

# BASE=<git revision>: also check against a database that ran every migration of that revision (docs/migrations.md).
context-map:
	@go run ./cmd/contextmap docs -dir . -out docs

check-migrations:
	@go run ./cmd/migrationcheck $(if $(BASE),-base $(BASE))

dBuild:
	@docker build -t clickplanet-back:local .

# Use the same flags for a focused run and the full suite so Go can reuse results across worktrees.
REAPER := $(if $(GITHUB_ACTIONS),TESTCONTAINERS_RYUK_DISABLED=true,TESTCONTAINERS_RYUK_RECONNECTION_TIMEOUT=1m)
TEST := $(REAPER) go test -v -trimpath -vet=off -tags $(TEST_TAG)
PKGS := ./...

# bash -o pipefail, not .SHELLFLAGS: macOS ships GNU Make 3.81.
test:
ifdef SHARD
	@bash -eo pipefail -c 'packages=$$(go list -find -buildvcs=false -tags $(TEST_TAG) ./... | awk -v shard=$(SHARD) -f tools/shard.awk); \
		if [ -n "$$packages" ]; then $(TEST) -parallel=8 $$packages | sed "/no test files/d"; fi'
ifeq ($(firstword $(subst /, ,$(SHARD))),1)
	@$(TEST) -count=1 ./cmd/api
endif
else
	@bash -o pipefail -c '$(TEST) $(PKGS) | sed "/no test files/d"'
endif

# These tests read deploy/ and proto/ outside the module, invisible to Go's test cache.
test-api:
	@$(TEST) -count=1 ./cmd/api

# This is the only test that reads proto/. Run it without linking every module into the API.
test-routes:
	@cd cmd/api && $(TEST) -count=1 caddy_test.go

# Compile the entry points, their tests and everything they import without linking or booting the stack.
COMPILE_PKGS := ./cmd/... ./e2e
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
GO_TOOLCHAIN := go$(shell sed -n 's/^go //p' go.mod)
GOLANGCI_LINT := GOTOOLCHAIN=$(GO_TOOLCHAIN) $(GOLANGCI_LINT_BIN)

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

# Loading the custom rules through gocritic ran go env once per package.
check-conventions:
	@GOTOOLCHAIN=$(GO_TOOLCHAIN) GOFLAGS="$(GOFLAGS) -tags=$(TEST_TAG)" go run ./tools/conventions ./...

lint: $(GOLANGCI_LINT_BIN) check-conventions
	@$(GOLANGCI_LINT) run --timeout=10m

lint-ci: $(GOLANGCI_LINT_BIN) check-conventions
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

VPN_LISTS_URL := https://raw.githubusercontent.com/X4BNet/lists_vpn/main/output
VPN_LISTS_DIR := internal/shared/cpipblock/cpdata
VPN_PROVIDERS_API := https://api.github.com/repos/Joe12387/open-source-vpn-ip-lists/contents/
VPN_AZ0_URL := https://az0-vpnip-public.oooninja.com/ip.txt
TOR_EXITS_URL := https://check.torproject.org/torbulkexitlist
VPN_NETNAMES := MOZILLA-FIREFOX-VPN Interhive
VPN_RDAP_SERVERS := https://rdap.db.ripe.net https://rdap.arin.net/registry
WARP_NETNAME := CLOUDFLAREWARP
WARP_RDAP_SERVER := https://rdap.db.ripe.net
CLOUDFLARE_GEOFEED_URL := https://api.cloudflare.com/local-ip-ranges.csv
PRIVATE_RELAY_URL := https://mask-api.icloud.com/egress-ip-ranges.csv
TO_PREFIX := awk '$$1 ~ /^[0-9a-fA-F:.]+$$/ { print $$1 (index($$1, ":") ? "/128" : "/32") }'

vpn-lists:
	@command -v jq >/dev/null || { echo "vpn-lists needs jq" >&2; exit 1; }
	@curl -sSf $(VPN_LISTS_URL)/vpn/ipv4.txt        -o $(VPN_LISTS_DIR)/vpn_ipv4.txt
	@curl -sSf $(VPN_LISTS_URL)/vpn/ipv6.txt        -o $(VPN_LISTS_DIR)/vpn_ipv6.txt
	@curl -sSf $(VPN_LISTS_URL)/datacenter/ipv4.txt -o $(VPN_LISTS_DIR)/datacenter_ipv4.txt
	@curl -sSf $(VPN_LISTS_URL)/datacenter/ipv6.txt -o $(VPN_LISTS_DIR)/datacenter_ipv6.txt
	@set -e; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
		curl -sSf $(VPN_PROVIDERS_API) -o "$$tmp/index.json"; \
		for u in $$(jq -r '.[] | select(.name | endswith(".txt")) | .download_url' "$$tmp/index.json"); do \
			curl -sSf "$$u" >> "$$tmp/providers"; \
		done; \
		$(TO_PREFIX) "$$tmp/providers" > $(VPN_LISTS_DIR)/vpn_providers.txt; \
		curl -sSf $(VPN_AZ0_URL) -o "$$tmp/az0"; \
		$(TO_PREFIX) "$$tmp/az0" > $(VPN_LISTS_DIR)/vpn_az0.txt; \
		curl -sSf $(TOR_EXITS_URL) -o "$$tmp/tor"; \
		$(TO_PREFIX) "$$tmp/tor" > $(VPN_LISTS_DIR)/tor_exits.txt; \
		: > "$$tmp/netnames"; \
		for name in $(VPN_NETNAMES); do for server in $(VPN_RDAP_SERVERS); do \
			code=$$(curl -sS "$$server/ips?name=$$name" -o "$$tmp/rdap.json" -w '%{http_code}'); \
			case $$code in \
				200) jq -r '.ipSearchResults[]?.cidr0_cidrs[]? | "\(.v4prefix // .v6prefix)/\(.length)"' "$$tmp/rdap.json" >> "$$tmp/netnames";; \
				404) ;; \
				*) echo "$$server: $$name answered HTTP $$code" >&2; exit 1;; \
			esac; \
		done; done; \
		mv "$$tmp/netnames" $(VPN_LISTS_DIR)/vpn_netnames.txt; \
		curl -sSf "$(WARP_RDAP_SERVER)/ips?name=$(WARP_NETNAME)" -o "$$tmp/rdap.json"; \
		jq -r '.ipSearchResults[]?.cidr0_cidrs[]? | "\(.v4prefix // .v6prefix)/\(.length)"' "$$tmp/rdap.json" > "$$tmp/warp"; \
		curl -sSf $(CLOUDFLARE_GEOFEED_URL) -o "$$tmp/geofeed.csv"; \
		cut -d, -f1 "$$tmp/geofeed.csv" >> "$$tmp/warp"; \
		curl -sSf $(PRIVATE_RELAY_URL) -o "$$tmp/relay.csv"; \
		cut -d, -f1 "$$tmp/relay.csv" > "$$tmp/relay"; \
		go run ./cmd/prefixdiff -keep "$$tmp/warp" -remove "$$tmp/relay" > "$$tmp/cloudflare_warp"; \
		mv "$$tmp/cloudflare_warp" $(VPN_LISTS_DIR)/cloudflare_warp.txt
	@wc -l $(VPN_LISTS_DIR)/*.txt

DISPOSABLE_DOMAINS_URL := https://raw.githubusercontent.com/disposable-email-domains/disposable-email-domains/main/disposable_email_blocklist.conf
DISPOSABLE_DOMAINS_FILE := internal/auth/internal/signin/embedded_disposable_domains/disposable_email_blocklist.conf

disposable-domains:
	@curl -sSf $(DISPOSABLE_DOMAINS_URL) -o $(DISPOSABLE_DOMAINS_FILE)
	@wc -l $(DISPOSABLE_DOMAINS_FILE)

IDENTIFIER_TYPES_URL := https://www.unicode.org/Public/security/latest/IdentifierType.txt
HISTORIC_SCRIPTS_FILE := internal/shared/cpscripts/historic.txt

historic-scripts:
	@set -e; tmp=$$(mktemp); trap 'rm -f "$$tmp"' EXIT; \
		curl -sSf $(IDENTIFIER_TYPES_URL) -o "$$tmp"; \
		{ sed -n '1,/^# Version:/p' "$$tmp"; \
			echo "#"; \
			echo "# Only the lines whose Identifier_Type is Exclusion: the historic scripts. Kept by make historic-scripts."; \
			echo; \
			awk -F'#' '/^[0-9A-F]/ && $$1 ~ /Exclusion/' "$$tmp"; } > $(HISTORIC_SCRIPTS_FILE)
	@grep -c '^[0-9A-F]' $(HISTORIC_SCRIPTS_FILE)

FISH_URL := https://files.isimip.org/ISIMIP2a/OutputData/marine-fishery_global/MACROECOLOGICAL/gfdl-reanalysis/historical/macroecological_gfdl-reanalysis_nobc_hist_w-diaz_no-fishing_no-oa_tcb_global_annual_1959_2004.nc4
FISH_FILE := internal/planet/internal/fish/biomass.bin

fish:
	@set -e; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
		curl -sSfL $(FISH_URL) -o "$$tmp/tcb.nc4"; \
		go run ./cmd/fish -in "$$tmp/tcb.nc4" -out $(FISH_FILE)
	@ls -l $(FISH_FILE)

OAPI_CODEGEN := go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0
ZERNIO_SPEC_URL := https://zernio.com/openapi.json
ZERNIO_DIR := internal/shared/cpzernio
ZERNIO_SPEC := $(ZERNIO_DIR)/openapi.json

zernio-spec:
	@command -v jq >/dev/null || { echo "zernio-spec needs jq" >&2; exit 1; }
	@curl -sSf $(ZERNIO_SPEC_URL) -o $(ZERNIO_SPEC)
	@jq -r '"zernio api " + .info.version' $(ZERNIO_SPEC)

zernio:
	@$(OAPI_CODEGEN) -config $(ZERNIO_DIR)/oapi-codegen.yaml $(ZERNIO_SPEC)
	@ls $(ZERNIO_DIR)/client.gen.go

METRIC ?= .

metrics:
	@docker compose -f ../../deploy/vps/docker-compose.yaml exec -T backend \
		wget -qO- localhost:8080/metrics | grep -E '$(METRIC)'

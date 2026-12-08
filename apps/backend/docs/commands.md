# Commands

```bash
# Run all tests. The postgres store tests start a postgres:16-alpine container, so Docker must be running
make test
# or: go test -tags testing ./... | grep -v 'no test files'
# One CI runner's share of the packages: the second of every six
make test SHARD=2/6

# Run a single test
go test -tags testing ./internal/planet/internal/clicks/usecases/click_usecase/... -run TestName

# Run the concurrency-sensitive tests under the race detector
go test -tags testing ./... -race

# Fail on any unreachable function, production or test helper
make deadcode

# Lint, with the pinned golangci-lint (downloaded to bin/ on first use) and go.mod's Go
make lint

# gofumpt every Go file and run go mod tidy — rewrites in place
make tidy

# Fail if `make tidy` would change anything, go.mod included
make check-format

# Run API server locally
go run ./cmd/api -config cmd/api/example.yaml

# Generate protobuf code (requires buf CLI)
make proto

# Refresh the embedded quiz bank from the shared /quiz, then commit it
make quiz

# Copy the flags the game ships with from the page (../frontend/static/countries/countries.json), then commit it;
# pre-push and CI run make check-flags, which fails while the copy differs
make flags

# Copy the chat moderation policy (../../docs/moderation.md) the judge sends to Claude, then commit it; pre-push and CI
# run make check-moderation, which fails while the copy differs
make moderation

# Refresh the embedded boards from the shared /map/boards, then commit them
make map

# Read the arrows between the modules from the code and write the full map (docs/context-map.svg and
# docs/context-map-arrows.md), then commit them; see docs/context-map.md
make context-map

# The game page's translations, for Claude Code's translate skill (.claude/skills/translate): plan writes the new or
# changed lines as batch files, apply writes the answers back into ../frontend/src/i18n with their fingerprints. No
# network, no key (see the frontend's i18n.md, "Translating")
go run ./cmd/translations plan -work <folder> [-languages fr,de] [-batch 400]
go run ./cmd/translations apply -work <folder>

# A mail of each shape the letterhead draws (shared.md, "cpletterhead"), as HTML and text in -out ($TMPDIR by default);
# with -to, each is mailed to that address through Cloudflare, to look at in Gmail, Apple Mail and Outlook. The account
# is support.email.cloudflare.accountId in deploy/vps/backend.yaml
go run ./cmd/letterhead [-out <folder>]
CLOUDFLARE_EMAIL_TOKEN=... go run ./cmd/letterhead -to <your address> -account <account id>

# Train the network the vandal squad reads painted letters with, then commit internal/vandalsquad/internal/letters/model.bin.
# Fetches the Google fonts it teaches on into $TMPDIR once; about ten minutes on 12 cores (see docs/vandalsquad.md)
make letters

# Refresh the vendored VPN/datacenter ranges from upstream, then commit them
make vpn-lists

# Refresh the vendored disposable email domains from upstream, then commit them
make disposable-domains

# Refresh the vendored historic scripts from Unicode's IdentifierType.txt, then commit them
make historic-scripts

# Download FishMIP's map of the fish biomass and write the grid planet embeds (cmd/fish), then commit it; see bomb.md,
# "The fish a bomb at sea fries"
make fish

# Refresh the vendored Zernio OpenAPI document from upstream, then regenerate the client from it; commit both
make zernio-spec
make zernio

# Check each module's migrations; with BASE, also against a database that ran every migration of that revision
# (see migrations.md)
make check-migrations BASE=origin/main

# Build Docker image
make dBuild

# The clips job, as the clips workflow runs it (see clips-job.md)
go run ./cmd/clips fetch -ssh <user@host> -out ../frontend/replay.json
go run ./cmd/clips choose -ssh <user@host> -findings ../frontend/findings.json
go run ./cmd/clips schedule -ssh <user@host> -clips ../frontend/clips
# The editor on saved findings: -prompt prints what it would be sent and asks nothing (see clips-job.md, "The editor")
ANTHROPIC_API_KEY=... go run ./cmd/clips edit -findings ../frontend/findings.json [-prompt]

# The teasers job, as the teasers workflow runs it (see teasers-job.md): the battles due, each rendered, then posted
go run ./cmd/teasers due -ssh <user@host> -out ../frontend/teasers
(cd ../frontend && npm run teaser -- --teaser teasers/<folder>/teaser.json --out rendered/<folder>)
go run ./cmd/teasers post -ssh <user@host> -teasers ../frontend/rendered
```

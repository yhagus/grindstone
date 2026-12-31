BUF := go run github.com/bufbuild/buf/cmd/buf@v1.76.0
YQ := go run github.com/mikefarah/yq/v4@v4.55.1
APPLICATION_VERSION ?= dev
REVISION ?= unknown
IMAGE ?= grindstone:latest
WEB_IMAGE ?= grindstone-web:latest
AGAINST ?= .git\#branch=main

GOIMPORTS := go run golang.org/x/tools/cmd/goimports@v0.54.0
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
# Go files outside hidden directories (.git, CI caches) and Air's tmp/.
GO_FILES := find . \( -path './.*' -o -path ./tmp -o -path ./web \) -prune -o -type f -name '*.go' -print
# Hand-written Go files: generated bindings keep their generators' imports.
EDITED_GO_FILES := $(GO_FILES) | xargs grep -L '^// Code generated .* DO NOT EDIT\.$$'

.PHONY: generate proto proto-lint proto-breaking generate-check
generate: proto
	@sh scripts/web-types.sh generate

# The pipeline runs check, cover, build, web-build and image; `make ci` runs them here.
.PHONY: ci check fmt fmt-check pins-check tests-check imports imports-check lint vet vuln
ci: check cover build web-build image

check: fmt-check pins-check tests-check imports-check vet lint vuln generate-check web-check

fmt:
	$(GO_FILES) | xargs gofmt -w

fmt-check:
	@out=$$($(GO_FILES) | xargs gofmt -l); \
	if [ -n "$$out" ]; then echo "Not formatted (run make fmt):"; echo "$$out"; exit 1; fi

# Rejects files that disagree about the version of a tool or an image.
pins-check:
	go run scripts/check-pins.go .

# Rejects assertions that cannot fail. Checks for tests in other languages
# belong in this target too, so every pipeline runs them.
GO_TESTS := .
WEB_TESTS := web/tests
tests-check:
	go run scripts/check-tests.go $(GO_TESTS)
	@sh scripts/web-tools.sh "Checks of the browser tests"
	web/node_modules/.bin/oxlint --config scripts/web-tests.oxlintrc.json --no-ignore=vcs --format unix $(WEB_TESTS)

# By default pnpm installs outdated dependencies before it runs a script. This
# makes it fail instead, so a check tests what the lockfile pins.
WEB := pnpm_config_verify_deps_before_run=error pnpm --dir web

.PHONY: web-check web-build
# Checks the format, lint rules and types of the web application.
web-check:
	@sh scripts/web-tools.sh "Checks of web/"
	$(WEB) check

# Writes the static files of the web application to web/.output/public.
# NUXT_PUBLIC_API_BASE_URL sets the address of the API they call. Without it,
# they call the address that serves them.
web-build:
	@sh scripts/web-tools.sh "Builds of web/"
	$(WEB) build

imports:
	$(EDITED_GO_FILES) | xargs $(GOIMPORTS) -local grindstone -w

imports-check:
	@out=$$($(EDITED_GO_FILES) | xargs $(GOIMPORTS) -local grindstone -l); \
	if [ -n "$$out" ]; then echo "Imports not organized (run make imports):"; echo "$$out"; exit 1; fi

lint:
	$(GOLANGCI_LINT) run ./...

vet:
	go vet ./...

# Scans with the Go toolchain on PATH: update Go when the standard library
# is affected.
vuln:
	$(GOVULNCHECK) ./...

# The enabled Go suites. test, test-race and cover fail when one of them has no
# tests, then run every Go test of the project, wherever it is.
SUITES := feature

.PHONY: test test-feature suites-check test-race cover build
# Start a suite in another language from a Go package in tests/, so that every
# one of these commands runs it.
test: suites-check
	@sh scripts/test-all.sh

# Only the scenarios through public entry points, in tests/.
test-feature:
	packages=$$(sh scripts/test-packages.sh feature) && go test -count=1 $$packages

suites-check:
	@for suite in $(SUITES); do sh scripts/test-packages.sh $$suite >/dev/null || exit 1; done

test-race: suites-check
	@sh scripts/test-all.sh -race

# Runs the tests once with the race detector and writes coverage.out.
cover: suites-check
	@COVERAGE=coverage.out sh scripts/test-all.sh -race
	go tool cover -func=coverage.out | tail -n 1

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-X grindstone/internal/version.Application=$(APPLICATION_VERSION)" -o bin/ ./cmd/...

# Build the production image of the API (no Air, no Go toolchain).
RELEASE_ARGS = --build-arg APPLICATION_VERSION="$(APPLICATION_VERSION)" \
    --label org.opencontainers.image.version="$(APPLICATION_VERSION)" \
    --label org.opencontainers.image.revision="$(REVISION)"
.PHONY: image web-image
image:
	docker build $(RELEASE_ARGS) -t "$(IMAGE)" .

# Build the production image of the web application: its static files on nginx.
web-image:
	docker build $(RELEASE_ARGS) -t "$(WEB_IMAGE)" web

proto:
	$(BUF) generate --path api --path internal/conf --path cmd/server/internal/resourcefixture $(if $(OUT),--output "$(OUT)")
	$(YQ) --inplace -p json -o json --from-file scripts/openapi.yq "$(if $(OUT),$(OUT)/)internal/server/openapi.swagger.json"

proto-lint:
	$(BUF) lint

proto-breaking:
	$(BUF) breaking --against "$(AGAINST)"

generate-check:
	@set -eu; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	$(MAKE) proto OUT="$$tmp"; \
	sh scripts/check-proto.sh "$$tmp"
	@sh scripts/web-types.sh check

# Creates .env or fills its missing secrets, and checks it. APP_ENV=production
# applies the rules of a deployment. Needs Docker or Go.
.PHONY: setup
setup:
	@sh scripts/setup.sh

.PHONY: db-create
db-create:
	$(if $(filter command line,$(origin NAME)),,$(error set the migration name, for example: make db-create NAME=add_phone_to_users))go run ./cmd/migrate create "$$NAME"

.PHONY: db-migrate
db-migrate:
	go run ./cmd/migrate up

.PHONY: db-rollback
db-rollback:
	go run ./cmd/migrate down

# Starts over with an empty, migrated and seeded database. Deletes all data in
# the schema public, so it runs only in the development container.
.PHONY: db-reset
db-reset:
	go run ./cmd/migrate reset
	go run ./cmd/seed

.PHONY: db-seed
db-seed:
	go run ./cmd/seed

.PHONY: db-status
db-status:
	go run ./cmd/migrate status

# Creates the storage bucket if needed and makes it private. Keeps its objects.
.PHONY: storage-init
storage-init:
	go run ./cmd/storage init

# Shows whether the server reaches the storage and what the files take. Fails
# unless the storage is ready.
.PHONY: storage-status
storage-status:
	go run ./cmd/storage status

# Move a PostgreSQL 16 database to the pinned version, on the host with Docker.
# docs/postgresql-upgrade.md explains the steps.
.PHONY: db-backup db-restore
db-backup:
	@sh scripts/postgres-upgrade.sh backup "$$FROM" "$$BACKUP"

db-restore:
	@sh scripts/postgres-upgrade.sh restore "$$BACKUP" "$$TO"

# Shows whether a consumer runs and what the events wait for.
.PHONY: queue-status
queue-status:
	go run ./cmd/queue status

# The deployment of compose.deploy.yaml. No other target touches it, and these
# touch nothing else: the db-* targets above act on the database that .env names,
# which is that of development. docs/installation.md explains each step.
DEPLOY := @sh scripts/deploy.sh
# A container of its own for one command, removed at its end.
DEPLOY_RUN := $(DEPLOY) run --rm --no-deps --entrypoint

.PHONY: up down
# Starts the deployment and waits until it is healthy. Builds an image only when
# there is none. Never migrates or seeds.
up:
	$(DEPLOY) up --detach --wait || { sh scripts/deploy.sh logs --tail 10 web api queue; exit 1; }

# Removes the containers and keeps every volume.
down:
	$(DEPLOY) down

.PHONY: deploy-db-migrate deploy-db-status deploy-db-seed deploy-storage-init deploy-storage-status deploy-queue-status
deploy-db-migrate:
	$(DEPLOY_RUN) /app/migrate api up

deploy-db-status:
	$(DEPLOY_RUN) /app/migrate api status

deploy-db-seed:
	$(DEPLOY_RUN) /app/seed api

deploy-storage-init:
	$(DEPLOY_RUN) /app/storage api init

deploy-storage-status:
	$(DEPLOY_RUN) /app/storage api status

deploy-queue-status:
	$(DEPLOY_RUN) /app/queue api status

# These reuse the images: the containers reload changed sources. After a change of
# a Dockerfile, run docker compose build first.
.PHONY: dev
dev:
	docker compose up

.PHONY: dev-api
dev-api:
	docker compose up app

.PHONY: dev-web
dev-web:
	docker compose up web

.PHONY: observability
observability:
	docker compose --profile observability up -d --wait


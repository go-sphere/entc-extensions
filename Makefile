GO ?= go
GOLANGCI_LINT ?= golangci-lint
NILAWAY ?= nilaway

# Build against the versions in go.mod, not a surrounding go.work.
export GOWORK := off

MODULES := . testdata
FORCE ?= 0

.DEFAULT_GOAL := check

.PHONY: deps-update tidy tidy-check fmt build test lint lint-all check verify regen update-golden
.PHONY: tag tag-delete

# Runs a command in every module and stops at the first failure.
define each
@set -e; for dir in $(MODULES); do \
	echo "==> $$dir: $@"; \
	(cd $$dir && $(1)); \
done
endef

# GOPRIVATE skips the module proxy, which lags behind freshly pushed tags.
deps-update: export GOPRIVATE := github.com/go-sphere/*
deps-update:
	$(call each,$(GO) mod tidy && $(GO) list -m -f '{{if not (or .Main .Indirect .Replace)}}{{.Path}}{{end}}' all | xargs -r $(GO) get -u && $(GO) mod tidy)

tidy:
	$(call each,$(GO) mod tidy)

# Changes nothing: fails if a go.mod or go.sum is not tidy. testdata's go.mod
# tracks the code the generators write there, so CI runs it after the
# regeneration step.
tidy-check:
	$(call each,$(GO) mod tidy -diff)

fmt:
	$(call each,$(GOLANGCI_LINT) fmt --no-config --enable gofmt --enable goimports)

# -o /dev/null: testdata holds main packages (the generators), and compiling
# them must not drop binaries into the tree.
build:
	$(call each,$(GO) build -o /dev/null ./...)

test: regen verify

# nilaway exclusions are ent-generated files only: enttest.go, and user/where.go,
# whose GoType In/NotIn predicates index a variadic slice inside a loop bounded by
# its length, which nilaway cannot prove safe.
NILAWAY_EXCLUDE := internal/pkg/database/ent/enttest/enttest.go,internal/pkg/database/ent/user/where.go

lint:
	$(call each,$(GOLANGCI_LINT) fmt --no-config --enable gofmt --enable goimports --diff && \
		$(GO) vet ./... && \
		$(GOLANGCI_LINT) run --no-config && \
		$(NILAWAY) -exclude-errors-in-files $(NILAWAY_EXCLUDE) ./...)

# Backward-compatible alias.
lint-all: lint

check: tidy-check lint test

verify:
	$(GO) test ./...
	$(MAKE) -C testdata verify

regen:
	$(MAKE) -C testdata generate

update-golden: regen
	$(MAKE) -C testdata update-golden

tag:
	@test -n "$(TAG)" || { echo "TAG is required: make tag TAG=v0.0.1"; exit 1; }
	@set -eu; \
	allow_force=0; \
	if [ "$(FORCE)" = "1" ]; then \
		case "$(TAG)" in \
			*-*) allow_force=1 ;; \
			*) echo "FORCE=1 is only allowed for pre-release tags containing '-' (got $(TAG))" >&2; exit 1 ;; \
		esac; \
	fi; \
	local_exists=0; \
	if git show-ref --verify --quiet "refs/tags/$(TAG)"; then local_exists=1; fi; \
	remote_ref="$$(git ls-remote --tags origin "refs/tags/$(TAG)")"; \
	if [ "$$local_exists" -eq 1 ] || [ -n "$$remote_ref" ]; then \
		if [ "$$allow_force" -ne 1 ]; then \
			echo "tag $(TAG) already exists; pass FORCE=1 only for pre-release tags containing '-'" >&2; \
			exit 1; \
		fi; \
		if [ "$$local_exists" -eq 1 ]; then git tag -d "$(TAG)"; fi; \
		if [ -n "$$remote_ref" ]; then git push origin --delete "refs/tags/$(TAG)"; fi; \
	fi; \
	git tag -s "$(TAG)" -m "$(TAG)"; \
	git push origin "refs/tags/$(TAG)"

tag-delete:
	@test -n "$(TAG)" || { echo "TAG is required: make tag-delete TAG=v0.0.1"; exit 1; }
	@git tag -d "$(TAG)" || true
	@git push origin --delete "refs/tags/$(TAG)" || true

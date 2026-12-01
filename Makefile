GO ?= go

export GOTOOLCHAIN ?= auto

# The Factory shell has no HOME. Keep fallback caches local to the checkout;
# existing developer environment settings take precedence.
ifeq ($(HOME),)
FACTORY_HOMELESS := 1
export HOME := $(CURDIR)/.cache/home
export GOPATH ?= $(CURDIR)/.cache/go
export GOMODCACHE ?= $(GOPATH)/pkg/mod
export GOCACHE ?= $(CURDIR)/.cache/go-build
endif

# Packages of pure logic (Seam 2): black-box unit tested, with a per-package
# coverage gate and mutation testing. Command wiring is covered by e2e
# behavior instead and stays out of these gates. Add new pure-logic
# packages here as they land.
PURE_PACKAGES := ./internal/exitcode ./internal/vault ./internal/issue ./internal/issuefiles ./internal/list ./internal/priority ./internal/deferral ./internal/check ./internal/show
COVERAGE_THRESHOLD := 90

.PHONY: check build unit e2e coverage-gate mutate audit

# check is the single automation target: unit + e2e + coverage gate + mutation.
check: unit e2e coverage-gate mutate

build:
	$(GO) build -o bin/mt ./cmd/mt

# audit probes every command's exit code and stderr behavior against the
# compiled binary — the exit-code convention (0/1/2, errors on stderr).
audit: build
	./scripts/audit-exit-codes.sh ./bin/mt

unit:
	$(GO) test ./internal/... ./cmd/...

e2e:
	$(GO) test ./e2e/...

coverage-gate:
	./scripts/coverage-gate.sh $(COVERAGE_THRESHOLD) $(PURE_PACKAGES)

# Mutation thresholds live in .gremlins.yaml: the float64 CLI flags are
# broken in gremlins v0.6.0 (viper reads them as strings, so they never
# gate). The config file is auto-discovered from the module root.
# `gremlins unleash` accepts a single package path, so expand one
# invocation per package (each with its own failure gate).
.SILENT: mutate

# Gremlins snapshots the module tree without honoring .gitignore. Keep the
# local Go caches out of those copies, then restore the same cache directory.
mutate:
ifeq ($(FACTORY_HOMELESS),1)
	@set -eu; \
	cache_tmp=; \
	if [ -d .cache ] && [ ! -L .cache ]; then \
		cache_tmp=$$(mktemp -d "$${TMPDIR:-/tmp}/mt-cache.XXXXXX"); \
		trap 'rm -f .cache; if [ -n "$$cache_tmp" ] && [ -d "$$cache_tmp/cache" ]; then mv "$$cache_tmp/cache" .cache; rmdir "$$cache_tmp"; fi' EXIT; \
		mv .cache "$$cache_tmp/cache"; \
		ln -s "$$cache_tmp/cache" .cache; \
	fi; \
	$(foreach pkg,$(PURE_PACKAGES),PATH="$(shell $(GO) env GOPATH)/bin:$(PATH)" gremlins unleash $(pkg) || exit 1;)
else
	$(foreach pkg,$(PURE_PACKAGES),PATH="$(shell $(GO) env GOPATH)/bin:$(PATH)" gremlins unleash $(pkg) || exit 1;)
endif

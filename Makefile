GO ?= go

export GOTOOLCHAIN ?= auto

ifeq ($(HOME),)
export HOME := $(or $(TMPDIR),/tmp)/my-tasks-home
endif

export PATH := $(shell go env GOPATH)/bin:$(PATH)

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
# `go install` drops gremlins in $(go env GOPATH)/bin, which a plain shell
# (or an agent guest) does not have on PATH: append it here so a bare
# `make check` finds the binary without exporting PATH first. It is only
# appended, so a gremlins already on PATH keeps priority.
.SILENT: mutate

mutate:
	export PATH="$$PATH:$$($(GO) env GOPATH)/bin"; \
	$(foreach pkg,$(PURE_PACKAGES),gremlins unleash $(pkg) || exit 1;)

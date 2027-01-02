.PHONY: build test lint fuzz bench coverage-merge test-e2e-coverage clean install run codeql codeql-db install-hooks harvest-llamafiles harvest-openrouter test-integration-tagged test-integration-mcp test-integration-browser test-integration-llm

# Build variables
VERSION ?= 2.0.0-dev
CODEQL_DB := .codeql-db
GOLANGCI_VERSION := $(shell cat .golangci-lint-version 2>/dev/null | tr -d '[:space:]')
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X github.com/kdeps/kdeps/v3/pkg/version.Version=$(VERSION) -X github.com/kdeps/kdeps/v3/pkg/version.Commit=$(COMMIT)"

# STATIC=1 links a static Linux binary, as the release build does. `kdeps build`
# puts the running binary into the Docker image only when it is static (the
# image is Alpine); a dynamic one makes it download the latest release. The
# Linux E2E job sets it, so that the image it tests holds the tree under test.
ifeq ($(STATIC),1)
BUILD_TAGS := -tags netgo,osusergo
LDFLAGS := -ldflags "-X github.com/kdeps/kdeps/v3/pkg/version.Version=$(VERSION) -X github.com/kdeps/kdeps/v3/pkg/version.Commit=$(COMMIT) -linkmode external -extldflags '-static'"
endif

# Build the binary
build:
	@echo "Building kdeps v$(VERSION)..."
	@go build $(BUILD_TAGS) $(LDFLAGS) -o kdeps main.go
	@echo "✓ Build complete: ./kdeps"

# Build for Linux (for Docker)
build-linux:
	@echo "Building kdeps v$(VERSION) for Linux..."
	@CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o kdeps main.go
	@echo "✓ Build complete: ./kdeps (Linux AMD64)"

# Run tests (with linting) — unit + integration + e2e + codeql
# Fail-fast (default on): stop at a lint or build failure, or at the first
# failing test, and skip the remaining suites (integration, e2e, CodeQL, ...).
# Disable to run everything regardless with: make test FAILFAST=0. The summary
# then lists lint and build with the suites.
FAILFAST ?= 1

# The integration and E2E tests have no code of their own to measure: count the
# statements of kdeps that they run.
COVER_ALL := -covermode=atomic -coverpkg=./pkg/...,./cmd/...,.

GOTEST_FAILFAST := $(if $(filter 0,$(FAILFAST)),,-failfast)

# Packages fmt and govulncheck scan. A bare ./... also walks gitignored working
# directories, whose stray Go files are not part of the build and break the
# run with "no required module provides package" errors.
GO_PKGS ?= . ./cmd/... ./pkg/... ./tests/... ./tools/...

# Vulnerabilities that govulncheck reports and that are known: make lint and
# make test fail only for one that is not in this list.
GOVULN_KNOWN := GO-2026-4887\|GO-2026-4883\|GO-2026-5746\|GO-2026-5668\|GO-2026-5617\|GO-2026-5856\|GO-2026-4970

test: fmt
	@rm -f coverage.out coverage-unit.out coverage-integration.out; \
	LINT_EXIT=0; \
	$(MAKE) --no-print-directory lint || LINT_EXIT=$$?; \
	if [ "$$LINT_EXIT" -ne 0 ] && [ "$(FAILFAST)" != "0" ]; then \
		echo ""; \
		echo "=========================================="; \
		echo "✗ Lint FAILED - stopping (fail-fast)."; \
		echo "  Run 'make test FAILFAST=0' to run every suite regardless."; \
		echo "=========================================="; \
		exit 1; \
	fi; \
	BUILD_EXIT=0; \
	$(MAKE) --no-print-directory build || BUILD_EXIT=$$?; \
	if [ "$$BUILD_EXIT" -ne 0 ] && [ "$(FAILFAST)" != "0" ]; then \
		echo ""; \
		echo "=========================================="; \
		echo "✗ Build FAILED - stopping (fail-fast)."; \
		echo "  Run 'make test FAILFAST=0' to run every suite regardless."; \
		echo "=========================================="; \
		exit 1; \
	fi; \
	echo "=========================================="; \
	echo "Running Unit Tests with Coverage"; \
	echo "=========================================="; \
	env -u KDEPS_SKIP_BOOTSTRAP -u KDEPS_COMPONENT_DIR go test $(GOTEST_FAILFAST) -v -short -timeout=30m -coverprofile=coverage-unit.out ./pkg/... ./cmd/... ./; \
	UNIT_EXIT=$$?; \
	UNIT_COVERAGE=""; \
	if [ -f coverage-unit.out ]; then \
		UNIT_COVERAGE=$$(go tool cover -func=coverage-unit.out 2>/dev/null | tail -1 | awk '{print $$NF}'); \
		if [ "$$UNIT_EXIT" -eq 0 ]; then \
			UC_NUM=$$(echo "$$UNIT_COVERAGE" | sed 's/%//'); \
			if awk "BEGIN {exit !($$UC_NUM < 90.0)}"; then \
				echo "Unit coverage $$UNIT_COVERAGE is below required 90.0%; "; \
				UNIT_EXIT=1; \
			fi; \
		fi; \
	fi; \
	if [ "$$UNIT_EXIT" -ne 0 ] && [ "$(FAILFAST)" != "0" ]; then \
		echo ""; \
		echo "=========================================="; \
		echo "✗ Unit Tests FAILED - stopping (fail-fast)."; \
		echo "  Run 'make test FAILFAST=0' to run every suite regardless."; \
		echo "=========================================="; \
		exit 1; \
	fi; \
	echo ""; \
	echo "=========================================="; \
	echo "Running Integration Tests with Coverage"; \
	echo "=========================================="; \
	env -u KDEPS_SKIP_BOOTSTRAP -u KDEPS_COMPONENT_DIR go test $(GOTEST_FAILFAST) -v -coverprofile=coverage-integration.out $(COVER_ALL) ./tests/integration/...; \
	INT_EXIT=$$?; \
	INT_COVERAGE=""; \
	if [ -f coverage-integration.out ]; then \
		INT_COVERAGE=$$(go tool cover -func=coverage-integration.out 2>/dev/null | tail -1 | awk '{print $$NF}'); \
	fi; \
	if [ "$$INT_EXIT" -ne 0 ] && [ "$(FAILFAST)" != "0" ]; then \
		echo ""; \
		echo "=========================================="; \
		echo "✗ Integration Tests FAILED - stopping (fail-fast)."; \
		echo "  Run 'make test FAILFAST=0' to run every suite regardless."; \
		echo "=========================================="; \
		exit 1; \
	fi; \
	echo ""; \
	echo "=========================================="; \
	echo "Running E2E Tests"; \
	echo "=========================================="; \
	bash tests/e2e/e2e.sh; \
	E2E_EXIT=$$?; \
	echo ""; \
	echo "=========================================="; \
	echo "Running CodeQL Security Analysis"; \
	echo "=========================================="; \
	CODEQL_EXIT=0; \
	CODEQL_SKIP=0; \
	if command -v codeql >/dev/null 2>&1; then \
		codeql database create $(CODEQL_DB) --language=go --source-root=. \
			--build-mode=autobuild --overwrite --threads=0 -q 2>&1; \
		codeql database analyze $(CODEQL_DB) \
			codeql/go-queries:codeql-suites/go-security-extended.qls \
			--format=sarif-latest \
			--output=codeql-results.sarif \
						--threads=0 -q 2>&1; \
		CODEQL_EXIT=$$?; \
		if [ $$CODEQL_EXIT -eq 0 ]; then \
			ALERTS=$$(python3 scripts/codeql-report.py codeql-results.sarif --count 2>/dev/null || echo 0); \
			if [ "$$ALERTS" -ne 0 ]; then CODEQL_EXIT=1; fi; \
		fi; \
	else \
		CODEQL_SKIP=1; \
	fi; \
	echo ""; \
	echo "=========================================="; \
	echo "Running govulncheck"; \
	echo "=========================================="; \
	GOVULN_EXIT=0; \
	go tool govulncheck $(GO_PKGS) > /tmp/govuln-make.txt 2>&1 || GOVULN_EXIT=$$?; \
	cat /tmp/govuln-make.txt; \
	GOVULN_SKIP=0; \
	if [ "$$GOVULN_EXIT" -ne 0 ]; then \
		NEW_VULNS=$$(grep "^Vulnerability #" /tmp/govuln-make.txt | grep -v "$(GOVULN_KNOWN)" || true); \
		if [ -z "$$NEW_VULNS" ]; then GOVULN_EXIT=0; fi; \
		if grep -q "fetching vulnerabilities" /tmp/govuln-make.txt; then GOVULN_SKIP=1; fi; \
	fi; \
	echo ""; \
	echo "=========================================="; \
	echo "Running kdeps-io Registry Tests"; \
	echo "=========================================="; \
	KDEPS_IO_EXIT=0; \
	KDEPS_IO_SKIP=0; \
	if [ -d kdeps-io ]; then \
		(cd kdeps-io && npm run test:coverage 2>&1); \
		KDEPS_IO_EXIT=$$?; \
	else \
		KDEPS_IO_SKIP=1; \
	fi; \
	echo ""; \
	echo "=========================================="; \
	echo "Test Summary"; \
	echo "=========================================="; \
	if [ "$$LINT_EXIT" -eq 0 ]; then \
		echo "✓ Lint:              PASSED"; \
	else \
		echo "✗ Lint:              FAILED"; \
	fi; \
	if [ "$$BUILD_EXIT" -eq 0 ]; then \
		echo "✓ Build:             PASSED"; \
	else \
		echo "✗ Build:             FAILED"; \
	fi; \
	if [ "$$UNIT_EXIT" -eq 0 ]; then \
		if [ -n "$$UNIT_COVERAGE" ]; then \
			echo "✓ Unit Tests:        PASSED (Coverage: $$UNIT_COVERAGE)"; \
		else \
			echo "✓ Unit Tests:        PASSED"; \
		fi; \
	else \
		if [ -n "$$UNIT_COVERAGE" ]; then \
			echo "✗ Unit Tests:        FAILED (Coverage: $$UNIT_COVERAGE)"; \
		else \
			echo "✗ Unit Tests:        FAILED"; \
		fi; \
	fi; \
	if [ "$$INT_EXIT" -eq 0 ]; then \
		if [ -n "$$INT_COVERAGE" ]; then \
			echo "✓ Integration Tests: PASSED (Coverage: $$INT_COVERAGE)"; \
		else \
			echo "✓ Integration Tests: PASSED"; \
		fi; \
	else \
		if [ -n "$$INT_COVERAGE" ]; then \
			echo "✗ Integration Tests: FAILED (Coverage: $$INT_COVERAGE)"; \
		else \
			echo "✗ Integration Tests: FAILED"; \
		fi; \
	fi; \
	if [ "$$E2E_EXIT" -eq 0 ]; then \
		echo "✓ E2E Tests:         PASSED"; \
	else \
		echo "✗ E2E Tests:         FAILED"; \
	fi; \
	if [ "$$KDEPS_IO_SKIP" -eq 1 ]; then \
		echo "⚠ kdeps-io Tests:    SKIPPED (no kdeps-io folder: clone kdeps/kdeps-io here to run them)"; \
	elif [ "$$KDEPS_IO_EXIT" -eq 0 ]; then \
		echo "✓ kdeps-io Tests:    PASSED"; \
	else \
		echo "✗ kdeps-io Tests:    FAILED"; \
	fi; \
	if [ "$$CODEQL_SKIP" -eq 1 ]; then \
		echo "⚠ CodeQL:            SKIPPED (install: brew install codeql)"; \
	elif [ "$$CODEQL_EXIT" -eq 0 ]; then \
		echo "✓ CodeQL:            PASSED (0 alerts)"; \
	else \
		CODEQL_COUNT=$$(python3 scripts/codeql-report.py codeql-results.sarif --count 2>/dev/null || echo "?"); \
		echo "✗ CodeQL:            FAILED ($$CODEQL_COUNT alert(s))"; \
	fi; \
	if [ "$$GOVULN_SKIP" -eq 1 ]; then \
		echo "⚠ govulncheck:       SKIPPED (no connection to the list of vulnerabilities at vuln.go.dev)"; \
	elif [ "$$GOVULN_EXIT" -eq 0 ]; then \
		echo "✓ govulncheck:       PASSED"; \
	else \
		echo "✗ govulncheck:       FAILED (new vulnerabilities found)"; \
	fi; \
	echo ""; \
	if [ "$$LINT_EXIT" -ne 0 ] || [ "$$BUILD_EXIT" -ne 0 ] || [ "$$UNIT_EXIT" -ne 0 ] || [ "$$INT_EXIT" -ne 0 ] || [ "$$E2E_EXIT" -ne 0 ] || [ "$$KDEPS_IO_EXIT" -ne 0 ] || [ "$$CODEQL_EXIT" -ne 0 ] || [ "$$GOVULN_EXIT" -ne 0 ]; then \
		exit 1; \
	fi

# Run unit tests only (no e2e)
# ./cmd first: its tests take longest, and last in the list they run alone.
# tools/testlanes runs them in four parts at the same time. The last part has
# every test that no -split names, so a new test needs no change here.
UNIT_PARTS = -split cmd=^TestCommands_InADamagedPlace -split cmd=^TestCommands_WithSettings -split cmd=^Test[A-E]
# UNIT_FLAGS: more flags for go test, such as UNIT_FLAGS="-p 6".
UNIT_FLAGS ?=
test-unit:
	@echo "Running unit tests with coverage..."
	@mkdir -p "$${GITHUB_WORKSPACE:-/tmp}/go-test-tmp" 2>/dev/null || true; \
	TESTLANES="$${GITHUB_WORKSPACE:-/tmp}/go-test-tmp/testlanes"; \
	go build -o "$$TESTLANES" ./tools/testlanes || exit 1; \
	env -u KDEPS_SKIP_BOOTSTRAP -u KDEPS_COMPONENT_DIR KDEPS_MEMORY_DB_PATH=:memory: GOTMPDIR="$${GITHUB_WORKSPACE:-/tmp}/go-test-tmp" go test -exec "'$$TESTLANES' parts $(UNIT_PARTS) --" $(UNIT_FLAGS) -short -parallel 1 -count=1 -timeout=30m -covermode=atomic -coverprofile=coverage.out ./cmd/... ./pkg/... ./; \
	TEST_EXIT=$$?; \
	echo ""; \
	if [ -f coverage.out ]; then \
		echo "Coverage Report:"; \
		COV=$$(go tool cover -func=coverage.out | tail -1 | awk '{print $$NF}'); \
		echo "total: $$COV"; \
		if [ "$$TEST_EXIT" -eq 0 ]; then \
			COV_NUM=$$(echo "$$COV" | sed 's/%//'); \
			if awk "BEGIN {exit !($$COV_NUM < 90.0)}"; then \
				echo "Unit coverage $$COV is below required 90.0%; "; \
				TEST_EXIT=1; \
			fi; \
		fi; \
	fi; \
	exit $$TEST_EXIT

# Run integration tests
test-integration:
	@echo "Running integration tests with coverage..."
	@KDEPS_MEMORY_DB_PATH=:memory: go test -v -coverprofile=coverage-integration.out $(COVER_ALL) ./tests/integration/...
	@echo ""
	@if [ -f coverage-integration.out ]; then \
		echo "Coverage Report:"; \
		go tool cover -func=coverage-integration.out | tail -1; \
	fi

# Merge the profiles of make test-unit and make test-integration, and fail
# below the percentage in .coverage-floor. A profile of test-e2e-coverage is
# merged too when it is there.
coverage-merge:
	@scripts/coverage-merge.sh coverage-merged.out coverage.out coverage-integration.out $(wildcard coverage-e2e.out)

# Run the E2E tests with a kdeps that records which statements run.
# The records of a process that is killed are lost.
test-e2e-coverage:
	@go build -cover $(COVER_ALL) $(LDFLAGS) -o kdeps .
	@rm -rf coverage-e2e && mkdir coverage-e2e
	@E2E_EXIT=0; GOCOVERDIR="$(CURDIR)/coverage-e2e" bash tests/e2e/e2e.sh || E2E_EXIT=$$?; \
	go tool covdata textfmt -i=coverage-e2e -o=coverage-e2e.out; \
	go tool cover -func=coverage-e2e.out | tail -1; \
	exit $$E2E_EXIT

# Run integration tests that require build tag (MCP stdio, browser stealth, etc.)
test-integration-tagged:
	@echo "Running tagged integration tests..."
	@go test -tags integration -timeout 60s -v ./tests/integration/...

# Run MCP integration tests
test-integration-mcp:
	@echo "Running MCP integration tests..."
	@go test -tags mcp -timeout 60s -v ./tests/integration/...

# Run browser integration tests
test-integration-browser:
	@echo "Running browser integration tests..."
	@go test -tags browser -timeout 120s -v ./tests/integration/...

# Run LLM integration tests
test-integration-llm:
	@echo "Running LLM integration tests..."
	@go test -tags llm -timeout 120s -v ./tests/integration/...

# Run E2E tests
test-e2e: build
	@echo "Running E2E tests..."
	@bash tests/e2e/e2e.sh

# Run all tests (alias for test)
test-all: test

# Build CodeQL database (cached; rebuild by running: make codeql-db)
codeql-db:
	@if command -v codeql >/dev/null 2>&1; then \
		echo "Building CodeQL database..."; \
		codeql database create $(CODEQL_DB) --language=go --source-root=. \
			--build-mode=autobuild --overwrite --threads=0 -q; \
		echo "✓ CodeQL database built"; \
	fi

# Run CodeQL security analysis
codeql: codeql-db
	@if command -v codeql >/dev/null 2>&1; then \
		echo "=========================================="; \
		echo "Running CodeQL Security Analysis"; \
		echo "=========================================="; \
		codeql database analyze $(CODEQL_DB) \
			codeql/go-queries:codeql-suites/go-security-extended.qls \
			--format=sarif-latest \
			--output=codeql-results.sarif \
						--threads=0 -q; \
		python3 scripts/codeql-report.py codeql-results.sarif; \
	else \
		echo "⚠ CodeQL not installed - skipping (install: brew install codeql)"; \
	fi

# golangci-lint pinned to .golangci-lint-version, cached in ./bin (gitignored).
# CI installs the same pin, so local and CI lint identically. Using whatever
# golangci-lint is on PATH would silently lint with a different version -- a
# newer one drops false positives the pin still raises, and vice versa.
GOLANGCI_BIN := $(CURDIR)/bin/golangci-lint

# Ensure the pinned golangci-lint is present in ./bin, installing it if the
# cached binary is missing or the wrong version. Fails loudly rather than
# falling back to PATH: a silent version mismatch is the bug this replaced.
#
# The final version gate is load-bearing, not defensive noise: `curl | sh`
# returns sh's exit status, so a curl 404 is masked and install "succeeds"
# while leaving a stale binary in ./bin. Re-checking the version after install
# is the only reliable way to catch that -- and any other install failure.
.PHONY: golangci-lint-bin
golangci-lint-bin:
	@want="$$(echo '$(GOLANGCI_VERSION)' | sed 's/^v//')"; \
	have="$$('$(GOLANGCI_BIN)' version --short 2>/dev/null || true)"; \
	if [ "$$have" != "$$want" ]; then \
		echo "Installing golangci-lint $(GOLANGCI_VERSION) into ./bin..."; \
		curl -sSfL "https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh" \
			| sh -s -- -b "$(CURDIR)/bin" "$(GOLANGCI_VERSION)" >/dev/null 2>&1 || true; \
	fi; \
	got="$$('$(GOLANGCI_BIN)' version --short 2>/dev/null || true)"; \
	if [ "$$got" != "$$want" ]; then \
		echo "Error: golangci-lint in ./bin is '$$got' but '$$want' is pinned in .golangci-lint-version."; \
		echo "Install it manually: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b $(CURDIR)/bin $(GOLANGCI_VERSION)"; \
		exit 1; \
	fi

# Run linter
# generate rewrites the generated sources: pkg/assets/setflow_gen.go (where
# kdeps uses each asset set, from its call graph), and the event and shelf
# registries from assets/events and assets/shelves.yaml.
.PHONY: generate
generate:
	@go run ./tools/assetflow
	@go run ./tools/registrygen

lint: golangci-lint-bin
	@echo "Running linter (golangci-lint $(GOLANGCI_VERSION))..."
	@'$(GOLANGCI_BIN)' run --timeout=10m --config=.golangci.yml ./cmd/... ./pkg/... ./tests/...
	@scripts/check-nolint-budget.sh
	@go run ./tools/hookcheck
	@echo "Checking asset flows (make generate rewrites them)..."
	@go run ./tools/assetflow -check
	@echo "Checking generated registries (make generate rewrites them)..."
	@go run ./tools/registrygen -check
	@echo "Running the harvester tests..."
	@python3 tools/llamafile-harvester/harvest_test.py
	@python3 tools/openrouter-harvester/harvest_test.py
	@echo "Running govulncheck..."
	@set +e; \
	go tool govulncheck $(GO_PKGS) > /tmp/govuln-lint.txt 2>&1; \
	exit_code=$$?; \
	set -e; \
	cat /tmp/govuln-lint.txt; \
	if [ $$exit_code -ne 0 ]; then \
		new_vulns=$$(grep "^Vulnerability #" /tmp/govuln-lint.txt | grep -v "$(GOVULN_KNOWN)" || true); \
		if [ -n "$$new_vulns" ]; then exit 1; fi; \
		if grep -q "fetching vulnerabilities" /tmp/govuln-lint.txt; then \
			echo "⚠ govulncheck did not run: no connection to the list of vulnerabilities at vuln.go.dev"; \
		fi; \
	fi

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f kdeps
	@rm -f coverage.out coverage-unit.out coverage-integration.out
	@rm -f codeql-results.sarif
	@rm -rf dist/ build/ $(CODEQL_DB)/
	@echo "✓ Clean complete"

# Install locally
install: build
	@echo "Installing kdeps..."
	@cp kdeps /usr/local/bin/kdeps
	@echo "✓ Installed to /usr/local/bin/kdeps"

# Run example
run-example:
	@echo "Running chatbot example..."
	@./kdeps run examples/chatbot/workflow.yaml

# Run with dev mode
dev:
	@echo "Running in dev mode..."
	@go run main.go run examples/chatbot/workflow.yaml --dev

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt $(GO_PKGS)

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Harvest the llamafile + GGUF model registries (assets/models/) from
# HuggingFace (requires huggingface_hub); a changed registry gets a version bump
harvest-llamafiles:
	@echo "Harvesting llamafile registry from HuggingFace..."
	@test -x .venv-harvest/bin/python || python3 -m venv .venv-harvest
	@.venv-harvest/bin/python -m pip install -q --upgrade pip huggingface_hub
	@.venv-harvest/bin/python tools/llamafile-harvester/harvest.py --write --gguf --chinese-labs && \
	echo "✓ llamafile + GGUF registries updated"

# Harvest OpenRouter's free text models into assets/models/openrouter.yaml.
# Stdlib only. A changed registry gets a version bump.
harvest-openrouter:
	@echo "Harvesting OpenRouter free models..."
	@python3 tools/openrouter-harvester/harvest.py --write && \
	echo "openrouter registry updated"
# Fuzz targets: "<FuzzName> <package>". Each runs for FUZZTIME and fails on
# any panic or broken invariant. Add a target here when you add a Fuzz func.
FUZZTIME ?= 30s
FUZZ_TARGETS := \
	FuzzScanBalancedObject:./pkg/jsonutil \
	FuzzParse:./pkg/parser/expression \
	FuzzEvaluate:./pkg/parser/expression \
	FuzzParseWorkflow:./pkg/parser/yaml \
	FuzzPreprocessYAML:./pkg/templates \
	FuzzExpand:./pkg/secrets

fuzz:
	@set -e; for t in $(FUZZ_TARGETS); do \
		name=$${t%%:*}; pkg=$${t#*:}; \
		echo "Fuzzing $$name in $$pkg for $(FUZZTIME)"; \
		go test -run '^$$' -fuzz "^$$name$$" -fuzztime $(FUZZTIME) $$pkg; \
	done

# Benchmarks for hot paths. Compare runs with benchstat (see build-test.yml).
BENCH_PKGS := ./pkg/parser/expression ./pkg/parser/yaml ./pkg/executor_test ./cmd
BENCHCOUNT ?= 6

bench:
	@go test -run '^$$' -bench . -benchmem -count $(BENCHCOUNT) $(BENCH_PKGS)

help:
	@echo "KDeps v2 - Makefile commands"
	@echo ""
	@echo "Usage:"
	@echo "  make build           Build the native binary"
	@echo "  make test            Run linter + unit + integration + E2E + kdeps-io + CodeQL"
	@echo "  make codeql          Run CodeQL security analysis only"
	@echo "  make codeql-db       Rebuild CodeQL database"
	@echo "  make test-unit       Run unit tests only"
	@echo "  make test-integration Run integration tests only"
	@echo "  make test-integration-tagged  Run tagged integration tests (MCP, browser, stealth)"
	@echo "  make test-integration-mcp     Run MCP integration tests"
	@echo "  make test-integration-browser Run browser integration tests"
	@echo "  make test-integration-llm     Run LLM integration tests"
	@echo "  make test-e2e        Run E2E tests only"
	@echo "  make test-all        Alias for make test"
	@echo "  make lint            Run linter"
	@echo "  make fuzz            Run each fuzz target for FUZZTIME (default 30s)"
	@echo "  make bench           Run hot-path benchmarks"
	@echo "  make clean           Clean build artifacts"
	@echo "  make install         Install locally"
	@echo "  make run-example     Run chatbot example"
	@echo "  make dev             Run in dev mode"
	@echo "  make fmt             Format code"
	@echo "  make deps            Download dependencies"
	@echo "  make harvest-llamafiles  Refresh llamafile YAML from HuggingFace"
	@echo "  make harvest-openrouter Refresh the OpenRouter free-model catalog"
	@echo "  make install-hooks   Install git pre-commit hooks"

# Install git hooks
install-hooks:
	@git config core.hooksPath .githooks
	@echo "✓ Git hooks installed (.githooks/pre-commit runs make lint + make test)"
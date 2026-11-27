# Copyright (c) 2026 BytePlus Pte. Ltd.
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.
#
# SPDX-License-Identifier: MIT

# Makefile for @byteplus-supabase/cli (BytePlus distribution)
#
# Publish the CLI to the public npm registry (version comes from the git tag,
# never typed by hand):
#   git tag v0.1.0 && git push origin v0.1.0   # the tag is the single source of truth
#   make npm-release                           # build all platforms + publish 7 packages
#
# Distribution model mirrors the upstream CLI: the main npm package
# ships NO binary itself. The native binary lives in one of six per-platform
# optional dependencies (@byteplus-supabase/cli-<os>-<arch>); npm installs only
# the one matching the host. scripts/release.mjs orchestrates the whole release
# (safety rails: clean tree, tag-derived version, never overwriting a published
# version, resuming partial publishes) and publishes the six platform packages
# first, the main package last. CGO is disabled, so one build host
# cross-compiles every target.
#
# Run `make npm-release-dry` first to rehearse (builds + `npm publish --dry-run`,
# no upload). Auth: set NODE_AUTH_TOKEN or run `npm login`.

# Full git describe, with the leading "v" stripped. On a tagged commit this is
# the clean version (v0.1.0 -> 0.1.0); between tags it carries the distance and
# commit (0.1.0-8-gc45ca44), so a local dev build is distinguishable from the
# published release at a glance. Before the first tag it falls back to
# 0.0.0-dev+<commit>. Used only by build; the release script reads the tag itself.
VERSION ?= $(shell git describe --tags 2>/dev/null | sed 's/^v//')
ifeq ($(VERSION),)
VERSION := 0.0.0-dev+$(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
endif

DIST    ?= dist
BINARY  ?= byteplus-supabase-cli
# Platforms built by `make build`, as <goos>/<goarch> pairs. CGO is disabled, so
# any host cross-compiles all of them. Each lands in dist/<binary>-<goos>-<goarch>;
# the host platform is also copied to dist/<binary> so the regression scripts and
# test/e2e harness (which default to that path) keep working.
BUILD_PLATFORMS ?= darwin/arm64 darwin/amd64 linux/amd64 linux/arm64
REMOTE_MCP_BINARY ?= remote-mcp
REMOTE_MCP_LINUX_ARCH ?= amd64
REMOTE_MCP_MACOS_ARCH ?= arm64
VEFAAS_PACKAGE_DIR ?= .tmp/vefaas-package
VEFAAS_PACKAGE_ZIP ?= .tmp/aidap-mcp.zip
TEST_COVERAGE_DIR ?= coverage
TEST_COVERAGE_FILE ?= $(TEST_COVERAGE_DIR)/coverage.out
SKILL_DIR ?= skills/byteplus-supabase
SKILL_NAME ?= byteplus-supabase
DOLA_PLUGIN_SCRIPT ?= scripts/plugin.mjs
DOLA_PLUGIN_DIST ?= $(DIST)
# VERSION is stamped into internal/utils.Version via ldflags (the linker ignores
# Go's internal-package visibility), which fixes `--version`, the update check,
# and the "currently installed v" display. The path must match this module's path
# in go.mod — `-X` on an unknown symbol is silently ignored by the linker — so we
# read the module path from go.mod to avoid drift. Mirrored in scripts/release.mjs.
MODULE  := $(shell awk '/^module /{print $$2; exit}' go.mod)
LDFLAGS := -s -w -X $(MODULE)/internal/utils.Version=$(VERSION)

# Unused-code check (make lint-unused). staticcheck's U1000 is the rule that
# reports functions, methods, types, and package-level variables that no code
# path reaches; plain `go vet` cannot see this. The binary is installed on first
# use so a fresh checkout needs no manual setup. Override STATICCHECK to reuse an
# existing install, e.g. `make lint-unused STATICCHECK=/usr/local/bin/staticcheck`.
GOBIN_DIR ?= $(or $(shell go env GOBIN),$(shell go env GOPATH)/bin)
STATICCHECK ?= $(GOBIN_DIR)/staticcheck
STATICCHECK_VERSION ?= 2025.1.1

# Dead-method check (make lint-deadcode). U1000 skips exported identifiers in
# non-main packages, so an exported method nothing calls is invisible to
# lint-unused. deadcode builds a whole-program call graph from main with Rapid
# Type Analysis and reports every function no call path reaches, exported or not.
# -test keeps helpers that only tests use from being reported. The tool exits 0
# regardless, so the target decides based on output. Default is report-only
# because the tree already has findings; DEADCODE_STRICT=1 turns it into a gate.
# Override DEADCODE to reuse an existing install.
DEADCODE ?= $(GOBIN_DIR)/deadcode
DEADCODE_VERSION ?= v0.30.0
DEADCODE_STRICT ?= 0

.DEFAULT_GOAL := help

.PHONY: help build remote-mcp remote-mcp-linux remote-mcp-macos vefaas-package test coverage-summary test-npm skill npm-release npm-release-dry lint-unused lint-deadcode plugin dola-plugin doubao-plugin

# Self-documenting help: lists every target with a `## comment` on its rule line.
help:
	@echo "Usage: make <target>"
	@echo
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | sort \
	  | awk 'BEGIN {FS = ":.*?## "} {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: ## Build the CLI into ./dist for macOS and Linux (override BUILD_PLATFORMS)
	@mkdir -p "$(DIST)"
	@set -e; \
	host_os=$$(go env GOOS); \
	host_arch=$$(go env GOARCH); \
	host_built=0; \
	for platform in $(BUILD_PLATFORMS); do \
		goos=$${platform%%/*}; \
		goarch=$${platform##*/}; \
		out="$(DIST)/$(BINARY)-$$goos-$$goarch"; \
		CGO_ENABLED=0 GOOS=$$goos GOARCH=$$goarch go build -trimpath -ldflags "$(LDFLAGS)" -o "$$out" .; \
		echo "built $$out"; \
		if test "$$goos" = "$$host_os" && test "$$goarch" = "$$host_arch"; then \
			cp "$$out" "$(DIST)/$(BINARY)"; \
			echo "built $(DIST)/$(BINARY) (host platform copy)"; \
			host_built=1; \
		fi; \
	done; \
	if test "$$host_built" -eq 0; then \
		CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o "$(DIST)/$(BINARY)" .; \
		echo "built $(DIST)/$(BINARY) (host platform)"; \
	fi; \
	echo "version: $(VERSION)"

remote-mcp: ## Build remote MCP for GOOS/GOARCH (example: make remote-mcp GOOS=linux GOARCH=amd64)
	@mkdir -p "$(DIST)"
	CGO_ENABLED=0 GOOS="$(GOOS)" GOARCH="$(GOARCH)" go build -trimpath -ldflags "$(LDFLAGS)" -o "$(DIST)/$(REMOTE_MCP_BINARY)-$(GOOS)-$(GOARCH)" ./cmd/remote-mcp
	@echo "built $(DIST)/$(REMOTE_MCP_BINARY)-$(GOOS)-$(GOARCH) (version: $(VERSION))"

remote-mcp-linux: ## Build remote MCP for Linux (default: amd64; override REMOTE_MCP_LINUX_ARCH)
	$(MAKE) --no-print-directory remote-mcp GOOS=linux GOARCH=$(REMOTE_MCP_LINUX_ARCH)

remote-mcp-macos: ## Build remote MCP for macOS (default: arm64; override REMOTE_MCP_MACOS_ARCH)
	$(MAKE) --no-print-directory remote-mcp GOOS=darwin GOARCH=$(REMOTE_MCP_MACOS_ARCH)

vefaas-package: ## Build and package Remote MCP for manual veFaaS deployment (local only)
	@command -v zip >/dev/null 2>&1 || { echo "zip is required to create $(VEFAAS_PACKAGE_ZIP); install zip and retry." >&2; exit 1; }
	@rm -rf "$(VEFAAS_PACKAGE_DIR)" "$(VEFAAS_PACKAGE_ZIP)"
	@mkdir -p "$(VEFAAS_PACKAGE_DIR)"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$(VEFAAS_PACKAGE_DIR)/aidap-mcp" ./cmd/remote-mcp
	@printf '%s\n' '#!/bin/sh' 'set -eu' '' '# cmd/remote-mcp reads the listen port from PORT only; it does not parse CLI flags.' 'PORT="$${PORT:-$${_BYTEFAAS_RUNTIME_PORT:-8000}}"' 'export PORT' 'exec ./aidap-mcp' > "$(VEFAAS_PACKAGE_DIR)/run.sh"
	@chmod +x "$(VEFAAS_PACKAGE_DIR)/aidap-mcp" "$(VEFAAS_PACKAGE_DIR)/run.sh"
	@cd "$(VEFAAS_PACKAGE_DIR)" && zip -q "../aidap-mcp.zip.tmp" aidap-mcp run.sh
	@mv "$(VEFAAS_PACKAGE_DIR)/../aidap-mcp.zip.tmp" "$(VEFAAS_PACKAGE_ZIP)"
	@echo "vefaas package: $(VEFAAS_PACKAGE_ZIP)"
	@echo "package contents:"
	@unzip -l "$(VEFAAS_PACKAGE_ZIP)"

test: ## Run Go tests and print the coverage summary
	@mkdir -p "$(TEST_COVERAGE_DIR)"
	@status=0; \
	tmp_dir=$$(mktemp -d "$(TEST_COVERAGE_DIR)/.cover.XXXXXX"); \
	trap 'rm -rf "$$tmp_dir"' EXIT; \
	first_profile=1; \
	: > "$(TEST_COVERAGE_FILE)"; \
	for package in $$(go list ./...); do \
		profile="$$tmp_dir/$$(printf '%s' "$$package" | tr '/.' '__').out"; \
		go test -coverprofile="$$profile" "$$package" || status=$$?; \
		if test "$$first_profile" -eq 1 && test $$(wc -l < "$$profile") -gt 1; then \
			head -n 1 "$$profile" > "$(TEST_COVERAGE_FILE)"; \
			first_profile=0; \
		fi; \
		if test "$$first_profile" -eq 0; then \
			tail -n +2 "$$profile" >> "$(TEST_COVERAGE_FILE)"; \
		fi; \
	done; \
	if test -s "$(TEST_COVERAGE_FILE)"; then \
		echo; \
		echo "Coverage summary ($(TEST_COVERAGE_FILE)):"; \
		$(MAKE) --no-print-directory coverage-summary; \
	else \
		echo "Coverage profile was not generated." >&2; \
	fi; \
	exit $$status

coverage-summary: ## Print the summary from the latest Go coverage profile
	@test -s "$(TEST_COVERAGE_FILE)" || { echo "coverage profile not found: $(TEST_COVERAGE_FILE)" >&2; exit 1; }
	@awk ' \
		NR == 1 { next } \
		{ \
			file = $$1; \
			sub(":.*", "", file); \
			count = $$3; \
			statements = $$2; \
			directory = file; \
			sub("[^/]+$$", "", directory); \
			sub("/$$", "", directory); \
			total[directory] += statements; \
			if (count > 0) covered[directory] += statements; \
		} \
		END { \
			printf "%-72s %12s %12s %10s\n", "Directory", "Covered", "Statements", "Coverage"; \
			printf "%-72s %12s %12s %10s\n", "---------", "-------", "----------", "--------"; \
			for (directory in total) { \
				printf "%-72s %12d %12d %9.1f%%\n", directory, covered[directory], total[directory], covered[directory] * 100 / total[directory]; \
				all_covered += covered[directory]; \
				all_total += total[directory]; \
			} \
			printf "%-72s %12s %12s %10s\n", "", "", "", ""; \
			printf "%-72s %12d %12d %9.1f%%\n", "TOTAL", all_covered, all_total, all_covered * 100 / all_total; \
		}' "$(TEST_COVERAGE_FILE)"

test-npm: ## Test the npm launcher/installer shims (node --test)
	node --test scripts/install.global-prefix.test.mjs

lint-unused: ## Fail if the repo has unused funcs/methods/types (staticcheck U1000)
	@test -x "$(STATICCHECK)" || { \
		echo "installing staticcheck $(STATICCHECK_VERSION) into $(GOBIN_DIR) ..."; \
		GOBIN="$(GOBIN_DIR)" go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION); \
	}
	@"$(STATICCHECK)" -checks U1000 ./...

lint-deadcode: ## List funcs/methods no call path reaches, including exported ones (deadcode)
	@test -x "$(DEADCODE)" || { \
		echo "installing deadcode $(DEADCODE_VERSION) into $(GOBIN_DIR) ..."; \
		GOBIN="$(GOBIN_DIR)" go install golang.org/x/tools/cmd/deadcode@$(DEADCODE_VERSION); \
	}
	@findings=$$("$(DEADCODE)" -test ./...); \
	if test -z "$$findings"; then \
		echo "no unreachable functions found"; \
		exit 0; \
	fi; \
	printf '%s\n' "$$findings"; \
	count=$$(printf '%s\n' "$$findings" | wc -l | tr -d ' '); \
	echo; \
	echo "$$count unreachable function(s) found"; \
	if test "$(DEADCODE_STRICT)" = "1"; then \
		echo "DEADCODE_STRICT=1: failing the build" >&2; \
		exit 1; \
	fi; \
	echo "report-only; set DEADCODE_STRICT=1 to fail on findings"

plugin: ## Export the Dola plugin ZIP
	@command -v node >/dev/null 2>&1 || { echo "node is required" >&2; exit 1; }
	@command -v zip >/dev/null 2>&1 || { echo "zip is required" >&2; exit 1; }
	@command -v unzip >/dev/null 2>&1 || { echo "unzip is required" >&2; exit 1; }
	@DOLA_PLUGIN_DIST="$(abspath $(DOLA_PLUGIN_DIST))" node "$(DOLA_PLUGIN_SCRIPT)"

dola-plugin: plugin ## Export the Dola plugin ZIP

doubao-plugin: plugin ## Compatibility alias for plugin

skill: ## Validate the repository-maintained bundled Skill
	@test -f "$(SKILL_DIR)/SKILL.md" || { echo "missing $(SKILL_DIR)/SKILL.md" >&2; exit 1; }
	@name=$$(awk '/^name:/{print $$2; exit}' "$(SKILL_DIR)/SKILL.md"); \
	if test "$$name" != "$(SKILL_NAME)"; then \
		echo "SKILL.md name '$$name' does not match SKILL_NAME '$(SKILL_NAME)'" >&2; \
		exit 1; \
	fi
	@echo "validated $(SKILL_DIR)"

# Cross-compile every platform and publish all 7 packages to npm. All safety
# rails live in scripts/release.mjs (see header). Requires npm auth through
# NODE_AUTH_TOKEN or an existing npm login.
npm-release: ## Build all platforms and publish to npm (version from git tag)
	node scripts/release.mjs

# Same as npm-release but `npm publish --dry-run`: builds + packs every package,
# enforces the rails, uploads nothing. Use this to rehearse a release.
npm-release-dry: ## Rehearse a release (build + pack, no upload)
	node scripts/release.mjs --dry-run

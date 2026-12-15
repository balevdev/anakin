# SPDX-FileCopyrightText: Boyan Balev and contributors
# SPDX-License-Identifier: Elastic-2.0

# verify and e2e are the only gates (I-PL-2). The targets they depend on are
# their steps, not further ways to check the repository.
# This file must work with GNU Make 3.81, which macOS ships.

SHELL := /bin/bash
.DEFAULT_GOAL := help

PKG ?= ./...
RUN ?= .

GO_MODULES := . api sdk
LINT := $(CURDIR)/bin/golangci-lint
TOOLS := bin/golangci-lint

.PHONY: help verify e2e test-focus fmt roadmap tools \
	check-build check-format check-lint check-modules check-test check-commits check-roadmap

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z0-9-]+:.*## / { printf "%-12s %s\n", $$1, $$2 }' Makefile

verify: check-build check-format check-lint check-modules check-test check-commits check-roadmap ## Run every check that needs no cluster

e2e: ## Run the journeys that need a real cluster
	go test -count=1 -tags e2e ./test/e2e/...

test-focus: $(TOOLS) ## Test one package: make test-focus PKG=./internal/apps/app [RUN=TestName]
	go test -count=1 -run '$(RUN)' $(PKG)

fmt: $(TOOLS) ## Format all Go code
	for m in $(GO_MODULES); do (cd $$m && $(LINT) fmt --config $(CURDIR)/.golangci.yml) || exit 1; done

roadmap: ## Render ROADMAP.md and PROGRESS.md from the Linear export
	go run ./hack/roadmap

tools: $(TOOLS) ## Build the pinned tools into bin/

# go install leaves an unchanged binary alone, so touch it to mark it as built.
$(TOOLS): tools/go.mod tools/go.sum
	cd tools && GOWORK=off GOBIN="$(CURDIR)/bin" go install tool
	@touch $@

# go.work can hide a module that does not build alone.
check-build:
	for m in $(GO_MODULES); do (cd $$m && GOWORK=off go build ./...) || exit 1; done

check-format: $(TOOLS)
	for m in $(GO_MODULES); do (cd $$m && $(LINT) fmt --diff --config $(CURDIR)/.golangci.yml) || exit 1; done

check-lint: $(TOOLS)
	for m in $(GO_MODULES); do (cd $$m && $(LINT) run --allow-parallel-runners --config $(CURDIR)/.golangci.yml ./...) || exit 1; done

check-modules:
	for m in $(GO_MODULES) tools; do (cd $$m && GOWORK=off go mod verify && GOWORK=off go mod tidy -diff) || exit 1; done

check-test: $(TOOLS)
	for m in $(GO_MODULES); do (cd $$m && go test -race -count=1 ./...) || exit 1; done

check-commits:
	go run ./hack/commits

check-roadmap:
	go run ./hack/roadmap -check

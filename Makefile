# SPDX-FileCopyrightText: Boyan Balev and contributors
# SPDX-License-Identifier: Elastic-2.0

# verify and e2e are the only gates (I-PL-2). The targets they depend on are
# their steps, not further ways to check the repository.
# This file must work with GNU Make 3.81, which macOS ships.

SHELL := /bin/bash
export GOTOOLCHAIN := $(shell sed -n 's/^toolchain //p' go.mod)
unexport CDPATH
.DEFAULT_GOAL := help

PKG ?= ./...
RUN ?= .

GO_MODULES := . api sdk
BUILD_ENV := CGO_ENABLED=0 GO111MODULE=on GOWORK=off GOENV=off GOFLAGS="-trimpath -buildvcs=true" \
	GOAMD64=v1 GOARM64=v8.0 GOEXPERIMENT= GOFIPS140=off GO_EXTLINK_ENABLED= \
	GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=status.showUntrackedFiles GIT_CONFIG_VALUE_0=normal \
	GIT_CONFIG_KEY_1=core.excludesFile GIT_CONFIG_VALUE_1=/dev/null
RENOVATE := ghcr.io/renovatebot/renovate:45.56.0@sha256:0190da03e9fd33a6140ff2f0dd4ce404a41bd06092b071b03996ce634b6e130b
REGISTRY := 127.0.0.1:5001
LINT := $(CURDIR)/bin/golangci-lint
TOOL_PACKAGES := $(shell sed -n '/^tool (/,/^)/s/^	//p' tools/go.mod)
GO_TOOLS := $(addprefix bin/,$(notdir $(TOOL_PACKAGES)))

.PHONY: help verify e2e test-focus fmt roadmap tools renovate-config vuln dist images run-images \
	check-build check-format check-lint check-workflows check-licences check-modules check-test \
	check-dist check-commits check-roadmap

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z0-9-]+:.*## / { printf "%-16s %s\n", $$1, $$2 }' Makefile

verify: check-build check-format check-lint check-workflows check-licences check-modules check-test check-dist check-commits check-roadmap ## Run every check that needs no cluster

e2e: ## Run the journeys that need a real cluster
	go test -count=1 -tags e2e ./test/e2e/...

test-focus: ## Test one package: make test-focus PKG=./internal/apps/app [RUN=TestName]
	go test -count=1 -run '$(RUN)' $(PKG)

fmt: bin/golangci-lint ## Format all Go code
	for m in $(GO_MODULES); do (cd $$m && $(LINT) fmt --config $(CURDIR)/.golangci.yml) || exit 1; done

roadmap: ## Render ROADMAP.md and PROGRESS.md from the Linear export
	go run ./hack/roadmap

tools: $(GO_TOOLS) bin/zizmor ## Build the pinned tools into bin/

dist: ## Build the release binaries and their checksums into dist/
	mkdir -p dist
	printf '%s\n' anakin/{darwin,linux,windows}/{amd64,arm64} {anakind,anakin-agent}/linux/{amd64,arm64} | xargs -P 8 -n 1 bash -c ' \
		IFS=/ read -r command os arch <<< $$1; ext=; test $$os != windows || ext=.exe; \
		$(BUILD_ENV) GOOS=$$os GOARCH=$$arch go build -o dist/$$command-$$os-$$arch$$ext ./cmd/$$command' build
	(cd dist; shasum -a 256 anakin*) > dist/SHA256SUMS

images: dist bin/ko bin/syft bin/sbom-utility ## Build the images and all SBOMs into dist/; needs the network
	@command -v jq > /dev/null || { echo "make images needs jq; install it"; exit 1; }
	for name in anakind anakin-agent; do \
		$(BUILD_ENV) bin/ko build --push=false --sbom=none --oci-layout-path=dist/images/$$name ./cmd/$$name || exit 1; \
		index=$$(jq '.manifests |= .[-1:]' dist/images/$$name/index.json) && echo "$$index" > dist/images/$$name/index.json || exit 1; \
	done
	hack/sbom.sh
	go test -count=1 -tags images -run 'TestImages|TestSBOMs' ./hack/repo

run-images: images ## Push the images to the registry on this machine and start them; needs Docker
	$(BUILD_ENV) GOOS=linux go build -o bin/uid ./hack/repo/testdata/uid
	set -e; run="docker run --rm --pull=always --label project=anakin"; \
	for name in anakind anakin-agent; do \
		want=$(REGISTRY)/$$name@$$(jq -r '.manifests[0].digest' dist/images/$$name/index.json); \
		pushed=$$(KO_DOCKER_REPO=$(REGISTRY)/$$name $(BUILD_ENV) bin/ko build --bare --sbom=none ./cmd/$$name); \
		test "$$pushed" = "$$want" || { echo "ko pushed $$pushed, dist/images has $$want"; exit 1; }; \
		$$run "$$want" --help || test $$? -lt 125 || { echo "$$want does not start"; exit 1; }; \
		uid=$$($$run -v "$(CURDIR)/bin/uid:/uid:ro" --entrypoint /uid "$$want"); \
		test "$$uid" -gt 0 || { echo "$$want runs as user '$$uid', want one that is not root"; exit 1; }; \
	done

renovate-config: ## Validate renovate.json with Renovate itself; needs Docker
	docker run --rm --label project=anakin -v "$(CURDIR)/renovate.json:/repo/renovate.json:ro" -w /repo $(RENOVATE) \
		renovate-config-validator --strict

vuln: bin/govulncheck ## Look for known vulnerabilities in code we call; needs the network
	cd hack/repo/testdata/vuln && GOWORK=off $(CURDIR)/bin/govulncheck ./unused
	@cd hack/repo/testdata/vuln && { GOWORK=off $(CURDIR)/bin/govulncheck ./called; code=$$?; \
		test $$code = 3 || { echo "govulncheck exits $$code on testdata/vuln/called, want 3; it does not find vulnerable calls"; exit 1; }; }
	export PATH="$$(go env GOROOT)/bin:$$PATH"; for m in $(GO_MODULES); do for os in darwin linux windows; do for arch in amd64 arm64; do \
		(cd $$m && GOOS=$$os GOARCH=$$arch GOWORK=off $(CURDIR)/bin/govulncheck ./...) || exit 1; done; done; done

# go install leaves an unchanged binary alone, so touch it to mark it as built.
$(GO_TOOLS): bin/%: tools/go.mod tools/go.sum
	cd tools && GOWORK=off GOBIN="$(CURDIR)/bin" go install $(filter %/$*,$(TOOL_PACKAGES))
	@touch $@

bin/zizmor: tools/zizmor.sha256
	set -e; target=$$(uname -sm | sed -E 's/^Darwin (.*)/\1-apple-darwin/; s/^Linux (.*)/\1-unknown-linux-gnu/; s/^arm64/aarch64/'); \
	line=$$(grep -F "/zizmor-$$target.tar.gz" tools/zizmor.sha256) || { echo "tools/zizmor.sha256 has no line for $$target; add it"; exit 1; }; \
	tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	curl -fsSL --max-time 120 --create-dirs -o "$$tmp/$${line##* }" "https://github.com/zizmorcore/zizmor/releases/download/$${line##* }"; \
	(cd "$$tmp"; echo "$$line" | shasum -a 256 -c -); \
	mkdir -p bin; tar -xzf "$$tmp/$${line##* }" -C "$$tmp" zizmor; mv "$$tmp/zizmor" $@; touch $@

# go.work can hide a module that does not build alone.
check-build:
	for m in $(GO_MODULES); do (cd $$m && GOWORK=off go build ./...) || exit 1; done

check-format: bin/golangci-lint
	for m in $(GO_MODULES); do (cd $$m && $(LINT) fmt --diff --config $(CURDIR)/.golangci.yml) || exit 1; done

check-lint: bin/golangci-lint
	for m in $(GO_MODULES); do (cd $$m && $(LINT) run --allow-parallel-runners --config $(CURDIR)/.golangci.yml ./...) || exit 1; done

check-workflows: bin/actionlint bin/zizmor
	bin/actionlint -shellcheck= -pyflakes=
	bin/zizmor --offline --strict-collection --no-progress .github

check-licences: bin/identify_license
	bash hack/licences.sh $(GO_MODULES)

check-modules:
	for m in $(GO_MODULES) tools; do (cd $$m && GOWORK=off go mod verify && GOWORK=off go mod tidy -diff) || exit 1; done

check-test test-focus: bin/actionlint bin/golangci-lint bin/identify_license bin/zizmor

check-test:
	for m in $(GO_MODULES); do (cd $$m && go test -race -count=1 ./...) || exit 1; done

check-dist: dist
	@test -s artifacts.allow || { echo "artifacts.allow is missing or empty; add a name and a maximum size in bytes per line"; exit 1; }
	@diff <((echo SHA256SUMS; cut -d' ' -f1 artifacts.allow) | LC_ALL=C sort) <(cd dist; find . ! -type d ! -path './images/*' ! -path './sbom/*' | sed 's,^\./,,' | LC_ALL=C sort) || \
		{ echo "artifacts.allow (<) and dist/ (>) differ; remove old files, or read docs/adr/0003-artifact-names.md before a rename"; exit 1; }
	@while read -r name max || test -n "$$name"; do \
		size=$$(($$(wc -c < "dist/$$name"))); \
		test "$$size" -le "$$max" || { echo "dist/$$name has $$size bytes, its maximum in artifacts.allow is '$$max'"; exit 1; }; \
	done < artifacts.allow

check-commits:
	go run ./hack/commits

check-roadmap:
	go run ./hack/roadmap -check

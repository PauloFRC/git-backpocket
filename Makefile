GOLANGCI_VERSION := v2.16.0
GREMLINS_VERSION := v0.10.0
MARKDOWNLINT_VERSION := 0.25.0
COVER_MIN ?= 80
FUZZTIME ?= 1m
# -test would hide code reached only by its own tests.
DEADCODE_FLAGS ?=
DEADCODE_IGNORE := ^internal/bpktest/

GOLANGCI := bin/golangci-lint

.PHONY: validate validate-slow fix test build

validate: validate-go markdown scan-secrets

validate-slow: validate
	$(MAKE) fuzz
	$(MAKE) test-external
	$(MAKE) mutate

fix: $(GOLANGCI)
	$(GOLANGCI) run --fix ./...

test:
	go test ./...

build:
	go build -o bin/ ./cmd/git-backpocket

# Parts of validate

.PHONY: validate-go tidy lint deadcode test-cover markdown scan-secrets

validate-go: tidy lint deadcode test-cover

tidy:
	go mod tidy -diff

lint: $(GOLANGCI)
	$(GOLANGCI) config verify
	$(GOLANGCI) run ./...

# deadcode exits 0 even when it finds dead code.
deadcode:
	@out=$$(go tool deadcode $(DEADCODE_FLAGS) ./...) || exit 1; \
	out=$$(printf '%s\n' "$$out" | grep -vE '$(DEADCODE_IGNORE)'); \
	if [ -n "$$out" ]; then printf '%s\n' "$$out"; exit 1; fi

test-cover:
	@pkgs=$$(go list ./...) || exit 1; \
	pkgs=$$(printf '%s\n' "$$pkgs" | grep -vE '/internal/bpktest(/|$$)' | paste -sd, -); \
	set -x; go test -race -shuffle=on -count=1 -covermode=atomic -coverpkg="$$pkgs" -coverprofile=cover.out ./...
	@go tool cover -func=cover.out | awk -v min=$(COVER_MIN) \
	  '/^total:/ {sub(/%/, "", $$3); pct = $$3 + 0; found = 1} \
	   END {if (!found) exit 2; printf "coverage %.1f%% (floor %d%%)\n", pct, min; exit (pct < min)}'

markdown:
	npx --yes markdownlint-cli2@$(MARKDOWNLINT_VERSION) "**/*.md"

scan-secrets:
	@sh scripts/scan-secrets.sh

# Parts of validate-slow

.PHONY: fuzz test-external mutate

# go test fuzzes only one test per run.
fuzz:
	@pkgs=$$(go list ./...) || exit 1; \
	for pkg in $$pkgs; do \
	  out=$$(go test -list '^Fuzz' $$pkg) || { printf '%s\n' "$$out"; exit 1; }; \
	  for name in $$(printf '%s\n' "$$out" | grep '^Fuzz'); do \
	    go test -run '^$$' -fuzz "^$$name\$$" -fuzztime $(FUZZTIME) $$pkg || exit 1; \
	  done; \
	done

test-external:
	RUN_EXTERNAL=1 go test -count=1 ./...

# The scripts in cmd/ test internal/ through a separate process.
mutate:
	go run github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION) unleash --cross-package --coverpkg=./... --test-selection=false

.PHONY: vuln

vuln:
	go tool govulncheck ./...

# Reinstalls when GOLANGCI_VERSION changes.
$(GOLANGCI): Makefile
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b bin $(GOLANGCI_VERSION)
	@touch $@

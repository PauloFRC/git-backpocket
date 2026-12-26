GOLANGCI_VERSION := v2.16.0
GREMLINS_VERSION := v0.10.0
MARKDOWNLINT_VERSION := 0.25.0
# mutate-diff checks the changes since this commit, including uncommitted files.
MUTATE_BASE ?= HEAD
RAPID_CHECKS ?= 1000
FUZZTIME ?= 1m
# -test would hide code reached only by its own tests.
DEADCODE_FLAGS ?=
DEADCODE_IGNORE := ^internal/bpktest/

GOLANGCI := bin/golangci-lint
GREMLINS := go run github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION)
# Fails when any mutant survives or is not covered. Thresholds are percentages.
# The fixed seed matters: with random rapid inputs, the same mutant can live in one run and die in the next.
# Test selection misses the scripts in cmd/, which test internal/ through a separate process.
MUTATE := RAPID_SEED=1 RAPID_NOFAILFILE=true $(GREMLINS) unleash --cross-package --coverpkg=./... --test-selection=false \
  --threshold-efficacy 100 --threshold-mutant-coverage 100 --fail-on errored --output-statuses lcte --output-diff-statuses l

.PHONY: validate validate-task validate-deep fix test build

validate: validate-go markdown scan-secrets

# test-cover runs the same tests as test-race.
validate-task: tidy lint deadcode markdown scan-secrets test-cover test-properties mutate-diff

# Mutates the whole module, not only the changes.
validate-deep: tidy lint deadcode markdown scan-secrets test-cover test-properties fuzz test-external mutate vuln

fix: $(GOLANGCI)
	$(GOLANGCI) run --fix ./...

test:
	go test ./...

build:
	go build -o bin/ ./cmd/git-backpocket

# Parts of validate

.PHONY: validate-go tidy lint deadcode test-race markdown scan-secrets

validate-go: tidy lint deadcode test-race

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

test-race:
	go test -race -shuffle=on -count=1 ./...

markdown:
	npx --yes markdownlint-cli2@$(MARKDOWNLINT_VERSION) "**/*.md"

scan-secrets:
	@sh scripts/scan-secrets.sh

# Parts of validate-task

.PHONY: test-cover test-properties mutate-diff check-nomutant

# The profile repeats a block once per test binary.
test-cover:
	@pkgs=$$(go list ./...) || exit 1; \
	pkgs=$$(printf '%s\n' "$$pkgs" | grep -vE '/internal/bpktest(/|$$)' | paste -sd, -); \
	set -x; go test -race -shuffle=on -count=1 -covermode=atomic -coverpkg="$$pkgs" -coverprofile=cover.out ./...
	@awk 'NR > 1 && $$2 > 0 {blocks[$$1]; if ($$3 > 0) hit[$$1]} \
	  END {for (b in blocks) {total++; if (!(b in hit)) {print "not covered: " b; missed++}} \
	    if (!total) {print "no statement measured"; exit 2} \
	    printf "%d of %d blocks covered\n", total - missed, total; exit (missed > 0)}' cover.out

test-properties:
	RAPID_CHECKS=$(RAPID_CHECKS) go test -count=1 -run '^TestProperty' ./...

mutate-diff: check-nomutant
	$(MUTATE) --diff $(MUTATE_BASE)

# gremlins accepts a directive with no reason.
check-nomutant:
	@found=$$(git grep --untracked -nE '//nomutant:' -- '*.go') || exit 0; \
	printf 'mutant exceptions, each needs approval:\n%s\n' "$$found"; \
	if printf '%s\n' "$$found" | grep -E '//nomutant:([^ ]*,)?all|//nomutant:[^ ]*[[:space:]]*$$' >/dev/null; then \
	  echo 'write //nomutant:<type> <reason>; "all" is not allowed' >&2; exit 1; fi

# Parts of validate-deep

.PHONY: fuzz test-external mutate vuln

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

mutate: check-nomutant
	$(MUTATE)

vuln:
	go tool govulncheck ./...

# Reinstalls when GOLANGCI_VERSION changes.
$(GOLANGCI): Makefile
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b bin $(GOLANGCI_VERSION)
	@touch $@

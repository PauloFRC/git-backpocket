GOLANGCI_VERSION := v2.16.0
GREMLINS_VERSION := v0.10.0
COVER_MIN ?= 80
# Applications: leave empty, so code reached only by its own tests is reported.
# Libraries: set to -test, because without a main package deadcode has no entry point.
DEADCODE_FLAGS ?=

GOLANGCI := bin/golangci-lint

.PHONY: validate tidy lint dead cover fix vuln mutate

validate: tidy lint dead cover

tidy:
	go mod tidy -diff

lint: $(GOLANGCI)
	$(GOLANGCI) config verify
	$(GOLANGCI) run ./...

# deadcode exits 0 even when it finds dead code, so any output is the failure.
# internal/testutil is imported only by tests, so main never reaches it.
dead:
	@out=$$(go tool deadcode $(DEADCODE_FLAGS) ./...) || exit 1; \
	out=$$(printf '%s\n' "$$out" | grep -v '^internal/testutil/'); \
	if [ -n "$$out" ]; then printf '%s\n' "$$out"; exit 1; fi

cover:
	go test -race -shuffle=on -count=1 -covermode=atomic -coverpkg=./... -coverprofile=cover.out ./...
	@go tool cover -func=cover.out | awk -v min=$(COVER_MIN) \
	  '/^total:/ {sub(/%/, "", $$3); pct = $$3 + 0; found = 1} \
	   END {if (!found) exit 2; printf "coverage %.1f%% (floor %d%%)\n", pct, min; exit (pct < min)}'

fix: $(GOLANGCI)
	$(GOLANGCI) run --fix ./...

vuln:
	go tool govulncheck ./...

mutate:
	go run github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION) unleash

# Depends on this file so that changing GOLANGCI_VERSION reinstalls the binary.
$(GOLANGCI): Makefile
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_VERSION)/install.sh | sh -s -- -b bin $(GOLANGCI_VERSION)
	@touch $@

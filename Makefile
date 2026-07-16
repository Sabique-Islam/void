.PHONY: build install setup doctor sync test clean help

BINARY := void
MAIN   := ./cmd/void
OUT    := ./bin/$(BINARY)

help:
	@echo "Void — curiosity-driven offensive security toolkit"
	@echo ""
	@echo "  make build     Build void CLI to bin/void"
	@echo "  make install   Install to \$$GOPATH/bin or /usr/local/bin"
	@echo "  make setup     Run interactive toolchain setup"
	@echo "  make doctor    Check security toolchain"
	@echo "  make sync      Sync data/*.yaml to internal/assets/"
	@echo "  make test      Run Go tests"
	@echo "  make clean     Remove build artifacts"

build: sync
	@mkdir -p bin
	go build -o $(OUT) $(MAIN)
	@echo "Built $(OUT)"

install: build
	cp $(OUT) $(shell go env GOPATH)/bin/$(BINARY) 2>/dev/null || sudo cp $(OUT) /usr/local/bin/$(BINARY)
	@echo "Installed void"

setup:
	@chmod +x scripts/*.sh
	@./scripts/setup-tools.sh

doctor: build
	@$(OUT) tools doctor

sync:
	@cp data/resources.yaml internal/assets/resources.yaml
	@cp data/tools.yaml internal/assets/tools.yaml
	@echo "Synced assets"

test:
	go test ./...

clean:
	rm -rf bin/
	go clean

# Quick dev run
run:
	go run $(MAIN) $(ARGS)

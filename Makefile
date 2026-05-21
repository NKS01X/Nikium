FILE ?= example.nik

run: build
	./nikium $(FILE)

build:
	go build -o nikium main.go

test:
	go test -v -race ./...

PREFIX ?= /usr/local

vet:
	go vet ./...

vsix:
	cd .vscode/extensions/nikium-syntax && npm install && npx --yes @vscode/vsce package --skip-license

install: build vsix
	@echo "Installing nikium binary to $(PREFIX)/bin..."
	mkdir -p $(PREFIX)/bin
	cp nikium $(PREFIX)/bin/
	@echo "Installing standard library to $(PREFIX)/lib/nikium/stdlib..."
	mkdir -p $(PREFIX)/lib/nikium/stdlib
	cp -rf stdlib/* $(PREFIX)/lib/nikium/stdlib/
	@if command -v code >/dev/null 2>&1; then \
		echo "Installing VS Code extension..."; \
		code --install-extension .vscode/extensions/nikium-syntax/*.vsix; \
	else \
		echo "VS Code 'code' CLI not found, skipping extension installation."; \
	fi

.PHONY: run build test vet vsix install

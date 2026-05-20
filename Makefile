.PHONY: all build install clean test

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS = -ldflags "-X main.version=$(VERSION)"

all: build

build:
	go build $(LDFLAGS) -o dist/xport ./cmd/xport
	@echo "Build complete. Binary is at dist/xport"

install: build
	@echo "Installing xport to /usr/local/bin..."
	@echo "You may be prompted for your administrator password."
	sudo cp dist/xport /usr/local/bin/xport
	sudo chmod +x /usr/local/bin/xport
	@echo "Installation complete! You can now run 'xport' from anywhere."

clean:
	rm -rf dist

# Cross-platform builds (for deploying to other devices)
build-linux:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/xport-linux ./cmd/xport
	@echo "Linux (AMD64) binary created at dist/xport-linux"

build-pi:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/xport-pi ./cmd/xport
	@echo "Raspberry Pi (ARM64) binary created at dist/xport-pi"

build-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/xport-windows.exe ./cmd/xport
	@echo "Windows binary created at dist/xport-windows.exe"

build-all: build build-linux build-pi build-windows


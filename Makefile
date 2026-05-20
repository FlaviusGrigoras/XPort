.PHONY: all build install clean test

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS = -ldflags "-X main.version=$(VERSION)"

all: build

build:
	cd xport && go build $(LDFLAGS) -o xport ./cmd/xport
	@echo "Build complete. Binary is at xport/xport"

install: build
	@echo "Installing xport to /usr/local/bin..."
	@echo "You may be prompted for your administrator password."
	sudo cp xport/xport /usr/local/bin/xport
	sudo chmod +x /usr/local/bin/xport
	@echo "Installation complete! You can now run 'xport' from anywhere."

clean:
	cd xport && rm -f xport xport-linux xport-windows.exe

# Cross-platform builds (for deploying to other devices)
build-linux:
	cd xport && GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o xport-linux ./cmd/xport
	@echo "Linux (AMD64) binary created at xport/xport-linux"

build-pi:
	cd xport && GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o xport-pi ./cmd/xport
	@echo "Raspberry Pi (ARM64) binary created at xport/xport-pi"

build-windows:
	cd xport && GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o xport-windows.exe ./cmd/xport
	@echo "Windows binary created at xport/xport-windows.exe"

build-all: build build-linux build-pi build-windows


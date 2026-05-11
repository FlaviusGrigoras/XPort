.PHONY: all build install clean test

all: build

build:
	cd xport && go build -o xport ./cmd/xport
	@echo "Build complete. Binary is at xport/xport"

install: build
	@echo "Installing xport to /usr/local/bin..."
	@echo "You may be prompted for your administrator password."
	sudo cp xport/xport /usr/local/bin/xport
	sudo chmod +x /usr/local/bin/xport
	@echo "Installation complete! You can now run 'xport' from anywhere."

clean:
	cd xport && rm -f xport

test:
	cd xport && go test ./... -v -timeout 30s

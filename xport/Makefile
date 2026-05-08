.PHONY: build run-server run-client clean test

build:
	go build -o xport ./cmd/xport

run-server: build
	./xport start server

run-client: build
	./xport start client

clean:
	rm -f xport

test:
	go test ./... -v -timeout 30s
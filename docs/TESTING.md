# Testing XPort Go Implementation

## Prerequisites
- Go 1.21+ installed

## Test 1: Framing Protocol (Unit Test)

```bash
go test ./internal/protocol/...
```

Expected output: `ok github.com/anomalyco/xport/internal/protocol`

## Test 2: Verify TCP Client/Server Compile

```bash
go build ./...
```

Expected: No output (successful compilation)

## Test 3: Manual TCP Test

Start server:
```bash
./dist/xport server --listen :8080 --proto tcp
```

Start client in another terminal:
```bash
./dist/xport client --connect localhost:8080 --local :3000 --proto tcp
```

Test with curl:
```bash
curl http://localhost:3000
```

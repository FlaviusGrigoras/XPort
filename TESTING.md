# Testing XPort Go Implementation

## Prerequisites
- Go 1.21+ installed
- No Python processes running on test ports

## Test 1: Framing Protocol (Unit Test)

```bash
cd xport && go test ./internal/protocol/...
```

Expected output: `ok github.com/anomalyco/xport/internal/protocol`

## Test 2: Verify TCP Client/Server Compile

```bash
cd xport && go build ./...
```

Expected: No output (successful compilation)

## Test 3: Manual TCP Test (Once CLI is ready in Phase 1.6)

Start server:
```bash
./xport server --listen :8080 --proto tcp
```

Start client in another terminal:
```bash
./xport client --connect localhost:8080 --local :3000 --proto tcp
```

Test with curl:
```bash
curl http://localhost:3000
```

## Notes
- Python files (client.py, server.py) are independent - they don't interfere with Go code
- All Go code is in `xport/` directory
- Tests use only Go standard library, no external dependencies

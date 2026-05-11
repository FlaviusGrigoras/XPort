# XPort - Advanced Tunneling Tool

XPort is a high-performance tunneling tool that supports both TCP and UDP protocol forwarding over a single multiplexed TCP connection.

## Installation

### Mac / Linux (Global Installation)
To install XPort globally so you can run it from any terminal:
```bash
make install
```
*Note: You may be prompted for your administrator password to place the binary in `/usr/local/bin`.*

### Cross-Platform (Go Install)
If you have Go installed, you can use the standard Go distribution (works on Windows, Mac, Linux):
```bash
cd xport
go install ./cmd/xport
```
*(Ensure your `~/go/bin` or `$GOPATH/bin` is in your system `$PATH`)*

## Quick Start Guide

### 1. Start the Server
Run the headless server on a central machine (e.g., a VPS) to accept incoming tunnel requests:
```bash
xport start server --pool-min 8000 --pool-max 8009
```
*This starts the Handshake listener on port 9100.*

### 2. Connect a Client (TCP Tunnel)
If you have a local web server running on `127.0.0.1:8080` that you want to expose publicly:
```bash
xport start client --proto tcp
```
- **Enter Server IP**: `<your-vps-ip>`
- **Enter Local Port**: `8080`

XPort will tunnel your connection and output the public URL (e.g., `<your-vps-ip>:8000`).

### 3. Connect a Client (UDP Tunnel)
If you are running a local UDP game server or DNS resolver on port `5353`:
```bash
xport start client --proto udp
```
- **Enter Server IP**: `<your-vps-ip>`
- **Enter Local Port**: `5353`

External UDP traffic directed to `<your-vps-ip>:8001` will now seamlessly and statelessly route to your local UDP service.

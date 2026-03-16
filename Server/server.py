#!/usr/bin/env python
import asyncio
import json
import ssl
import struct

active_tunnels = {}

TCP_IP = "0.0.0.0"
TCP_PORT = 6565
BUFFER_SIZE = 1024

active_public_connections = {}
connection_counter = 0
active_clients = 0
AVAILABLE_PORTS = {port: None for port in range(7000, 7010)}


async def handle_public_client(public_reader, public_writer, tunnel_writer):
    global connection_counter
    connection_id = connection_counter
    connection_counter += 1

    active_public_connections[connection_id] = public_writer

    while True:
        data = await public_reader.read(4096)
        if not data:
            break
        await send_frame(tunnel_writer, connection_id, data)


async def handle_client(reader, writer):
    global active_clients
    active_clients += 1

    addr = writer.get_extra_info("peername")
    print(f"[+] New connection from: {addr}")
    print(f"[i] Active clients: {active_clients}")

    assigned_port = None
    public_server = None

    try:
        data = await reader.read(1024)
        if not data:
            print(f"[-] Client {addr} disconnected instantly")
            return

        request = json.loads(data.decode("utf-8"))

        if request.get("action") == "request_port":
            response_data = {"status": "error", "message": "No free ports available"}
            assigned_port = None

            for port, state in AVAILABLE_PORTS.items():
                if state is None:
                    AVAILABLE_PORTS[port] = addr
                    assigned_port = port
                    response_data = {"status": "success", "assigned_port": port}
                    break

            writer.write(json.dumps(response_data).encode("utf-8"))
            await writer.drain()

            if response_data["status"] == "error":
                return

            tunnel_connections = {}
            connection_counter = 1

            write_lock = asyncio.Lock()

            async def handle_external_user(user_reader, user_writer):
                nonlocal connection_counter
                conn_id = connection_counter
                connection_counter += 1
                tunnel_connections[conn_id] = user_writer
                user_addr = user_writer.get_extra_info("peername")
                print(f"[+] Internet user connected: {user_addr} (ID: {conn_id})")

                try:
                    while True:
                        user_data = await user_reader.read(4096)
                        if not user_data:
                            break
                        await send_frame(writer, conn_id, user_data, write_lock)
                except Exception as e:
                    print(f"[-] Internet user {conn_id} error: {e}")
                finally:
                    if conn_id in tunnel_connections:
                        del tunnel_connections[conn_id]
                    try:
                        await send_frame(writer, conn_id, b"", write_lock)
                    except Exception:
                        pass
                    user_writer.close()
                    print(f"[-] Internet user {conn_id} disconnected")

            print(f"[*] Opening public port {assigned_port}...")
            public_server = await asyncio.start_server(
                handle_external_user, "0.0.0.0", assigned_port
            )

    except Exception as e:
        print(f"[!] Error negotiating with {addr}: {e}")
        return

    print(f"[*] Tunnel active for {addr}. Forwarding data...")

    # Forward responses from client back to internet users
    while True:
        conn_id, payload = await read_frame(reader)

        if conn_id is None:
            print(f"[!] Tunnel with {addr} closed.")
            break

        if conn_id not in tunnel_connections:
            continue

        if not payload:
            try:
                tunnel_connections[conn_id].close()
            except Exception:
                pass
            del tunnel_connections[conn_id]
            print(f"[-] Closed internet user {conn_id} (client signal)")
            continue

        try:
            tunnel_connections[conn_id].write(payload)
            await tunnel_connections[conn_id].drain()
        except Exception as e:
            print(f"[!] Error sending to internet user {conn_id}: {e}")
            del tunnel_connections[conn_id]

    if assigned_port:
        AVAILABLE_PORTS[assigned_port] = None
        print(f"[*] Port {assigned_port} freed.")

    if public_server:
        public_server.close()
        await public_server.wait_closed()
        print(f"[*] Public server on port {assigned_port} closed.")

    writer.close()
    await writer.wait_closed()
    print(f"[-] Connection with {addr} closed.")


HEADER_FORMAT = "!II"
HEADER_SIZE = struct.calcsize(HEADER_FORMAT)


async def send_frame(tunnel_writer, connection_id, data, lock=None):
    """Pack and send frame on tunnel"""
    header = struct.pack(HEADER_FORMAT, connection_id, len(data))
    if lock:
        async with lock:
            tunnel_writer.write(header + data)
            await tunnel_writer.drain()
    else:
        tunnel_writer.write(header + data)
        await tunnel_writer.drain()


async def read_frame(tunnel_reader):
    """Read one frame and unpack"""
    try:
        header_data = await tunnel_reader.readexactly(HEADER_SIZE)
        connection_id, data_length = struct.unpack(HEADER_FORMAT, header_data)
        payload = await tunnel_reader.readexactly(data_length)

        return connection_id, payload
    except asyncio.IncompleteReadError:
        return None, None


async def main():
    async def _handle_client_wrapper(reader, writer):
        global active_clients
        try:
            await handle_client(reader, writer)
        finally:
            active_clients -= 1
            print(f"[i] Active clients: {active_clients}")

    ssl_context = ssl.create_default_context(ssl.Purpose.CLIENT_AUTH)
    ssl_context.load_cert_chain(certfile="cert.pem", keyfile="key.pem")

    server = await asyncio.start_server(
        _handle_client_wrapper, TCP_IP, TCP_PORT, ssl=ssl_context
    )

    addrs = ", ".join(str(sock.getsockname()) for sock in server.sockets)
    print(f"[*] Server started and is listening on {addrs}...")

    async with server:
        await server.serve_forever()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n[!] The server was forced closed (Ctrl+C)")

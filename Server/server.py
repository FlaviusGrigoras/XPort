#!/usr/bin/env python
import asyncio
import json
import ssl
import struct

TCP_IP = "0.0.0.0"
TCP_PORT = 6565
BUFFER_SIZE = 1024

active_public_connections = {}
connection_counter = 0
active_clients = 0
AVAILABLE_PORTS = {port: None for port in range(6000, 6010)}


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

    # writer.get_extra_info('peername') for client (IP, Port)
    addr = writer.get_extra_info("peername")
    print(f"[+] New connection from: {addr}")
    print(f"[i] Active clients right now: {active_clients}")

    assigned_port = None

    try:
        data = await reader.read(1024)
        if not data:
            print(f"[-] Client {addr} disconnected instantly")
            return

        request = json.loads(data.decode("utf-8"))

        if request.get("action") == "request_port":
            response_data = {"status": "error", "message": "There are no free ports"}
            assigned_port = None

            for port, stare in AVAILABLE_PORTS.items():
                if stare is None:
                    AVAILABLE_PORTS[port] = addr
                    assigned_port = port

                    response_data = {"status": "success", "assigned_port": port}
                    break

            writer.write(json.dumps(response_data).encode("utf-8"))
            await writer.drain()

            if response_data["status"] == "error":
                writer.close()
                return

            tunnel_connections = {}
            connection_counter = 1

            # Function to gestionate one user from internet
            async def handle_external_user(user_reader, user_writer):
                nonlocal connection_counter
                conn_id = connection_counter
                connection_counter += 1

                tunnel_connections[conn_id] = user_writer
                user_addr = user_writer.get_extra_info("peername")
                print(
                    f"[+] User connected from internet: {user_addr} (Assigned ID: {conn_id})"
                )

                try:
                    while True:
                        user_data = await user_reader.read(4096)
                        if not user_data:
                            break
                        await send_frame(writer, conn_id, user_data)
                except Exception as e:
                    print(f"[-] Connection with internet user {conn_id} closed: {e}")
                finally:
                    if conn_id in tunnel_connections:
                        del tunnel_connections[conn_id]
                    user_writer.close()

            print(f"[*] Oppening public port {assigned_port} to the internet...")
            public_server = await asyncio.start_server(
                handle_external_user, "0.0.0.0", assigned_port
            )

    except Exception as e:
        print(f"[!] Error negociating with {addr}: {e}")
        writer.close()
        return

    print(f"[*] Finished nociating with {addr}. Waiting for data...")

    # Unpack data from tunnel
    while True:
        # Reading data from client.py
        conn_id, payload = await read_frame(reader)

        if conn_id is None:
            print(f"[!] Tunnel connection with {addr} was closed.")
            break

        # Seding data to designated user
        if conn_id in tunnel_connections:
            try:
                tunnel_connections[conn_id].write(payload)
                await tunnel_connections[conn_id].drain()
            except Exception as e:
                print(
                    f"[!] Unexpected error sending data to public user {conn_id}: {e}"
                )
    # -- CLEANING --
    active_clients-=1

    if assigned_port:
        AVAILABLE_PORTS[assigned_port] = None
        print(f"[*] Port {assigned_port} was cleared.")

        if "public_server" in locals():
            public_server.close()
            await public_server.wait_closed()
            print(f"[*] Public server on port {assigned_port} was closed.")

    print(f"[-] Connection with {addr} closed.")
    writer.close()
    await writer.wait_closed()
    print(f"[i] Active clients right now: {active_clients}")


HEADER_FORMAT = "!II"
HEADER_SIZE = struct.calcsize(HEADER_FORMAT)


async def send_frame(tunnel_writer, connection_id, data):
    """Pack and send frame on tunnel"""
    data_length = len(data)

    # 8 bytes header
    header = struct.pack(HEADER_FORMAT, connection_id, data_length)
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
    ssl_context = ssl.create_default_context(ssl.Purpose.CLIENT_AUTH)
    ssl_context.load_cert_chain(certfile="cert.pem", keyfile="key.pem")

    server = await asyncio.start_server(
        handle_client, TCP_IP, TCP_PORT, ssl=ssl_context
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

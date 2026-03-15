#!/usr/bin/env python
import asyncio
import json
import ssl
import struct


async def negotiate_tunnel(reader, writer):
    request_data = {"action": "request_port", "protocol": "tcp"}

    print("[*] Requesting an port from server...")
    writer.write(json.dumps(request_data).encode("utf-8"))
    await writer.drain()

    response_bytes = await reader.read(1024)
    if not response_bytes:
        print("[!] Server closed conection while negociating.")
        return None

    response = json.loads(response_bytes.decode("utf-8"))

    if response.get("status") == "success":
        assigned_port = response.get("assigned_port")
        print(f"[+] Success! The server allocated the public port: {assigned_port}")
        return assigned_port
    else:
        print(f"[-] Error from server: {response.get('message')}")
        return None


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


local_connections = {}


async def relay_local_to_tunnel(local_reader, tunnel_writer, conn_id):
    """Read data from local application and send them back through tunnel"""
    try:
        while True:
            data = await local_reader.read(4096)
            if not data:
                break
            await send_frame(tunnel_writer, conn_id, data)
    except Exception as e:
        print(f"[-] Local connexion {conn_id} was closed: {e}")
    finally:
        # Clear dictionary on connexion close
        if conn_id in local_connections:
            del local_connections[conn_id]


async def listen_to_tunnel(tunnel_reader, tunnel_writer):
    print(f"[*] Waiting for data through tunnel for local port {LOCAL_PORT}...")

    while True:
        conn_id, data = await read_frame(tunnel_reader)
        if conn_id is None:
            print("[!] Tunnel was closed")
            break
        if conn_id not in local_connections:
            try:
                local_r, local_w = await asyncio.open_connection(
                    "127.0.0.1", LOCAL_PORT
                )
                local_connections[conn_id] = local_w

                asyncio.create_task(
                    relay_local_to_tunnel(local_r, tunnel_writer, conn_id)
                )
            except ConnectionRefusedError:
                print(f"[!] Local application on port {LOCAL_PORT} was closed")
                continue

        local_connections[conn_id].write(data)
        await local_connections[conn_id].drain()


async def main():
    global TCP_IP, TCP_PORT, LOCAL_PORT

    TCP_IP = input("Enter server IP: ")
    TCP_PORT = int(input("Enter sever control port: "))
    LOCAL_PORT = int(input("Enter local app port: "))

    ssl_context = ssl.create_default_context(ssl.Purpose.SERVER_AUTH)
    ssl_context.check_hostname = False
    ssl_context.verify_mode = ssl.CERT_NONE

    try:
        reader, writer = await asyncio.open_connection(
            TCP_IP, TCP_PORT, ssl=ssl_context
        )

        assigned_port = await negotiate_tunnel(reader, writer)

        if assigned_port:
            print("\n" + "=" * 50)
            print("[+] SUCCESS! The tunnel is ready.")
            print(f"[+] Now you can connect using: {TCP_IP}:{assigned_port}")
            print("=" * 50 + "\n")

            await listen_to_tunnel(reader, writer)

    except ConnectionRefusedError:
        print("[!] I can't connect to the server public control.")


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n[!] Client closed connection (Ctrl+C).")

#!/usr/bin/env python
import asyncio
import json

TCP_IP = "0.0.0.0"
TCP_PORT = 6565
BUFFER_SIZE = 1024

active_clients = 0
AVAILABLE_PORTS = {port: None for port in range(6000, 6010)}


async def handle_client(reader, writer):
    global active_clients
    active_clients += 1

    # writer.get_extra_info('peername') for client (IP, Port)
    addr = writer.get_extra_info("peername")
    print(f"[+] New connection from: {addr}")
    print(f"[i] Active clients right now: {active_clients}")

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

            # OPEN PUBLIC SERVER FOR PLAYERS
            async def handle_external_user(user_reader, user_writer):
                user_addr = user_writer.get_extra_info("peername")
                print(
                    f"[+] User connected from internet: {user_addr} on port: {assigned_port}"
                )

                # TODO: Implement traffic logic
                user_writer.write(b"Hello world\n")
                await user_writer.drain()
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

    while True:
        try:
            # 'await' to not block the server while waiting for data
            data = await reader.read(BUFFER_SIZE)
            if not data:
                break
            message = data.decode("utf-8")
            print(f"[{addr[1]}] Sent: {message}")

            writer.write(f"{message}".encode("utf-8"))

            # Drain the buffer
            await writer.drain()

        except ConnectionResetError:
            # CTRL+C
            print(f"[!] Connection with {addr} was violently closed (reset by peer).")
            break
        except Exception as e:
            print(f"[!] Unexpected error with {addr}: {e}")
            break
    active_clients -= 1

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


async def main():
    server = await asyncio.start_server(handle_client, TCP_IP, TCP_PORT)

    addrs = ", ".join(str(sock.getsockname()) for sock in server.sockets)
    print(f"[*] Server started and is listening on {addrs}...")

    async with server:
        await server.serve_forever()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n[!] The server was forced closed (Ctrl+C)")

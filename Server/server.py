#!/usr/bin/env python
import asyncio

TCP_IP = "0.0.0.0"
TCP_PORT = 6565
BUFFER_SIZE = 1024

active_clients = 0


async def handle_client(reader, writer):
    global active_clients
    active_clients += 1

    # writer.get_extra_info('peername') for client (IP, Port)
    addr = writer.get_extra_info("peername")
    print(f"[+] New connection from: {addr}")
    print(f"[i] Active clients right now: {active_clients}")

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

#!/usr/bin/env python
import asyncio

TCP_IP = input("Enter your server IP: ")
TCP_PORT = int(input("Enter your server port: "))


async def relay_data(reader, writer, direction_name):
    try:
        while True:
            data = await reader.read(4096)
            if not data:
                break
            writer.write(data)
            await writer.drain()
    except ConnectionResetError:
        print(f"[!] Connection was closed on direction {direction_name}")
    except Exception as e:
        print(f"[!] Error on direction {direction_name}: {e}")


async def handle_local_connection(local_reader, local_writer):
    print("[+] An local application connected! Oppening tunnel to server...")
    try:
        remote_reader, remote_writer = await asyncio.open_connection(TCP_IP, TCP_PORT)
    except ConnectionRefusedError:
        print("[!] I can't connect to external server. Is it open?")
        local_writer.close()
        return

    task1 = asyncio.create_task(
        relay_data(local_reader, remote_writer, "Local -> Remote")
    )
    task2 = asyncio.create_task(
        relay_data(remote_reader, local_writer, "Remote -> Local")
    )

    await asyncio.wait([task1, task2], return_when=asyncio.FIRST_COMPLETED)

    print("[-] Closing tunnel for this client")
    local_reader.close()
    remote_writer.close()

    await local_writer.wait_closed()
    await remote_writer.wait_closed()


async def main():
    local_server = await asyncio.start_server(
        handle_local_connection, "127.0.0.1", 8086
    )

    print("[*] The client tunnel is listening on 127.0.0.1:8086...")
    async with local_server:
        await local_server.serve_forever()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n[!] Clientul a fost oprit (Ctrl+C).")

#!/usr/bin/env python
import asyncio
import json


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
    global TCP_IP, TCP_PORT, LOCAL_PORT

    TCP_IP = input("Enter server IP: ")
    TCP_PORT = int(input("Enter sever control port: "))
    LOCAL_PORT = int(input("Enter local app port: "))

    try:
        reader, writer = await asyncio.open_connection(TCP_IP, TCP_PORT)

        assigned_port = await negotiate_tunnel(reader, writer)

        if assigned_port:
            print("\n" + "=" * 50)
            print("[+] SUCCESS! The tunnel is ready.")
            print(f"[+] Now you can connect using: {TCP_IP}:{assigned_port}")
            print("=" * 50 + "\n")

            while True:
                # TODO: Implement the logic
                await asyncio.sleep(1)
    except ConnectionRefusedError:
        print("[!] I can't connect to the server public control.")


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n[!] Clientul a fost oprit (Ctrl+C).")

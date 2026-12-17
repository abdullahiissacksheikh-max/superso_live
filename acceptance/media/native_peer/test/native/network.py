"""Private synthetic issuer and ciphertext relay for one emulator and one Chrome.
The fixture accepts only loopback peers and provides no application accounts.
"""
import asyncio
import base64
import json
from http import HTTPStatus
import os
from pathlib import Path
import time
import uuid

import websockets
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.asymmetric.x25519 import X25519PublicKey

def enc(value):
    return base64.urlsafe_b64encode(value).decode().rstrip('=')

def require(ok):
    if not ok:
        raise ValueError("protocol")

def identifier(n):
    return f'{n}2345678-0123-4567-8123-456789abcdef'

signer = Ed25519PrivateKey.generate()
pins = set()

def issue(raw, epoch, peer):
    key = serialization.load_der_public_key(raw)
    require(isinstance(key, X25519PublicKey) and raw not in pins)
    require(key.public_bytes(serialization.Encoding.DER, serialization.PublicFormat.SubjectPublicKeyInfo) == raw)
    pins.add(raw)
    issued = int(time.time())
    row = dict(project=identifier(1), session=identifier(2), participant=identifier(peer),
               id=str(uuid.uuid4()), epoch=epoch, algorithm="x25519", public_key=enc(raw),
               issued=issued, expires=issued+30)
    body = 'superso-media-member-v1.' + enc(json.dumps(row, separators=(',', ':')).encode())
    row.update(session_id=row['session'], participant_id=row['participant'],
               membership=body + '.' + enc(signer.sign(body.encode())))
    return json.dumps(row)

async def sample(source, epoch):
    packet = await source.recv()
    require(type(packet) is bytes and 32 < len(packet) < 65536 and int.from_bytes(packet[:4], 'big') == epoch)
    return packet

async def run():
    queues = {role: asyncio.Queue(maxsize=1) for role in ['/browser','/device']}
    connected = {}
    async def accept(ws):
        role = ws.path
        expected = origin if role == '/browser' else None
        if role not in queues or ws.request_headers.get("Origin") != expected or (role in connected and not connected[role].closed):
            return
        connected[role] = ws
        try:
            queues[role].put_nowait(ws)
            await ws.wait_closed()
        finally:
            if connected.get(role) is ws:
                del connected[role]

    async def page(path, headers):
        if path == '/':
            return HTTPStatus.OK, [('Content-Type', 'text/html')], b'<!doctype html><meta charset=utf-8>'
        return None

    async with websockets.serve(accept, '127.0.0.1', 0, compression=None, max_size=65536,
                                max_queue=2, close_timeout=3, process_request=page) as server:
        port = server.sockets[0].getsockname()[1]
        origin = 'http://127.0.0.1:' + str(port)
        issuer = signer.public_key().public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw)
        Path('public.cfg').write_text(str(port) + ' ' + enc(issuer) + '\n')
        for epoch in (1,2,3):
            if epoch != 2:
                device = await queues['/device'].get()
                browser = await queues['/browser'].get()
            public = await device.recv()
            remote = await browser.recv()
            await browser.send(issue(public, epoch, 3))
            await device.send(issue(remote, epoch, 4))
            for kind in ('audio','video'):
                await browser.send(await sample(device, epoch))
                await device.send(await sample(browser, epoch))
            require(await device.recv() == 'decoded')
            require(await browser.recv() == 'decoded')
            print(f'epoch {epoch} signed fresh peers and bidirectional Opus VP8 decoded', flush=True)
            if epoch == 2:
                await browser.send('revoked')
                await device.send('revoked')
                # Discard an actual in-flight ciphertext. Never forward it.
                require(await browser.recv() == 'closed')
                await sample(device, epoch)
                await device.send('denied')
                require(await device.recv() == 'closed')
                await asyncio.gather(browser.close(code=4003), device.close(code=4003))
                print('revocation closed old channel', flush=True)
            else:
                for ws in (browser, device):
                    await ws.send('rotate' if epoch == 1 else 'complete')
        require(len(pins) == 6)
        require(await browser.recv() == 'done' and await device.recv() == 'done')
        print('PASS network rotation revocation and reconnect', flush=True)

if __name__ == '__main__':
    os.umask(0o077)
    try:
        asyncio.run(asyncio.wait_for(run(), 480))
    except Exception as exc:
        print('Relay failed', type(exc).__name__, flush=True)
        raise SystemExit(1)

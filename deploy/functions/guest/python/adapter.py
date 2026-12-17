"""Trusted Python isolated-mode guest adapter. Never load tenant code on a host."""
import asyncio
import importlib.util
import inspect
import json
import math
import os
from pathlib import Path
import struct
import threading
import sys
import uuid
from datetime import datetime, timezone

PROTOCOL = 'superso.functions/1'
MAX_FRAME = 320 * 1024
MAX_VALUE = 256 * 1024

def exact(n, fd=3):
    data = bytearray()
    while len(data) < n:
        piece = os.read(fd, n - len(data))
        if not piece:
            raise ValueError('truncated')
        data.extend(piece)
    return bytes(data)

_service_lock = threading.Lock()

def call(operation_id, action, resource, input):
    with _service_lock:
        return _call(operation_id, action, resource, input)

def _call(operation_id, action, resource, input):
    op = str(uuid.UUID(operation_id))
    msg = encoded(dict(operation_id=op, action=action, resource=resource, input=input))
    if len(msg) > 65536:
        raise ValueError('broker request')
    buf = memoryview(struct.pack('>I', len(msg)) + msg)
    while buf:
        n = os.write(5, buf)
        if not n:
            raise ValueError('broker closed')
        buf = buf[n:]
    size, = struct.unpack('>I', exact(4, 5))
    if not 0 < size <= MAX_FRAME:
        raise ValueError('broker response')
    reply = json.loads(exact(size, 5), object_pairs_hook=pairs)
    if reply.get('operation_id') != op or reply.get('ok') is not True:
        raise ValueError('broker unavailable')
    return reply['output']

def pairs(items):
    out = {}
    for k, v in items:
        if k in out:
            raise ValueError('duplicate')
        out[k] = v
    return out

def finite(v, depth=0, parents=None):
    if depth > 32:
        raise ValueError('depth')
    if v is None or isinstance(v, bool):
        return
    if isinstance(v, str):
        v.encode('utf-8', errors='strict')
        return
    if isinstance(v, (int, float)):
        if not math.isfinite(v):
            raise ValueError('number')
        return
    if type(v) not in (dict, list):
        raise ValueError('json')
    parents = set() if parents is None else parents
    if id(v) in parents:
        raise ValueError('cycle')
    parents.add(id(v))
    if isinstance(v, dict):
        for k, child in v.items():
            if not isinstance(k, str):
                raise ValueError('key')
            finite(k)
            finite(child, depth + 1, parents)
    else:
        for child in v:
            finite(child, depth + 1, parents)
    parents.remove(id(v))

def encoded(v):
    finite(v)
    return json.dumps(v, ensure_ascii=False, allow_nan=False, separators=(',', ':')).encode('utf-8')

def emit(v):
    data = encoded(v)
    if len(data) > MAX_FRAME:
        raise ValueError('output')
    frame = struct.pack('>I', len(data)) + data
    while frame:
        count = os.write(4, frame)
        if count <= 0:
            raise OSError('control')
        frame = frame[count:]

try:
    size = struct.unpack('>I', exact(4))[0]
    if not 0 < size <= MAX_FRAME:
        raise ValueError('frame')
    request = json.loads(exact(size).decode('utf-8', errors='strict'), object_pairs_hook=pairs,
                         parse_constant=lambda _: (_ for _ in ()).throw(ValueError('number')))
    if os.read(3, 1):
        raise ValueError('trailing')
    finite(request)
    readiness = len(sys.argv) == 2 and sys.argv[1] == '--readiness'
    if len(sys.argv) != 1 and not readiness:
        raise ValueError('mode')
    allowed = {'protocol','job_id','lease_id','deadline_at','input','context'} if readiness else {'protocol','execution_id','execution_attempt_id','lease_id','attempt','deadline_at','input','context'}
    if type(request) is not dict or set(request) - allowed or request.get('protocol') != PROTOCOL or 'input' not in request or type(request.get('context')) is not dict or (not readiness and (not isinstance(request.get('execution_id'), str) or type(request.get('attempt')) is not int or request['attempt'] < 1)):
        raise ValueError('request')
    if readiness:
        if len(request) != 6 or request['input'] is not None or set(request['context']) != {'project_id','environment','function_id','deployment_id'} or request['context']['environment'] not in ('development','production'):
            raise ValueError('probe')
        for value in [request['job_id'], request['lease_id'], request['context']['project_id'], request['context']['function_id'], request['context']['deployment_id']]:
            if type(value) is not str or uuid.UUID(value).int == 0:
                raise ValueError('identity')
    if len(encoded(request['input'])) > MAX_VALUE:
        raise ValueError('input')
    deadline = datetime.fromisoformat(request['deadline_at'].replace('Z', '+00:00'))
    if deadline.tzinfo is None or deadline <= datetime.now(timezone.utc):
        raise ValueError('deadline')
    manifest = json.loads(Path('/app/manifest.json').read_text(encoding='utf-8'), object_pairs_hook=pairs)
    entry = manifest['entry_point']
    if not isinstance(entry, str) or len(entry) > 200 or '\\' in entry or ':' in entry or not entry.endswith('.py') or any(p in ('', '.', '..') for p in entry.split('/')):
        raise ValueError('entry')
    location = (Path('/app') / entry).resolve(strict=True)
    if not location.is_relative_to('/app'):
        raise ValueError('entry')
    # -I ignores PYTHONPATH; these verified guest directories are platform-owned.
    sys.path[:0] = ['/app/deps', '/app']
    spec = importlib.util.spec_from_file_location('superso_function', location)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    if readiness:
        if not callable(getattr(module, 'handler', None)):
            raise ValueError('handler')
        response = {'protocol': PROTOCOL, 'output': {'ready': True}}
    else:
        context = dict(request['context'], call=call, execution_id=request['execution_id'],
                       execution_attempt_id=request.get('execution_attempt_id'), deadline_at=request['deadline_at'])
        try:
            output = module.handler(request['input'], context)
            if inspect.isawaitable(output):
                output = asyncio.run(output)
            if len(encoded(output)) > MAX_VALUE:
                raise ValueError('output')
            response = {'protocol': PROTOCOL, 'output': output}
        except BaseException:
            response = {'protocol': PROTOCOL, 'error': {'code': 'USER_ERROR', 'message': 'Function failed.'}}
except BaseException:
    response = {'protocol': PROTOCOL, 'error': {'code': 'PROTOCOL_ERROR', 'message': 'Invalid runtime request or artifact.'}}
try:
    emit(response)
except BaseException:
    sys.exit(1)

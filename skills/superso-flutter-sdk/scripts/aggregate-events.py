"""Reconcile domain event inventories into one machine-readable catalog."""

import json
from pathlib import Path

root = Path(__file__).resolve().parents[1] / 'inventories'

def read(name):
    return json.loads((root / f'{name}.json').read_text())

realtime = read('realtime-events')
media = read('media-contracts')
storage = read('storage-events')
notification = read('notification-events')
result = {
    'package': 'superso_flutter_sdk@0.6.0',
    'counting': {
        'transports': 4, 'distinctUpgradePaths': 2,
        'generalServerFrames': len(realtime['serverFrames']),
        'generalClientFrameVariants': len(realtime['clientFrames']),
        'databaseEvents': len(realtime['events']),
        'mediaRoomEvents': len(media['realtime']['events']),
        'mediaSignalingFrameVariants': len(media['signaling']['frames']),
        'mediaSignalingStreams': len(media['signaling']['streams']),
        'storageEvents': len(storage['events']),
    },
    'generalRealtime': realtime,
    'media': media,
    'storage': storage,
    'notificationBoundary': notification,
}
(root / 'websocket-events.json').write_text(json.dumps(result, indent=2) + '\n')
print(result['counting'])

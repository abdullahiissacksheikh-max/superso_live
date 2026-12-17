#!/usr/bin/env python3
"""macOS synthetic private pasteboard qualification; never reads/writes user content.

This tests actual AppKit ownership counters on a unique private pasteboard. It does
not qualify the existing general-clipboard adapter, browser paste or real secrets.
Only sanitized booleans are emitted; no provider/network/global configuration use.
"""
import json
import subprocess
import sys

SCRIPT = r"""
ObjC.import('AppKit');
var p = $.NSPasteboard.pasteboardWithUniqueName;
var result = {};
function counter() { return Number(p.changeCount); }
function write(value) {
  p.clearContents;
  return Boolean(p.setStringForType($(value), $.NSPasteboardTypeString));
}
function clearOwned(generation) {
  if (counter() !== generation) return false;
  p.clearContents;
  return true;
}
try {
  result.privateWrite = write('OPS_SYNTHETIC_PRIVATE_A');
  var owned = counter();
  result.syntheticRoundTrip = ObjC.unwrap(p.stringForType($.NSPasteboardTypeString)) === 'OPS_SYNTHETIC_PRIVATE_A';
  result.clearOwned = clearOwned(owned);
  result.clearChangesGeneration = counter() !== owned;
  write('OPS_SYNTHETIC_PRIVATE_A');
  owned = counter();
  write('OPS_SYNTHETIC_PRIVATE_B');
  result.preserveLaterWrite = clearOwned(owned) === false && ObjC.unwrap(p.stringForType($.NSPasteboardTypeString)) === 'OPS_SYNTHETIC_PRIVATE_B';
  write('OPS_SYNTHETIC_PRIVATE_A');
  owned = counter();
  write('OPS_SYNTHETIC_PRIVATE_A');
  result.preserveSameValueRecopy = clearOwned(owned) === false;
} finally {
  p.clearContents;
  p.releaseGlobally;
}
JSON.stringify(result);
"""


def main():
    if sys.platform != 'darwin':
        print(json.dumps({'status': 'unsupported-platform'}))
        return 2
    try:
        completed = subprocess.run(['/usr/bin/osascript', '-l', 'JavaScript', '-e', SCRIPT],
                                   capture_output=True, text=True, timeout=10, check=True)
        results = json.loads(completed.stdout)
        expected = {'privateWrite', 'syntheticRoundTrip', 'clearOwned', 'clearChangesGeneration',
                    'preserveLaterWrite', 'preserveSameValueRecopy'}
        if set(results) != expected or any(value is not True for value in results.values()):
            print(json.dumps({'status': 'private-pasteboard-check-failed'}))
            return 1
        print(json.dumps({'status': 'passed', 'scope': 'unique-private-NSPasteboard', 'checks': results,
                          'generalClipboardAccessed': False, 'realSecretsUsed': False}))
        return 0
    except (subprocess.SubprocessError, ValueError, OSError):
        print(json.dumps({'status': 'private-pasteboard-qualification-failed'}))
        return 1


if __name__ == '__main__':
    sys.exit(main())

import Flutter
import Foundation

/// Use on the main thread. A nil result requires dropping the input and
/// stopping both codec pipelines. Close before releasing the host transport.
final class EncryptedTracks {
    private let channel: FlutterMethodChannel
    private var pending: [UUID: (Data?) -> Void] = [:]
    private var closed = false

    init?(messenger: FlutterBinaryMessenger, instance: String) {
        guard instance.utf8.count == 32, instance.utf8.allSatisfy({ (48...57).contains($0) || (97...102).contains($0) }) else { return nil }
        channel = FlutterMethodChannel(name: "superso.media.encoded.v1/" + instance, binaryMessenger: messenger)
    }

    func transform(outbound: Bool, kind: String, frame: Data, sink: @escaping (Data?) -> Void) {
        precondition(Thread.isMainThread)
        let expected = frame.count + (outbound ? 32 : -32)
        guard !closed, pending.count < 8, (1...4194304).contains(frame.count),
              (1...4194304).contains(expected), kind == "audio" || kind == "video" else {
            close()
            sink(nil)
            return
        }
        let id = UUID()
        pending[id] = sink
        DispatchQueue.main.asyncAfter(deadline: .now() + 2) { [weak self] in
            if self?.pending[id] != nil { self?.close() }
        }
        channel.invokeMethod(outbound ? "protect" : "unprotect",
                             arguments: ["kind": kind, "data": FlutterStandardTypedData(bytes: frame)]) { [weak self] value in
            guard let self = self, !self.closed else { return }
            guard let output = value as? FlutterStandardTypedData, output.type == FlutterStandardTypedData(bytes: Data()).type,
                  output.data.count == expected else { self.close(); return }
            self.pending.removeValue(forKey: id)?(output.data)
        }
    }

    func close() {
        precondition(Thread.isMainThread)
        guard !closed else { return }
        closed = true
        channel.invokeMethod("cancel", arguments: nil)
        let outstanding = pending
        pending.removeAll()
        outstanding.values.forEach { $0(nil) }
    }
    deinit {
        // ARC may release the last reference on any queue. Never retain
        // self or touch the platform channel from that queue.
        if !closed {
            let endpoint = channel
            let outstanding = pending
            DispatchQueue.main.async {
                endpoint.invokeMethod("cancel", arguments: nil)
                outstanding.values.forEach { $0(nil) }
            }
        }
    }
}

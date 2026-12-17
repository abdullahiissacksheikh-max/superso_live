import AVFoundation

/// Fixed negotiated dimensions, 30 fps, tightly packed I420. One codec per
/// peer. A resolution change requires opening a new codec.
final class VP8Codec {
    fileprivate let handle: OpaquePointer
    fileprivate let size: Int

    init?(width: UInt32, height: UInt32) {
        guard let context = peer_vp8_create(width, height) else { return nil }
        handle = context
        size = Int(width * height * 3 / 2)
    }

    deinit { peer_vp8_destroy(handle) }
}

/// One active membership. The host owns codecs and transport. Use the main
/// queue, supply complete frames, and serialize each track and direction.
/// The callback must stop both codecs and discard outstanding frames.
final class CodecTracks {
    private let binding: EncryptedTracks
    private let stopped: () -> Void
    private var pending = Set<String>()
    private var closed = false

    init(_ binding: EncryptedTracks, stopped: @escaping () -> Void) {
        self.binding = binding
        self.stopped = stopped
    }

    func close() {
        precondition(Thread.isMainThread)
        guard !closed else { return }
        closed = true
        binding.close()
        stopped()
    }

    private func frame(_ kind: String, sending: Bool, _ data: Data, _ sink: @escaping (Data) -> Bool) {
        precondition(Thread.isMainThread)
        let lane = kind + (sending ? ".tx" : ".rx")
        guard !closed, pending.insert(lane).inserted else { close(); return }
        binding.transform(outbound: sending, kind: kind, frame: data) { [weak self] output in
            guard let self = self, !self.closed else { return }
            self.pending.remove(lane)
            guard let bytes = output, sink(bytes) else { self.close(); return }
        }
    }

    func sendVP8(_ pixels: Data, timestamp: UInt32, codec: VP8Codec,
                 send: @escaping (Data, UInt32) -> Bool) {
        precondition(Thread.isMainThread)
        guard !closed, pixels.count == codec.size else { close(); return }
        var count = 0
        let bytes = pixels.withUnsafeBytes {
            peer_vp8_encode(codec.handle, $0.bindMemory(to: UInt8.self).baseAddress,
                            pixels.count, &count)
        }
        guard let bytes = bytes, (1...4194272).contains(count) else { close(); return }
        frame("video", sending: true, Data(bytes: bytes, count: count)) { send($0, timestamp) }
    }

    func receiveVP8(_ packet: Data, timestamp: UInt32, codec: VP8Codec,
                    display: @escaping (Data, UInt32) -> Bool) {
        frame("video", sending: false, packet) { bytes in
            var pixels = Data(count: codec.size)
            let decoded = pixels.withUnsafeMutableBytes { output in
                bytes.withUnsafeBytes { input in
                    peer_vp8_decode(codec.handle, input.bindMemory(to: UInt8.self).baseAddress,
                                    bytes.count, output.bindMemory(to: UInt8.self).baseAddress,
                                    codec.size)
                }
            }
            return decoded == 1 && display(pixels, timestamp)
        }
    }

    /// One raw Opus packet from an AVAudioConverter, without container data.
    func encodedOpus(_ buffer: AVAudioCompressedBuffer, send: @escaping (Data) -> Bool) {
        precondition(Thread.isMainThread)
        guard !closed, buffer.format.streamDescription.pointee.mFormatID == kAudioFormatOpus,
              buffer.format.sampleRate == 48000, buffer.format.channelCount == 1,
              buffer.format.streamDescription.pointee.mFramesPerPacket == 960,
              buffer.packetCount == 1, (1...4194272).contains(buffer.byteLength),
              buffer.byteLength <= buffer.byteCapacity,
              let description = buffer.packetDescriptions?.pointee,
              description.mStartOffset == 0, description.mDataByteSize == buffer.byteLength else {
            close(); return
        }
        frame("audio", sending: true, Data(bytes: buffer.data, count: Int(buffer.byteLength)), send)
    }

    /// Decode a 20ms Opus packet with a dedicated 48 kHz mono converter.
    func receiveOpus(_ packet: Data, decoder: AVAudioConverter, play: @escaping (AVAudioPCMBuffer) -> Bool) {
        frame("audio", sending: false, packet) { bytes in
            let format = decoder.inputFormat
            guard format.streamDescription.pointee.mFormatID == kAudioFormatOpus,
                  format.sampleRate == 48000, format.channelCount == 1,
                  format.streamDescription.pointee.mFramesPerPacket == 960,
                  decoder.outputFormat.sampleRate == 48000, decoder.outputFormat.channelCount == 1,
                  let pcm = AVAudioPCMBuffer(pcmFormat: decoder.outputFormat, frameCapacity: 960)
            else { return false }
            let input = AVAudioCompressedBuffer(format: format, packetCapacity: 1, maximumPacketSize: bytes.count)
            guard let desc = input.packetDescriptions else { return false }
            bytes.copyBytes(to: input.data.assumingMemoryBound(to: UInt8.self), count: bytes.count)
            input.byteLength = UInt32(bytes.count)
            input.packetCount = 1
            desc.pointee = AudioStreamPacketDescription(mStartOffset: 0, mVariableFramesInPacket: 960,
                                                        mDataByteSize: input.byteLength)
            var supplied = false
            var error: NSError?
            let result = decoder.convert(to: pcm, error: &error) { _, status in
                if supplied { status.pointee = .noDataNow; return nil }
                supplied = true
                status.pointee = .haveData
                return input
            }
            // The converter may withhold priming samples on its first packet.
            return (result == .haveData || result == .inputRanDry) &&
                error == nil && supplied && pcm.frameLength > 0 && play(pcm)
        }
    }
}

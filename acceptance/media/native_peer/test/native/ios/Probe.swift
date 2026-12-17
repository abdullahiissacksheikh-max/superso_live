import AVFoundation
import Flutter
import UIKit

@main
final class Probe: UIResponder, UIApplicationDelegate {
    var window: UIWindow?
    private let engine = FlutterEngine(name: "codec", project: FlutterDartProject(precompiledDartBundle: Bundle.main))
    private var tx: CodecTracks!
    private var rx: CodecTracks!
    private var replay = false
    private var revoked = false
    private var network = false
    private var rounds = 0

    private func exchange(_ kind: String, _ packet: Data, _ deliver: @escaping (Data) -> Void) {
        if !network { deliver(packet); return }
        FlutterMethodChannel(name: "superso.codec.exchange", binaryMessenger: engine.binaryMessenger)
            .invokeMethod(kind, arguments: FlutterStandardTypedData(bytes: packet)) { value in
                guard let data = value as? FlutterStandardTypedData else { preconditionFailure() }
                deliver(data.data)
            }
    }
    private var encoder = VP8Codec(width: 64, height: 64)!
    private var decoder = VP8Codec(width: 64, height: 64)!
    private var reply: FlutterResult!

    func application(_ application: UIApplication,
                     didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        precondition(engine.run())
        FlutterMethodChannel(name: "superso.codec.probe", binaryMessenger: engine.binaryMessenger)
            .setMethodCallHandler { [self] call, result in
                if call.method == "done" {
                    precondition(network && rounds == 3)
                    print("PASS mobile network rotation revocation and reconnect")
                    fflush(stdout)
                    result(nil)
                    return
                }
                network = call.method == "network"
                replay = false
                revoked = false
                encoder = VP8Codec(width: 64, height: 64)!
                decoder = VP8Codec(width: 64, height: 64)!
                let names = call.arguments as! [String]
                reply = result
                tx = CodecTracks(EncryptedTracks(messenger: engine.binaryMessenger, instance: names[0])!) {
                    precondition(self.replay || self.revoked)
                }
                rx = CodecTracks(EncryptedTracks(messenger: engine.binaryMessenger, instance: names[1])!) {
                    precondition(self.replay || self.revoked)
                    self.tx.close()
                    self.rounds += 1
                    self.reply(nil)
                    if self.network { return }
                    print("PASS Opus VP8 Flutter authenticated decode and replay refusal")
                    fflush(stdout)
                }
                audio()
            }
        return true
    }

    private func audio() {
        let pcm = AVAudioFormat(standardFormatWithSampleRate: 48000, channels: 1)!
        var descriptor = AudioStreamBasicDescription(mSampleRate: 48000, mFormatID: kAudioFormatOpus,
            mFormatFlags: 0, mBytesPerPacket: 0, mFramesPerPacket: 960, mBytesPerFrame: 0,
            mChannelsPerFrame: 1, mBitsPerChannel: 0, mReserved: 0)
        let opus = AVAudioFormat(streamDescription: &descriptor)!
        let source = AVAudioPCMBuffer(pcmFormat: pcm, frameCapacity: 960)!
        source.frameLength = 960
        for i in 0..<960 { source.floatChannelData![0][i] = sin(Float(i) / 12) * 0.25 }
        let audioEncoder = AVAudioConverter(from: pcm, to: opus)!
        let audioDecoder = AVAudioConverter(from: opus, to: pcm)!
        let output = AVAudioCompressedBuffer(format: opus, packetCapacity: 1, maximumPacketSize: 4096)
        var error: NSError?
        let status = audioEncoder.convert(to: output, error: &error) { _, state in
            state.pointee = .haveData
            return source
        }
        precondition(status == .haveData && error == nil)
        tx.encodedOpus(output) { [self] bytes in
            precondition(bytes.count == output.byteLength + 32)
            exchange("audio", bytes) { [self] returned in
                rx.receiveOpus(returned, decoder: audioDecoder) { decoded in
                    precondition((1...960).contains(decoded.frameLength))
                    print("Opus decoded")
                    fflush(stdout)
                    self.video()
                    return true
                }
            }
            return true
        }
    }

    private func video() {
        let raw = Data(repeating: 96, count: 6144)
        tx.sendVP8(raw, timestamp: 90000, codec: encoder) { [self] bytes, stamp in
            precondition(bytes.count > 32 && stamp == 90000)
            exchange("video", bytes) { [self] returned in
                rx.receiveVP8(returned, timestamp: stamp, codec: decoder) { pixels, timestamp in
                    precondition(pixels.count == raw.count && timestamp == stamp)
                    precondition(pixels.allSatisfy { abs(Int($0) - 96) <= 8 })
                    print("VP8 decoded")
                    if self.network && self.rounds == 1 {
                        FlutterMethodChannel(name: "superso.codec.exchange", binaryMessenger: self.engine.binaryMessenger)
                            .invokeMethod("revoke", arguments: nil) { value in
                                precondition(value as? Bool == true)
                                self.revoked = true
                                self.rx.close()
                            }
                        return true
                    }
                    self.replay = true
                    self.rx.receiveVP8(returned, timestamp: stamp, codec: self.decoder) { _, _ in
                        preconditionFailure("replay")
                    }
                    return true
                }
            }
            return true
        }
    }
}

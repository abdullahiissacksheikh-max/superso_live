package io.superso.media.example;

import android.app.Activity;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaFormat;
import android.os.Bundle;
import android.util.Log;
import io.flutter.embedding.engine.FlutterEngine;
import io.flutter.embedding.engine.dart.DartExecutor;
import io.flutter.plugin.common.MethodChannel;
import java.nio.ByteBuffer;
import java.util.Arrays;
import java.util.List;

/** Synthetic disposable-emulator probe, no camera, microphone or provider. */
public final class ProbeActivity extends Activity {
    private FlutterEngine engine;
    private CodecTracks tx, rx;
    private MediaCodec encoder, decoder;
    private MethodChannel.Result result;
    private boolean replay, finished, network, revoked;
    private MethodChannel exchange;
    private int rounds;

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        engine = new FlutterEngine(this);
        DartExecutor dart = engine.getDartExecutor();
        exchange = new MethodChannel(dart, "superso.codec.exchange");
        new MethodChannel(dart, "superso.codec.probe").setMethodCallHandler((call, reply) -> {
            if ("done".equals(call.method)) {
                check(network && rounds == 3 && finished);
                Log.i("CodecProbe", "PASS mobile network rotation revocation and reconnect");
                reply.success(null);
                finish();
                return;
            }
            network = "network".equals(call.method);
            finished = replay = revoked = false;
            result = reply;
            List<String> ids = call.arguments();
            tx = new CodecTracks(new EncryptedTracks(dart, ids.get(0)), () -> finishProbe(false));
            rx = new CodecTracks(new EncryptedTracks(dart, ids.get(1)), () -> finishProbe(replay));
            runCodec(false);
        });
        dart.executeDartEntrypoint(DartExecutor.DartEntrypoint.createDefault());
    }

    private static void check(boolean ok) {
        if (!ok) throw new AssertionError();
    }

    private void release() {
        if (encoder != null) encoder.release();
        if (decoder != null) decoder.release();
        encoder = decoder = null;
    }

    private void finishProbe(boolean ok) {
        if (finished) return;
        finished = true;
        tx.close();
        rx.close();
        release();
        if (network) {
            check(ok && (replay || revoked));
            rounds++;
            result.success(null);
            return;
        }
        result.success(null);
        Log.i("CodecProbe", ok ? "PASS Opus VP8 Flutter authenticated decode and replay refusal" : "FAIL");
        finish();
    }

    private static int output(MediaCodec codec, MediaCodec.BufferInfo info) {
        for (int i = 0; i < 10; i++) {
            int index = codec.dequeueOutputBuffer(info, 100000);
            if (index < 0) continue;
            if ((info.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) == 0 && info.size > 0) return index;
            codec.releaseOutputBuffer(index, false);
        }
        throw new AssertionError("codec timeout");
    }

    private void runCodec(boolean video) {
        String mime = video ? MediaFormat.MIMETYPE_VIDEO_VP8 : MediaFormat.MIMETYPE_AUDIO_OPUS;
        MediaFormat format = video ? MediaFormat.createVideoFormat(mime, 64, 64)
                                   : MediaFormat.createAudioFormat(mime, 48000, 1);
        format.setInteger(MediaFormat.KEY_BIT_RATE, video ? 256000 : 64000);
        if (video) {
            format.setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatYUV420Flexible);
            format.setInteger(MediaFormat.KEY_FRAME_RATE, 30);
            format.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 1);
        }
        try {
            encoder = MediaCodec.createEncoderByType(mime);
            decoder = MediaCodec.createDecoderByType(mime);
        } catch (java.io.IOException e) { throw new AssertionError(e); }
        encoder.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
        encoder.start();
        byte[] sample = new byte[video ? 6144 : 1920];
        Arrays.fill(sample, (byte) 96);
        for (int i = 0; i < 3; i++) {
            int input = encoder.dequeueInputBuffer(500000);
            check(input >= 0);
            encoder.getInputBuffer(input).put(sample);
            encoder.queueInputBuffer(input, 0, sample.length, 100000 + i * (video ? 33333 : 20000), 0);
        }
        MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
        int index = output(encoder, info);
        byte[] original = new byte[info.size];
        encoder.getOutputBuffer(index).duplicate().get(original);
        decoder.configure(encoder.getOutputFormat(), null, null, 0);
        decoder.start();
        int input = decoder.dequeueInputBuffer(500000);
        check(input >= 0);
        tx.encoded(encoder, index, info, (packet, pts) -> {
            check(pts == info.presentationTimeUs && packet.length == original.length + 32);
            java.util.function.Consumer<byte[]> deliver = returned -> {
                rx.receive(decoder, input, returned, pts, () -> {
                    MediaCodec.BufferInfo decoded = new MediaCodec.BufferInfo();
                    int ready = output(decoder, decoded);
                    check(decoded.size > 0);
                    decoder.releaseOutputBuffer(ready, false);
                    Log.i("CodecProbe", video ? "VP8 decoded" : "Opus decoded");
                    if (!video) {
                        release();
                        runCodec(true);
                    } else if (network && rounds == 1) {
                        exchange.invokeMethod("revoke", null, new MethodChannel.Result() {
                            public void success(Object value) {
                                check(Boolean.TRUE.equals(value));
                                revoked = true;
                                finishProbe(true);
                            }
                            public void error(String c, String m, Object d) { finishProbe(false); }
                            public void notImplemented() { finishProbe(false); }
                        });
                    } else {
                        int duplicate = decoder.dequeueInputBuffer(500000);
                        check(duplicate >= 0);
                        replay = true;
                        rx.receive(decoder, duplicate, returned, pts, () -> { throw new AssertionError("replay"); });
                    }
                });
            };
            if (network) {
                exchange.invokeMethod(video ? "video" : "audio", packet, new MethodChannel.Result() {
                    public void success(Object value) { deliver.accept((byte[]) value); }
                    public void error(String code, String message, Object details) { finishProbe(false); }
                    public void notImplemented() { finishProbe(false); }
                });
            } else deliver.accept(packet);
            return true;
        });
    }

    @Override protected void onDestroy() {
        if (tx != null) tx.close();
        if (engine != null) engine.destroy();
        super.onDestroy();
    }
}

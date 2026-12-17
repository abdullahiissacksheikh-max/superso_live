package io.superso.media.example;

import android.media.MediaCodec;
import android.media.MediaFormat;
import android.os.Looper;
import java.nio.ByteBuffer;
import java.util.HashSet;
import java.util.Set;

/**
 * One active membership. Use main-thread MediaCodec callbacks or synchronous
 * buffer indices. The host owns the codecs and must stop both on termination.
 * Supply only complete VP8 or raw Opus frames, not codec configuration or EOS.
 */
public final class CodecTracks implements AutoCloseable {
    public interface Sink {
        boolean send(byte[] protectedFrame, long presentationTimeUs);
    }

    private final EncryptedTracks binding;
    private final Runnable stopped;
    private final Set<String> pending = new HashSet<>();
    private boolean closed;

    public CodecTracks(EncryptedTracks binding, Runnable stopped) {
        this.binding = binding;
        this.stopped = stopped;
    }

    private void requireMain() {
        if (Looper.myLooper() != Looper.getMainLooper()) throw new IllegalStateException();
    }

    private String begin(MediaFormat format, boolean outbound) {
        String mime = format.getString(MediaFormat.KEY_MIME);
        String kind;
        if (MediaFormat.MIMETYPE_AUDIO_OPUS.equals(mime)) kind = "audio";
        else if (MediaFormat.MIMETYPE_VIDEO_VP8.equals(mime)) kind = "video";
        else throw new IllegalArgumentException();
        if (closed || !pending.add(kind + outbound)) throw new IllegalStateException();
        return kind;
    }

    /** Takes ownership of this output index. Never forward its original bytes. */
    public void encoded(MediaCodec encoder, int index, MediaCodec.BufferInfo info, Sink transport) {
        requireMain();
        try {
            final String kind;
            final byte[] clear;
            final long timestamp;
            try {
                kind = begin(encoder.getOutputFormat(index), true);
                ByteBuffer bytes = encoder.getOutputBuffer(index);
                if ((info.flags & ~MediaCodec.BUFFER_FLAG_KEY_FRAME) != 0 ||
                    info.size < 1 || info.size > 4194272 || bytes == null ||
                    bytes.remaining() != info.size || bytes.position() != info.offset) {
                    throw new IllegalArgumentException();
                }
                clear = new byte[info.size];
                bytes.get(clear);
                timestamp = info.presentationTimeUs;
            } finally {
                encoder.releaseOutputBuffer(index, false);
            }
            binding.transform(true, kind, clear, protectedBytes -> {
                pending.remove(kind + true);
                if (closed) return;
                try {
                    if (protectedBytes == null || !transport.send(protectedBytes, timestamp)) close();
                } catch (RuntimeException failure) { close(); }
            });
        } catch (RuntimeException failure) { close(); }
    }

    /** Takes ownership of a reserved decoder input index. On failure the host
     * must stop the codec to reclaim it. No clear packet fallback is allowed. */
    public void receive(MediaCodec decoder, int index, byte[] packet, long timestampUs, Runnable queued) {
        requireMain();
        try {
            final String kind = begin(decoder.getInputFormat(), false);
            binding.transform(false, kind, packet, clear -> {
                pending.remove(kind + false);
                if (closed) return;
                try {
                    if (clear == null) { close(); return; }
                    ByteBuffer bytes = decoder.getInputBuffer(index);
                    if (bytes == null || bytes.remaining() < clear.length) { close(); return; }
                    bytes.put(clear);
                    decoder.queueInputBuffer(index, 0, clear.length, timestampUs, 0);
                    queued.run();
                } catch (RuntimeException failure) { close(); }
            });
        } catch (RuntimeException failure) { close(); }
    }

    @Override public void close() {
        requireMain();
        if (closed) return;
        closed = true;
        binding.close();
        stopped.run();
    }
}

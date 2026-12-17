package io.superso.media.example;

import android.os.Handler;
import android.os.Looper;
import io.flutter.plugin.common.BinaryMessenger;
import io.flutter.plugin.common.MethodChannel;
import java.util.HashMap;
import java.util.Map;
import java.util.function.Consumer;

/** One instance per Dart binding. Call on the main thread. A null result
 * requires the host to discard its input and stop both codec pipelines. */
public final class EncryptedTracks implements AutoCloseable {
    private final MethodChannel channel;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private final Map<Long, Consumer<byte[]>> pending = new HashMap<>();
    private long next;
    private boolean closed;
    public EncryptedTracks(BinaryMessenger messenger, String instance) {
        if (!instance.matches("[a-f0-9]{32}")) throw new IllegalArgumentException();
        channel = new MethodChannel(messenger, "superso.media.encoded.v1/" + instance);
    }
    public void transform(boolean outbound, String kind, byte[] frame, Consumer<byte[]> sink) {
        if (Looper.myLooper() != Looper.getMainLooper()) throw new IllegalStateException();
        final int expected = frame.length + (outbound ? 32 : -32);
        if (closed || pending.size() >= 8 || frame.length < 1 || frame.length > 4194304 ||
            expected < 1 || expected > 4194304 || !("audio".equals(kind) || "video".equals(kind))) {
            close(); sink.accept(null); return;
        }
        final long id = ++next;
        pending.put(id, sink);
        Map<String,Object> args = new HashMap<>();
        args.put("kind",kind); args.put("data",frame);
        Runnable expiry = () -> { if (pending.containsKey(id)) close(); };
        if (!handler.postDelayed(expiry, 2000)) { close(); return; }
        try {
            channel.invokeMethod(outbound ? "protect" : "unprotect", args, new MethodChannel.Result() {
                public void success(Object value) {
                    handler.removeCallbacks(expiry);
                    if (closed) return;
                    if (!(value instanceof byte[]) || ((byte[]) value).length != expected) { close(); return; }
                    Consumer<byte[]> callback = pending.remove(id);
                    if (callback != null) callback.accept((byte[]) value);
                }
                public void error(String code, String message, Object details) { close(); }
                public void notImplemented() { close(); }
            });
        } catch (RuntimeException ignored) { close(); }
    }
    @Override public void close() {
        if (Looper.myLooper() != Looper.getMainLooper()) throw new IllegalStateException();
        if (closed) return;
        closed = true;
        handler.removeCallbacksAndMessages(null);
        try { channel.invokeMethod("cancel",null); } catch (RuntimeException ignored) {}
        Map<Long,Consumer<byte[]>> outstanding = new HashMap<>(pending);
        pending.clear();
        for (Consumer<byte[]> sink : outstanding.values()) {
            try { sink.accept(null); } catch (RuntimeException ignored) { /* drain remaining callbacks */ }
        }
    }
}

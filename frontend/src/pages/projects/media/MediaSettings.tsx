import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { mediaService, type MediaSettings, type UpdateSettingsRequest, type MediaCapabilities } from '../../../services/media.service';
import { errorText } from './shared';

// TURN username and credential are write-only. An unrelated edit must
// never synthesize replacements from an intentionally redacted response.
function editableSettings(s: MediaSettings): UpdateSettingsRequest {
  return {
    enabled: s.enabled,
    max_sessions: s.max_sessions,
    max_publishers_per_session: s.max_publishers_per_session,
    max_participants_per_session: s.max_participants_per_session,
    max_session_duration_sec: s.max_session_duration_sec,
    connection_timeout_sec: s.connection_timeout_sec,
    voice_rooms_enabled: s.voice_rooms_enabled,
    webrtc_enabled: s.webrtc_enabled,
    turn_enabled: s.turn_enabled,
    turn_url: s.turn_url ?? '',
    max_video_bitrate_kbps: s.max_video_bitrate_kbps,
    max_audio_bitrate_kbps: s.max_audio_bitrate_kbps,
    default_resolution: s.default_resolution,
    default_fps: s.default_fps,
    stun_urls: s.stun_urls ?? [],
    noise_suppression: s.noise_suppression,
    echo_cancellation: s.echo_cancellation,
    waiting_room_default: s.waiting_room_default,
    screen_share_default: s.screen_share_default,
    moderation_enabled: s.moderation_enabled,
    analytics_enabled: s.analytics_enabled,
    audit_enabled: s.audit_enabled,
  };
}

export default function MediaSettingsPage() {
  const { id } = useParams<{ id: string }>();
  return <ProjectMediaSettings key={id} />;
}

function ProjectMediaSettings() {
  const { id } = useParams<{ id: string }>();
  const [settings, setSettings] = useState<MediaSettings | null>(null);
  const [capabilities, setCapabilities] = useState<MediaCapabilities | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const [form, setForm] = useState<UpdateSettingsRequest>({});

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    // Load settings and capabilities in parallel.
    Promise.all([
      mediaService.getSettings(id),
      mediaService.getCapabilities(id).catch(() => null),
    ])
      .then(([s, caps]) => {
        setCapabilities(caps);
        setSettings(s);
        setForm(editableSettings(s));
      })
      .catch((e) => setError(errorText(e, 'Failed to load settings')))
      .finally(() => setLoading(false));
  }, [id]);

  const handleSave = async () => {
    if (!id) return;
    setSaving(true); setSaveError(null); setSaved(false);
    try {
      const updated = await mediaService.updateSettings(id, form);
      setSettings(updated);
      setForm(editableSettings(updated));
      setSaved(true);
      setTimeout(() => setSaved(false), 2500);
    } catch (e) {
      setSaveError(errorText(e, 'Failed to update settings'));
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <PageLoading />;
  if (error || !settings) return <PageError message={error ?? 'Settings not found'} />;

  return (
    <fieldset aria-label="Media settings" disabled={saving} style={{ border: 0, margin: 0, minWidth: 0, padding: 32, maxWidth: 720 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 28 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Media Settings
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Configure limits, transport, and SDK defaults.
          </p>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          {saved && <span style={{ fontSize: 'var(--text-xs)', color: '#16a34a' }}>Saved!</span>}
          {saveError && <span style={{ fontSize: 'var(--text-xs)', color: 'var(--error)' }}>{saveError}</span>}
          <button onClick={handleSave} disabled={saving} style={primaryBtnStyle}>
            {saving ? 'Saving…' : 'Save Changes'}
          </button>
        </div>
      </div>

      {/* Engine Toggle */}
      <Section title="Engine">
        <ToggleRow
          label="Enable Media Engine"
          description="Allow live sessions and WebRTC media transport for this project."
          checked={form.enabled ?? false}
          onChange={(v) => setForm({ ...form, enabled: v })}
        />
        <ToggleRow
          label="Voice Rooms"
          description="Allow audio-only sessions (voice rooms) in addition to video sessions."
          checked={form.voice_rooms_enabled ?? true}
          onChange={(v) => setForm({ ...form, voice_rooms_enabled: v })}
        />
        <ToggleRow
          label="Audit Logging"
          description="Record all media events to the immutable audit log."
          checked={form.audit_enabled ?? true}
          onChange={(v) => setForm({ ...form, audit_enabled: v })}
        />
      </Section>

      {/* Session limits */}
      <Section title="Session Limits">
        <NumberRow
          label="Max Concurrent Sessions"
          hint="0 = unlimited"
          value={form.max_sessions ?? 0}
          onChange={(v) => setForm({ ...form, max_sessions: v })}
          min={0} max={10000}
        />
        <NumberRow
          label="Max Publishers per Session"
          value={form.max_publishers_per_session ?? 10}
          onChange={(v) => setForm({ ...form, max_publishers_per_session: v })}
          min={1} max={100}
        />
        <NumberRow
          label="Max Participants per Session"
          value={form.max_participants_per_session ?? 1000}
          onChange={(v) => setForm({ ...form, max_participants_per_session: v })}
          min={1} max={100000}
        />
        <NumberRow
          label="Max Session Duration (seconds)"
          hint="0 = unlimited"
          value={form.max_session_duration_sec ?? 0}
          onChange={(v) => setForm({ ...form, max_session_duration_sec: v })}
          min={0} max={86400}
        />
        <NumberRow
          label="Connection Timeout (seconds)"
          value={form.connection_timeout_sec ?? 30}
          onChange={(v) => setForm({ ...form, connection_timeout_sec: v })}
          min={15} max={600}
        />
      </Section>

      {/* ICE / TURN */}
      <Section title="ICE / TURN">
        <ToggleRow
          label="WebRTC (SFU)"
          description="Enable WebRTC Selective Forwarding Unit for all sessions."
          checked={form.webrtc_enabled ?? true}
          onChange={(v) => setForm({ ...form, webrtc_enabled: v })}
        />
        <ToggleRow
          label="TURN Relay"
          description="Use a TURN server for clients behind strict NATs or firewalls."
          checked={form.turn_enabled ?? false}
          onChange={(v) => setForm({ ...form, turn_enabled: v })}
        />
        <TextRow label="TURN URL" value={form.turn_url ?? ''} placeholder="turn:your-turn-server.com:3478" onChange={(v) => setForm({ ...form, turn_url: v })} />
        <TextRow label="TURN Username" value={form.turn_username ?? ''} placeholder="Leave empty to keep current username" onChange={(v) => setForm({ ...form, turn_username: v || undefined })} />
        <TextRow label="TURN Credential" value={form.turn_credential ?? ''} placeholder="•••••••• (leave empty to keep current)" onChange={(v) => setForm({ ...form, turn_credential: v || undefined })} isPassword />
        <TextRow label="STUN URLs (comma-separated)" value={(form.stun_urls ?? []).join(', ')} placeholder="stun:stun.l.google.com:19302" onChange={(v) => setForm({ ...form, stun_urls: v.split(',').map((x) => x.trim()).filter(Boolean) })} />
      </Section>

      {/* Media Quality */}
      <Section title="Media Quality">
        <ToggleRow
          label="Noise Suppression"
          description="Client capture hint, delivered in the signaling ready frame (the SFU does not process audio)."
          checked={form.noise_suppression ?? true}
          onChange={(v) => setForm({ ...form, noise_suppression: v })}
        />
        <ToggleRow
          label="Echo Cancellation"
          description="Client capture hint, delivered in the signaling ready frame (the SFU does not process audio)."
          checked={form.echo_cancellation ?? true}
          onChange={(v) => setForm({ ...form, echo_cancellation: v })}
        />
        <NumberRow label="Max Video Bitrate (kbps)" value={form.max_video_bitrate_kbps ?? 2500} onChange={(v) => setForm({ ...form, max_video_bitrate_kbps: v })} min={100} max={20000} />
        <NumberRow label="Max Audio Bitrate (kbps)" value={form.max_audio_bitrate_kbps ?? 128} onChange={(v) => setForm({ ...form, max_audio_bitrate_kbps: v })} min={8} max={512} />
        <SelectRow label="Default Resolution" value={form.default_resolution ?? '720p'} options={RESOLUTIONS} onChange={(v) => setForm({ ...form, default_resolution: v })} />
        <NumberRow label="Default FPS" value={form.default_fps ?? 30} onChange={(v) => setForm({ ...form, default_fps: v })} min={1} max={60} />
      </Section>

      {/* Session Defaults */}
      <Section title="Session Defaults">
        <ToggleRow
          label="Waiting Room"
          description="New sessions start with a waiting room by default."
          checked={form.waiting_room_default ?? false}
          onChange={(v) => setForm({ ...form, waiting_room_default: v })}
        />
        <ToggleRow
          label="Screen Share"
          description="Enable screen sharing by default for new sessions."
          checked={form.screen_share_default ?? true}
          onChange={(v) => setForm({ ...form, screen_share_default: v })}
        />
      </Section>

      {/* Governance */}
      <Section title="Governance">
        <ToggleRow
          label="Moderation"
          description="Enable participant moderation controls (kick, ban)."
          checked={form.moderation_enabled ?? true}
          onChange={(v) => setForm({ ...form, moderation_enabled: v })}
        />
        <ToggleRow
          label="Analytics"
          description="Collect detailed media analytics (bitrate, packet loss, RTT)."
          checked={form.analytics_enabled ?? true}
          onChange={(v) => setForm({ ...form, analytics_enabled: v })}
        />
      </Section>

      {/* Session type presets (F04 policy editor) */}
      <Section title="Session Type Presets">
        <div style={{ padding: '14px 16px', backgroundColor: 'var(--bg-secondary)' }}>
          <p style={{ margin: '0 0 10px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            Apply recommended defaults for a session type. You can still adjust individual settings below.
          </p>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            {SESSION_TYPE_PRESETS.map((preset) => (
              <button
                key={preset.name}
                onClick={() => setForm({ ...form, ...preset.overrides })}
                style={presetBtnStyle}
              >
                {preset.name}
              </button>
            ))}
          </div>
        </div>
      </Section>

      {/* Capabilities (F04) */}
      {capabilities && (
        <Section title="Project Capabilities">
          <div style={{ padding: '14px 16px', backgroundColor: 'var(--bg-secondary)' }}>
            <div style={{ display: 'flex', gap: 24, flexWrap: 'wrap', marginBottom: 12 }}>
              <CapEntry label="SFU mode" value={capabilities.sfu_mode} />
              <CapEntry label="Codecs" value={[...(capabilities.audio_codecs ?? []), ...(capabilities.video_codecs ?? [])].join(', ')} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))', gap: 6 }}>
              {Object.entries(capabilities.features).map(([k, v]) => (
                <span key={k} style={{ fontSize: 'var(--text-xs)', color: v ? '#16a34a' : 'var(--text-tertiary)', display: 'flex', alignItems: 'center', gap: 4 }}>
                  <span style={{ width: 8, height: 8, borderRadius: '50%', background: v ? '#16a34a' : 'var(--border-default)', flexShrink: 0 }} />
                  {k.replace(/_/g, ' ')}
                </span>
              ))}
            </div>
          </div>
        </Section>
      )}
    </fieldset>
  );
}

// ── Section ───────────────────────────────────────────────────────────────────

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 28 }}>
      <p style={{ margin: '0 0 14px', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
        {title}
      </p>
      <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
        {children}
      </div>
    </div>
  );
}

function ToggleRow({ label, description, checked, onChange }: { label: string; description: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ padding: '14px 16px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 16, backgroundColor: 'var(--bg-secondary)' }}>
      <div>
        <p style={{ margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{label}</p>
        <p style={{ margin: '2px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{description}</p>
      </div>
      <button
        onClick={() => onChange(!checked)}
        style={{
          width: 40, height: 22, borderRadius: 11, border: 'none', cursor: 'pointer', flexShrink: 0,
          backgroundColor: checked ? 'var(--accent)' : 'var(--border-default)',
          position: 'relative', transition: 'background-color var(--transition-fast)',
        }}
      >
        <span style={{
          position: 'absolute', top: 2, left: checked ? 20 : 2,
          width: 18, height: 18, borderRadius: '50%', backgroundColor: '#fff',
          transition: 'left var(--transition-fast)',
        }} />
      </button>
    </div>
  );
}

function NumberRow({ label, hint, value, onChange, min, max }: { label: string; hint?: string; value: number; onChange: (v: number) => void; min: number; max: number }) {
  return (
    <div style={{ padding: '12px 16px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 16, backgroundColor: 'var(--bg-secondary)' }}>
      <div>
        <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</p>
        {hint && <p style={{ margin: '2px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{hint}</p>}
      </div>
      <input
        type="number"
        value={value}
        min={min}
        max={max}
        onChange={(e) => onChange(Number(e.target.value))}
        style={{ width: 100, height: 32, padding: '0 8px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)', textAlign: 'right' }}
      />
    </div>
  );
}

/** Allowed values of `default_resolution` (service/settings.go validation). */
const RESOLUTIONS = ['180p', '360p', '480p', '540p', '720p', '1080p', '1440p', '2160p'];

/** Session type presets — quick-apply sane defaults for each experience. */
const SESSION_TYPE_PRESETS = [
  {
    name: 'Meeting',
    overrides: {
      waiting_room_default: false, screen_share_default: true,
      moderation_enabled: false, default_resolution: '720p', default_fps: 30,
      max_publishers_per_session: 20,
    },
  },
  {
    name: 'Webinar',
    overrides: {
      waiting_room_default: true, screen_share_default: false,
      moderation_enabled: true, default_resolution: '1080p', default_fps: 30,
      max_publishers_per_session: 5,
    },
  },
  {
    name: 'Classroom',
    overrides: {
      waiting_room_default: true, screen_share_default: false,
      moderation_enabled: true, default_resolution: '720p', default_fps: 24,
      max_publishers_per_session: 10,
    },
  },
  {
    name: 'Audio Only',
    overrides: {
      webrtc_enabled: false, voice_rooms_enabled: true,
      waiting_room_default: false, screen_share_default: false,
      max_video_bitrate_kbps: 0, default_fps: 0,
    },
  },
];

function SelectRow({ label, value, options, onChange }: { label: string; value: string; options: string[]; onChange: (v: string) => void }) {
  return (
    <div style={{ padding: '12px 16px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 16, backgroundColor: 'var(--bg-secondary)' }}>
      <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', flexShrink: 0 }}>{label}</p>
      <select
        value={options.includes(value) ? value : ''}
        onChange={(e) => onChange(e.target.value)}
        style={{ width: 260, height: 32, padding: '0 8px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
      >
        {!options.includes(value) && <option value="" disabled>{value || 'Select…'}</option>}
        {options.map((o) => <option key={o} value={o}>{o}</option>)}
      </select>
    </div>
  );
}

function TextRow({ label, value, placeholder, onChange, isPassword }: { label: string; value: string; placeholder: string; onChange: (v: string) => void; isPassword?: boolean }) {
  return (
    <div style={{ padding: '12px 16px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 16, backgroundColor: 'var(--bg-secondary)' }}>
      <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', flexShrink: 0 }}>{label}</p>
      <input
        type={isPassword ? 'password' : 'text'}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChange(e.target.value)}
        style={{ width: 260, height: 32, padding: '0 8px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-primary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
      />
    </div>
  );
}

function PageLoading() {
  return (
    <div style={{ padding: 32, display: 'flex', alignItems: 'center', gap: 10 }}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2" style={{ animation: 'spin 0.7s linear infinite' }}>
        <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading settings…</span>
    </div>
  );
}

function PageError({ message }: { message: string }) {
  return <div style={{ padding: 32 }}><p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{message}</p></div>;
}

function CapEntry({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{label}</p>
      <p style={{ margin: '2px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>{value || '—'}</p>
    </div>
  );
}

const presetBtnStyle: React.CSSProperties = {
  height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-primary)', color: 'var(--text-secondary)',
  fontSize: 'var(--text-sm)', cursor: 'pointer',
};

const primaryBtnStyle: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
  border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};

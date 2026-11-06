-- ════════════════════════════════════════════════════════════════════════════
-- 014 — Media platform integrity (v0.4.0)
--
-- Part of the Media Engine production completion (see
-- docs/internal/MEDIA_CANONICAL_CONTRACT.md §13). Additive to 001–013, which
-- are never rewritten. Every statement is idempotent (IF [NOT] EXISTS guards,
-- DO blocks that check pg_constraint) so a partially-applied run can be
-- retried safely.
--
--   1. drop schema that no code reads or writes (orphans found by the
--      forensic audit, docs/MEDIA_ENGINE_CURRENT_STATE.md §4/§19)
--   2. normalise legacy enum values, then add CHECK constraints
--   3. make project_id on every session-owned row derivable only from its
--      session (backfill, then composite foreign keys)
--   4. make a participant belong to exactly one session for every child row
--      (composite foreign keys)
--   5. one participant row per (session, authenticated user)
--   6. real indexes for the admission / queue / tracks paths
-- ════════════════════════════════════════════════════════════════════════════

-- ── 1. Orphaned schema ──────────────────────────────────────────────────────

-- Invitations / share links: created by 006, never referenced by any Go code.
DROP TABLE IF EXISTS session_invitations CASCADE;
DROP TABLE IF EXISTS session_links CASCADE;

-- Session flags of removed or never-implemented features.
ALTER TABLE live_sessions
    DROP COLUMN IF EXISTS chat_enabled,
    DROP COLUMN IF EXISTS whiteboard_enabled,
    DROP COLUMN IF EXISTS reactions_enabled,
    DROP COLUMN IF EXISTS polls_enabled,
    DROP COLUMN IF EXISTS classroom_mode,
    DROP COLUMN IF EXISTS stage_locked,
    DROP COLUMN IF EXISTS speaker_timer_seconds,
    DROP COLUMN IF EXISTS spatial_audio_enabled;

-- Participant columns of the removed classroom hand-raise feature. The speaker
-- queue owns its own ordering in speaker_queue_entries.
ALTER TABLE live_participants
    DROP COLUMN IF EXISTS hand_raise_priority,
    DROP COLUMN IF EXISTS hand_raise_emoji,
    DROP COLUMN IF EXISTS hand_raise_question_type,
    DROP COLUMN IF EXISTS speaker_queue_position,
    DROP COLUMN IF EXISTS speaker_timer_started_at;

-- Settings that were stored but never enforced by the SFU (single-layer
-- forwarding; see contract §6).
ALTER TABLE media_settings
    DROP COLUMN IF EXISTS simulcast_enabled,
    DROP COLUMN IF EXISTS adaptive_bitrate_enabled;

-- ── 2. Normalise enum-like columns, then constrain them ────────────────────

-- Legacy (migration 007) participant_state spellings → canonical (008).
UPDATE live_participants SET participant_state = 'requested' WHERE participant_state = 'requested_stage';
UPDATE live_participants SET participant_state = 'invited'   WHERE participant_state = 'invited_to_stage';
UPDATE live_participants SET participant_state = 'presenter' WHERE participant_state = 'screen_presenter';
UPDATE live_participants SET participant_state = 'viewer'
 WHERE participant_state NOT IN ('viewer','waiting','requested','invited','accepted','stage',
                                 'publisher','presenter','muted','removed','kicked');

-- No signaling connection survives a restart (SFU state is in memory), so a
-- row still marked `joined` at migration time is stale.
UPDATE live_participants SET status = 'left', left_at = COALESCE(left_at, NOW()) WHERE status = 'joined';
UPDATE live_participants SET status = 'left'
 WHERE status NOT IN ('waiting','ready','joined','left','kicked','banned');

UPDATE live_participants SET classroom_role = 'viewer'
 WHERE classroom_role NOT IN ('viewer','audience','speaker','presenter','moderator','co_host',
                              'assistant_teacher','teacher','owner','guest','external_guest');
UPDATE live_participants SET voice_role = NULL
 WHERE voice_role IS NOT NULL AND voice_role NOT IN ('host','moderator','speaker','listener');

UPDATE live_sessions SET session_mode = 'conference'
 WHERE session_mode NOT IN ('conference','classroom','webinar','voice');

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_participants_status_check') THEN
        ALTER TABLE live_participants ADD CONSTRAINT live_participants_status_check
            CHECK (status IN ('waiting','ready','joined','left','kicked','banned'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_participants_state_check') THEN
        ALTER TABLE live_participants ADD CONSTRAINT live_participants_state_check
            CHECK (participant_state IN ('viewer','waiting','requested','invited','accepted','stage',
                                         'publisher','presenter','muted','removed','kicked'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_participants_classroom_role_check') THEN
        ALTER TABLE live_participants ADD CONSTRAINT live_participants_classroom_role_check
            CHECK (classroom_role IN ('viewer','audience','speaker','presenter','moderator','co_host',
                                      'assistant_teacher','teacher','owner','guest','external_guest'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_participants_voice_role_check') THEN
        ALTER TABLE live_participants ADD CONSTRAINT live_participants_voice_role_check
            CHECK (voice_role IS NULL OR voice_role IN ('host','moderator','speaker','listener'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_sessions_status_check') THEN
        ALTER TABLE live_sessions ADD CONSTRAINT live_sessions_status_check
            CHECK (status IN ('scheduled','waiting','live','ended','cancelled','archived'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_sessions_mode_check') THEN
        ALTER TABLE live_sessions ADD CONSTRAINT live_sessions_mode_check
            CHECK (session_mode IN ('conference','classroom','webinar','voice'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'waiting_room_queue_status_check') THEN
        UPDATE waiting_room_queue SET status = 'expired'
         WHERE status NOT IN ('waiting','admitted','rejected','expired','banned');
        ALTER TABLE waiting_room_queue ADD CONSTRAINT waiting_room_queue_status_check
            CHECK (status IN ('waiting','admitted','rejected','expired','banned'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'breakout_rooms_status_check') THEN
        UPDATE breakout_rooms SET status = 'closed' WHERE status NOT IN ('open','closed');
        ALTER TABLE breakout_rooms ADD CONSTRAINT breakout_rooms_status_check
            CHECK (status IN ('open','closed'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'speaker_queue_entries_status_check') THEN
        UPDATE speaker_queue_entries SET status = 'removed'
         WHERE status NOT IN ('waiting','speaking','done','removed');
        ALTER TABLE speaker_queue_entries ADD CONSTRAINT speaker_queue_entries_status_check
            CHECK (status IN ('waiting','speaking','done','removed'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'permission_requests_status_check') THEN
        UPDATE permission_requests SET status = 'expired'
         WHERE status NOT IN ('pending','approved','denied','cancelled','expired');
        ALTER TABLE permission_requests ADD CONSTRAINT permission_requests_status_check
            CHECK (status IN ('pending','approved','denied','cancelled','expired'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'permission_requests_type_check') THEN
        DELETE FROM permission_requests
         WHERE request_type NOT IN ('camera','microphone','screen','stage','speaking');
        ALTER TABLE permission_requests ADD CONSTRAINT permission_requests_type_check
            CHECK (request_type IN ('camera','microphone','screen','stage','speaking'));
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'live_tracks_kind_check') THEN
        UPDATE live_tracks SET source = 'unknown'
         WHERE source NOT IN ('camera','microphone','screen','unknown');
        ALTER TABLE live_tracks ADD CONSTRAINT live_tracks_kind_check
            CHECK (kind IN ('audio','video') AND source IN ('camera','microphone','screen','unknown'));
    END IF;
END $$;

-- ── 3. project_id always equals the owning session's project ────────────────

UPDATE live_participants t      SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE live_tracks t            SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE live_session_events t    SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE permission_requests t    SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE breakout_rooms t         SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE breakout_room_participants t SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE waiting_room_queue t     SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE attendance_records t     SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;
UPDATE speaker_queue_entries t  SET project_id = s.project_id FROM live_sessions s WHERE t.session_id = s.id AND t.project_id <> s.project_id;

-- ── 4. A child row's participant must belong to the row's session ───────────
-- Rows violating this could only have been produced by the pre-v0.4.0
-- cross-session enqueue/join gaps; they are corrupt and removed.

DELETE FROM live_tracks t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
DELETE FROM permission_requests t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
DELETE FROM breakout_room_participants t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
DELETE FROM breakout_room_participants t USING breakout_rooms r WHERE t.breakout_room_id = r.id AND r.session_id <> t.session_id;
DELETE FROM waiting_room_queue t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
DELETE FROM attendance_records t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
DELETE FROM speaker_queue_entries t USING live_participants p WHERE t.participant_id = p.id AND p.session_id <> t.session_id;
UPDATE live_sessions s SET host_participant_id = NULL
  FROM live_participants p WHERE s.host_participant_id = p.id AND p.session_id <> s.id;

-- Referenced keys for the composite foreign keys.
CREATE UNIQUE INDEX IF NOT EXISTS uq_live_sessions_id_project       ON live_sessions (id, project_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_live_participants_id_session   ON live_participants (id, session_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_breakout_rooms_id_session      ON breakout_rooms (id, session_id);

DO $$
DECLARE
    fk RECORD;
BEGIN
    FOR fk IN SELECT * FROM (VALUES
        ('live_participants',          'fk_lp_session_project',   'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('live_tracks',                'fk_lt_session_project',   'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('live_tracks',                'fk_lt_participant',       'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE'),
        ('live_session_events',        'fk_lse_session_project',  'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('permission_requests',        'fk_pr_session_project',   'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('permission_requests',        'fk_pr_participant',       'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE'),
        ('breakout_rooms',             'fk_br_session_project',   'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('breakout_room_participants', 'fk_brp_session_project',  'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('breakout_room_participants', 'fk_brp_participant',      'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE'),
        ('breakout_room_participants', 'fk_brp_room',             'FOREIGN KEY (breakout_room_id, session_id) REFERENCES breakout_rooms (id, session_id) ON DELETE CASCADE'),
        ('waiting_room_queue',         'fk_wrq_session_project',  'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('waiting_room_queue',         'fk_wrq_participant',      'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE'),
        ('attendance_records',         'fk_ar_session_project',   'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('attendance_records',         'fk_ar_participant',       'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE'),
        ('speaker_queue_entries',      'fk_sqe_session_project',  'FOREIGN KEY (session_id, project_id) REFERENCES live_sessions (id, project_id) ON DELETE CASCADE'),
        ('speaker_queue_entries',      'fk_sqe_participant',      'FOREIGN KEY (participant_id, session_id) REFERENCES live_participants (id, session_id) ON DELETE CASCADE')
    ) AS v(tbl, name, def)
    LOOP
        IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = fk.name) THEN
            EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I %s', fk.tbl, fk.name, fk.def);
        END IF;
    END LOOP;
END $$;

-- permission_requests.reviewed_by referenced live_participants(id); an admin
-- (dashboard) reviewer is not a participant, so the FK made every admin
-- review fail. Reviewer identity is kept in the audit log instead.
ALTER TABLE permission_requests DROP CONSTRAINT IF EXISTS permission_requests_reviewed_by_fkey;

-- ── 5. One participant row per (session, authenticated user) ────────────────
-- Duplicate rows from pre-dedup versions are detached (user_id cleared,
-- history kept) so the unique index can be created.
WITH ranked AS (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY session_id, user_id ORDER BY joined_at DESC, id) AS rn
      FROM live_participants WHERE user_id IS NOT NULL
)
UPDATE live_participants p
   SET user_id = NULL,
       disconnect_reason = COALESCE(p.disconnect_reason, 'deduplicated_v040')
  FROM ranked r
 WHERE p.id = r.id AND r.rn > 1;

CREATE UNIQUE INDEX IF NOT EXISTS uq_live_participants_session_user
    ON live_participants (session_id, user_id) WHERE user_id IS NOT NULL;

-- ── 6. Indexes for hot paths ─────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_lp_session_status   ON live_participants (session_id, status);
CREATE INDEX IF NOT EXISTS idx_lt_session_started  ON live_tracks (session_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_lt_participant      ON live_tracks (participant_id);
CREATE INDEX IF NOT EXISTS idx_wrq_session_user_ban ON waiting_room_queue (session_id, status) WHERE status = 'banned';
CREATE INDEX IF NOT EXISTS idx_live_logs_project_created ON live_logs (project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_live_sessions_project_status ON live_sessions (project_id, status);

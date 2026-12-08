-- M09 C2 · Permanencia real en las videollamadas de la plataforma (LiveKit). live.joins sigue registrando el clic en
-- «Unirse» (link_click); los webhooks firmados de LiveKit añaden cada conexión real a la sala y los totales verificados

-- Totales verificados por persona y sesión: se recalculan desde live.participant_sessions (unión de intervalos de las
-- conexiones cerradas), nunca se incrementan, así que reprocesar un evento no los altera
ALTER TABLE live.joins
    ADD COLUMN verified_seconds integer NOT NULL DEFAULT 0,
    ADD COLUMN verified_sessions integer NOT NULL DEFAULT 0,
    ADD COLUMN verified_first_at timestamptz,
    ADD COLUMN verified_last_at timestamptz,
    ADD CONSTRAINT joins_verified_seconds_check CHECK (verified_seconds >= 0),
    ADD CONSTRAINT joins_verified_sessions_check CHECK (verified_sessions >= 0),
    ADD CONSTRAINT joins_verified_order_check CHECK (verified_last_at IS NULL OR verified_first_at IS NULL OR verified_last_at >= verified_first_at);

-- Una conexión LiveKit (participant.sid) de una persona a la sala <source>-<source_id>
CREATE TABLE live.participant_sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    institution_id uuid NOT NULL REFERENCES iam.institutions (id) ON DELETE CASCADE,
    source varchar(20) NOT NULL,
    source_id uuid NOT NULL,
    user_id uuid NOT NULL,
    participant_sid varchar(64) NOT NULL,
    room_sid varchar(64) NOT NULL DEFAULT '',
    joined_at timestamptz NOT NULL,
    left_at timestamptz,
    -- left | aborted | room_finished | capped
    end_reason varchar(20),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT participant_sessions_join_fk FOREIGN KEY (source, source_id, user_id)
        REFERENCES live.joins (source, source_id, user_id) ON DELETE CASCADE,
    CONSTRAINT participant_sessions_sid_key UNIQUE (source, source_id, participant_sid),
    CONSTRAINT participant_sessions_source_check CHECK (source IN ('class', 'tutoring', 'psychology')),
    CONSTRAINT participant_sessions_sid_check CHECK (participant_sid <> ''),
    CONSTRAINT participant_sessions_interval_check CHECK (left_at IS NULL OR left_at >= joined_at),
    CONSTRAINT participant_sessions_cap_check CHECK (left_at IS NULL OR left_at - joined_at <= interval '6 hours'),
    CONSTRAINT participant_sessions_end_check CHECK ((left_at IS NULL) = (end_reason IS NULL)),
    CONSTRAINT participant_sessions_reason_check CHECK (end_reason IS NULL OR end_reason IN ('left', 'aborted', 'room_finished', 'capped'))
);

CREATE INDEX idx_live_participant_sessions_user ON live.participant_sessions (source, source_id, user_id, joined_at);
CREATE INDEX idx_live_participant_sessions_open ON live.participant_sessions (source, source_id, room_sid) WHERE left_at IS NULL;
CREATE INDEX idx_live_participant_sessions_institution ON live.participant_sessions (institution_id, joined_at);

CREATE TRIGGER participant_sessions_touch_updated_at BEFORE UPDATE ON live.participant_sessions
    FOR EACH ROW EXECUTE FUNCTION iam.touch_updated_at();

-- Eventos de webhook ya aplicados (event.id de LiveKit): un reintento con el mismo id no cambia nada
CREATE TABLE live.webhook_events (
    event_id varchar(64) PRIMARY KEY,
    event varchar(40) NOT NULL,
    room_name varchar(120) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT webhook_events_id_check CHECK (event_id <> '')
);

CREATE INDEX idx_live_webhook_events_received ON live.webhook_events (received_at);

-- Atención al público (M01 C3): consultas del formulario de contacto del sitio de cada institución. Datos personales
-- con consentimiento (Ley N.° 29733): solo los leen dirección y secretaría desde el panel
CREATE SCHEMA IF NOT EXISTS attention;

CREATE TABLE attention.contact_requests (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    institution_id uuid NOT NULL REFERENCES iam.institutions (id) ON DELETE CASCADE,
    full_name varchar(120) NOT NULL,
    -- applicant | guardian | other
    relation varchar(20) NOT NULL,
    email varchar(160) NOT NULL,
    phone varchar(20),
    -- admission | academic | payments | documents | platform | other
    topic varchar(20) NOT NULL,
    interest varchar(120),
    message varchar(2000) NOT NULL,
    -- What the browser declared, and when the server recorded it
    consent_at timestamptz NOT NULL,
    consent_recorded_at timestamptz NOT NULL DEFAULT now(),
    -- new | in_progress | answered | archived
    status varchar(20) NOT NULL DEFAULT 'new',
    status_note varchar(500) NOT NULL DEFAULT '',
    handled_by uuid REFERENCES iam.users (id) ON DELETE SET NULL,
    handled_by_name varchar(200) NOT NULL DEFAULT '',
    handled_at timestamptz,
    -- Acknowledgement mail: pending | sent | failed | skipped. mail_error is a short code, never an address or text
    mail_status varchar(10) NOT NULL DEFAULT 'pending',
    mail_attempts smallint NOT NULL DEFAULT 0,
    mail_sent_at timestamptz,
    mail_error varchar(40) NOT NULL DEFAULT '',
    -- Minimal trail against abuse
    client_ip inet,
    user_agent varchar(300) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT contact_requests_relation_check CHECK (relation IN ('applicant', 'guardian', 'other')),
    CONSTRAINT contact_requests_topic_check CHECK (topic IN ('admission', 'academic', 'payments', 'documents', 'platform', 'other')),
    CONSTRAINT contact_requests_status_check CHECK (status IN ('new', 'in_progress', 'answered', 'archived')),
    CONSTRAINT contact_requests_mail_status_check CHECK (mail_status IN ('pending', 'sent', 'failed', 'skipped')),
    CONSTRAINT contact_requests_name_required CHECK (char_length(btrim(full_name)) >= 3),
    CONSTRAINT contact_requests_message_required CHECK (char_length(btrim(message)) >= 10),
    CONSTRAINT contact_requests_email_format CHECK (email ~ '^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$'),
    -- handled_by goes NULL when the account is removed; handled_at stays
    CONSTRAINT contact_requests_handled_at CHECK (handled_by IS NULL OR handled_at IS NOT NULL),
    CONSTRAINT contact_requests_mail_attempts CHECK (mail_attempts >= 0)
);

CREATE INDEX idx_contact_requests_institution ON attention.contact_requests (institution_id, created_at DESC, id DESC);
CREATE INDEX idx_contact_requests_status ON attention.contact_requests (institution_id, status, created_at DESC);

-- Libro de Reclamaciones virtual (M01 C5; Ley N.° 29571 y su reglamento, D.S. 011-2011-PCM). The sheet is a legal
-- record: what the consumer wrote never changes, its number is gapless per institution and year, and the provider's
-- answer is written once. Sheets are never deleted and keep their institution (ON DELETE RESTRICT)

-- One row per institution and year; bumped inside the transaction that files the sheet, so numbers have no gaps
CREATE TABLE attention.complaint_counters (
    institution_id uuid NOT NULL REFERENCES iam.institutions (id) ON DELETE RESTRICT,
    year smallint NOT NULL,
    last_number integer NOT NULL,
    PRIMARY KEY (institution_id, year),
    CONSTRAINT complaint_counters_year_check CHECK (year BETWEEN 2000 AND 2999),
    CONSTRAINT complaint_counters_positive CHECK (last_number > 0)
);

CREATE TABLE attention.complaints (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    institution_id uuid NOT NULL REFERENCES iam.institutions (id) ON DELETE RESTRICT,
    year smallint NOT NULL,
    number integer NOT NULL,
    -- LR-2026-00001
    code varchar(20) NOT NULL,
    -- Provider as the consumer saw it when filing
    provider_name varchar(200) NOT NULL,
    provider_address varchar(200) NOT NULL DEFAULT '',
    -- Consumer
    full_name varchar(120) NOT NULL,
    -- dni | ce | passport | ruc
    document_type varchar(10) NOT NULL,
    document_number varchar(12) NOT NULL,
    address varchar(200) NOT NULL,
    phone varchar(20) NOT NULL,
    email varchar(160) NOT NULL,
    -- Parent or guardian when the consumer is a minor
    guardian_name varchar(120),
    -- What was contracted and the complaint itself
    service_description varchar(300) NOT NULL,
    amount numeric(10, 2),
    -- claim (reclamo) | complaint (queja)
    kind varchar(10) NOT NULL,
    detail varchar(4000) NOT NULL,
    request varchar(2000) NOT NULL,
    accepted_at timestamptz NOT NULL,
    filed_at timestamptz NOT NULL DEFAULT now(),
    -- 15 business days after filing (America/Lima), frozen when filed
    due_on date NOT NULL,
    -- Provider's answer, written once: pending | answered
    status varchar(10) NOT NULL DEFAULT 'pending',
    response varchar(4000),
    answered_at timestamptz,
    answered_by uuid REFERENCES iam.users (id) ON DELETE SET NULL,
    -- Kept when the account goes away
    answered_by_name varchar(200),
    -- Copy of the sheet: pending | sent | failed | skipped
    mail_status varchar(10) NOT NULL DEFAULT 'pending',
    mail_attempts smallint NOT NULL DEFAULT 0,
    mail_sent_at timestamptz,
    mail_error varchar(40) NOT NULL DEFAULT '',
    -- Answer by mail: none (not answered yet) | pending | sent | failed
    response_mail_status varchar(10) NOT NULL DEFAULT 'none',
    response_mail_sent_at timestamptz,
    client_ip inet,
    user_agent varchar(300) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT complaints_number_key UNIQUE (institution_id, year, number),
    CONSTRAINT complaints_code_key UNIQUE (institution_id, code),
    CONSTRAINT complaints_code_format CHECK (code ~ '^LR-[0-9]{4}-[0-9]{5,}$'),
    CONSTRAINT complaints_year_check CHECK (year BETWEEN 2000 AND 2999),
    CONSTRAINT complaints_number_positive CHECK (number > 0),
    CONSTRAINT complaints_document_type_check CHECK (document_type IN ('dni', 'ce', 'passport', 'ruc')),
    CONSTRAINT complaints_kind_check CHECK (kind IN ('claim', 'complaint')),
    CONSTRAINT complaints_status_check CHECK (status IN ('pending', 'answered')),
    CONSTRAINT complaints_amount_check CHECK (amount IS NULL OR amount >= 0),
    CONSTRAINT complaints_mail_status_check CHECK (mail_status IN ('pending', 'sent', 'failed', 'skipped')),
    CONSTRAINT complaints_response_mail_check CHECK (response_mail_status IN ('none', 'pending', 'sent', 'failed')),
    CONSTRAINT complaints_mail_attempts CHECK (mail_attempts >= 0),
    CONSTRAINT complaints_name_required CHECK (char_length(btrim(full_name)) >= 3),
    CONSTRAINT complaints_detail_required CHECK (char_length(btrim(detail)) >= 10),
    CONSTRAINT complaints_email_format CHECK (email ~ '^[^[:space:]@]+@[^[:space:]@]+\.[^[:space:]@]+$'),
    CONSTRAINT complaints_answer_complete CHECK (
        (status = 'pending' AND response IS NULL AND answered_at IS NULL AND answered_by IS NULL AND answered_by_name IS NULL)
        OR (status = 'answered' AND char_length(btrim(response)) >= 10 AND answered_at IS NOT NULL AND answered_by_name IS NOT NULL)),
    CONSTRAINT complaints_due_after_filing CHECK (due_on > (filed_at AT TIME ZONE 'America/Lima')::date)
);

CREATE INDEX idx_complaints_institution ON attention.complaints (institution_id, filed_at DESC, id DESC);
CREATE INDEX idx_complaints_year ON attention.complaints (institution_id, year, number);
CREATE INDEX idx_complaints_pending_due ON attention.complaints (institution_id, due_on) WHERE status = 'pending';

-- National non-working days for the business-day term (Monday to Friday outside this table). Kept by hand each year
CREATE TABLE attention.non_working_days (
    day date PRIMARY KEY,
    name varchar(120) NOT NULL,
    CONSTRAINT non_working_days_name_required CHECK (btrim(name) <> '')
);

INSERT INTO attention.non_working_days (day, name) VALUES
    ('2026-01-01', 'Año Nuevo'),
    ('2026-04-02', 'Jueves Santo'),
    ('2026-04-03', 'Viernes Santo'),
    ('2026-05-01', 'Día del Trabajo'),
    ('2026-06-07', 'Batalla de Arica y Día de la Bandera'),
    ('2026-06-29', 'San Pedro y San Pablo'),
    ('2026-07-23', 'Día de la Fuerza Aérea del Perú'),
    ('2026-07-28', 'Fiestas Patrias'),
    ('2026-07-29', 'Fiestas Patrias'),
    ('2026-08-06', 'Batalla de Junín'),
    ('2026-08-30', 'Santa Rosa de Lima'),
    ('2026-10-08', 'Combate de Angamos'),
    ('2026-11-01', 'Todos los Santos'),
    ('2026-12-08', 'Inmaculada Concepción'),
    ('2026-12-09', 'Batalla de Ayacucho'),
    ('2026-12-25', 'Navidad'),
    ('2027-01-01', 'Año Nuevo'),
    ('2027-03-25', 'Jueves Santo'),
    ('2027-03-26', 'Viernes Santo'),
    ('2027-05-01', 'Día del Trabajo'),
    ('2027-06-07', 'Batalla de Arica y Día de la Bandera'),
    ('2027-06-29', 'San Pedro y San Pablo'),
    ('2027-07-23', 'Día de la Fuerza Aérea del Perú'),
    ('2027-07-28', 'Fiestas Patrias'),
    ('2027-07-29', 'Fiestas Patrias'),
    ('2027-08-06', 'Batalla de Junín'),
    ('2027-08-30', 'Santa Rosa de Lima'),
    ('2027-10-08', 'Combate de Angamos'),
    ('2027-11-01', 'Todos los Santos'),
    ('2027-12-08', 'Inmaculada Concepción'),
    ('2027-12-09', 'Batalla de Ayacucho'),
    ('2027-12-25', 'Navidad')
ON CONFLICT (day) DO NOTHING;

-- Immutability: the consumer's data and the number never change. The answer goes from pending to answered once and
-- then stays; the only change allowed on it afterwards is answered_by going NULL (ON DELETE SET NULL of the account),
-- while status, response, answered_at and answered_by_name stay as written. Mail states may change
CREATE FUNCTION attention.guard_complaint() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF (NEW.id, NEW.institution_id, NEW.year, NEW.number, NEW.code, NEW.provider_name, NEW.provider_address, NEW.full_name,
        NEW.document_type, NEW.document_number, NEW.address, NEW.phone, NEW.email, NEW.guardian_name,
        NEW.service_description, NEW.amount, NEW.kind, NEW.detail, NEW.request, NEW.accepted_at, NEW.filed_at, NEW.due_on,
        NEW.client_ip, NEW.user_agent, NEW.created_at)
       IS DISTINCT FROM
       (OLD.id, OLD.institution_id, OLD.year, OLD.number, OLD.code, OLD.provider_name, OLD.provider_address, OLD.full_name,
        OLD.document_type, OLD.document_number, OLD.address, OLD.phone, OLD.email, OLD.guardian_name,
        OLD.service_description, OLD.amount, OLD.kind, OLD.detail, OLD.request, OLD.accepted_at, OLD.filed_at, OLD.due_on,
        OLD.client_ip, OLD.user_agent, OLD.created_at) THEN
        RAISE EXCEPTION 'complaint sheets are immutable' USING ERRCODE = 'check_violation';
    END IF;
    IF OLD.status = 'answered' THEN
        IF (NEW.status, NEW.response, NEW.answered_at, NEW.answered_by_name)
           IS DISTINCT FROM (OLD.status, OLD.response, OLD.answered_at, OLD.answered_by_name) THEN
            RAISE EXCEPTION 'complaint answer is final' USING ERRCODE = 'check_violation';
        END IF;
        IF NEW.answered_by IS DISTINCT FROM OLD.answered_by AND NEW.answered_by IS NOT NULL THEN
            RAISE EXCEPTION 'complaint answer is final' USING ERRCODE = 'check_violation';
        END IF;
    END IF;
    NEW.updated_at := now();
    RETURN NEW;
END
$$;

CREATE TRIGGER complaints_guard BEFORE UPDATE ON attention.complaints
    FOR EACH ROW EXECUTE FUNCTION attention.guard_complaint();

CREATE FUNCTION attention.forbid_complaint_delete() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'complaint sheets cannot be deleted' USING ERRCODE = 'check_violation';
END
$$;

CREATE TRIGGER complaints_no_delete BEFORE DELETE ON attention.complaints
    FOR EACH ROW EXECUTE FUNCTION attention.forbid_complaint_delete();

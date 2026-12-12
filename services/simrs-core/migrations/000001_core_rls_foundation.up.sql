-- 000001_core_rls_foundation.up.sql
-- Fondasi Multi-Facility RLS (ADR-007), UUIDv7, Imutabilitas RME (Red Line #1), Outbox & Audit Ledger

CREATE SCHEMA IF NOT EXISTS core;
CREATE SCHEMA IF NOT EXISTS clinical;
CREATE SCHEMA IF NOT EXISTS interop_outbox;
CREATE SCHEMA IF NOT EXISTS audit;

-- 1. Core Facilities & EMPI Patients
CREATE TABLE core.facilities (
    facility_id    UUID PRIMARY KEY DEFAULT uuidv7(),
    code_kemenkes  VARCHAR(16) NOT NULL UNIQUE,
    code_bpjs_ppk  VARCHAR(16) NOT NULL UNIQUE,
    name           TEXT NOT NULL,
    config_jsonb   JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE core.patients (
    patient_id      UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id     UUID NOT NULL REFERENCES core.facilities(facility_id),
    no_rm           VARCHAR(16) NOT NULL,
    nik_ciphertext  BYTEA,
    nik_blind_idx   BYTEA,
    ihs_number      VARCHAR(32),
    bpjs_card_no    VARCHAR(32),
    full_name       TEXT NOT NULL,
    birth_date      DATE NOT NULL,
    sex             CHAR(1) NOT NULL CHECK (sex IN ('L', 'P', 'U')),
    merged_into_id  UUID REFERENCES core.patients(patient_id),
    is_mr_x         BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, no_rm)
);

CREATE INDEX idx_patients_nik_blind
    ON core.patients (facility_id, nik_blind_idx)
    WHERE nik_blind_idx IS NOT NULL;

CREATE UNIQUE INDEX idx_patients_ihs
    ON core.patients (ihs_number)
    WHERE ihs_number IS NOT NULL;

-- 2. Clinical Append-Only RME Versions (Red Line #1 / PMK 24/2022)
CREATE TABLE clinical.clinical_document_versions (
    version_id             UUID NOT NULL DEFAULT uuidv7(),
    facility_id            UUID NOT NULL REFERENCES core.facilities(facility_id),
    unit_id                UUID NOT NULL,
    document_group_id      UUID NOT NULL,
    version_number         INT NOT NULL,
    supersedes_version_id  UUID,
    patient_id             UUID NOT NULL REFERENCES core.patients(patient_id),
    encounter_id           UUID NOT NULL,
    doc_type               TEXT NOT NULL,
    schema_ref             TEXT NOT NULL,
    content_jsonb          JSONB NOT NULL,
    status                 TEXT NOT NULL CHECK (status IN ('DRAFT', 'SIGNED_FINAL', 'AMENDED', 'ENTERED_IN_ERROR', 'LEGACY_IMPORTED_FINAL')),
    amendment_reason       TEXT,
    author_id              UUID NOT NULL,
    co_signed_by_dpjp_id   UUID,
    signed_by_id           UUID,
    signed_at              TIMESTAMPTZ,
    tte_bsre_ref           TEXT,
    archive_s3_uri         TEXT,
    content_sha256         BYTEA NOT NULL,
    version                BIGINT NOT NULL DEFAULT 1,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (version_id, created_at),
    UNIQUE (document_group_id, version_number, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE clinical.clinical_document_versions_2026_2027
    PARTITION OF clinical.clinical_document_versions
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE clinical.clinical_document_versions_default
    PARTITION OF clinical.clinical_document_versions
    DEFAULT;

CREATE OR REPLACE FUNCTION clinical.prevent_final_rme_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.status IN ('SIGNED_FINAL', 'AMENDED', 'ENTERED_IN_ERROR', 'LEGACY_IMPORTED_FINAL') THEN
        RAISE EXCEPTION 'Pelanggaran Red Line #1 (PMK 24/2022): Catatan RME final imutabel; wajib buat versi Addendum baru.'
            USING ERRCODE = '42501';
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_clinical_docs
    BEFORE UPDATE OR DELETE ON clinical.clinical_document_versions
    FOR EACH ROW EXECUTE FUNCTION clinical.prevent_final_rme_mutation();

-- 3. Transactional Outbox & Anti-Fraud Claim Ledger
CREATE TABLE interop_outbox.outbox_events (
    event_id        UUID NOT NULL DEFAULT uuidv7(),
    facility_id     UUID NOT NULL REFERENCES core.facilities(facility_id),
    aggregate_type  TEXT NOT NULL,
    aggregate_id    UUID NOT NULL,
    event_type      TEXT NOT NULL,
    payload_jsonb   JSONB NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('PENDING', 'PUBLISHED', 'FAILED', 'DEAD_LETTER')) DEFAULT 'PENDING',
    retry_count     INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ,
    PRIMARY KEY (event_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE interop_outbox.outbox_events_2026_2027
    PARTITION OF interop_outbox.outbox_events
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE interop_outbox.outbox_events_default
    PARTITION OF interop_outbox.outbox_events
    DEFAULT;

CREATE TABLE audit.claim_optimization_ledger (
    entry_seq       BIGSERIAL NOT NULL,
    ledger_id       UUID NOT NULL DEFAULT uuidv7(),
    facility_id     UUID NOT NULL REFERENCES core.facilities(facility_id),
    encounter_id    UUID NOT NULL,
    actor_id        UUID NOT NULL,
    event_action    TEXT NOT NULL,
    payload_sha256  BYTEA NOT NULL,
    prev_hash       BYTEA NOT NULL,
    entry_hash      BYTEA NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (ledger_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.claim_optimization_ledger_2026_2027
    PARTITION OF audit.claim_optimization_ledger
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.claim_optimization_ledger_default
    PARTITION OF audit.claim_optimization_ledger
    DEFAULT;

CREATE OR REPLACE FUNCTION audit.prevent_ledger_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Pelanggaran Red Line #15: audit.claim_optimization_ledger bersifat append-only permanen.'
        USING ERRCODE = '42501';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_claim_ledger
    BEFORE UPDATE OR DELETE ON audit.claim_optimization_ledger
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_ledger_mutation();

-- 4. Multi-Facility & Care-Relation Row-Level Security (ADR-007)
ALTER TABLE core.patients ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.patients FORCE ROW LEVEL SECURITY;

CREATE POLICY rls_patients_facility ON core.patients
    USING (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    )
    WITH CHECK (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    );

ALTER TABLE clinical.clinical_document_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical.clinical_document_versions FORCE ROW LEVEL SECURITY;

CREATE POLICY rls_facility_and_care_relation ON clinical.clinical_document_versions
    USING (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
        AND (
            unit_id = ANY(string_to_array(NULLIF(current_setting('app.unit_ids', true), ''), ',')::UUID[])
            OR NULLIF(current_setting('app.btg_grant_id', true), '') IS NOT NULL
            OR current_setting('app.role_scope', true) = 'READ_ONLY_CLAIM_EVIDENCE'
        )
    )
    WITH CHECK (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
        AND (
            unit_id = ANY(string_to_array(NULLIF(current_setting('app.unit_ids', true), ''), ',')::UUID[])
            OR NULLIF(current_setting('app.btg_grant_id', true), '') IS NOT NULL
        )
    );

ALTER TABLE interop_outbox.outbox_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE interop_outbox.outbox_events FORCE ROW LEVEL SECURITY;

CREATE POLICY rls_outbox_facility ON interop_outbox.outbox_events
    USING (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    )
    WITH CHECK (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    );

ALTER TABLE audit.claim_optimization_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.claim_optimization_ledger FORCE ROW LEVEL SECURITY;

CREATE POLICY rls_ledger_facility ON audit.claim_optimization_ledger
    USING (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    )
    WITH CHECK (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
    );

-- 5. Non-superuser application runtime grants (role simrs_app created outside migration with NOBYPASSRLS)
GRANT USAGE ON SCHEMA core, clinical, interop_outbox, audit TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.facilities TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.patients TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON clinical.clinical_document_versions TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON interop_outbox.outbox_events TO simrs_app;
GRANT SELECT, INSERT ON audit.claim_optimization_ledger TO simrs_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA audit TO simrs_app;

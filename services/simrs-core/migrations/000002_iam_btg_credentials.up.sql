-- 000002_iam_btg_credentials.up.sql
-- Kredensial Nakes (Red Line #9/#14), Break-the-Glass Imutabel (FR-022 / §6.4), & Log Pelanggaran Keamanan

-- 1. Kredensial Profesi (STR, SIP, RKK/SPK, BALIS BAPETEN PPR)
CREATE TABLE core.practitioner_credentials (
    credential_id      UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id        UUID NOT NULL REFERENCES core.facilities(facility_id),
    practitioner_id    UUID NOT NULL,
    str_number         VARCHAR(64) NOT NULL CHECK (char_length(trim(str_number)) > 0),
    str_valid_until    DATE,
    sip_number         VARCHAR(64) NOT NULL CHECK (char_length(trim(sip_number)) > 0),
    sip_valid_until    DATE NOT NULL,
    rkk_spk_doc_id     UUID,
    rkk_valid_until    DATE,
    grace_period_until DATE,
    grace_approved_by  UUID CHECK (grace_approved_by IS NULL OR grace_approved_by <> practitioner_id),
    is_radiator_ppr    BOOLEAN NOT NULL DEFAULT FALSE,
    is_active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, practitioner_id)
);

CREATE INDEX idx_practitioner_creds_lookup
    ON core.practitioner_credentials (facility_id, practitioner_id, is_active);

-- 2. Fungsi Trigger Imutabilitas Mutlak untuk Log Audit IAM & Break-the-Glass
CREATE OR REPLACE FUNCTION audit.prevent_iam_audit_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Pelanggaran Red Line #1/#4: Catatan audit IAM/Break-the-Glass bersifat append-only permanen.'
        USING ERRCODE = '42501';
END;
$$ LANGUAGE plpgsql;

-- 3. Audit Break-the-Glass (FR-022 & SECURITY-COMPLIANCE §6.4)
CREATE TABLE audit.btg_events (
    btg_id             UUID NOT NULL DEFAULT uuidv7(),
    facility_id        UUID NOT NULL REFERENCES core.facilities(facility_id),
    actor_id           UUID NOT NULL,
    patient_id         UUID NOT NULL,
    reason_code        TEXT NOT NULL CHECK (reason_code IN ('IGD_EMERGENCY', 'CODE_BLUE', 'URGENT_CONSULT', 'RESUSCITATION')),
    reason_detail      TEXT NOT NULL CHECK (char_length(trim(reason_detail)) >= 20),
    step_up_acr        TEXT NOT NULL,
    step_up_amr        TEXT[] NOT NULL,
    granted_minutes    INT NOT NULL CHECK (granted_minutes BETWEEN 30 AND 60),
    expires_at         TIMESTAMPTZ NOT NULL,
    dpo_alert_event_id UUID NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (btg_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.btg_events_2026_2027
    PARTITION OF audit.btg_events
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.btg_events_default
    PARTITION OF audit.btg_events
    DEFAULT;

CREATE INDEX idx_btg_events_active_lookup
    ON audit.btg_events (facility_id, actor_id, patient_id, btg_id, expires_at);

CREATE TRIGGER trg_immutable_btg_events
    BEFORE UPDATE OR DELETE ON audit.btg_events
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

CREATE TRIGGER trg_no_truncate_btg_events
    BEFORE TRUNCATE ON audit.btg_events
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

-- 4. Pembatalan / Revokasi BTG sebelum TTL berakhir (append-only)
CREATE TABLE audit.btg_revocations (
    revocation_id UUID NOT NULL DEFAULT uuidv7(),
    facility_id   UUID NOT NULL REFERENCES core.facilities(facility_id),
    btg_id        UUID NOT NULL,
    revoked_by    UUID NOT NULL,
    reason        TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (revocation_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.btg_revocations_2026_2027
    PARTITION OF audit.btg_revocations
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.btg_revocations_default
    PARTITION OF audit.btg_revocations
    DEFAULT;

CREATE INDEX idx_btg_revocations_lookup
    ON audit.btg_revocations (facility_id, btg_id);

CREATE TRIGGER trg_immutable_btg_revocations
    BEFORE UPDATE OR DELETE ON audit.btg_revocations
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

CREATE TRIGGER trg_no_truncate_btg_revocations
    BEFORE TRUNCATE ON audit.btg_revocations
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

-- 5. Audit Forensik DPO / Kepala RM < 24 Jam atas Event BTG (append-only)
CREATE TABLE audit.btg_dpo_reviews (
    review_id    UUID NOT NULL DEFAULT uuidv7(),
    facility_id  UUID NOT NULL REFERENCES core.facilities(facility_id),
    btg_id       UUID NOT NULL,
    dpo_actor_id UUID NOT NULL,
    verdict      TEXT NOT NULL CHECK (verdict IN ('JUSTIFIED', 'UNJUSTIFIED_INCIDENT', 'NEEDS_CLARIFICATION')),
    notes        TEXT NOT NULL,
    reviewed_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (review_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.btg_dpo_reviews_2026_2027
    PARTITION OF audit.btg_dpo_reviews
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.btg_dpo_reviews_default
    PARTITION OF audit.btg_dpo_reviews
    DEFAULT;

CREATE TRIGGER trg_immutable_btg_dpo_reviews
    BEFORE UPDATE OR DELETE ON audit.btg_dpo_reviews
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

CREATE TRIGGER trg_no_truncate_btg_dpo_reviews
    BEFORE TRUNCATE ON audit.btg_dpo_reviews
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

-- 6. Ledger Pelanggaran Keamanan & BOLA / DS4P / Credential Gate (append-only)
CREATE TABLE audit.security_violations (
    violation_id     UUID NOT NULL DEFAULT uuidv7(),
    facility_id      UUID NOT NULL REFERENCES core.facilities(facility_id),
    actor_id         UUID,
    violation_code   TEXT NOT NULL,
    resource_path    TEXT NOT NULL,
    http_method      TEXT NOT NULL,
    detail_sanitized TEXT NOT NULL,
    correlation_id   TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (violation_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.security_violations_2026_2027
    PARTITION OF audit.security_violations
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.security_violations_default
    PARTITION OF audit.security_violations
    DEFAULT;

CREATE TRIGGER trg_immutable_security_violations
    BEFORE UPDATE OR DELETE ON audit.security_violations
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

CREATE TRIGGER trg_no_truncate_security_violations
    BEFORE TRUNCATE ON audit.security_violations
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

-- 7. Kebijakan Akses Pasien Otoritatif Server-Side (DS4P & CareTeam) + Co-Sign DPJP (Red Line #14)
CREATE TABLE clinical.patient_access_policies (
    policy_id          UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id        UUID NOT NULL REFERENCES core.facilities(facility_id),
    patient_id         UUID NOT NULL,
    primary_unit_id    UUID NOT NULL,
    care_team_unit_ids UUID[] NOT NULL DEFAULT '{}',
    ds4p_sensitivity   TEXT NOT NULL CHECK (ds4p_sensitivity IN ('N', 'R', 'V')) DEFAULT 'N',
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, patient_id)
);

CREATE TABLE clinical.dpjp_cosign_approvals (
    approval_id   UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id   UUID NOT NULL REFERENCES core.facilities(facility_id),
    patient_id    UUID NOT NULL,
    ppds_actor_id UUID NOT NULL,
    dpjp_actor_id UUID NOT NULL CHECK (dpjp_actor_id <> ppds_actor_id),
    expires_at    TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_dpjp_cosign_lookup
    ON clinical.dpjp_cosign_approvals (facility_id, patient_id, ppds_actor_id, approval_id, expires_at);

CREATE TRIGGER trg_immutable_dpjp_cosign_approvals
    BEFORE UPDATE OR DELETE ON clinical.dpjp_cosign_approvals
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

CREATE TRIGGER trg_no_truncate_dpjp_cosign_approvals
    BEFORE TRUNCATE ON clinical.dpjp_cosign_approvals
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_iam_audit_mutation();

-- 8. Multi-Facility FORCE Row-Level Security (ADR-007)
ALTER TABLE core.practitioner_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.practitioner_credentials FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_practitioner_credentials_facility ON core.practitioner_credentials
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.btg_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.btg_events FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_btg_events_facility ON audit.btg_events
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.btg_revocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.btg_revocations FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_btg_revocations_facility ON audit.btg_revocations
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.btg_dpo_reviews ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.btg_dpo_reviews FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_btg_dpo_reviews_facility ON audit.btg_dpo_reviews
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.security_violations ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.security_violations FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_security_violations_facility ON audit.security_violations
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE clinical.patient_access_policies ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical.patient_access_policies FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_patient_access_policies_facility ON clinical.patient_access_policies
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE clinical.dpjp_cosign_approvals ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical.dpjp_cosign_approvals FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_dpjp_cosign_approvals_facility ON clinical.dpjp_cosign_approvals
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

-- 9. Hak Akses Runtime Non-Superuser simrs_app (tanpa UPDATE/DELETE pada tabel audit)
GRANT SELECT, INSERT, UPDATE ON core.practitioner_credentials TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON clinical.patient_access_policies TO simrs_app;
GRANT SELECT, INSERT ON clinical.dpjp_cosign_approvals TO simrs_app;
GRANT SELECT, INSERT ON audit.btg_events TO simrs_app;
GRANT SELECT, INSERT ON audit.btg_revocations TO simrs_app;
GRANT SELECT, INSERT ON audit.btg_dpo_reviews TO simrs_app;
GRANT SELECT, INSERT ON audit.security_violations TO simrs_app;

-- 000003_empi_antrol_beds_kris.up.sql
-- P04: EMPI Master & Lineage, Antrean Omnichannel + Antrol 1-7, KRIS 12 Kriteria + Cohort TB-RO, & General Consent PDF/A-3

-- 1. Sequence NoRM & Perluasan core.patients untuk EMPI Layer 1/2, Mr. X, Airborne, & Gelang SKP 1/6
CREATE SEQUENCE core.patient_no_rm_seq START WITH 100001;

ALTER TABLE core.patients
    ADD COLUMN mother_name TEXT,
    ADD COLUMN mother_patient_id UUID REFERENCES core.patients(patient_id),
    ADD COLUMN phone_last4 CHAR(4),
    ADD COLUMN passport_or_kitas VARCHAR(64),
    ADD COLUMN dinsos_letter_ref VARCHAR(64),
    ADD COLUMN is_unknown_identity BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN distinguishing_marks TEXT,
    ADD COLUMN temp_photo_ref TEXT,
    ADD COLUMN airborne_precaution BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN tb_ro_active BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN tb_bta_positif BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN confirmed_allergies TEXT[] NOT NULL DEFAULT '{}'::text[],
    ADD COLUMN fall_risk_high BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN is_dnr BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE UNIQUE INDEX idx_patients_nik_blind_active_uniq
    ON core.patients (facility_id, nik_blind_idx)
    WHERE nik_blind_idx IS NOT NULL AND merged_into_id IS NULL;

CREATE UNIQUE INDEX idx_patients_bpjs_active_uniq
    ON core.patients (facility_id, bpjs_card_no)
    WHERE bpjs_card_no IS NOT NULL AND merged_into_id IS NULL;

-- 2. Fungsi Imutabilitas Mutlak untuk Ledger P04 (Lineage EMPI, Task Antrol, Surge Override)
CREATE OR REPLACE FUNCTION audit.prevent_p04_audit_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Pelanggaran Red Line #1 / Jejak Forensik P04: Catatan audit EMPI/Antrol/Bed Surge bersifat append-only permanen.'
        USING ERRCODE = '42501';
END;
$$ LANGUAGE plpgsql;

-- 3. Antrean Tinjauan Data Steward (Skor Probabilistik 65-84) & Lineage Merge/Unmerge Imutabel
CREATE TABLE core.empi_review_queue (
    review_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id          UUID NOT NULL REFERENCES core.facilities(facility_id),
    candidate_patient_id UUID NOT NULL REFERENCES core.patients(patient_id),
    matched_patient_id   UUID NOT NULL REFERENCES core.patients(patient_id),
    match_score          DOUBLE PRECISION NOT NULL CHECK (match_score >= 0 AND match_score <= 100),
    status               TEXT NOT NULL CHECK (status IN ('PENDING', 'CONFIRMED_DUPLICATE', 'CONFIRMED_DISTINCT')) DEFAULT 'PENDING',
    reviewed_by          UUID,
    notes                TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (candidate_patient_id <> matched_patient_id)
);

CREATE TABLE audit.empi_lineage (
    lineage_id               UUID NOT NULL DEFAULT uuidv7(),
    facility_id              UUID NOT NULL REFERENCES core.facilities(facility_id),
    action                   TEXT NOT NULL CHECK (action IN ('MERGE', 'UNMERGE')),
    source_patient_id        UUID NOT NULL REFERENCES core.patients(patient_id),
    target_patient_id        UUID NOT NULL REFERENCES core.patients(patient_id),
    actor_id                 UUID NOT NULL,
    reason                   TEXT NOT NULL CHECK (char_length(trim(reason)) >= 10),
    reassigned_encounter_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (lineage_id, created_at),
    CHECK (source_patient_id <> target_patient_id)
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.empi_lineage_2026_2027
    PARTITION OF audit.empi_lineage
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE audit.empi_lineage_default
    PARTITION OF audit.empi_lineage
    DEFAULT;

CREATE TRIGGER trg_immutable_empi_lineage
    BEFORE UPDATE OR DELETE ON audit.empi_lineage
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

CREATE TRIGGER trg_no_truncate_empi_lineage
    BEFORE TRUNCATE ON audit.empi_lineage
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

-- 4. Clinical Encounters Terpartisi (DATA-MODEL §3.2 + ADT & Discharge Lounge)
CREATE TABLE clinical.encounters (
    encounter_id        UUID NOT NULL DEFAULT uuidv7(),
    facility_id         UUID NOT NULL REFERENCES core.facilities(facility_id),
    patient_id          UUID NOT NULL REFERENCES core.patients(patient_id),
    unit_id             UUID NOT NULL,
    dpjp_id             UUID NOT NULL,
    encounter_class     TEXT NOT NULL CHECK (encounter_class IN ('IGD', 'RJ', 'RI', 'ICU', 'IBS', 'VK', 'HOME_CARE')),
    satusehat_enc_id    VARCHAR(64),
    spri_number         VARCHAR(64),
    esi_level           SMALLINT CHECK (esi_level IS NULL OR (esi_level BETWEEN 1 AND 5)),
    diagnosis_cohort    VARCHAR(64),
    airborne_precaution BOOLEAN NOT NULL DEFAULT FALSE,
    tb_ro_active        BOOLEAN NOT NULL DEFAULT FALSE,
    is_restricted_seg   BOOLEAN NOT NULL DEFAULT FALSE,
    bed_id              UUID,
    consent_id          UUID,
    in_discharge_lounge BOOLEAN NOT NULL DEFAULT FALSE,
    status              TEXT NOT NULL CHECK (status IN ('ACTIVE', 'DISCHARGE_LOUNGE', 'DISCHARGED', 'CANCELLED')) DEFAULT 'ACTIVE',
    admitted_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    discharged_at       TIMESTAMPTZ,
    PRIMARY KEY (encounter_id, admitted_at)
) PARTITION BY RANGE (admitted_at);

CREATE TABLE clinical.encounters_2026_2027
    PARTITION OF clinical.encounters
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE clinical.encounters_default
    PARTITION OF clinical.encounters
    DEFAULT;

CREATE INDEX idx_encounters_patient_active
    ON clinical.encounters (facility_id, patient_id, status);

CREATE OR REPLACE FUNCTION clinical.prevent_encounter_immutable_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' OR TG_OP = 'TRUNCATE' THEN
        RAISE EXCEPTION 'Pelanggaran Red Line #1: Record clinical.encounters tidak boleh dihapus atau di-truncate.'
            USING ERRCODE = '42501';
    END IF;
    IF OLD.status IN ('DISCHARGED', 'CANCELLED') THEN
        IF current_setting('app.empi_lineage_reassign', true) = 'true'
           AND NEW.facility_id IS NOT DISTINCT FROM OLD.facility_id
           AND NEW.unit_id IS NOT DISTINCT FROM OLD.unit_id
           AND NEW.dpjp_id IS NOT DISTINCT FROM OLD.dpjp_id
           AND NEW.encounter_class IS NOT DISTINCT FROM OLD.encounter_class
           AND NEW.satusehat_enc_id IS NOT DISTINCT FROM OLD.satusehat_enc_id
           AND NEW.spri_number IS NOT DISTINCT FROM OLD.spri_number
           AND NEW.esi_level IS NOT DISTINCT FROM OLD.esi_level
           AND NEW.diagnosis_cohort IS NOT DISTINCT FROM OLD.diagnosis_cohort
           AND NEW.airborne_precaution IS NOT DISTINCT FROM OLD.airborne_precaution
           AND NEW.tb_ro_active IS NOT DISTINCT FROM OLD.tb_ro_active
           AND NEW.is_restricted_seg IS NOT DISTINCT FROM OLD.is_restricted_seg
           AND NEW.bed_id IS NOT DISTINCT FROM OLD.bed_id
           AND NEW.consent_id IS NOT DISTINCT FROM OLD.consent_id
           AND NEW.in_discharge_lounge IS NOT DISTINCT FROM OLD.in_discharge_lounge
           AND NEW.status IS NOT DISTINCT FROM OLD.status
           AND NEW.admitted_at IS NOT DISTINCT FROM OLD.admitted_at
           AND NEW.discharged_at IS NOT DISTINCT FROM OLD.discharged_at THEN
            RETURN NEW;
        END IF;
        RAISE EXCEPTION 'Pelanggaran Red Line #1: Kunjungan final DISCHARGED/CANCELLED bersifat append-only permanen.'
            USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_clinical_encounters
    BEFORE UPDATE OR DELETE ON clinical.encounters
    FOR EACH ROW EXECUTE FUNCTION clinical.prevent_encounter_immutable_mutation();

CREATE TRIGGER trg_no_truncate_clinical_encounters
    BEFORE TRUNCATE ON clinical.encounters
    FOR EACH STATEMENT EXECUTE FUNCTION clinical.prevent_encounter_immutable_mutation();

-- 5. Jadwal Dokter HFIS & Antrean Omnichannel + Antrol Task ID 1-7 / 99
CREATE TABLE core.doctor_schedule_slots (
    slot_id           UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id       UUID NOT NULL REFERENCES core.facilities(facility_id),
    poly_code         VARCHAR(16) NOT NULL CHECK (char_length(trim(poly_code)) > 0),
    doctor_id         UUID NOT NULL,
    schedule_date     DATE NOT NULL,
    session_code      VARCHAR(16) NOT NULL CHECK (char_length(trim(session_code)) > 0),
    quota_total       INT NOT NULL CHECK (quota_total > 0),
    quota_used        INT NOT NULL DEFAULT 0 CHECK (quota_used >= 0 AND quota_used <= quota_total),
    next_queue_number INT NOT NULL DEFAULT 0 CHECK (next_queue_number >= 0),
    status            TEXT NOT NULL CHECK (status IN ('OPEN', 'DOCTOR_LEAVE', 'CLOSED')) DEFAULT 'OPEN',
    hfis_ref      VARCHAR(64),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, poly_code, doctor_id, schedule_date, session_code)
);

CREATE TABLE core.antrol_bookings (
    booking_id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id                UUID NOT NULL REFERENCES core.facilities(facility_id),
    slot_id                    UUID NOT NULL REFERENCES core.doctor_schedule_slots(slot_id),
    patient_id                 UUID NOT NULL REFERENCES core.patients(patient_id),
    encounter_id               UUID,
    kode_booking               VARCHAR(32) NOT NULL CHECK (char_length(trim(kode_booking)) > 0),
    channel                    TEXT NOT NULL CHECK (channel IN ('LOKET', 'APM_KIOSK', 'MOBILE_JKN', 'PORTAL_WEB', 'WHATSAPP', 'SAPAWARGA')),
    queue_number               INT NOT NULL CHECK (queue_number > 0),
    waiting_zone               TEXT NOT NULL CHECK (waiting_zone IN ('GENERAL', 'PAGODA_AIRBORNE_ZONE', 'PEDIATRIC_ELDERLY_SAFE')) DEFAULT 'GENERAL',
    airborne_precaution        BOOLEAN NOT NULL DEFAULT FALSE,
    has_prescription           BOOLEAN NOT NULL DEFAULT TRUE,
    biometric_method           TEXT NOT NULL CHECK (biometric_method IN ('FRISTA', 'FINGERPRINT', 'EKTP', 'BIOMETRIC_EXCEPTION')),
    biometric_exception_reason TEXT,
    biometric_supervisor_id    UUID,
    last_task_id               SMALLINT NOT NULL DEFAULT 0,
    last_task_at               TIMESTAMPTZ,
    status                     TEXT NOT NULL CHECK (status IN ('BOOKED', 'IN_SERVICE', 'COMPLETED', 'CANCELLED', 'RESCHEDULE_REQUIRED')) DEFAULT 'BOOKED',
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, kode_booking),
    UNIQUE (facility_id, slot_id, queue_number),
    CHECK (
        biometric_method <> 'BIOMETRIC_EXCEPTION'
        OR (char_length(trim(COALESCE(biometric_exception_reason, ''))) >= 5 AND biometric_supervisor_id IS NOT NULL)
    )
);

CREATE TABLE core.antrol_task_events (
    task_event_id   UUID NOT NULL DEFAULT uuidv7(),
    facility_id     UUID NOT NULL REFERENCES core.facilities(facility_id),
    booking_id      UUID NOT NULL REFERENCES core.antrol_bookings(booking_id),
    kode_booking    VARCHAR(32) NOT NULL,
    task_id         SMALLINT NOT NULL CHECK (task_id IN (1, 2, 3, 4, 5, 6, 7, 99)),
    occurred_at     TIMESTAMPTZ NOT NULL,
    actor_id        UUID NOT NULL,
    outbox_event_id UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (task_event_id, created_at),
    UNIQUE (facility_id, booking_id, task_id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE core.antrol_task_events_2026_2027
    PARTITION OF core.antrol_task_events
    FOR VALUES FROM ('2026-01-01 00:00:00Z') TO ('2028-01-01 00:00:00Z');

CREATE TABLE core.antrol_task_events_default
    PARTITION OF core.antrol_task_events
    DEFAULT;

CREATE INDEX idx_antrol_task_events_lookup
    ON core.antrol_task_events (facility_id, booking_id, task_id);

CREATE TRIGGER trg_immutable_antrol_task_events
    BEFORE UPDATE OR DELETE ON core.antrol_task_events
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

CREATE TRIGGER trg_no_truncate_antrol_task_events
    BEFORE TRUNCATE ON core.antrol_task_events
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

-- 6. Master Kamar 12 Kriteria KRIS, Smart Bed Cohort Lock, Dekontaminasi UV-C & HVAC
CREATE TABLE core.bed_rooms (
    room_id                        UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id                    UUID NOT NULL REFERENCES core.facilities(facility_id),
    ward_code                      VARCHAR(32) NOT NULL CHECK (char_length(trim(ward_code)) > 0),
    room_code                      VARCHAR(32) NOT NULL CHECK (char_length(trim(room_code)) > 0),
    max_beds                       INT NOT NULL CHECK (max_beds >= 1),
    is_kris_exempt                 BOOLEAN NOT NULL DEFAULT FALSE,
    kris_exempt_reason             TEXT CHECK (kris_exempt_reason IS NULL OR kris_exempt_reason IN ('ICU', 'HCU', 'NICU', 'PICU', 'PERINATOLOGI', 'NEG_PRESSURE_ISOLATION', 'PSYCHIATRIC')),
    is_neg_pressure_iso            BOOLEAN NOT NULL DEFAULT FALSE,
    cohort_policy                  TEXT NOT NULL CHECK (cohort_policy IN ('GENERAL', 'TB_RO_COHORT', 'TB_SENSITIVE_COHORT', 'ISOLATION_SINGLE')) DEFAULT 'GENERAL',
    kris_building_porosity         BOOLEAN NOT NULL DEFAULT TRUE,
    kris_ventilation_6ach          BOOLEAN NOT NULL DEFAULT TRUE,
    kris_lighting_ok               BOOLEAN NOT NULL DEFAULT TRUE,
    kris_bed_adjustable            BOOLEAN NOT NULL DEFAULT TRUE,
    kris_bedside_cabinet           BOOLEAN NOT NULL DEFAULT TRUE,
    kris_temp_20_26c               BOOLEAN NOT NULL DEFAULT TRUE,
    kris_separation_gender_age_inf BOOLEAN NOT NULL DEFAULT TRUE,
    kris_max_4_beds                BOOLEAN NOT NULL DEFAULT TRUE,
    kris_curtain_partition         BOOLEAN NOT NULL DEFAULT TRUE,
    kris_ensuite_bathroom          BOOLEAN NOT NULL DEFAULT TRUE,
    kris_accessible_bathroom       BOOLEAN NOT NULL DEFAULT TRUE,
    kris_o2_outlet                 BOOLEAN NOT NULL DEFAULT TRUE,
    active_sex_lock                CHAR(1) CHECK (active_sex_lock IS NULL OR active_sex_lock IN ('L', 'P', 'U')),
    active_age_group_lock          TEXT CHECK (active_age_group_lock IS NULL OR active_age_group_lock IN ('DEWASA', 'ANAK', 'NEONATUS')),
    active_diagnosis_cohort        VARCHAR(64),
    neg_pressure_pa                DOUBLE PRECISION,
    created_at                     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, ward_code, room_code),
    CHECK (is_kris_exempt OR max_beds <= 4)
);

CREATE TABLE core.locations_beds (
    bed_id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id            UUID NOT NULL REFERENCES core.facilities(facility_id),
    room_id                UUID NOT NULL REFERENCES core.bed_rooms(room_id),
    ward_code              VARCHAR(32) NOT NULL,
    bed_code               VARCHAR(32) NOT NULL,
    status                 TEXT NOT NULL CHECK (status IN ('AVAILABLE', 'RESERVED', 'OCCUPIED', 'CLEANING', 'DECONTAMINATING_UVC', 'OUT_OF_SERVICE_HVAC')) DEFAULT 'AVAILABLE',
    decontamination_until  TIMESTAMPTZ,
    current_encounter_id   UUID,
    current_patient_id     UUID REFERENCES core.patients(patient_id),
    last_occupant_was_tbro BOOLEAN NOT NULL DEFAULT FALSE,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, ward_code, bed_code)
);

CREATE TABLE audit.bed_surge_overrides (
    override_id              UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id              UUID NOT NULL REFERENCES core.facilities(facility_id),
    room_id                  UUID NOT NULL REFERENCES core.bed_rooms(room_id),
    bed_id                   UUID NOT NULL REFERENCES core.locations_beds(bed_id),
    patient_id               UUID NOT NULL REFERENCES core.patients(patient_id),
    diagnosis_cohort         TEXT NOT NULL CHECK (char_length(trim(diagnosis_cohort)) > 0),
    requested_by             UUID NOT NULL,
    ppi_approver_id          UUID NOT NULL,
    kabid_yanmed_approver_id UUID NOT NULL,
    reason                   TEXT NOT NULL CHECK (char_length(trim(reason)) >= 10),
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ppi_approver_id <> kabid_yanmed_approver_id AND ppi_approver_id <> requested_by AND kabid_yanmed_approver_id <> requested_by)
);

CREATE TRIGGER trg_immutable_bed_surge_overrides
    BEFORE UPDATE OR DELETE ON audit.bed_surge_overrides
    FOR EACH ROW EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

CREATE TRIGGER trg_no_truncate_bed_surge_overrides
    BEFORE TRUNCATE ON audit.bed_surge_overrides
    FOR EACH STATEMENT EXECUTE FUNCTION audit.prevent_p04_audit_mutation();

CREATE TABLE core.bed_surge_approvals (
    approval_id              UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id              UUID NOT NULL REFERENCES core.facilities(facility_id),
    room_id                  UUID NOT NULL REFERENCES core.bed_rooms(room_id),
    patient_id               UUID NOT NULL REFERENCES core.patients(patient_id),
    diagnosis_cohort         TEXT NOT NULL CHECK (char_length(trim(diagnosis_cohort)) > 0),
    requested_by             UUID NOT NULL,
    ppi_approver_id          UUID,
    ppi_approved_at          TIMESTAMPTZ,
    kabid_yanmed_approver_id UUID,
    kabid_yanmed_approved_at TIMESTAMPTZ,
    reason                   TEXT NOT NULL CHECK (char_length(trim(reason)) >= 10),
    consumed_at              TIMESTAMPTZ,
    expires_at               TIMESTAMPTZ NOT NULL,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (ppi_approver_id IS NULL OR ppi_approver_id <> requested_by),
    CHECK (kabid_yanmed_approver_id IS NULL OR kabid_yanmed_approver_id <> requested_by),
    CHECK (ppi_approver_id IS NULL OR kabid_yanmed_approver_id IS NULL OR ppi_approver_id <> kabid_yanmed_approver_id)
);

-- 7. General Consent PDF/A-3 & Delayed Consent Emergensi 1x24 Jam (FR-012)
CREATE TABLE core.general_consents (
    consent_id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id                UUID NOT NULL REFERENCES core.facilities(facility_id),
    patient_id                 UUID NOT NULL REFERENCES core.patients(patient_id),
    encounter_id               UUID,
    consent_mode               TEXT NOT NULL CHECK (consent_mode IN ('SIGNED_DIGITAL', 'DELAYED_EMERGENCY')),
    signer_name                TEXT,
    signer_relation            TEXT,
    signature_sha256           BYTEA,
    pdp_clause_accepted        BOOLEAN NOT NULL DEFAULT FALSE,
    satusehat_clause_accepted  BOOLEAN NOT NULL DEFAULT FALSE,
    pdf_content_sha256         BYTEA,
    archive_uri                TEXT,
    verified_by                UUID NOT NULL,
    signed_at                  TIMESTAMPTZ,
    delayed_deadline_at        TIMESTAMPTZ,
    completed_at               TIMESTAMPTZ,
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (
        (consent_mode = 'SIGNED_DIGITAL' AND signature_sha256 IS NOT NULL AND pdp_clause_accepted AND satusehat_clause_accepted AND pdf_content_sha256 IS NOT NULL)
        OR
        (consent_mode = 'DELAYED_EMERGENCY' AND delayed_deadline_at IS NOT NULL)
    )
);

CREATE OR REPLACE FUNCTION core.prevent_general_consent_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' OR TG_OP = 'TRUNCATE' THEN
        RAISE EXCEPTION 'Pelanggaran Red Line #1: General Consent tidak boleh dihapus atau di-truncate.'
            USING ERRCODE = '42501';
    END IF;
    -- Allow EMPI lineage patient_id reassignment during Merge/Unmerge
    IF current_setting('app.empi_lineage_reassign', true) = 'true'
       AND NEW.consent_id IS NOT DISTINCT FROM OLD.consent_id
       AND NEW.facility_id IS NOT DISTINCT FROM OLD.facility_id
       AND NEW.encounter_id IS NOT DISTINCT FROM OLD.encounter_id
       AND NEW.consent_mode IS NOT DISTINCT FROM OLD.consent_mode
       AND NEW.signer_name IS NOT DISTINCT FROM OLD.signer_name
       AND NEW.signer_relation IS NOT DISTINCT FROM OLD.signer_relation
       AND NEW.signature_sha256 IS NOT DISTINCT FROM OLD.signature_sha256
       AND NEW.pdp_clause_accepted IS NOT DISTINCT FROM OLD.pdp_clause_accepted
       AND NEW.satusehat_clause_accepted IS NOT DISTINCT FROM OLD.satusehat_clause_accepted
       AND NEW.pdf_content_sha256 IS NOT DISTINCT FROM OLD.pdf_content_sha256
       AND NEW.archive_uri IS NOT DISTINCT FROM OLD.archive_uri
       AND NEW.verified_by IS NOT DISTINCT FROM OLD.verified_by
       AND NEW.signed_at IS NOT DISTINCT FROM OLD.signed_at
       AND NEW.delayed_deadline_at IS NOT DISTINCT FROM OLD.delayed_deadline_at
       AND NEW.completed_at IS NOT DISTINCT FROM OLD.completed_at
       AND NEW.created_at IS NOT DISTINCT FROM OLD.created_at THEN
        RETURN NEW;
    END IF;
    -- Allow transitioning uncompleted DELAYED_EMERGENCY completed_at exactly once
    IF OLD.consent_mode = 'DELAYED_EMERGENCY'
       AND OLD.completed_at IS NULL
       AND NEW.completed_at IS NOT NULL
       AND NEW.consent_id IS NOT DISTINCT FROM OLD.consent_id
       AND NEW.facility_id IS NOT DISTINCT FROM OLD.facility_id
       AND NEW.patient_id IS NOT DISTINCT FROM OLD.patient_id
       AND NEW.encounter_id IS NOT DISTINCT FROM OLD.encounter_id
       AND NEW.consent_mode IS NOT DISTINCT FROM OLD.consent_mode
       AND NEW.signer_name IS NOT DISTINCT FROM OLD.signer_name
       AND NEW.signer_relation IS NOT DISTINCT FROM OLD.signer_relation
       AND NEW.signature_sha256 IS NOT DISTINCT FROM OLD.signature_sha256
       AND NEW.pdp_clause_accepted IS NOT DISTINCT FROM OLD.pdp_clause_accepted
       AND NEW.satusehat_clause_accepted IS NOT DISTINCT FROM OLD.satusehat_clause_accepted
       AND NEW.pdf_content_sha256 IS NOT DISTINCT FROM OLD.pdf_content_sha256
       AND NEW.archive_uri IS NOT DISTINCT FROM OLD.archive_uri
       AND NEW.verified_by IS NOT DISTINCT FROM OLD.verified_by
       AND NEW.signed_at IS NOT DISTINCT FROM OLD.signed_at
       AND NEW.delayed_deadline_at IS NOT DISTINCT FROM OLD.delayed_deadline_at
       AND NEW.created_at IS NOT DISTINCT FROM OLD.created_at THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'Pelanggaran Red Line #1: General Consent PDF/A-3 yang telah final bersifat append-only permanen.'
        USING ERRCODE = '42501';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_general_consents
    BEFORE UPDATE OR DELETE ON core.general_consents
    FOR EACH ROW EXECUTE FUNCTION core.prevent_general_consent_mutation();

CREATE TRIGGER trg_no_truncate_general_consents
    BEFORE TRUNCATE ON core.general_consents
    FOR EACH STATEMENT EXECUTE FUNCTION core.prevent_general_consent_mutation();

-- 8. Multi-Facility FORCE Row-Level Security (ADR-007)
ALTER TABLE core.empi_review_queue ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.empi_review_queue FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_empi_review_queue_facility ON core.empi_review_queue
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.empi_lineage ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.empi_lineage FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_empi_lineage_facility ON audit.empi_lineage
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE clinical.encounters ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical.encounters FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_clinical_encounters_facility ON clinical.encounters
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.doctor_schedule_slots ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.doctor_schedule_slots FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_doctor_schedule_slots_facility ON core.doctor_schedule_slots
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.antrol_bookings ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.antrol_bookings FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_antrol_bookings_facility ON core.antrol_bookings
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.antrol_task_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.antrol_task_events FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_antrol_task_events_facility ON core.antrol_task_events
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.bed_rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.bed_rooms FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_bed_rooms_facility ON core.bed_rooms
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.locations_beds ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.locations_beds FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_locations_beds_facility ON core.locations_beds
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE audit.bed_surge_overrides ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit.bed_surge_overrides FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_bed_surge_overrides_facility ON audit.bed_surge_overrides
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.bed_surge_approvals ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.bed_surge_approvals FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_bed_surge_approvals_facility ON core.bed_surge_approvals
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

ALTER TABLE core.general_consents ENABLE ROW LEVEL SECURITY;
ALTER TABLE core.general_consents FORCE ROW LEVEL SECURITY;
CREATE POLICY rls_general_consents_facility ON core.general_consents
    USING (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID)
    WITH CHECK (facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID);

-- 9. Hak Akses Runtime Non-Superuser simrs_app (tanpa DELETE; audit/event/consent append-only)
GRANT USAGE, SELECT ON SEQUENCE core.patient_no_rm_seq TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.empi_review_queue TO simrs_app;
GRANT SELECT, INSERT ON audit.empi_lineage TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON clinical.encounters TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.doctor_schedule_slots TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.antrol_bookings TO simrs_app;
GRANT SELECT, INSERT ON core.antrol_task_events TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.bed_rooms TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.locations_beds TO simrs_app;
GRANT SELECT, INSERT ON audit.bed_surge_overrides TO simrs_app;
GRANT SELECT, INSERT, UPDATE ON core.bed_surge_approvals TO simrs_app;
GRANT SELECT, INSERT, UPDATE (completed_at, patient_id) ON core.general_consents TO simrs_app;

-- 000003_empi_antrol_beds_kris.down.sql
DROP TRIGGER IF EXISTS trg_no_truncate_general_consents ON core.general_consents;
DROP TRIGGER IF EXISTS trg_immutable_general_consents ON core.general_consents;
DROP TRIGGER IF EXISTS trg_no_truncate_clinical_encounters ON clinical.encounters;
DROP TRIGGER IF EXISTS trg_immutable_clinical_encounters ON clinical.encounters;
DROP TRIGGER IF EXISTS trg_no_truncate_bed_surge_overrides ON audit.bed_surge_overrides;
DROP TRIGGER IF EXISTS trg_immutable_bed_surge_overrides ON audit.bed_surge_overrides;
DROP TRIGGER IF EXISTS trg_no_truncate_antrol_task_events ON core.antrol_task_events;
DROP TRIGGER IF EXISTS trg_immutable_antrol_task_events ON core.antrol_task_events;
DROP TRIGGER IF EXISTS trg_no_truncate_empi_lineage ON audit.empi_lineage;
DROP TRIGGER IF EXISTS trg_immutable_empi_lineage ON audit.empi_lineage;

DROP TABLE IF EXISTS core.general_consents CASCADE;
DROP TABLE IF EXISTS core.bed_surge_approvals CASCADE;
DROP TABLE IF EXISTS audit.bed_surge_overrides CASCADE;
DROP TABLE IF EXISTS core.locations_beds CASCADE;
DROP TABLE IF EXISTS core.bed_rooms CASCADE;
DROP TABLE IF EXISTS core.antrol_task_events CASCADE;
DROP TABLE IF EXISTS core.antrol_bookings CASCADE;
DROP TABLE IF EXISTS core.doctor_schedule_slots CASCADE;
DROP TABLE IF EXISTS clinical.encounters CASCADE;
DROP TABLE IF EXISTS audit.empi_lineage CASCADE;
DROP TABLE IF EXISTS core.empi_review_queue CASCADE;

DROP FUNCTION IF EXISTS core.prevent_general_consent_mutation();
DROP FUNCTION IF EXISTS clinical.prevent_encounter_immutable_mutation();
DROP FUNCTION IF EXISTS audit.prevent_p04_audit_mutation();

DROP INDEX IF EXISTS core.idx_patients_bpjs_active_uniq;
DROP INDEX IF EXISTS core.idx_patients_nik_blind_active_uniq;

ALTER TABLE core.patients
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS is_dnr,
    DROP COLUMN IF EXISTS fall_risk_high,
    DROP COLUMN IF EXISTS confirmed_allergies,
    DROP COLUMN IF EXISTS tb_bta_positif,
    DROP COLUMN IF EXISTS tb_ro_active,
    DROP COLUMN IF EXISTS airborne_precaution,
    DROP COLUMN IF EXISTS temp_photo_ref,
    DROP COLUMN IF EXISTS distinguishing_marks,
    DROP COLUMN IF EXISTS is_unknown_identity,
    DROP COLUMN IF EXISTS dinsos_letter_ref,
    DROP COLUMN IF EXISTS passport_or_kitas,
    DROP COLUMN IF EXISTS phone_last4,
    DROP COLUMN IF EXISTS mother_patient_id,
    DROP COLUMN IF EXISTS mother_name;

DROP SEQUENCE IF EXISTS core.patient_no_rm_seq;

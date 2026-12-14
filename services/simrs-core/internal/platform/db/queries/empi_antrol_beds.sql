-- name: NextNoRMSeq :one
SELECT nextval('core.patient_no_rm_seq')::bigint AS seq_val;

-- name: InsertEMPIPatient :one
INSERT INTO core.patients (
    facility_id,
    no_rm,
    nik_ciphertext,
    nik_blind_idx,
    ihs_number,
    bpjs_card_no,
    full_name,
    birth_date,
    sex,
    is_mr_x,
    is_unknown_identity,
    mother_name,
    mother_patient_id,
    phone_last4,
    passport_or_kitas,
    dinsos_letter_ref,
    distinguishing_marks,
    temp_photo_ref,
    airborne_precaution,
    tb_ro_active,
    tb_bta_positif,
    confirmed_allergies,
    fall_risk_high,
    is_dnr
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24
)
RETURNING patient_id, facility_id, no_rm, ihs_number, bpjs_card_no, full_name, birth_date, sex, merged_into_id, is_mr_x, is_unknown_identity, mother_name, mother_patient_id, phone_last4, passport_or_kitas, dinsos_letter_ref, distinguishing_marks, temp_photo_ref, airborne_precaution, tb_ro_active, tb_bta_positif, confirmed_allergies, fall_risk_high, is_dnr, created_at, updated_at;

-- name: GetPatientByID :one
SELECT patient_id, facility_id, no_rm, nik_ciphertext, nik_blind_idx, ihs_number, bpjs_card_no, full_name, birth_date, sex, merged_into_id, is_mr_x, is_unknown_identity, mother_name, mother_patient_id, phone_last4, passport_or_kitas, dinsos_letter_ref, distinguishing_marks, temp_photo_ref, airborne_precaution, tb_ro_active, tb_bta_positif, confirmed_allergies, fall_risk_high, is_dnr, created_at, updated_at
FROM core.patients
WHERE facility_id = $1
  AND patient_id = $2
LIMIT 1;

-- name: GetPatientByIDForUpdate :one
SELECT patient_id, facility_id, no_rm, nik_ciphertext, nik_blind_idx, ihs_number, bpjs_card_no, full_name, birth_date, sex, merged_into_id, is_mr_x, is_unknown_identity, mother_name, mother_patient_id, phone_last4, passport_or_kitas, dinsos_letter_ref, distinguishing_marks, temp_photo_ref, airborne_precaution, tb_ro_active, tb_bta_positif, confirmed_allergies, fall_risk_high, is_dnr, created_at, updated_at
FROM core.patients
WHERE facility_id = $1
  AND patient_id = $2
LIMIT 1
FOR UPDATE;

-- name: GetActivePatientByNIKBlindIdx :one
SELECT patient_id, facility_id, no_rm, full_name, birth_date, sex, ihs_number, bpjs_card_no, mother_name, phone_last4, airborne_precaution, tb_ro_active
FROM core.patients
WHERE facility_id = $1
  AND merged_into_id IS NULL
  AND nik_blind_idx = $2
LIMIT 1;

-- name: GetActivePatientByIHS :one
SELECT patient_id, facility_id, no_rm, full_name, birth_date, sex, ihs_number, bpjs_card_no, mother_name, phone_last4, airborne_precaution, tb_ro_active
FROM core.patients
WHERE facility_id = $1
  AND merged_into_id IS NULL
  AND ihs_number = $2
LIMIT 1;

-- name: GetActivePatientByBPJS :one
SELECT patient_id, facility_id, no_rm, full_name, birth_date, sex, ihs_number, bpjs_card_no, mother_name, phone_last4, airborne_precaution, tb_ro_active
FROM core.patients
WHERE facility_id = $1
  AND merged_into_id IS NULL
  AND bpjs_card_no = $2
LIMIT 1;

-- name: GetActivePatientByNoRM :one
SELECT patient_id, facility_id, no_rm, full_name, birth_date, sex, ihs_number, bpjs_card_no, mother_name, phone_last4, airborne_precaution, tb_ro_active
FROM core.patients
WHERE facility_id = $1
  AND merged_into_id IS NULL
  AND no_rm = $2
LIMIT 1;

-- name: ListProbabilisticCandidates :many
SELECT patient_id, facility_id, no_rm, full_name, birth_date, sex, mother_name, phone_last4, airborne_precaution, tb_ro_active
FROM core.patients
WHERE facility_id = $1
  AND merged_into_id IS NULL
  AND (
    (sqlc.arg(has_birth_date)::boolean AND birth_date = sqlc.arg(birth_date)::date)
    OR (nullif(sqlc.arg(phone_last4)::text, '') IS NOT NULL AND phone_last4 = sqlc.arg(phone_last4)::text)
    OR (
      nullif(sqlc.arg(name_prefix2)::text, '') IS NOT NULL
      AND left(lower(regexp_replace(full_name, '^(tn|ny|nn|sdr|dr|drg|by|h|hj)\.?\s+', '', 'i')), 2) = sqlc.arg(name_prefix2)::text
    )
  )
ORDER BY created_at DESC
LIMIT 2000;

-- name: InsertEMPIReviewQueue :one
INSERT INTO core.empi_review_queue (
    facility_id,
    candidate_patient_id,
    matched_patient_id,
    match_score,
    status,
    notes
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING review_id, facility_id, candidate_patient_id, matched_patient_id, match_score, status, created_at;

-- name: SetPatientMergedInto :one
UPDATE core.patients
SET merged_into_id = $3,
    updated_at = now()
WHERE facility_id = $1
  AND patient_id = $2
RETURNING patient_id, facility_id, no_rm, merged_into_id, updated_at;

-- name: InsertEMPILineage :one
INSERT INTO audit.empi_lineage (
    facility_id,
    action,
    source_patient_id,
    target_patient_id,
    actor_id,
    reason,
    reassigned_encounter_ids
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING lineage_id, facility_id, action, source_patient_id, target_patient_id, actor_id, reason, reassigned_encounter_ids, created_at;

-- name: GetLatestMergeLineageForSource :one
SELECT lineage_id, facility_id, action, source_patient_id, target_patient_id, actor_id, reason, reassigned_encounter_ids, created_at
FROM audit.empi_lineage
WHERE facility_id = $1
  AND source_patient_id = $2
  AND action = 'MERGE'
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdatePatientAirborneFlag :one
UPDATE core.patients
SET airborne_precaution = $3,
    updated_at = now()
WHERE facility_id = $1
  AND patient_id = $2
RETURNING patient_id, airborne_precaution, updated_at;

-- name: ListActiveEncountersByPatient :many
SELECT encounter_id, facility_id, patient_id, unit_id, dpjp_id, encounter_class, esi_level, airborne_precaution, tb_ro_active, bed_id, consent_id, in_discharge_lounge, status, admitted_at
FROM clinical.encounters
WHERE facility_id = $1
  AND patient_id = $2
  AND status IN ('ACTIVE', 'DISCHARGE_LOUNGE')
ORDER BY admitted_at DESC;

-- name: ListAllEncounterIDsByPatient :many
SELECT encounter_id
FROM clinical.encounters
WHERE facility_id = $1
  AND patient_id = $2
ORDER BY admitted_at DESC;

-- name: SetEMPILineageReassignContext :one
SELECT set_config('app.empi_lineage_reassign', 'true', true)::text AS configured;

-- name: ReassignEncountersByIDs :many
UPDATE clinical.encounters
SET patient_id = $3
WHERE facility_id = $1
  AND patient_id = $2
  AND encounter_id = ANY($4::uuid[])
RETURNING encounter_id;

-- name: ReassignBedsPatientByEncounterIDs :many
UPDATE core.locations_beds
SET current_patient_id = $3,
    updated_at = now()
WHERE facility_id = $1
  AND current_patient_id = $2
  AND current_encounter_id = ANY($4::uuid[])
RETURNING bed_id;

-- name: ReassignAntrolBookingsPatientByEncounterIDs :many
UPDATE core.antrol_bookings
SET patient_id = $3,
    updated_at = now()
WHERE facility_id = $1
  AND patient_id = $2
  AND encounter_id = ANY($4::uuid[])
RETURNING booking_id;

-- name: ReassignGeneralConsentsPatientByEncounterIDs :many
UPDATE core.general_consents
SET patient_id = $3
WHERE facility_id = $1
  AND patient_id = $2
  AND encounter_id = ANY($4::uuid[])
RETURNING consent_id;

-- name: CreateEncounter :one
INSERT INTO clinical.encounters (
    facility_id,
    patient_id,
    unit_id,
    dpjp_id,
    encounter_class,
    spri_number,
    esi_level,
    diagnosis_cohort,
    airborne_precaution,
    tb_ro_active,
    consent_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING encounter_id, facility_id, patient_id, unit_id, dpjp_id, encounter_class, spri_number, esi_level, diagnosis_cohort, airborne_precaution, tb_ro_active, bed_id, consent_id, in_discharge_lounge, status, admitted_at;

-- name: GetEncounterByID :one
SELECT encounter_id, facility_id, patient_id, unit_id, dpjp_id, encounter_class, spri_number, esi_level, diagnosis_cohort, airborne_precaution, tb_ro_active, bed_id, consent_id, in_discharge_lounge, status, admitted_at, discharged_at
FROM clinical.encounters
WHERE facility_id = $1
  AND encounter_id = $2
LIMIT 1;

-- name: GetEncounterByIDForUpdate :one
SELECT encounter_id, facility_id, patient_id, unit_id, dpjp_id, encounter_class, spri_number, esi_level, diagnosis_cohort, airborne_precaution, tb_ro_active, bed_id, consent_id, in_discharge_lounge, status, admitted_at, discharged_at
FROM clinical.encounters
WHERE facility_id = $1
  AND encounter_id = $2
LIMIT 1
FOR UPDATE;

-- name: UpdateEncounterStatus :one
UPDATE clinical.encounters
SET status = $3,
    discharged_at = $4
WHERE facility_id = $1
  AND encounter_id = $2
RETURNING encounter_id, status, discharged_at;

-- name: UpdateEncounterBed :one
UPDATE clinical.encounters
SET bed_id = $3,
    in_discharge_lounge = $4,
    status = $5
WHERE facility_id = $1
  AND encounter_id = $2
RETURNING encounter_id, patient_id, bed_id, in_discharge_lounge, status;

-- name: CreateScheduleSlot :one
INSERT INTO core.doctor_schedule_slots (
    facility_id,
    poly_code,
    doctor_id,
    schedule_date,
    session_code,
    quota_total,
    hfis_ref
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING slot_id, facility_id, poly_code, doctor_id, schedule_date, session_code, quota_total, quota_used, next_queue_number, status, hfis_ref, created_at, updated_at;

-- name: GetScheduleSlotForUpdate :one
SELECT slot_id, facility_id, poly_code, doctor_id, schedule_date, session_code, quota_total, quota_used, next_queue_number, status, hfis_ref, created_at, updated_at
FROM core.doctor_schedule_slots
WHERE facility_id = $1
  AND slot_id = $2
LIMIT 1
FOR UPDATE;

-- name: AdvanceScheduleSlotCounters :one
UPDATE core.doctor_schedule_slots
SET quota_used = $3,
    next_queue_number = $4,
    updated_at = now()
WHERE facility_id = $1
  AND slot_id = $2
RETURNING slot_id, quota_total, quota_used, next_queue_number, status, updated_at;

-- name: UpdateScheduleSlotStatus :one
UPDATE core.doctor_schedule_slots
SET status = $3,
    updated_at = now()
WHERE facility_id = $1
  AND slot_id = $2
RETURNING slot_id, facility_id, poly_code, doctor_id, schedule_date, session_code, status, updated_at;

-- name: InsertAntrolBooking :one
INSERT INTO core.antrol_bookings (
    facility_id,
    slot_id,
    patient_id,
    encounter_id,
    kode_booking,
    channel,
    queue_number,
    waiting_zone,
    airborne_precaution,
    has_prescription,
    biometric_method,
    biometric_exception_reason,
    biometric_supervisor_id,
    last_task_id,
    last_task_at,
    status
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
)
RETURNING booking_id, facility_id, slot_id, patient_id, encounter_id, kode_booking, channel, queue_number, waiting_zone, airborne_precaution, has_prescription, biometric_method, last_task_id, last_task_at, status, created_at, updated_at;

-- name: GetAntrolBookingByKodeForUpdate :one
SELECT booking_id, facility_id, slot_id, patient_id, encounter_id, kode_booking, channel, queue_number, waiting_zone, airborne_precaution, has_prescription, biometric_method, last_task_id, last_task_at, status, created_at, updated_at
FROM core.antrol_bookings
WHERE facility_id = $1
  AND kode_booking = $2
LIMIT 1
FOR UPDATE;

-- name: GetAntrolBookingPatientID :one
SELECT booking_id, patient_id, encounter_id
FROM core.antrol_bookings
WHERE facility_id = $1
  AND kode_booking = $2
LIMIT 1;

-- name: UpdateAntrolBookingTaskState :one
UPDATE core.antrol_bookings
SET last_task_id = $3,
    last_task_at = $4,
    status = $5,
    updated_at = now()
WHERE facility_id = $1
  AND booking_id = $2
RETURNING booking_id, kode_booking, last_task_id, last_task_at, status, updated_at;

-- name: ListActiveBookingsBySlot :many
SELECT booking_id, facility_id, slot_id, patient_id, kode_booking, channel, queue_number, status
FROM core.antrol_bookings
WHERE facility_id = $1
  AND slot_id = $2
  AND status IN ('BOOKED', 'IN_SERVICE');

-- name: MarkBookingRescheduleRequired :one
UPDATE core.antrol_bookings
SET status = 'RESCHEDULE_REQUIRED',
    updated_at = now()
WHERE facility_id = $1
  AND booking_id = $2
RETURNING booking_id, kode_booking, status;

-- name: InsertAntrolTaskEvent :one
INSERT INTO core.antrol_task_events (
    facility_id,
    booking_id,
    kode_booking,
    task_id,
    occurred_at,
    actor_id,
    outbox_event_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING task_event_id, facility_id, booking_id, kode_booking, task_id, occurred_at, actor_id, outbox_event_id, created_at;

-- name: ListAntrolTaskEventsByBooking :many
SELECT task_event_id, booking_id, kode_booking, task_id, occurred_at, actor_id, outbox_event_id, created_at
FROM core.antrol_task_events
WHERE facility_id = $1
  AND booking_id = $2
ORDER BY occurred_at ASC, task_id ASC;

-- name: CreateBedRoom :one
INSERT INTO core.bed_rooms (
    facility_id,
    ward_code,
    room_code,
    max_beds,
    is_kris_exempt,
    kris_exempt_reason,
    is_neg_pressure_iso,
    cohort_policy,
    kris_building_porosity,
    kris_ventilation_6ach,
    kris_lighting_ok,
    kris_bed_adjustable,
    kris_bedside_cabinet,
    kris_temp_20_26c,
    kris_separation_gender_age_inf,
    kris_max_4_beds,
    kris_curtain_partition,
    kris_ensuite_bathroom,
    kris_accessible_bathroom,
    kris_o2_outlet,
    neg_pressure_pa
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
)
RETURNING room_id, facility_id, ward_code, room_code, max_beds, is_kris_exempt, kris_exempt_reason, is_neg_pressure_iso, cohort_policy, kris_building_porosity, kris_ventilation_6ach, kris_lighting_ok, kris_bed_adjustable, kris_bedside_cabinet, kris_temp_20_26c, kris_separation_gender_age_inf, kris_max_4_beds, kris_curtain_partition, kris_ensuite_bathroom, kris_accessible_bathroom, kris_o2_outlet, active_sex_lock, active_age_group_lock, active_diagnosis_cohort, neg_pressure_pa, created_at, updated_at;

-- name: GetBedRoomForUpdate :one
SELECT room_id, facility_id, ward_code, room_code, max_beds, is_kris_exempt, kris_exempt_reason, is_neg_pressure_iso, cohort_policy, kris_building_porosity, kris_ventilation_6ach, kris_lighting_ok, kris_bed_adjustable, kris_bedside_cabinet, kris_temp_20_26c, kris_separation_gender_age_inf, kris_max_4_beds, kris_curtain_partition, kris_ensuite_bathroom, kris_accessible_bathroom, kris_o2_outlet, active_sex_lock, active_age_group_lock, active_diagnosis_cohort, neg_pressure_pa, created_at, updated_at
FROM core.bed_rooms
WHERE facility_id = $1
  AND room_id = $2
LIMIT 1
FOR UPDATE;

-- name: ListBedRoomsByFacility :many
SELECT room_id, facility_id, ward_code, room_code, max_beds, is_kris_exempt, kris_exempt_reason, is_neg_pressure_iso, cohort_policy, kris_building_porosity, kris_ventilation_6ach, kris_lighting_ok, kris_bed_adjustable, kris_bedside_cabinet, kris_temp_20_26c, kris_separation_gender_age_inf, kris_max_4_beds, kris_curtain_partition, kris_ensuite_bathroom, kris_accessible_bathroom, kris_o2_outlet, active_sex_lock, active_age_group_lock, active_diagnosis_cohort, neg_pressure_pa, created_at, updated_at
FROM core.bed_rooms
WHERE facility_id = $1
ORDER BY ward_code ASC, room_code ASC;

-- name: UpdateBedRoomLocks :one
UPDATE core.bed_rooms
SET active_sex_lock = $3,
    active_age_group_lock = $4,
    active_diagnosis_cohort = $5,
    updated_at = now()
WHERE facility_id = $1
  AND room_id = $2
RETURNING room_id, active_sex_lock, active_age_group_lock, active_diagnosis_cohort, updated_at;

-- name: UpdateBedRoomKRISO2AndPressure :one
UPDATE core.bed_rooms
SET kris_o2_outlet = $3,
    neg_pressure_pa = $4,
    updated_at = now()
WHERE facility_id = $1
  AND room_id = $2
RETURNING room_id, kris_o2_outlet, neg_pressure_pa, updated_at;

-- name: CreateLocationBed :one
INSERT INTO core.locations_beds (
    facility_id,
    room_id,
    ward_code,
    bed_code,
    status
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING bed_id, facility_id, room_id, ward_code, bed_code, status, decontamination_until, current_encounter_id, current_patient_id, last_occupant_was_tbro, created_at, updated_at;

-- name: GetBedByIDForUpdate :one
SELECT bed_id, facility_id, room_id, ward_code, bed_code, status, decontamination_until, current_encounter_id, current_patient_id, last_occupant_was_tbro, created_at, updated_at
FROM core.locations_beds
WHERE facility_id = $1
  AND bed_id = $2
LIMIT 1
FOR UPDATE;

-- name: GetBedCurrentPatientID :one
SELECT bed_id, current_patient_id, current_encounter_id, status
FROM core.locations_beds
WHERE facility_id = $1
  AND bed_id = $2
LIMIT 1;

-- name: ListBedsByFacility :many
SELECT bed_id, facility_id, room_id, ward_code, bed_code, status, decontamination_until, current_encounter_id, current_patient_id, last_occupant_was_tbro, created_at, updated_at
FROM core.locations_beds
WHERE facility_id = $1
ORDER BY ward_code ASC, bed_code ASC;

-- name: ListBedsInRoomForUpdate :many
SELECT bed_id, facility_id, room_id, ward_code, bed_code, status, decontamination_until, current_encounter_id, current_patient_id, last_occupant_was_tbro
FROM core.locations_beds
WHERE facility_id = $1
  AND room_id = $2
ORDER BY bed_code ASC
FOR UPDATE;

-- name: ListOccupiedPatientsInRoom :many
SELECT b.bed_id, p.patient_id, p.sex, p.birth_date, p.tb_ro_active, p.tb_bta_positif, p.airborne_precaution
FROM core.locations_beds b
JOIN core.patients p ON p.patient_id = b.current_patient_id AND p.facility_id = b.facility_id
WHERE b.facility_id = $1
  AND b.room_id = $2
  AND b.status IN ('RESERVED', 'OCCUPIED');

-- name: UpdateBedAllocationState :one
UPDATE core.locations_beds
SET status = $3,
    decontamination_until = $4,
    current_encounter_id = $5,
    current_patient_id = $6,
    last_occupant_was_tbro = $7,
    updated_at = now()
WHERE facility_id = $1
  AND bed_id = $2
RETURNING bed_id, facility_id, room_id, ward_code, bed_code, status, decontamination_until, current_encounter_id, current_patient_id, last_occupant_was_tbro, updated_at;

-- name: CreateBedSurgeApproval :one
INSERT INTO core.bed_surge_approvals (
    facility_id,
    room_id,
    patient_id,
    diagnosis_cohort,
    requested_by,
    reason,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING approval_id, facility_id, room_id, patient_id, diagnosis_cohort, requested_by, ppi_approver_id, ppi_approved_at, kabid_yanmed_approver_id, kabid_yanmed_approved_at, reason, consumed_at, expires_at, created_at;

-- name: GetBedSurgeApprovalForUpdate :one
SELECT approval_id, facility_id, room_id, patient_id, diagnosis_cohort, requested_by, ppi_approver_id, ppi_approved_at, kabid_yanmed_approver_id, kabid_yanmed_approved_at, reason, consumed_at, expires_at, created_at
FROM core.bed_surge_approvals
WHERE facility_id = $1
  AND approval_id = $2
LIMIT 1
FOR UPDATE;

-- name: ApproveBedSurgePPI :one
UPDATE core.bed_surge_approvals
SET ppi_approver_id = $3,
    ppi_approved_at = $4
WHERE facility_id = $1
  AND approval_id = $2
  AND ppi_approver_id IS NULL
RETURNING approval_id, facility_id, room_id, patient_id, diagnosis_cohort, requested_by, ppi_approver_id, ppi_approved_at, kabid_yanmed_approver_id, kabid_yanmed_approved_at, reason, consumed_at, expires_at, created_at;

-- name: ApproveBedSurgeKabidYanmed :one
UPDATE core.bed_surge_approvals
SET kabid_yanmed_approver_id = $3,
    kabid_yanmed_approved_at = $4
WHERE facility_id = $1
  AND approval_id = $2
  AND kabid_yanmed_approver_id IS NULL
RETURNING approval_id, facility_id, room_id, patient_id, diagnosis_cohort, requested_by, ppi_approver_id, ppi_approved_at, kabid_yanmed_approver_id, kabid_yanmed_approved_at, reason, consumed_at, expires_at, created_at;

-- name: ConsumeBedSurgeApproval :one
UPDATE core.bed_surge_approvals
SET consumed_at = $3
WHERE facility_id = $1
  AND approval_id = $2
  AND consumed_at IS NULL
RETURNING approval_id, consumed_at;

-- name: InsertBedSurgeOverride :one
INSERT INTO audit.bed_surge_overrides (
    facility_id,
    room_id,
    bed_id,
    patient_id,
    diagnosis_cohort,
    requested_by,
    ppi_approver_id,
    kabid_yanmed_approver_id,
    reason
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING override_id, facility_id, room_id, bed_id, patient_id, created_at;

-- name: InsertGeneralConsent :one
INSERT INTO core.general_consents (
    facility_id,
    patient_id,
    encounter_id,
    consent_mode,
    signer_name,
    signer_relation,
    signature_sha256,
    pdp_clause_accepted,
    satusehat_clause_accepted,
    pdf_content_sha256,
    archive_uri,
    verified_by,
    signed_at,
    delayed_deadline_at,
    completed_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING consent_id, facility_id, patient_id, encounter_id, consent_mode, pdp_clause_accepted, satusehat_clause_accepted, pdf_content_sha256, archive_uri, verified_by, signed_at, delayed_deadline_at, completed_at, created_at;

-- name: GetGeneralConsentByID :one
SELECT consent_id, facility_id, patient_id, encounter_id, consent_mode, signer_name, signer_relation, pdp_clause_accepted, satusehat_clause_accepted, pdf_content_sha256, archive_uri, verified_by, signed_at, delayed_deadline_at, completed_at, created_at
FROM core.general_consents
WHERE facility_id = $1
  AND consent_id = $2
LIMIT 1;

-- name: GetLatestGeneralConsentByPatient :one
SELECT consent_id, facility_id, patient_id, encounter_id, consent_mode, signer_name, signer_relation, pdp_clause_accepted, satusehat_clause_accepted, pdf_content_sha256, archive_uri, verified_by, signed_at, delayed_deadline_at, completed_at, created_at
FROM core.general_consents
WHERE facility_id = $1
  AND patient_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: MarkEncounterConsent :one
UPDATE clinical.encounters
SET consent_id = $3
WHERE facility_id = $1
  AND encounter_id = $2
  AND patient_id = $4
RETURNING encounter_id, consent_id;

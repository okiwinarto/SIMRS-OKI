-- name: UpsertPractitionerCredential :one
INSERT INTO core.practitioner_credentials (
    facility_id,
    practitioner_id,
    str_number,
    str_valid_until,
    sip_number,
    sip_valid_until,
    rkk_spk_doc_id,
    rkk_valid_until,
    grace_period_until,
    grace_approved_by,
    is_radiator_ppr,
    is_active
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (facility_id, practitioner_id) DO UPDATE SET
    str_number = EXCLUDED.str_number,
    str_valid_until = EXCLUDED.str_valid_until,
    sip_number = EXCLUDED.sip_number,
    sip_valid_until = EXCLUDED.sip_valid_until,
    rkk_spk_doc_id = EXCLUDED.rkk_spk_doc_id,
    rkk_valid_until = EXCLUDED.rkk_valid_until,
    grace_period_until = EXCLUDED.grace_period_until,
    grace_approved_by = EXCLUDED.grace_approved_by,
    is_radiator_ppr = EXCLUDED.is_radiator_ppr,
    is_active = EXCLUDED.is_active,
    updated_at = now()
RETURNING credential_id, facility_id, practitioner_id, str_number, str_valid_until, sip_number, sip_valid_until, rkk_spk_doc_id, rkk_valid_until, grace_period_until, grace_approved_by, is_radiator_ppr, is_active, created_at, updated_at;

-- name: GetPractitionerCredential :one
SELECT credential_id, facility_id, practitioner_id, str_number, str_valid_until, sip_number, sip_valid_until, rkk_spk_doc_id, rkk_valid_until, grace_period_until, grace_approved_by, is_radiator_ppr, is_active, created_at, updated_at
FROM core.practitioner_credentials
WHERE facility_id = $1
  AND practitioner_id = $2
LIMIT 1;

-- name: InsertBTGEvent :one
INSERT INTO audit.btg_events (
    facility_id,
    actor_id,
    patient_id,
    reason_code,
    reason_detail,
    step_up_acr,
    step_up_amr,
    granted_minutes,
    expires_at,
    dpo_alert_event_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING btg_id, facility_id, actor_id, patient_id, reason_code, granted_minutes, expires_at, dpo_alert_event_id, created_at;

-- name: GetActiveBTGEvent :one
SELECT e.btg_id, e.facility_id, e.actor_id, e.patient_id, e.reason_code, e.reason_detail, e.step_up_acr, e.step_up_amr, e.granted_minutes, e.expires_at, e.dpo_alert_event_id, e.created_at
FROM audit.btg_events e
WHERE e.btg_id = $1
  AND e.facility_id = $2
  AND e.actor_id = $3
  AND e.patient_id = $4
  AND e.expires_at > $5
  AND NOT EXISTS (
    SELECT 1
    FROM audit.btg_revocations r
    WHERE r.facility_id = e.facility_id
      AND r.btg_id = e.btg_id
  )
LIMIT 1;

-- name: InsertBTGRevocation :one
INSERT INTO audit.btg_revocations (
    facility_id,
    btg_id,
    revoked_by,
    reason
) VALUES (
    $1, $2, $3, $4
)
RETURNING revocation_id, facility_id, btg_id, revoked_by, reason, created_at;

-- name: InsertBTGDPOReview :one
INSERT INTO audit.btg_dpo_reviews (
    facility_id,
    btg_id,
    dpo_actor_id,
    verdict,
    notes
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING review_id, facility_id, btg_id, dpo_actor_id, verdict, reviewed_at, created_at;

-- name: InsertSecurityViolation :one
INSERT INTO audit.security_violations (
    facility_id,
    actor_id,
    violation_code,
    resource_path,
    http_method,
    detail_sanitized,
    correlation_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING violation_id, facility_id, actor_id, violation_code, created_at;

-- name: InsertOutboxEvent :one
INSERT INTO interop_outbox.outbox_events (
    facility_id,
    aggregate_type,
    aggregate_id,
    event_type,
    payload_jsonb
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING event_id, facility_id, aggregate_type, aggregate_id, event_type, status, created_at;

-- name: GetBTGEventByID :one
SELECT btg_id, facility_id, actor_id, patient_id, reason_code, granted_minutes, expires_at, created_at
FROM audit.btg_events
WHERE facility_id = $1
  AND btg_id = $2
LIMIT 1;

-- name: UpsertPatientAccessPolicy :one
INSERT INTO clinical.patient_access_policies (
    facility_id,
    patient_id,
    primary_unit_id,
    care_team_unit_ids,
    ds4p_sensitivity
) VALUES (
    $1, $2, $3, $4, $5
)
ON CONFLICT (facility_id, patient_id) DO UPDATE SET
    primary_unit_id = EXCLUDED.primary_unit_id,
    care_team_unit_ids = EXCLUDED.care_team_unit_ids,
    ds4p_sensitivity = EXCLUDED.ds4p_sensitivity,
    updated_at = now()
RETURNING policy_id, facility_id, patient_id, primary_unit_id, care_team_unit_ids, ds4p_sensitivity, updated_at;

-- name: GetPatientAccessPolicy :one
SELECT policy_id, facility_id, patient_id, primary_unit_id, care_team_unit_ids, ds4p_sensitivity, updated_at
FROM clinical.patient_access_policies
WHERE facility_id = $1
  AND patient_id = $2
LIMIT 1;

-- name: InsertDPJPCoSignApproval :one
INSERT INTO clinical.dpjp_cosign_approvals (
    facility_id,
    patient_id,
    ppds_actor_id,
    dpjp_actor_id,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING approval_id, facility_id, patient_id, ppds_actor_id, dpjp_actor_id, expires_at, created_at;

-- name: HasValidDPJPCoSignApproval :one
SELECT EXISTS (
    SELECT 1
    FROM clinical.dpjp_cosign_approvals
    WHERE approval_id = $1
      AND facility_id = $2
      AND patient_id = $3
      AND ppds_actor_id = $4
      AND expires_at > $5
) AS approved;

-- name: CreateFacility :one
INSERT INTO core.facilities (
    code_kemenkes,
    code_bpjs_ppk,
    name,
    config_jsonb
) VALUES (
    $1, $2, $3, $4
)
RETURNING facility_id, code_kemenkes, code_bpjs_ppk, name, config_jsonb, created_at;

-- name: GetFacilityByID :one
SELECT facility_id, code_kemenkes, code_bpjs_ppk, name, config_jsonb, created_at
FROM core.facilities
WHERE facility_id = $1;

-- name: CreatePatient :one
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
    is_mr_x
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING patient_id, facility_id, no_rm, full_name, birth_date, sex, is_mr_x, created_at;

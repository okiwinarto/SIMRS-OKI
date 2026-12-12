-- name: InsertClinicalDocumentVersion :one
INSERT INTO clinical.clinical_document_versions (
    facility_id,
    unit_id,
    document_group_id,
    version_number,
    supersedes_version_id,
    patient_id,
    encounter_id,
    doc_type,
    schema_ref,
    content_jsonb,
    status,
    amendment_reason,
    author_id,
    co_signed_by_dpjp_id,
    signed_by_id,
    signed_at,
    tte_bsre_ref,
    archive_s3_uri,
    content_sha256
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
)
RETURNING version_id, facility_id, unit_id, document_group_id, version_number, status, version, created_at;

-- name: ListVisibleClinicalDocumentVersions :many
SELECT version_id, facility_id, unit_id, document_group_id, version_number, patient_id, encounter_id, doc_type, status, content_jsonb, version, created_at
FROM clinical.clinical_document_versions
ORDER BY created_at DESC;

-- name: UpdateDraftClinicalDocumentContent :execrows
UPDATE clinical.clinical_document_versions
SET content_jsonb = $3,
    content_sha256 = $4,
    version = version + 1
WHERE version_id = $1
  AND version = $2;

-- name: DeleteClinicalDocumentVersionForTest :exec
DELETE FROM clinical.clinical_document_versions
WHERE version_id = $1;

-- 000001_core_rls_foundation.down.sql
DROP POLICY IF EXISTS rls_ledger_facility ON audit.claim_optimization_ledger;
DROP POLICY IF EXISTS rls_outbox_facility ON interop_outbox.outbox_events;
DROP POLICY IF EXISTS rls_facility_and_care_relation ON clinical.clinical_document_versions;
DROP POLICY IF EXISTS rls_patients_facility ON core.patients;

DROP TRIGGER IF EXISTS trg_immutable_claim_ledger ON audit.claim_optimization_ledger;
DROP FUNCTION IF EXISTS audit.prevent_ledger_mutation();
DROP TRIGGER IF EXISTS trg_immutable_clinical_docs ON clinical.clinical_document_versions;
DROP FUNCTION IF EXISTS clinical.prevent_final_rme_mutation();

DROP TABLE IF EXISTS audit.claim_optimization_ledger CASCADE;
DROP TABLE IF EXISTS interop_outbox.outbox_events CASCADE;
DROP TABLE IF EXISTS clinical.clinical_document_versions CASCADE;
DROP TABLE IF EXISTS core.patients CASCADE;
DROP TABLE IF EXISTS core.facilities CASCADE;

DROP SCHEMA IF EXISTS audit CASCADE;
DROP SCHEMA IF EXISTS interop_outbox CASCADE;
DROP SCHEMA IF EXISTS clinical CASCADE;
DROP SCHEMA IF EXISTS core CASCADE;

-- 000002_iam_btg_credentials.down.sql
DROP TRIGGER IF EXISTS trg_immutable_security_violations ON audit.security_violations;
DROP TRIGGER IF EXISTS trg_immutable_btg_dpo_reviews ON audit.btg_dpo_reviews;
DROP TRIGGER IF EXISTS trg_immutable_btg_revocations ON audit.btg_revocations;
DROP TRIGGER IF EXISTS trg_immutable_btg_events ON audit.btg_events;

DROP TABLE IF EXISTS audit.security_violations CASCADE;
DROP TABLE IF EXISTS audit.btg_dpo_reviews CASCADE;
DROP TABLE IF EXISTS audit.btg_revocations CASCADE;
DROP TABLE IF EXISTS audit.btg_events CASCADE;
DROP TABLE IF EXISTS core.practitioner_credentials CASCADE;

DROP FUNCTION IF EXISTS audit.prevent_iam_audit_mutation();

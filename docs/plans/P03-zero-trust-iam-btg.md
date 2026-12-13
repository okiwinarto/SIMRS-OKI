# P03 — Zero Trust IAM (`Keycloak 26.8.2`), FIDO2/NFC Step-Up, `Cerbos` DS4P (`N`/`R`/`V`), Break-the-Glass & `STR/SIP/RKK/PPR` Credential Gate Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun fondasi *Zero Trust Identity & Access Management (IAM)* pada `services/simrs-core`, mencakup verifikasi token OIDC/JWKS (`Keycloak 26.8.2`), *Step-Up MFA* (`FIDO2/NFC`), Policy Decision Point 4 dimensi (*RBAC + ABAC + ReBAC CareTeam + FHIR DS4P `N`/`R`/`V`*) dengan kebijakan deklaratif `Cerbos`, penguncian peran `READ_ONLY_CLAIM_EVIDENCE`, alur darurat *Break-the-Glass* (BTG) bertoken `30–60` menit + alert transaksional DPO/Kepala RM/Wazuh, serta *Credential Access Gate* waktu nyata untuk `STR`/`SIP`/`RKK`/`SPK`/`PPR`.

**Architecture:** `services/simrs-core/internal/modules/core/iam` memisahkan verifikasi kriptografis OIDC (`JWKSKeyProvider` + `OIDCVerifier` dengan whitelist `RS256`/`ES256`), PDP fail-closed (`CerbosHTTPClient` dengan paritas `LocalPolicyEngine`), `CredentialGate`, dan `BTGService` yang menulis atomik `audit.btg_events` + `interop_outbox.outbox_events` via `WithTenantTx` PostgreSQL 18 `FORCE RLS`.

**Tech Stack:** `Go 1.27.5`, `github.com/golang-jwt/jwt/v5@v5.4.0`, `chi/v5`, `sqlc`, `pgx/v5`, `PostgreSQL 18` (`FORCE RLS` + partisi + trigger `SQLSTATE 42501`), `Keycloak 26.8.2`, `Cerbos`.

**Spec:** [`docs/product/FRD.md`](../product/FRD.md) (`FR-022`, `FR-032`, `FR-120`), [`docs/governance/SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) §6, [`docs/architecture/DATA-MODEL.md`](../architecture/DATA-MODEL.md) §3.1, [`docs/architecture/API-SPEC.md`](../architecture/API-SPEC.md) §A.1, [`AGENTS.md`](../../AGENTS.md).

## Global Constraints

- **Keamanan JWT & BOLA Multi-Fasilitas:** Hanya mengizinkan `RS256` & `ES256` (*anti `alg=none` & `HS256` confusion*). Header `X-Facility-Id` wajib menjadi anggota klaim `facility_ids` token; mismatch langsung ditolak `HTTP 403` + pencatatan ke `audit.security_violations`.
- **FHIR DS4P & Isolasi Peran Casemix (`RL-07` & `RL-15`):** Data berlabel `R` (*Restricted*: TB-RO/Psikiatri/Visum) atau `V` (*Very Restricted*: HIV/IMS/Pejabat Publik) ditolak tanpa clearance DS4P atau BTG aktif. Peran `READ_ONLY_CLAIM_EVIDENCE` diizinkan membaca bukti episode (`N`/`R`), namun diblokir `HTTP 403` + `audit.security_violations` bila mencoba mutasi klinis.
- **Credential Gate Real-Time (`RL-09` & `RL-14`):** Eksekusi klinis (`CPOE_ORDER`, `PRESCRIBE_NARCOTIC`, `SIGN_TTE`, `SURGERY_EXECUTE`, `RADIATION_OPERATE`) diblokir segera bila `STR`/`SIP`/`RKK` kedaluwarsa atau nonaktif (kecuali *grace period* berbatas dengan `grace_approved_by` Direktur), serta mewajibkan `is_radiator_ppr = TRUE` untuk operasi radiasi. Peserta didik `PPDS_RESIDEN` diblokir tanpa `co_signed_by_dpjp_id`.
- **Break-the-Glass Imutabel (`FR-022` & §6.4):** Wajib lulus `ValidateStepUp` (`acr = urn:simrs:acr:fido2-stepup`, `amr` hardware/NFC/OTP, umur autentikasi $\le 5$ menit), `reason_code` sah, `reason_detail` minimal 20 karakter bermakna, serta durasi `30–60` menit untuk tepat 1 `patient_id` dan 1 `facility_id` dengan alert transaksional bebas PII ke `DPO_PPDP`, `KEPALA_RM`, & `WAZUH_SIEM`.

## Review Focus

1. **Algorithm Confusion & Facility BOLA:** Pastikan `alg=none`/`HS256` dan akses lintas `facility_id` ditolak di layer middleware sebelum menyentuh handler/DB.
2. **Fail-Closed PDP & DS4P Leak:** Pastikan `CerbosHTTPClient` memblokir (*DENY*) bila server Cerbos unreachable/5xx dan `BTG` satu pasien tidak bocor ke pasien lain.
3. **Imutabilitas Audit & Atomisitas Outbox BTG:** Pastikan `audit.btg_events`, `audit.btg_revocations`, `audit.btg_dpo_reviews`, dan `audit.security_violations` memicu `SQLSTATE 42501` pada `UPDATE`/`DELETE` serta alert Outbox tercatat dalam transaksi yang sama.

---

### Task 1: Migrasi `000002_iam_btg_credentials`, Kueri `sqlc`, & Uji Live PostgreSQL 18

- [ ] **Step 1:** Buat `services/simrs-core/migrations/000002_iam_btg_credentials.{up,down}.sql` untuk tabel `core.practitioner_credentials`, `audit.btg_events`, `audit.btg_revocations`, `audit.btg_dpo_reviews`, dan `audit.security_violations` beserta partisi, `FORCE ROW LEVEL SECURITY`, trigger imutabilitas `42501`, serta hak akses minimal `simrs_app`.
- [ ] **Step 2:** Buat kueri `sqlc` di `services/simrs-core/internal/platform/db/queries/iam_credentials_btg.sql` (`UpsertPractitionerCredential`, `GetPractitionerCredential`, `InsertBTGEvent`, `GetActiveBTGEvent`, `InsertBTGRevocation`, `InsertBTGDPOReview`, `InsertSecurityViolation`, `InsertOutboxEvent`) dan jalankan `sqlc generate`.
- [ ] **Step 3:** Tulis uji invarian SQL & live PostgreSQL 18 di `services/simrs-core/internal/platform/db/iam_foundation_integration_test.go`, terapkan migrasi ke `simrs_dev`, verifikasi PASS, lalu commit.

### Task 2: Verifikator OIDC/JWKS (`Keycloak 26.8.2`), Step-Up MFA & Konfigurasi Realm

- [ ] **Step 1:** Tambahkan `github.com/golang-jwt/jwt/v5@v5.4.0` dan siapkan konfigurasi deklaratif realm `deploy/keycloak/rsd-sidawangi-realm.json` (PKCE `S256`, WebAuthn/NFC LoA, idle timeout `180s`, role & protocol mapper bebas secret keras).
- [ ] **Step 2:** Tulis TDD `oidc_test.go`, lalu implementasikan `Principal`, `JWKSKeyProvider`, `OIDCVerifier` (`RS256`/`ES256`), `OIDCAuthMiddleware`, dan `ValidateStepUp` di `services/simrs-core/internal/modules/core/iam/{principal,oidc}.go`.
- [ ] **Step 3:** Verifikasi unit test & `golangci-lint`, lalu commit.

### Task 3: Kebijakan `Cerbos` & PDP 4 Dimensi (`RBAC` + `ABAC` + `ReBAC` + `DS4P`)

- [ ] **Step 1:** Buat 5 berkas kebijakan deklaratif YAML pada `cerbos/policies/` (`derived_roles_simrs.yaml`, `clinical_record.yaml`, `clinical_order.yaml`, `claim_workbench.yaml`, `break_the_glass.yaml`).
- [ ] **Step 2:** Tulis TDD `pdp_test.go` (8 skenario wajib termasuk uji negatif BOLA, DS4P `R`/`V`, `READ_ONLY_CLAIM_EVIDENCE`, Co-Sign PPDS, fail-closed Cerbos HTTP, dan parsing YAML) lalu implementasikan `pdp.go` & `cerbos_client.go`.
- [ ] **Step 3:** Verifikasi unit test & `golangci-lint`, lalu commit.

### Task 4: Real-Time `STR/SIP/RKK/PPR` Credential Access Gate (`Red Line #9` & `#14`)

- [ ] **Step 1:** Tulis TDD `credential_gate_test.go` menguji penolakan real-time STR/SIP/RKK kedaluwarsa, dukungan *grace period* bertanda tangan Direktur, kewajiban `is_radiator_ppr`, bypass baca `CLINICAL_READ`, serta pencatatan `audit.security_violations`.
- [ ] **Step 2:** Implementasikan `services/simrs-core/internal/modules/core/iam/credential_gate.go` berikut `PGCredentialStore` memakai `WithTenantTx` + `sqlcgen`.
- [ ] **Step 3:** Verifikasi unit test & `golangci-lint`, lalu commit.

### Task 5: Service *Break-the-Glass* (BTG) + Alert Outbox DPO/Wazuh, Routing HTTP & Review Keamanan

- [ ] **Step 1:** Implementasikan `btg_service.go` (`Activate` + `ValidateActiveGrant`), `http_handlers.go`, dan sambungkan di `services/simrs-core/cmd/server/main.go`.
- [ ] **Step 2:** Tulis pengujian end-to-end & live PostgreSQL 18 (`iam_integration_test.go`) memverifikasi seluruh alur `401`/`403` BOLA, DS4P, `READ_ONLY_CLAIM_EVIDENCE`, Credential Gate, dan siklus penuh BTG + alert Outbox.
- [ ] **Step 3:** Jalankan penuh `sqlc generate`, `go test ./... -v -count=1` (live PG 18, 0 FAIL, 0 SKIP), `go build ./...`, `golangci-lint`, dan `govulncheck`, lakukan review keamanan independen via subagent, perbaiki temuan bila ada, dan commit bersih pada `feat/p03-zero-trust-iam-btg`.

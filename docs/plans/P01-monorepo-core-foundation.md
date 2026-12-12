# P01 — Monorepo Workspace, Local Dev Sandbox, PostgreSQL 18 RLS & Extension SPI Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun fondasi monorepo `simrs-sidawangi`, *local dev sandbox* Docker, skema dasar PostgreSQL 18 dengan *Row-Level Security* (`facility_id` sejak Hari ke-1) & trigger imutabilitas RME (Red Line #1), paket platform Go (`WithTenantTx`, RFC 9457, `X-Context-Patient-Id` `409`, `Idempotency-Key`, *PII scrubber*), serta *Extension SPI + Flipt* yang mengunci seluruh 29 modul `mod_*` berstatus *dormant* `OFF`.

**Architecture:** Arsitektur *Hybrid Modular Monolith* (`Go 1.27.5`, `chi`, `sqlc`, `pgx/v5`) dengan batas *Bounded Context* yang dijaga linter `depguard`, lapisan akses DB wajib lewat `WithTenantTx` (`set_config(..., true)` + role non-superuser `simrs_app`), serta registrasi plugin modul via `ModuleContractRegistry` terhubung OpenFeature/Flipt.

**Tech Stack:** Go `1.27.x` (`chi/v5`, `pgx/v5`, `sqlc`, `golangci-lint`, `govulncheck`), Node/pnpm workspace, PostgreSQL `18` (`timescaledb` + `pgvector`), Valkey `9.2`, NATS JetStream `2.15`, Typesense `30.2`, OpenBao `2.7` (dev), Keycloak `26.8` (dev), Flipt `1.62`.

**Spec:** [`AGENTS.md`](../../AGENTS.md), [`ARCHITECTURE.md`](../../ARCHITECTURE.md), [`docs/architecture/TDD.md`](../architecture/TDD.md), [`docs/architecture/DATA-MODEL.md`](../architecture/DATA-MODEL.md), [`docs/architecture/API-SPEC.md`](../architecture/API-SPEC.md), [`docs/governance/SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md).

## Global Constraints

- **Primary Key & Waktu:** Seluruh tabel transaksional/entitas wajib memakai `UUIDv7` (`DEFAULT uuidv7()`) dan `TIMESTAMPTZ` tersimpan dalam UTC.
- **Multi-Facility Ready (`ADR-007`):** Seluruh tabel tenant/klinis wajib memiliki kolom `facility_id UUID NOT NULL` dengan `ENABLE ROW LEVEL SECURITY` serta `FORCE ROW LEVEL SECURITY`.
- **Anti-Mutasi RME Final (`Red Line #1` / `PMK 24/2022`):** Catatan RME berstatus `SIGNED_FINAL`, `AMENDED`, `ENTERED_IN_ERROR`, atau `LEGACY_IMPORTED_FINAL` wajib ditolak oleh trigger DB dengan `SQLSTATE '42501'` bila disentuh `UPDATE` atau `DELETE`.
- **SQL & Boundary Rules:** Dilarang keras merangkai string SQL manual (`sqlc` + `pgx/v5` wajib); dilarang `JOIN` atau import langsung antar `internal/modules/*`.
- **API Safety Contracts (`TDD.md` §5.1):** Error HTTP wajib format RFC 9457 (`application/problem+json`) bebas *stack trace*/SQL/PII; header `X-Context-Patient-Id` yang tidak cocok mengembalikan `HTTP 409 Conflict`; `Idempotency-Key` dengan payload berbeda mengembalikan `HTTP 422 Unprocessable Entity` dan yang sedang diproses `HTTP 409 Conflict`.
- **Dormant Lock (`ADR-005`):** Seluruh 29 modul `mod_*` wajib berstatus `OFF` secara default pada konfigurasi Flipt dan mengembalikan `HTTP 403 Forbidden` bila diakses saat flag `OFF` atau prasyarat izin kosong.
- **Zero Secrets / Zero PHI:** Nol kredensial produksi, `.env` asli, atau data pasien nyata pada repositori, skrip uji, maupun log (`pii_scrub`).

## Review Focus

1. **Kebocoran Konteks RLS di Connection Pool:** Jika `WithTenantTx` lupa parameter `is_local = true` pada `set_config`, pool koneksi `pgxpool` akan mewariskan `app.facility_id` ke permintaan tenant lain -> **dipaku oleh `TestWithTenantTxDoesNotLeakAcrossPooledConns` di Task 4**.
2. **Role Superuser Melewati Kebijakan RLS:** Pengujian menggunakan akun superuser akan membuat kebijakan RLS tampak lolos palsu; suite DB wajib memakai role non-superuser `simrs_app NOBYPASSRLS` dan `FORCE ROW LEVEL SECURITY` -> **dipaku oleh `TestRLSFacilityIsolation` di Task 3**.
3. **Replay `Idempotency-Key` dengan Payload Dimodifikasi:** Mengirim kunci idempoten sama dengan body berbeda dapat menimpa mutasi atau memutar respons salah jika SHA-256 tidak diperiksa -> **dipaku oleh `TestIdempotencyMiddlewareConflictAndHashMismatch` (`422` & `409`) di Task 4**.
4. **Mutasi Silang Tab Tanpa Cek `X-Context-Patient-Id`:** Permintaan mutasi ke `/patients/{patient_id}/...` saat header tab mengikat pasien lain harus ditolak `HTTP 409` berformat RFC 9457 -> **dipaku oleh `TestPatientContextGuardMismatchReturns409` di Task 4**.
5. **Akses Tak Sengaja ke Modul *Dormant* `mod_*`:** Rute modul ekspansi (`mod_radiotherapy`, `mod_mcu`) yang terdaftar di router tanpa penjaga Flipt + *Capability Gate* bisa aktif prematur -> **dipaku oleh `TestDormantModuleBlockedWhenFlagOffOrNoLicense` (`HTTP 403`) di Task 5**.

---

### Task 1: Monorepo Workspace & Static Linter Guardrails

**Files:**
- Create: `scripts/check-toolchain.ps1`
- Create: `go.work`
- Create: `pnpm-workspace.yaml`
- Create: `services/simrs-core/go.mod`
- Create: `services/simrs-core/sqlc.yaml`
- Create: `.golangci.yml`
- Create: `services/simrs-core/internal/modules/clinical/boundary_placeholder_test.go` *(atau langsung dir struktur paket `internal/modules/{core,clinical,billing,casemix}`)*

**Interfaces:**
- Produces: Kontrak workspace Go (`services/simrs-core`), konfigurasi `sqlc` (`v2`, output ke `internal/platform/db/sqlcgen`), workspace pnpm (`apps/*`, `packages/*`), serta aturan `.golangci.yml` `depguard` yang menolak import silang antar `internal/modules/<ctxA>` ke `internal/modules/<ctxB>/repository`.

- [ ] **Step 1: Verifikasi dan instal *toolchain* host lokal (`Go`, `Node/pnpm`, `sqlc`, `golangci-lint`, `govulncheck`, `Docker`)**

Buat `scripts/check-toolchain.ps1` yang memeriksa keberadaan dan versi minimum stabil (`go` >= `1.27`, `node` >= `22`, `pnpm` >= `10`, `docker`, `sqlc`, `golangci-lint`, `govulncheck`) dan keluar dengan kode non-nol bila ada yang hilang. Cek versi rilis stabil terbaru tiap alat sebelum memasang yang belum tersedia di Windows.

- [ ] **Step 2: Jalankan `scripts/check-toolchain.ps1` dan pastikan gagal sebelum *toolchain* lengkap atau workspace belum siap**

Run: `powershell -File scripts/check-toolchain.ps1`
Expected: Setelah semua alat terpasang, keluar dengan kode `0`; sebelum modul Go dibuat, `go work sync` belum bisa jalan.

- [ ] **Step 3: Tulis konfigurasi workspace & batas *Bounded Context***

Buat:
- `go.work` (Go `1.27.x`, mengarah ke `./services/simrs-core`)
- `pnpm-workspace.yaml` (`packages: ['apps/*', 'packages/*']`)
- `services/simrs-core/go.mod` (`module github.com/rsd-sidawangi/simrs-core`) dan tambahkan dependensi stabil terbaru: `github.com/go-chi/chi/v5`, `github.com/jackc/pgx/v5`, `github.com/stretchr/testify`
- `services/simrs-core/sqlc.yaml` (`version: "2"`, engine `postgresql`, `sql_package: "pgx/v5"`, `emit_json_tags: true`, `emit_interface: true`)
- `.golangci.yml` mengaktifkan `errcheck`, `govet`, `staticcheck`, `gosec`, dan `depguard` (aturan keras: paket di `internal/modules/billing/...` dilarang mengimpor `internal/modules/clinical/...` kecuali subpaket `.../contract`)

- [ ] **Step 4: Tulis test batas *Bounded Context* (uji negatif linter) & verifikasi linter menolaknya, lalu rapikan paket kosong**

Buat uji sementara atau fixture linter di paket uji terpisah `billing` mengimpor `clinical/internal` -> jalankan `golangci-lint run ./...` dan pastikan `depguard` **GAGAL** dengan pesan pelanggaran boundary -> hapus import terlarang, biarkan hanya paket valid + kontrak domain -> jalankan ulang `golangci-lint run ./...`.
Expected: `0 issues`.

- [ ] **Step 5: Commit**

```powershell
git add scripts/check-toolchain.ps1 go.work pnpm-workspace.yaml services/simrs-core/go.mod services/simrs-core/go.sum services/simrs-core/sqlc.yaml .golangci.yml
git commit -m "chore(workspace): initialize monorepo workspace, sqlc, and bounded-context linter"
```

---

### Task 2: Isolasi Lingkungan (`deploy/environments/{dev,staging,prod-single}/`) & Local Dev Sandbox Stack

**Files:**
- Create: `deploy/environments/dev/docker-compose.yml`
- Create: `deploy/environments/dev/flipt/features.yml`
- Create: `deploy/environments/dev/postgres/init-extensions.sql`
- Create: `deploy/environments/staging/docker-compose.yml` *(templat UAT/Sandbox resmi terpisah DB & OpenBao)*
- Create: `deploy/environments/prod-single/docker-compose.yml` *(profil 1-server eksisting tanpa Ceph; hanya port `443` terbuka keluar, DB/Valkey/NATS/OpenBao/E-Klaim di internal bridge/loopback)*
- Create: `scripts/dev-healthcheck.ps1`

**Interfaces:**
- Produces: Lingkungan `development` terisolasi di `127.0.0.1` (`postgres:5432` dengan `timescaledb` + `vector`, `valkey:6379`, `nats:4222/8222` `--js`, `typesense:8108`, `openbao:8200` dev, `keycloak:8080`, `flipt:8081` dengan semua 29 modul `mod_*` `enabled: false`) serta pemisahan struktural direktori `staging/` dan `prod-single/` sejak Hari ke-1 (`INFRA-DEPLOYMENT-RUNBOOK.md` §8).

- [ ] **Step 1: Tulis skrip verifikasi *healthcheck* yang gagal sebelum sandbox menyala**

Tulis `scripts/dev-healthcheck.ps1` yang menguji kesiapan TCP/HTTP ke `postgres:5432` (`SELECT uuidv7()`), `nats:8222/varz` (JetStream aktif), `flipt:8081/api/v1/namespaces/default/flags` (verifikasi 29 flag `mod_*` terbaca `enabled = false`), `openbao:8200/v1/sys/health`, dan `valkey:6379`.

- [ ] **Step 2: Jalankan `dev-healthcheck.ps1` untuk memastikan gagal (*sandbox offline*)**

Run: `powershell -File scripts/dev-healthcheck.ps1`
Expected: FAIL (`connection refused` atau container belum berjalan).

- [ ] **Step 3: Implementasikan `deploy/environments/{dev,staging,prod-single}/` (`docker-compose.yml`, `init-extensions.sql`, dan `flipt/features.yml`)**

- Pastikan image lokal PG 18 mendukung ekstensi `timescaledb` dan `vector` (`CREATE EXTENSION IF NOT EXISTS timescaledb; CREATE EXTENSION IF NOT EXISTS vector;` — jika butuh Dockerfile tipis resmi lokal di `deploy/environments/dev/postgres/Dockerfile`, definisikan di sini).
- Pastikan **seluruh 29 flag modul ekspansi** pada `deploy/environments/dev/flipt/features.yml` (`mod_mcu`, `mod_executive`, `mod_travel_vac`, plus 26 modul `mod_cathlab`..`mod_mobile_clinic` sesuai `FR-125`) disetel **`enabled: false`** secara bawaan.
- Pastikan kredensial `dev` membaca `.env` lokal dengan nilai *fallback* khusus `localhost` (zero prod secrets), sedangkan `staging/docker-compose.yml` dan `prod-single/docker-compose.yml` memakai network terisolasi `simrs_internal` (`internal: true`), mengikat port `PostgreSQL/Valkey/NATS/OpenBao/E-Klaim` hanya secara internal (nol ekspos port DB ke LAN), memakai image tag immutable `SIMRS_IMAGE_TAG` (bukan build lokal di prod), serta mengaktifkan profil ringan 1-server tanpa Ceph pada `prod-single/`.

- [ ] **Step 4: Nyalakan sandbox `dev` & jalankan `dev-healthcheck.ps1`**

Run: `docker compose -f deploy/environments/dev/docker-compose.yml up -d; powershell -File scripts/dev-healthcheck.ps1`
Expected: PASS (`uuidv7()` sukses di PostgreSQL 18, 29 flag Flipt tervalidasi `enabled: false`, NATS JetStream & Valkey sehat).

- [ ] **Step 5: Commit**

```powershell
git add deploy/environments/ scripts/dev-healthcheck.ps1
git commit -m "chore(dev-env): add isolated dev/staging/prod-single compose topologies and lock 29 mod_* flags"
```

---

### Task 3: PostgreSQL 18 Foundation Migration (`RLS`, `UUIDv7`, Imutabilitas RME `42501`) & `sqlc`

**Files:**
- Create: `services/simrs-core/migrations/000001_core_rls_foundation.up.sql`
- Create: `services/simrs-core/migrations/000001_core_rls_foundation.down.sql`
- Create: `services/simrs-core/internal/platform/db/queries/core_facilities.sql`
- Create: `services/simrs-core/internal/platform/db/queries/clinical_docs.sql`
- Create: `services/simrs-core/internal/platform/db/sqlcgen/*` *(generated by `sqlc generate`)*
- Test: `services/simrs-core/internal/platform/db/foundation_integration_test.go`

**Interfaces:**
- Produces: Skema DB `core`, `clinical`, `interop_outbox`, `audit`; role non-superuser `simrs_app` (`NOSUPERUSER NOBYPASSRLS`); fungsi trigger `clinical.prevent_final_rme_mutation()`; kebijakan RLS `rls_facility_only` & `rls_facility_and_care_relation`; serta interface `sqlcgen.Querier` terkompilasi.

- [ ] **Step 1: Tulis integration tests yang gagal (`TestRLSFacilityIsolation` dan `TestImmutableFinalRMETrigger42501`)**

Dalam `foundation_integration_test.go` (terhubung ke PostgreSQL lokal memakai koneksi **`simrs_app` non-superuser**, **bukan** `postgres`):
1. `TestRLSFacilityIsolation`: Sisipkan dua fasilitas `F1` (`SIDAWANGI`) dan `F2` (`DUMMY_RSUD`) beserta masing-masing 1 dokumen RME milik unit `U1` (`DRAFT`). Eksekusi transaksi dengan `app.facility_id = F1`, `app.unit_ids = U1`: tegaskan hanya baris `F1` yang terlihat (`len == 1`); eksekusi tanpa `app.facility_id`: tegaskan hasil kosong (`len == 0`); uji pula dengan `app.role_scope = 'READ_ONLY_CLAIM_EVIDENCE'` pada `F1`: tegaskan terbaca lintas unit di `F1` tetapi baris `F2` tetap `0`.
2. `TestImmutableFinalRMETrigger42501`: Sisipkan dokumen berstatus `SIGNED_FINAL` -> coba jalankan `UPDATE ... SET content_jsonb = '{}'` -> tegaskan error adalah `*pgconn.PgError` dengan `Code == "42501"`; lalu coba `DELETE` pada baris `SIGNED_FINAL` -> tegaskan `Code == "42501"`. Sebaliknya, `UPDATE` pada dokumen berstatus `DRAFT` wajib berhasil.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `go test -C services/simrs-core ./internal/platform/db -run "Test(RLSFacilityIsolation|ImmutableFinalRMETrigger42501)" -v`
Expected: FAIL (tabel/skema dan kode `sqlcgen` belum ada).

- [ ] **Step 3: Tulis migrasi SQL, kueri `sqlc`, dan generate Go code**

- Dalam `000001_core_rls_foundation.up.sql`:
  - Buat skema `core`, `clinical`, `interop_outbox`, `audit`, serta role `simrs_app` (`NOSUPERUSER NOBYPASSRLS NOCREATEDB`).
  - Buat `core.facilities`, `core.patients` (sesuai `DATA-MODEL.md` §3.1: `UUIDv7`, `no_rm`, `nik_ciphertext BYTEA`, `nik_blind_idx BYTEA`), `clinical.clinical_document_versions` terpartisi `PARTITION BY RANGE (created_at)` dengan `PRIMARY KEY (version_id, created_at)` + partisi awal `clinical_document_versions_2026_2027`, fungsi `clinical.prevent_final_rme_mutation()` (`ERRCODE = '42501'`) & trigger `trg_immutable_clinical_docs`, `interop_outbox.outbox_events`, serta `audit.claim_optimization_ledger` (`entry_seq`, `payload_sha256`, `prev_hash`, `entry_hash`).
  - Aktifkan `ENABLE ROW LEVEL SECURITY` dan `FORCE ROW LEVEL SECURITY` pada tabel ber-`facility_id`, buat kebijakan `rls_facility_and_care_relation` persis sesuai `DATA-MODEL.md` §2, dan berikan `GRANT` DML seperlunya ke `simrs_app`.
- Tulis `core_facilities.sql` & `clinical_docs.sql` lalu jalankan migrasi ke PG dev dan `sqlc generate`.

- [ ] **Step 4: Jalankan integration test DB & pastikan PASS**

Run: `go test -C services/simrs-core -race ./internal/platform/db -v`
Expected: PASS untuk `TestRLSFacilityIsolation` dan `TestImmutableFinalRMETrigger42501`.

- [ ] **Step 5: Commit**

```powershell
git add services/simrs-core/migrations/ services/simrs-core/internal/platform/db/
git commit -m "feat(db): add PG18 core schemas, FORCE RLS policies, and Red Line #1 trigger"
```

---

### Task 4: Core Platform Go (`WithTenantTx`, `EnvGuard`, RFC 9457, Context Guard `409`, Idempotency & PII Scrubbing)

**Files:**
- Create: `services/simrs-core/internal/platform/config/env_guard.go`
- Create: `services/simrs-core/internal/platform/db/tenant_tx.go`
- Create: `services/simrs-core/internal/platform/http/problem.go`
- Create: `services/simrs-core/internal/platform/http/context_guard.go`
- Create: `services/simrs-core/internal/platform/http/idempotency.go`
- Create: `services/simrs-core/internal/platform/http/pii_scrub.go`
- Create: `services/simrs-core/cmd/server/main.go`
- Test: `services/simrs-core/internal/platform/config/env_guard_test.go`
- Test: `services/simrs-core/internal/platform/db/tenant_tx_test.go`
- Test: `services/simrs-core/internal/platform/http/middleware_test.go`

**Interfaces:**
- Consumes: `pgxpool.Pool`, `sqlcgen.Queries` (Task 3).
- Produces:
  - `func ValidateEnvironmentSafety(simrsEnv string, externalURLs []string) error` *(menolak startup bila `SIMRS_ENV != "production"` tetapi menyertakan host endpoint produksi BPJS/SATUSEHAT/BSrE/Bank BJB)*
  - `type TenantContext struct { FacilityID, ActorID uuid.UUID; UnitIDs []uuid.UUID; BTGGrantID, RoleScope string }`
  - `func WithTenantTx(ctx context.Context, pool *pgxpool.Pool, tc TenantContext, fn func(ctx context.Context, tx pgx.Tx) error) error`
  - `func WriteProblem(w http.ResponseWriter, r *http.Request, status int, title, detail, problemType string, violations ...Violation)` (RFC 9457)
  - `func PatientContextGuard() func(http.Handler) http.Handler`
  - `func IdempotencyMiddleware(store IdempotencyStore) func(http.Handler) http.Handler`
  - `func ScrubPII(raw string) string` (menyensor pola NIK 16-digit, bearer token, passphrase, & field PII di log)

- [ ] **Step 1: Tulis failing tests untuk kelima kontrak platform**

- `TestEnvGuardBlocksProdURLInNonProd` (`env_guard_test.go`): Memanggil `ValidateEnvironmentSafety("development", []string{"https://api-satusehat.kemkes.go.id"})` atau `"staging"` -> wajib mengembalikan error; memanggil dengan `"https://api-satusehat-stg.dto.kemkes.go.id"` atau `"production"` -> wajib `nil` (*PASS*).
- `TestWithTenantTxDoesNotLeakAcrossPooledConns` (`tenant_tx_test.go`): Pakai pool berkapasitas `MaxConns = 1`. Eksekusi `WithTenantTx` untuk fasilitas `F1`, tutup transaksi, lalu jalankan query biasa pada koneksi pool yang sama (`SELECT current_setting('app.facility_id', true)`): tegaskan nilainya kosong `""` (membuktikan `is_local = true` bekerja).
- `TestPatientContextGuardMismatchReturns409` (`middleware_test.go`): Request `POST /api/v1/patients/{uuidA}/cppt` dengan header `X-Context-Patient-Id: {uuidB}` -> assert HTTP `409 Conflict`, `Content-Type: application/problem+json`, dan body JSON memuat `type`, `title`, `status: 409`, `correlation_id` tanpa pesan SQL.
- `TestIdempotencyMiddlewareConflictAndHashMismatch` (`middleware_test.go`):
  1. Key `K1` + Body `A` -> pertama kali `201`, kedua kali identik -> respons `201` tersimpan (*handler* hanya terpanggil 1×).
  2. Key `K1` + Body `B` -> assert `HTTP 422 Unprocessable Entity` (RFC 9457).
  3. Key `K2` berstatus `IN_FLIGHT` -> assert `HTTP 409 Conflict`.
- `TestScrubPIIRemovesNIKAndSecrets` (`middleware_test.go`): Masukan log mengandung `3209123456789012`, `NIK`, `passphrase=rahasia` -> assert tersensor `[REDACTED]`.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `go test -C services/simrs-core ./internal/platform/... -v`
Expected: FAIL (`undefined: ValidateEnvironmentSafety`, `WithTenantTx`, `PatientContextGuard`, dst.).

- [ ] **Step 3: Implementasikan `env_guard.go`, `tenant_tx.go`, middleware HTTP RFC 9457/Context/Idempotency/PII, dan entrypoint `cmd/server/main.go`**

- Panggil `ValidateEnvironmentSafety` paling awal saat inisialisasi `cmd/server/main.go` sebelum membuka koneksi DB/HTTP agar lingkungan `dev`/`staging` tidak pernah terhubung ke endpoint produksi nasional.
- Pastikan `WithTenantTx` menolak `tc.FacilityID == uuid.Nil` sebelum membuka transaksi dan menjalankan `SELECT set_config('app.facility_id', $1, true), set_config('app.actor_id', $2, true), set_config('app.unit_ids', $3, true), set_config('app.btg_grant_id', $4, true), set_config('app.role_scope', $5, true)`.
- Sediakan endpoint `/healthz` dan `/readyz` di `cmd/server/main.go` dengan batas graceful shutdown dan tanpa informasi internal di body error.

- [ ] **Step 4: Jalankan test `-race` dan pastikan PASS**

Run: `go test -C services/simrs-core -race ./internal/platform/... -v`
Expected: PASS (`0` race conditions).

- [ ] **Step 5: Commit**

```powershell
git add services/simrs-core/internal/platform/ services/simrs-core/cmd/server/
git commit -m "feat(platform): add WithTenantTx RLS guard, RFC 9457, context 409, idempotency, and PII scrub"
```

---

### Task 5: Extension SPI Registry & OpenFeature/Flipt 29-Module Dormant Gate + P01 CI Gate

**Files:**
- Create: `services/simrs-core/internal/platform/registry/spi.go`
- Create: `services/simrs-core/internal/platform/flags/evaluator.go`
- Create: `services/simrs-core/internal/modules/mod_stub_dormant/plugin.go` *(plugin uji mewakili `mod_radiotherapy` & `mod_mcu` tanpa membuat 29 direktori kosong premature)*
- Modify: `services/simrs-core/cmd/server/main.go`
- Test: `services/simrs-core/internal/platform/registry/spi_test.go`

**Interfaces:**
- Consumes: `WriteProblem` (Task 4), Flipt HTTP/OpenFeature client.
- Produces:
  - `type ModulePlugin interface` persis sesuai `TDD.md` §2.2 (`ID()`, `SchemaName()`, `Migrations()`, `FlagKey()`, `Permissions()`, `Menus()`, `FormTemplates()`, `RegisterHTTP(r chi.Router)`, `EventSubscriptions()`) + `RequiredCapabilities() []string` (*License/Capability Gate*)
  - `func RequireModuleEnabled(eval FlagEvaluator, gate CapabilityChecker, plugin ModulePlugin) func(http.Handler) http.Handler`

- [ ] **Step 1: Tulis failing test `TestDormantModuleBlockedWhenFlagOffOrNoLicense`**

Daftarkan plugin sampel `mod_radiotherapy` (butuh flag `mod_radiotherapy` + kapabilitas `BAPETEN_BALIS`) dan `mod_mcu` pada router pengujian `Registry`:
1. Saat flag Flipt `OFF` -> permintaan ke `/api/v1/ext/mod_radiotherapy/ping` wajib membalas `HTTP 403 Forbidden` (`type: "https://simrs.sidawangi.local/errors/feature-disabled"`), dan `MenusForActor()` tidak memuat menu modul tersebut.
2. Saat flag Flipt disetel `ON` dalam mock test tetapi kapabilitas `BAPETEN_BALIS` belum terverifikasi (`false`) -> sistem **tetap memblokir** dengan `HTTP 403 Forbidden` (*Gate 3 hard-stop* sesuai `FR-125`).
3. Hanya bila flag `ON` **dan** izin/kapabilitas lengkap -> endpoint membalas `HTTP 200 OK`.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `go test -C services/simrs-core ./internal/platform/registry -v`
Expected: FAIL (`undefined: ModulePlugin` / `Registry`).

- [ ] **Step 3: Implementasikan `spi.go`, `flags/evaluator.go`, sambungkan `Registry` ke `cmd/server/main.go`**

Pastikan daftar 29 ID modul kanonik (`mod_mcu`, `mod_executive`, `mod_travel_vac`, plus 26 modul `mod_*` dari `ADR-005`/`FR-125`) didefinisikan sebagai konstanta tervalidasi di `registry` beserta pemetaan *capability gate* wajibnya (mis. `BAPETEN_BALIS` untuk radiasi, `DPIA_GATE_2` untuk MCU HRD).

- [ ] **Step 4: Jalankan seluruh Go CI Gate (`test -race`, `golangci-lint`, `govulncheck`)**

Run:
```powershell
go test -C services/simrs-core ./... -race -v
golangci-lint run ./...
govulncheck -C services/simrs-core ./...
```
Expected: Seluruh unit & integration tests **PASS**, `golangci-lint` **0 issues**, `govulncheck` **No vulnerabilities found**.

- [ ] **Step 5: Commit milestone P01**

```powershell
git add services/simrs-core/internal/platform/registry/ services/simrs-core/internal/platform/flags/ services/simrs-core/internal/modules/ services/simrs-core/cmd/server/main.go
git commit -m "feat(spi): implement Extension SPI registry, dormant module gate, and verify P01 CI gates"
```

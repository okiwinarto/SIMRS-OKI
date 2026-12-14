# P04 — EMPI Check-Digit, Omnichannel Antrean Antrol 1–7, Bed Management KRIS 12 Kriteria, Cohort Lock TB-RO & General Consent PDF/A-3 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun modul inti Front-Office, Master Identitas Pasien (EMPI), Omnichannel Queue + Pelacakan Otomatis BPJS Antrol Task ID `1–7`/`99`, Manajemen Kamar & Tempat Tidur selaras 12 Kriteria KRIS + *Smart Bed Allocation Engine* (`tb_ro_active` cohort lock, kunci gender/usia, timer dekontaminasi UV-C/HEPA, & monitoring HVAC `-2,5 Pa`), serta General Consent PDF/A-3 (`DELAYED_EMERGENCY` $1\times 24$ jam untuk IGD ESI 1/2).

**Architecture:** `services/simrs-core/internal/modules/core/{empi,antrol,beds}` dan `internal/modules/core/frontoffice` menerapkan transaksi RLS multi-fasilitas (`WithTenantTx` PostgreSQL 18 + `sqlc`), enkripsi AEAD **AES-256-GCM** + Blind Index **HMAC-SHA256** pada NIK (*zero plaintext NIK* di indeks DB maupun Typesense `30.2`), penguncian kuota antrean atomik via Lua script **Valkey 9.2.2**, Outbox asinkron (`interop.outbox.bpjs_antrol.v1` & `interop.outbox.bpjs_aplicares.v1`), generator PDF/A-3b murni Go untuk General Consent, serta workspace *Operate-Mode* di `apps/simrs-desk/src/features/front-office/`.

**Tech Stack:** `Go 1.27.5`, `github.com/valkey-io/valkey-go@v1.0.80`, `chi/v5`, `sqlc`, `pgx/v5`, `PostgreSQL 18` (`FORCE RLS` + partisi + trigger `SQLSTATE 42501`), `Valkey 9.2.2`, `Typesense 30.2`, `Cerbos`, `React 19.3`, `Tailwind CSS 4.3.5`, `Vitest`.

**Spec:** [`docs/product/FRD.md`](../product/FRD.md) (`FR-001`–`FR-012`), [`docs/governance/SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md), [`docs/architecture/DATA-MODEL.md`](../architecture/DATA-MODEL.md) §3.1–§3.2, [`docs/architecture/API-SPEC.md`](../architecture/API-SPEC.md) §A.3.1 & §B.1, [`DESIGN.md`](../../DESIGN.md) §5.7, [`AGENTS.md`](../../AGENTS.md).

## Global Constraints

- **Keamanan NIK & Multi-Tenant EMPI (`FR-001`, `FR-002`, `RL-05`):** NoRM menggunakan format 8 digit ber-**check-digit Damm**; NIK wajib terenkripsi AES-256-GCM dengan *blind index* HMAC-SHA256 dan **dilarang keras** masuk ke dokumen indeks Typesense atau log error. Pencocokan Layer 1 (*Hard-Stop* NIK/IHS/BPJS aktif) menolak duplikasi; pencocokan Layer 2 (*Indonesian Soundex + Jaro-Winkler*) mengarahkan skor $\ge 85$ (*side-by-side*) dan $65\text{--}84$ ke `core.empi_review_queue`. Aksi *Merge*/*Unmerge* dibatasi hanya untuk peran `EMPI_STEWARD`, memblokir `409 CONCURRENT_ACTIVE_ENCOUNTERS` jika kedua pasien memiliki *encounter* aktif bersamaan, serta mencatat jejak imutabel `audit.empi_lineage` (`SQLSTATE 42501`).
- **Keadilan Kuota Omnichannel & Monotonisitas Antrol (`FR-004`, `FR-005`):** Seluruh 6 kanal (`LOKET`, `APM_KIOSK`, `MOBILE_JKN`, `PORTAL_WEB`, `WHATSAPP`, `SAPAWARGA`) mengunci satu sumber kuota per sesi dokter melalui Lua *atomic script* pada `Valkey 9.2.2`. Urutan Task ID `1–7` & `99` bersifat monotonik dengan validasi ketat `occurred_at >= last_task_at`; kunjungan poli tanpa resep (`!has_prescription`) menutup siklus antrean otomatis pada **Task 5**.
- **Pencegahan Infeksi Airborne, KRIS 12 Kriteria & Kohort TB-RO (`FR-006`–`FR-012`):** Skrining batuk 3 poin mengarahkan pasien berisiko ke `PAGODA_AIRBORNE_ZONE` dan menyematkan flag `airborne_precaution`. Gelang SKP 1/6 ZPL wajib memuat Nama Lengkap, Tanggal Lahir, NoRM, QR/DataMatrix, dan kode warna risiko (**dilarang** memuat nomor kamar/bed). Mesin alokasi bed memblokir keras penempatan pasien `tb_ro_active`/`tb_bta_positif` ke ruang non-isolasi maupun pasien non-TB ke ruang `TB_RO_COHORT`, mengunci kamar multi-bed sesuai gender & kelompok usia penghuni aktif, memblokir bed saat `DECONTAMINATING_UVC` maupun kegagalan HVAC (`> -2.5 Pa` $> 60$ detik), serta menolak admisi rawat inap non-emergensi tanpa **General Consent PDF/A-3**.

## Review Focus

1. **Zero Plaintext NIK & BOLA EMPI/Typesense:** Pastikan tidak ada NIK plaintext pada indeks Typesense/log/response galat dan seluruh query Typesense memaksa filter `facility_id`.
2. **Race-Free Valkey Slot Lock & Antrol Ledger:** Pastikan `ValkeySlotLocker` menggunakan Lua atomik untuk menjamin nol nomor antrean ganda saat terjadi *concurrent burst* dan mutasi outbox Antrol atomik dengan DB.
3. **Hard-Constraints Bed Cohort, UV-C Timer & General Consent:** Pastikan alokasi bed memakai `SELECT ... FOR UPDATE`, mencegah lintas-kohort TB-RO dan pelanggaran gender/usia, menegakkan dual-approver (`KOMITE_PPI <> KABID_YANMED`) pada surge override, dan mewajibkan Consent sebelum admisi definitif.

---

### Task 1: Migrasi `000003_empi_antrol_beds_kris`, Kueri `sqlc` & Uji Live PG 18
- [ ] **Step 1:** Buat `services/simrs-core/migrations/000003_empi_antrol_beds_kris.{up,down}.sql` (perluasan `core.patients`, `core.empi_review_queue`, `audit.empi_lineage`, `clinical.encounters` terpartisi, `core.doctor_schedule_slots`, `core.antrol_bookings`, `core.antrol_task_events`, `core.bed_rooms`, `core.locations_beds`, `audit.bed_surge_overrides`, `core.general_consents`) lengkap dengan `FORCE RLS`, trigger imutabilitas `42501` + `TRUNCATE`, dan hak minimal `simrs_app`.
- [ ] **Step 2:** Buat kueri `sqlc` pada `services/simrs-core/internal/platform/db/queries/empi_antrol_beds.sql` dan jalankan `sqlc generate`.
- [ ] **Step 3:** Tulis uji invarian & live PG 18 `p04_migration_integration_test.go`, uji round-trip migrasi `.down.sql`/`.up.sql` di `simrs_dev`, verifikasi PASS, lalu commit.

### Task 2: EMPI Engine, AES-GCM/HMAC NIK Blind Index, Typesense `30.2`, Merge/Unmerge & ZPL SKP 1/6
- [ ] **Step 1:** Implementasikan paket `services/simrs-core/internal/modules/core/empi/` (`damm.go`, `crypto.go`, `matcher.go`, `typesense.go`, `screening_zpl.go`, `service.go`).
- [ ] **Step 2:** Tulis unit test (`empi_test.go`) & live PG 18/Typesense integration test (`empi_integration_test.go`), verifikasi `< 15ms` & zero plaintext NIK, lalu commit.

### Task 3: Omnichannel Queue Engine, Live Valkey 9 Atomic Slot Lock & Antrol Task ID `1–7` / `99`
- [ ] **Step 1:** Tambahkan `github.com/valkey-io/valkey-go@v1.0.80` ke `go.mod` dan implementasikan `slot_locker.go` + `service.go` di `services/simrs-core/internal/modules/core/antrol/`.
- [ ] **Step 2:** Tulis uji unit + uji konkurensi paralel 25 goroutine melawan live Valkey 9 (`127.0.0.1:16379`) & PG 18 (`antrol_test.go`, `antrol_integration_test.go`), verifikasi PASS, lalu commit.

### Task 4: Bed Management 12 Kriteria KRIS, Smart Allocation, UV-C/HVAC & General Consent PDF/A-3
- [ ] **Step 1:** Implementasikan paket `services/simrs-core/internal/modules/core/beds/` (`consent_pdf.go`, `kris.go`, `allocation.go`).
- [ ] **Step 2:** Tulis unit test & live PG 18 integration test (`beds_test.go`, `beds_integration_test.go`) mencakup seluruh hard-constraint KRIS, TB-RO, gender/usia, UV-C timer, HVAC, ADT, & PDF/A-3 General Consent, lalu commit.

### Task 5: HTTP Routing Terautentikasi, Role Keycloak/Cerbos & E2E API Tests
- [ ] **Step 1:** Perbarui `deploy/keycloak/rsd-sidawangi-realm.json` (`EMPI_STEWARD`, `FRONT_OFFICE`, `KOMITE_PPI`, `KABID_YANMED`) & tambahkan `cerbos/policies/front_office.yaml` + uji parser di `pdp_test.go`.
- [ ] **Step 2:** Buat `services/simrs-core/internal/modules/core/frontoffice/http_handlers.go`, sambungkan ke `cmd/server/main.go` + `.env.example`, tulis `frontoffice_integration_test.go`, dan lulus penuh CI Gate Go (`sqlc`, `go test`, `go build`, `golangci-lint`, `govulncheck`), lalu commit.

### Task 6: Antarmuka Front-Office Desk (`apps/simrs-desk`), Audit Keamanan Independen & Pelaporan
- [ ] **Step 1:** Bangun fitur `apps/simrs-desk/src/features/front-office/` (`damm.ts`, `types.ts`, `frontOfficeApi.ts`, `EmpiSearchAndRegistration.tsx`, `AntrolQueueBoard.tsx`, `BedKrisAllocationBoard.tsx`, `FrontOfficeWorkspace.tsx`) dan hubungkan *workspace switcher* non-intrusif di `App.tsx`.
- [ ] **Step 2:** Tulis `frontOffice.test.tsx`, lulus penuh Frontend CI Gate (`lint`, `typecheck`, `test`, `build`, `pnpm audit --prod`), lakukan audit independen via *P04 Security & Code Reviewer*, selesaikan temuan bila ada, dan laporkan status branch siap review/merge.

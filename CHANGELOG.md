# Changelog

Semua perubahan penting pada proyek **Mega Project SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat** didokumentasikan di berkas ini dengan standar Semantic Versioning (`MAJOR.MINOR.PATCH`).

## [v1.5.0-p04] - 2026-12-14

### Added
- **Front-Office, EMPI Check-Digit, Antrean Antrol Task 1–7, Bed KRIS 12-Kriteria, & General Consent PDF/A-3 (`P04` — `services/simrs-core`, `apps/simrs-desk`, `cerbos/policies/`, `docs/plans/P04-empi-antrol-beds-kris.md`):**
  - Migrasi basis data `services/simrs-core/migrations/000003_empi_antrol_beds_kris.{up,down}.sql` + kueri aman `sqlc` (`internal/platform/db/sqlcgen/empi_antrol_beds.sql.go`): perluasan `core.patients`, `core.empi_review_queue`, `audit.empi_lineage`, `clinical.encounters` (partisi + `diagnosis_cohort` + trigger imutabilitas `42501`), `core.doctor_schedule_slots` (`next_queue_number`), `core.antrol_bookings`, `core.antrol_task_events`, `core.bed_rooms`, `core.locations_beds` (`active_sex_lock` `('L','P','U')` & `active_diagnosis_cohort`), `core.bed_surge_approvals` (dual-approver `FORCE RLS`), `audit.bed_surge_overrides`, dan `core.general_consents` (trigger imutabilitas `42501` + grant kolom minimal `simrs_app`).
  - Mesin EMPI (`internal/modules/core/empi/`): `NoRM` 8-digit **check-digit Damm**, enkripsi AEAD **AES-256-GCM** + Blind Index **HMAC-SHA256** pada NIK (*zero plaintext NIK* di indeks DB maupun Typesense `30.2`), pencocokan probabilistik SQL blocking (*Indonesian Soundex + Jaro-Winkler*), registrasi darurat `Mr. X` + aksi *Merge/Unmerge* ber-`audit.empi_lineage`, skrining batuk 3 poin (`PAGODA_AIRBORNE_ZONE`), dan generator gelang **SKP 1/6 ZPL** (tanpa nomor bed).
  - Mesin Antrean Omnichannel & Pelacakan Antrol (`internal/modules/core/antrol/`): gerbang kuota atomik Lua **Valkey 9.2.2** (`valkey-go@v1.0.80`) terpisah dari penghitung antrean monotonik PostgreSQL (`next_queue_number`), validasi ketat Task ID `1–7` & `99` (*auto-complete* Task 5 bila tanpa resep), pemblokiran pasien hasil merge, serta outbox asinkron `interop.outbox.bpjs_antrol.v1`.
  - Manajemen Kamar & Tempat Tidur 12 Kriteria KRIS + General Consent (`internal/modules/core/beds/`): evaluasi 12 kriteria KRIS, kunci keras kohort `TB_RO_COHORT` vs non-TB, isolasi gender (`L`/`P`/`U`) & kelompok usia (`DEWASA`/`ANAK`/`NEONATUS`), alur *Dual-Approval Surge Override* terpersistensi (`KOMITE_PPI` + `KABID_YANMED`), *state machine* dekontaminasi UV-C/HEPA & interlock HVAC (`-2,5 Pa`), serta generator **General Consent PDF/A-3** (termasuk jalur *delayed emergency* IGD ESI `1/2` otoritatif PG).
  - API HTTP Terautentikasi & Antarmuka Front-Office (`internal/modules/core/frontoffice/`, `internal/platform/http/valkey_idempotency.go`, `cerbos/policies/front_office.yaml`, `deploy/keycloak/rsd-sidawangi-realm.json`, `apps/simrs-desk/src/features/front-office/`, `apps/simrs-desk/src/App.tsx`): endpoint OIDC + Cerbos + `X-Context-Patient-Id -> 409`, idempotensi terdistribusi Valkey, serta UI *Operate-Mode* untuk EMPI & Skrining Batuk, Papan Antrol Task 1–7, dan Alokasi Bed KRIS & Consent.

### Security
- Menutup 100% temuan audit keamanan & arsitektur independen P04 (`4 Critical C1–C4`, `7 Important I1–I7`, & perbaikan minor — status akhir **`APPROVED`** dengan 4 catatan minor *non-blocking*): persetujuan ganda *Surge Override* tersimpan di DB & diverifikasi dari role OIDC server, proteksi `42501` `clinical.encounters` & `core.general_consents`, pemisahan counter monotonik Antrol PG dari gerbang kapasitas Valkey, penegakan wajib `X-Context-Patient-Id` (`409`) lintas tab & penghapusan spoofing di klien, redaksi PII NIK terformat pada global `slog`, *startup guard fail-closed* `staging`/`production` untuk `CERBOS_HTTP_URL`/Typesense/Valkey, penguncian deterministik `enc -> room -> bed`, verifikasi consent IGD/ESI `1/2` otoritatif PG, SQL blocking matching EMPI, serta granularitas hak akses Cerbos/PDP (termasuk penolakan `wristband_zpl` bagi `READ_ONLY_CLAIM_EVIDENCE`).
- Terverifikasi pada **live PostgreSQL 18 (`simrs_dev`), Valkey (`127.0.0.1:16379`), & Typesense (`127.0.0.1:8108`)**: `go test ./... -v -count=1` (**10 paket testable lulus, 42 top-level tests + 20 subtests, 0 `FAIL`, 0 `SKIP`**), `go build ./...`, `golangci-lint run ./...` (**`0 issues.`**), `govulncheck ./...` (**`No vulnerabilities found.`**) *(catatan: `-race` tidak dapat dijalankan lokal di Windows karena tidak tersedia kompiler `gcc`/CGO)*, serta CI Frontend `pnpm -r lint`, `pnpm -r typecheck`, `pnpm -r test` (**45 Vitest `PASS` lintas 6 file uji**), `pnpm --filter simrs-desk build` (**79 modul, Vite `8.4.2` PASS**), dan `pnpm audit --prod` (**`No known vulnerabilities found`**).

### Changed
- Memperbarui `package.json`, `CHANGELOG.md`, dan `README.md` untuk rilis **`v1.5.0-p04`** setelah *merge* branch `feat/p04-empi-antrol-beds-kris` ke `main`.

## [v1.4.0-p03] - 2026-12-13

### Added
- **Zero Trust IAM, Cerbos 4D/DS4P, Break-the-Glass, & Credential Gate (`P03` — `services/simrs-core`, `cerbos/policies/`, `deploy/keycloak/`):**
  - Migrasi basis data `services/simrs-core/migrations/000002_iam_btg_credentials.{up,down}.sql` + kueri aman `sqlc` (`internal/platform/db/sqlcgen/iam_credentials_btg.sql.go`): tabel `core.practitioner_credentials` (validasi non-blank `str_number`/`sip_number` & `grace_approved_by <> practitioner_id`), `clinical.patient_access_policies` (kepemilikan unit, care-team, & sensitivitas DS4P `N/R/V`), `clinical.dpjp_cosign_approvals` (`CHECK (dpjp_actor_id <> ppds_actor_id)`), serta 4 tabel audit imutabel (`audit.btg_events`, `audit.btg_revocations`, `audit.btg_dpo_reviews`, `audit.security_violations`).
  - Integrasi OIDC & Keycloak (`deploy/keycloak/rsd-sidawangi-realm.json`, `rsd-sidawangi-dev-overrides.json`, `internal/modules/core/iam/oidc.go`): verifikator JWT `RS256`/`ES256`, cache JWKS maks 15 menit ber-`singleflight`, penolakan kunci RSA `< 2048`-bit & non-`P-256`, validasi ketat `auth_time` FIDO2/NFC step-up tanpa *fallback* `iat`, pengikatan `ActorID` ke `context.Context`, serta penjaga *Cross-Facility BOLA* `X-Facility-Id`.
  - Kebijakan PDP 4D (`cerbos/policies/{derived_roles_simrs,clinical_record,clinical_order,break_the_glass,claim_workbench}.yaml`, `pdp.go`, `cerbos_client.go`): penegakan *ReBAC CareTeam*, segmentasi FHIR DS4P (`N/R/V`), peran terkunci `READ_ONLY_CLAIM_EVIDENCE` (akses baca `N` dan `R` bila memiliki *clearance* `"R"`, mutasi RME/order diblokir permanen), serta kewajiban Co-Sign DB DPJP untuk `PPDS_RESIDEN`.
  - Gerbang Kredensial & *Break-the-Glass* (`credential_gate.go`, `access_metadata.go`, `btg_service.go`, `http_handlers.go`): pemblokiran real-time aksi klinis/TTE bila STR/SIP/RKK tidak aktif/kedaluwarsa (*cutoff* tengah malam `Asia/Jakarta`/WIB) atau tanpa izin `BALIS BAPETEN / SIB PPR`, resolusi metadata DS4P/unit & Co-Sign DPJP murni *server-side*, alur *Break-the-Glass* 30–60 menit ber-outbox alert `DPO_PPDP`/`KEPALA_RM`/`WAZUH_SIEM`, serta endpoint audit DPO `POST /api/v1/iam/break-the-glass/{btg_id}/{revoke,reviews}`.

### Security
- Menutup 100% temuan audit keamanan P03 (`6 Critical`, `7 Important`, & `Minor` — status akhir **`APPROVED`**): penguncian urutan middleware `OIDCAuthMiddleware -> PatientContextGuard -> IdempotencyMiddleware`, isolasi kunci idempotensi berdasar `actor_id` tanpa *cache* pada respons `401`/`403`/`>=500`, penolakan `action_kind: "CLINICAL_READ"` (`400 Bad Request`) pada `POST /orders`, pencegahan `derivedRoles+roles` *OR-semantics* di Cerbos YAML, *trigger* `BEFORE TRUNCATE` & `42501` pada seluruh tabel audit/`dpjp_cosign_approvals`, *startup guard* *fail-closed* `staging`/`production`, `/readyz` `pool.Ping` probe, dan *PII log scrubbing* rekursif termasuk `slog.KindGroup` & `slog.KindAny`.
- Terverifikasi pada **live PostgreSQL 18 (`simrs_dev`)**: `sqlc generate`, `go test ./... -v -count=1` (**6 paket lulus, 42 `PASS`, 0 `FAIL`, 0 `SKIP`**), `go build ./...`, `golangci-lint run ./...` (**`0 issues.`**), dan `govulncheck ./...` (**`No vulnerabilities found.`**). *(Catatan: `-race` tidak dapat dijalankan secara lokal di Windows karena tidak tersedia kompiler `gcc`/CGO).*

### Changed
- Memperbarui `CHANGELOG.md` dan `README.md` untuk rilis **`v1.4.0-p03`** setelah *merge* branch `feat/p03-zero-trust-iam-btg` ke `main`.

## [v1.3.0-p02] - 2026-12-13

### Added
- **Clinical Design System & RME Shell (`P02` — `packages/design-tokens/`, `apps/simrs-desk/`):**
  - `@simrs/design-tokens`: token CSS *Daylight* (`#F8FAFC`/`#0F766E`) & *Night-Shift Adaptive* (`#0F172A`/`#2DD4BF`), integrasi Tailwind CSS `v4.3.5` (`.clinical-num`, `.lasa-tallman`), utilitas kontras WCAG 2.2 AA (`wcagContrastRatio`), dan helper *Tall Man Lettering* `formatTallManSegments` untuk 11+ obat wajib LASA.
  - `apps/simrs-desk` (`React 19.3.1`, `Vite 8.4.2`, `Tailwind CSS 4.3.5`, TypeScript strict): `ThemeProvider` ber-toggle instan `Alt+N`, `<EnvironmentRibbon />`, `<PatientContextBannerLock />` sticky `64px` (`sessionStorage` per-tab, injeksi header `X-Context-Patient-Id` & `Idempotency-Key`, serta dialog RFC 9457 `HTTP 409 Conflict` tanpa kehilangan draf), dan `<CommandPalette />` (`Ctrl+K` / `Alt+1..6`).
  - Lapisan IGD *Offline-First OPFS* (`src/offline/`): `createEphemeralCryptoSession` WebCrypto `AES-256-GCM` dengan `zeroize()`, `createIdleLockController` terkunci ketat pada rentang `120–180` detik, `assertAllowedOfflineAction` (mengizinkan `DRAFT_TRIAGE`/`DRAFT_TTV`; memblokir `SIGN_TTE`, `FINALIZE_FEFO`, `ISSUE_SEP`, `VOID_PAYMENT`), `OfflineWriteQueue` UUIDv7 terurut, adapter OPFS (`opfsAdapter.ts`), serta Service Worker `Serwist 9.6.0` (`NetworkOnly` untuk API/PHI).
  - Ruang kerja 3 kolom tetap `25% / 50% / 25%` (`ClinicalWorkspaceShell`) dan panel Tier-3 `<ClinicalEvidenceChips />` netral bebas *layout shift* maupun *financial prompting*.

### Security
- Menegakkan pagar statis **Anti-AI-Slop** pada seluruh kode sumber `simrs-desk`, isolasi tab `sessionStorage` (*zero `localStorage` leakage*), serta uji negatif **Red Line #15** (`ClinicalEvidenceChips` & `ClinicalWorkspaceShell` bebas nominal Rupiah/tarif/klaim).
- Menggunakan **`typescript@~6.0.3`** pada workspace Node/pnpm karena `typescript-eslint@8.75.0` mensyaratkan peer `>=4.8.4 <6.1.0` (`7.0.2` belum didukung).
- Terverifikasi pada CI Gate Frontend: `pnpm -r lint` (`0` error), `pnpm -r typecheck` (`0` error), `pnpm -r test` (**37 PASS, 0 FAIL, 0 SKIP** lintas 5 berkas uji), `pnpm --filter simrs-desk build` (Vite `8.4.2` PASS), dan `pnpm audit --prod` (`No known vulnerabilities found`).

### Changed
- Memperbarui `package.json`, `CHANGELOG.md`, dan `README.md` ke versi **`v1.3.0-p02`** setelah merge `feat/p02-design-system-rme-shell` ke `main`.

## [v1.2.0-p01] - 2026-12-13

### Added
- **Fondasi Monorepo & Core Services (`P01` — `services/simrs-core`, `deploy/environments/`, `scripts/`):**
  - Workspace monorepo `go.work` (`Go 1.27.5`), `pnpm-workspace.yaml`, `.golangci.yml` (penjaga batas *bounded context* `depguard` untuk `billing`, `clinical`, & `mod_*`), serta `scripts/check-toolchain.ps1`.
  - Topologi container standalone terisolasi pada `deploy/environments/{dev,staging,prod-single}/` (`PostgreSQL 18 + TimescaleDB 2.32 + pgvector`, `Valkey 9`, `NATS JetStream`, `Typesense 30.2`, `OpenBao 2`, `Keycloak 26`, `Flipt v1.62.1` dengan **29 flag `mod_*` dormant `enabled: false`**, & Envoy TLS `prod-single`), serta `scripts/dev-healthcheck.ps1`.
  - Migrasi basis data `services/simrs-core/migrations/000001_core_rls_foundation.{up,down}.sql` + kueri aman `sqlc` (`internal/platform/db/sqlcgen/`) dengan `UUIDv7`, tabel terpartisi, `FORCE ROW LEVEL SECURITY` multi-fasilitas & relasi perawatan, serta role runtime non-superuser `simrs_app`.
  - Paket platform inti (`services/simrs-core/internal/platform/`): `WithTenantTx` (`db`), `PatientContextGuard` `X-Context-Patient-Id -> HTTP 409`, `IdempotencyMiddleware` (`Valkey`/in-memory scoped key), `WriteProblem` RFC 9457, `ScrubPII` (`http`), `ValidateEnvironmentSafety` (`EnvGuard` di `config`), serta `Extension SPI` & `29`-module dormant gate (`registry` & `flags`).

### Security
- Menegakkan **Red Line #1 & #15** pada level basis data dan aplikasi: trigger `clinical.prevent_final_rme_mutation()` (`SQLSTATE 42501`), ledger append-only permanen `trg_immutable_claim_ledger`, pencabutan hak `DELETE` pada `simrs_app`, pemblokiran URL produksi di lingkungan non-produksi, validasi `MandatoryCapabilities` pada Extension SPI, serta pemetaan port Valkey dev ke `16379` untuk menghindari benturan rentang port terkecuali Windows (`6340–6439`).
- Terverifikasi terhadap **live PostgreSQL 18** (`TestRLSFacilityIsolation`, `TestImmutableFinalRMETrigger42501`, `TestWithTenantTxDoesNotLeakAcrossPooledConns`): **15 PASS, 0 SKIP, 0 FAIL**, `golangci-lint` (`0 issues`), & `govulncheck` (`No vulnerabilities found`).

### Changed
- Menyinkronkan `.gitignore`, `.env.example`, `README.md`, dan `CHANGELOG.md` untuk rilis **`v1.2.0-p01`** pada branch `main`.

## [v1.1.1-plans] - 2026-12-12

### Added
- **Profil Pragmatis Server Eksisting (1–2 Node), Evolusi Jaringan 3 Level & Isolasi Lingkungan `Dev / Staging / Prod`:**
  - `docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md` *(Bab 8)*: Menambahkan **Profil A (1 Server Eksisting `32–64 GB` RAM tanpa Ceph — ZFS/RAID lokal + `pgBackRest`/NAS/DR)**, **Profil B (2 Server Eksisting: Pola B1 *Active-Standby + QDevice* vs Pola B2 *Split Fisik Prod & Non-Prod*)**, peta evolusi jaringan bertahap (**Level 1 *Flat LAN* + Host Firewall/Loopback** $\rightarrow$ **Level 2 `3–4 VLAN`** $\rightarrow$ **Level 3 `8 VLAN` penuh pra-PCI-DSS `VLAN-55`**), serta matriks pemisahan mutlak **`development` vs `staging` vs `production`**.
  - `docs/plans/P01-monorepo-core-foundation.md`: Memisahkan `deploy/environments/{dev,staging,prod-single}/` pada Task 2 dan menambahkan **`ValidateEnvironmentSafety` (`env_guard.go`)** di Task 4 untuk memblokir *startup* non-produksi yang mengarah ke endpoint produksi nasional.
  - `docs/plans/P02-design-system-and-rme-shell.md`: Menambahkan komponen **`<EnvironmentRibbon />`** di Task 2 (`DEV — DATA DUMMY` / `STAGING / UAT — BUKAN PRODUKSI`, kosong di produksi) guna mencegah salah lingkungan oleh pengguna.

### Changed
- Memperbarui `docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md` *(Bab 6)*, `README.md`, dan `CHANGELOG.md` ke versi **`v1.1.1-plans`**.

## [v1.1.0-plans] - 2026-12-12

### Added
- **Rencana Implementasi Terstruktur & Terpecah 18 Bagian (`docs/plans/`):**
  - `docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md`: Peta induk pemecahan konstruksi SIMRS menjadi **18 Bagian Teruji Mandiri (`P01`–`P18`)** lintas Wave 1 (`P01`–`P12`), Wave 2 (`P13`–`P16`), dan Wave 3–4 (`P17`–`P18`), dilengkapi grafik dependensi & paralelisasi, *playbook* rekayasa 100% Antigravity (*Just-in-Time Micro-Plans*, TDD, CI Gates, nol PHI), daftar cek *toolchain* Windows, dan matriks 10–15% gerbang non-kode manusia/RS.
  - `docs/plans/P01-monorepo-core-foundation.md`: Rencana TDD 5 Task lengkap untuk membangun workspace monorepo Go/pnpm/`sqlc`/`golangci-lint` (`depguard`), dev sandbox Docker (`PG 18`, `Valkey`, `NATS`, `Typesense`, `OpenBao`, `Keycloak`, `Flipt` 29 `mod_*` OFF), migrasi `PG 18 FORCE RLS` + trigger Red Line #1 `SQLSTATE 42501`, paket platform `WithTenantTx`/RFC 9457/`X-Context-Patient-Id 409`/`Idempotency-Key`/`ScrubPII`, serta Extension SPI.
  - `docs/plans/P02-design-system-and-rme-shell.md`: Rencana TDD 5 Task lengkap untuk `@simrs/design-tokens` (Daylight + Night-Shift `#0F172A`, *Deep Pulmonary Teal*, WCAG 2.2 AA, *Tall Man* LASA) dan `apps/simrs-desk` (`React 19.3`, `Tailwind 4.3.5`, `Alt+N`, `PatientContextBannerLock` `64px` dengan `sessionStorage` + `HTTP 409`, `Ctrl+K`, *Offline-First OPFS* WebCrypto `AES-256-GCM` ber-*idle lock* `120–180s` + *legal guard*, serta 3-column workspace berpanel `ClinicalEvidenceChips` bebas nominal rupiah).

### Changed
- Memperbarui `README.md` (menambahkan Bagian `6. Rencana Implementasi Terstruktur` dan rujukan eksekusi awal `P01`) serta menyinkronkan versi proyek ke `v1.1.0-plans`.

## [v1.0.0-blueprint] - 2026-12-12

### Added
- **Penguncian 12 Keputusan Arsitektur (`ADR-001` s.d. `ADR-012`) & Cetak Biru SDLC Lengkap:**
  - `AGENTS.md`: Konstitusi rekayasa multi-agent berisi ringkasan 12 ADR terkunci, peta monorepo `simrs-sidawangi`, **15 Garis Merah Mutlak (*Hard Red Lines*)**, aturan transaksi/RLS/`sqlc`, dan gerbang CI wajib.
  - `docs/adr/ADR-001-to-012-DECISION-LOG.md`: Catatan keputusan resmi `Accepted — 12 Desember 2026` mencakup Pentahapan 2027 (`ADR-001`), Stack OSS 2026 (`ADR-002`), Flagship Claim Optimization INA-CBG/iDRG (`ADR-003`), Multi-Payer & SNAP BI (`ADR-004`), Quick-Win Wave 2 vs 26 Modul Dormant (`ADR-005`), Kepemilikan Kode 100% (`ADR-006`), Multi-Facility RLS (`ADR-007`), On-Prem HA + Warm DR + LTO-9 (`ADR-008`), Full ETL + Parallel Run (`ADR-009`), IoMT/Periferal (`ADR-010`), *Clinical Precision Editorial + Night-Shift `#0F172A`* & NFC/FIDO2/OPFS (`ADR-011`), serta Tata Kelola SDLC & Git (`ADR-012`).
  - `docs/business/MRD.md`, `docs/business/BRD.md`, & `docs/IMPLEMENTATION-ROADMAP.md`: Kebutuhan pasar dan bisnis BLUD Pemprov Jabar, peta nilai Wave 1–4, WBS Fase 0–Wave 4, *Go/No-Go Gates 0–3*, serta register risiko.
  - `docs/product/PRD.md`, `docs/product/FRD.md`, & `DESIGN.md`: Visi dan 12 persona operasional, UX *Parallel Run 14–30 Hari*, **126 spesifikasi fungsional teruji (`FR-001`–`FR-126`)** lintas Modul A–L, sistem desain **Clinical Precision Editorial + Night-Shift Adaptive (`#0F172A`, *Deep Pulmonary Teal*)**, *Tall Man Lettering*, 7 wireframe utama, serta token CSS & Tailwind `v4.3.5`.
  - `ARCHITECTURE.md`, `docs/architecture/TDD.md`, `docs/architecture/DATA-MODEL.md`, & `docs/architecture/API-SPEC.md`: Diagram C4, *Extension SPI* 29 modul `mod_*.*`, kontrak Go/Python/React/Next.js/Flutter, DDL 9 skema PostgreSQL 18 + RLS + trigger imutabilitas RME + 6 tabel `casemix.*`, serta spesifikasi 42 titik bridging dan REST/ConnectRPC/NATS.
  - `docs/governance/SECURITY-COMPLIANCE.md`, `docs/qa/TEST-STRATEGY.md`, & `docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md`: Matriks hukum 2026–2051+, `RL-01`–`RL-15`, `ROPA-01`–`11`, `DPIA-GATE-01`–`04`, segmentasi **8 VLAN**, **Golden Test Suite Klaim (`GC-01`–`GC-06`)**, uji anti-upcoding, BoM Proxmox/Ceph/Talos/CNPG, SOP DR PDN/LTO-9, & runbook cutover.
  - `.gitignore` & `.env.example`: Perlindungan ketat anti-kebocoran rahasia/PHI/sertifikat dan templat variabel runtime non-rahasia (OpenBao `v2.7.3`).

### Changed
- **Audit Silang Gelombang 4 Pimpinan:** Menyelaraskan batas uji jam ventilator `GC-01` (`95 jam` $\rightarrow$ `96.71` vs `96 jam` $\rightarrow$ `96.72`), keseragaman pemetaan **8 VLAN (`VLAN-10`–`VLAN-70` & `VLAN-55`)** di seluruh dokumen infrastruktur/arsitektur/kepatuhan, konsistensi `idle timeout 120–180 detik`, serta pemisahan tegas `React 19.3` SPA IGD (`OPFS`) vs `Next.js 16.5 LTS` (Portal/Kiosk).
- Memperbarui `README.md` menjadi indeks pusat `v1.0.0-blueprint` dan menginisialisasi repositori Git lokal + tag `v1.0.0-blueprint`.

## [v0.3.0-research] - 2026-12-12

### Added
- **Riset Gelombang 3 (`/swarm`) — Optimalisasi Klaim Sah (*Ethical Revenue Integrity*) & Pendalaman Dual-Grouper INA-CBG + iDRG:**
  - `docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md` *(Dokumen Flagship Baru)*: Bedah menyeluruh mekanika grouping **INA-CBG** (PMK 26/2021 & PMK 3/2023 Regional 1 Jabar Kls B, 4-blok alfanumerik, Severity 0/I/II/III, 6 Special CMG Stage 2, 16+2 komponen `tarif_rs`, batas naik kelas VIP maks 75% Kls 1 & blokir Kls 3/PBI) serta **iDRG** (SE Menkes 936/2025 & KMK 177/2026: kode 7-digit numerik `MDC–DC–Split–PTD–CL 0–4/9`, fokus MDC 04 Pernapasan & MDC baru, algoritma PCCL & CC/MCC Exclusion Matrix, `ICD-10-IM`/`ICD-9-CM-IM`/ICS, validasi `validcode`/`accpdx`/`multiplicity`, Stage 2 `topup_codes`, `idrg_to_inacbg_import`), tabel perbandingan 12 dimensi, kerangka 4 syarat bukti kumulatif vs Fraud PMK 16/2019, **7 Pilar Fitur Optimalisasi Klaim**, dan **6 Studi Kasus Klinis-Koding Sidawangi** (*Ilustrasi Simulasi* terdokumentasi jelas).
- Ekspansi teknis, klinis, & kepatuhan di dokumen inti:
  - `docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md` *(Sub-bab 3.4.C)*: Siklus lengkap Web Service E-Klaim v5.10+/v6.x (`new_claim` → `idrg_grouper` → `idrg_to_inacbg_import` → `inacbg_grouper_stage1/2` → `claim_final`), enkripsi `AES-256-CBC` + 10-byte `HMAC-SHA256`, 16+2 field `tarif_rs`, & pola *Shadow Preview Simulation Bridge* ber-distributed lock Valkey.
  - `docs/research/02-modul-klinis-rme-dan-spesialisasi-sidawangi.md` *(Sub-bab 4.8)*: *Point-of-Care CDI UX* tanpa *alert fatigue* / *leading query* (*Clinical Evidence Chips*), ekstraksi otomatis fakta primer penentu Severity/CL (AGD gagal napas, durasi ventilator `96.71` vs `96.72`, NIV `93.90` vs HFNC `93.96`, qSOFA/SOFA, ADIME 4 pilar, PA sitologi `C78.2` vs `J90`, laterality, transfusi BDRS), & *Smart Resume Medis < 2 menit* ber-*Unspecified-Code Guard*.
  - `docs/research/05-arsitektur-teknis-tech-stack-detail.md` *(Sub-bab 6.4)*: DDL 6 tabel skema `casemix` di PostgreSQL 18 (`icd_im_catalog` + PGVector HNSW, `claim_episodes`, `dual_grouping_snapshots` terpartisi, `cdi_evidence_triggers`, `coding_queries`, `tariff_gap_analytics`), pipeline *async* NATS JetStream (*debounce* `30–60 dtk` configurable) -> ClickHouse, & arsitektur **Dual-Pane Claim Optimization Workbench** (`React 19.3` + `TanStack`).
  - `docs/research/01-regulasi-hukum-rme-pdp-akreditasi.md` *(Sub-bab 3.13 & Red Line #15)*: Kerangka hukum lengkap **PMK 16/2019** (6 modus fraud & sanksi Ps. 1, 3–9), **PMK 26/2021** (MB1–MB5 & klarifikasi DPJP), **PMK 3/2023** (Ps. 25, 27, 48), SE 936/2025 & KMK 177/2026, serta **Red Line #15** anti-*upcoding bias* & *leading query*.
  - `docs/research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md` *(Sub-bab 1.5)*: Isolasi jaringan container E-Klaim NCC di zona internal (`VLAN-10`/`ns-eklaim-grouper` + mTLS + `PriorityClass: low-batch-casemix`), manajemen kunci di OpenBao `v2.7.3`, & desain **Hash-Chained Immutable Audit Log (`audit.claim_optimization_ledger` + Merkle Seal S3 WORM)** untuk pembuktian forensik.

### Changed
- **Audit Silang Gelombang 3 Pimpinan:**
  - Menyelaraskan kode prosedur pernapasan non-invasif antara dokumen `02` dan `10`: **`93.90`** (*Non-invasive mechanical ventilation* / NIV-CPAP-BiPAP) vs **`93.96`** (*Other oxygen enrichment* / **HFNC**), serta pemakaian kode anemia spesifik (`D63.8*`, `D50.x`, `D62`) pada Kasus 2 dokumen `10`.
  - Menyelaraskan anatomi 7-digit iDRG pada `05` (DDL & UI Panel) agar cocok 1:1 dengan `10` (`Digit 1-2 MDC | 3-4 DC | 5 Split | 6 PTD [1=RI/2=RJ] | 7 CL 0–4/9`), serta jendela *debounce* NATS preview `30–60 detik` (*configurable*) antara `05` dan `06`.
  - Memperbarui tautan silang pada `docs/research/08-smart-eclaim-kmkb-casemix-clinical-pathway.md` dan memperbarui `docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md` + `README.md` ke `v0.3.0-research`.

## [v0.2.0-research] - 2026-12-12

### Added
- **Riset Gelombang 2 (`/swarm`) — Multi-Payer, Payment Gateway, "Jantung Rumah Sakit", Benchmark Dunia–Nasional & Modul Ekspansi >10 Tahun:**
  - `docs/research/07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`: Blueprint bridging Dinkes Pemprov Jabar & Kab. Cirebon + Skema Gratis Non-BPJS (Okt 2026), Jasa Raharja (`JR-Care` + `IRSMS Polri` + *auto-spillover*), BPJS Ketenagakerjaan (`e-PLKK 2.0` JKK & PAK Paru 7-step bundle), TPA/Asuransi Swasta (AdMedika, Mandiri Inhealth COB, Owlexa, Fullerton, Medika Plaza, Meditap, Good Doctor, Portal MCU HRD Rebana, PT Taspen, PT Asabri), Payment Gateway **`SNAP BI`** + Bank BJB RKUD Auto-Settlement + QRIS Tap NFC + `ECR-to-EDC` (`simrs-device-agent`), & Peta Terpadu 42 Titik Bridging (`04` + `07`).
  - `docs/research/08-smart-eclaim-kmkb-casemix-clinical-pathway.md`: Arsitektur **"Jantung Rumah Sakit"** — Smart Electronic Claim Engine 6 Tahap (CCR ≥95%, Pending <2%, *Zero Manual Paper Scan*), Live Concurrent Coding H+1/H+3/H+5, Casemix *Dual-Running* iDRG/INA-CBG + Evidence-Anchored AI (`evidence_ref` SHA-256 & kueri CDI netral), Katalog Deterministik **BA Kesepakatan** Kemenkes–BPJS, Telemetri **KMKB / TKMKB** + Utilization Review + LOS Bottleneck + *CMI-Adjusted VBHC*, **Executable Clinical Pathway H1–HN** + *Cost Simulator* + INM otomatis, & Command Center Casemix-KMKB.
  - `docs/research/09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`: Benchmarking SIMRS Kelas Dunia (*Epic, Oracle Health, MEDITECH Expanse, InterSystems TrakCare/IntelliCare, Dedalus ORBIS, Singapore Synapxe NGEMR/HealthHub, Johns Hopkins Command Center, HIMSS Quadruple Stage 7*) & Nasional (*RSUP Persahabatan, RSCM, RSJPD Harapan Kita, RSUD Dr. Soetomo, RSUD Welas Asih/Al Ihsan, Siloam/Hermina/Mayapada/RSPI*) + Katalog **29 Modul Ekspansi *Plug-and-Play* dalam 7 Klaster** (`mod_*.*`: Cath Lab/ICCU, Onkologi/Kemoterapi/Radioterapi/MDT/Nuklir, BTKV/Stroke/Endoskopi GI/Urologi-ESWL, Hemodialisa/CAPD, Sleep Lab/PFT Lengkap/Genomik-Biobank/HBOT, NICU III/PICU/Tumbuh Kembang/IVF/Geriatri/Luka/Transplantasi, MCU Rebana/Eksekutif/Home Care/Travel e-ICV/RS Pendidikan/Mobile Respiratory Bus).
- Ekspansi regulasi & kepatuhan pada `docs/research/01-regulasi-hukum-rme-pdp-akreditasi.md`: `SNAP BI` (PADG 23/15/PADG/2021), Permendagri 79/2018 Ps. 51/70 (RKUD Bank BJB auto-settlement), PCI-DSS v4.0.1, Jasa Raharja (PMK 15–16/2017), BPJSTK JKK/PAK (Perpres 7/2019), POJK 36/2025 & 22/2023, Taspen/Asabri, TKMKB & BA Kesepakatan, BAPETEN (`4/2020`, `3/2013`, `17/2012`, `5/2020`, `4/2024 BALIS`), Dialisis PMK 812/2010, Hiperkes, e-ICV Sinkarkes, RS Pendidikan (*Co-Sign* & *Ethical Clearance*), Red Lines 12–14, serta Konflik Hukum #7 (HRD MCU vs UU PDP).
- Ekspansi Bab 6 arsitektur teknis pada `docs/research/05-arsitektur-teknis-tech-stack-detail.md`: Extension SPI 29 skema `mod_*.*`, *Disconnected Edge Sync* (`SQLCipher` + `LUKS2 + TPM 2.0`), Hybrid Dual-Layer Rules Engine (`cel-go v0.31.0` + OPA `v1.23.1` + Temporal Go SDK `v1.52.0` + Python Advisory AI), & Orkestrator Pembayaran `SNAP BI` + `ECR-to-EDC`.
- Ekspansi keamanan & sizing pada `docs/research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`: Zona `VLAN-55` Payment/POS, PCI-DSS v4.0.1 (`SAQ A` Req 6.4.3/11.6.1 & `SAQ P2PE-HW`), OpenBao `v2.7.3` penyimpan kunci SNAP BI/TPA, proyeksi tambahan sizing modul ekspansi (+85–119 TB/10 thn -> total `~180–215 TB raw/10 thn`), pengamanan Bus Mobile X-Ray (`LUKS2 + TPM 2.0 + mTLS`), & DPIA PP 33/2026 Ps. 120–121 untuk Smart e-Claim AI.

### Changed
- **Audit Silang Gelombang 2 Pimpinan:**
  - Menyelaraskan 100% penamaan namespace 29 skema `mod_*.*` antara Sub-bab 6.1 dokumen `05` dan katalog 7 klaster dokumen `09`.
  - Memperjelas status akuisisi **AdMedika** *(eks-Telkom Group; resmi diakuisisi **Fullerton Health Group** pada Juni 2026)* pada dokumen `07` agar selaras dengan konteks `Host-to-Host REST API` eks-Telkom.
  - Memperbarui `docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md` dan `README.md` ke `v0.2.0-research` lengkap dengan 12 Agenda Keputusan Brainstorming Terstruktur.

## [v0.1.0-research] - 2026-12-12

### Added
- Menginisialisasi dossier riset mendalam pra-brainstorming menggunakan tim multi-agen `/swarm` (1 Pimpinan Validator + 6 Domain Expert) dengan horizon desain **2026–2036+ (>10 tahun)** dan kepatuhan retensi RME **≥25 tahun**:
  - `docs/research/01-regulasi-hukum-rme-pdp-akreditasi.md`: Pemetaan regulasi terverifikasi per Des 2026 (UU 17/2023, PP 28/2024, Permenkes 6/2026 pencabut 21 PMK, PMK 24/2022, UU PDP 27/2022 & PP 33/2026, SEB 5 Lembaga "No RME, No Claim", SE Dirjen Keslan RS.01.04/D/8399/2026, KMK 951/2026 SaMD, STARKES KMK 1596/2024, Kepgub Jabar 445/Kep.41-Dinkes/2026 & 900/Kep.1218-Yansos/2016, serta standar BSSN/ISO).
  - `docs/research/02-modul-klinis-rme-dan-spesialisasi-sidawangi.md`: Cetak biru modul klinis HIMSS EMRAM Stage 7 (EMPI, Antrol Task ID 1–7, Bed KRIS 12 kriteria, IGD/NEWS2, 13+ Poli Dynamic JSON Schema, Askep 3S, ICU/IBS/VK LCG, Closed-Loop Farmasi/BCMA, LIS/RIS-PACS/CSSD/Gizi/Rehab, Modul Unggulan Klinik Pagoda TB-MDR/BPaLM/VOT/Spirometri/Bronkoskopi, INM/IKP/PPRA, Portal PGHD/Telemedisin).
  - `docs/research/03-modul-backoffice-blud-erp-casemix.md`: Arsitektur Back-Office BLUD Pemprov Jawa Barat & Hospital ERP (RCM/Split Billing termasuk skema non-BPJS Jabar–Cirebon, Casemix dual-running INA-CBG/iDRG & Anti-Fraud, Dual-Ledger SAP Akrual PSAP 13 & SIPD-RI/SP3B-SP2B/Bank BJB H2H, CoreTax DJP, Remunerasi Pergub 33/2023, Supply Chain E-Katalog V6, BMD/ASPAK/CMMS, HRIS & Portal Dewas).
  - `docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md`: Cetak biru Integration Hub (Outbox CDC, DLQ, Circuit Breaker), bridging SATUSEHAT FHIR R4->R5 & ICD-11, BPJS lengkap, SITB Single-Input TB, SIRS v6, SISRUTE, BSrE BSSN v2 PAdES-LTV, Bank BJB, SIPD-RI, INAPROC, JDS/Sapawarga, LIS (ASTM/HL7 GeneXpert), DICOMweb/VNA, IEEE 11073 SDC, serta Hybrid openEHR + SMART on FHIR + CDS Hooks.
  - `docs/research/05-arsitektur-teknis-tech-stack-detail.md`: Evaluasi dan rekomendasi tech stack versi stabil Des 2026 (`Go 1.27.5`, `Python 3.15`, `React 19.3`, `TypeScript 6/7`, `Vite 8.4`, `Next.js 16.5`, `Flutter 3.50`, `PostgreSQL 18 CNPG`, `TimescaleDB 2.32`, `Valkey 9.2`, `NATS JetStream 2.15`, `Typesense 30.2`, `Ceph RGW 20.2 / SeaweedFS`, `Orthanc 1.13`, `ClickHouse 26.8 LTS`, `DuckDB 2.0 LTS`) hingga detail rekayasa terkecil (UUIDv7, HMAC Blind Index NIK, NTP lokal, locking, ledger append-only, Offline-First OPFS, Local Print Agent ZPL/ESC-POS, PDF/A-3).
  - `docs/research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`: Arsitektur Zero Trust & kontrol teknis PP 33/2026 (Keycloak, Cerbos/OPA ABAC+DS4P, Break-the-Glass, OpenBao v2.7.3 MPL 2.0, backup 3-2-1-1-0 LTO-9 air-gapped, 7 VLAN, TTIS/CSIRT 3×24 jam), topologi Hybrid Sovereign On-Prem HA + DR PDN/Diskominfo Jabar dengan proyeksi sizing 10–25 tahun (~95,4 TB / ~477 TB), serta roadmap evolusi 4 fase (Sovereign Medical AI, RTLS/RPM, BGSi WGS, Regional HIE Jabar, PQC FIPS 203/204/205).
  - `docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md`: Master Dossier sintesis lintas domain, laporan audit silang Pimpinan, dan 10 Agenda Keputusan Brainstorming Terstruktur.
  - `README.md`: Indeks navigasi proyek dan dokumentasi kesiapan fase brainstorming.

### Changed
- **Audit Silang Pimpinan:** Menyelaraskan seluruh 6 dokumen riset pada isu kepatuhan & keberlanjutan lisensi: koreksi nomor Kepgub BLUD (`900/Kep.1218-Yansos/2016`), status pencabutan PMK 755/2011 & PMK 49/2013 melalui Pasal 84 PMK 6/2026, adopsi terpadu mandat *"No RME, No Claim"* (SEB 5 Lembaga 30 Jul 2026 & SE Dirjen Keslan RS.01.04/D/8399/2026), standarisasi KMS open-source `OpenBao v2.7.3` (MPL 2.0) menggantikan HashiCorp Vault BSL & `Ceph RGW/SeaweedFS` menggantikan MinIO CE yang diarsipkan, serta penambahan dukungan klaim lintas Pemda non-BPJS Pemprov Jabar–Pemkab Cirebon.

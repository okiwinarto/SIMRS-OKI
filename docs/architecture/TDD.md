# TDD.md — Technical Design Document SIMRS UOBK RSD Sidawangi

**Proyek:** Mega Project SIMRS — UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Versi Dokumen:** `v1.0.0-blueprint` | **Terkait:** [`ARCHITECTURE.md`](../../ARCHITECTURE.md), [`DATA-MODEL.md`](DATA-MODEL.md), [`API-SPEC.md`](API-SPEC.md)  
**Target Stack Terkunci:** `ADR-002`, `ADR-003`, `ADR-005`, `ADR-007`, `ADR-010`, `ADR-011` (Desember 2026)

---

## 1. Blueprint Struktur Monorepo (`simrs-sidawangi`)

Seluruh kode sumber SIMRS dimiliki 100% oleh UOBK RSD Sidawangi / Pemprov Jawa Barat (**ADR-006**) dan dikelola dalam satu *monorepo* terstruktur agar kontrak Protobuf, OpenAPI, skema aturan CEL/OPA, dan *design tokens* selalu sinkron secara atomik:

```text
simrs-sidawangi/
├── ARCHITECTURE.md                  # C4 Enterprise & System Architecture
├── DESIGN.md                        # Clinical Precision UI/UX & Design Tokens
├── AGENTS.md                        # Konstitusi Rekayasa & 15 Hard Red Lines
├── README.md & CHANGELOG.md         # Navigasi Proyek & SemVer History
├── services/                        # Backend Go 1.27.5 & Python 3.15
│   ├── simrs-core/                  # Go Modular Monolith (cmd/server/, cmd/migrator/, cmd/worker/)
│   │   └── internal/
│   │       ├── platform/            # db(pgx+rls), auth(oidc/btg), outbox, nats, cel, opa, openfeature, registry(SPI)
│   │       └── modules/             # core, clinical, pharmacy, ancillary, billing, accounting, casemix, mod_*
│   ├── interop-hub/                 # Go 1.27.5 Integration Hub (SATUSEHAT, BPJS, E-Klaim, SITB, BSrE, SNAP BI, Multi-Payer)
│   ├── iomt-device-gateway/         # Go 1.27.5 Device Bridge (ASTM/HL7v2 LIS, DICOMweb Orthanc, IEEE 11073 SDC Wave 2)
│   ├── doc-signer-service/          # Typst 0.15.1 + Gotenberg 9.x -> PDF/A-3 -> BSrE PAdES-LTV -> S3 WORM
│   ├── simrs-device-agent/          # Go 1.27.5 Workstation Daemon (ZPL/TSPL, ESC/POS, FRISTA, NFC, ECR-to-EDC Wave 2)
│   └── ai-analytics-service/        # Python 3.15 + FastAPI 0.167 (Wave 2: Advisory CDI, CAD CXR TB, DuckDB/ClickHouse ETL)
├── apps/
│   ├── simrs-desk/                  # React 19.3 + TS strict + Vite 8.4 SPA Klinis, Dual-Pane Workbench & BLUD
│   └── patient-portal-kiosk/        # Next.js 16.5 LTS Portal Pasien, VOT TB-RO, & Kiosk APM
├── mobile/
│   └── sidawangi-bedside-app/       # Flutter 3.50.x Tablet/Handheld (BCMA, TTV/NEWS2, Visite, Home Care)
├── packages/
│   ├── proto/                       # Kontrak gRPC / ConnectRPC (dikelola Buf CLI v1.75+)
│   ├── openapi/                     # Spesifikasi OpenAPI 3.1 (JSON Schema Draft 2020-12)
│   ├── rules-cel/                   # Versioned CEL-Go & OPA Rego Rule Packs (BA Kesepakatan, KMKB, Pre-Claim)
│   └── design-tokens/               # Design Tokens Daylight & Night-Shift (#0F172A, Deep Pulmonary Teal)
├── deploy/                          # Helm/Kustomize, CloudNativePG 1.31, Cilium policies, Argo CD 3.6.6
└── tests/
    └── golden-claims/               # Golden Test Suite INA-CBG & iDRG + Anti-Fraud / Anti-Leading-Query Regression
```

---

## 2. Desain Backend Go (`Go 1.27.5`)

### 2.1 Transport, Error Handling & Type-Safe Database Access (`sqlc` + `pgx/v5`)

1. **HTTP Router & Internal RPC:**
   - **BFF / REST Eksternal (`/api/v1/...`):** `chi` (atau `echo`) dengan middleware berurutan: `OTelTrace` $\rightarrow$ `PIIAccessScrubLogger` $\rightarrow$ `OIDCAuth` $\rightarrow$ `FacilityAndPatientContextGuard` $\rightarrow$ `IdempotencyMiddleware` $\rightarrow$ `Cerbos/OPA PolicyCheck`.
   - **Internal Service-to-Service (`simrs-core` $\leftrightarrow$ `interop-hub` / `doc-signer-service` / `ai-analytics-service`):** **ConnectRPC / gRPC** di atas kontrak `packages/proto` (**Buf `v1.75+`**) dengan *mTLS* internal (Cilium/SPIFFE).
2. **Standar Error RFC 9457 (`application/problem+json`):**
   - Seluruh error HTTP menggunakan format seragam `{ type, title, status, detail, instance, correlation_id, violations }` tanpa pernah mengekspos pesan error SQL mentah, path direktori server, atau *stack trace*.
3. **Akses Data `sqlc` + `pgx/v5` & Penegakan PostgreSQL RLS Otomatis:**
   - **Dilarang keras** merangkai string SQL manual (`fmt.Sprintf`). Seluruh kueri ditulis sebagai file `.sql` terverifikasi saat *compile-time* oleh **`sqlc`**.
   - **Middleware Transaksi `WithTenantTx`:** Setiap transaksi database memanggil helper terpusat yang melakukan `BEGIN`, lalu mengeksekusi pernyataan sesi lokal sebelum kueri bisnis berjalan:
     ```go
     _, err = tx.Exec(ctx, `
         SELECT set_config('app.facility_id', $1, true),
                set_config('app.actor_id', $2, true),
                set_config('app.unit_ids', $3, true),
                set_config('app.btg_grant_id', $4, true)
     `, ac.FacilityID, ac.ActorID, ac.UnitIDsCSV, ac.BTGGrantID)
     ```
     Dengan `is_local = true`, konteks RLS otomatis terhapus saat `COMMIT`/`ROLLBACK` sehingga **nol risiko kebocoran sesi antar-request** di connection pool `pgxpool` / PgBouncer!

### 2.2 Penegakan Batas *Bounded Context* & Kontrak Extension SPI

- **Static Boundary Linter (`depguard` / `golangci-lint`):** Aturan linter CI memblokir paket `internal/modules/billing` mengimpor `internal/modules/clinical/repository` secara langsung. Komunikasi lintas konteks wajib memakai antarmuka domain di `internal/modules/<ctx>/contract/` atau *Outbox Event*.
- **Extension SPI (`internal/platform/registry`):**
  ```go
  type ModulePlugin interface {
      ID() string                                  // mis. "mod_mcu", "mod_cathlab"
      SchemaName() string                          // mis. "mod_mcu", "mod_cathlab"
      Migrations() fs.FS                           // Atlas/Goose SQL terisolasi ke search_path modul
      FlagKey() string                             // OpenFeature flag key pada Flipt 1.62.1
      Permissions() []PermissionDescriptor         // Disinkronkan ke Keycloak 26.8.2 / Cerbos
      Menus() []MenuDescriptor                     // Dipublikasikan dinamis ke React 19.3 Shell
      FormTemplates() []JSONSchemaTemplate         // Didaftarkan ke Dynamic Form Engine
      RegisterHTTP(r chi.Router)
      EventSubscriptions() []NATSSubscriptionSpec
  }
  ```
  - **Wave 2 Active:** Hanya `mod_mcu`, `mod_executive`, dan `mod_travel_vac` yang diaktifkan per `facility_id` di **Flipt `1.62.1`** setelah prasyarat operasional/izin terpenuhi (**ADR-005**).
  - **26 Modul *Dormant*:** Tetap terkompilasi terpisah tanpa tabel aktif hingga feature flag & migrasi skema khusus diaktifkan pada Fase 3–4.

### 2.3 Hybrid Dual-Layer Rules & Workflow Engine (`ADR-003`)

1. **Layer 1 Deterministik (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0`):**
   - **Rule Pack Repository (`casemix.rule_packs`):** Menyimpan ekspresi `cel-go` terversi untuk kaidah *BA Kesepakatan Kemenkes–BPJS*, gerbang *"No RME, No Claim"* (100% paritas E-Klaim $\leftrightarrow$ SATUSEHAT, SLA DPJP 1×24j/2×24j, TTE BSrE), serta aturan *Utilization Review* KMKB.
   - **Hot-Reload Tanpa Downtime:** Pembaruan rule pack yang telah lulus *Shadow Simulation* memancarkan pesan `casemix.rulepack.activated.v1` di NATS agar worker `simrs-core` mengompilasi ulang AST `cel-go` di memori secara atomik (*atomic pointer swap*) dalam $<5\text{ ms}$.
   - **Durable Workflow Engine (`go.temporal.io/sdk v1.52.0`):** Mengorkestrasi **5 Executable Clinical Pathway** awal di Wave 1 (TB-RO/TB Paru hingga 6–24 bulan, Pneumonia Berat/CAP, PPOK Eksaserbasi, Gagal Napas/ICU, SC/PONEK) maupun *Saga* jangka panjang. Setiap transisi hari/langkah menghasilkan Order Set CPOE/Lab/Askep 3S dan merekam *variance* real-time.
2. **Layer 2 Advisory AI (`Python 3.15 + FastAPI 0.167` — Wave 2 Pasca-DPIA PP 33/2026):**
   - Berjalan terpisah sebagai service inferensi privat on-premise; hanya mengembalikan kandidat temuan CDI/CAD dengan `evidence_ref` + `evidence_sha256` wajib, tidak pernah mengubah data klaim atau RME tanpa persetujuan eksplisit DPJP/Koder (**Red Line #6, #10, #15**).

---

## 3. Desain Frontend Klinis, Portal & Bedside Mobile

### 3.1 `apps/simrs-desk` (`React 19.3` + `TypeScript` strict + `Vite 8.4`)

- **Routing & Server-State:** **TanStack Router `v1.170.x`** (*type-safe URL search/path params* untuk mengunci konteks pasien di URL) + **TanStack Query `v5.108.x`** (Query Options API + invalidasi real-time via Server-Sent Events / WebSocket dari NATS).
- **Grid & Virtualisasi 60 FPS:** **TanStack Table `v9`** + **TanStack Virtual `v3` (`@tanstack/react-virtual 3.14.x`)** untuk daftar rawat inap, ratusan riwayat CPPT, stok farmasi batch FEFO, dan antrean klaim iDRG.
- **Form Engine Klinis Berkinerja Tinggi:** **React Hook Form `v7.93.x`** + **Zod `v4.6.x`** (`z.compile()` AOT parsing) + **Tailwind CSS `v4.3.5`** (`@theme` CSS tokens untuk Daylight & Night-Shift `#0F172A`, **Deep Pulmonary Teal**).
- **Dynamic JSON Schema Form Engine:** Merender formulir asesmen 13+ poliklinik spesialis dan modul ekspansi berdasarkan skema versi `(template_code, template_version)` (Draft 2020-12) sehingga arsip RME tahun 2026 tetap terbaca identik pada tahun 2051+.
- **Mekanisme Keselamatan Pasien & UX Klinis (`ADR-011`):**
  1. **Patient Context Banner Lock & Tab Isolation:** Konteks `(patient_id, encounter_id, context_nonce)` diikat ke URL tab + `sessionStorage` (bukan `localStorage` global). Setiap mutasi API mengirim `X-Context-Patient-Id` & `X-Context-Encounter-Id`; backend membalas `409 Conflict` bila tidak cocok.
  2. **Keyboard-First & Barcode Intercept:** `Ctrl+K` Command Palette, navigasi tab terurut, serta pendengar *barcode prefix/suffix* (`STX`/`ETX`) via `simrs-device-agent` agar pindaian gelang tidak masuk ke input teks bebas.
  3. **3-Tier Anti-Alert-Fatigue CDSS:** Tier 1 *Blocking Modal* (<5% alert: anafilaksis, dosis lethal, *Bedaquiline + QTc >500ms*); Tier 2 *Non-Blocking Inline Banner*; Tier 3 *Clinical Evidence Chips* pasif non-intrusif (tanpa *financial prompting*).
  4. **Dual-Pane Claim Optimization Workbench:** Menampilkan 3 panel sinkron untuk Koder/TKMKB (`READ_ONLY_CLAIM_EVIDENCE`): (1) *Highlighted Evidence Inspector* klik-langsung ke RME asli, (2) *Matriks Ganda INA-CBG + Special CMG vs iDRG 7-Digit CL 0–4* dengan `validcode`/`accpdx` & *unspecified-code guard*, dan (3) *Gap & What-If Simulator* + *Non-Leading Query* + *Pre-Claim Gate Checklist*.

### 3.2 `apps/patient-portal-kiosk` (`Next.js 16.5 LTS`) & `mobile/sidawangi-bedside-app` (`Flutter 3.50.x`)

- **Portal Pasien & APM Kiosk (`Next.js 16.5 LTS`):** SSR/Hybrid untuk pendaftaran mandiri, cek antrean Mobile JKN, **VOT (*Video Observed Therapy*) TB-RO**, akses hasil lab/resume terverifikasi, serta pembayaran digital patuh **PCI-DSS v4.0.1 SAQ A** (*Hosted Payment Fields* + CSP/SRI).
- **Bedside App Perawat & Dokter (`Flutter 3.50.x`):** Memanfaatkan *Impeller rendering engine*, `SQLCipher` offline lokal terenkripsi untuk jadwal UDD/ODD bangsal, kamera barcode/DataMatrix 60fps untuk **BCMA** (scan gelang pasien + scan obat FEFO + Double-Check High-Alert), input TTV/NEWS2, Visite Dokter, serta modul Home Care; seluruh tombol aksi klinis berstandar ukuran sentuh $\ge 44 \times 44\text{ px}$ (**WCAG 2.2 AA SC 2.5.8**).

---

## 4. Pipeline Transactional Outbox CDC $\rightarrow$ NATS $\rightarrow$ Preview & ClickHouse

```mermaid
flowchart LR
    DB["PostgreSQL 18 HA\n(ACID Commit + Outbox Row)"]
    Relay["pgoutput CDC Relay\n(Fallback: SKIP LOCKED)"]
    NATS["NATS JetStream 2.15.3\n(Streams: clinical.*, billing.*, casemix.evidence.*, interop.outbox.*)"]
    Debounce["Debouncer 30-60 dtk (Configurable)\nper claim_episode_id"]
    CEL["cel-go v0.31.0 + OPA v1.23.1\n(BA Kesepakatan & Trigger CDI)"]
    Preview["Low-Priority Worker\n(Max 8-16 Konkuren + Circuit Breaker)"]
    Hub["interop-hub (Go 1.27.5)\n(SATUSEHAT, BPJS, E-Klaim, SITB, BSrE, SNAP BI)"]
    CH["ClickHouse 26.8 LTS\n(ReplacingMergeTree OLAP: SIRS, ABC, Leakage)"]

    DB --> Relay --> NATS
    NATS --> Hub
    NATS --> Debounce --> CEL --> Preview --> Hub
    NATS --> CH
```

1. **Zero Data Loss Outbox:** Setiap mutasi penting menulis ke `interop_outbox.outbox_events` di dalam transaksi DB yang sama. Relay `pgoutput` membaca WAL PostgreSQL secara kontinu (`<10 ms`); jika relay WAL sempat restart, job fallback menjalankan `SELECT ... FOR UPDATE SKIP LOCKED` agar tidak ada event yang tertinggal.
2. **Taksonomi Subject NATS JetStream `2.15.3`:**
   - `clinical.encounter.finalized.v1` $\rightarrow$ `interop-hub` (SATUSEHAT Bundle) + `doc-signer-service` (PDF/A-3 TTE) + `casemix`.
   - `pharmacy.dispense.committed.v1` $\rightarrow$ `billing` (Auto-Charge) + `accounting` (Jurnal SAP Persediaan) + `interop-hub` (Apotek Online & SATUSEHAT `MedicationDispense`).
   - `casemix.evidence.updated.v1` $\rightarrow$ *Debouncer 30–60 detik* $\rightarrow$ `cel-go` evaluator $\rightarrow$ *Shadow Preview Worker* ke container E-Klaim NCC (**dilarang memanggil `claim_final`**) $\rightarrow$ `casemix.dual_grouping_snapshots` $\rightarrow$ SSE push ke Dual-Pane Workbench.
   - `mod.<modul>.<event>.v1` $\rightarrow$ *Auto-Charge Capture*, stok konsinyasi, dan pelaporan regulasi modul ekspansi.
   - `dlq.<domain>.v1` $\rightarrow$ menampung pesan gagal setelah `MaxDeliver` habis, lengkap dengan antarmuka **Re-Sync & Replay Console** untuk operator IT/Casemix.
3. **Offloading OLAP (`ClickHouse 26.8 LTS` + `DuckDB 2.0.1 LTS`):** Data transaksional mengalir ke ClickHouse secara asinkron untuk dasbor BOR/ALOS/TOI, SIRS v6, Unit Cost ABC, dan *CMI-Adjusted VBHC* agar **0%** beban analitik menyentuh PostgreSQL OLTP. Riset klinis & arsip dingin diekspor ke Parquet ter-pseudonimisasi untuk kueri **DuckDB `2.0.1 LTS`**.

---

## 5. Ketahanan Transaksi: Concurrency Control, Idempotency & Offline-First

### 5.1 Concurrency Control & Idempotency

| Operasi | Mekanisme Teknis | Perilaku Konflik |
| :--- | :--- | :--- |
| **CPPT / Asesmen / Claim Episode** | **Optimistic Locking** (`version BIGINT` + HTTP header `If-Match`) | `UPDATE ... WHERE id=$1 AND version=$2`; 0 baris terdampak memicu `412 Precondition Failed` + tampilan *Side-by-Side Diff Merge* di UI. |
| **Pemotongan Stok Batch FEFO** | **Pessimistic Row Lock Deadlock-Free** (`ORDER BY batch_id ASC FOR UPDATE`) | Mengurutkan ID batch secara menaik sebelum mengunci baris mencegah *circular deadlock*, wajib menulis jurnal mutasi di `pharmacy.stock_ledger`. |
| **Penomoran SEP / Faktur / Slot OK** | **PostgreSQL Advisory Lock** (`pg_advisory_xact_lock`) | Menjamin urutan fiskal *gapless* untuk audit BPK/BLUD dan mencegah alokasi ganda jadwal ruang operasi IBS / Cath Lab. |
| **Seluruh Endpoint Mutasi** | **`Idempotency-Key` (UUIDv7)** + hash SHA-256 payload | Kunci sama + hash sama $\rightarrow$ kembalikan respons tersimpan; kunci sama + hash beda $\rightarrow$ `422 Unprocessable Entity`; sedang diproses $\rightarrow$ `409 Conflict`. |
| **Anti-Salah-Pasien Multi-Tab** | Header **`X-Context-Patient-Id`** & **`X-Context-Encounter-Id`** | Ketidakcocokan dengan payload route/body langsung memblokir mutasi dengan **`409 Context Mismatch`**. |

### 5.2 Offline-First Resilience (`Serwist 9.x` + `SQLite Wasm 3.55.0` OPFS) & Mobile Edge Sync

- **Web RME Offline (IGD, Farmasi, Bangsal):** **Serwist `v9.x`** men-*cache* App Shell + daftar kode KFA/ICD; **SQLite Wasm `3.55.0-build1`** dengan VFS **`opfs-sahpool` / `opfs-wl`** menyimpan data *Active Unit Cohort* (hanya 40–100 pasien yang dirawat aktif di unit login).
- **Enkripsi Sesi UU PDP:** Setiap baris yang ditulis ke OPFS dienkripsi di memori browser memakai **WebCrypto `AES-256-GCM`** dengan *ephemeral session DEK* (di-*zeroize* otomatis saat logout/idle timeout 120–180 detik). PC Kiosk publik **dilarang keras** mengaktifkan cache offline data pasien.
- **Batasan Legal Mode Offline:** Diizinkan membaca ringkasan alergi/medis & mencatat draft TTV/observasi (`client_seq` + deteksi *clock-skew*); **dilarang** memfinalisasi pemotongan stok FEFO, menerbitkan SEP, void kasir, maupun membubuhkan TTE BSrE secara offline.
- **Disconnected Edge Sync (`mod_mobile_clinic.*`):** Bus Rontgen & TCM keliling menggunakan daemon Go + `SQLCipher` lokal di atas partisi `LUKS2 + TPM 2.0`, mini-Orthanc, dan AI CAD TB on-board; saat mendapat sinyal kembali, menyinkronkan antrean via terowongan **mTLS** dan rekonsiliasi EMPI otomatis.

---

## 6. Periferal Klinik, PDF/A-3, Observability & CI/CD Gates

### 6.1 `simrs-device-agent`, Cetak ZPL/ESC-POS, `ECR-to-EDC` & PDF/A-3 BSrE

- **Local Workstation Daemon (`simrs-device-agent`, Go `1.27.5`):** Berjalan di `wss://127.0.0.1:9443` dengan verifikasi token HMAC bertanda tangan server SIMRS (plus opsi **QZ Tray** atau **WebUSB/WebSerial** di Chromium):
  - **Wave 1 (`ADR-010`):** Cetak senyap **ZPL II/TSPL 300 DPI** (gelang pasien, etiket obat lengkap LASA/High-Alert & QR BCMA, label tabung lab & sputum TCM GeneXpert), **ESC/POS** (struk APM/kasir), *Barcode Wedge Prefix Intercept* (`STX`/`ETX`), **Signature Pad** (e-Consent), **NFC Smartcard** Tap-and-Go (`ADR-011`), e-KTP SAM, serta integrasi kamera/sidik jari **FRISTA BPJS**.
  - **Wave 2 (`ADR-004` & `ADR-010`):** Driver lokal **`ECR-to-EDC`** (USB Virtual COM / RS-232 / TCP LAN pada **`VLAN-55`** atau Cloud Push ePOS) mengirim nominal tagihan persis ke mesin EDC dan hanya menerima metadata aman (`ApprovalCode`, `RRN`, `TraceNo`, `MaskedPAN`)—**nol PAN penuh/CVV/PIN di SIMRS** (**PCI-DSS v4.0.1**).
- **Document & Signer Pipeline (`doc-signer-service`):** **Typst `0.15.1`** merender dokumen klinis deterministik $<50\text{ ms}$ (didukung **Gotenberg `9.x`** `litho` untuk HTML kompleks) $\rightarrow$ keluaran standar arsip **PDF/A-3** (menyematkan FHIR JSON/XML terstruktur) $\rightarrow$ penandatanganan **BSrE BSSN API v2 (`PAdES-LTV`)** yang membenamkan rantai sertifikat Root BSSN + respons OCSP/CRL agar validitas tetap centang hijau >25 tahun $\rightarrow$ disimpan ke **Ceph RGW `20.2.x` / SeaweedFS S3 WORM (`COMPLIANCE Mode`)**.

### 6.2 Observability, Zero-Downtime Migration & CI/CD Supply-Chain

1. **Observability Bebas PII:** **OpenTelemetry (`Core 1.49.0` / Collector `0.167.0`)** menyebarkan W3C `traceparent` + `X-Correlation-Id` end-to-end ke **VictoriaMetrics `1.158.0`**, **Grafana `13.4.0`**, **Grafana Loki `3.7.11`**, dan **Grafana Tempo `3.1.0`**. Middleware *automated PII scrubbing* wajib menghapus NIK, nama pasien, status HIV/TB-MDR, passphrase BSrE, dan PAN dari seluruh log/trace.
2. **Expand-and-Contract Zero-Downtime DB Migration:** Seluruh migrasi **Atlas/Goose** melewati linter CI yang mewajibkan `SET lock_timeout = '2s'`, `CREATE INDEX CONCURRENTLY`, constraint `NOT VALID` lalu `VALIDATE CONSTRAINT`, serta penghapusan kolom usang baru dilakukan setelah seluruh pod lama berhenti.
3. **Mandatory CI Gates (`AGENTS.md` Pasal 4.3):**
   - **Go:** `go test ./... -race`, `golangci-lint run` (termasuk cek batas *Bounded Context*), `govulncheck ./...`
   - **Frontend:** `pnpm lint`, `pnpm typecheck`, `pnpm test` (**Vitest `5.1.x`**), `pnpm build`, `pnpm audit --prod`
   - **Mobile:** `flutter analyze`, `flutter test`
   - **Python:** `ruff check .`, `pytest`, `pip-audit`
   - **Claim Engine Regression:** Seluruh skenario pada `tests/golden-claims/` (INA-CBG + iDRG + BA Kesepakatan + Anti-Leading-Query + Anti-Upcoding) wajib **100% PASS** sebelum setiap rilis casemix!
   - **GitOps & Supply-Chain:** **Playwright `1.66.0`** E2E, **k6 `2.4.0`** load/chaos, **Trivy** scan (nol CVE Critical/High), **SBOM**, tanda tangan **Cosign**, mirror ke **Harbor Private Registry**, dan sinkronisasi **Argo CD `3.6.6`**.

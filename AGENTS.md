# AGENTS.md — Konstitusi Rekayasa & Panduan Multi-Agent SIMRS UOBK RSD Sidawangi

**Proyek:** Mega Project SIMRS — UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Versi Blueprint:** `v1.0.0-blueprint` | **Horizon Desain:** 2026–2036+ (Retensi RME ≥ 25 Tahun hingga 2051+)  
**Fungsi Berkas:** Instruksi wajib (*canonical source of truth*) bagi seluruh *software engineer*, arsitek, QA, DevSecOps, maupun *AI coding agent* yang berkontribusi pada repositori ini.

---

## 1. Keputusan Arsitektur Terkunci (`ADR-001` s.d. `ADR-012`)

Setiap agent/developer **DILARANG** mengubah asumsi di bawah ini tanpa persetujuan resmi pemilik proyek (rujuk detail lengkap di [`docs/adr/ADR-001-to-012-DECISION-LOG.md`](docs/adr/ADR-001-to-012-DECISION-LOG.md)):

| ADR | Keputusan Terkunci | Ringkasan Operasional untuk Implementasi |
| :--- | :--- | :--- |
| **ADR-001** | Peluncuran Bertahap 2027 | **Wave 1 MVP:** RME Inti (EMPI, IGD, Poli, Pagoda TB-RO, Ranap, ICU, Farmasi BCMA, LIS, Orthanc PACS), Bridging Wajib, Billing BLUD, & **Flagship Optimalisasi Klaim Deterministik INA-CBG/iDRG**. **Wave 2:** ERP Penuh, KMKB/VBHC, Multi-Payer, Quick-Win Rebana, Advisory AI. **Wave 3–4:** 26 modul ekspansi *dormant* & HIE/PQC. |
| **ADR-002** | Tech Stack Resmi | **Backend Core/Interop/IoMT/Device Agent:** `Go 1.27.5` (`chi`/`ConnectRPC`/`sqlc`/`pgx/v5`). **AI/Analytics:** `Python 3.15` + `FastAPI 0.167`. **Frontend RME:** `React 19.3` + `TypeScript` *strict* + `Vite 8.4` + `TanStack (Router/Query/Table/Virtual)` + `RHF` + `Zod` + `Tailwind 4.3.5`. **Portal/Kiosk:** `Next.js 16.5 LTS`. **Bedside Mobile:** `Flutter 3.50`. **Data:** `PostgreSQL 18 HA` (`CloudNativePG 1.31.0`) + `TimescaleDB 2.32.2` + `pgvector 1.0.0+`, `Valkey 9.2.2`, `NATS JetStream 2.15.3`, `Typesense 30.2`, `Ceph RGW 20.2.x` / `SeaweedFS`, `Orthanc 1.13.1`, `ClickHouse 26.8 LTS` + `DuckDB 2.0.1 LTS`. **Security/Ops:** `Keycloak 26.8.2`, `Cerbos/OPA`, `OpenBao v2.7.3`, `OpenFeature + Flipt 1.62.1`, `Typst 0.15.1 + Gotenberg 9.x`. *(Dilarang memakai MinIO CE, Redis BSL, HashiCorp Vault BSL, atau Unleash).* |
| **ADR-003** | Optimalisasi Klaim Flagship | **Wave 1:** Full Dual-Engine Deterministik (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0` + E-Klaim v5.10+/v6.x *Shadow Preview* INA-CBG & iDRG + *Dual-Pane Claim Optimization Workbench* + *Point-of-Care CDI Evidence Chips* + 5 *Executable CP* Paru/ICU). **Wave 2:** Layer 2 Advisory AI NLP On-Premise (`Python 3.15`) setelah pengesahan DPIA PP 33/2026. |
| **ADR-004** | Prioritas Bridging & Payment | **Wave 1:** SATUSEHAT RME (22 resource FHIR R4/R5), BPJS + E-Klaim Dual-Running, SITB, BSrE v2, Dukcapil, Bank BJB H2H RKUD + QRIS `SNAP BI` (*mandatory auto-settlement*), & Non-BPJS Pemprov Jabar–Cirebon. **Wave 2:** `JR-Care`/IRSMS, `e-PLKK` BPJSTK, TPA/Asuransi (`AdMedika`, `Mandiri Inhealth COB`, `Owlexa`, `Taspen`, `Asabri`), Multi-Bank SNAP BI Aggregator, & `ECR-to-EDC`. |
| **ADR-005** | Modul Ekspansi 29 (`mod_*`) | **Quick-Win Wave 2:** `mod_mcu.*` (MCU Korporasi Rebana + PAK `e-PLKK`), `mod_executive.*`, `mod_travel_vac.*` (`e-ICV Sinkarkes`). **26 modul lainnya** wajib tetap *dormant* di belakang *Extension SPI* & *Feature Flag* hingga prasyarat legal Fase 3–4 terpenuhi. |
| **ADR-006** | Kepemilikan Kode & Tim | 100% *source code* milik UOBK RSD Sidawangi / Pemprov Jawa Barat, dikembangkan oleh Tim IT Internal RS + Developer/Konsultan Dedikasi menggunakan alur kerja *AI-assisted engineering* terstruktur. |
| **ADR-007** | Multi-Facility Readiness | Deployment dedikasi RSD Sidawangi, namun **WAJIB menyertakan `facility_id` + PostgreSQL RLS sejak migrasi DB Hari ke-1** pada semua tabel tenant/klinis/keuangan. |
| **ADR-008** | Topologi HA/DR Sovereign | **Hybrid Sovereign On-Premise HA** (4-Node Proxmox `9.3` + Ceph `20.2` + Talos/RKE2 + CNPG `1.31.0`, nol ketergantungan ISP) + **Warm Sovereign DR** (PDN/Diskominfo Jabar) + **LTO-9 Air-Gapped 3-2-1-1-0**. |
| **ADR-009** | Strategi Migrasi Data | **Full Historical ETL Migration + Parallel Run (14–30 Hari):** Migrasi penuh riwayat RME & transaksi lama ber-checksum SHA-256 + uji jalan paralel otomatis sebelum *cutover*. |
| **ADR-010** | IoMT & Periferal | **Wave 1:** LIS Bidirectional (GeneXpert TCM, Hematologi, Kimia, AGD), Orthanc PACS (DR, CT, Bronkoskopi H.265, Spirometri), & `simrs-device-agent` (ZPL, FRISTA). **Wave 2:** `IEEE 11073 SDC` ICU & `ECR-to-EDC` kasir. |
| **ADR-011** | UI/UX & Auth Lapangan | **Clinical Precision Editorial + Night-Shift Adaptive:** Daylight Slate/Ivory + aksen **Deep Pulmonary Teal**, Night-Shift **`#0F172A` WCAG 2.2 AA** (*anti-AI-slop* mutlak), *Keyboard-First 3-Column*, Auth **FIDO2 Passkey / Smartcard NFC Tap-and-Go**, & **Tablet Flutter BCMA** ($\ge 44\text{px}$). |
| **ADR-012** | Tata Kelola Dokumentasi & Git | SemVer ketat (`v1.0.0-blueprint`), `.gitignore` anti-bocor, sinkronisasi `CHANGELOG.md` + `README.md` + tag Git pada setiap rilis terverifikasi. |

---

## 2. Struktur Target Monorepo (`SIMRS-SIDAWANGI`)

```text
simrs-sidawangi/
├── ARCHITECTURE.md                  # C4 Enterprise & System Architecture
├── DESIGN.md                        # Clinical Precision UI/UX & Design Tokens
├── AGENTS.md                        # Konstitusi Rekayasa ini
├── README.md                        # Peta Navigasi Utama Proyek
├── CHANGELOG.md                     # Catatan Versi SemVer
├── .gitignore & .env.example        # Kebersihan Secret & Template Konfigurasi
├── docs/
│   ├── adr/                         # ADR-001 s.d. ADR-012
│   ├── business/                    # MRD.md & BRD.md
│   ├── product/                     # PRD.md & FRD.md
│   ├── architecture/                # TDD.md, API-SPEC.md, DATA-MODEL.md
│   ├── governance/                  # SECURITY-COMPLIANCE.md
│   ├── qa/                          # TEST-STRATEGY.md
│   ├── ops/                         # INFRA-DEPLOYMENT-RUNBOOK.md
│   ├── research/                    # Dossier Riset Gelombang 1-3 (00 s.d. 10)
│   └── IMPLEMENTATION-ROADMAP.md    # WBS & Peta Jalan 2026-2036+
├── services/                        # Backend Go 1.27.5 & Python 3.15
│   ├── simrs-core/                  # Modular Monolith (cmd/, internal/modules/{core,clinical,pharmacy,billing,accounting,casemix,mod_*})
│   ├── interop-hub/                 # Integration Hub (SATUSEHAT, BPJS, E-Klaim v5.10+/v6.x, SITB, BSrE, SNAP BI, Multi-Payer)
│   ├── iomt-device-gateway/         # ASTM/HL7 LIS, DICOMweb/Orthanc, IEEE 11073 SDC
│   ├── doc-signer-service/          # Typst 0.15.1 + Gotenberg 9.x -> PDF/A-3 -> BSrE PAdES-LTV
│   ├── simrs-device-agent/          # Local Workstation Daemon (ZPL/TSPL, FRISTA, NFC, ECR-to-EDC)
│   └── ai-analytics-service/        # Python 3.15 + FastAPI 0.167 (Wave 2 Advisory CDI, CAD CXR, DuckDB/ClickHouse ETL)
├── apps/
│   ├── simrs-desk/                  # React 19.3 + Vite 8.4 Klinis SPA, Dual-Pane Claim Workbench & BLUD Desk
│   └── patient-portal-kiosk/        # Next.js 16.5 LTS Portal Pasien, VOT TB-RO & APM Kiosk
├── mobile/
│   └── sidawangi-bedside-app/       # Flutter 3.50.x Tablet/Handheld (BCMA, TTV/NEWS2, Visite, Home Care)
├── packages/                        # Shared Protobuf/ConnectRPC, OpenAPI, Rule Packs (CEL/OPA), Design Tokens
├── deploy/                          # Kubernetes Helm/Kustomize, CNPG manifests, Cilium policies, Argo CD
└── tests/
    └── golden-claims/               # Golden Test Suite INA-CBG & iDRG + Anti-Fraud Regressions
```

---

## 3. Lima Belas Garis Merah Mutlak (*15 Hard Red Lines*)

Setiap PR, *migration*, dan kode baru **WAJIB DITOLAK** saat *code review* maupun CI jika melanggar salah satu dari 15 garis merah ini (detail di `docs/governance/SECURITY-COMPLIANCE.md`):
1. **TIDAK ADA `DELETE` / `UPDATE` destruktif pada catatan klinis RME final** — wajib *append-only* + **Addendum** ber-TTE BSrE (`BEFORE UPDATE OR DELETE` trigger di PG 18).
2. **TIDAK ADA PHI/RME/DICOM/NIK dikirim ke luar yurisdiksi Indonesia** — nol panggilan API AI/LLM cloud asing (PP 71/2019 Ps. 20, PP 28/2024 Ps. 966, UU PDP Ps. 56).
3. **TIDAK ADA gambar tanda tangan PNG/JPEG** sebagai pengganti TTE Tersertifikasi **BSrE BSSN** untuk dokumen hukum/klaim.
4. **TIDAK ADA akses RME tanpa relasi perawatan aktif** atau tanpa mekanisme **Break-the-Glass** berbatas waktu & ber-alert ke DPO.
5. **TIDAK ADA data identitas pasien (PII/PHI)** pada portal publik PPID/Open Data, log aplikasi (`Loki/OTel`), maupun *error response* HTTP.
6. **TIDAK ADA AI klinis/diagnostik aktif** tanpa izin edar **SaMD (KMK 951/2026)** (bila berlaku), DPIA **PP 33/2026**, dan *Human-in-the-Loop Sign-Off* DPJP.
7. **TIDAK ADA *silent breach*** — insiden kebocoran memicu *playbook* notifikasi **$\le 3 \times 24$ jam (72 jam)**.
8. **TIDAK ADA pencampuran laporan IKP (PMK 11/2017)** ke tabel/berkas RME klinis pasien.
9. **TIDAK ADA eksekusi CPOE/resep/tindakan** bila **STR/SIP/RKK/SPK** kedaluwarsa di HRIS.
10. **TIDAK ADA pengodean fiktif/tanpa bukti** — setiap saran AI/NLP wajib mengikat `evidence_ref` + SHA-256 dokumen RME (`08` & `10`).
11. **TIDAK ADA `claim_final` JKN** bila "No RME, No Claim" gagal (SLA DPJP 1×24j/2×24j, TTE BSrE, atau paritas 100% E-Klaim <-> SATUSEHAT gagal).
12. **TIDAK ADA pengendapan dana BLUD** di agregator swasta (wajib *auto-settlement* Bank BJB per Permendagri 79/2018 Ps. 70) dan **NOL penyimpanan PAN/CVV/PIN kartu** (PCI-DSS v4.0.1).
13. **TIDAK ADA paparan diagnosis rinci ke Portal HRD MCU** (hanya status *Fit-to-Work*) atau ke TPA tanpa *explicit consent* & minimisasi data.
14. **TIDAK ADA eksekusi klinis peserta didik tanpa *Co-Sign* TTE DPJP** atau operasi alat radiasi tanpa izin aktif **BALIS BAPETEN / SIB PPR**.
15. **TIDAK ADA *Upcoding Bias* maupun *Leading Query* dalam Optimalisasi Klaim (`Red Line #15` — PMK 16/2019, PMK 26/2021, PMK 3/2023):** Dilarang mengoptimalkan/mengurutkan kode berdasarkan tarif tertinggi tanpa memenuhi **4 syarat kumulatif bukti klinis**; dilarang menaikkan kelas pasien Kelas 3/PBI ke VIP atau melebihi batas selisih 75% Kls 1 (`Ps. 48`); seluruh `preview_grouping`, query CDI, dan `reedit_claim` wajib masuk ke `audit.claim_optimization_ledger` (*hash-chained*).

---

## 4. Standar Engineering, Keamanan Kode & Verifikasi

1. **Disiplin Skema & Transaksi Database:**
   - Wajib pakai **`UUIDv7`**, kolom **`facility_id` + PostgreSQL RLS**, `TIMESTAMPTZ (UTC)` (tersinkronisasi NTP Stratum-2 lokal), serta `sqlc` + `pgx/v5` (*no raw concatenated SQL*).
   - Dilarang melakukan SQL `JOIN` lintas batas *Bounded Context* `mod_*.*` ke `clinical.*` atau `billing.*` — berkomunikasi lewat `Outbox CDC` + **NATS JetStream**.
   - Mutasi finansial, FEFO farmasi, & slot jadwal wajib memakai **`Idempotency-Key`** dan *Row/Advisory Locks*; CPPT memakai *Optimistic Locking (`version`)*; setiap endpoint RME wajib memvalidasi header **`X-Context-Patient-Id`** (`409` jika silang tab).
2. **Zero Secrets & Clean Diffs:**
   - Dilarang keras menaruh API key, password DB/BJB/BPJS/E-Klaim, passphrase BSrE, maupun sertifikat `.pem/.key` di kode sumber, konfigurasi Git, `.env.example`, atau log. Seluruh rahasia runtime disuntikkan dari **OpenBao `v2.7.3`**.
   - Dilarang membuat placeholder `TODO`, `TBD`, atau `FIXME` di dokumen maupun kode produksi yang di-*merge* ke `main`.
3. **Verifikasi Wajib Sebelum Commit/Merge (`CI Gates`):**
   - **Go (`simrs-core`, `interop-hub`, `iomt-gateway`):** `go test ./... -race`, `golangci-lint run`, `govulncheck ./...`
   - **Frontend (`simrs-desk`, `patient-portal-kiosk`):** `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`, `pnpm audit --prod` (atau `npm audit --omit=dev`)
   - **Mobile (`Flutter 3.50`):** `flutter analyze`, `flutter test`
   - **Python (`ai-analytics-service`):** `ruff check .`, `pytest`, `pip-audit`
   - **Claim Engine Regression:** Seluruh skenario pada `tests/golden-claims/` (*INA-CBG + iDRG + BA Kesepakatan + Anti-Leading-Query*) wajib **100% PASS** sebelum rilis casemix.
   - **Security/Container:** `trivy fs .` / `trivy image`, pembuatan SBOM + tanda tangan `cosign`.
4. **Git & Semantic Versioning:**
   - Ikuti **Conventional Commits** (`feat(casemix): ...`, `fix(rme): ...`, `docs(adr): ...`), perbarui `CHANGELOG.md` pada setiap milestone, dan buat tag SemVer yang sinkron dengan `README.md`.

---

## 5. Peta Referensi Dokumen Lengkap

* **Arsitektur & Desain:** [`ARCHITECTURE.md`](ARCHITECTURE.md) | [`DESIGN.md`](DESIGN.md) | [`docs/adr/ADR-001-to-012-DECISION-LOG.md`](docs/adr/ADR-001-to-012-DECISION-LOG.md)
* **Spesifikasi Produk & Bisnis:** [`docs/business/MRD.md`](docs/business/MRD.md) | [`docs/business/BRD.md`](docs/business/BRD.md) | [`docs/product/PRD.md`](docs/product/PRD.md) | [`docs/product/FRD.md`](docs/product/FRD.md)
* **Spesifikasi Teknis & Data:** [`docs/architecture/TDD.md`](docs/architecture/TDD.md) | [`docs/architecture/DATA-MODEL.md`](docs/architecture/DATA-MODEL.md) | [`docs/architecture/API-SPEC.md`](docs/architecture/API-SPEC.md)
* **Kepatuhan, QA, Operasi & Roadmap:** [`docs/governance/SECURITY-COMPLIANCE.md`](docs/governance/SECURITY-COMPLIANCE.md) | [`docs/qa/TEST-STRATEGY.md`](docs/qa/TEST-STRATEGY.md) | [`docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md`](docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md) | [`docs/IMPLEMENTATION-ROADMAP.md`](docs/IMPLEMENTATION-ROADMAP.md)
* **Landasan Riset Mendalam:** [`docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md`](docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md) (merangkum Dokumen `01` s.d. `10`).

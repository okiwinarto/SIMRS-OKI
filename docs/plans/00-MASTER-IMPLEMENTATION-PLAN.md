# Master Implementation Plan (P01–P18) — Mega Project SIMRS UOBK RSD Sidawangi

> **Pendekatan Rekayasa:** **Spec-Driven Agentic Engineering (Antigravity 100%)** berbasis [`AGENTS.md`](../../AGENTS.md), [`FRD.md`](../product/FRD.md), [`ARCHITECTURE.md`](../../ARCHITECTURE.md), [`DATA-MODEL.md`](../architecture/DATA-MODEL.md), [`API-SPEC.md`](../architecture/API-SPEC.md), [`TDD.md`](../architecture/TDD.md), dan [`DESIGN.md`](../../DESIGN.md).  
> **Versi Rencana:** `v1.1.1-plans` | **Basis Blueprint:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026

---

## 1. Mengapa Proyek Dipecah Menjadi 18 Bagian Kecil (`P01`–`P18`)

Membangun seluruh **126 Functional Requirements (`FR-001`–`FR-126`)**, **42 titik bridging**, dan **29 modul ekspansi** sekaligus akan membebani konteks kerja agen, memicu regresi lintas-domain, dan berisiko gagal mengejar tenggat hukum keras **1 Januari 2027**, **16 Januari 2027** (`PP 33/2026`), dan **Juni/Juli 2027** (*"No RME, No Claim"*).

Oleh karena itu, pengembangan dipecah menjadi **18 Bagian Terisolasi (*Modular Parts* `P01`–`P18`)** yang memiliki batas tegas:
1. **Satu Bagian = Satu Sesi Antigravity Bersih:** Tiap bagian memiliki ruang lingkup 5–8 task kecil dan dapat diuji tuntas secara mandiri (*independently testable deliverable*). Setelah satu bagian selesai, lolos CI, dan di-*commit* ke Git, mulai sesi baru atau jalankan `/compact` sebelum berlanjut ke bagian berikutnya.
2. **Just-in-Time Micro-Plans:** Rencana TDD rinci untuk **`P01`** dan **`P02`** sudah tersedia sekarang agar bisa langsung dieksekusi. Rencana rinci untuk **`P03`–`P18`** diterbitkan tepat sebelum masing-masing bagian dikerjakan (*Just-in-Time*) supaya mengacu pada nama simbol, file, dan migrasi aktual hasil bagian sebelumnya—bebas dari ketidaksinkronan kontrak.
3. **Nol "Vibe Coding Buta":** Setiap baris kode tunduk pada siklus **TDD (tulis test gagal $\rightarrow$ lihat gagal $\rightarrow$ implementasi minimal $\rightarrow$ lolos test $\rightarrow$ *commit*)**, aturan **15 Garis Merah Mutlak (`AGENTS.md`)**, dan **Quality Gate CI** per stack.

---

## 2. Grafik Ketergantungan & Jalur Paralel (`P01` s.d. `P18`)

Bagian pada cabang yang sama dapat dikerjakan paralel atau berurutan tanpa saling memblokir setelah prasyarat intinya selesai:

```mermaid
flowchart TD
    P01["P01: Monorepo, Dev Sandbox, PG 18 RLS, Red Line #1 & SPI<br/>(Fondasi Wajib)"] --> P02["P02: Design Tokens, Night-Shift & React 19.3 RME Shell<br/>(Track B)"]
    P01 --> P03["P03: IAM Keycloak/Cerbos, FIDO2/NFC, BTG & Credential Gate<br/>(Track A)"]
    P02 --> P04["P04: Front-Office, EMPI Damm/Luhn, Antrol 1-7 & Bed KRIS"]
    P03 --> P04
    P04 --> P05["P05: IGD 24 Jam, Dynamic JSON Poli Engine & Smart Resume"]
    P04 --> P06["P06: Klinik Pagoda TB-RO (BPaLM/VOT) & Rawat Inap 3S/ADIME/ICU/IBS/VK"]
    P05 --> P07["P07: Farmasi Closed-Loop CPOE, FEFO Lock, LASA & Tablet Flutter BCMA"]
    P06 --> P07
    P05 --> P08["P08: LIS ASTM/HL7, Orthanc PACS, BDRS, Mutu 13 INM/PPRA & Device Agent"]
    P01 --> P09["P09: Integration Hub Outbox/NATS, SATUSEHAT, BPJS, SITB, BSrE & BJB SNAP BI"]
    P07 --> P10["P10: Billing BLUD 5D, Flagship Optimalisasi Klaim INA-CBG/iDRG & 5 CP"]
    P08 --> P10
    P09 --> P10
    P05 --> P11["P11: Next.js 16.5 Portal Pasien, APM Kiosk FRISTA & VOT Gallery"]
    P09 --> P11
    P10 --> P12["P12: Full Historical ETL Migration, Diff Checker Parallel Run 14-30d & Cutover MVP"]
    P11 --> P12

    P12 --> P13["P13: Wave 2 ERP BLUD — SAP Akrual PSAP 13, SIPD-RI, CoreTax, Pergub 33, E-Katalog, BMD"]
    P12 --> P14["P14: Wave 2 Multi-Payer (JR-Care, e-PLKK, TPA, ECR-EDC), IEEE 11073 SDC & KMKB/VBHC"]
    P12 --> P15["P15: Wave 2 Quick-Win BLUD — mod_mcu (Rebana/PAK), mod_executive & mod_travel_vac e-ICV"]
    P14 --> P16["P16: Wave 2 Sovereign Advisory AI (Python 3.15 + CAD CXR + CDI NLP Post-DPIA Gate #1)"]
    P13 --> P17["P17: Wave 3–4 Ekspansi 26 Modul Dormant (Cath Lab/Onko/HD/Bus Edge) & Ambient AI"]
    P15 --> P17
    P16 --> P17
    P17 --> P18["P18: Wave 3–4 Regional HIE Pemprov Jabar, BGSi Genomik, Digital Twin & Full PQC"]
```

---

## 3. Matriks Induk 18 Bagian Implementasi (`P01` s.d. `P18`)

### Gelombang 1 — MVP Kepatuhan 2027, RME Inti & Optimalisasi Klaim Deterministik (`P01`–`P12`)

| Bagian | Judul & Fokus Modul | Cakupan `FR` / `WBS` | Target Direktori / Layanan | Prasyarat | Keluaran Teruji Mandiri & Gerbang Verifikasi |
| :---: | :--- | :--- | :--- | :--- | :--- |
| **[`P01`](P01-monorepo-core-foundation.md)** | **Monorepo, Isolasi Dev/Staging/Prod, PG 18 RLS, Imutabilitas RME & SPI** | `WBS-0.1`, `WBS-1.1` *(fondasi)*, `ADR-002/005/006/007/012` | `services/simrs-core`, `deploy/environments/{dev,staging,prod-single}/`, `go.work`, `pnpm-workspace.yaml` | — | Migrasi `PG 18` + `FORCE ROW LEVEL SECURITY` (`facility_id`), trigger anti-ubah RME final (`SQLSTATE 42501`), `WithTenantTx`, `EnvGuard`, RFC 9457, `X-Context-Patient-Id` `409`, `Idempotency-Key`, & SPI 29 modul `dormant OFF`. **Gate:** `go test ./... -race`, `golangci-lint`, `govulncheck`. |
| **[`P02`](P02-design-system-and-rme-shell.md)** | **Design System, Night-Shift `#0F172A`, RME Shell & OPFS Offline** | `FR-021`, `FR-024`, `WBS-1.2`, `ADR-011` | `packages/design-tokens`, `apps/simrs-desk` | `P01` | Tokens CSS & Tailwind `4.3.5` (Daylight + Night-Shift `#0F172A`, *Deep Pulmonary Teal*, *Tall Man Lettering*), `PatientContextBannerLock` `64px` (`409` modal), `Ctrl+K`, OPFS terenkripsi WebCrypto `AES-256-GCM` + `120–180s` *idle lock*, & panel `ClinicalEvidenceChips` bebas nominal rupiah. **Gate:** `pnpm lint/typecheck/test/build/audit`. |
| **`P03`** | **Zero Trust IAM, FIDO2/NFC, DS4P, BTG & Credential Gate** | `FR-022`, `FR-032` *(DS4P)*, `FR-120` *(Credential Gate)*, `WBS-1.1` | `services/simrs-core/internal/modules/core/iam`, `deploy/keycloak`, `cerbos/` | `P01` | Integrasi OIDC `Keycloak 26.8.2`, PDP `Cerbos/OPA` (RBAC+ABAC+ReBAC+DS4P `N/R/V`), peran `READ_ONLY_CLAIM_EVIDENCE`, alur *Break-the-Glass* (30–60 mnt + alert DPO), serta blokir otomatis CPOE/TTE saat STR/SIP/RKK kedaluwarsa. **Gate:** Uji negatif BOLA/RBAC & token kedaluwarsa. |
| **`P04`** | **EMPI Check-Digit, Antrean Antrol 1–7, & Bed Management KRIS** | `FR-001`–`FR-012`, `WBS-1.3` | `services/simrs-core/internal/modules/core`, `apps/simrs-desk/src/features/front-office` | `P02`, `P03` | `NoRM` Damm/Luhn, Blind Index `NIK` HMAC-SHA256 + `Typesense 30.2` (`<15ms`), Mr. X + merge/unmerge lineage, Antrol Task ID 1–7 monotonic Guard + Valkey slot lock, 12 kriteria KRIS, kunci keras kohort `tb_ro_active`, & `General Consent` PDF/A-3. **Gate:** Uji konkurensi slot Valkey & blokir kohort TB-RO. |
| **`P05`** | **IGD 24 Jam, Dynamic JSON Form 13+ Poli, Telemedisin & Smart Resume** | `FR-013`–`FR-020`, `FR-023`–`FR-036`, `FR-070`–`FR-072`, `WBS-1.3` | `services/simrs-core/internal/modules/clinical`, `apps/simrs-desk/src/features/{igd,poli,resume}` | `P04` | Triase ESI 1–5 + NEWS2 Skala 1 & 2/PEWS/MEOWS, Code Blue/SBAR, Form JSON Schema berversi 13+ poli (wajib *Laterality* bedah, Odontogram FDI, eGFR, Ishihara/Audiometri), *Informed Consent* ganda TTE, PRMRJ, Surat Medis ber-QR, & **Smart Resume `<2 mnt`** (*Causal Linkage* + *Unspecified-Code Guard*). **Gate:** `go test -race` + Vitest + Playwright E2E poli/IGD. |
| **`P06`** | **Klinik Pagoda TB-RO & Rawat Inap (Askep 3S, ADIME, ICU, IBS, VK LCG)** | `FR-037`–`FR-064`, `WBS-1.3` | `services/simrs-core/internal/modules/clinical`, `apps/simrs-desk/src/features/{pagoda,ranap,icu,ibs,vk}` | `P04` | TB-06 s.d. TB-03, kelayakan **BPaLM/BPaL**, jadwal & alert **QTcF >500ms / Hb <8**, MESO CTCAE, LTFU H+1/3/7/14, Spirometri **ATS/ERS GLI (>10% pred)**, Bronkoskopi, sensor isolasi `-2,5 Pa / >=12 ACH`, Askep 3S relasional, ADIME, CPPT *optimistic lock*, Flowsheet ICU (**Ventilator Timer `96.71` vs `96.72`**, `93.90` vs `93.96`), *WHO Checklist* IBS 3 *hard-stop*, & *WHO LCG* `5 cm` + timer PONEK `<=30 mnt`. **Gate:** Uji *state-machine* hard-stop IBS & timer ventilator. |
| **`P07`** | **Farmasi Klinis Closed-Loop, FEFO Lock & Tablet Flutter BCMA** | `FR-073`–`FR-083`, `WBS-1.2`, `WBS-1.3` | `services/simrs-core/internal/modules/pharmacy`, `apps/simrs-desk/src/features/pharmacy`, `mobile/sidawangi-bedside-app` | `P05`, `P06` | CPOE berkode KFA, CDSS 3-tier (alergi/QTc/eGFR/pediatrik cap), LASA *Tall Man*, Narkotika SIP-gated + ampul kosong, *Pessimistic Row Lock* FEFO (`ORDER BY batch_id ASC FOR UPDATE`), pemisahan OAT dropping `Rp 0`, UDD DataMatrix ZPL, Retur otomatis, serta **Aplikasi Tablet `Flutter 3.50`** (`>=44px` tombol, BCMA scan gelang + UDD + *Double-Check High-Alert*, `SQLCipher` offline). **Gate:** Uji *deadlock-free* FEFO + `flutter analyze` & `flutter test`. |
| **`P08`** | **LIS, Orthanc PACS, BDRS, CSSD, Mutu (13 INM/PPRA) & `simrs-device-agent`** | `FR-084`–`FR-099`, `WBS-1.3`, `WBS-1.4` | `services/iomt-device-gateway`, `services/simrs-device-agent`, `services/simrs-core/internal/modules/{ancillary,quality}` | `P05`, `P06` | Bidirectional **ASTM/HL7** (simulator GeneXpert TCM, Hematologi, Kimia, AGD), **Critical Value Timer + TULBAKON**, **Orthanc 1.13.1** DICOM MWL/DICOMweb viewer + video bronkoskopi H.265, BDRS ISBT 128 + BCMA darah, Gizi/CSSD traceability, 13 INM, HAIs *device-days*, PPRA DDD/Gyssens, IKP terisolasi, & daemon Go `simrs-device-agent` (`wss://127.0.0.1:9443`: ZPL/ESC-POS/NFC/e-KTP/FRISTA). **Gate:** Simulasi pesan ASTM/HL7/DICOM MWL & ZPL loopback. |
| **`P09`** | **Integration Hub (NATS Outbox) + 26 Bridging Wajib & `doc-signer-service`** | `FR-103` *(bridge)*, `FR-114` *(BJB SNAP BI)*, `WBS-1.5` | `services/interop-hub`, `services/doc-signer-service`, `packages/proto` | `P01` | CDC `pgoutput` -> `interop_outbox.outbox_events` -> NATS JetStream + DLQ Console; adapter & *contract tests* melawan *mock server* resmi: **SATUSEHAT 22 FHIR resource**, **BPJS (VClaim/Antrol/Aplicares/i-Care/Apotek/FRISTA)**, **E-Klaim v5.10+/v6.x (`AES-256-CBC` + 10B HMAC)**, **SITB Single-Input**, **SIRS/SISRUTE/e-MESO/Dukcapil**, **Bank BJB H2H + QRIS SNAP BI** (`X-SIGNATURE`/`X-TIMESTAMP <=300s`/`X-EXTERNAL-ID`), & **`doc-signer-service`** (`Typst 0.15.1` + `Gotenberg 9.x` -> PDF/A-3 -> BSrE PAdES-LTV -> S3 WORM). **Gate:** *Contract test* 26 endpoint & uji replay Outbox. |
| **`P10`** | **Billing BLUD 5D, Flagship Claim Optimization (`INA-CBG/iDRG`) & 5 CP** | `FR-065`–`FR-069`, `FR-101`–`FR-109`, `FR-113`–`FR-114`, `WBS-1.6`, `WBS-1.7` | `services/simrs-core/internal/modules/{billing,casemix}`, `packages/rules-cel`, `apps/simrs-desk/src/features/casemix`, `tests/golden-claims` | `P07`, `P08`, `P09` | Master Tarif 5D, *Auto-Charge + Missing Charge Detector*, Split Billing VIP `<=75%` Kls 1 / blokir PBI, skema Non-BPJS Jabar–Cirebon, 6 tabel `casemix.*`, **`cel-go v0.31.0` + `OPA v1.23.1`** (BA Kesepakatan & **"No RME, No Claim"**), *Shadow Preview* (NATS *debounce* `30–60s` -> `ns-eklaim-grouper`), **Dual-Pane Workbench**, **5 Executable CP (`Temporal Go SDK v1.52.0`)**, & **`audit.claim_optimization_ledger`**. **Gate:** **100% PASS `tests/golden-claims/` (`GC-01`–`GC-06` + uji anti-upcoding)**. |
| **`P11`** | **Portal Pasien, APM Kiosk FRISTA & VOT Gallery (`Next.js 16.5 LTS`)** | `FR-003`, `FR-004`, `FR-041`, `FR-100`, `WBS-1.2` | `apps/patient-portal-kiosk` | `P05`, `P09` | Aplikasi `Next.js 16.5 LTS`: Portal Pasien PWA (hasil lab/resume PDF ber-QR dengan penahanan hasil sensitif sebelum konseling, **unggah video VOT TB-RO**, PGHD pra-kunjungan, mode PMO, tautan WA/Sapawarga) serta antarmuka **APM Kiosk** lansia-ramah (FRISTA check-in, skrining batuk 3 poin, cetak SEP/tiket). **Gate:** `pnpm build/lint/test` + E2E Playwright. |
| **`P12`** | **Full Historical ETL, *Parallel Run* Diff Checker & Hardening Cutover MVP** | `FR-124`, `WBS-1.8`, `ADR-008/009` | `services/etl-migrator/`, `deploy/helm/`, `tests/load-k6/` | `P10`, `P11` | Tool **Full Historical ETL** (EMPI deduplikasi, RME/TB-RO aktif, saldo FEFO, piutang, BMD + *SHA-256 checksum*), **Automated Diff Checker Dashboard** untuk masa ***Parallel Run 14–30 Hari***, manifest K8s/Cilium/CNPG/OpenBao/Argo CD, uji beban **k6** (`RME <100 ms`), serta *Trivy/SBOM/Cosign*. **Gate:** **Gate 1A & Gate 1B** (`0%` selisih saldo & `>=99.9%` stabilitas bridging). |

### Gelombang 2 — Full ERP BLUD, KMKB/VBHC, Multi-Payer, Quick-Win & Advisory AI (`P13`–`P16`)

| Bagian | Judul & Fokus Modul | Cakupan `FR` / `WBS` | Target Direktori / Layanan | Prasyarat | Keluaran Teruji Mandiri & Gerbang Verifikasi |
| :---: | :--- | :--- | :--- | :--- | :--- |
| **`P13`** | **Full ERP BLUD: SAP Akrual PSAP 13, SIPD-RI, CoreTax, Pergub 33, Supply Chain & BMD** | `FR-116`–`FR-120`, `WBS-2.1`, `WBS-2.2` | `services/simrs-core/internal/modules/{accounting,procurement,assets,hris}` | `P12` | Dual-Ledger **SAP Akrual (7 laporan keuangan + hibah OAT)**, RBA/DPA + *Budget Encumbrance Hard-Stop*, **SP3B–SP2B SIPD-RI**, XML **CoreTax DJP**, *Rule Engine* Remunerasi **Pergub Jabar 33/2023** (risiko TB-RO + penalti KLPCM + anti-ganda TPP), RKO ABC-VEN + **E-Katalog V6 INAPROC**, 3-Way Matching, BMD + ASPAK + **CMMS Calibration Safety Interlock**, & Portal Dewas. **Gate:** Uji neraca seimbang & blokir order alat kalibrasi kedaluwarsa. |
| **`P14`** | **Multi-Payer (`JR-Care`/`e-PLKK`/TPA), `ECR-EDC`, `IEEE 11073 SDC` & OLAP KMKB/VBHC** | `FR-055`, `FR-111`, `FR-112`, `FR-115`, `FR-126`, `WBS-2.3`, `WBS-2.4` | `services/interop-hub`, `services/iomt-device-gateway`, `services/simrs-device-agent`, `analytics/clickhouse/` | `P12` | Bridging **JR-Care/IRSMS** + *auto-spillover* 20 jt, **`e-PLKK` PAK Paru**, adapter TPA (**AdMedika, Inhealth COB, Owlexa, Taspen, Asabri**), Multi-Bank `SNAP BI` + QRIS Tap, **`ECR-to-EDC` (`VLAN-55` zero-PAN PCI-DSS)**, streaming **`IEEE 11073 SDC`** ICU ke TimescaleDB, & pipeline CDC **ClickHouse `26.8 LTS` + DuckDB `2.0.1 LTS`** (KMKB *Traffic Light*, *Utilization Review*, *LOS Bottleneck*, 4-Kuadran CMI-VBHC, & +8 CP total 13+ CP). **Gate:** Uji rekonsiliasi 3 arah & *zero-PAN assertion*. |
| **`P15`** | **3 Modul *Quick-Win* BLUD: `mod_mcu`, `mod_executive` & `mod_travel_vac`** | `FR-121`–`FR-123`, `WBS-2.5`, `ADR-005` | `services/simrs-core/internal/modules/mod_{mcu,executive,travel_vac}`, `apps/simrs-desk` | `P12` | Aktivasi 3 plugin via *Extension SPI + Flipt*: **`mod_mcu.*`** (MCU massal Rebana, 7 langkah PAK Paru, Portal HRD *Fit/Unfit only* + uji negatif BOLA UU PDP), **`mod_executive.*`** (Klinik Eksekutif non-JKN terpisah dari kuota HFIS JKN), & **`mod_travel_vac.*`** (rangkaian dingin $2\text{--}8^\circ\text{C}$ karantina otomatis & **e-ICV Sinkarkes**). **Gate:** Lulus **DPIA Gate #2** & uji isolasi HRD UU PDP. |
| **`P16`** | **Sovereign Advisory AI On-Prem (`Python 3.15`): CDI NLP, CAD CXR TB & Prediktif** | `FR-110`, `WBS-2.6`, `ADR-003` | `services/ai-analytics-service`, `apps/simrs-desk` | `P14` *(+ DPIA Gate #1)* | Service `Python 3.15 + FastAPI 0.167` terisolasi di node GPU lokal: (1) Advisory CDI NLP wajib melampirkan `evidence_anchor` SHA-256 & ditolak bila kalimat *rule-out* (*suspek/dd*) tanpa bukti DPJP, (2) Overlay DICOM SR/heatmap **CAD Chest X-Ray TB** pasca-verifikasi SaMD **KMK 951/2026**, & (3) Prediksi risiko LTFU TB-RO / perburukan. **Gate:** Lulus **DPIA Gate #1**, `ruff`, `pytest`, `pip-audit`, & uji anti-*upcoding*. |

### Gelombang 3–4 — Ekspansi 26 Modul *Dormant*, Smart Hospital & Regional HIE (`P17`–`P18`)

| Bagian | Judul & Fokus Modul | Cakupan `FR` / `WBS` | Target Direktori / Layanan | Prasyarat | Keluaran Teruji Mandiri & Gerbang Verifikasi |
| :---: | :--- | :--- | :--- | :--- | :--- |
| **`P17`** | **Aktivasi Bertahap 26 Modul Ekspansi *Dormant*, Mobile Bus Edge & Ambient AI** | `FR-125`, `WBS-3`, `ADR-005` | `services/simrs-core/internal/modules/mod_*`, `services/mobile-edge-sync` | `P13`, `P15`, `P16` *(+ Gate 3)* | Paket plugin SPI bertahap per izin RBA/BAPETEN (**Klaster Jantung/Onko/Bedah/Dialisis/Sleep Lab/Pendidikan Co-Sign/Home Care**), daemon sinkronisasi terputus **`mod_mobile_clinic.*`** (`LUKS2 + TPM 2.0 + mTLS`), & *Ambient Voice-to-SOAP* Bahasa Indonesia lokal (*auto-purge* audio). **Gate:** Uji blokir aktivasi saat sertifikat izin/kalibrasi belum terunggah (**Gate 3**). |
| **`P18`** | **Regional HIE Pemprov Jabar, Genomik BGSi, Digital Twin & Full PQC** | `FR-126`, `WBS-4`, `ADR-007/008` | `services/interop-hub/hie`, `services/simrs-core/internal/modules/mod_genomics`, `deploy/pqc/` | `P17` | Pertukaran FHIR/IHE lintas RSUD Pemprov Jabar (`facility_id` terfederasi), modul **`mod_genomics.*`** (`VCF/tNGS` TB-XDR & PGx terhubung BGSi dalam yurisdiksi RI), *Hospital Digital Twin* di ClickHouse, & migrasi kriptografi **NIST FIPS 203/204/205 (PQC)** untuk arsip 25 tahun hingga 2051+. **Gate:** Uji federasi lintas-`facility_id` & rotasi kunci PQC hybrid. |

---

## 4. Playbook Menjalankan 100% Konstruksi Kode dengan Antigravity

Agar pembangunan 100% berbasis Antigravity berjalan konsisten, cepat, dan aman dari *regression*:

1. **Disiplin Satu Bagian per Sesi:**
   - Kerjakan tepat **1 Bagian (`P01` $\rightarrow$ `P02` $\rightarrow$ dst.)** sampai seluruh unit test, linter, audit kerentanan, dan commit Git beres sebelum beranjak ke bagian selanjutnya.
   - Jangan meminta Antigravity membangun dua bagian besar dalam satu *prompt* panjang.
2. **Alur Kerja Tetap Tiap Bagian:**
   - **Langkah A (Siapkan Plan):** Untuk `P01` & `P02`, langsung eksekusi berkas rencana yang sudah ada. Untuk `P03`–`P18`, minta Antigravity membaca daftar kontrak di bagian terkait lalu membuatkan berkas `docs/plans/PXX-<nama>.md` terlebih dahulu (*Just-in-Time Planning* dengan `writing-plans`).
   - **Langkah B (Pilih Mode Eksekusi):**
     - Gunakan **`superpowers:subagent-driven-development`** untuk bagian berisiko keselamatan/keamanan/keuangan tinggi (**`P01`, `P03`, `P06`, `P07`, `P09`, `P10`, `P12`, `P13`, `P14`, `P16`**) agar setiap task ditinjau agen *reviewer* terpisah.
     - Gunakan **`superpowers:executing-plans`** untuk bagian UI/alur standar (**`P02`, `P04`, `P05`, `P08`, `P11`, `P15`**) guna efisiensi kuota dan waktu.
   - **Langkah C (Wajib Lulus CI Gate Sebelum Commit):** Setiap akhir task & bagian wajib menyertakan hasil lolos aktual dari `go test ./... -race`, `golangci-lint`, `govulncheck`, `pnpm lint/typecheck/test/build/audit`, `flutter test`, atau `tests/golden-claims/`.
   - **Langkah D (Commit + Tag & Bersihkan Konteks):** Commit ke cabang kerja (`git checkout -b feat/P01-...` lalu merge setelah lulus review) dan catat progres di `CHANGELOG.md`.
3. **Prasyarat *Toolchain* Workstation Lokal (Cek Awal Sebelum Mulai `P01`):**
   - Pemeriksaan lingkungan saat ini mendeteksi hanya `git` dan stub `python` yang aktif di PATH Windows. Sebelum mengeksekusi task pertama `P01`, pasang dan verifikasi versi stabil terbaru yang kompatibel untuk: **Go (`1.27.x`)**, **`sqlc`**, **`golangci-lint`**, **`govulncheck`**, **Node.js LTS + `pnpm`**, **Docker Desktop (WSL2 backend)** untuk klaster sandbox lokal PostgreSQL 18 / NATS / Valkey / OpenBao / Keycloak / Flipt, **Flutter (`3.50.x`)** menjelang `P07`, serta **`uv` / Python (`3.15`)** menjelang `P16`.
4. **Aturan Data Sintetis & Rahasia:**
   - Dilarang keras memasukkan NIK, NoRM, foto/DICOM pasien sungguhan, maupun *credentials* asli BPJS/SATUSEHAT/BSrE/Bank BJB ke dalam *prompt*, skrip uji, atau Git. Gunakan data sintetis deterministik dan *local HTTP mock servers* selama konstruksi.

---

## 5. Matriks Pekerjaan Manusia vs Antigravity (*10–15% Non-Code Gates*)

Walau **100% kode sumber, skema DB, UI, infrastruktur-sebagai-kode (Helm/Docker), dan suite uji otomatis** dapat ditulis bersama Antigravity, manajemen dan tim RS **tetap wajib** mengeksekusi jalur non-kode ini secara paralel sejak Fase 0:

| Jalur Paralel Non-Kode (Tanggung Jawab RS/Manusia) | Harus Selesai Sebelum | Peran Antigravity sebagai Pendamping |
| :--- | :---: | :--- |
| **1. Administrasi PKS, IP Allowlist & Kredensial Resmi** (SATUSEHAT, BPJS VClaim/Antrol/E-Klaim NCC, SITB, BSrE BSSN, Dukcapil, Bank BJB H2H/SNAP BI) | `P09` & `P12` (*Parallel Run*) | Membuat daftar payload uji, skrip uji *handshake*, & *mock sandbox* agar coding `P09` tidak perlu menunggu tanda tangan PKS. |
| **2. Legalitas Tata Kelola PDP** (SK DPO/PPDP, SK TTIS, persetujuan **DPIA Gate #1–#4** sesuai PP 33/2026) | `16 Jan 2027` (`P03`), `P15` (`Gate #2`), `P16` (`Gate #1`) | Menyiapkan draf template RoPA, DPIA, dan laporan kepatuhan teknis dari log `SECURITY-COMPLIANCE.md`. |
| **3. Pengadaan & Instalasi Fisik Infrastruktur HA + Periferal** (4 server Proxmox/Ceph, NGFW, Switch 8 VLAN, AP Wi-Fi 6E/7, `LTO-9`, *Warm DR PDN/Jabar*, Tablet Flutter, ZPL, NFC, FRISTA, sensor tekanan negatif TB-RO) | `P08`, `P12` | Menyediakan skrip verifikasi `check-toolchain`, manifes IaC Proxmox/Talos/Cilium/CNPG, & dokumentasi runbook `deploy/`. |
| **4. Verifikasi Fisik Alat Medis & Bank Nyata** (uji sambung kabel/LIS nyata ke GeneXpert/Hematologi/CT/Bronkoskopi/EDC Bank BJB + cek lisensi MWL/ASTM bawaan vendor alat) | `P08` (`P14` untuk SDC/EDC) | Membangun simulator ASTM/HL7/DICOM/ECR dan menyediakan antarmuka diagnostik pembaca paket mentah saat dihubungkan ke alat asli. |
| **5. UAT Klinis, Pelatihan SDM, *Parallel Run 14–30 Hari* & VAPT Independen** (DPJP, perawat BCMA, apoteker, koder Casemix, auditor VAPT eksternal) | **Gate 1A & Gate 1B** (`P12`) | Menghasilkan skenario uji UAT, *Diff Checker* otomatis harian selama *Parallel Run*, dan menambal seluruh temuan audit VAPT/UAT. |

---

## 6. Pemisahan Lingkungan (`Dev` / `Staging` / `Prod`) & Kesiapan 1–2 Server Eksisting

Mengacu pada [`INFRA-DEPLOYMENT-RUNBOOK.md` Bab 8](../ops/INFRA-DEPLOYMENT-RUNBOOK.md#8-profil-pragmatis-server-eksisting-12-node-evolusi-jaringan-bertahap--isolasi-dev--staging--prod), `P01`–`P18` dirancang agar **pengembangan fitur baru di masa depan tidak pernah menyentuh lingkungan produksi**:

1. **Struktur Direktori Terpisah (`deploy/environments/`):**
   - `deploy/environments/dev/` (`SIMRS_ENV=development`): Sandbox Docker lokal untuk coding harian (`simrs_dev`, 100% data dummy, *mock bridging* lokal).
   - `deploy/environments/staging/` (`SIMRS_ENV=staging`): Server/VM uji pra-rilis (`simrs_staging`, OpenBao terpisah, endpoint resmi *sandbox* Kemenkes/BPJS/BJB, & tempat UAT klinisi/koder).
   - `deploy/environments/prod-single/`, `prod-2node/`, & `prod-ha-k8s/` (`SIMRS_ENV=production`): Menjalankan **container image yang sama persis** secara bertahap mulai dari **1 server eksisting (`32–64 GB` RAM, tanpa Ceph)** atau **2 server eksisting (*Active-Standby + QDevice* atau *Split Fisik Prod vs Staging/Dev*)** hingga **4-Node Proxmox + Ceph + Talos (`ADR-008`)** tanpa satu baris pun perubahan kode aplikasi.
2. **Alur Promosi Git & Anti-Kecelakaan:**
   - Pengembangan dilakukan di cabang `feat/*` (`development`) $\rightarrow$ digabung ke `release/*` untuk dibangun menjadi image bertag digest di **Harbor** lalu diuji di `staging` $\rightarrow$ hanya setelah lulus seluruh CI Gate & UAT, server `production` menarik image bertag SemVer `vX.Y.Z` (*zero build* di server produksi!).
   - **`ValidateEnvironmentSafety` (`P01`)** memblokir *startup* Go bila `SIMRS_ENV != "production"` tetapi mengarah ke endpoint produksi nasional, sementara **`<EnvironmentRibbon />` (`P02`)** menampilkan pita kuning `[DEV — DATA DUMMY]` / biru `[STAGING / UAT — BUKAN PRODUKSI]` di UI klinis.

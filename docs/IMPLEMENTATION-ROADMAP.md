# Master Implementation Roadmap (2026–2036+) — Mega Project SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat

**Dokumen:** `docs/IMPLEMENTATION-ROADMAP.md`  
**Versi:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Basis Keputusan:** `ADR-001` s.d. `ADR-012` & Dossier Riset `docs/research/00`–`10`

---

## 1. Ikhtisar Peta Jalan Implementasi 10+ Tahun (2026–2036+)

Peta jalan ini dirancang mundur dari **tenggat hukum mutlak 2027–2028** (`1 Jan 2027` SE Dirjen Keslan 8399/2026, `16 Jan 2027` PP 33/2026, `Jun/Jul 2027` SEB 5 Lembaga *"No RME, No Claim"*, dan `12 Jun 2028` Permenkes 6/2026) sekaligus menyiapkan landasan arsitektur modular 10+ tahun hingga 2036+ (retensi RME 25 tahun s.d. 2051+).

```mermaid
flowchart LR
    F0["FASE 0: Fondasi & Legal Gate<br/>(Des 2026 – Q1 2027)<br/>Git/CI-CD, 4-Node Proxmox+Ceph,<br/>DR Jabar, LTO-9, DPO/TTIS, PKS"] --> W1["WAVE 1: MVP Kepatuhan 2027<br/>(Q1 – Q2/Q3 2027)<br/>RME Inti + Pagoda TB-RO + Bridging Wajib<br/>+ Billing BLUD + Claim Opt Deterministik<br/>+ Full ETL & Parallel Run 14–30 Hr"]
    W1 --> W2["WAVE 2: Full ERP, KMKB, Multi-Payer & Quick-Win<br/>(Q3 2027 – Q2 2028 | Pra-12 Jun 2028)<br/>SAP Akrual/SIPD-RI/Pergub 33, KMKB/VBHC,<br/>JR/BPJSTK/TPA/ECR-EDC, SDC ICU,<br/>3 Modul Quick-Win + Advisory AI (Post-DPIA)"]
    W2 --> W3["WAVE 3: Smart Hospital & Ekspansi Bertahap<br/>(2030 – 2033)<br/>Upgrade GPU & Storage ~180–215 TB,<br/>Aktivasi Modul Dormant (Cath Lab/Onko/HD/Bus),<br/>Ambient Voice AI, RTLS, PQC Hybrid,<br/>HIMSS Quadruple Stage 7"]
    W3 --> W4["WAVE 4: Precision Medicine & Regional HIE<br/>(2033 – 2036+)<br/>BGSi WGS TB-XDR, Regional HIE Jabar,<br/>Hospital Digital Twin, Full PQC FIPS 203/204/205"]
```

---

## 2. Struktur Tim Pelaksana, Kepemilikan Kode & Alur Kerja (`ADR-006`)

Sesuai **ADR-006** dan **ADR-012**, UOBK RSD Sidawangi memegang **100% kepemilikan source code**, dokumentasi, skema basis data, dan repositori Git internal melalui model tim gabungan:

| Peran Tim | Komposisi & Sumber Daya | Tanggung Jawab Utama |
| :--- | :--- | :--- |
| **Product Owner & Dewan Pengarah** | Wadir Pelayanan, Wadir Keuangan/BLUD, Ka. Instalasi RM/Casemix, SPI, & *Clinical Champions* (Paru/IGD/ICU/Farmasi) | Penentuan prioritas klinis-BLUD, validasi *Executable CP* & *BA Kesepakatan*, persetujuan *Go/No-Go Cutover*. |
| **Chief Architect / Tech Lead** | 1 Dedicated Principal Engineer (Go/Distributed Systems) + Kepala IT RSD Sidawangi | Penjaga batas *Bounded Contexts*, kontrak SPI `mod_*.*`, review kode/ADR, & *Zero-Trust architecture*. |
| **Backend Core & Casemix Rules Engineers** | 3–4 Dedicated Go Engineers + Staf IT RS (`AI-Assisted Workflow`) | Layanan `simrs-core` (`Go 1.27.5`), `cel-go`/`OPA`/`Temporal` rules engine, *Dual-Grouper*, BLUD Billing & ERP. |
| **Frontend & Mobile Engineers** | 2–3 React/TS + Flutter Engineers | Aplikasi RME SPA (`React 19.3`, *Night-Shift* & *Dual-Pane Workbench*), Portal/Kiosk (`Next.js 16.5`), Tablet BCMA (`Flutter 3.50`). |
| **Integration, IoMT & Data/ETL Engineers** | 2–3 Interop & Data Engineers | `interop-hub` (42 bridging), `iomt-device-gateway`, `simrs-device-agent`, pipeline **Full Historical ETL**, & `ClickHouse 26.8 LTS`. |
| **DevSecOps, Infra & DBA** | 2 Dedicated Infra/SecOps Engineers + Tim Server/Jaringan RS | Proxmox VE `9.3` + Ceph `20.2`, Talos/RKE2, CNPG `1.31.0`, OpenBao `v2.7.3`, Cilium, Wazuh/Suricata, LTO-9, & DR Site. |
| **QA, Regulatory Compliance & DPO** | 1–2 QA Automation Engineers + Tim Mutu/Hukum/DPO (PPDP) | *Golden Test Suite* klaim INA-CBG/iDRG, *contract test*, uji VAPT/load k6, DPIA/RoPA **PP 33/2026**, & koordinasi **Parallel Run**. |

### Tata Kelola Git, SemVer & DevSecOps Pipeline
- Repositori monorepo Git diinisialisasi di lingkungan internal dengan `.gitignore` ketat (blokir `.env*`, `*.pem`, `*.key`, token, sertifikat BSrE/BPJS).
- Setiap rilis mengikuti **Semantic Versioning** (`v1.0.0-blueprint` -> `v1.1.0-phase0` -> `v2.0.0-wave1` -> `v2.1.0-wave2`) tercatat di `CHANGELOG.md`.
- Setiap *pull request* wajib melewati SAST/SCA (`govulncheck`, `npm audit --omit=dev`, `Trivy`), unit/contract test, penandatanganan *container image* (`Cosign` + SBOM), dan penyebaran deklaratif via **Argo CD `3.6.6`** dari **Harbor Air-Gapped Registry**.

---

## 3. Work Breakdown Structure (WBS) & Pentahapan Rinci

### Fase 0 — Fondasi Tata Kelola, Infrastruktur & Legal Gate (Desember 2026 – Q1 2027)

| Kode WBS | Paket Kerja (*Work Package*) | Keluaran Terukur (*Deliverables*) | Keterkaitan ADR / Tenggat |
| :--- | :--- | :--- | :--- |
| **WBS-0.1** | **Inisialisasi Repo, Monorepo & CI/CD Air-Gapped** | Git monorepo (`services/`, `apps/`, `mobile/`, `deploy/`, `tests/golden-claims/`), Harbor registry lokal, Argo CD `3.6.6`, & DevSecOps scanner aktif. | `ADR-006`, `ADR-012` |
| **WBS-0.2** | **Pengadaan & Setup Klaster On-Prem HA + DR + Backup** | 4-Node Proxmox VE `9.3` + Native Ceph `20.2` (Tier NVMe/Capacity/WORM), Talos `v1.14.8`/RKE2, CNPG `1.31.0` (PG 18), OpenBao `v2.7.3`, 8 VLAN (`VLAN-10..70`), **Warm DR PDN/Diskominfo Jabar**, Dual-ISP, Wi-Fi 6E/7 klinis, UPS N+1, & **Tape Library LTO-9** (3-2-1-1-0). | `ADR-008` |
| **WBS-0.3** | **Tata Kelola UU PDP / PP 33/2026 & Keamanan Siber** | SK Penunjukan **DPO/PPDP**, dokumen **RoPA** awal, SK Pembentukan **TTIS / Sidawangi-CSIRT** terhubung Health-CSIRT, serta kebijakan retensi 25 tahun & prosedur notifikasi kebocoran ≤72 jam. | **16 Jan 2027** (`PP 33/2026`) |
| **WBS-0.4** | **PKS, Sertifikat & Kredensial Integrasi Wajib** | Perpanjangan/pembaharuan PKS & kunci produksi **Dukcapil**, **BPJS Kesehatan** (VClaim/Antrol/FRISTA/Aplicares/E-Klaim), **SATUSEHAT**, **SITB**, **BSrE BSSN**, & **Bank BJB H2H / QRIS SNAP BI**. | `ADR-004` |
| **WBS-0.5** | **Audit & Pemetaan Data Sistem Lama (*Pre-ETL*)** | Pemetaan skema database SIMRS eksisting, pembersihan awal duplikat NIK/NoRM pasien, kamus tarif Perda Jabar 9/2023 & KFA, serta inventarisasi saldo pembuka kas/stok/piutang/BMD. | `ADR-009` |

---

### Wave 1 MVP — Kepatuhan Mutlak 2027, RME Inti, Billing BLUD & Smart Claim Deterministik (`Q1 – Q2/Q3 2027`)

Wave 1 diprioritaskan secara ketat agar UOBK RSD Sidawangi siap operasional sebelum pemberlakuan penuh **"No RME, No Claim" (Jun/Jul 2027)** dan mengejar kepatuhan **SE Dirjen Keslan RS.01.04/D/8399/2026**:

| Kode WBS | Paket Kerja (*Work Package*) | Cakupan Fungsional & Teknis Terkunci |
| :--- | :--- | :--- |
| **WBS-1.1** | **Core Platform, Multi-Facility RLS & Zero Trust IAM** | `simrs-core` (`Go 1.27.5`), PG 18 CNPG dengan `facility_id` + RLS Day-1 (`ADR-007`), `UUIDv7`, `NoRM` 8-digit Damm/Luhn, AEAD `AES-256-GCM` + `HMAC-SHA256` Blind Index, `Keycloak 26.8.2` + `Cerbos/OPA` + **FIDO2/NFC Tap-and-Go** + Break-the-Glass, NTP Stratum-2, `Valkey 9.2.2`, `NATS JetStream 2.15.3`, `Typesense 30.2`, & `Typst/Gotenberg PDF/A-3`. |
| **WBS-1.2** | **Frontend Klinis & Offline-First Resilience (`ADR-011`)** | `React 19.3` SPA bertema *Clinical Precision Editorial + Night-Shift Adaptive* (`#0F172A`, *Deep Pulmonary Teal*), *Patient Context Banner Lock* (`X-Context-Patient-Id` -> HTTP `409`), *Offline-First* `Serwist 9.x` + `SQLite Wasm 3.55.0` OPFS, `Next.js 16.5 LTS` (Portal Pasien & APM Kiosk), serta **Tablet `Flutter 3.50` untuk BCMA/TTV/Visite**. |
| **WBS-1.3** | **RME Inti & Keunggulan Klinik Pagoda TB-RO** | EMPI anti-duplikasi, Antrol Task ID 1–7, *Bed Management* 12 kriteria KRIS + status **Isolasi Tekanan Negatif**, IGD 24 jam + triase 5-level + NEWS2/PEWS/MEOWS, 13+ Poli Dinamis *JSON Schema*, **Klinik Pagoda TB-RO** (TB-06 s.d. TB-03, BPaLM/BPaL, kalender QTcF/Hb/audiometri, MESO aktif, VOT/PMO), Rawat Inap (Asesmen <24j, Askep 3S SDKI-SLKI-SIKI, ADIME, CPPT *append-only* trigger DB, ICU Flowsheet, IBS *WHO Checklist* 3 *hard-stop*, VK *Labour Care Guide*), dan Closed-Loop Farmasi (CPOE ≥90%, BCMA ≥95%, CDSS 3-Tier, LASA Tall Man). |
| **WBS-1.4** | **IoMT Wave 1 & Periferal Klinik (`ADR-010`)** | Bidirectional LIS (`ASTM/HL7/POCT1-A`) untuk **Cepheid GeneXpert TCM**, Hematologi, Kimia Klinik, & AGD; **Orthanc PACS `1.13.1`** (`DICOM/DICOMweb`) untuk DR/CR, CT-Thorax, **Video Bronkoskopi (H.265)**, dan **Spirometri (PDF/waveform)**; serta `simrs-device-agent` (`ZPL/ESC-POS`, `FRISTA/Fingerprint`, pembaca e-KTP/NFC). |
| **WBS-1.5** | **Bridging Wajib Wave 1 (`ADR-004`)** | `interop-hub` (Transactional Outbox CDC -> NATS -> DLQ): **SATUSEHAT RME** (22 FHIR R4 resource + **100% encounter parity**), **BPJS Kesehatan** (VClaim v2, Antrol v2, Aplicares KRIS, FRISTA, i-Care, Apotek Online), **Full E-Klaim v5.10+/v6.x Dual-Running** (`new_claim` -> `idrg_grouper` -> `idrg_to_inacbg_import` -> `inacbg_grouper_stage1/2` -> `claim_final`), **SITB Single-Input**, **BSrE BSSN v2 PAdES-LTV**, **Dukcapil**, **Bank BJB H2H RKUD + QRIS SNAP BI** (*auto-settlement* wajib ke Kas BLUD), & **Non-BPJS Pemprov Jabar–Kab. Cirebon**. |
| **WBS-1.6** | **Billing BLUD & RCM Anti-Kebocoran** | Master Tarif 5-dimensi (*Perda Jabar 9/2023* & SK Direktur), *Auto-Charge Capture* terverifikasi + *Missing Charge Detector*, Split Billing VIP (maks 75% Kls 1 & *hard-block* PBI/Kls 3), obat dropping OAT Rp0, Kasir *Blind Close*, Void *Maker-Checker*, Kwitansi PDF/A-3 + e-Meterai Rp10.000 (`>Rp5 jt`). |
| **WBS-1.7** | **Flagship Optimalisasi Klaim Deterministik (`ADR-003`)** | Skema PG 18 `casemix.*` (6 tabel), mesin aturan deterministik **`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0`** (katalog **BA Kesepakatan**, gerbang **"No RME, No Claim"** SLA 1×24j/2×24j, 4 bukti kumulatif & Anti-Fraud PMK 16/2019), *Shadow Preview Bridge* (*debounce 30–60 dtk*, isolasi container E-Klaim `VLAN-10` + `PriorityClass: low-batch-casemix`), **Dual-Pane Workbench**, **CDI Evidence Chips**, *Smart Resume Medis <2 mnt* ber-*Unspecified-Code Guard*, **5 Executable Clinical Pathway** (TB-RO, Pneumonia Berat, PPOK Eksaserbasi, Efusi Pleura/WSD, Sepsis/Gagal Napas ICU), & **`audit.claim_optimization_ledger`**. |
| **WBS-1.8** | **Full Historical ETL + 14–30 Hari Parallel Run (`ADR-009`)** | Ekstraksi & pembersihan data historis lengkap (EMPI, riwayat RME/TB-RO, stok per batch FEFO, piutang/utang, register BMD), verifikasi *SHA-256 & Trial Balance*, diikuti **14–30 hari jalan paralel** + *Automated Diff Checker* hingga **0% selisih finansial** sebelum *cutover* penuh. |

---

### Wave 2 — ERP Penuh BLUD, KMKB/VBHC, Multi-Payer, Quick-Win Revenue & Sovereign AI (`Q3 2027 – Q2 2028`, Pra-`12 Juni 2028`)

| Kode WBS | Paket Kerja (*Work Package*) | Cakupan Fungsional & Teknis Terkunci |
| :--- | :--- | :--- |
| **WBS-2.1** | **Full BLUD Accounting, SIPD-RI & CoreTax DJP** | Dual-Ledger **SAP Akrual PSAP 13** (LRA, LPSAL, Neraca, LO, LPE, LAK, CaLK + hibah non-kas OAT) & Cost Center SAK; penyusunan RBA/DPA kode **Kepmendagri 900.1.15.5**; *Budget Encumbrance* & *Hard-Stop* **Ambang Batas Belanja**; generator **SP3B–SP2B SIPD-RI**; AP 3-Way Matching; Penyisihan Piutang; & ekspor XML **CoreTax DJP** (PPh 21 TER / DPP 50% dokter mitra, bebas PPN medis). |
| **WBS-2.2** | **Remunerasi, Supply Chain E-Katalog V6, BMD & HRIS** | Rule engine **Remunerasi Pergub Jabar 33/2023** (termasuk Indeks Risiko TB-MDR, gate SLA RME, anti-ganda TPP); RKO ABC-VEN & integrasi **E-Katalog V6 INAPROC LKPP**; Gudang bertingkat FEFO/recall/konsinyasi UDI implan OK/Cycle Count; Register **BMD (Permendagri 108/2016 & 7/2024)** + sync **ASPAK** + *Safety Interlock* kalibrasi CMMS + MFK/HVAC `-2,5 Pa`/Festronik-SIRAJA-SIKELIM; HRIS multi-status (SIAP Jabar/SiJITU, STR/SIP & *table-driven* RKK/SPK pasca pencabutan PMK 755/2011 & 49/2013 di PMK 6/2026); & **Portal Dewas + SP4N-LAPOR! + IKM**. |
| **WBS-2.3** | **KMKB / TKMKB Penuh, VBHC & Command Center** | `ClickHouse 26.8 LTS` + `DuckDB 2.0.1`: *ABC Unit Cost Engine* & *Pre-Approval Cost Simulator* CP, *Live Cost-vs-Tariff Telemetry*, *Utilization Review* (duplikasi lab/CT, non-Fornas), *LOS Bottleneck Tracker*, **4-Quadrant CMI-Adjusted Peer Profiling**, serta *Command Center* (BOR/ALOS/TOI/BTO/NDR/GDR & *Bed Turnaround*). |
| **WBS-2.4** | **Multi-Payer, Multi-Bank SNAP BI & IoMT Wave 2 (`ADR-004`, `ADR-010`)** | Bridging **`JR-Care` + IRSMS Polri** (*auto-spillover*), **`e-PLKK 2.0` BPJSTK** (JKK & 7 langkah PAK Paru), TPA/Asuransi (`AdMedika` *eks-Telkom/Fullerton*, `Mandiri Inhealth`, `Owlexa`, `Taspen`, `Asabri`); **Multi-Bank SNAP BI Aggregator + QRIS Tap NFC**; **`ECR-to-EDC`** (`simrs-device-agent` pada **`VLAN-55`**, patuh PCI-DSS v4.0.1); serta **`IEEE 11073 SDC`** streaming monitor & ventilator ICU ke `TimescaleDB`. |
| **WBS-2.5** | **3 Modul Quick-Win Pendapatan BLUD (`ADR-005`)** | Aktivasi via OpenFeature + Flipt `1.62.1` atas **hanya 3 modul**: **`mod_mcu.*`** (MCU Korporasi & PAK Rebana, portal HRD *Fit/Unfit only* UU PDP), **`mod_executive.*`** (Paviliun Eksekutif non-JKN), & **`mod_travel_vac.*`** (Vaksinasi **e-ICV Sinkarkes**). **26 modul `mod_*.*` lainnya tetap *dormant***. |
| **WBS-2.6** | **Layer 2 Advisory AI On-Prem (`ADR-003` — *Post-DPIA*)** | Pengadaan Node GPU Sovereign AI Pilot (1× GPU 48–80 GB VRAM) & pengesahan **DPIA PP 33/2026 Ps. 120–121** + verifikasi **SaMD KMK 951/2026** -> aktivasi **`ai-analytics-service` (`Python 3.15`)** untuk AI Coding Assistant wajib `evidence_anchor` SHA-256 (*zero upcoding bias*), AI Chest X-Ray Screening TB (DICOM SR/heatmap), & prediksi risiko LTFU TB-RO. |

---

### Wave 3 (2030–2033) & Wave 4 (2033–2036+) — Smart Hospital, Ekspansi 26 Modul & Regional HIE

| Fase | Paket Kerja & Ekspansi Strategis | Prasyarat Gerbang Aktivasi |
| :--- | :--- | :--- |
| **Wave 3** *(2030–2033)* | 1. **Upgrade Infrastruktur Gelombang 2 (`ADR-008`):** Penambahan 2–4 node Ceph/Compute (`EC 4+2`) menuju kapasitas gabungan **~180–215 TB raw / 10 thn** + upgrade klaster GPU 2–4× 80+ GB VRAM.<br>2. **Aktivasi Bertahap Modul *Dormant* Prioritas (Klaster 1–7):** `mod_chemo.*`, `mod_radiotherapy.*`, `mod_mdt.*`, `mod_palliative.*`, `mod_cathlab.*`, `mod_iccu.*`, `mod_dialysis.*`, `mod_sleeplab.*`, `mod_btkv.*`, `mod_stroke.*`, `mod_endoscopy.*`, `mod_academic.*` (*Co-Sign DPJP*), & **`mod_mobile_clinic.*`** (Bus Rontgen & TCM Keliling berbasis *LUKS2 + TPM 2.0 + mTLS*).<br>3. **Sovereign Ambient AI Bahasa Indonesia, RTLS & Sertifikasi:** *Voice-to-SOAP* Bahasa Indonesia/Cirebonan (auto-purge audio), RTLS alkes/infant security, **HIMSS Quadruple Stage 7 (EMRAM/INFRAM/DIAM/AMAM)**, ISO 27001/27799/27701/42001, & **PQC Hybrid**. | Izin **BAPETEN BALIS**, izin Kemenkes layanan baru, DPIA tiap modul AI/RTLS, & persetujuan RBA BLUD/Dewan Pengawas. |
| **Wave 4** *(2033–2036+)* | 1. **Precision Medicine & Genomik TB-XDR:** Aktivasi `mod_genomics.*` & Biobank terhubung **BGSi Kemenkes** + farmakogenomik dalam wilayah RI (`UU 17/2023 Ps. 339` & `PP 28/2024`).<br>2. **Regional HIE Pemprov Jabar & Digital Twin:** Memanfaatkan arsitektur **Multi-Facility Ready (`ADR-007`)** untuk pertukaran ringkasan RME lintas RSUD Pemprov Jabar + simulasi kapasitas IGD/wabah (*Hospital Digital Twin*).<br>3. **Full Post-Quantum Cryptography (NIST FIPS 203/204/205):** Transisi penuh enkripsi & tanda tangan pasca-kuantum untuk mengamankan arsip RME 25 tahun hingga 2051+. | Tata kelola HIE Pemprov Jabar, MTA Biobank Kemenkes, & kepatuhan standar PQC BSSN. |

---

## 4. Quality Gates (*Go / No-Go Criteria* Perpindahan Fase)

| Gerbang (*Gate*) | Kriteria Kuantitatif Wajib Lulus (*Hard-Stop Gate*) | Otoritas Penandatangan |
| :--- | :--- | :--- |
| **Gate 0** *(Fase 0 -> Wave 1)* | Klaster Proxmox HA + Ceph + CNPG + DR Jabar lolos uji failover (<30 dtk lokal / <15 mnt DR); LTO-9 teruji restore; SK DPO/TTIS terbit; PKS Dukcapil/BPJS/SATUSEHAT/BSrE/Bank BJB aktif. | Direktur RS & DPO/PPDP |
| **Gate 1A** *(Wave 1 -> Parallel Run)* | Seluruh 100% *Golden Test Suite* BA Kesepakatan & iDRG/INA-CBG (`cel-go`/OPA) lulus tanpa *upcoding bias*; uji beban k6 lolos latensi RME <100 ms; uji VAPT & OWASP ASVS bebas temuan *Critical/High*; **Full Historical ETL** lulus verifikasi *SHA-256 checksum* & EMPI. | Tech Lead, QA Lead & SPI |
| **Gate 1B** *(Parallel Run 14–30 Hr -> Cutover Penuh)* | Selama minimal 14 hari uji paralel berturut-turut: **0% selisih** saldo kas/billing/piutang/stok FEFO, **100% paritas** SATUSEHAT <-> E-Klaim, CCR simulasi ≥95%, nol insiden klinis terkait SIMRS, & sertifikat kesiapan *Downtime Continuity Mode*. | Direktur, Wadir Pelayanan, Wadir Keuangan & Komite Medik |
| **Gate 2** *(Wave 1 -> Wave 2 / Advisory AI)* | *Post-Cutover Stabilization* bebas bug Severity-1 selama 30 hari; **DPIA PP 33/2026** & verifikasi **SaMD KMK 951/2026** disahkan sebelum GPU AI diaktifkan; uji segmentasi `VLAN-55` & PCI-DSS v4.0.1 lulus sebelum `ECR-to-EDC` aktif. | Direktur, DPO/PPDP & Auditor Keamanan |
| **Gate 3** *(Aktivasi Tiap Modul dari 26 Dormant)* | Feature flag `Flipt` hanya boleh dibuka bila dokumen izin **BAPETEN / Kemenkes / Hiperkes**, kalibrasi CMMS, RKK/SPK SDM terkait, & analisis kelayakan RBA terverifikasi lengkap di sistem. | Direktur, Komite Medik & Dewan Pengawas |

---

## 5. Master Risk Register & Rencana Mitigasi Proyek (2026–2036+)

| ID | Kategori | Risiko Proyek Utama | Peluang / Dampak | Rencana Mitigasi & Kontinjensi Konkret |
| :--- | :--- | :--- | :--- | :--- |
| **PRJ-01** | Jadwal & Regulasi | Terlambatnya pengesahan PKS eksternal (Dukcapil, Bank BJB H2H, BSrE) menghambat uji integrasi Wave 1 sebelum tenggat **Jun/Jul 2027**. | Tinggi / Kritis | Memulai seluruh administrasi PKS sejak **Minggu ke-1 Fase 0**, menggunakan *sandbox mock* tervalidasi selama menunggu kredensial produksi, dan memisahkan *Wave 2* bridging sekunder (`ADR-004`). |
| **PRJ-02** | Teknis & Migrasi | Data SIMRS lama kotor (NIK ganda, stok batch tanpa tanggal ED, piutang belum terekonsiliasi) merusak *Full Historical ETL*. | Tinggi / Tinggi | Melakukan *Data Profiling & Cleansing* sejak Fase 0 (WBS-0.5), *staging quarantine* untuk catatan bermasalah, dan wajib *14–30 hari Parallel Run* sebelum *cutover* (`ADR-009`). |
| **PRJ-03** | Klinis & Adopsi | Penurunan kecepatan layanan Poli/IGD atau penolakan DPJP pada minggu awal penggunaan RME, *Smart Resume*, & *Tablet BCMA*. | Sedang / Tinggi | Menurunkan *click-fatigue* lewat UI *Keyboard-First* & target *Smart Resume <2 mnt* (`ADR-011`), login instan *FIDO2/NFC*, penempatan pendamping unit (*floor walkers*) saat *Parallel Run*, dan dukungan kebijakan Direksi. |
| **PRJ-04** | Keamanan & Privasi | Kebocoran data pasien atau keterlambatan aktivasi kontrol **PP 33/2026** menjelang **16 Jan 2027**. | Sedang / Kritis | Menjadikan penunjukan DPO, RoPA, & kontrol dasar enkripsi/masking sebagai prioritas **Fase 0**, serta mengunci **Layer 2 AI** di belakang gerbang DPIA Wave 2 (`ADR-003`). |
| **PRJ-05** | Sumber Daya & Anggaran | Keterlambatan pengadaan server Proxmox/LTO-9 pada skema pengadaan pemerintah (*E-Katalog V6 / APBD-BLUD*). | Sedang / Tinggi | Memulai proses RUP/E-Katalog perangkat keras pada awal Fase 0; sambil menunggu perangkat fisik tiba di ruang server, tim pengembang bekerja pada *staging environment* di **DR Site Diskominfo Jabar / server dev sementara** tanpa menunda sprint kode. |
| **PRJ-06** | Hukum Klaim | Pergeseran aturan teknis mendadak saat evaluasi nasional **KMK 177/2026** (iDRG/KRIS/RBKP) atau terbitnya adendum baru **BA Kesepakatan**. | Tinggi / Sedang | Arsitektur **Hybrid Rules Engine (`cel-go` + `OPA`)** memungkinkan Tim Casemix memperbarui *Hot-Reloadable Rule Pack* & matriks tabel tarif tanpa *redeploy* kode inti Go maupun kehilangan riwayat versi aturan klaim lama. |

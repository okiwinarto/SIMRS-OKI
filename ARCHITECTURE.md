# ARCHITECTURE.md — Arsitektur Sistem & Enterprise SIMRS UOBK RSD Sidawangi

**Proyek:** Mega Project SIMRS — UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Versi Blueprint:** `v1.0.0-blueprint` | **Horizon Desain:** 2026–2036+ (Retensi RME $\ge 25$ Tahun s.d. 2051+)  
**Status:** Terkunci (*Accepted*) sesuai [`ADR-001` s.d. `ADR-012`](docs/adr/ADR-001-to-012-DECISION-LOG.md) | **Tanggal:** 12 Desember 2026  

---

## 1. Tujuan, Konteks Institusi & Prinsip Arsitektur

**UOBK RSD Sidawangi Provinsi Jawa Barat** (bertransformasi dari RS Paru Provinsi Jawa Barat melalui *Kepgub Jabar No. 445/Kep.41-Dinkes/2026* dan berstatus PPK-BLUD melalui *Kepgub Jabar No. 900/Kep.1218-Yansos/2016*) beroperasi **24/7/365 *mission-critical*** sebagai pusat rujukan regional **Paru & Klinik Pagoda TB-MDR/TB-RO** sekaligus rumah sakit daerah komprehensif (IGD 24 jam, ICU, Rawat Inap ~138+ TT menuju 12 kriteria **KRIS** dan proyeksi 200–250 TT, IBS/OK, Perinatologi/PONEK, Lab lengkap termasuk TCM GeneXpert, Radiologi DR/CT, serta Farmasi 24 jam).

Arsitektur ini dirancang berdasarkan **lima prinsip mutlak**:
1. **Kedaulatan Data & Kelangsungan Layanan Lokal (*Sovereign On-Premise First — ADR-008*):** Seluruh layanan IGD, ICU, Rawat Inap, OK, Farmasi, dan Kasir wajib berjalan **100% lokal di data center RS tanpa bergantung koneksi internet ISP**, dan tidak ada satu byte pun data PHI/RME/DICOM/NIK yang keluar dari wilayah hukum Indonesia (**PP 71/2019 Ps. 20**, **PP 28/2024 Ps. 966**, **UU PDP 27/2022 Ps. 56**).
2. **Isolasi *Blast Radius* (*Hybrid Modular Core + Specialized Services — ADR-001/002*):** Inti bisnis rumah sakit dikemas dalam *Modular Monolith* berbatas *Bounded Context* ketat agar transaksi klinis tetap atomik ACID dan berlatensi UI/API $<100\text{ ms}$, sementara jembatan eksternal yang latensinya tak terduga (BPJS, SATUSEHAT, BSrE, SITB), aliran IoMT berfrekuensi tinggi, rendering PDF/A-3, dan inferensi AI dipisahkan ke layanan spesialis terisolasi.
3. **Kepatuhan Hukum & Integritas Klaim by Design (*ADR-003, Red Lines #1–#15*):** Imutabilitas RME (*append-only* + Addendum ber-TTE BSrE), gerbang deterministik *"No RME, No Claim"* (**SEB 5 Lembaga 30 Jul 2026** & **SE Dirjen Keslan RS.01.04/D/8399/2026**), serta etika optimalisasi klaim INA-CBG/iDRG anti-*upcoding* (**PMK 16/2019**) ditegakkan langsung oleh skema database, trigger, dan mesin aturan deterministik—bukan sekadar himbauan prosedur.
4. **Kesiapan Multi-RS Pemprov Jawa Barat sejak Hari ke-1 (*ADR-007*):** Meskipun *deployment* awal didedikasikan untuk UOBK RSD Sidawangi, seluruh tabel transaksional, klinis, dan keuangan wajib memiliki `facility_id` dengan **PostgreSQL Row-Level Security (RLS)** agar siap menjadi sel otonom maupun terfederasi pada *Regional HIE* Pemprov Jabar.
5. **Evolvabilitas >10 Tahun Tanpa *Rewrite* (*ADR-005*):** Seluruh modul ekspansi masa depan (29 modul dalam 7 klaster `mod_*.*`) dikunci melalui **Extension SPI** dan **OpenFeature + Flipt `1.62.1`**, menjaga 26 modul ekspansi tetap *dormant* hingga prasyarat SDM, izin BAPETEN/Hiperkes, dan kesiapan bisnis Fase 2–4 terpenuhi.

---

## 2. Pemodelan C4 Enterprise & System Architecture

### 2.1 C4 Level 1 — System Context Diagram

Diagram konteks berikut memetakan interaksi aktor manusia di lingkungan rumah sakit serta batas integrasi antara SIMRS UOBK RSD Sidawangi dengan ekosistem eksternal **Wave 1 (Wajib)** dan **Wave 2 (Ekspansi)**.

```mermaid
flowchart TB
    subgraph Actors["Aktor Pengguna UOBK RSD Sidawangi"]
        Clinician["Tenaga Klinis\n(DPJP, Dokter IGD, Perawat/BCMA, Apoteker, Lab/Rad)"]
        Casemix["Tim Casemix & TKMKB\n(Koder, Verifikator Internal, Auditor Mutu)"]
        BackOffice["Staf Keuangan & Back-Office\n(Kasir, Bendahara BLUD, Akuntansi, Farmasi Logistik, HRD/IPSRS)"]
        Mgmt["Direksi, Dewas & Admin IT/TTIS\n(Pemilik BLUD Pemprov Jabar, DPO/PPDP)"]
        Patient["Pasien, Keluarga & PMO TB-RO\n(Kiosk APM, Portal, Telemedisin, VOT)"]
    end

    SIMRS["SISTEM SIMRS UOBK RSD SIDAWANGI\n(Hybrid Modular Monolith + Specialized Services\nOn-Premise HA + Warm DR Sovereign Cloud)"]

    subgraph ExtWave1["Ekosistem Eksternal Wave 1 (Mandatory — ADR-004 & ADR-010)"]
        SATUSEHAT["SATUSEHAT Kemenkes\n(FHIR R4/R5, KYC/IHS, 22 Resources)"]
        BPJS["BPJS Kesehatan & E-Klaim NCC\n(VClaim, Antrol, Aplicares, FRISTA, i-Care, Apotek, iDRG/INA-CBG)"]
        KemenkesProg["Kemenkes & Dukcapil\n(SITB TB/TB-RO, SIHA, SIRS v6, SISRUTE, ASPAK, SKDR, Dukcapil)"]
        JabarGov["Ekosistem Pemerintah & Keuangan\n(BSrE BSSN v2, Bank BJB RKUD + QRIS SNAP BI, Non-BPJS Jabar-Cirebon, JDS/Sapawarga)"]
        LabPACS["Alat Medis & Modalitas Wave 1\n(LIS GeneXpert/Hema/Kimia/AGD, PACS DR/CT/Bronkoskopi/Spirometri, ZPL/FRISTA)"]
    end

    subgraph ExtWave2["Ekosistem Eksternal Wave 2 (Expansion — ADR-004, ADR-005, ADR-010)"]
        MultiPayer["Penjamin Multi-Payer & SIPD-RI\n(JR-Care/IRSMS, BPJSTK e-PLKK PAK, AdMedika/Inhealth/Owlexa, Taspen, Asabri, SIPD-RI, E-Katalog V6)"]
        PayExpand["Multi-Bank SNAP BI & ECR-EDC\n(VA Himbara, BI-FAST, QRIS Tap NFC, Terminal EDC Kasir)"]
        IoMTICU["IoMT Bedside & Ekspansi\n(IEEE 11073 SDC Monitor/Ventilator ICU, SINKARKES e-ICV, Portal MCU HRD)"]
    end

    Clinician <--> SIMRS
    Casemix <--> SIMRS
    BackOffice <--> SIMRS
    Mgmt <--> SIMRS
    Patient <--> SIMRS

    SIMRS <--> SATUSEHAT
    SIMRS <--> BPJS
    SIMRS <--> KemenkesProg
    SIMRS <--> JabarGov
    SIMRS <--> LabPACS

    SIMRS <--> MultiPayer
    SIMRS <--> PayExpand
    SIMRS <--> IoMTICU
```

### 2.2 C4 Level 2 — Container Architecture Diagram

Diagram Container menampilkan pembagian runtime teknologi terverifikasi **Desember 2026 (ADR-002)** di atas klaster **Hybrid Sovereign On-Premise HA (ADR-008)**, memperlihatkan isolasi zona jaringan (`VLAN-10` s.d. `VLAN-70` termasuk `VLAN-30` IoMT/PACS dan `VLAN-55` Payment/ECR-EDC).

```mermaid
flowchart TB
    subgraph ClientTier["Tier Klien & Periferal RS (VLAN-40 Klinis / VLAN-50 Back-Office / VLAN-70 Publik)"]
        SPA["simrs-desk SPA\n(React 19.3 + TS strict + Vite 8.4 + Serwist 9.x + SQLite Wasm OPFS)"]
        Portal["patient-portal-kiosk\n(Next.js 16.5 LTS: Kiosk APM, Portal, VOT)"]
        Bedside["sidawangi-bedside-app\n(Flutter 3.50.x Tablet/Handheld: BCMA, TTV, Visite)"]
        Agent["simrs-device-agent\n(Go 1.27.5 Local Daemon: ZPL, FRISTA, NFC, ECR-EDC Wave 2)"]
    end

    subgraph SecurityEdge["Tier Keamanan, Gateway & Identitas"]
        GW["API Gateway + Coraza WAF\n(TLS 1.3, Rate Limit, X-Context-Patient-Id, Idempotency)"]
        IAM["Keycloak 26.8.2 + Cerbos/OPA\n(OIDC, FIDO2/NFC, RBAC/ABAC/DS4P, Break-the-Glass)"]
        Vault["OpenBao v2.7.3 (MPL 2.0)\n(KMS Envelope Encryption, Kunci SNAP BI & E-Klaim)"]
        Flags["OpenFeature + Flipt v1.62.1\n(Feature Flag Gate per facility_id / unit_id)"]
    end

    subgraph AppServices["Tier Aplikasi & Layanan Spesialis (Talos/RKE2 + Cilium mTLS)"]
        Core["simrs-core (Go 1.27.5 Modular Monolith)\n(EMPI, RME, TB-RO, Farmasi, Billing, BLUD, Casemix, SPI mod_*)"]
        Interop["interop-hub (Go 1.27.5)\n(Circuit Breaker, Backoff+Jitter, DLQ, Reconcile)"]
        IoMT["iomt-device-gateway (Go 1.27.5)\n(ASTM/HL7v2 LIS, DICOMweb, IEEE 11073 SDC Wave 2)"]
        DocSvc["doc-signer-service\n(Typst 0.15.1 + Gotenberg 9.x -> PDF/A-3 -> BSrE PAdES-LTV)"]
        AISvc["ai-analytics-service (Python 3.15 + FastAPI 0.167)\n(Wave 2: Advisory CDI NLP, CAD CXR TB, Forecasting)"]
        EKlaim["Container E-Klaim NCC v5.10+/v6.x\n(VLAN-10 / ns-eklaim-grouper, PriorityClass: low-batch-casemix)"]
    end

    subgraph DataFabric["Tier Data, Event, Storage & Analitik"]
        PG["PostgreSQL 18 HA (CloudNativePG 1.31.0)\n+ TimescaleDB 2.32.2 + pgvector 1.0.0+ + RLS"]
        Valkey["Valkey 9.2.2 (BSD-3-Clause)\n(Antrean, Bed KRIS Cache, Session, Single-Flight Token)"]
        NATS["NATS JetStream 2.15.3\n(Event Backbone, Debounce 30-60 dtk, DLQ)"]
        Search["Typesense 30.2\n(Lookup <15ms EMPI, ICD-10-IM, KFA, SNOMED)"]
        PACS["Orthanc PACS 1.13.1\n(DICOM DIMSE/DICOMweb, DR/CT/Bronkoskopi/Spirometri)"]
        S3["Ceph RGW 20.2.x / SeaweedFS\n(S3 Object Lock WORM Compliance 25 Tahun)"]
        OLAP["ClickHouse 26.8 LTS + DuckDB 2.0.1 LTS\n(SIRS v6, SAP BI, ABC Unit Cost, Revenue Leakage)"]
    end

    SPA --> Agent
    SPA & Portal & Bedside --> GW
    GW --> IAM
    GW --> Core & Portal
    Core & Interop & DocSvc --> Vault
    Core --> Flags
    Core --> PG & Valkey & Search
    PG -- "Outbox CDC (pgoutput)" --> NATS
    NATS --> Interop & DocSvc & AISvc
    Interop <--> EKlaim
    IoMT --> NATS & PACS & PG
    DocSvc --> S3
    PACS --> S3
    PG -- "CDC Stream" --> OLAP
    S3 --> OLAP
```

### 2.3 C4 Level 3 — Component Architecture (`simrs-core` & Casemix Hybrid Engine)

Di dalam biner **`simrs-core` (`Go 1.27.5`)**, setiap domain bisnis diisolasi sebagai *Bounded Context* di bawah `internal/modules/` dengan **skema PostgreSQL masing-masing**. Komunikasi antar-modul hanya diizinkan melalui *In-Process Facade Interface* (untuk kueri baca/perintah sinkron lintas konteks yang membutuhkan ACID lokal) atau melalui *Transactional Outbox Event* via **NATS JetStream `2.15.3`** (untuk efek samping asinkron).

```mermaid
flowchart TB
    subgraph SimrsCore["simrs-core (Go 1.27.5 Modular Monolith — Bounded Contexts)"]
        direction LR
        subgraph CoreCtx["Konteks Inti Wave 1 MVP"]
            EMPI["core/empi & iam\n(Skema: core.* | NoRM Damm/Luhn, Blind Index NIK, Kredensial STR/SIP)"]
            Flow["patient_flow\n(Skema: core.* | Antrol 1-7, ADT, Bed KRIS 12 Kriteria, Isolasi TB-RO)"]
            Clinical["clinical\n(Skema: clinical.* | IGD NEWS2, Poli JSON Form, TB-RO Pagoda, Askep 3S, Append-Only RME)"]
            Pharmacy["pharmacy\n(Skema: pharmacy.* | CPOE, CDSS 3-Tier, FEFO Batch Lock, BCMA e-MAR)"]
            Ancillary["ancillary\n(Skema: clinical.* | LIS Order/Critical Read-Back, RIS MWL, Gizi, CSSD)"]
            Billing["billing & accounting\n(Skema: billing.*, accounting.* | Tarif 5D, SNAP BI, SAP Akrual, Remunerasi)"]
        end

        subgraph CasemixCtx["Konteks Flagship Optimalisasi Klaim (ADR-003)"]
            CasemixCore["casemix\n(Skema: casemix.* | 6 Tabel Dual-Grouper, Dual-Pane API, Pre-Claim Gate)"]
            RuleEng["Hybrid Dual-Layer Rules Engine\nLayer 1 (Wave 1): cel-go v0.31.0 + OPA v1.23.1 + Temporal Go SDK v1.52.0\nLayer 2 (Wave 2): Bridge ke Advisory AI Python (evidence_ref + HITL)"]
            CasemixCore <--> RuleEng
        end

        subgraph SPICtx["Extension SPI & ModuleRegistry (ADR-005)"]
            SPI["ModuleContractRegistry\n(Atlas/Goose per skema, RBAC/Menu Descriptor, OpenFeature + Flipt 1.62.1)"]
            Wave2Mods["Aktif Wave 2 (Quick-Win):\nmod_mcu.* | mod_executive.* | mod_travel_vac.*"]
            DormantMods["26 Modul Dormant (Phase 3-4):\nmod_cathlab.* | mod_chemo.* | mod_radiotherapy.* | mod_dialysis.* | mod_sleeplab.* | mod_academic.* | mod_mobile_clinic.* | (+19 lainnya)"]
            SPI --> Wave2Mods
            SPI -. "Flag OFF sampai izin/SDM siap" .-> DormantMods
        end
    end

    Outbox["Transactional Outbox + Audit Ledger\n(Skema: interop_outbox.*, audit.*)"]
    CoreCtx --> Outbox
    CasemixCtx --> Outbox
    SPICtx --> Outbox
```

---

## 3. Keputusan Pola Arsitektur & Strategi Pentahapan (`ADR-001` s.d. `ADR-007`)

### 3.1 Mengapa *Hybrid Modular Core + Specialized Services* (Bukan Microservices Murni di Hari ke-1)

- **Menghindari *Distributed Monolith Tax*:** Pada fase peluncuran 2027, tim inti RSUD + pengembang dedikasi (**ADR-006**) berfokus mengejar tenggat krusial (`1 Jan 2027` SE Keslan, `16 Jan 2027` PP 33/2026, `Jun/Jul 2027` *"No RME, No Claim"*, `12 Jun 2028` PMK 6/2026). Memecah 15–20 modul klinis-finansial menjadi *microservices* terpisah pada hari ke-1 akan memaksa pemeliharaan 20 pipeline CI/CD, 20 database/skema terpisah, dan transaksi terdistribusi untuk alur sederhana seperti *Registrasi $\rightarrow$ Triase $\rightarrow$ Order Lab $\rightarrow$ Billing*.
- **Isolasi Kegagalan di Titik Kritis:** Dengan mengekstrak **`interop-hub`**, **`iomt-device-gateway`**, **`doc-signer-service`**, dan **`ai-analytics-service`** sejak hari ke-1, gangguan pada API eksternal (BPJS lambat, server BSrE timeout), ledakan pesan TCP/MLLP dari alat lab/ICU, atau beban komputasi PDF/AI tidak akan pernah memblokir *goroutine* maupun *connection pool* transaksi IGD/Rawat Inap di `simrs-core`.
- **Evolusi *Strangler / Cell-Based* 2026–2036+:** Suatu *Bounded Context* hanya boleh diekstrak menjadi layanan independen jika memenuhi minimal dua pemicu objektif: (1) lonjakan trafik ekstrem asimetris (mis. Antrean/Portal pagi hari), (2) ukuran tim melebihi $>3$ *squad* paralel dengan konflik *release cadence*, (3) regulasi isolasi SaMD/keuangan khusus, atau (4) konsolidasi *Regional Shared Services* lintas RSUD Pemprov Jawa Barat.

### 3.2 Arsitektur *Extension SPI* & Isolasi 29 Modul Ekspansi (`ADR-005`)

Seluruh 29 modul ekspansi dalam 7 klaster (`09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`) diwajibkan mematuhi kontrak **Extension SPI (`ModulePlugin`)** tanpa pengecualian:
1. **Wave 2 Quick-Win (3 Modul Aktif):** `mod_mcu.*` (MCU Korporasi koridor industri Rebana + PAK Paru `e-PLKK`, dengan portal HRD dibatasi hanya status *Fit/Unfit* patuh UU PDP), `mod_executive.*` (Paviliun Non-JKN & layanan wellness), dan `mod_travel_vac.*` (Vaksinasi Internasional **`e-ICV Sinkarkes`** + *cold-chain* $2\text{--}8^\circ\text{C}$).
2. **26 Modul *Dormant* (Fase 3–4):** `mod_cathlab.*`, `mod_iccu.*`, `mod_cardio_diag.*`, `mod_chemo.*`, `mod_radiotherapy.*`, `mod_mdt.*`, `mod_palliative.*`, `mod_nucmed.*`, `mod_btkv.*`, `mod_stroke.*`, `mod_endoscopy.*`, `mod_urology.*`, `mod_dialysis.*`, `mod_sleeplab.*`, `mod_pft_adv.*`, `mod_genomics.*`, `mod_hbot.*`, `mod_nicu_picu.*`, `mod_child_dev.*`, `mod_ivf.*`, `mod_geriatric.*`, `mod_wound_aesthetic.*`, `mod_transplant.*`, `mod_homecare.*`, `mod_academic.*`, dan `mod_mobile_clinic.*` **wajib tetap terisolasi di belakang `OpenFeature + Flipt v1.62.1`** hingga perizinan resmi (BAPETEN BALIS Online, Izin Dialisis, Kemnaker Hiperkes, MTA Biobank UU 17/2023 Ps. 339, Co-Sign RS Pendidikan) serta kesiapan alat dan SDM terpenuhi.
3. **Kontrak Nol-Kopling Lintas Skema:** Modul `mod_*.*` memiliki berkas migrasi Atlas/Goose terpisah, dilarang melakukan SQL `JOIN` langsung ke `clinical.*`, `pharmacy.*`, atau `billing.*`, dan berkomunikasi melalui *Event Bus NATS JetStream* (`mod.<modul>.<event>.v1`) untuk *Auto-Charge Capture*, pemotongan konsinyasi UDI, serta pelaporan SATUSEHAT/eksternal.

### 3.3 Hybrid Dual-Layer Rules Engine untuk Optimalisasi Klaim (`ADR-003`)

- **Wave 1 (100% Deterministik — Siap Tanpa Hambatan Regulasi AI):**
  - **Layer 1 (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0`):** Mengeksekusi seluruh kaidah **Berita Acara (BA) Kesepakatan Kemenkes–BPJS**, gerbang *"No RME, No Claim"* (SLA DPJP 1×24j RJ/IGD & 2×24j RI, 100% paritas E-Klaim $\leftrightarrow$ SATUSEHAT, TTE BSrE PAdES-LTV), aturan **KMKB/UR**, validasi `validcode`/`accpdx`/`multiplicity` iDRG, serta **5 *Executable Clinical Pathway* awal** (TB-RO/TB Paru, Pneumonia/CAP, PPOK Eksaserbasi, Gagal Napas/ICU, & SC/PONEK) secara deterministik, *hot-reloadable* melalui tabel `casemix.rule_packs`, dan terekam pada snapshot audit imutabel.
  - **Shadow Preview Worker (Non-Blocking):** Memanggil container **E-Klaim v5.10+/v6.x** secara asinkron untuk simulasi paralel INA-CBG & iDRG (*debounce `30–60 detik` configurable*) guna menyuplai *Dual-Pane Claim Optimization Workbench* dan *Point-of-Care CDI Evidence Chips* (Tier-3 *non-blocking*, bebas *leading query*).
- **Wave 2 (Layer 2 Advisory AI NLP On-Premise — Pasca-DPIA `PP 33/2026`):**
  - Layanan **`ai-analytics-service` (`Python 3.15 + FastAPI 0.167`)** dijalankan murni *on-premise* di GPU/server internal RS setelah pengesahan **DPIA PP 33/2026 Ps. 120–121** dan verifikasi batas **SaMD KMK 951/2026**.
  - AI hanya berperan sebagai *read-only candidate extractor* yang **wajib** menyertakan tautan `evidence_ref` + `SHA-256` ke baris CPPT/Lab/Radiologi asli (**Red Line #10 & #15**), harus disetujui eksplisit oleh DPJP/Koder (*Human-in-the-Loop*), dan dievaluasi ulang oleh Layer 1 Deterministik sebelum dapat masuk ke berkas klaim.

### 3.4 Multi-Facility Readiness sejak Hari ke-1 (`ADR-007`)

Seluruh tabel pada skema `core`, `clinical`, `pharmacy`, `billing`, `accounting`, `casemix`, `interop_outbox`, dan `mod_*` wajib menyertakan kolom `facility_id UUID NOT NULL` dengan **PostgreSQL Row-Level Security (RLS)** aktif.
- **Mode Deployment Fase 1–2 (Dedicated Cell RSD Sidawangi):** Satu `facility_id` utama untuk UOBK RSD Sidawangi (mendukung multi-instalasi/klinik satelit seperti *Mobile Respiratory Bus*), menjamin isolasi fisik dan kedaulatan penuh saat jaringan antar-gedung/ISP putus.
- **Mode Evolusi Fase 3–4 (Federasi RSUD Pemprov Jawa Barat):** Memungkinkan replikasi biner dan skema yang identik ke RSUD lain di bawah Dinas Kesehatan Provinsi Jawa Barat (baik sebagai *Autonomous Local Cell* per RS maupun *Shared Regional Control Plane* dengan `facility_configs` terpisah untuk Kode PPK BPJS, Kode Faskes SATUSEHAT, sertifikat BSrE, dan Pergub Tarif masing-masing).

---

## 4. Topologi Infrastruktur Hybrid Sovereign HA/DR (`ADR-008`)

Arsitektur fisik dan jaringan mematuhi **PP 71/2019 Ps. 20** (penempatan sistem/data PSE Lingkup Publik di wilayah NKRI) serta ketahanan *zero-ISP-dependency*:

1. **Primary Site — On-Premise HA Cluster (Data Center UOBK RSD Sidawangi, Cirebon):**
   - **Compute & Virtualization:** 4-Node Hyper-Converged Cluster berbasis **Proxmox VE `9.3`** + **Native Ceph `20.2.x` (*Tentacle*)** (penyimpanan 3-tier: NVMe OLTP, Capacity HDD/EC untuk PACS, serta **S3 Object Lock WORM `COMPLIANCE Mode`** untuk retensi RME 25 tahun).
   - **Kubernetes & Stateful Orchestration:** **Talos Linux `v1.14.8`** / **RKE2 `v1.37.3`** dengan **Cilium `1.20.5` eBPF CNI** (mTLS antar-pod otomatis + L7 NetworkPolicy), **CloudNativePG `1.31.0`** (PostgreSQL `18` HA Synchronous/Async streaming + WAL archiving), **Harbor Private Container Registry** (operasional *air-gapped* bila internet mati), dan **Argo CD `3.6.6`** GitOps.
   - **Micro-Segmentation 8 Zona VLAN (`VLAN-10` s.d. `VLAN-70`):**
     - `VLAN-10`: **Core Compute & Data** (`simrs-core`, PostgreSQL 18, Valkey `9.2.2`, NATS JetStream `2.15.3`, Typesense `30.2`, Ceph S3 WORM, OpenBao `v2.7.3`, Keycloak `26.8.2`, Container **E-Klaim NCC** `ns-eklaim-grouper` — nol akses langsung dari PC klien atau internet, hanya diakses `interop-hub` via Cilium mTLS — serta layanan AI Lokal Wave 2).
     - `VLAN-20`: **Interop DMZ & WAF** (API Gateway `Envoy/APISIX`, Coraza WAF, CrowdSec, `interop-hub`, `doc-signer-service`, serta Portal Pasien Next.js / Telemedisin / Portal MCU).
     - `VLAN-30`: **IoMT & PACS** (`Orthanc 1.13.1`, `iomt-device-gateway`, LIS, modalitas radiologi/bronkoskopi/spirometri, & `IEEE 11073 SDC` Wave 2 — terisolasi total dari internet publik).
     - `VLAN-40`: **Terminal Klinis & Wi-Fi 6E/7** (PC RME IGD/Poli/Ranap, Tablet Flutter BCMA, Kiosk APM/FRISTA, & `simrs-device-agent`).
     - `VLAN-50`: **Back-Office & Administrasi** (BLUD, Casemix/TKMKB `READ_ONLY_CLAIM_EVIDENCE`, HRIS, Gudang, Manajemen).
     - `VLAN-55`: **Payment Hub & `ECR-to-EDC`** (Terminal EDC Kasir & Payment Kiosk Wave 2 terisolasi ketat sesuai **PCI-DSS v4.0.1**, dengan kesiapan struktur VLAN sejak Wave 1).
     - `VLAN-60`: **OOB Management, SIEM & Air-Gapped Backup** (Manajemen *Out-of-Band*, `Wazuh`/`Suricata`/`Argo CD`, Bastion FIDO2, & *Pull-Based Air-Gap Backup `LTO-9`*).
     - `VLAN-70`: **Tamu & Publik** (*Guest Wi-Fi* pasien/pengunjung — nol routing ke `VLAN-10..60`).
2. **Disaster Recovery Site — Warm Sovereign DR (PDN / Data Center Diskominfo Pemprov Jabar):**
   - Replikasi WAL PostgreSQL asinkron terenkripsi (`RPO < 5 menit`, replikasi Ceph/S3 asinkron untuk arsip PDF/A-3 bertanda tangan dan citra PACS prioritas) dengan prosedur failback teruji (`RTO < 15 menit`).
3. **Immutable Air-Gapped Backup (`3-2-1-1-0`):**
   - 3 salinan, 2 media berbeda, 1 offsite di Sovereign DR Jabar, **1 salinan fisik *air-gapped* pada Tape Library LTO-9** (kebal terhadap enkripsi *ransomware* maupun kompromi kredensial admin), dan **0 error** melalui uji restore otomatis berkala.

---

## 5. Matriks Atribut Kualitas, Target SLA & Pengendalian Red Lines

| Atribut Kualitas | Target Kuantitatif Terkunci | Mekanisme Arsitektural Penjamin |
| :--- | :--- | :--- |
| **Responsivitas Klinis RME** | UI `<100 ms`; API RME p95 `<150 ms`; Search EMPI/ICD/KFA `<15 ms` | SPA React `19.3` lokal + SQLite OPFS prefetch + Typesense `30.2` + `sqlc`/`pgx/v5` + isolasi preview E-Klaim via NATS debounce `30–60 dtk` + offloading analitik ke ClickHouse `26.8 LTS`. |
| **Ketersediaan (*Availability*)** | `99.95% – 99.99%` (24/7/365 IGD/ICU/Farmasi) | 4-Node Proxmox/Ceph HA, CNPG failover lokal `<30 dtk`, *Zero-Downtime Expand-and-Contract DB Migration*, dan *Offline-First Continuity Mode* di IGD/Bangsal. |
| **RPO & RTO Bencana** | Lokal: RPO `0 dtk`, RTO `<30 dtk`<br>DR Sovereign: RPO `<5 mnt`, RTO `<15 mnt` | Streaming replication CNPG lokal, WAL shipping $\le 60\text{ dtk}$ ke Warm DR PDN/Diskominfo Jabar, & LTO-9 air-gapped. |
| **Ketahanan Data & Retensi** | Retensi aktif-inaktif $\ge 25$ tahun (2026–2051+) | PostgreSQL declarative time-partitioning + Ceph RGW `20.2.x` S3 Object Lock (`COMPLIANCE Mode`) + PDF/A-3 + BSrE PAdES-LTV. |
| **Integritas Transaksi & Stok** | Zero double-charge, zero minus stok FEFO, zero salah-pasien | `Idempotency-Key` wajib, Pessimistic Row Lock berurutan `ORDER BY batch_id ASC`, Optimistic `version` CPPT, & header wajib `X-Context-Patient-Id` (`409` jika silang tab). |
| **Kepatuhan & Anti-Fraud** | 100% kepatuhan 15 *Hard Red Lines* (termasuk Red Line #15) | Trigger `BEFORE UPDATE OR DELETE` RME, `audit.claim_optimization_ledger` hash-chained, RBAC `READ_ONLY_CLAIM_EVIDENCE` koder, OpenBao `v2.7.3` + blind index NIK, & nol AI cloud asing. |

---

## 6. Ketertelusuran Keputusan Arsitektur (`ADR-001` s.d. `ADR-012`)

| ID ADR | Keputusan Terkunci | Dampak Langsung pada Arsitektur |
| :--- | :--- | :--- |
| **ADR-001** | Peluncuran Bertahap 2027 | Memisahkan ruang lingkup **Wave 1 MVP** (RME Inti, Bridging Wajib, Billing BLUD, Optimalisasi Klaim Deterministik) dari Wave 2 & Wave 3–4 agar aman mengejar tenggat 2027–2028. |
| **ADR-002** | Stack Resmi Desember 2026 | Mengunci `Go 1.27.5`, `Python 3.15 + FastAPI 0.167`, `React 19.3 + Vite 8.4`, `Next.js 16.5 LTS`, `Flutter 3.50`, `PG 18 CNPG 1.31 + TimescaleDB 2.32 + pgvector`, `Valkey 9.2`, `NATS 2.15`, `Typesense 30.2`, `Ceph 20.2 / SeaweedFS`, `Orthanc 1.13.1`, `ClickHouse 26.8 + DuckDB 2.0`, `Keycloak 26.8`, `OpenBao 2.7.3`, `Flipt 1.62.1`, `Typst 0.15 + Gotenberg 9`. |
| **ADR-003** | Optimalisasi Klaim Flagship | Menempatkan Dual-Engine Deterministik (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal v1.52.0` + Shadow Preview E-Klaim + Dual-Pane Workbench + 5 CP) di Wave 1, dan Layer 2 Advisory AI di Wave 2 pasca-DPIA PP 33/2026. |
| **ADR-004** | Prioritas Bridging & Payment | Mengunci SATUSEHAT, BPJS + E-Klaim, SITB, BSrE v2, Dukcapil, Bank BJB RKUD + QRIS SNAP BI, & Non-BPJS Jabar–Cirebon di Wave 1; JR-Care, e-PLKK, TPA/COB, Multi-Bank SNAP BI, & ECR-EDC di Wave 2. |
| **ADR-005** | Prioritas 29 Modul Ekspansi | Menjalankan 3 *Quick-Win* (`mod_mcu.*`, `mod_executive.*`, `mod_travel_vac.*`) di Wave 2 melalui Extension SPI & Flipt; mengunci 26 modul lain tetap *dormant* hingga Fase 3–4. |
| **ADR-006** | Kepemilikan Kode & Tim | 100% kepemilikan source code di UOBK RSD Sidawangi/Pemprov Jabar dengan struktur monorepo bersih dan dokumentasi terpadu untuk tim In-House + Dedicated Engineers. |
| **ADR-007** | Multi-Facility Readiness | Mewajibkan kolom `facility_id` + PostgreSQL RLS pada hari ke-1 di seluruh tabel klinis/keuangan meskipun *deployment* awal dedikasi untuk RSD Sidawangi. |
| **ADR-008** | Topologi HA/DR Sovereign | Mengunci On-Premise HA 4-Node Proxmox `9.3`/Ceph `20.2`/Kubernetes + Warm Sovereign DR (PDN/Diskominfo Jabar) + LTO-9 Air-Gapped (`3-2-1-1-0`). |
| **ADR-009** | Strategi Migrasi Data | Mengunci *Full Historical ETL Migration + Parallel Run (14–30 Hari)* berbasis verifikasi checksum SHA-256 & Automated Diff Checker sebelum cutover. |
| **ADR-010** | IoMT & Periferal | Memprioritaskan LIS bidirectional (GeneXpert/AGD/Hema/Kimia), Orthanc PACS (DR/CT/Bronkoskopi/Spirometri), & `simrs-device-agent` (ZPL/FRISTA) di Wave 1; `IEEE 11073 SDC` & `ECR-to-EDC` di Wave 2. |
| **ADR-011** | UI/UX & Auth Lapangan | Mengunci *Clinical Precision Editorial + Night-Shift Adaptive* (`#0F172A`, *Deep Pulmonary Teal*, WCAG 2.2 AA), FIDO2/NFC Tap-and-Go, & Tablet Flutter BCMA ($\ge 44\text{px}$). |
| **ADR-012** | Tata Kelola Dokumen & Git | Mengunci SemVer (`v1.0.0-blueprint`), `.gitignore` anti-bocor, sinkronisasi `CHANGELOG.md` + `README.md` + tag Git pada setiap rilis terverifikasi. |

---

*Dokumen Referensi Lanjutan:* [`docs/architecture/TDD.md`](docs/architecture/TDD.md) | [`docs/architecture/DATA-MODEL.md`](docs/architecture/DATA-MODEL.md) | [`docs/architecture/API-SPEC.md`](docs/architecture/API-SPEC.md) | [`docs/governance/SECURITY-COMPLIANCE.md`](docs/governance/SECURITY-COMPLIANCE.md)

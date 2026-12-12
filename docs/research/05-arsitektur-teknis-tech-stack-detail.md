# Arsitektur Teknis, Evaluasi Tech Stack & Standar Rekayasa SIMRS UOBK RSD Sidawangi (Horizon 2026–2036+)

**Dokumen Riset:** `05-arsitektur-teknis-tech-stack-detail.md`  
**Penulis:** Principal Software Architect & Engineering Standards Expert  
**Konteks Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat — RSUD Khusus Paru Kelas B (BLUD Pemprov Jabar, Kab. Cirebon) dengan layanan unggulan Paru/TB-MDR serta layanan RS komprehensif (IGD 24 jam, ICU, Rawat Inap ~138+ TT menuju KRIS, IBS/OK, Lab, Radiologi, Farmasi 24 jam)  
**Target Umur Sistem:** >10 Tahun (2026–2036+), Operasi 24/7/365 Mission-Critical On-Premise HA + DR Sovereign Cloud, Siap Multi-RS Pemprov Jawa Barat  
**Tanggal Verifikasi Versi Stack:** Desember 2026 (seluruh versi stabil diverifikasi aktual terhadap rilis resmi hingga Desember 2026)

---

## Ringkasan Eksekutif & Keputusan Arsitektur Kunci

Merancang Sistem Informasi Manajemen Rumah Sakit (SIMRS) untuk **UOBK RSD Sidawangi** dengan masa hidup **>10 tahun (2026–2036+)** menuntut keseimbangan ekstrem antara **kecepatan pengembangan awal**, **ketahanan transaksi klinis-keuangan 24/7**, **kepatuhan hukum jangka panjang** (retensi RME 25 tahun Permenkes 24/2022, masa transisi Permenkes 6/2026 hingga 12 Juni 2028, serta UU PDP 27/2022), dan **kemampuan berevolusi** tanpa menulis ulang sistem (*rewrite*) ketika teknologi AI, genomik, iDRG, maupun konsolidasi RSUD Pemprov Jawa Barat berkembang.

Berikut ringkasan keputusan arsitektur utama (*Architectural Decision Records / ADR Summary*) yang direkomendasikan sebagai fondasi diskusi dan implementasi:

| Dimensi Arsitektur | Rekomendasi Utama (Recommended) | Opsi Alternatif Terkuat | Alasan Strategis Utama |
| :--- | :--- | :--- | :--- |
| **Pola Arsitektur Sistem** | **Hybrid: Modular Monolith Core (DDD Bounded Contexts) + Dedicated Specialized Services** (*Integration Hub*, *IoMT/DICOM Gateway*, *PDF/TTE Signer*, *AI/Analytics*) | Pure Modular Monolith pada tahun ke-1–2, lalu ekstraksi bertahap ke Cell-Based Services | Menghindari *distributed monolith tax* di hari ke-1 sekaligus mengisolasi latensi/kegagalan bridging eksternal (BPJS/SATUSEHAT/SITB/BSrE) dan stream IoMT dari inti klinis IGD/ICU. |
| **Backend Core & Interop** | **Go `1.27.5`** (Core Modular Monolith + Integration Hub + IoMT/HL7 Gateway + Local Device Agent) | **Opsi Alt A:** Java `25 LTS` + Spring Boot `4.2.0` (atau .NET `10 LTS`)<br>**Opsi Alt B:** TypeScript (`NestJS 12` / `Fastify 5` pada `Node.js 26 LTS`) + Go IoMT Gateway | Go menghasilkan binary statis ramping, latensi p99 deterministik, konkurensi goroutine unggul untuk HL7/ASTM/TCP alat medis, jejak RAM kecil di klaster on-prem, serta ekosistem stabil >10 tahun. |
| **Secondary AI/Data Service** | **Python `3.15.2/3.15.3`** + **FastAPI `0.167.x`** | Inference engine C++/ONNX/vLLM diorkestrasi via gRPC dari Go | Seluruh ekosistem Medical AI (CAD CXR TB, Voice-to-SOAP, predictive modeling, forecasting stok OAT) berpusat di Python. |
| **Frontend Klinis & Portal** | **React `19.3`** + **TypeScript `6.0`/`7.x` strict** + **Vite `8.4.x`** + **TanStack Router `1.170.x`** (RME SPA) & **Next.js `16.5` LTS** (Portal Publik) | **Vue `3.5` + Nuxt `4`** (atau SvelteKit `3`) | Ekosistem TanStack (`Query v5.108`, `Table v9`, `Virtual v3`), `React Hook Form v7.93 + Zod v4.6`, kompatibilitas Form Engine dinamis, dan ketersediaan talenta React-TS tertinggi di Indonesia/Jabar. |
| **Offline-First & Mobile** | **Serwist `9.x`** + **SQLite Wasm `3.55.0` (OPFS)** / **Dexie `4.4`** (Web IGD/Bangsal); **Flutter `3.50.x`** (Mobile Bedside BCMA & Visite) | React Native `0.89.x` (jika tim 100% JS/TS) + PowerSync `2.x` / ElectricSQL `1.5` | Flutter `3.50` dengan Impeller memberikan performa kamera barcode/QR, NFC/BLE, dan SQLite offline yang seragam dan stabil di perangkat Android perawat/dokter. |
| **OLTP & Time-Series Core** | **PostgreSQL `18`** (Cluster terpadu dengan **TimescaleDB `2.32.2`** + **pgvector `1.0.0+`**) atau **PG `19`** (OLTP) + **PG `18`** (TimescaleDB IoMT) | PostgreSQL `19` tunggal setelah TimescaleDB `2.33+` mendukung PG 19 secara GA | PG 18 menghadirkan AIO (read hingga 3× lebih cepat) & `uuidv7()` native sekaligus didukung resmi oleh TimescaleDB `2.32.2` pada Des 2026; dikelola via **CloudNativePG `1.31.0`**. |
| **Cache & Locking** | **Valkey `9.2.2`** (BSD-3-Clause) untuk cache, antrean display, session; **PostgreSQL Locks** untuk stok FEFO/billing | Redis Enterprise (komersial) | Menghindari risiko perubahan lisensi Redis sambil mempertahankan kompatibilitas protokol 100% dan stabilitas Linux Foundation. |
| **Event Backbone** | **NATS JetStream `2.15.3`** (+ Transactional Outbox PostgreSQL) | **Redpanda `26.3.1`** atau **Apache Kafka `4.4.0`** (untuk skala HIE Regional Jabar) | Jejak memori sangat kecil untuk on-prem RS, latency sub-milidetik, built-in persistent streams & DLQ semantics, mudah dioperasikan tim RSUD. |
| **Search, Object & PACS** | **Typesense `30.2`** (EMPI/ICD/KFA <15ms) atau **OpenSearch `3.10.1`**; **Ceph RGW `20.2.x`** / **SeaweedFS** (S3 WORM Object Lock — *bukan MinIO OSS*); **Orthanc `1.13.1`** (PACS/VNA) | Meilisearch `1.60.0`; dcm4chee-arc-light `5.35.0` (bila menjadi hub PACS multi-RS) | **Peringatan krusial 2026:** MinIO Community Edition telah diarsipkan dan dialihkan ke produk komersial AIStor. Ceph RGW / SeaweedFS menjamin S3 WORM Compliance legal 25 tahun tanpa risiko lisensi/CVE. |
| **OLAP / Data Warehouse** | **ClickHouse `26.8 LTS`** (+ **DuckDB `2.0.1 LTS`** & Parquet/Iceberg di S3 untuk riset/arsip) | PostgreSQL Read Replica (hanya cukup untuk tahun 1, gagal di tahun ke-5+) | Mengisolasi kueri berat SIRS v6, laporan BLUD SAP Akrual, ABC Unit Cost, dan BI Dewan Pengawas agar **nol-dampak** terhadap responsivitas RME IGD/ICU. |
| **PDF/A-3, Cetak & Alat** | **Typst `0.15.1`** + **Gotenberg `9.x` / WeasyPrint `70.0`** -> PDF/A-3 -> **BSrE PAdES-LTV**; **Local Device Agent (Go)** + **QZ Tray** / WebUSB & WebSerial | JasperReports / Apache PDFBox (jika stack Java) | Typst merender etiket, resume medis, dan dokumen klinis deterministik dalam hitungan milidetik; PDF/A-3 + LTV menjamin keabsahan forensik >25 tahun. |

---

## 1. Pola Arsitektur Sistem (Jangka Panjang 10+ Tahun)

### 1.1 Analisis Komparatif Mendalam

Dalam konteks UOBK RSD Sidawangi—rumah sakit khusus paru rujukan TB-MDR dengan ~138+ tempat tidur, IGD/ICU/Farmasi 24 jam, kebutuhan bridging ke minimal 10+ sistem eksternal, serta rencana ekspansi multi-RS di Pemprov Jawa Barat—pemilihan topologi layanan di hari ke-1 adalah keputusan paling menentukan keberhasilan atau kegagalan proyek (*architecture is what is hard to change later*).

| Kriteria Evaluasi | Pure Modular Monolith | Distributed Microservices (Day-1) | **Hybrid: Modular Monolith Core + Specialized Services (Rekomendasi)** |
| :--- | :--- | :--- | :--- |
| **Kompleksitas Operasional (Tim RSUD 6–15 Org)** | Rendah: 1 artefak rilis utama, debugging lokal mudah. | Sangat Tinggi: 15–25 repo/deployable, service mesh wajib, distributed tracing kompleks sejak hari ke-1. | **Terkendali:** 1 Core Deployable + 3–4 layanan spesialis berbatas tegas (*Integration Hub*, *IoMT Gateway*, *Document/Signer*, *AI/Analytics*). |
| **Integritas Transaksi Klinis & Finansial** | ACID tunggal di PostgreSQL (`Order + Billing + Stok FEFO` dalam satu transaksi lokal). | Butuh Saga/Outbox untuk *setiap* alur lintas domain, risiko *eventual consistency* pada stok/resep. | **ACID di Inti Bisnis**, **Outbox + Saga** hanya pada batas integrasi eksternal dan async pipeline. |
| **Isolasi Kegagalan (*Blast Radius*)** | Buruk jika *worker* BPJS/DICOM/AI memakan CPU/thread di proses yang sama dengan IGD. | Baik secara proses, tetapi rentan *cascading timeout* jika orkestrasi sinkron salah desain. | **Optimal:** Timeout/lonjakan API BPJS, DICOM, alat lab, atau inference AI **tidak pernah** mengganggu UI RME IGD, ICU, atau kasir. |
| **Skalabilitas Independen** | Terbatas pada replikasi seluruh monolith (boros RAM jika hanya modul AI/DICOM yang berat). | Sangat granular per service. | **Tepat Sasaran:** Node GPU/CPU AI, worker outbox BPJS/SATUSEHAT, dan gateway IoMT dapat di-scale terpisah dari Core RME. |
| **Daya Tahan 10 Tahun & Ekstraksi Multi-RS** | Baik *jika* disiplin DDD dijaga; rentan membusuk menjadi *Big Ball of Mud* tanpa enforcement modul. | Cepat penuh utang teknis arsitektur jika batas domain (*Bounded Context*) salah potong di tahun ke-1. | **Sangat Tinggi:** Batas konteks diuji di dalam modul yang mudah di-refactor pada 2 tahun pertama, lalu diekstrak menjadi *cell/service* independen ketika stabil. |

### 1.2 Arsitektur Rekomendasi: Hybrid Modular Core + Dedicated Specialized Services

Arsitektur yang direkomendasikan membagi sistem menjadi **dua zona tegas**:

1. **Core Modular Monolith (`simrs-core`) — Berbasis Domain-Driven Design (DDD) Ketat:**
   Berjalan sebagai satu unit deployment HA (multi-replica stateless di belakang L7 Load Balancer), berisi *Bounded Contexts* berikut yang **dilarang saling mengakses tabel database secara langsung** (komunikasi antar-modul wajib via *In-Process Domain Interface/Facade* atau *Domain Event* melalui tabel Outbox):
   - **Identity & Access / EMPI Context:** Master Patient Index, NIK/IHS mapping, kredensialing & otorisasi klinis (STR/SIP + RBAC/ABAC + Break-the-Glass).
   - **Patient Flow & Bed Context:** Registrasi omnichannel, Antrean, ADT (*Admission-Discharge-Transfer*), KRIS 12 kriteria & isolasi tekanan negatif.
   - **Clinical EMR & Pulmonology Context:** IGD/Triase, Rawat Jalan (Form Builder dinamis), Rawat Inap/ICU, IBS/OK, Modul Unggulan Paru & TB-MDR (Pagoda, BPaL/BPaLM, Spirometri, Bronkoskopi), Append-Only RME Ledger.
   - **Pharmacy & Clinical Order Context:** CPOE, e-Resep, CDSS lokal, Telaah, BCMA/e-MAR, Inventori Farmasi FEFO per batch/depo.
   - **Ancillary Context:** LIS workflow, RIS workflow, Gizi, Rehabilitasi, CSSD.
   - **Revenue Cycle, Casemix & BLUD Finance Context:** Master Tarif, Billing real-time, Kasir, Casemix INA-CBG/iDRG, RBA, Akuntansi SAP Akrual, Remunerasi/Jaspel, Aset BMD, HRIS.

2. **Dedicated Specialized Services (Terisolasi Sejak Hari ke-1):**
   - **`interop-hub` (Enterprise Healthcare Integration Service):** Menangani seluruh komunikasi eksternal yang latensinya tak terprediksi & berprotokol spesifik (SATUSEHAT FHIR R4/R5, BPJS VClaim/Antrol/Aplicares/i-Care/Frista/iDRG, SITB, SIHA, SIRS v6, SIPD-RI, Bank BJB, Dukcapil, BSrE BSSN). Membaca pesan dari NATS JetStream (disuplai via Outbox CDC), mengeksekusi circuit breaker, exponential backoff + jitter, dan dekripsi LZ-String/AES.
   - **`iomt-device-gateway` (Medical Device & Imaging Interfacing):** Menangani koneksi stateful jangka panjang (TCP/MLLP HL7 v2.x untuk GeneXpert/Lab, ASTM E1381/E1394 via serial-to-IP, IEEE 11073 SDC bedside ICU monitor/ventilator/infusion pump, serta sinkronisasi DICOM/DICOMweb dengan Orthanc PACS/VNA).
   - **`doc-signer-service` (PDF/A-3 & TTE Pipeline):** Worker terisolasi untuk kompilasi PDF/A-3 deterministik (Typst/Gotenberg), penempelan metadata XML/FHIR, pembubuhan TTE BSrE PAdES-LTV, dan pengarsipan ke Ceph/SeaweedFS S3 WORM.
   - **`ai-analytics-service` (Python FastAPI + Inference Workers):** Menjalankan model ML/AI on-premise (CAD Chest X-Ray TB, Voice-to-SOAP Bahasa Indonesia, deteksi dini sepsis/LTFU TB-MDR, *coding assistant* iDRG, forecasting stok) dan sinkronisasi pipeline OLAP ke ClickHouse.

```mermaid
flowchart TB
    subgraph Clients["Lapisan Klien (RS & Pasien)"]
        WebRME["RME Web SPA (React 19.3 + Serwist + SQLite OPFS)"]
        MobileBedside["Bedside App (Flutter 3.50: BCMA, TTV, Visite)"]
        LocalAgent["Local Device & Print Agent (Go Daemon / QZ Tray)"]
        PortalPasien["Portal Pasien & Kiosk (Next.js 16.5 LTS)"]
    end

    subgraph Edge["Edge & Gateway (VLAN Terisolasi)"]
        APIGW["API Gateway / WAF + OIDC / mTLS"]
    end

    subgraph CoreZone["Zona Inti: Modular Monolith (simrs-core, Go 1.27.5)"]
        direction LR
        ModEMPI["EMPI & IAM"]
        ModFlow["ADT & Bed KRIS"]
        ModEMR["RME & TB-MDR"]
        ModPharm["Farmasi FEFO & BCMA"]
        ModBLUD["Billing, iDRG & SAP Akrual"]
    end

    subgraph SpecializedZone["Zona Layanan Spesialis Terisolasi"]
        InteropHub["interop-hub (Go): SATUSEHAT, BPJS, SITB, Bank BJB, SIPD"]
        IoMTGW["iomt-device-gateway (Go): HL7v2, ASTM, IEEE 11073 SDC, DICOM"]
        DocSvc["doc-signer-service (Typst + Gotenberg + BSrE PAdES-LTV)"]
        AISvc["ai-analytics-service (Python 3.15 + FastAPI: CAD TB, AI, RAG)"]
    end

    subgraph DataBackbone["Data, Event & Storage Fabric"]
        PG["PostgreSQL 18 HA + TimescaleDB 2.32 + pgvector + Outbox"]
        Valkey["Valkey 9.2.2 (Cache, Antrean, Session)"]
        NATS["NATS JetStream 2.15.3 (Event Bus + DLQ)"]
        Search["Typesense 30.2 / OpenSearch 3.10"]
        S3WORM["Ceph RGW 20.2 / SeaweedFS (S3 WORM 25 Thn)"]
        PACS["Orthanc PACS 1.13.1 (DICOM / VNA)"]
        OLAP["ClickHouse 26.8 LTS (SIRS, BLUD BI, ABC Cost)"]
    end

    Clients --> APIGW
    WebRME <--> LocalAgent
    APIGW --> CoreZone
    APIGW --> PortalPasien
    CoreZone --> PG
    CoreZone --> Valkey
    CoreZone --> Search
    PG -- "Outbox CDC" --> NATS
    NATS --> InteropHub
    NATS --> DocSvc
    NATS --> AISvc
    IoMTGW --> NATS
    IoMTGW --> PACS
    IoMTGW --> PG
    DocSvc --> S3WORM
    PG -- "CDC Stream" --> OLAP
```

### 1.3 Strategi Evolusi 10 Tahun: Kapan & Bagaimana Mengekstrak Service (*Strangler & Cell-Based Evolution*)

Modular Monolith bukan penjara permanen, melainkan inkubator batas domain. Ekstraksi satu *Bounded Context* dari `simrs-core` menjadi service independen **HANYA boleh dilakukan** jika terpenuhi minimal **dua dari empat pemicu kuantitatif** berikut:

1. **Beban & Pola Skalabilitas Berbeda Ekstrem:** Contoh: modul Antrean Online/Portal/Registrasi menerima lonjakan 20× lipat pukul 06:00–08:30 WIB, atau modul Rekapitulasi Klaim/iDRG melakukan pemrosesan batch PDF/bundling klaim masif di akhir bulan.
2. **Skala Tim Organisasi (>3 Squad Paralel):** Ketika pengembang bertambah melampaui 20–25 engineer dan konflik *release cadence* antar-tim Klinis vs Back-Office BLUD memperlambat rilis harian.
3. **Kepatuhan & Isolasi Keamanan Regulasi Berbeda:** Contoh: Modul AI klinis masuk kategori SaMD (*Software as a Medical Device*) yang menuntut siklus validasi klinis & audit terpisah, atau layanan HRIS/Penggajian ASN dipisahkan akses jaringannya.
4. **Ekspansi Multi-RS Pemprov Jawa Barat (Cell-Based Architecture):** Jika di tahun ke-4–10 Pemprov Jawa Barat mereplikasi SIMRS ke beberapa RSUD/RSD lain, setiap RS beroperasi sebagai **Deployment Cell** otonom (memiliki cluster PG/RME lokal agar tetap hidup 100% saat ISP putus!), sementara lapisan konsolidasi lintas-RS (*Regional HIE Router, Master Referensi KFA/SNOMED/ICD, Portal Pasien Terpusat Jabar*) diekstrak menjadi *Control Plane & Regional Federation Services*.

**Prosedur Mekanis Ekstraksi Tanpa Downtime (5 Langkah Strangler Fig):**
1. *Verifikasi Batas Skema DB:* Pastikan modul kandidat (mis. `billing_blud`) sudah menggunakan skema PostgreSQL terpisah (`billing.*`) dan **nol SQL JOIN** ke tabel `clinical.*` (hanya referensi `encounter_id` / `patient_id` UUIDv7 dan membaca proyeksi data via domain interface/outbox).
2. *Interface Abstraction & Dual-Dispatch:* Bungkus interface Go modul tersebut dengan adapter gRPC/HTTP + feature flag OpenFeature (`extract.billing.use_remote`).
3. *Database Logical Replication Split:* Siapkan instance/cluster PostgreSQL baru untuk service baru, replikasi tabel skema `billing.*` menggunakan PostgreSQL Logical Replication hingga lag = 0 ms.
4. *Canary & Shadow Traffic:* Aktifkan *shadow read* (bandingkan hasil monolith vs service baru secara silent di background), lalu pindahkan traffic write secara bertahap per poli/unit melalui feature flag selama *maintenance window* singkat atau *read-only switchover* <2 detik.
5. *Decommission:* Hapus kode modul lama di monolith setelah 2 siklus rilis tanpa insiden, dan ubah komunikasi menjadi murni gRPC sinkron (untuk query butuh konsistensi segera) atau NATS JetStream asinkron (untuk domain event).

### 1.4 Pola Ketahanan Transaksi Mission-Critical

#### A. CQRS (*Command Query Responsibility Segregation*) Pragmatis
SIMRS menghadapi asimetri pembacaan-penulisan ekstrem: penulisan RME bersifat terstruktur per kunjungan, sedangkan pembacaan klinis (riwayat alergi, tren TTV, hasil TCM TB, daftar obat aktif, serta dashboard BLUD/SIRS) membutuhkan agregasi lintas puluhan tabel dalam <50 ms.
- **Sisi Command (Write):** Seluruh mutasi masuk ke PostgreSQL OLTP terpartisi dengan validasi domain ketat, kontrol konkurensi (optimistic/pessimistic), dan pencatatan Outbox dalam transaksi ACID yang sama.
- **Sisi Query (Read):**
  - *Clinical Operational Read Models:* Materialized views / tabel proyeksi denormalisasi di PostgreSQL (misal `patient_clinical_summary_mv` yang selalu menyimpan alergi aktif, kondisi kronis TB-MDR, obat aktif, dan TTV terakhir) + **Typesense `30.2`** untuk pencarian cepat EMPI/ICD/KFA.
  - *Analytical Read Models:* Stream CDC dari PostgreSQL ke **ClickHouse `26.8 LTS`** untuk laporan SIRS v6 RL 1–6, laporan keuangan SAP Akrual, Unit Cost ABC, klaim pending iDRG, dan indikator BOR/ALOS/TOI.

#### B. Transactional Outbox Pattern (Zero Data Loss Guarantee)
Dilarang keras melakukan `INSERT INTO db` lalu memanggil API BPJS/SATUSEHAT atau publish ke NATS di dalam *request handler* yang sama secara terpisah (*dual-write anti-pattern*). Jika commit DB sukses namun publish NATS gagal (atau proses crash), data akan hilang permanen.

**Implementasi Wajib:**
```sql
CREATE TABLE interop_outbox.outbox_events (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    aggregate_type  TEXT NOT NULL,          -- 'encounter', 'medication_dispense', 'billing_invoice'
    aggregate_id    UUID NOT NULL,
    event_type      TEXT NOT NULL,          -- 'clinical.encounter.finalized.v1'
    facility_id     UUID NOT NULL,
    payload         JSONB NOT NULL,
    trace_context   JSONB NOT NULL,         -- W3C traceparent + correlation_id
    idempotency_key TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL DEFAULT 'PENDING', -- PENDING | PUBLISHED | DEAD_LETTER
    retry_count     INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ
) PARTITION BY RANGE (created_at);
```
**Mekanisme Relay:** Gunakan **Logical Replication (`pgoutput` WAL stream)** sebagai jalur primer (latensi <10 ms tanpa beban polling `SELECT`) dengan fallback **Polling Relay** menggunakan `SELECT ... FOR UPDATE SKIP LOCKED LIMIT 100` setiap 1 detik untuk ketahanan penuh.

#### C. Saga / Process Manager (Contoh Nyata: Alur Farmasi + Stok FEFO + Billing + Bridging)
Untuk alur lintas komponen terisolasi yang melibatkan pihak eksternal, gunakan pola **Orchestrated Saga** (Process Manager stateful di `simrs-core` + kompensasi terstruktur).

```mermaid
sequenceDiagram
    autonumber
    actor Dokter
    participant Core as simrs-core (Farmasi & Billing)
    participant PG as PostgreSQL (ACID + Outbox)
    participant NATS as NATS JetStream
    participant Hub as interop-hub
    participant Ext as BPJS / SATUSEHAT

    Dokter->>Core: Submit e-Resep (Idempotency-Key: uuid-123)
    Core->>PG: Validasi Alergi/Dosis + Insert Prescription (DRAFT)
    Note over Core,PG: Tahap 2: Telaah Apoteker & Alokasi Batch FEFO
    Core->>PG: BEGIN TX: Advisory Lock Batch -> Potong Stok FEFO -> Insert Stock Ledger -> Insert Billing Charge (PENDING) -> Insert Outbox Event -> COMMIT
    PG-->>NATS: CDC Relay: pharmacy.dispense.committed.v1
    NATS->>Hub: Consume Event (MedicationDispense + Apotek Online)
    Hub->>Ext: POST SATUSEHAT MedicationDispense & BPJS Apotek Online
    alt Sukses Eksternal
        Ext-->>Hub: 200 OK (FHIR Resource ID)
        Hub->>NATS: Publish interop.sync.succeeded
        NATS->>Core: Update Status Sync = SYNCED
    else Kegagalan Bisnis (misal Nomor Kartu BPJS/SEP Invalid)
        Ext-->>Hub: 422 Business Error
        Hub->>NATS: Publish interop.sync.business_failed (Alert Casemix/Farmasi)
        Note over Core: TIDAK auto-void stok fisik jika obat sudah diserahkan;<br/>Masuk Worklist Rekonsiliasi Manual / Alih Penjamin Umum!
    else Kegagalan Jaringan / Server Down (5xx/Timeout)
        Hub->>Hub: Exponential Backoff + Jitter -> Circuit Breaker -> DLQ
    end
```
**Prinsip Kritis Saga Medis:** Apabila obat fisik telah diserahkan ke pasien di loket, *kompensasi tidak boleh menghapus tagihan atau mengembalikan stok secara otomatis* ketika bridging BPJS ditolak; kompensasi klinis-finansial berupa pemindahan penjamin (*re-routing* ke worklist Casemix/Penagihan) atau prosedur **Retur Obat Terverifikasi** yang menciptakan jurnal balik di `stock_ledger` dan `billing_ledger`.

#### D. Idempotency di Setiap Endpoint Mutasi
Jaringan Wi-Fi rumah sakit, double-click di IGD, dan replay *offline queue* berisiko menyebabkan duplikasi order lab, duplikasi pemberian obat, atau tagihan ganda.
- **Aturan Wajib:** Setiap endpoint `POST`, `PUT`, `PATCH`, `DELETE` wajib menerima header `Idempotency-Key` (berupa UUIDv7 yang dibangkitkan klien sebelum request pertama).
- **Skema Validasi Server:**
  1. Hitung `request_hash = SHA256(method + path + canonical_json_body + actor_id + expected_patient_id)`.
  2. Cek ke tabel/cache terindeks `(idempotency_key, endpoint)`:
     - Jika belum ada: buat kunci berstatus `IN_PROGRESS` (atau sisipkan dalam transaksi DB utama pada akhir pemrosesan).
     - Jika sudah ada dan `request_hash` **berbeda**: tolak dengan `422 Unprocessable Entity` (*Idempotency key reused with different payload* — mencegah bug klien!).
     - Jika sudah ada, `request_hash` **sama**, dan status `IN_PROGRESS`: balas `409 Conflict` + header `Retry-After: 1` (cegah eksekusi paralel).
     - Jika sudah ada dan status `COMPLETED`: kembalikan HTTP status code & body respons identik yang tersimpan (TTL simpanan 7 hari untuk transaksi klinis/keuangan, atau permanen untuk mutasi berisiko tinggi seperti void kasir/retur).

---

## 2. Evaluasi & Rekomendasi Backend Tech Stack (Terverifikasi Desember 2026)

Seluruh bahasa pemrograman dan framework di bawah ini telah diverifikasi versi stabil terbarunya per **Desember 2026**:
- **Go:** `1.27.5` (dirilis 8 Des 2026; lini 1.27 rilis Agu 2026 — generic methods, goroutine leak profiling, JSON v2).
- **TypeScript / Node.js:** Node.js `26.15.0` Active LTS (*Lithium*, EOL Apr 2029), TypeScript `6.0` / `7.x` (*Project Corsa* Go-native compiler), NestJS `12.6.3+` (full ESM, Standard Schema validation), Fastify `5.12.9+`.
- **.NET (C#):** `.NET 10` LTS (EOL 14 Nov 2028) & `.NET 11` STS (rilis 10 Nov 2026, EOL 14 Nov 2028). *Catatan: .NET 8 dan 9 telah mencapai EOL pada 10 Nov 2026.*
- **Java / Kotlin:** Java `25 LTS` (basis produksi), Kotlin `2.5.0` (Des 2026), Spring Boot `4.2.0` (Nov 2026, berbasis Spring Framework 7.1 & Jakarta EE 11).
- **Rust:** `1.100.1` (27 Nov 2026).
- **Python:** `3.15.2 / 3.15.3` + FastAPI `0.167.x`.
- **PHP:** `8.6.0` (Nov 2026) + Laravel `13` (Q1 2026) + Laravel Octane `2.27.0` (Des 2026).

### 2.1 Matriks Evaluasi Objektif Berbobot (Skala 1–10)

| Kriteria Evaluasi | Bobot | Go `1.27.5` | TS (`NestJS 12 / Fastify 5` Node 26 LTS) | `.NET 10 LTS` (C#) | Java `25 LTS` / Kotlin `2.5` (`Spring Boot 4.2`) | Rust `1.100.1` | Python `3.15` (`FastAPI 0.167`) | PHP `8.6` (`Laravel 13 + Octane 2.27`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **1. Performa & Latency (p99 & Footprint)** | 15% | **9.5** | 7.5 | 9.0 | 8.5 | **10.0** | 5.5 | 6.5 |
| **2. Type Safety & Maintainability 10 Tahun** | 15% | 8.5 | 8.5 | **9.5** | **9.5** | **10.0** | 6.5 | 6.5 |
| **3. Concurrency & IoMT/HL7/TCP Handling** | 15% | **10.0** | 7.0 | 9.0 | 9.0 (Virtual Threads) | **10.0** | 6.0 | 4.5 |
| **4. Ekosistem PDF/TTE/DICOM/FHIR/ERP** | 15% | 7.5 | 8.0 (Medplum, node-hl7) | 9.0 (FHIR .NET, fo-dicom) | **9.5** (HAPI FHIR, dcm4che, PDFBox) | 6.0 | 8.0 (AI/WeasyPrint) | 6.5 |
| **5. Ketersediaan Talent Indonesia / Jabar** | 15% | 8.5 | **9.5** | 6.5 | 8.0 | 3.5 | 8.0 | **9.5** |
| **6. Stabilitas Ekosistem 10 Thn (Compat)** | 10% | **9.5** (Go 1 Compat) | 7.0 (churn npm/ESM) | 8.5 | **9.5** | 9.0 | 8.0 | 7.5 |
| **7. Lisensi Open Source & Biaya Infra On-Prem** | 15% | **9.5** (RAM mini) | 8.5 | 8.0 (perlu kontrol lisensi tooling/MS) | 8.0 (RAM JVM lebih besar) | **10.0** | 8.0 | 8.5 |
| **SKOR TOTAL BERBOBOT** | **100%** | **8.98** | **8.08** | **8.53** | **8.83** | **8.28** | **7.18** | **7.10** |

**Analisis Mendalam Kandidat:**
- **Go (`1.27.5`) — Peringkat #1 (Skor 8.98):** Unggul telak untuk arsitektur *Hybrid On-Premise*. Satu binary statis Go (~20–40 MB) hanya memakan 30–80 MB RAM saat idle namun sanggup menangani ribuan koneksi konkuren alat medis TCP/MLLP (GeneXpert, LIS, ventilator ICU) dan ratusan webhook eksternal secara deterministik tanpa jeda GC berat. Janji kompatibilitas jangka panjang Go menjamin kode 2026 masih terkompilasi mulus di 2036+. Kelemahan utamanya (pustaka manipulasi PDF/PAdES kompleks atau validator profil FHIR penuh lebih tipis dibanding Java) sangat mudah ditutup dengan memanggil *sidecar* khusus (`doc-signer-service` Typst/Gotenberg atau HAPI FHIR CLI validator).
- **Java `25 LTS` / Kotlin `2.5` + Spring Boot `4.2.0` — Peringkat #2 (Skor 8.83):** Raja mutlak ekosistem *Enterprise Healthcare Interoperability* (HAPI FHIR adalah standar referensi Apache 2.0 untuk FHIR R4/R5; `dcm4chee` berbasis Java; Apache PDFBox adalah standar emas manipulasi PDF/A-3 + PAdES-LTV; Virtual Threads Java 25 menghilangkan hambatan I/O klasik). Sangat kuat untuk modul akuntansi BLUD/ERP dan *core monolith*. Kekurangan: konsumsi memori JVM lebih boros untuk klaster on-prem dengan sumber daya terbatasi, *cold-start* lebih lambat (kecuali GraalVM Native Image yang menambah kompleksitas build), dan *supply* talenta senior Java/Spring Boot di daerah Bandung/Cirebon lebih ketat secara biaya dibanding Go/JS.
- **.NET `10 LTS` (C#) — Peringkat #3 (Skor 8.53):** Secara teknis luar biasa (Microsoft FHIR .NET API, `fo-dicom`, performa Kestrel setara Go, tipe data ketat, LINQ untuk logika akuntansi/billing). Namun di Indonesia dan lingkungan Pemprov Jabar, talenta .NET jauh lebih langka dibanding Go/Java/TypeScript dan historis ketergantungan ekosistem Microsoft sering menimbulkan kekhawatiran vendor/platform lock-in di lingkungan pemerintahan open-source.
- **TypeScript (`NestJS 12` / `Fastify 5` pada `Node.js 26 LTS`) — Peringkat #4 (Skor 8.08):** Keunggulan besar pada *talent pool* Jawa Barat (Bandung/Cirebon) dan *shared Zod/TypeScript types* dengan Frontend React serta ekosistem **Medplum** (FHIR R4 + HL7 agent). Namun dalam horizon >10 tahun, ekosistem Node/npm memiliki *churn* dependensi tinggi (transisi CJS->ESM, supply-chain audit npm yang berat) serta event-loop *single-threaded* kurang ideal untuk *high-concurrency* TCP parsing alat medis/DICOM atau komputasi berat akuntansi/PDF tanpa memindahkan ke *worker thread* atau service Go.
- **Rust (`1.100.1`) — Spesialis Terbatas (Skor 8.28):** Terbaik untuk keamanan memori mutlak dan kecepatan ekstrem, namun kurva belajar curam dan kelangkaan talenta RSUD di Indonesia membuat Rust tidak realistis dipakai sebagai bahasa bisnis utama untuk ~60+ modul SIMRS yang sering berubah mengikuti aturan BPJS/Permenkes. Tetap ideal sebagai komponen internal (seperti engine Typst, Vite/Rolldown, SeaweedFS/RustFS).
- **Python (`3.15` + `FastAPI 0.167`) — Spesialis AI & Data (Skor 7.18):** Wajib digunakan untuk *AI/ML/CAD Service* dan *data pipeline*, namun tidak direkomendasikan untuk core transaksi OLTP/akuntansi karena performa concurrency GIL/async lebih lambat dan *dynamic typing* (meski terbantu Pydantic v2) rawan regresi skala besar tanpa disiplin ekstra.
- **PHP (`8.6` + `Laravel 13 + Octane 2.27`) — Tidak Direkomendasikan untuk Core 10 Tahun (Skor 7.10):** Meskipun Laravel Octane (Swoole/FrankenPHP) meningkatkan throughput HTTP dan talenta PHP melimpah di Indonesia, PHP lemah untuk *long-lived stateful TCP/serial IoMT streaming*, *real-time WebSocket bedside monitoring*, *multi-threaded DICOM/HL7 processing*, dan keamanan tipe data statis kompilasi untuk sistem keuangan BLUD & RME bernilai hukum tinggi selama 10+ tahun.

### 2.2 Rekomendasi Final Tech Stack Backend (Untuk Keputusan User)

- **REKOMENDASI UTAMA (Primary Core Stack):**
  - **Core Modular Monolith (`simrs-core`) + `interop-hub` + `iomt-device-gateway` + `local-device-agent`:** **Go `1.27.5`** (Router `chi` / `echo` atau ConnectRPC/gRPC, SQL via **`sqlc`** + **`pgx/v5`** agar 100% *type-safe* tanpa *magic ORM* lambat, migrasi **`Atlas`/`Goose`**).
  - **Secondary AI & Analytics Service (`ai-analytics-service`):** **Python `3.15.2/3.15.3`** + **FastAPI `0.167.x`** (berkomunikasi via gRPC / NATS JetStream; menjalankan CAD X-Ray TB, Voice-to-SOAP, forecasting).
  - **Document & Validator Sidecar:** **Typst `0.15.1`** + **Gotenberg `9.x`** (render PDF/A-3) dan opsional **Java `25 LTS` (HAPI FHIR Validator / PDFBox Signer wrapper)** khusus bila verifikasi profil FHIR Kemenkes / PAdES-LTV memerlukan validasi referensi HL7 penuh.
- **OPSI ALTERNATIF TERKUAT #1 (Enterprise JVM — Untuk Tim berlatar Perbankan/Enterprise Java):**
  - **Java `25 LTS` + Spring Boot `4.2.0`** (atau Kotlin `2.5.0`) untuk Core Monolith + HAPI FHIR + PDFBox PAdES-LTV + `dcm4chee` integrasi, tetap dipadukan **Go `1.27.5`** untuk Local Device Agent ringan di PC loket & **Python `3.15`** untuk AI.
- **OPSI ALTERNATIF TERKUAT #2 (Unified TypeScript Velocity — Untuk Tim Product Web-First):**
  - **TypeScript `6.0`/`7.x` + Fastify `5.12.9+` / NestJS `12.6.3+` (`Node.js 26 LTS`)** untuk Core Business API & BFF (berbagi skema validasi `Zod v4.6` secara langsung dengan Frontend React), **wajib** dipasangkan dengan **Go `1.27.5`** untuk `iomt-device-gateway` & `local-device-agent` + **Python `3.15`** untuk AI.

---

## 3. Arsitektur Frontend, UX Klinis & Offline-First Resilience

### 3.1 Evaluasi Framework Frontend & Pustaka Pendukung (Versi Stabil 2026)

| Aspek Evaluasi | **React `19.3` + Vite `8.4` (`TanStack Router 1.170`) & Next.js `16.5` (Rekomendasi)** | Vue `3.5` + Nuxt `4` | SvelteKit `3` |
| :--- | :--- | :--- | :--- |
| **Performa & Build 2026** | Vite `8.4` memakai bundler Rust terpadu **Rolldown**; React `19.3` mendukung View Transitions stabil & compiler optimization. | Nuxt `4` stabil (Nuxt 3 EOL Jul 2026); Vue 3.6 Vapor Mode masih tahap RC. | Sangat cepat & bundle terkecil, SvelteKit `3` rilis Okt 2026. |
| **Ekosistem Enterprise Data Grid & Virtualization** | **Tak Tertandingi:** TanStack Table `v9` (hemat memori 90%), TanStack Virtual `v3.14+` (100k+ baris 60fps), `Formily v2.3`. | Baik (TanStack adapter tersedia), pilihan pustaka komponen klinis/DICOM cornerstones lebih sedikit. | Terbatas; beberapa library DICOM viewer (Cornerstone3D/OHIF) & rich text medis native berbasis React. |
| **Zero-Footprint DICOM & Rich Clinical UI** | OHIF Viewer / Cornerstone3D integrasi mulus ke React; banyak editor SOAP/Odontogram/Partograf berbasis Canvas/SVG React. | Perlu wrapper WebComponent/custom adapter. | Perlu wrapper custom yang menambah beban maintenance 10 tahun. |
| **Talenta Indonesia / Jawa Barat** | Sangat melimpah (standar industri SaaS/Healthtech Indonesia). | Cukup banyak, namun senior arsitektur besar lebih sedikit dari React. | Langka untuk tim skala RSUD (>5 developer). |

**Keputusan Frontend Arsitektural (Dual-App Monorepo):**
1. **Clinical & Back-Office Workspace (`apps/simrs-desk`):** **SPA Pure** berbasis **React `19.3` + TypeScript `6.0`/`7.x` (`strict: true`) + Vite `8.4.x` + TanStack Router `1.170.x`**. *Mengapa SPA bukan SSR Next.js untuk RME internal?* Karena RME berjalan di ruang tertutup (login wajib), harus mampu beroperasi **Offline-First via Service Worker + SQLite Wasm (OPFS)** tanpa ketergantungan render server saat koneksi lokal RS terganggu, serta butuh perpindahan antar-modul pasien **<100 ms** di klien.
2. **Patient Portal, Kiosk Antrean & Public Landing (`apps/patient-portal`):** **Next.js `16.5` LTS** (SSR/Hybrid untuk akses cepat dari WhatsApp/HP pasien, SEO jadwal dokter, booking antrean mandiri, telemedisin).

**Stack UI Inti Terverifikasi 2026:**
- **Server-State & Cache:** **TanStack Query `v5.108.x`** (Query Options API, stale-while-revalidate terkontrol, cache invalidation berbasis event SSE/WebSocket).
- **Data Grid & Virtualization:** **TanStack Table `v9`** + **TanStack Virtual `v3` (`@tanstack/react-virtual 3.14.x`)** untuk daftar pasien rawat inap, riwayat CPPT puluhan tahun, daftar stok farmasi ribuan item, dan tabel koding iDRG tanpa *UI freeze*.
- **Form & Schema Validation:** **React Hook Form `v7.93.x`** + **Zod `v4.6.x`** (memanfaatkan **`z.compile()`** ahead-of-time parsing untuk performa validasi form IGD/ICU ratusan field tanpa lag ketikan!).
- **Styling & Design System:** **Tailwind CSS `v4.3.5`** (Oxide Rust engine, CSS-first `@theme`, container queries) + komponen aksesibel berbasis Radix/Aria primitives internal (`packages/ui-clinical`).

#### Dynamic JSON Schema Form Engine (Ekspansi Spesialisasi Medis 10 Tahun)
RSD Sidawangi memiliki spesialisasi khusus (Paru/TB-MDR, Spirometri, Bronkoskopi, Bedah, Bedah Anak, Orthopedi, Kardiologi, Anak, Obgyn, Gigi/Odontogram, Mata, THT, Saraf, Psikiatri) dan akan terus menambah klinik baru hingga 2036+.
- **Arsitektur Engine:** Jangan menulis ratusan file `.tsx` hardcode untuk setiap asesmen poli! Bangun **Dynamic Clinical Form Engine** berbasis **JSON Schema Draft 2020-12 + UI-Schema** (diinspirasi pola **Formily `v2.3.x`** atau *renderer* internal di atas `React Hook Form v7.93 + Zod v4.6`).
- **Fitur Wajib Form Engine Medis:**
  1. *Immutable Template Versioning:* Setiap formulir memiliki `(template_code, template_version)` (misal `assesment_tb_ro_v3`). Dokumen pasien menyimpan referensi ke versi skema saat diisi sehingga **pembukaan dokumen tahun 2026 di tahun 2036 tetap merender persis layout dan label aslinya** meskipun form tahun 2030 sudah berubah!
  2. *Reactive Clinical Expressions:* Perhitungan otomatis skor (NEWS2, PEWS, Morse Fall Scale, GCS, BMI, GFR/Cockcroft-Gault untuk dosis OAT TB-RO, QTc Bazett/Fridericia) secara real-time di klien tanpa roundtrip server.
  3. *Terminology & Custom Medical Widgets:* Widget khusus terpasang ke JSON Schema seperti `snomed-autocomplete`, `odontogram-canvas`, `pain-body-map`, `lung-auscultation-diagram`, dan `spirometry-curve-embed`.

### 3.2 UX Klinis Mission-Critical & Pencegahan Kesalahan Medis

1. **Anggaran Latensi UI `<100 ms` (*Sub-100ms Interaction Budget*):**
   - Setiap ketikan pencarian obat LASA/ICD-10, klik tab CPPT, atau simpan draft tanda vital wajib merespons `<100 ms` (*perceived instant*). Dicapai dengan: prefetching paket ringkasan pasien saat dokter mengklik daftar antrean, index lokal di SQLite OPFS/Typesense <15 ms, dan *optimistic UI* (hanya untuk penyimpanan draft/UI state, bukan untuk pengesahan stok atau TTE final).
2. **Navigasi *Keyboard-First* untuk Dokter & Perawat:**
   - **Command Palette (`Ctrl+K` / `Cmd+K`):** Lompat cepat ke Order Lab, e-Resep, CPPT, Hasil TCM GeneXpert, atau Grafik TTV tanpa menyentuh mouse.
   - **Barcode Wedge Auto-Intercept:** Fokus otomatis pada input scan gelang/obat di layar BCMA perawat; scanner USB/Serial mengirim prefix/suffix karakter kontrol (`STX`/`ETX`) sehingga sistem tahu itu hasil pindaian gelang pasien, bukan ketikan bebas perawat.
   - **Shortcut Terstandar:** `Alt+N` (CPPT Baru), `Alt+R` (e-Resep), `Ctrl+Enter` (Simpan Draft), disertai proteksi *no-accidental-submit* (finalisasi TTE wajib konfirmasi modal + passphrase/FIDO2).
3. **Patient Context Banner Lock & Anti-Salah-Pasien Multi-Tab:**
   - **Sticky Patient Banner Terkunci:** Selalu menempel di 72px paling atas layar dengan kontras tinggi: **Nama Lengkap, No. RM, Tanggal Lahir/Umur, Jenis Kelamin, Ruang/Bed, Foto/Inisial, Badge Alergi (Merah Permanen), dan Badge Isolasi Airborne / TB-RO (Kuning-Hitam)**.
   - **Tab-Scoped Session Token & Server Header Assertion:** Masalah klasik SIMRS web adalah dokter membuka Pasien A di Tab 1, membuka Pasien B di Tab 2 (cookie/localStorage tertimpa ke Pasien B), lalu kembali ke Tab 1 dan mengklik "Kirim Resep" — resep Pasien A nyasar ke Pasien B!
   - **Solusi Teknis Mutlak:** Konteks pasien aktif (`active_patient_id`, `active_encounter_id`, `context_nonce`) **HARUS** disimpan di URL route + `sessionStorage` per tab (bukan `localStorage` global!). Setiap mutasi API menyertakan header `X-Context-Patient-Id` dan `X-Context-Encounter-Id`; backend memvalidasi kesesuaiannya terhadap payload URL/body. Jika tidak cocok, server **menolak transaksi (`409 Context Mismatch`)** dan UI memunculkan modal blokir. `BroadcastChannel` memberi peringatan visual bila user membuka lebih dari 2 pasien bersamaan.
4. **Desain High-Contrast Shift Malam & Kepatuhan WCAG 2.2 AA:**
   - **Clinical Night-Shift Theme (Dark-Dim Calibrated):** Latar `#0F172A` / `#111827` (bukan `#000000` murni agar tidak menyebabkan *halation* pada teks putih di mata lelah jam 02:00 WIB di IGD/ICU), teks utama `#F1F5F9` (rasio kontras >12:1, jauh di atas syarat WCAG 4.5:1). Warna semantik medis diproteksi ketat: Merah hanya untuk *Critical Value / Alergi / Code Blue*, Amber untuk *LASA / Isolasi TB-RO / Peringatan Sedang*, Hijau hanya untuk status terverifikasi.
   - **WCAG 2.2 AA Mandatory Rules:**
     - *Target Size Minimum (SC 2.5.8):* Minimum 24×24 CSS px; di layar sentuh tablet/bedside perawat BCMA wajib **≥44×44 CSS px** dengan jarak antar tombol ≥8 px agar tidak salah pencet dosis obat saat memakai sarung tangan medis.
     - *Focus Appearance (SC 2.4.13):* Ring fokus 2px kontras tinggi (`outline-offset: 2px`) tidak pernah tertimpa sticky header.
     - *Accessible Authentication (SC 3.3.7):* Login cepat klinis & konfirmasi *Break-the-Glass* mendukung tap kartu Smartcard/NFC + PIN atau FIDO2 Passkey, tanpa teka-teki kognitif/CAPTCHA saat gawat darurat.
5. **Arsitektur Anti-Alert-Fatigue untuk CDSS:**
   Riset human-factors NIST/ONC menunjukkan 49%–96% peringatan EHR diabaikan bila terlalu banyak pop-up sepele. SIMRS RSD Sidawangi menerapkan **3-Tier CDSS Intervention:**
   - **Tier 1 — Hard-Stop / Blocking Modal (Target <5% dari seluruh alert):** Hanya untuk kontraindikasi fatal yang mengancam nyawa (anafilaksis terdokumentasi pada kelas obat sama, dosis >2× batas lethal pediatrik/renal, interaksi fatal seperti *Bedaquiline + obat pemanjang QTc berat >500ms* pada TB-MDR). Wajib pilih alasan klinis terstruktur (*override reason*) dan terekam di audit log.
   - **Tier 2 — Non-Blocking Inline Warning:** Banner berwarna di sebelah field dosis/order (misal interaksi moderat, penyesuaian dosis GFR, pengingat LASA) yang terlihat jelas tanpa memblokir ketikan.
   - **Tier 3 — Passive / Contextual Badge:** Informasi referensi (harga estimasi iDRG, alternatif obat formularium RS) yang tidak mengganggu alur kerja.
   - **Smart Alert Suppression:** Jangan menembakkan alert yang sama berulang kali dalam satu episode rawat oleh dokter yang sama kecuali parameter klinis baru (misal hasil lab kreatinin/QTc EKG terbaru) memburuk.

### 3.3 Arsitektur Offline-First / Local-First Resilience (IGD, Farmasi & Rawat Inap)

Ketika jaringan fiber optik atau switch distribusi gedung mengalami gangguan sementara, layanan klinis IGD, ICU, dan Rawat Inap tidak boleh terhenti total (*zero-work-stoppage*).

- **Lapisan Cache Aplikasi & Aset:** **Serwist `v9.x`** (penerus Workbox `7.4.1` berbasis TypeScript-first) men-cache *App Shell*, JS/CSS bundles, daftar terminologi ICD-10/KFA/Alergi (read-only reference), serta konfigurasi JSON Schema form secara lokal.
- **Lapisan Penyimpanan Data Pasien Lokal:** **SQLite Wasm `3.55.0-build1` di atas Origin Private File System (OPFS)** menggunakan VFS `opfs-sahpool` / `opfs-wl` (mendukung transaksi relasional multi-tab dengan performa hampir setara native SQLite), atau **Dexie.js `4.4.x`** (IndexedDB) sebagai fallback jika browser workstation lama belum mendukung OPFS SyncAccessHandle. Untuk sinkronisasi selektif berbasis hak akses unit dari PostgreSQL ke lokal, dapat memanfaatkan **PowerSync `v2.x`** / **ElectricSQL `v1.5.x`** (konsep *Sync Streams / Shapes* per bangsal/unit aktif) atau *Sync Worker* internal di atas `NATS/SSE + Outbox`.
- **Batasan Keamanan & Hukum Offline-First (Selaras UU PDP):**
  1. **Scope Data Terbatas:** Hanya pasien yang sedang dirawat di unit/bangsal tempat workstation tersebut login (*Ward/IGD Active Cohort*, misal max 40–100 pasien aktif, BUKAN seluruh database 25 tahun!) yang disinkronkan ke OPFS lokal.
  2. **Enkripsi Lokal Berbasis Sesi (`WebCrypto AES-256-GCM`):** Setiap baris data klinis yang ditulis ke OPFS/IndexedDB dienkripsi terlebih dahulu di memori menggunakan *Data Encryption Key (DEK)* sesi perangkat yang diturunkan dari kunci server saat login; saat user logout atau workstation idle terkunci, kunci sesi di memori dihapus (*zeroized*) sehingga data di disk OPFS tidak dapat dibaca pihak lain. PC publik/Kiosk/Anjungan Mandiri **DILARANG** mengaktifkan cache offline data pasien!
  3. **Klasifikasi Operasi Saat Mode Offline/Degraded:**
     - **Diizinkan Offline (Antrean Lokal + Banner Kuning "MODE OFFLINE — MENUNGGU SINKRONISASI"):** Baca ringkasan medis & alergi pasien aktif yang sudah di-prefetch, catat TTV/EWS, input catatan observasi IGD/keperawatan draft, cetak gelang darurat lokal dari cache data demografi.
     - **Dilarang Finalisasi Offline (Butuh Konfirmasi Server/Locking):** Pemotongan stok FEFO final batch farmasi, penerbitan SEP BPJS, pembayaran/void kasir, dan pembubuhan TTE BSrE final. Sistem menampilkan label jelas "Tertunda Sinkronisasi / Gunakan SOP Downtime Kertas Terkendali untuk Resep Cito" dan memproses sinkronisasi berurutan berdasarkan `client_seq` + `Idempotency-Key` + deteksi konflik versi saat koneksi pulih.
  - *Catatan tentang CRDT (**Yjs `13.6.33`**):* CRDT sangat baik untuk kolaborasi penulisan *draft* bersama (seperti *handover whiteboard* IGD atau catatan tim pra-finalisasi), tetapi **dilarang** dipakai untuk menimpa otomatis rekam medis legal atau transaksi stok/keuangan; setiap konflik sinkronisasi pasca-offline pada RME wajib diselesaikan melalui model **Addendum/Resolusi Manual Dokter** agar jejak hukum Permenkes 24/2022 terjaga.

### 3.4 Mobile Bedside App (BCMA/TTV & Visite) & Portal Pasien

| Dimensi | **Flutter `3.50.x` (Rekomendasi Bedside App)** | React Native `0.89.x` (New Arch) | **PWA + Next.js `16.5` (Rekomendasi Portal Pasien)** |
| :--- | :--- | :--- | :--- |
| **Use Case Terbaik** | **Aplikasi Native Perawat (BCMA, TTV Bedside, Foto Luka/TB) & Visite Dokter (Android/iOS)** | Alternatif kuat untuk Bedside App jika seluruh tim engineering murni JS/TS | **Portal Pasien, Antrean Online, Telemedisin, Notifikasi Minum Obat TB (VOT)** |
| **Hardware Klinis (Kamera Barcode 1D/2D, NFC, BLE)** | **Sangat Unggul:** Render mesin Impeller 60–120fps konsisten, plugin `mobile_scanner`/MLKit cepat di kondisi pencahayaan redup bangsal malam, NFC & BLE stabil. | Baik dengan New Architecture (Fabric/TurboModules), namun terkadang butuh bridging modul native C++/Kotlin manual saat update OS. | Terbatas: WebNFC hanya Android Chrome, iOS Safari tidak mendukung WebNFC/WebBluetooth/Background Sync penuh. |
| **Offline Storage & Kuota** | **Tanpa Batas Kuota Browser:** SQLite native terenkripsi (`SQLCipher`) menyimpan daftar jadwal obat UDD/ODD seluruh bangsal dengan aman. | Sama baik dengan SQLite native (`op-sqlite` / `WatermelonDB`). | Terikat kuota & eviksi agresif iOS Safari (7-day eviction jika PWA jarang dibuka). |
| **Distribusi & Friction** | Dikelola via MDM internal RS untuk tablet/handheld perawat & APK internal/Store dokter. | Sama (MDM internal RS / Store). | **Zero Friction bagi Pasien:** Pasien di Cirebon cukup klik tautan WhatsApp / QR struk tanpa harus mengunduh aplikasi 80 MB. |

---

## 4. Arsitektur Data, Penyimpanan, Messaging & Analitik (Versi Terverifikasi 2026)

### 4.1 OLTP Relational Core: PostgreSQL (`18` / `19`) + TimescaleDB + pgvector

**Verifikasi Kompatibilitas Ekosistem PostgreSQL per Desember 2026:**
- **PostgreSQL `19` (dirilis 19 Nov 2026):** Membawa fitur krusial seperti `REPACK (CONCURRENTLY)` (kompaksi tabel online tanpa table-lock panjang), `pg_plan_advice`, dan konsistensi *read-your-writes* pada standby.
- **PostgreSQL `18` (dirilis akhir 2025):** Membawa subsistem **Asynchronous I/O (AIO)** native (membaca storage NVMe hingga 3× lebih cepat), **fungsi `uuidv7()` bawaan**, skip scan pada index multikolom, dan virtual generated columns.
- **Pertimbangan Kritis Ekstensi (`search_web` Des 2026):** Operator Kubernetes **CloudNativePG `v1.31.0`** (10 Des 2026) telah mendukung penuh PG 18 & PG 19, dan **`pgvector v1.0.0+`** berjalan mulus di keduanya. Namun **`TimescaleDB v2.32.2`** (rilis Des 2026) baru mendukung resmi **PostgreSQL 16, 17, dan 18** untuk produksi (dukungan GA PG 19 direncanakan pada TimescaleDB v2.33).
- **Keputusan Arsitektur DB:** Mulai implementasi produksi dengan **PostgreSQL `18` (Cluster HA via CloudNativePG `1.31.0`)** agar Core OLTP, TimescaleDB `2.32.2`, dan pgvector `1.0.0+` berjalan stabil dan seragam—atau gunakan topologi terpisah **Cluster A: PostgreSQL `19` (OLTP RME & Keuangan)** + **Cluster B: PostgreSQL `18` + TimescaleDB `2.32.2` (Stream IoMT/TTV)** hingga TimescaleDB v2.33 GA mendukung PG 19.

#### Desain Multi-Schema, Partitioning 25 Tahun, RLS & Indeks Khusus
1. **Isolasi Skema Modular dalam 1 Cluster Logis:**
   - `empi` (pasien, identitas terenkripsi, master lokasi/ruang)
   - `clinical` (encounter, triase, soap, cppt, tb_mdr, icu_flowsheet, clinical_document_versions)
   - `pharmacy` (katalog KFA, stok batch FEFO, stock_ledger, resep, bcma_logs)
   - `billing` (tarif, tagihan, kasir, klaim_idrg)
   - `accounting` (coa_sap, jurnal_akrual, rba_anggaran, aset_bmd, remunerasi)
   - `interop_outbox` (outbox_events, dlq, sync_checkpoints)
   - `audit` (immutable tamper-evident audit logs & break_the_glass_events)
   *Aturan Keras:* Foreign key lintas skema ke `empi.patients` diperbolehkan untuk integritas referensial inti, namun **lintas modul bisnis** (misal `billing` ke `clinical.cppt`) hanya merujuk UUID tanpa cross-schema JOIN langsung di layer aplikasi.
2. **Table Partitioning untuk Retensi RME 25 Tahun (Permenkes 24/2022):**
   Tabel bervolume tinggi (`clinical.observations`, `clinical.cppt_entries`, `clinical.clinical_document_versions`, `pharmacy.stock_ledger`, `billing.charge_items`, `audit.access_logs`, `interop_outbox.outbox_events`) wajib menggunakan **Declarative Partitioning (`PARTITION BY RANGE (recorded_at)` per Kuartal atau Tahun)**.
   - **Manfaat:** Partisi 1–3 tahun terakhir tetap hangat di *shared_buffers* / NVMe cepat; partisi tahun ke-6 s.d. ke-25 dapat dipindahkan melalui `ALTER TABLE ... SET TABLESPACE cold_archive_ts` atau diarsipkan ke Parquet/Iceberg + S3 WORM tanpa mengorbankan performa B-tree query IGD yang selalu mengincar partisi aktif!
3. **Row-Level Security (RLS) untuk UU PDP & Multi-Unit/Multi-RS:**
   Mengaktifkan `ALTER TABLE clinical.clinical_document_versions ENABLE ROW LEVEL SECURITY;` memastikan perlindungan berlapis (*defense-in-depth* hingga level DB):
   - Hanya permintaan dengan session variable Postgres (`SET LOCAL app.facility_id = '...'`, `app.actor_id = '...'`, `app.active_unit_ids = '...'`, `app.btg_grant_id = '...'`) yang di-inject oleh connection pool middleware yang boleh melihat/menulis baris data sensitif (termasuk proteksi ekstra baris bertanda `is_restricted_hiv_tb_psych = true`).
4. **JSONB + GIN, TimescaleDB Hypertables, dan pgvector:**
   - `JSONB` + `GIN (jsonb_path_ops)`: Menyimpan payload isian dinamis *JSON Schema Form Engine* spesialisasi medis serta ekstensi profil FHIR lokal secara fleksibel tanpa ratusan kolom `NULL`, sekaligus tetap dapat di-index dan di-query cepat.
   - **TimescaleDB `v2.32.2`:** Tabel `iot.vital_streams` (monitor bedside ICU, ventilator, infusion pump berfrekuensi tiap 5–60 detik) dijadikan Hypertable dengan **Chunk Compression** (hemat ruang SSD >85% setelah data berumur 7 hari) dan **Continuous Aggregates** (otomatis menghitung rata-rata per 5 menit / per jam untuk grafik flowsheet ICU tanpa membebani CPU!).
   - **`pgvector v1.0.0+`:** Indeks `HNSW` dengan kuantisasi **`halfvec`** (menghemat ~50% RAM indeks!) untuk pencarian semantik terminologi SNOMED-CT/ICD-10/ICD-11 Bahasa Indonesia maupun pencarian riwayat catatan klinis/RAG on-prem bagi dokter spesialis paru.

### 4.2 Caching & Distributed Locking: Valkey `9.2.2`

- **Mengapa Valkey `9.2.2` (9 Des 2026) bukan Redis?** Sejak Redis mengubah lisensi sumbernya (RSALv2/SSPLv1 pada 2024), proyek Linux Foundation **Valkey** menjadi standar de facto open-source berlisensi **BSD-3-Clause** yang 100% kompatibel protokolnya dengan Redis dan didukung seluruh vendor cloud/Kubernetes besar.
- **Penggunaan Tepat di SIMRS:**
  1. Display antrean real-time poli/IGD/farmasi & cache counter nomor antrean harian (`INCR` atomik).
  2. Cache sementara ketersediaan tempat tidur KRIS & isolasi tekanan negatif (diinvalidasi lewat event ADT).
  3. Session store token OIDC pendek, *rate limiting* per IP/user di API Gateway, dan status aktif *Break-the-Glass* TTL.
- **Batasan Penting (Anti-Data-Corruption):** Valkey **TIDAK BOLEH** dijadikan sumber kebenaran (*source of truth*) atau satu-satunya kunci penentu untuk pemotongan stok batch obat FEFO, alokasi slot operasi OK, atau penomoran faktur/SEP. *In-memory cache* rentan split-brain saat failover; seluruh penguncian finansial dan stok **wajib** memakai transaksi/lock di PostgreSQL!

### 4.3 Event Backbone & Queue: NATS JetStream vs Kafka / Redpanda vs RabbitMQ

| Kriteria | **NATS JetStream `2.15.3` (Rekomendasi Utama)** | **Redpanda `26.3.1`** | **Apache Kafka `4.4.0` (KRaft)** | **RabbitMQ `4.4.1`** |
| :--- | :--- | :--- | :--- | :--- |
| **Kebutuhan Resource On-Prem** | **Sangat Ringan** (~50–200 MB RAM/node, single Go binary) | Sedang–Tinggi (butuh CPU/RAM khusus C++ thread-per-core) | Tinggi (JVM, tuning heap & page cache ketat) | Sedang (Erlang BEAM) |
| **Pola Komunikasi** | Request-Reply, Pub/Sub, Persistent Stream, WorkQueue, KV & Object Store | High-throughput Append-only Log Streaming | High-throughput Append-only Log Streaming | Complex AMQP Routing & Task Queue |
| **Streaming IoMT & Edge/Multi-RS** | **Unggul:** Leaf Nodes & Superclusters bawaan sangat cocok untuk gateway alat medis atau hub multi-RS Jabar. | Baik (Kafka API compatible), tanpa leaf node ringan. | Baik dengan MirrorMaker 2 (lebih kompleks). | Kurang optimal untuk replay log bervolume tinggi. |
| **Dead Letter Queue (DLQ) & Retry** | Built-in `MaxDeliver` + advisory subject ke DLQ stream + backoff consumer. | Harus bangun mekanisme retry topic & DLQ di level aplikasi. | Harus bangun mekanisme retry topic & DLQ di level aplikasi. | Built-in DLX (Dead Letter Exchange), sangat matang untuk task queue. |

**Rekomendasi:** Gunakan **NATS JetStream `v2.15.3`** sebagai *Single Unified Event Backbone* di RSD Sidawangi karena mampu melayani sekaligus **streaming telemetri IoMT** (latensi sub-ms), **relay Outbox ke `interop-hub`** (dengan jaminan *at-least-once delivery*, consumer acknowledgment eksplisit, dan `MaxDeliver` -> DLQ stream yang mudah di-replay dari Dashboard IT/Casemix), serta komunikasi antar-service ringan. Apabila kelak berkembang menjadi *Regional Data Exchange* seluruh RS Pemprov Jawa Barat dengan jutaan event/menit, lapisan *Regional Hub* dapat menambahkan **Redpanda `26.3.1`** atau **Kafka `4.4.0`** tanpa mengubah pola Outbox.

### 4.4 Search Engine: OpenSearch vs Meilisearch vs Typesense

| Kriteria | **Typesense `30.2` (Rekomendasi RME Lookup)** | **Meilisearch `1.60.0`** | **OpenSearch `3.10.1` (Rekomendasi jika Enterprise Full-Text + Audit)** |
| :--- | :--- | :--- | :--- |
| **Fokus Utama** | Pencarian *instant typo-tolerant* (<15 ms) untuk EMPI Pasien, Obat KFA, ICD-10/11, SNOMED-CT, LOINC | Pencarian *instant typo-tolerant* modern berbasis Rust | Pencarian teks panjang kompleks (isi catatan CPPT/Resume puluhan juta dokumen), agregasi analitik & SIEM/Log |
| **Jejak Memori & Operasi** | C++ single binary, sangat ringan, HA via Raft 3-node langsung tanpa JVM | Rust single binary (HA multi-node lebih cocok di versi enterprise/sharding manual) | Butuh klaster JVM minimal 3 node dengan RAM cukup besar (8–16 GB/node) |
| **Keamanan & Akses PII** | Scoping API key / filter per field | Tenant token | Fine-grained Document/Field-level security terintegrasi OIDC |

**Rekomendasi Praktis:**
- Gunakan **Typesense `v30.2`** (3-node HA ringan) untuk pencarian *type-ahead* super-cepat (<15 ms) di **EMPI Pasien** (nama, alamat, tahun lahir—*tanpa mengindeks NIK plaintext di search engine!*), **Kamus Obat KFA**, **ICD-10/ICD-9-CM/ICD-11**, dan **SNOMED-CT/LOINC**.
- Jika di Fase 2–3 dibutuhkan pencarian teks penuh di dalam jutaan isi naratif dokumen CPPT/Resume atau integrasi log keamanan, **OpenSearch `v3.10.1`** dapat ditambahkan sebagai *clinical narrative search store* (atau dikonsolidasikan di OpenSearch sejak awal apabila kapasitas RAM server memadai).

### 4.5 Object & Imaging Storage: S3 WORM & PACS/VNA DICOM

> [!WARNING]
> **Temuan Kritis Riset Desember 2026 — Jangan Gunakan MinIO Community Edition!**
> Hasil verifikasi menunjukkan bahwa repositori open-source **MinIO Community Edition telah diarsipkan**, penghentian rilis binary/Docker publik telah terjadi, dan seluruh fitur manajemen modern serta kapabilitas enterprise dialihkan ke produk komersial **MinIO AIStor** (`RELEASE.2026-09-19T17-05-25Z`). Mengandalkan kode MinIO yang diarsipkan tanpa patch CVE untuk menyimpan rekam medis 25 tahun adalah **risiko keamanan dan rantai pasok yang tidak dapat diterima**.

**Solusi S3-Compatible WORM Open-Source Terverifikasi 2026:**
1. **Ceph RGW (RADOS Gateway) `v20.2.x (Tentacle)`** (`v20.2.3+`, lisensi **LGPL v2.1**, orkestrasi via **Rook** di Kubernetes on-prem): Pilihan utama paling matang dan *battle-tested* untuk RSUD karena **S3 Object Lock (`COMPLIANCE` Mode & `GOVERNANCE` Mode)**-nya telah lolos asesmen formal regulasi arsip finansial/kesehatan ketat (SEC 17a-4 / HIPAA) dan terpadu satu fabrik dengan block storage Kubernetes! *(Catatan keamanan: akses cluster admin Ceph `radosgw-admin` wajib dipisah total dari kredensial tenant S3 aplikasi).*
2. **SeaweedFS** (lisensi permisif **Apache 2.0**, dukungan S3 Object Lock + Kubernetes COSI) sebagai opsi lebih ringan apabila tim infrastruktur menginginkan kompleksitas operasional lebih rendah dibanding Ceph penuh, dengan **Garage** (AGPLv3) sebagai opsi node edge/DR ringan jika diperlukan.
- **Penerapan WORM 25 Tahun:** Bucket `rme-signed-archives` dan `audit-worm-vault` dibuat dengan `--object-lock-enabled-for-bucket` dalam **Compliance Mode** berdurasi retensi minimum **25 tahun** (sesuai Permenkes 24/2022) untuk menyimpan seluruh PDF/A-3 bertanda tangan TTE BSrE, hasil scan informed consent fisik, dan *anchor hash* log audit harian—**kebal terhadap enkripsi atau penghapusan ransomware bahkan jika kredensial S3 aplikasi dicuri**.

**PACS / VNA DICOM (Citra Paru, CT-Thorax, Bronkoskopi, Spirometri):**
- **Rekomendasi Utama RSUD Sidawangi:** **Orthanc `v1.13.1`** (C++, ringan, mendukung penuh DICOM C-STORE/C-FIND/C-MOVE/MWL & **DICOMweb** STOW-RS/QIDO-RS/WADO-RS, serta arsitektur plugin Python/PostgreSQL). Ideal untuk mengelola X-Ray DR/CR, CT-Scan Thorax, USG, maupun enkapsulasi video/foto **Bronkoskopi** dan PDF/XML **Spirometri** dengan menyimpan blok file DICOM di atas Ceph/SeaweedFS S3 backend dan terhubung langsung ke zero-footprint web viewer (**OHIF / Stone Web Viewer**) di dalam RME.
- **Opsi Alternatif Skala Regional Multi-RS:** **dcm4chee-arc-light `v5.35.0`** (berbasis Java/WildFly + LDAP/Keycloak) apabila RSUD Sidawangi bertindak sebagai hub VNA/teleradiologi terpusat bagi jejaring RSUD di Wilayah III Cirebon / Pemprov Jabar.

### 4.6 OLAP / Data Warehouse Terpisah

Untuk menjamin kueri agregasi berat (SIRS v6 RL 1–6, laporan keuangan SAP Akrual, Unit Cost Activity-Based Costing, analisis kohort TB-MDR 10 tahun, dan dashboard Dewan Pengawas) memiliki **nol-dampak (*zero performance impact*)** terhadap transaksi IGD/ICU di PostgreSQL OLTP:
- **Engine Utama:** **ClickHouse `v26.8 LTS`** (mendukung mesin `ReplacingMergeTree` untuk menampung CDC stream real-time dari PostgreSQL melalui NATS/ClickHouse Kafka/HTTP sink dan menghitung agregasi ratusan juta baris dalam milidetik).
- **Lapisan Riset & Arsip Dingin Terbuka:** **DuckDB `v2.0.1 LTS` (*Cinnamon Teal*)** membaca file **Apache Parquet / Apache Iceberg** yang disimpan terpartisi di Ceph S3 (sudah melewati proses **de-identifikasi/pseudonimisasi** otomatis sesuai UU PDP sebelum masuk ke zona riset/AI!).

---

## 5. Detail Rekayasa Terkecil (*The Devil in the Details*)

### 5.1 Strategi Identifier, Kriptografi PII & Integritas Identitas

| Jenis Identifier | Tipe & Format Data | Strategi Penyimpanan & Pengindeksan | Alasan Rekayasa & Keamanan |
| :--- | :--- | :--- | :--- |
| **Primary Key Internal** | `UUIDv7` (RFC 9562 — `uuidv7()` native PG 18+) | `UUID PRIMARY KEY DEFAULT uuidv7()` | Monotonik terurut waktu (*time-ordered*); mencegah fragmentasi halaman B-tree & *random disk write amplification* hingga puluhan juta baris seperti UUIDv4, sekaligus aman dari *enumeration attack* seperti `BIGSERIAL`. |
| **Nomor Rekam Medis (`NoRM`)** | `CHAR(8)` / `VARCHAR(12)` terformat (mis. `01-23-45-67` + **1 digit Checksum Damm/Luhn**) | Kolom terpisah `no_rm` dengan `UNIQUE INDEX`, plus riwayat `merged_from_no_rm` untuk EMPI merge | Check-digit mendeteksi instan 100% kesalahan ketik 1 digit atau transposisi 2 digit bersebelahan di loket/IGD sebelum query database! |
| **IHS Number SATUSEHAT & No. Kartu BPJS** | String terindeks (`VARCHAR(32)`) | Kolom terindeks dengan partial `UNIQUE INDEX WHERE ihs_number IS NOT NULL` | Mendukung pendaftaran pasien darurat IGD/Mr. X yang belum memiliki IHS/NIK saat menit ke-0, lalu di-link saat verifikasi KYC/Dukcapil. |
| **NIK & No. KK (Data Pribadi Sensitif)** | Dual-column (`nik_ciphertext BYTEA` + `nik_blind_idx BYTEA`) | **Enkripsi:** AES-256-GCM (*Envelope Encryption* via OpenBao KMS v2.7.3 — *Vault-API compatible*, lisensi MPL 2.0).<br>**Lookup Index:** `nik_blind_idx = HMAC-SHA256(pepper_kms, normalize(nik))` dengan `INDEX` B-tree | Mengizinkan pencarian pasien O(1) lewat NIK di loket/bridging **tanpa pernah mendekripsi seluruh tabel** dan tanpa menyimpan NIK plaintext di indeks B-tree, WAL backup, atau log query! Memenuhi UU PDP & mencegah serangan *dictionary/rainbow table* pada 16-digit NIK. |

### 5.2 Manajemen Waktu Medis Forensik (*Forensic Time Synchronization*)

Kronologi klinis (waktu datang IGD, waktu pemberian trombolitik/antibiotik/High-Alert, waktu *Time-Out* OK, waktu TTE BSrE, urutan *audit trail*) adalah alat bukti hukum. Kesalahan jam komputer PC poli sebesar 5 menit dapat merusak pembuktian medis-hukum.
- **Penyimpanan Wajib UTC:** Seluruh kolom waktu di PostgreSQL, NATS, dan ClickHouse bertipe **`TIMESTAMPTZ` (UTC)**. Konversi ke `Asia/Jakarta` (`WIB / UTC+7`) **hanya** dilakukan pada lapisan presentasi UI dan template PDF (dengan mencetak zona waktu eksplisit: `12 Des 2026 14:30:05 WIB`).
- **Sinkronisasi Infrastruktur (NTP Stratum Lokal):** Bangun **2 Server NTP Lokal Stratum-2 redundan** di data center on-prem RSUD Sidawangi (tersinkronisasi ke pool NTP BMKG/Indonesia + GPS/GNSS receiver lokal sebagai fallback saat ISP putus!). Seluruh node Kubernetes, PostgreSQL, PACS, alat lab/IoMT, dan workstation Windows/Linux via GPO/chrony wajib mengarah ke NTP lokal tersebut (toleransi drift **<10 ms**; atau PTP bila klaster ICU membutuhkan presisi sub-milidetik).
- **Deteksi Clock-Skew Klien (Anti-Tamper Timestamp):** Untuk mode offline-first, klien mencatat `client_recorded_at`, tetapi server tetap menyimpan `server_received_at` yang otoritatif dan menghitung `skew_ms`. Jika perangkat offline mengalami penyimpangan waktu ekstrem (>5 menit saat online kembali), sistem menandai catatan untuk verifikasi dan tidak memakai jam lokal klien sebagai waktu legal penerbitan TTE.

### 5.3 Concurrency Control (Mencegah Lost Update, Minus Stok & Double Billing)

| Skenario Kritis RS | Pola Kunci (*Locking*) | Mekanisme Teknis Detail |
| :--- | :--- | :--- |
| **Kolaborasi CPPT / Asesmen / Resume Medis** | **Optimistic Locking** (`version BIGINT` + HTTP `ETag` / `If-Match`) | Perawat & dokter bisa membuka ringkasan pasien bersamaan. Saat `PATCH`, query menjalankan `UPDATE ... WHERE id = $1 AND version = $2`. Jika `rows_affected == 0`, server membalas `412 Precondition Failed` disertai versi terbaru agar UI menampilkan **Side-by-Side Diff Merge** (tanpa menimpa ketikan siapa pun!). |
| **Pemotongan Stok Obat Batch FEFO Farmasi** | **Pessimistic Row Lock + Deadlock-Free Ordering** | Dalam satu transaksi ACID singkat: urutkan `batch_id ASC` terlebih dahulu (mencegah *circular deadlock* ketika 2 kasir farmasi memotong 2 item obat yang sama dalam urutan terbalik!), lalu jalankan `SELECT qty_available FROM pharmacy.stock_batches WHERE id = ANY($1) ORDER BY id ASC FOR UPDATE`. Verifikasi stok `>= qty_requested`, update stok, dan tulis baris mutasi permanen ke `pharmacy.stock_ledger`. |
| **Penomoran SEP / Kwitansi / Nomor Antrean / Slot OK** | **PostgreSQL Advisory Lock / Sequence Atomik** | Slot jadwal kamar operasi OK dan penomoran faktur berurutan tanpa celah (*gapless fiscal sequence* untuk audit BPK/BLUD) menggunakan `pg_advisory_xact_lock(hashtext('invoice_seq_' || fiscal_year))` atau tabel *dedicated sequence counter* di dalam transaksi pendek; antrean harian berkecepatan tinggi memakai Valkey `INCR` dengan fallback DB sequence. |

### 5.4 Immutable Clinical Ledger (Kepatuhan Permenkes 24/2022)

Permenkes 24/2022 melarang penghapusan dan penimpaan isi rekam medis. Desain skema database **wajib memaksa** aturan ini secara teknis (bukan sekadar aturan kode UI):

```sql
CREATE TABLE clinical.clinical_document_versions (
    version_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    document_group_id     UUID NOT NULL,          -- ID logis dokumen (1 CPPT/Asesmen)
    version_number        INT NOT NULL,           -- 1, 2, 3...
    supersedes_version_id UUID REFERENCES clinical.clinical_document_versions(version_id),
    patient_id            UUID NOT NULL,
    encounter_id          UUID NOT NULL,
    doc_type              TEXT NOT NULL,          -- 'CPPT', 'RESUME_MEDIS', 'INFORMED_CONSENT'
    schema_ref            TEXT NOT NULL,          -- e.g. 'cppt_paru_v2'
    content_jsonb         JSONB NOT NULL,
    status                TEXT NOT NULL CHECK (status IN ('DRAFT','SIGNED_FINAL','AMENDED','ENTERED_IN_ERROR')),
    amendment_reason      TEXT,                   -- Wajib NOT NULL jika version_number > 1
    author_id             UUID NOT NULL,
    signed_by_id          UUID,
    signed_at             TIMESTAMPTZ,
    tte_bsre_ref          TEXT,                   -- ID transaksi / hash signature PAdES
    archive_s3_uri        TEXT,                   -- URI PDF/A-3 di Ceph/SeaweedFS WORM
    content_sha256        BYTEA NOT NULL,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (document_group_id, version_number)
) PARTITION BY RANGE (created_at);
```
- **Enforcement Trigger di PostgreSQL:** Pasang `BEFORE UPDATE OR DELETE` trigger pada tabel di atas: apabila `OLD.status IN ('SIGNED_FINAL', 'AMENDED', 'ENTERED_IN_ERROR')`, trigger **wajib melempar exception `ERRCODE '42501'` (dilarang mutasi catatan final)** — bahkan user super-aplikasi tidak bisa melakukan `UPDATE` atau `DELETE` tanpa menggugurkan integritas audit DB. Perubahan pasca-TTE *hanya* bisa dilakukan dengan meng-insert baris baru `version_number + 1` yang menunjuk `supersedes_version_id`, mengisi `amendment_reason`, dan membubuhkan TTE ulang!
- **Hash-Chained Audit Log:** Tabel `audit.access_logs` menghitung rantai hash kriptografis per partisi (`chain_hash = SHA256(prev_chain_hash || actor_id || patient_id || action || resource_id || ts_utc)`). Setiap jam, worker mengekspor *Merkle/Chain Root Hash* periode tersebut ke bucket **S3 WORM Object Lock** sebagai bukti forensik anti-rekayasa (*tamper-evident*) untuk BSSN & inspektorat.

### 5.5 Printing, PDF/A-3 & Integrasi Periferal Klinik

Rumah sakit berjalan di atas perangkat keras fisik di puluhan titik (loket pendaftaran, poliklinik, IGD, depo farmasi, laboratorium plebotomi, radiologi, kasir). Mengandalkan dialog cetak browser standar (*Ctrl+P*) akan menghambat layanan dan berisiko salah printer.

```mermaid
flowchart LR
    Browser["Browser RME / Kasir (React 19.3)"]
    subgraph LocalWorkstation["PC Loket / Poli / Depo / Lab"]
        Agent["Local Print & Device Agent (Go Daemon / QZ Tray)\nwss://127.0.0.1:9443 (Signed Token + mTLS)"]
        WebAPI["WebUSB / WebSerial (Fallback Chromium)"]
        Zebra["Printer Barcode ZPL/TSPL\n(Gelang, Etiket Obat, Tabung Lab)"]
        Thermal["Printer Struk ESC/POS\n(Antrean Kiosk, Kasir)"]
        Scanner["Barcode/QR 2D & RFID Reader"]
        Biometric["e-KTP SAM Reader, SigPad, Frista"]
    end
    subgraph ServerDoc["Server Document & Signer Pipeline"]
        Typst["Typst 0.15.1 / Gotenberg 9.x\n-> PDF/A-3 (+ Embedded JSON/XML)"]
        BSrE["BSrE BSSN API\n-> PAdES-LTV Signed PDF"]
        WORM["Ceph/SeaweedFS S3 WORM"]
    end

    Browser -- "Raw ZPL / ESC/POS Payload\n(Ditandatangani Backend)" --> Agent
    Browser -. "Alternatif Zero-Install" .-> WebAPI
    Agent --> Zebra
    Agent --> Thermal
    Scanner -- "Input Terisolasi Prefix/Event" --> Agent --> Browser
    Biometric --> Agent --> Browser
    Typst --> BSrE --> WORM
```

1. **Arsitektur Dual-Mode Periferal & Silent Printing:**
   - **Standar Workstation RS (Rekomendasi Utama): `simrs-device-agent` (Daemon Go ringan, atau QZ Tray dengan sertifikat penandatangan backend).** Berjalan sebagai OS service (Windows/Linux) di setiap PC loket/poli/farmasi/lab, membuka WebSocket/HTTPS lokal (`wss://127.0.0.1:9443`) yang **hanya** menerima perintah cetak/perangkat dengan *payload signature* HMAC/RSA dari server SIMRS (mencegah website eksternal jahat membajak printer atau e-KTP reader!).
   - **Zero-Install Fallback:** Pada tablet atau PC baru tanpa instalasi agent, browser Chromium (Chrome/Edge) memakai **WebUSB / WebSerial API** untuk mengalirkan byte ESC/POS atau ZPL langsung setelah *pairing* pertama kali.
2. **Protokol Cetak Spesifik Layanan RSUD Sidawangi:**
   - **ESC/POS:** Kiosk Anjungan Mandiri & Kasir (struk antrean dengan QR checkin, bukti bayar, cash drawer kick).
   - **ZPL II / TSPL (Thermal Transfer 300 DPI):**
     - *Gelang Pasien IGD/Ranap:* Nama, NoRM, Tanggal Lahir, Jenis Kelamin, Barcode Code-128 & QR Code + penanda khusus alergi/risiko jatuh/isolasi.
     - *Etiket Obat Farmasi (putih dalam / biru luar):* Nama pasien, NoRM, tanggal, nama obat, dosis/aturan pakai, *peringatan LASA/High-Alert*, tanggal kedaluwarsa, QR verifikasi **BCMA**!
     - *Label Tabung Spesimen Lab & Pot Sputum TB-RO:* Nomor order LIS, NoRM, nama, jenis spesimen (mis. *Sputum TCM GeneXpert*), timestamp pengumpulan, barcode LIS bidirectional.
3. **Pipeline PDF/A-3 & TTE Tersertifikasi BSrE (PAdES-LTV):**
   - **Rendering Kecepatan Tinggi:** **Typst `v0.15.1`** sebagai generator primer untuk Resume Medis, Surat Keterangan Medis ber-QR, Laporan Lab/Spirometri, dan etiket presisi (kompilasi PDF/A dalam <50 ms dengan jejak memori mini, 10–30× lebih cepat dari headless Chromium!), disertai **Gotenberg `v9.x`** (arsitektur pipeline `stages` modular dengan `litho`) atau **WeasyPrint `v70.0`** untuk dokumen HTML kompleks.
   - **Standar Arsip PDF/A-3:** Menyematkan lampiran terstruktur (*embedded XML/FHIR JSON*) di dalam berkas PDF visual agar tetap terbaca mesin maupun manusia lintas dekade.
   - **Pembubuhan TTE BSrE BSSN (`PAdES-LTV`):** Dokumen PDF/A-3 dikirim melalui `doc-signer-service` ke API BSrE (dengan passphrase/OTP dokter atau segel elektronik institusi untuk dokumen otomatis), menyertakan **LTV (*Long-Term Validation*: rantai sertifikat Root BSSN + respons OCSP/CRL saat penandatanganan)** agar centang hijau validitas tetap terbaca oleh Adobe/verifikator 25 tahun mendatang meski sertifikat penandatangan sudah habis masa berlakunya! Bila server BSrE eksternal mengalami gangguan/timeout, dokumen berstatus `SIGNED_PENDING_TTE_STAMP` masuk antrean *outbox retry* otomatis sementara operasional IGD tetap berjalan.
4. **Integrasi Periferal Klinik Lainnya:**
   - *Barcode/QR 2D Scanner:* Mendukung mode *USB-Serial / HID Prefix* lewat `simrs-device-agent` agar fokus pindaian tidak melompat ke kolom teks bebas ketika perawat tergesa-gesa.
   - *Signature Pad:* Menangkap tanda tangan biometrik pasien/wali pada layar *General/Informed Consent* + gambar stroke + timestamp + disegel TTE institusi/petugas.
   - *Smartcard e-KTP Reader (SAM) & Frista BPJS:* Diorkestrasi oleh `simrs-device-agent` untuk membaca chip e-KTP/mengirim capture biometrik sidik jari & wajah **Frista** ke `interop-hub` tanpa memerlukan ekstensi browser usang (NPAPI/ActiveX).

### 5.6 API Governance, Zero-Downtime Migration, Multi-Facility, Testing, Observability & GitOps

1. **API Governance & Contract-First:**
   - **Eksternal / BFF / Frontend:** **OpenAPI `3.1`** (sepenuhnya selaras **JSON Schema Draft 2020-12**, menghilangkan workaround `nullable: true` menjadi `type: ["string", "null"]`, serta mendukung top-level `webhooks` untuk notifikasi status hasil lab/klaim). Versi URL (`/api/v1/...`), standar error **RFC 9457 (`application/problem+json`)** yang **dilarang keras** membocorkan *stack trace* atau nama tabel/env internal!
   - **Internal Service-to-Service (`simrs-core` <-> `interop-hub` / `ai-analytics-service` / `doc-signer-service`):** **gRPC + Protocol Buffers** dikelola menggunakan **`buf` CLI (`v1.75+`)** dengan `buf breaking` check otomatis di CI untuk menjamin nol *breaking change* antar-service selama 10 tahun!
2. **Expand-and-Contract Zero-Downtime DB Migration:**
   Sistem 24/7/365 di IGD/ICU **dilarang melakukan downtime pemeliharaan untuk migrasi skema** maupun operasi DDL yang mengunci tabel penuh (`ACCESS EXCLUSIVE LOCK` lama).
   - **Protokol 4 Fase Wajib (Atlas / Goose + SQL Linter di CI):**
     1. *Expand:* Tambah kolom baru `NULL` atau tabel baru, index dibuat **`CREATE INDEX CONCURRENTLY`**, foreign key ditambah dengan **`NOT VALID`** lalu divalidasi terpisah (`VALIDATE CONSTRAINT`), wajib menyetel `SET lock_timeout = '2s'`.
     2. *Dual-Write & Backfill:* Aplikasi versi lama & baru menulis kolom baru secara kompatibel; job background melakukan *backfill* dalam batch kecil (mis. 5.000 baris/transaksi dengan jeda 50ms) agar I/O NVMe tidak tercekik.
     3. *Switch:* Aplikasi membaca dari skema/kolom baru.
     4. *Contract:* Hapus kolom/tabel usang hanya setelah seluruh pod versi lama mati dan rilis stabil minimal 1 sprint.
3. **Feature Flags (OpenFeature):**
   Gunakan standar CNCF **OpenFeature** (Apache 2.0) yang dipasangkan dengan provider **Flipt `v1.62.1`** (Go Git-native, Apache 2.0) atau **Flagsmith `v2.298.0`** (BSD-3-Clause). *(Catatan lisensi 2026: hindari ketergantungan pada Unleash Edge OSS karena EOL per 31 Des 2026 dan transisi Unleash server v8.x ke AGPLv3).* Dengan OpenFeature, aktivasi modul baru (misal *Pre-Grouper iDRG* atau formulir baru Poliklinik Paru) dapat di-rollout bertahap per unit/poli dan di-rollback dalam 1 detik tanpa redeploy.
4. **Multi-Facility / Multi-Tenant Readiness (Skalabilitas Pemprov Jabar):**
   - Setiap tabel domain inti wajib menyertakan kolom `facility_id UUID NOT NULL` dan isolasi RLS PostgreSQL, ditambah tabel konfigurasi `core.facility_configs` (menyimpan Kode Faskes Kemenkes, Kode PPK BPJS, Kredensial BSrE per RS, Pagu/Tarif BLUD per RS, serta flag spesialisasi).
   - Arsitektur ini mendukung **Mode Deployment Ganda**: (a) *Autonomous Local Cell* per RSUD (seperti RSD Sidawangi) untuk kedaulatan jaringan lokal IGD 24/7, dan (b) *Shared Multi-Tenant Control Plane / Regional HIE* Pemprov Jabar apabila kelak mengelola puluhan RSUD/Klinik daerah secara terpusat.
5. **Arsitektur Testing Pyramid:**
   - **Unit Tests:** Go native `testing` (`-race`) & **Vitest `v5.1.x`** untuk rule engine tarif/remunerasi, perhitungan dosis/EWS/QTc, dan Zod schemas.
   - **Contract & Conformance Tests:** **Buf breaking check**, validasi skema OpenAPI, FHIR R4 Profile conformance test (terhadap struktur SATUSEHAT Kemenkes), serta parser test korpus pesan HL7 v2 / ASTM alat lab & DICOM sample.
   - **Integration Tests:** **Testcontainers** (menjalankan instance riil PostgreSQL 18 + TimescaleDB, Valkey 9.2, dan NATS JetStream 2.15 dalam CI untuk menguji transaksi FEFO locking, trigger append-only RME, dan Outbox delivery).
   - **E2E Klinis & Financial Tests:** **Playwright `v1.66.0`** menguji skenario kritis (IGD Triase -> CPOE -> Farmasi FEFO -> BCMA -> Billing -> Void berotorisasi -> Simulasi Offline-to-Online sync).
   - **Load, Soak & Chaos Tests:** **k6 `v2.4.0`** mensimulasikan puncak pendaftaran pagi (06:30–09:00 WIB), ribuan pesan TTV IoMT paralel, serta uji *chaos* (mematikan pod worker, memutuskan simulasi endpoint BPJS/BSrE untuk memverifikasi Circuit Breaker & Outbox zero-loss).
6. **Observability Full-Stack (Bebas Kebocoran PII/UU PDP):**
   - **Instrumentation:** **OpenTelemetry** (`Core v1.49.0` / **OTel Collector `v0.167.0`**) menyuntikkan W3C `traceparent` dan `X-Correlation-Id` dari Browser/Mobile -> API Gateway -> `simrs-core` -> Outbox DB -> NATS -> `interop-hub` hingga respons BPJS/SATUSEHAT.
   - **Metrics:** **VictoriaMetrics `v1.158.0`** (atau Prometheus `v3.16.0` LTS `3.13`) melacak Golden Signals + metrik bisnis kesehatan (*waktu tunggu API BPJS*, *kedalaman DLQ Outbox*, *lag replikasi WAL*, *latensi antrean cetak ZPL*, *rasio override CDSS*).
   - **Logs & Traces:** **Grafana Loki `v3.7.11`** + **Grafana Tempo `v3.1.0`** + **Grafana `v13.4.0`**. **Aturan Keamanan Wajib:** Middleware OTel & Logger melakukan *automated PII scrubbing*—**DILARANG KERAS** mencatat NIK, nama pasien, diagnosis HIV/TB-MDR, passphrase BSrE, atau token BPJS ke dalam log teks/trace! Gunakan hanya UUIDv7 terpseudonimisasi dan `correlation_id`.
7. **CI/CD GitOps & Supply-Chain Security:**
   - **GitOps:** **Argo CD `v3.6.6`** (atau **Flux CD `v2.10.2`**) menarik konfigurasi rilis terdeklarasi dari Git internal ke klaster Kubernetes On-Premise RSD Sidawangi dan klaster DR Sovereign Cloud secara konsisten.
   - **Supply-Chain & Air-Gapped Readiness:** Setiap rilis wajib melewati SAST/lint, SCA/dependency vulnerability audit, pemindaian image container (**Trivy** — nol CVE Critical/High), pembuatan **SBOM (CycloneDX/SPDX)**, penandatanganan container image (**Cosign**), serta di-mirror ke **Private Container Registry lokal on-prem (Harbor)** sehingga klaster rumah sakit tetap dapat melakukan *rollback* atau *pod reschedule* walaupun koneksi internet luar negeri terputus total!

---

## 6. Arsitektur Ekspansi Gelombang 2: Plug-and-Play Future Modules, Hybrid Rules Engine & Payment/ECR-EDC

Bagian ini memperluas fondasi arsitektur Bab 1–5 agar mampu menopang tiga kebutuhan strategis Gelombang 2 sepanjang siklus hidup 2026–2036+: (1) kemampuan memasang modul klinis/bisnis masa depan secara *plug-and-play*, (2) mesin aturan terpadu yang deterministik untuk **Smart e-Claim, KMKB & Executable Clinical Pathway**, serta (3) orkestrasi pembayaran **SNAP BI** dan jembatan perangkat kasir lokal **`ECR-to-EDC`**.

### 6.1 Arsitektur Ekstensi *Plug-and-Play* untuk Modul Masa Depan (2026–2036+)

Modul masa depan seperti **Cath Lab & ICCU**, **Kemoterapi & Radioterapi/Kedokteran Nuklir**, **Hemodialisa (HD/CAPD)**, **Sleep Lab / PSG**, **Medical Check-Up (MCU) Korporasi & Kesehatan Kerja**, **RS Pendidikan (co-sign PPDS/Co-Ass & eCRF)**, dan **Mobile Respiratory Clinic (Bus Rontgen & TCM Keliling)** tidak boleh memaksa pembongkaran kode inti `simrs-core`.

1. **Extension SPI (*Service Provider Interface*) & Module Contract Registry (`simrs-core`, Go `1.27.5`):**
   Setiap modul ekspansi dikemas sebagai paket internal berbatas tegas (`internal/modules/<mod_name>`) yang mendaftarkan kontrak deklaratif berikut saat *bootstrapping* ke `ModuleRegistry`:
   - **Isolated Schema & Independent Migration:** Seluruh modul ekspansi pada katalog dokumen `09` memiliki skema PostgreSQL eksklusif per modul (selaras 7 klaster ekspansi: **Kardiovaskular** `mod_cathlab.*`, `mod_iccu.*`, `mod_cardio_diag.*`; **Onkologi** `mod_chemo.*`, `mod_radiotherapy.*`, `mod_mdt.*`, `mod_palliative.*`, `mod_nucmed.*`; **Bedah & Neuro** `mod_btkv.*`, `mod_stroke.*`, `mod_endoscopy.*`, `mod_urology.*`; **Ginjal** `mod_dialysis.*`; **Respirasi Lanjutan** `mod_sleeplab.*`, `mod_pft_adv.*`, `mod_genomics.*`, `mod_hbot.*`; **Ibu-Anak & Khusus** `mod_nicu_picu.*`, `mod_child_dev.*`, `mod_ivf.*`, `mod_geriatric.*`, `mod_wound_aesthetic.*`, `mod_transplant.*`; serta **BLUD/Okupasi/Pendidikan** `mod_mcu.*`, `mod_executive.*`, `mod_homecare.*`, `mod_travel_vac.*`, `mod_academic.*`, `mod_mobile_clinic.*`) lengkap dengan berkas migrasi **Atlas/Goose** terpisah per skema (`fs.FS`), plus kewajiban `facility_id` + RLS. Modul **dilarang keras** melakukan SQL `JOIN` lintas skema langsung ke `clinical.*` atau `billing.*`; relasi hanya memakai referensi `patient_id` & `encounter_id` (`UUIDv7`).
   - **Dynamic Menu, RBAC & Form Descriptor:** Saat modul aktif, `ModuleRegistry` mempublikasikan deskriptor rute API, *permission scopes* baru ke **Keycloak `26.8.2`**, entri menu ke UI shell React `19.3`, serta templat formulir khusus ke **Dynamic JSON Schema Form Engine** (misal form BSA/AUC kemoterapi, log sesi ultrafiltrasi HD, peta lesi angiografi koroner).
   - **Event-Driven Charge & Interop Integration:** Modul hanya perlu memancarkan event ke `interop_outbox.outbox_events` -> **NATS JetStream `2.15.3`** (contoh: `mod.cathlab.stent_implanted.v1`, `mod.dialysis.session_completed.v1`, `mod.mcu.pak_detected.v1`, `mod.chemo.regimen_administered.v1`). Modul `billing` otomatis menangkap event untuk *Auto-Charge Capture*, modul `pharmacy/supply` memotong stok konsinyasi UDI implan/stent atau sitostatika, dan `interop-hub` merutekan pelaporan ke SATUSEHAT, BPJSTK e-PLKK PAK, e-ICV, maupun dosimetri BAPETEN.
2. **Aktivasi Bertahap Berbasis Feature Flag (`OpenFeature` + `Flipt 1.62.1`):**
   Modul yang belum memiliki izin operasional atau SDM di RSD Sidawangi (misal izin BAPETEN Radioterapi) tetap terkompilasi aman secara *dormant* dan **hanya diaktifkan per `facility_id` / `unit_id`** ketika prasyarat legal & kalibrasi alat medis terpenuhi.
3. **Arsitektur *Disconnected Edge Sync* untuk Mobile Respiratory Clinic (Bus Rontgen & TCM Keliling):**
   Bus keliling yang beroperasi di wilayah *blank-spot* Cirebon/koridor Rebana membawa node otonom (*Edge Appliance* Go `1.27.5` + **SQLite lokal terenkripsi `SQLCipher` di atas partisi `LUKS2 + TPM 2.0`** + mini-Orthanc `1.13.1` + unit inferensi lokal AI CAD Chest X-Ray TB).
   - **Pra-Misi (Online di RS):** Sinkronisasi *read-only* daftar wilayah/desa, master terminologi KFA/SNOMED, serta alokasi blok `Idempotency-Key` dan nomor order spesimen lokal.
   - **Saat Misi (Disconnected / Intermittent 4G/5G/Starlink):** Pendaftaran peserta skrining, foto radiografi DR, inferensi CAD TB on-board, dan input hasil TCM GeneXpert portabel dicatat ke SQLite lokal dengan `client_seq` monotonik dan penanda waktu NTP/GPS.
   - **Pasca-Misi / Rekoneksi Otomatis:** Edge Agent membangun terowongan **mTLS** ke `simrs-core` Primary, mengunggah paket mutasi terurut dengan SHA-256 checksum, memicu resolusi EMPI (mencocokkan NIK/Blind Index jika warga sudah punya NoRM RSD Sidawangi), mengirim studi DICOM ke Orthanc VNA pusat, serta mendorong pelaporan terpadu ke SITB & SATUSEHAT melalui Outbox tanpa input ganda.

### 6.2 Arsitektur Hybrid Rules Engine untuk "Jantung Rumah Sakit" (Smart e-Claim, BA Kesepakatan, KMKB & Executable Clinical Pathway)

Mengimplementasikan ratusan kaidah **Berita Acara (BA) Kesepakatan Kemenkes–BPJS Kesehatan**, gerbang wajib **"No RME, No Claim"** (**SEB 5 Lembaga 30 Juli 2026** & **SE Dirjen Keslan No. RS.01.04/D/8399/2026**), kendali biaya **KMKB/TKMKB**, dan **Executable Clinical Pathway (CP)** Hari 1–N menuntut arsitektur aturan khusus:
- **Anti-Pattern #1 (Hardcode `if-else` di Kode Aplikasi):** Perubahan regulasi iDRG/BA Kesepakatan terjadi terus-menerus setiap triwulan/semester. Menanamkan aturan di kode Go akan memaksa siklus *build-test-redeploy* berulang dan berisiko mengganggu layanan IGD 24/7.
- **Anti-Pattern #2 (Mengandalkan LLM/AI Mentah untuk Keputusan Klaim):** Model generatif bersifat probabilistik, berisiko halusinasi, tidak konsisten antar-eksekusi, sulit diaudit oleh TKMKB/BPK, serta rentan *upcoding bias* yang melanggar Permenkes 16/2019.

**Solusi Wajib: Hybrid Dual-Layer Rules & Workflow Engine**

```mermaid
flowchart LR
    EMR["Fakta Terstruktur RME, Lab, Rad, Farmasi, Billing\n(PostgreSQL + Events)"]
    subgraph Layer2["Layer 2: Advisory AI / NLP Extractor (Python 3.15 + FastAPI 0.167)"]
        NLP["Ekstraksi Kandidat CDI / ICD-10-IM / CC-MCC\n(Wajib lampirkan evidence_ref ID CPPT/Lab)"]
    end
    Human["Verifikasi Eksplisit DPJP / Koder\n(Human-in-the-Loop, Anti-Leading-Query)"]
    subgraph Layer1["Layer 1: Deterministic Versioned Engine (Go 1.27.5)"]
        CEL["CEL-Go v0.31.0 / OPA v1.23.1\n(BA Kesepakatan, No-RME-No-Claim, KMKB UR)"]
        DAG["Temporal Go SDK v1.52.0 / Durable DAG\n(Executable Clinical Pathway Hari 1..N)"]
    end
    Audit["Audit Snapshot Imutabel\n(rule_id + version + sha256 + evidence_snapshot)"]
    Claim["Multi-Payer e-Claim Hub & Live KMKB EWS"]

    EMR --> Layer2
    NLP --> Human
    EMR --> Layer1
    Human --> Layer1
    CEL --> Audit --> Claim
    DAG --> EMR
```

1. **Layer 1 — Deterministic Versioned Rules Engine (`cel-go v0.31.0` + OPA `v1.23.1` + Temporal `v1.52.0`):**
   - **Rule Evaluator (`cel-go v0.31.0` / OPA `v1.23.1`):** Google Common Expression Language (`cel-go`) dievaluasi dalam skala mikrodetik tanpa risiko *infinite loop* (*non-Turing-complete sandbox*) untuk memvalidasi fakta klinis terstruktur secara deterministik. Contoh kaidah:
     - *BA Kesepakatan Gagal Napas / Ventilator:* Memastikan kode `J96.x` hanya lolos apabila tabel `clinical.observations` mencatat fakta objektif `PaO2 < 60 mmHg` atau `SpO2 < 90%` / `PaCO2 > 50 mmHg` pada hasil AGD LIS + catatan penggunaan HFNC/NIV/Ventilator di flowsheet ICU.
     - *Gerbang "No RME, No Claim":* Memastikan 100% paritas `Encounter ID` antara E-Klaim dan SATUSEHAT, pemenuhan SLA tanda tangan Resume/CPPT (≤1×24 jam RJ/IGD, ≤2×24 jam RI pasca-pulang), dan kelengkapan PAdES-LTV BSrE sebelum status klaim dapat berpindah ke `READY_TO_SEND`.
   - **Hot-Reloadable Versioned Rule Packs:** Aturan disimpan terversi di `casemix.rule_packs` (`rule_id`, `version`, `cel_expression`, `effective_from`, `sha256_hash`). Tim Casemix/TKMKB dapat menjalankan **Shadow Simulation** terhadap klaim historis sebelum mempromosikan paket aturan ke `ACTIVE` melalui event NATS—**tanpa redeploy binary**. Setiap hasil validasi menyimpan *audit snapshot* (`rule_pack_version + inputs_hash + decision`) demi pertanggungjawaban sengketa klaim bertahun-tahun kemudian.
   - **Executable Clinical Pathway Workflow (`go.temporal.io/sdk v1.52.0` atau Durable DAG State Machine di PostgreSQL):** Menjalankan jadwal tindakan harian CP (Hari 1 s.d. Hari N) sebagai *stateful workflow* berumur panjang (hingga 24 bulan untuk regimen TB-RO!), menembakkan order set CPOE/Lab/Askep 3S, menangkap *event variance* real-time, serta menghitung estimasi ABC Unit Cost CP terhadap plafon iDRG.
2. **Layer 2 — Advisory AI / NLP Layer (`Python 3.15 + FastAPI 0.167`):**
   - Berjalan murni sebagai **asisten penasihat non-otoritatif** (mematuhi regulasi SaMD Kepmenkes `HK.01.07/MENKES/951/2026` & kontrol DPIA PP `33/2026`): mengekstrak kandidat komorbiditas CC/MCC dari catatan bebas CPPT untuk mempercepat *Concurrent Coding H+1/H+3*.
   - Setiap saran AI **wajib** menyertakan tautan bukti (`evidence_ref` ke ID CPPT/Lab/Radiologi) dan **tidak pernah** langsung memodifikasi kode ICD klaim sebelum disetujui DPJP/Koder dan divalidasi ulang oleh Layer 1 Deterministik.

### 6.3 Arsitektur Multi-Payer Payment Orchestration (`SNAP BI`) & Local `ECR-to-EDC` Bridge

1. **Idempotent Payment Intent State Machine (`billing.payment_intents`):**
   Seluruh penerimaan kasir dan pembayaran digital dimodelkan melalui mesin status atomik (`CREATED -> PENDING_CHANNEL -> AUTHORIZED -> SETTLED -> RECONCILED`, serta cabang `EXPIRED | FAILED | VOID_REQUESTED | REFUNDED`).
   - **Kepatuhan Mutlak Spesifikasi SNAP BI (Bank Indonesia / ASPI):**
     - **OAuth 2.0 B2B Token (`/access-token/b2b`):** Ditandatangani menggunakan **Asymmetric Signature `SHA256withRSA`** (kunci privat RSA 2048-bit disimpan aman di **OpenBao KMS `v2.7.3`**, tidak pernah berada dalam plaintext file konfigurasi!). Token di-cache di Valkey `9.2.2` dengan *single-flight refresh* sebelum masa berlaku habis.
     - **Service API (VA Multi-Bank Himbara/BJB, QRIS Dinamis & QRIS Tap NFC, BI-FAST):** Setiap permintaan mengirim `Authorization: Bearer {token}`, `X-TIMESTAMP` (format ISO 8601 `+07:00`), `X-PARTNER-ID`, `CHANNEL-ID`, **`X-EXTERNAL-ID`** (unik per permintaan per hari kalender sebagai *replay guard* HTTP 409), dan **Symmetric Signature `HMAC-SHA512`** atas *String-to-Sign* kanonik (`HTTPMethod:EndpointUrl:AccessToken:Lowercase(Hex(SHA256(MinifyBody))):X-TIMESTAMP`), serta memetakan kode respons 7-digit standar SNAP BI.
     - **Auto-Settlement RKUD Bank BJB (Permendagri 79/2018):** Adapter Payment Gateway hanya bertindak sebagai kanal perutean transaksi dengan aturan *auto-settlement* langsung ke **Rekening Kas BLUD Bank BJB** (dilarang mengendapkan dana di saldo aggregator), disertai worker **Rekonsiliasi 3-Arah** otomatis (Billing SIMRS <-> Webhook/Inquiry SNAP BI <-> Mutasi Rekening Bank BJB).
2. **Perluasan `simrs-device-agent` untuk Protokol `ECR-to-EDC` Kasir (PCI-DSS v4.0.1 Scope Reduction):**
   - Terminal EDC bank (Verifone/Ingenico/Pax/Android Smart POS) beroperasi pada **`VLAN-55` (Zona Payment)** terisolasi atau tersambung lokal ke PC kasir melalui **USB Virtual COM / RS-232 / TCP LAN Socket**, maupun mode **Cloud Push ePOS API** via `interop-hub`.
   - **Alur Semi-Terintegrasi (*Zero Manual Amount Typing*):**
     1. Kasir memilih metode EDC/QRIS pada tagihan (`payment_intent_id`, `amount_idr`).
     2. `simrs-core` menerbitkan token perintah ECR bertanda tangan HMAC ke browser, yang diteruskan ke `simrs-device-agent` lokal (`wss://127.0.0.1:9443`).
     3. `simrs-device-agent` mengonversi payload ke protokol bank pengakuisisi (framing serial/TCP atau library resmi EDC bank) dan mendorong nominal persis (*exact amount*) + nomor invoice ke layar terminal EDC.
     4. Terminal EDC menangani baca kartu chip/NFC/PIN atau tampilkan QRIS Dinamis dalam batas **P2PE (*Point-to-Point Encryption*)**.
     5. Setelah host bank menyetujui, EDC hanya mengirim balik metadata non-sensitif (`ResponseCode=00`, `ApprovalCode`, `RRN`, `TraceNo`, `MaskedPAN`, `IssuerName`) ke `simrs-device-agent` -> `simrs-core`. **Nol PAN penuh, nol data track magnetik, dan nol PIN/CVV pernah melewati browser, agent, maupun database SIMRS**, memangkas drastis ruang lingkup audit PCI-DSS v4.0.1.

### 6.4 Arsitektur Teknis Claim Optimization Engine & Dual-Grouper Workbench (INA-CBG + iDRG)

Untuk menyatukan mekanika **INA-CBG (PMK 3/2023)**, **iDRG (7-digit, CL 0–4, ICD-10-IM/ICD-9-CM-IM)**, gerbang **"No RME, No Claim"**, dan simulasi *Concurrent Coding* (H+1/H+3/H+5) tanpa menambah beban sedikit pun pada transaksi IGD/ICU, SIMRS mengimplementasikan subsistem terisolasi pada skema **`casemix`** yang digerakkan event asinkron dan terhubung ke container grouper lokal E-Klaim v5.10+/v6.x.

#### 1. Skema PostgreSQL 18 Terstruktur (Skema `casemix` — CloudNativePG `1.31.0`)

Seluruh tabel transaksi menggunakan `UUIDv7` (`uuidv7()`), `facility_id` untuk kesiapan multi-RS Pemprov Jabar, *Row-Level Security*, dan partisi berbasis waktu pada tabel snapshot/audit bervolume tinggi:

```sql
-- 1) Katalog Standar Nasional ICD-10-IM & ICD-9-CM-IM + ICS + Vector Pencarian Semantik
CREATE TABLE casemix.icd_im_catalog (
    code               VARCHAR(16) NOT NULL,
    code_system        TEXT NOT NULL CHECK (code_system IN ('ICD10_IM','ICD9CM_IM','ICD10_WHO','ICD11')),
    description_id     TEXT NOT NULL,
    description_en     TEXT NOT NULL,
    validcode          BOOLEAN NOT NULL DEFAULT TRUE,     -- FALSE = kategori header/non-billable
    accpdx             BOOLEAN NOT NULL DEFAULT FALSE,    -- TRUE = Acceptable Principal Diagnosis
    im_flag            BOOLEAN NOT NULL DEFAULT FALSE,    -- Kode khusus Indonesian Modification
    dagger_asterisk    TEXT NOT NULL DEFAULT 'NONE' CHECK (dagger_asterisk IN ('NONE','DAGGER','ASTERISK')),
    cc_mcc_class       TEXT NOT NULL DEFAULT 'NONE' CHECK (cc_mcc_class IN ('NONE','CC','MCC','UNSPECIFIED_GUARD')),
    multiplicity_rule  JSONB NOT NULL DEFAULT '{}'::jsonb,-- Aturan repetisi/prosedur ganda iDRG (mis. sesi ventilator/hemodialisis)
    age_sex_edit       JSONB NOT NULL DEFAULT '{}'::jsonb,-- Validasi rentang umur (hari/tahun) & jenis kelamin
    excludes_codes     TEXT[] NOT NULL DEFAULT '{}',      -- Kode yang saling mengeksklusi (mis. J44.0 vs J18.x)
    effective_from     DATE NOT NULL,
    effective_to       DATE,
    search_tsv         TSVECTOR GENERATED ALWAYS AS (to_tsvector('indonesian', description_id || ' ' || code)) STORED,
    embedding_halfvec  halfvec(1024),                     -- pgvector v1.0.0+ untuk pencocokan semantik Bahasa Indonesia
    PRIMARY KEY (code_system, code, effective_from)
);
CREATE INDEX idx_icd_im_tsv ON casemix.icd_im_catalog USING GIN (search_tsv);
CREATE INDEX idx_icd_im_hnsw ON casemix.icd_im_catalog USING hnsw (embedding_halfvec halfvec_cosine_ops);

-- 2) Episode Klaim Terpadu (1 Encounter = 1 Siklus Hidup Klaim)
CREATE TABLE casemix.claim_episodes (
    episode_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id           UUID NOT NULL,
    encounter_id          UUID NOT NULL UNIQUE,
    patient_id            UUID NOT NULL,
    payer_type            TEXT NOT NULL,                  -- 'BPJS_JKN','JR_CARE','BPJSTK_PLKK','TPA_COB','NON_BPJS_JABAR'
    sep_number            VARCHAR(32),
    care_type             TEXT NOT NULL CHECK (care_type IN ('RI','RJ','IGD')),
    admission_at          TIMESTAMPTZ NOT NULL,
    discharge_at          TIMESTAMPTZ,
    coding_stage          TEXT NOT NULL DEFAULT 'CONCURRENT_H1', -- CONCURRENT_H1|H3|H5|PRE_DISCHARGE|READY_TO_SEND|SENT|PENDING|PAID
    readmission_30d_flag  BOOLEAN NOT NULL DEFAULT FALSE,
    no_rme_no_claim_ok    BOOLEAN NOT NULL DEFAULT FALSE, -- TRUE hanya jika SLA 1x24j/2x24j, 100% SATUSEHAT & TTE terpenuhi
    version               BIGINT NOT NULL DEFAULT 1,      -- Optimistic locking workbench koder
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3) Snapshot Simulasi Ganda INA-CBG & iDRG (H+1, H+3, H+5, Pra-Pulang, Final)
CREATE TABLE casemix.dual_grouping_snapshots (
    snapshot_id               UUID PRIMARY KEY DEFAULT uuidv7(),
    claim_episode_id          UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    snapshot_stage            TEXT NOT NULL,              -- 'H1','H3','H5','PRE_DISCHARGE','WHAT_IF','FINAL'
    is_simulation             BOOLEAN NOT NULL DEFAULT TRUE,
    -- Hasil INA-CBG (PMK 3/2023)
    inacbg_code               VARCHAR(16),                -- Mis. J-4-16-III
    inacbg_severity_level     SMALLINT CHECK (inacbg_severity_level BETWEEN 0 AND 3),
    inacbg_special_cmg_codes  JSONB NOT NULL DEFAULT '[]'::jsonb,
    inacbg_estimated_tariff   NUMERIC(14,2) NOT NULL DEFAULT 0,
    -- Hasil iDRG (7-Digit Numerik & PCCL)
    idrg_code_7digit          CHAR(7),                    -- Digit 1-2 MDC, 3-4 DC/Treatment Partition, 5 Split, 6 PTD [1=RI/2=RJ], 7 CL
    idrg_mdc                  CHAR(2),
    idrg_complexity_level_cl  SMALLINT CHECK (idrg_complexity_level_cl IN (0,1,2,3,4,9)),
    idrg_topup_codes          JSONB NOT NULL DEFAULT '[]'::jsonb,
    idrg_estimated_tariff     NUMERIC(14,2) NOT NULL DEFAULT 0,
    -- Komparasi & Jejak Audit
    tariff_delta_idr          NUMERIC(14,2) GENERATED ALWAYS AS (idrg_estimated_tariff - inacbg_estimated_tariff) STORED,
    winner_framework          TEXT CHECK (winner_framework IN ('INACBG','IDRG','EQUAL')),
    rule_pack_version         TEXT NOT NULL,
    evidence_snapshot_hash    BYTEA NOT NULL,             -- SHA-256 seluruh input diagnosis, prosedur, tarif_rs 16 pos
    raw_eklaim_cipher         BYTEA,                      -- Respons E-Klaim terenkripsi OpenBao KMS
    computed_at               TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (computed_at);

-- 4) Pemicu Bukti Klinis Objektif CDI (Dideteksi Deterministik oleh cel-go)
CREATE TABLE casemix.cdi_evidence_triggers (
    trigger_id             UUID PRIMARY KEY DEFAULT uuidv7(),
    claim_episode_id       UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    source_domain          TEXT NOT NULL,                 -- 'LIS_AGD','ICU_VENT','EMAR','PA_CYTOLOGY','ADIME','RADIOLOGY','BDRS'
    source_record_id       UUID NOT NULL,                 -- ID baris asli di RME/LIS/ICU untuk deep-link klik langsung
    source_table           TEXT NOT NULL,
    clinical_fact_jsonb    JSONB NOT NULL,                -- Mis. {"paO2": 52, "vent_hours": 104, "pa_cytology": "adenocarcinoma"}
    candidate_icd_code     VARCHAR(16) NOT NULL,
    candidate_system       TEXT NOT NULL,
    potential_impact       TEXT NOT NULL,                 -- 'SEVERITY_UP','CL_UP','SPECIAL_CMG','UNSPECIFIED_REFINE'
    ba_kesepakatan_rule_id TEXT NOT NULL,                 -- ID aturan BA Kesepakatan / ICS yang memicu
    evidence_sha256        BYTEA NOT NULL,
    status                 TEXT NOT NULL DEFAULT 'DETECTED', -- DETECTED|QUERY_OPEN|VERIFIED_BY_DPJP|DISMISSED_CLINICALLY
    detected_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 5) Query Koding Non-Leading ke DPJP (Teraudit & Anti-Fraud PMK 16/2019)
CREATE TABLE casemix.coding_queries (
    query_id                  UUID PRIMARY KEY DEFAULT uuidv7(),
    claim_episode_id          UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    trigger_id                UUID REFERENCES casemix.cdi_evidence_triggers(trigger_id),
    target_dpjp_id            UUID NOT NULL,
    coder_id                  UUID NOT NULL,
    query_type                TEXT NOT NULL,              -- 'CLARIFY_CAUSALITY','SPECIFY_UNSPECIFIED','CONFIRM_SECONDARY','VERIFY_DURATION'
    template_code             TEXT NOT NULL,              -- Template netral terstandar (tanpa leading query)
    objective_facts_summary   TEXT NOT NULL,
    dpjp_response_status      TEXT NOT NULL DEFAULT 'PENDING', -- PENDING|CONFIRMED_IN_RME|DECLINED_WITH_REASON
    linked_addendum_version   UUID,                       -- Wajib merujuk ke clinical.clinical_document_versions bila ada update RME
    sla_deadline_at           TIMESTAMPTZ NOT NULL,       -- Mengacu SLA 1x24j/2x24j/3x24j pending
    responded_at              TIMESTAMPTZ,
    audit_chain_hash          BYTEA NOT NULL
);

-- 6) Analitik Selisih Tarif & Kebocoran Pendapatan (Disinkronkan ke ClickHouse 26.8 LTS)
CREATE TABLE casemix.tariff_gap_analytics (
    gap_id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    claim_episode_id       UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    facility_id            UUID NOT NULL,
    ksm_id                 UUID NOT NULL,
    dpjp_id                UUID NOT NULL,
    real_hospital_billing  NUMERIC(14,2) NOT NULL,
    abc_estimated_cost     NUMERIC(14,2) NOT NULL,
    inacbg_tariff          NUMERIC(14,2) NOT NULL,
    idrg_tariff            NUMERIC(14,2) NOT NULL,
    leakage_category       TEXT NOT NULL,                 -- 'NONE','UNDERCODING','MISSING_CHARGE','UNSPECIFIED_CODE','LOS_BOTTLENECK','OVER_UTILIZATION'
    captured_potential_idr NUMERIC(14,2) NOT NULL DEFAULT 0,
    calculated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

#### 2. Pipeline Event-Driven Real-Time & Jaminan Nol-Gangguan ke Latensi Klinis RME

```mermaid
flowchart LR
    RME["RME / LIS AGD / ICU Flowsheet / e-MAR\n(Commit ACID PostgreSQL 18 < 10 ms)"]
    Outbox["Transactional Outbox CDC (pgoutput)"]
    NATS["NATS JetStream 2.15.3\n(Stream: casemix.evidence.* + Debounce 30-60 dtk [configurable])"]
    RuleEng["cel-go v0.31.0 + OPA v1.23.1\n(Evidence Trigger & BA Kesepakatan Evaluator)"]
    Worker["Async Non-Blocking Preview Worker (Go 1.27.5)\n(Concurrency Semaphore + Rate Limiter)"]
    Interop["interop-hub (mTLS + AES-256-CBC / 10B HMAC)"]
    EKlaim["Container E-Klaim NCC v5.10+/v6.x\n(VLAN Internal Terisolasi + CPU/RAM Quota)"]
    Snap["casemix.dual_grouping_snapshots"]
    CH["ClickHouse 26.8 LTS\n(Revenue Leakage, CMI, KMKB & VBHC Analytics)"]

    RME --> Outbox --> NATS --> RuleEng --> Worker --> Interop --> EKlaim --> Snap --> CH
```

**Lima Mekanisme Isolasi agar Latensi Klinis RME Tetap Nol Gangguan (<100 ms):**
1. **Asynchronous CDC Decoupling:** Penyimpanan SOAP, input TTV/ventilator ICU, atau validasi hasil lab LIS **tidak pernah** menunggu evaluasi `cel-go` maupun panggilan ke E-Klaim. Commit PostgreSQL selesai di jalur kritis klinis lalu relay `pgoutput` mendorong event ke NATS secara asinkron.
2. **Per-Episode Coalescing / Debouncing (`30–60 Detik`, *Configurable*):** Selama pasien ICU terpasang ventilator atau mendapat banyak hasil lab berdekatan, worker NATS menggabungkan (*coalesce*) lonjakan event untuk `claim_episode_id` yang sama dalam jendela *debounce* `30–60 detik` (dapat dikonfigurasi per beban unit IGD/ICU) sehingga container E-Klaim NCC tidak kebanjiran pemanggilan berulang.
3. **Dual-Lane Priority Queue & Concurrency Semaphore:** Simulasi H+1/H+3/H+5 berjalan di *Background Low-Priority JetStream Consumer* dengan batas konkurensi ketat (mis. maks. 8–16 request paralel + *circuit breaker* per pod), sedangkan proses `claim_final` pasien pulang memakai *High-Priority Lane* terpisah.
4. **Shadow Simulation Tanpa Efek Samping (`is_simulation = true`):** Worker preview memanggil method simulasi (`idrg_grouper` / `inacbg_grouper_stage1/2` / `idrg_to_inacbg_import` dalam mode draf/shadow) dan **secara arsitektural dilarang** memicu `claim_final` atau `send_claim_individual` secara otomatis sebelum gerbang manusia + *Pre-Claim Gate* terpenuhi.
5. **OLAP Offloading ke ClickHouse `26.8 LTS`:** Seluruh analitik berat (CMI per KSM, peta *revenue leakage* `tariff_gap_analytics`, *Pareto* kode *unspecified*, dan tren *cost-vs-tariff* KMKB) dikueri dari ClickHouse tanpa menyentuh tabel OLTP RME.

#### 3. Arsitektur Dual-Pane Claim Optimization Workbench (`React 19.3` + `TanStack Query/Table`)

Antarmuka Koder & Tim TKMKB dibangun di `apps/simrs-desk` dengan profil RBAC terisolasi (`READ_ONLY_CLAIM_EVIDENCE` — koder **tidak pernah** diberi hak edit langsung atas CPPT/Resume DPJP):
- **Panel Kiri — Highlighted RME Evidence Inspector (`evidence_ref` klik-langsung):** Menampilkan daftar pemicu dari `casemix.cdi_evidence_triggers` (mis. AGD `PaO2/PaCO2`, kalkulator jam **Ventilator Invasif `<96j` `96.71` vs `≥96j` `96.72`**, sitologi PA efusi pleura `C78.2` vs `J90`, tranfusi PRC BDRS, asesmen gizi Malnutrisi ADIME) yang dapat diklik untuk membuka catatan asli RME di laci samping (*split-drawer*) beserta indikator kepatuhan **No RME, No Claim** (kelengkapan 6 modul / 10 resource SATUSEHAT, SLA 1×24j/2×24j, status TTE BSrE).
- **Panel Tengah — Dual-Pane Coding & Grouping Matrix (`TanStack Table v9`):**
  - *Lajur INA-CBG (PMK 3/2023):* Diagnosis utama (`MB1..MB5`), diagnosis sekunder pemicu **Severity Level (I–III)**, prosedur, dan **Special CMG Stage 2** (*Special Procedures/Drugs/Investigations/Prosthesis*, *Subacute/Chronic*).
  - *Lajur iDRG (7-Digit & CL 0–4):* Visualisasi kode 7 digit (`MDC | DC | Split | PTD | CL 0–4/9`), validasi instan klien + server terhadap `casemix.icd_im_catalog` (`validcode`, `accpdx`, *dagger-asterisk* `†/*`, `multiplicity`, `excludes`, serta *unspecified-code guard* yang memblokir `J18.9`/`A16.9`/`D64.9`/`R57.9` apabila bukti spesifik sudah tersedia), dan `topup_codes` `#`.
- **Panel Kanan — *Gap & What-If Simulator* + *Pre-Claim Gate Checklist*:** Memanfaatkan `TanStack Query v5.108` dengan *SSE push invalidation* dari NATS untuk menampilkan perbandingan live **Tarif INA-CBG vs iDRG vs Billing RS + ABC Unit Cost**, simulator *What-If* berbasis bukti sah (*traceable evidence only*), tombol kirim **Non-Leading Query (`casemix.coding_queries`)** ke inbox RME DPJP, dan **Pre-Claim Gate Checklist** (mengunci tombol `Finalisasi & Kirim` hingga seluruh syarat BA Kesepakatan, "No RME, No Claim", dan TTE BSrE berstatus hijau).

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Dokumen arsitektur teknis ini dirancang agar seluruh domain (Gelombang 1, 2, & 3 — Dokumen `01` s.d. `10`) di dalam ekosistem SIMRS UOBK RSD Sidawangi berjalan di atas satu kontrak rekayasa yang konsisten:

1. **Sinkronisasi ke Domain Regulasi, Hukum, RME & Akreditasi (`01-regulasi-hukum-rme-pdp-akreditasi.md`):**
   - Kewajiban retensi minimal **25 tahun** (Permenkes 24/2022) dijamin secara teknis melalui **PostgreSQL Time-Based Partitioning** + **Ceph RGW/SeaweedFS S3 Object Lock (WORM Compliance Mode)** untuk arsip **PDF/A-3 + TTE BSrE PAdES-LTV**.
   - Larangan mutasi/penghapusan RME diterapkan keras hingga level database via **Immutable Append-Only Schema + Trigger PostgreSQL** (koreksi hanya melalui versi *Addendum/Amendment* ber-alasan) dan **Hash-Chained Audit Log**.
   - Konflik hukum **UU PDP 27/2022 & PP No. 33/2026** (*Right to Erasure* vs Retensi RME) diselesaikan melalui pemisahan *Legal Hold* atas tabel RME aktif-inaktif dan **Crypto-Shredding / Anonimisasi Terjadwal** untuk data sekunder/riset setelah masa retensi, didukung **Envelope Encryption (OpenBao KMS v2.7.3 — *Vault-API compatible*, lisensi MPL 2.0) + Blind Index HMAC** untuk PII (NIK/HIV/TB-MDR) serta **automated PII scrubbing** di Loki/OTel logs.
   - Kepatuhan **SEB 5 Lembaga (30 Jul 2026) "No RME, No Claim"**, **SE Dirjen Keslan No. RS.01.04/D/8399/2026 (4 Des 2026)**, **PMK 26/2021**, **PMK 3/2023**, serta **Red Line #15 Anti-Fraud PMK 16/2019 (larangan *upcoding bias* & *leading query*)** ditegakkan secara deterministik pada *Pre-Claim Gate* (`cel-go v0.31.0`) dan tabel `casemix.coding_queries` + `casemix.cdi_evidence_triggers`. Tata kelola AI klinis/klaim selaras **Kepmenkes HK.01.07/MENKES/951/2026 (SaMD)** melalui pemisahan *Advisory AI* vs *Deterministic Rules*, dan arsitektur modular menopang tenggat transisi **Permenkes 6/2026 (12 Juni 2028)** serta regulasi **SNAP BI / Permendagri 79/2018 / PCI-DSS v4.0.1 / BAPETEN / Kemnaker / RS Pendidikan**.

2. **Sinkronisasi ke Domain Klinis, RME EMRAM 7, Benchmark Dunia & Modul Ekspansi (`02-modul-klinis-rme-dan-spesialisasi-sidawangi.md` & `09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`):**
   - Standar **HIMSS EMRAM Stage 7** dan **Point-of-Care CDI UX** (`02`) ditopang oleh **SPA React `19.3` (<100 ms UX)**, **Patient Context Banner Lock + Tab-Scoped Header Assertion** (anti-salah-pasien), **WCAG 2.2 AA & Night-Shift Contrast**, **3-Tier Anti-Alert-Fatigue CDSS**, penangkapan otomatis bukti klinis primer (AGD, jam ventilator `96.71`/`96.72`, ADIME, PA, BDRS) ke *Smart Resume Medis* ber-*unspecified-code guard*, dan **Flutter `3.50` Bedside App** untuk scan barcode gelang + obat **BCMA** serta input TTV.
   - Spesialisasi Paru/TB-MDR (`02`) maupun seluruh **29 Modul Ekspansi Masa Depan** (`09`: Cath Lab, Kemoterapi/Radioterapi/Kedokteran Nuklir, Hemodialisa, Sleep Lab PSG, MCU Korporasi/PAK, RS Pendidikan co-sign PPDS, hingga Mobile Respiratory Bus) difasilitasi oleh **Extension SPI + Skema `mod_*` terisolasi**, **Dynamic JSON Schema Form Engine** berversi 25 tahun, **Orthanc PACS `1.13.1`** / **dcm4chee `5.35.0`** (untuk *cine-angiography*, *DICOM-RT*, video bronkoskopi/endoskopi, PDF spirometri), **OpenFeature + Flipt `1.62.1`**, dan **Disconnected Edge Sync (SQLite SQLCipher + mTLS)**.
   - Periferal klinis (gelang pasien ZPL, etiket obat LASA/High-Alert, label tabung TCM GeneXpert, signature pad informed consent) ditangani oleh **`simrs-device-agent` / QZ Tray**.

3. **Sinkronisasi ke Domain Back-Office, BLUD Pemprov Jabar, Smart e-Claim, KMKB & Optimalisasi Klaim (`03-modul-backoffice-blud-erp-casemix.md`, `08-smart-eclaim-kmkb-casemix-clinical-pathway.md`, & `10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md`):**
   - Konsistensi mutlak pemotongan stok **FEFO batch farmasi**, konsinyasi UDI implan/stent, slot jadwal OK/Cath Lab, dan penomoran faktur/SEP dilindungi oleh **PostgreSQL Pessimistic/Advisory Locks + Idempotency Key**.
   - **Dual-Accounting SAP Akrual & RBA/SIPD-RI** berjalan di skema terisolasi (`accounting`) dengan pola **Saga / Event-Driven Auto-Journaling** dari event billing, kasir `ECR-EDC`, & farmasi, sementara perhitungan berat **Unit Cost (ABC)**, **Live KMKB Cost-vs-Tariff**, **Cek Nilai Varian CP**, **Dashboard BOR/ALOS/TOI**, **Revenue Leakage / CMI Recovery (`10`)**, dan **SIRS v6** dipisahkan ke **ClickHouse `26.8 LTS`** agar **nol-dampak** ke performa transaksi pasien IGD.
   - **"Jantung RS" (`08`) & Mesin Optimalisasi Klaim Flagship (`10`)** — mencakup 7 pilar optimalisasi INA-CBG & iDRG, kaidah **BA Kesepakatan Kemenkes–BPJS**, *Concurrent Coding CDI* H+1/H+3/H+5, *Dual-Pane Workbench*, dan **Executable Clinical Pathway Hari 1..N** — berjalan di atas **Skema PostgreSQL 18 `casemix.*` + Hybrid Dual-Layer Engine** (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0` + `Python FastAPI` Advisory NLP bertaut bukti `evidence_ref` + Async Preview Worker ke E-Klaim NCC), lengkap dengan *Hot-Reloadable Rule Packs* dan *audit snapshot* imutabel.

4. **Sinkronisasi ke Domain Interoperabilitas, Bridging Multi-Payer & IoMT (`04-interoperabilitas-bridging-satusehat-bpjs-iomt.md` & `07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`):**
   - `interop-hub` (Go `1.27.5`) dan `iomt-device-gateway` (Go `1.27.5`) terisolasi secara fisik dari `simrs-core`, terhubung melalui **PostgreSQL Transactional Outbox (`pgoutput` CDC)** + **NATS JetStream `2.15.3`** (DLQ, Circuit Breaker, Backoff+Jitter, Correlation ID) untuk menjamin *zero data loss* di 42+ titik bridging (`04` & `07`: SATUSEHAT, BPJS VClaim/Antrol/iDRG/Frista, E-Klaim v5.10+/v6.x dual-running `idrg_to_inacbg_import` + *Shadow Preview Bridge*, SITB, BSrE, Bank BJB, SIPD-RI, Dinkes Jabar–Cirebon skema non-BPJS, Jasa Raharja `JR-Care`/IRSMS, BPJSTK `e-PLKK` JKK/PAK Paru, serta TPA/Asuransi AdMedika/Mandiri Inhealth/Owlexa/Taspen/Asabri).
   - Kanal pembayaran multi-bank/aggregator mengadopsi **SNAP BI** (`SHA256withRSA` token + `HMAC-SHA512` API + `X-EXTERNAL-ID` idempoten + *auto-settlement* RKUD Bank BJB) terintegrasi dengan **`simrs-device-agent` protokol `ECR-to-EDC`** di kasir.
   - Aliran TTV kontinu ICU/NICU/HD/Sleep Lab dan hasil GeneXpert/LIS dialirkan ke **TimescaleDB `2.32.2`** dan **Orthanc `1.13.1`**, sementara model **Hybrid CDR** mendukung terminologi ICD-10/11, SNOMED-CT, LOINC, KFA, serta `casemix.icd_im_catalog` via **Typesense `30.2`** / **`pgvector`**.

5. **Sinkronisasi ke Domain Keamanan Siber, Infrastruktur HA & Visi 10 Tahun (`06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`):**
   - Seluruh komponen stateful siap orkestrasi **Kubernetes On-Premise HA** menggunakan **CloudNativePG `1.31.0`** (PostgreSQL 18 HA), **Valkey `9.2.2`**, **NATS JetStream `2.15.3`**, **Ceph RGW `20.2.x`**, dan **Harbor Private Registry** (air-gapped ready) dengan konektivitas antar-service ber-**mTLS** (Cilium) serta micro-segmentasi VLAN ketat termasuk **`VLAN-55` khusus Payment & Terminal ECR-EDC** dan isolasi ketat container **E-Klaim NCC** di zona internal (hanya diakses `interop-hub` via mTLS + CPU/RAM quota agar *shadow simulation* tidak mengganggu IGD/ICU).
   - Kunci privat asimetris **SNAP BI (`SHA256withRSA`)**, secret **HMAC-SHA512**, kunci enkripsi **E-Klaim AES-256-CBC**, kredensial bridging asuransi/JR/BPJSTK, dan kunci dekripsi PII dikelola terpusat di **OpenBao `v2.7.3` (MPL 2.0)** dengan kepatuhan **PCI-DSS v4.0.1 scope reduction** (nol PAN/CVV/PIN tersimpan di SIMRS), **Hash-Chained Immutable Audit Log** untuk seluruh mutasi optimalisasi klaim (`preview_grouping`, `coding_queries`, `reedit_claim`), serta proteksi fisik **LUKS2 + TPM 2.0** pada node *Mobile Respiratory Bus*.
   - **Private AI Service (`Python 3.15 + FastAPI 0.167`)** dan **DuckDB `2.0.1` + Parquet** pada S3 disiapkan berjalan on-premise di atas data terpseudonimisasi untuk CAD CXR TB, Voice-to-SOAP, Advisory CDI Klaim, BGSi/Genomik, dan Regional HIE Pemprov Jabar, dengan *crypto-agility* menuju **Post-Quantum Cryptography (NIST FIPS 203/204)** dan GitOps **Argo CD `3.6.6`** menuju DR Sovereign Cloud.

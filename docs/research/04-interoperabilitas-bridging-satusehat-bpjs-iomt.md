# Riset Mendalam: Arsitektur Interoperabilitas, Bridging Ekosistem Kesehatan Nasional/Jabar, dan Integrasi Alat Medis (IoMT/LIS/RIS-PACS)

**Institusi Target:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (Kab. Cirebon)  
**Domain:** Interoperabilitas, National Health Bridging & Medical Device Interfacing  
**Horizon Desain:** >10 Tahun (2026–2036+) | **Tanggal Penyusunan:** Desember 2026  
**Kepatuhan Utama:** UU No. 17/2023 tentang Kesehatan, PP No. 28/2024, Permenkes No. 6/2026 tentang Rumah Sakit (transisi s.d. 12 Juni 2028), Permenkes No. 24/2022 tentang Rekam Medis, UU No. 27/2022 tentang Pelindungan Data Pribadi (UU PDP), Perpres No. 59/2024 tentang KRIS JKN, serta standar BSSN/BSrE.

---

## Ringkasan Eksekutif & Peta Ekosistem Interoperabilitas (2026–2036+)

Sebagai RSUD Khusus Kelas B berstatus BLUD milik Pemerintah Provinsi Jawa Barat dengan layanan unggulan Paru dan Respirasi (Klinik Pagoda TB-MDR/TB-RO, TCM/GeneXpert, Bronkoskopi, Spirometri, Ruang Isolasi Tekanan Negatif) sekaligus pelayanan rumah sakit komprehensif (IGD 24 jam, ICU, Rawat Inap menuju standar KRIS 12 kriteria, Instalasi Bedah Sentral/OK, Laboratorium lengkap, Radiologi, Farmasi 24 jam), UOBK RSD Sidawangi tidak lagi memadai jika mengandalkan skema *bridging point-to-point* yang rapuh.

Permenkes No. 6 Tahun 2026 (yang mencabut Permenkes 82/2013 tentang SIMRS dan Permenkes 1171/2011 tentang SIRS) mewajibkan integrasi data layanan rumah sakit ke dalam Sistem Informasi Kesehatan Nasional (SIKN/SATUSEHAT) dengan ancaman sanksi administratif bertahap. Di sisi lain, volume pertukaran data eksternal RSD Sidawangi mencakup **lebih dari 20 titik integrasi** lintas klaster:
1. **Ekosistem Kemenkes & Kependudukan:** SATUSEHAT (HL7 FHIR R4 + KYC), SITB (krusial untuk TB-SO/TB-RO tanpa input ganda), SIRS v6 (RL 1–6), SIHA 2.1, SISRUTE, ASPAK, SPGDT/PSC 119, SKDR, MPDN, e-MESO BPOM, serta Dukcapil Kemendagri.
2. **Ekosistem JKN & Casemix:** BPJS Kesehatan (VClaim v2.0, Antrean Online/Mobile JKN Task ID 1–7 & 99, HFIS, Aplicares KRIS 12 kriteria, i-Care JKN, Apotek Online, Frista biometrik) serta E-Klaim (INA-CBGs dan transisi grouper iDRG).
3. **Ekosistem Pemprov Jawa Barat & Keabsahan Hukum:** BSrE BSSN API v2 (TTE & Segel Elektronik), SIPD-RI Kemendagri (keuangan BLUD), Bank BJB Host-to-Host (VA/QRIS/mutasi otomatis), E-Katalog LKPP v6 (INAPROC), serta kesiapan Jabar Digital Service (Sapawarga, Open Data Jabar, Regional HIE Pemprov Jabar).
4. **Ekosistem Perangkat Medis (IoMT, LIS, RIS/PACS):** Analyzer lab bidirectional via ASTM/HL7 v2.x (khususnya Cepheid GeneXpert TCM), modalitas radiologi/pulmonologi via DICOM/DICOMweb (X-Ray, CT-Scan, USG, Spirometri, Video Bronkoskopi, EKG), serta streaming bedside ICU via IEEE 11073 SDC.

Untuk menjaga ketahanan layanan klinis 24/7/365 serta keutuhan semantik data selama >10–25 tahun ke depan, seluruh integrasi wajib dikonsolidasikan melalui **Integration Hub / Enterprise Healthcare Service Bus (EHSB)** berbasis *event-driven*, **Transactional Outbox**, dan model *Canonical Data Repository* yang siap berevolusi dari FHIR R4 ke FHIR R5/ICD-11 serta arsitektur Hybrid openEHR + FHIR.

```text
+---------------------------------------------------------------------------------------------------+
|                             UOBK RSD SIDAWANGI CORE SIMRS & CDR (ON-PREM HA)                      |
|  [RME/EMR]  [LIS/RIS]  [Farmasi]  [Billing/Casemix]  [BLUD/ERP]  [Hybrid openEHR/FHIR CDR]       |
|       \         |          |             |               |                  /                     |
|        +--------+----------+-------------+---------------+-----------------+                      |
|                                          | (Atomic DB Commit + Outbox Table)                      |
+------------------------------------------|--------------------------------------------------------+
                                           v
+---------------------------------------------------------------------------------------------------+
|                       INTEGRATION HUB / ENTERPRISE HEALTHCARE SERVICE BUS (EHSB)                  |
|  [CDC / Outbox Poller] -> [Event Backbone: NATS JetStream / Kafka] -> [Canonical Transformer]     |
|  [Idempotency Store]   -> [Circuit Breaker + Backoff+Jitter]       -> [DLQ & Re-Sync Console]     |
|  [Token & Key Manager (Valkey + OpenBao)]  [Local Audit Trail (ATNA / WORM)]                      |
+---+--------------------+----------------------+-----------------------+-----------------------+---+
    |                    |                      |                       |                       |
    v                    v                      v                       v                       v
+-----------+   +-----------------+   +-------------------+   +-------------------+   +-------------+
| KLASTER 1 |   |    KLASTER 2    |   |     KLASTER 3     |   |     KLASTER 4     |   |  KLASTER 5  |
| SATUSEHAT |   | BPJS KESEHATAN  |   | KEMENKES & DUKCAPIL|  | PEMPROV JABAR/TTE |   | IoMT / ALKES|
| - FHIR R4 |   | - VClaim v2     |   | - SITB (TB-RO/TCM)|   | - BSrE BSSN v2    |   | - ASTM/HL7  |
| - OAuth2  |   | - Antrol 1-7/99 |   | - SIHA 2.1/SKDR   |   | - Bank BJB H2H    |   |   GeneXpert |
| - KYC/IHS |   | - Aplicares/KRIS|   | - SIRS v6/SISRUTE |   | - SIPD-RI BLUD    |   | - DICOMweb  |
| - R5 Ready|   | - iCare/Frista  |   | - ASPAK/MPDN/BPOM |   | - INAPROC v6      |   | - Bronko/   |
| - ICD-11  |   | - E-Klaim/iDRG  |   | - Dukcapil (VPN)  |   | - JDS/Reg. HIE    |   |   Spiro/EKG |
|           |   | - Apotek Online |   | - PSC 119/SPGDT   |   |                   |   | - 11073 SDC |
+-----------+   +-----------------+   +-------------------+   +-------------------+   +-------------+
 (DMZ Egress)      (DMZ Egress)        (DMZ / VPN Tunnel)     (DMZ / Local Esign)    (Isolated VLAN)
```

---

## 1. Arsitektur Integration Hub & Enterprise Healthcare Service Bus (EHSB)

### 1.1 Prinsip Dasar: Zero Data Loss & Non-Blocking Clinical Flow

Layanan klinis rumah sakit (pendaftaran IGD, resep farmasi, order lab TCM, tanda tangan resume) **tidak pernah boleh terhenti** akibat server eksternal (BPJS, SATUSEHAT, BSrE, SITB) mengalami latensi tinggi atau *downtime*. Oleh karena itu, Integration Hub menerapkan pemisahan ketat antara:
- **Synchronous Critical Path (Real-Time UI Needed):** Pemanggilan eksternal yang dibutuhkan seketika oleh pengguna (misal: cek eligibilitas peserta BPJS, penerbitan SEP, validasi NIK Dukcapil, QRIS Bank BJB, pengambilan token i-Care). Wajib dilindungi oleh *timeout* agresif (3–8 detik), *cache* sementara, *Circuit Breaker*, dan mekanisme *graceful fallback* (misal: antrean verifikasi tunda untuk pasien gawat darurat IGD).
- **Asynchronous Eventual Consistency Path (Store-and-Forward):** Pengiriman resource FHIR ke SATUSEHAT, pelaporan SITB, pembaruan Task ID Antrean Online, update bed Aplicares, sinkronisasi e-Klaim/iDRG, dan pengarsipan TTE BSrE batch. Seluruhnya wajib diproses secara asinkron tanpa menahan transaksi UI klinis.

### 1.2 Pola Ketahanan & Mekanisme Teknis Inti

#### A. Transactional Outbox Pattern (Anti-Dual-Write Failure)
Untuk mencegah skenario di mana data tersimpan di database SIMRS tetapi pesan gagal terkirim ke *message broker* (atau sebaliknya), Integration Hub melarang keras pola *dual-write* langsung dari service aplikasi ke broker/HTTP API eksternal.
- **Mekanisme:** Ketika transaksi klinis atau billing terjadi (misal: `encounter_finished` atau `genexpert_result_validated`), service inti menulis data domain dan menyisipkan baris event ke tabel `integration_outbox` **dalam satu transaksi database ACID PostgreSQL yang sama**.
- **Struktur Minimum Tabel `integration_outbox`:**
  - `id` (UUIDv7 — terurut berdasarkan waktu)
  - `aggregate_type` & `aggregate_id` (misal: `ENCOUNTER`, `LAB_TCM_RESULT`, `SEP_EVENT`)
  - `target_system` (`SATUSEHAT`, `BPJS_ANTROL`, `BPJS_APLICARES`, `SITB`, `BSRE`, `EKLAIM`)
  - `event_type` & `schema_version`
  - `idempotency_key` (unik per event & target)
  - `correlation_id` (W3C Trace ID dari request awal)
  - `payload` (`JSONB` canonical internal — bukan format eksternal spesifik agar tahan perubahan versi API)
  - `status` (`PENDING`, `PROCESSING`, `SUCCEEDED`, `FAILED_RETRYABLE`, `DLQ`)
  - `retry_count`, `next_retry_at`, `last_error_code`, `created_at`
- **Relay Worker:** *Outbox Poller* (berbasis `SELECT ... FOR UPDATE SKIP LOCKED`) atau *Change Data Capture* (Debezium pada PostgreSQL WAL) memindahkan event dari tabel outbox ke *Event Backbone* (NATS JetStream / Apache Kafka) dengan jaminan pengiriman *at-least-once*.

#### B. Async Message Queue & Isolasi Kanal (Bulkhead Pattern)
Setiap ekosistem eksternal memiliki karakteristik SLA dan *rate limit* berbeda. Oleh karena itu, antrean (*topic/subject*) harus dipisahkan per target dan per prioritas (*Bulkhead*):
- `hub.bpjs.antrol` (prioritas tinggi, sensitif urutan waktu Task ID 1 -> 7)
- `hub.bpjs.aplicares` (dapat di-coalesce / ambil state kamar terbaru jika menumpuk)
- `hub.satusehat.fhir` (mengikuti urutan graf ketergantungan resource: `Patient` -> `Encounter` -> `Condition` -> `Observation`/`MedicationRequest` -> `Composition`)
- `hub.kemenkes.sitb` (antrean spesifik terduga TB, hasil TCM GeneXpert, regimen TB-RO)
- `hub.bsre.signing` (antrean penandatanganan tunda/seal elektronik saat gangguan jaringan)

#### C. Idempotency Key & Mekanisme Deduplikasi
Karena *at-least-once delivery* berpotensi mengirim ulang pesan yang sama saat terjadi *network timeout* setelah server tujuan memproses data, setiap konektor eksternal wajib menerapkan strategi idempotensi:
1. **Local Idempotency Ledger:** Menyimpan tabel `integration_dispatch_log` yang mencatat pasangan `(target_system, idempotency_key, external_resource_id, request_hash, response_status)`.
2. **Idempotency di API Target:**
   - **SATUSEHAT (FHIR R4):** Menggunakan *Conditional Create* (`If-None-Exist: identifier=http://sys-ids.kemkes.go.id/encounter/<org_id>|<local_encounter_id>`) atau `PUT` dengan deterministic ID / Bundle `transaction` agar tidak tercipta *Encounter* atau *Condition* ganda.
   - **BPJS VClaim / Antrol / SITB:** Melakukan pengecekan state terlebih dahulu (misal: cek `kodebooking` antrean atau nomor registrasi SITB) sebelum memanggil operasi `insert/add` ulang setelah timeout.

#### D. Exponential Backoff + Full Jitter & Rate-Limit Control
Untuk mencegah *thundering herd problem* (ribuan retry menembak server BPJS/SATUSEHAT bersamaan saat server eksternal baru pulih):
- **Formula Backoff + Full Jitter:**
  $$\text{delay} = \text{random}(0, \min(\text{cap\_delay}, \text{base\_delay} \times 2^{\text{attempt}}))$$
  Misal: `base_delay = 5 detik`, `cap_delay = 3600 detik (1 jam)`.
- **Adaptive Rate Limiter:** Setiap adapter dilengkapi *Token Bucket* terdistribusi di Valkey/Redis agar mematuhi batas *requests per second* (RPS) gateway SATUSEHAT atau BPJS, sehingga terhindar dari blokir HTTP `429 Too Many Requests`.

#### E. Circuit Breaker (Pemutus Sirkuit Otomatis)
Setiap konektor eksternal dibungkus dalam *State Machine* Circuit Breaker independen:
- **CLOSED:** Lalu lintas normal. Mencatat metrik error (HTTP 5xx, connection timeout, gateway timeout) dalam jendela geser (misal: 60 detik).
- **OPEN:** Jika tingkat kegagalan > 50% (dari minimal 10 request) atau terjadi timeout beruntun (misal 5 kali dalam 30 detik), sirkuit terbuka selama masa *cooldown* (misal 60–120 detik). Request asinkron langsung ditahan di *delayed queue* tanpa membuang thread/socket, sedangkan request sinkron UI langsung menampilkan banner degradasi dan opsi *offline/graceful mode*.
- **HALF-OPEN:** Mengizinkan 1–3 *probe request* setelah masa *cooldown*. Jika sukses, kembali ke `CLOSED` dan menjalankan proses *drain/replay* antrean tertunda secara terkendali (*throttled drain*); jika gagal, kembali ke `OPEN`.

#### F. Dead Letter Queue (DLQ) & Klasifikasi Error
Kegagalan tidak semuanya boleh di-retry terus-menerus:
- **Transient Error (Auto-Retry):** HTTP `408`, `429`, `500`, `502`, `503`, `504`, `SocketTimeout`, `TLS Handshake Timeout`. Masuk antrean retry eksponensial.
- **Token/Auth Error (Refresh & Retry):** HTTP `401 Unauthorized` memicu invalidasi cache token secara atomik (*single-flight lock*) lalu retry 1 kali dengan token baru.
- **Semantic / Validation Error (Langsung ke DLQ):** HTTP `400 Bad Request`, `422 Unprocessable Entity` (contoh: kode KFA obat belum dipetakan, NIK pasien tidak valid di Dukcapil, Task ID 4 dikirim sebelum Task ID 3, diagnosis ICD-10 tidak spesifik). Pesan dipindahkan ke **Dead Letter Queue (DLQ)** dengan *error payload* lengkap agar segera ditindaklanjuti tanpa memblokir antrean pasien lain.

#### G. Correlation ID & Observabilitas End-to-End
Setiap interaksi (klik tombol di UI SIMRS, event mesin lab GeneXpert, atau pesan antrean) membangkitkan `X-Correlation-ID` (UUIDv7) dan mengikuti standar **W3C Trace Context** (`traceparent`). `Correlation ID` ini merambat melintasi modul RME -> PostgreSQL Outbox -> NATS/Kafka -> Adapter Bridging -> Log API Eksternal -> Audit Trail. Saat petugas Casemix melaporkan kegagalan klaim atau ketidaksinkronan SATUSEHAT pada satu nomor SEP/RM, tim IT dapat melacak jejak lengkapnya dalam hitungan detik di Grafana Tempo/Loki.

### 1.3 Dashboard Monitoring & Konsol Re-Sync Rekonsiliasi (IT & Casemix)

Untuk operasional harian UOBK RSD Sidawangi, Integration Hub wajib menyediakan **Dashboard Interoperabilitas Terpadu** dengan pembagian peran akses (RBAC):
1. **Layar Kesehatan Koneksi Real-Time (NOC / Tim IT):**
   - Indikator status Circuit Breaker (`CLOSED`/`OPEN`/`HALF-OPEN`) dan grafik latensi p50/p95/p99 untuk: SATUSEHAT Auth & FHIR, BPJS VClaim, Antrol, Aplicares, Frista, E-Klaim/iDRG, SITB, SIRS v6, BSrE BSSN, Dukcapil, Bank BJB H2H, serta status socket daemon alat lab (GeneXpert, Hematology, PACS).
   - Kedalaman antrean (*Queue Depth*), tingkat error per endpoint, dan umur pesan tertua di Outbox/DLQ.
2. **Konsol Rekonsiliasi & Re-Sync Operator (Casemix / RM / Petugas TB):**
   - **Panel Antrean DLQ Semantik:** Menampilkan error yang ramah dibaca manusia (misal: *"Pasien RM 004123: Obat 'Bedaquiline 100mg' belum memiliki mapping kode KFA SATUSEHAT"*, atau *"SEP 1011R001...: Task ID 3 belum terkirim ke BPJS Antrol"*). Operator dapat memperbaiki mapping master lalu menekan **Retry Single** atau **Bulk Replay** (dengan *rate throttling* otomatis agar tidak memicu HTTP 429).
   - **Mesin Rekonsiliasi Harian (Scheduled Cron Reconciliation Job):**
     - **Rekonsiliasi SATUSEHAT & Kepatuhan "No RME, No Claim":** Membandingkan jumlah kunjungan selesai di SIMRS vs jumlah `Encounter` berstatus `finished` + `Composition` yang memiliki `satusehat_id` setiap pukul 23:00 WIB; otomatis menjadwalkan pengiriman susulan bagi kunjungan yang terlewat. Sekaligus memantau kepatuhan **SEB 5 Lembaga (30 Juli 2026) *"No RME, No Claim"*** dan **SE Dirjen Kesehatan Lanjutan Kemenkes No. RS.01.04/D/8399/2026 (4 Desember 2026)**: pelacakan *timer* SLA kelengkapan pengisian RME oleh DPJP (**1x24 jam** RJ/IGD dan **2x24 jam** RI pasca-pulang), tingkat keberhasilan transmisi **6 modul utama + 10 resource SATUSEHAT wajib (100%)**, serta audit konsistensi **100% data E-Klaim <-> SATUSEHAT**.
     - **Rekonsiliasi BPJS Antrol & SEP:** Membandingkan data SEP terbit VClaim dengan laporan Antrol Task ID 1–7 untuk mencegah penalti indikator kepatuhan antrean online.
     - **Rekonsiliasi SITB (Klinik Pagoda TB):** Mencocokkan daftar pasien terdiagnosis TB & hasil TCM positif GeneXpert di LIS/RME terhadap ID registrasi SITB.

---

## 2. Bridging Wajib #1 — Ekosistem SATUSEHAT Kemenkes RI

### 2.1 Spesifikasi Platform, Autentikasi & Kesiapan FHIR R4 -> R5

Platform SATUSEHAT Kemenkes beroperasi menggunakan **HL7 FHIR Release 4 (R4)** dengan Profil Spesifik Indonesia (*ID Core*) dan namespace resmi:
- **Base URL Environment:**
  - *Sandbox / Development:* `https://api-satusehat-dev.dto.kemkes.go.id/fhir-r4/v1`
  - *Staging:* `https://api-satusehat-stg.dto.kemkes.go.id/fhir-r4/v1`
  - *Production:* `https://api-satusehat.kemkes.go.id/fhir-r4/v1`
  - *Auth Endpoint:* `/oauth2/v1/accesstoken?grant_type=client_credentials`
  - *KYC Endpoint:* `https://api-satusehat.kemkes.go.id/kyc/v1/generate-url`
- **Namespace & System URIs Resmi:**
  - Profil & Ekstensi: `https://fhir.kemkes.go.id/r4/StructureDefinition/<ProfileName>`
  - Sistem Identifier Nasional: `https://fhir.kemkes.go.id/id/nik`, `https://fhir.kemkes.go.id/id/ihs-number`, `http://sys-ids.kemkes.go.id/organization/<org_id>`, `http://sys-ids.kemkes.go.id/location/<org_id>`, `http://sys-ids.kemkes.go.id/encounter/<org_id>`, `http://sys-ids.kemkes.go.id/kfa`
  - Terminologi Kemenkes: `http://terminology.kemkes.go.id/CodeSystem/...`

#### Autentikasi OAuth 2.0 & Distributed Token Caching
Permintaan token menggunakan `POST /oauth2/v1/accesstoken?grant_type=client_credentials` dengan `Content-Type: application/x-www-form-urlencoded` (`client_id`, `client_secret`). Token berlaku selama **3.600 detik** (`expires_in: 3599`).
- **Arsitektur Token Cache:** Tidak boleh meminta token baru setiap transaksi karena akan diblokir (`HTTP 429`). Token disimpan terenkripsi di **Valkey/Redis** dengan TTL `3.300 detik` (margin aman 5 menit sebelum kedaluwarsa). Pembaruan token menggunakan mekanisme **Distributed Mutex / Single-Flight Lock** di Integration Hub sehingga hanya 1 worker yang melakukan refresh token saat hampir habis atau menerima `401`.

### 2.2 Verifikasi KYC & Manajemen IHS Number (Master Data Primer)

1. **Verifikasi KYC SATUSEHAT Mobile:**
   - Untuk menghubungkan rekam medis pasien dengan aplikasi **SATUSEHAT Mobile (SSM)**, pasien menghasilkan kode akses / QR atau memicu verifikasi melalui modul KYC (`POST /kyc/v1/generate-url` menggunakan kredensial aplikasi dan kunci publik resmi Kemenkes).
   - Petugas pendaftaran/rekam medis RSD Sidawangi mencocokkan NIK fisik KTP-el, nama lengkap, dan wajah pasien, lalu mengirimkan konfirmasi verifikasi sehingga pasien memperoleh akses aman terhadap riwayat medis dan hasil lab/radiologi pribadinya sesuai UU PDP & PMK 24/2022.
2. **Resolusi & Sinkronisasi IHS Number:**
   - **`Organization`:** Pemetaan hierarki unit struktural UOBK RSD Sidawangi di bawah Organization ID utama RS (Direktorat, Instalasi Gawat Darurat, Klinik Pagoda TB-MDR, Instalasi Rawat Inap, IBS/OK, Lab Mikrobiologi/TCM, Radiologi, Farmasi).
   - **`Location`:** Pemetaan hingga level ruang dan tempat tidur fisik (termasuk koordinat gedung, status ruang **Isolasi Tekanan Negatif**, klasifikasi ruang KRIS, poli klinik) menggunakan ekstensi `Location` ID Core.
   - **`Practitioner`:** Pencarian via NIK (`GET /Practitioner?identifier=https://fhir.kemkes.go.id/id/nik|<NIK_NAKES>`) saat proses kredensialing SDM/HRIS, memastikan dokter, perawat, apoteker, ATLM, dan radiografer memiliki `Practitioner/<IHS_Number>` sebelum bisa menjadi `performer`/`requester` pada payload FHIR.
   - **`Patient`:** Pencarian otomatis saat registrasi via NIK (`GET /Patient?identifier=https://fhir.kemkes.go.id/id/nik|<NIK_16_DIGIT>`), atau pencarian *NIK Ibu* untuk bayi baru lahir di VK/Perinatologi (`https://fhir.kemkes.go.id/id/nik-ibu`), serta mekanisme pendaftaran pasien baru (`POST /Patient`) atau pasien tidak dikenal di IGD dengan pembaruan profil saat identitas terkonfirmasi.

### 2.3 Pemetaan Lengkap FHIR R4 Resources di Indonesia (Dasar s.d. Lanjutan)

Pengiriman resource FHIR ke SATUSEHAT wajib menjaga **graf ketergantungan referensial** (parent resource harus memperoleh `satusehat_id` sebelum child resource dikirim, atau dibundel dalam `Bundle` bertipe `transaction` dengan UUID referensi internal `urn:uuid:...`):

| No | FHIR R4 Resource | Peran Klinis di SIMRS RSD Sidawangi | Dependensi Referensi Wajib | Standar Kode / Ekstensi Khas Indonesia |
| :--- | :--- | :--- | :--- | :--- |
| 1 | **`Patient`** | Master pasien (EMPI), termasuk bayi baru lahir & pasien tanpa NIK | - (Root Master) | `id/nik`, `id/nik-ibu`, `id/paspor`, ekstensi `administrativeCode` (kode wilayah Kemendagri Prov-Kab-Kec-Kel) |
| 2 | **`Practitioner`** | Master nakes (DPJP Paru, Dokter Jaga, Perawat, Apoteker, ATLM) | - (Root Master) | `id/nik`, `id/ihs-number`, terhubung ke status STR/SIP aktif |
| 3 | **`Organization`** | Struktur organisasi RSD Sidawangi hingga instalasi/KSM | `Organization` induk | `sys-ids.kemkes.go.id/organization/<org_id>`, tipe `dept` |
| 4 | **`Location`** | Gedung, Poli, Klinik Pagoda TB-RO, Kamar Isolasi Tekanan Negatif, Bed | `Organization` | `physicalType`, `serviceClass` (KRIS/ICU/Isolasi), `administrativeCode` |
| 5 | **`EpisodeOfCare`** | Pelacakan program perawatan longitudinal (khususnya **Program TB-SO / TB-RO 6–24 bulan** & HIV) | `Patient`, `Organization`, `Practitioner` | `type`: TB/HIV, `status`: `active`/`finished`, mengikat banyak `Encounter` selama berbulan-bulan |
| 6 | **`Encounter`** | Kunjungan RJ, IGD, RI (status lifecycle `arrived` -> `in-progress` -> `finished`) | `Patient`, `Practitioner`, `Location`, `Organization`, (`EpisodeOfCare`) | `class`: `AMB`/`IMP`/`EMER`, `diagnosis.condition` (primer/sekunder), `period` UTC+07:00 |
| 7 | **`Condition`** | Keluhan utama, diagnosis masuk, diagnosis kerja, diagnosis primer & sekunder pulang | `Patient`, `Encounter` | `clinicalStatus`, `verificationStatus`, **SNOMED-CT** (keluhan), **ICD-10** (diagnosis) |
| 8 | **`Observation`** | TTV (TD, Nadi, RR, Suhu, SpO2), hasil Lab (Darah, BTA, **TCM GeneXpert**, AGD), nilai Spirometri | `Patient`, `Encounter`, (`Specimen`, `Practitioner`) | **LOINC** untuk kode tes, **UCUM** untuk satuan, **SNOMED-CT** untuk interpretasi/organisme |
| 9 | **`Procedure`** | Tindakan medis/bedah (Bronkoskopi, Intubasi, Pemasangan WSD, Nebulisasi, Operasi) | `Patient`, `Encounter`, `Practitioner` | **ICD-9-CM** & **SNOMED-CT** (`code`, `bodySite`) |
| 10 | **`ServiceRequest`** | Order pemeriksaan penunjang (Order Lab TCM, Radiologi Thorax, Konsul Spesialis) | `Patient`, `Encounter`, `Practitioner` | **LOINC** / **SNOMED-CT**, `intent`: `order`, `reasonCode` |
| 11 | **`Specimen`** | Sampel biologis (Sputum pagi/sewaktu TB, darah vena/arteri AGD, cairan pleura, bilasan bronkus) | `Patient`, `ServiceRequest` | `sys-ids.kemkes.go.id/specimen/<org_id>`, **SNOMED-CT** tipe spesimen (`119334006` Sputum) |
| 12 | **`DiagnosticReport`** | Laporan diagnostik tervalidasi (Hasil Panel Lab, Ekspertise Radiologi Thorax, Laporan Bronkoskopi/Spirometri) | `Patient`, `Encounter`, `Observation`, `ImagingStudy`, `Practitioner` | **LOINC**, `conclusion` (ekspertise radiolog/dokter paru), `presentedForm` (PDF base64/link) |
| 13 | **`ImagingStudy`** | Metadata pemeriksaan pencitraan (X-Ray Thorax, CT Thorax, USG, Video Bronkoskopi) | `Patient`, `Encounter`, `ServiceRequest` | DICOM `StudyInstanceUID`, `Modality` (`DX`/`CT`/`US`/`ES`), `NumberOfSeries` |
| 14 | **`Medication`** | Katalog identitas obat (non-racikan, racikan, OAT TB-RO) yang disiapkan untuk pasien | - / `Organization` | **KFA** (`http://sys-ids.kemkes.go.id/kfa`), Ekstensi **`MedicationType`** (`NC`, `EP`, `SD`) |
| 15 | **`MedicationRequest`** | Peresepan elektronik (CPOE/e-Resep) dokter | `Patient`, `Encounter`, `Practitioner`, `Medication` | **KFA**, `dosageInstruction` (**UCUM** + **SNOMED-CT** rute/frekuensi) |
| 16 | **`MedicationDispense`** | Penyerahan obat dari depo farmasi (termasuk telaah 7 Benar & dispensing UDD/ODD) | `Patient`, `Encounter`, `MedicationRequest`, `Medication`, `Location` | **KFA**, `quantity` (**UCUM**), `whenHandedOver` |
| 17 | **`MedicationAdministration`** | Bukti aktual pemberian/minum obat (BCMA bedside perawat di IGD/RI/ICU & **DOT OAT Klinik Pagoda**) | `Patient`, `Encounter`, `MedicationRequest`, `Medication`, `Practitioner` | **KFA**, `effectiveDateTime`, `status`: `completed`/`not-done` (untuk audit kepatuhan OAT) |
| 18 | **`AllergyIntolerance`** | Riwayat alergi obat (misal alergi OAT/antibiotik), makanan, dan reaksi simpang | `Patient`, `Encounter`, `Practitioner` | **SNOMED-CT** / **KFA**, `criticality`: `low`/`high`, `reaction.manifestation` |
| 19 | **`CarePlan`** | Rencana asuhan multidisiplin, Clinical Pathway, & rencana terapi TB-RO (regimen BPaL/BPaLM) | `Patient`, `Encounter`, `Condition`, `Practitioner` | `intent`: `plan`/`order`, `activity` |
| 20 | **`QuestionnaireResponse`** | Form terstruktur skrining (Skrining TB, Gizi MST, Risiko Jatuh Morse/Humpty Dumpty, Pengkajian Awal) | `Patient`, `Encounter`, `Practitioner` | Terikat ke `Questionnaire` kanonik Kemenkes / internal RS |
| 21 | **`Consent`** | Persetujuan umum (General Consent), Informed Consent tindakan (Bronkoskopi/OK), & izin berbagi data RME/UU PDP | `Patient`, `Organization` | `scope`: `patient-privacy`/`treatment`, `provision.type`: `permit`/`deny` |
| 22 | **`Composition`** | Dokumen terstruktur **Resume Medis Pulang / Rawat Jalan** yang membundel ringkasan klinis sah | `Patient`, `Encounter`, `Practitioner`, `Condition`, `MedicationRequest`, `DiagnosticReport`, `Procedure` | **LOINC** `18842-5` (*Discharge summary*), terikat dengan penandaan TTE BSrE / validasi DPJP |

### 2.4 Pemetaan Terminologi Klinis Wajib & Referensi Khusus Paru/RSD Sidawangi

Untuk menjamin validasi *strict* di SATUSEHAT tanpa penolakan `422`, SIMRS wajib membangun **Central Terminology Server** internal (atau skema pemetaan sinkron di PostgreSQL + search index) yang menghubungkan kode lokal dengan 6 standar terminologi berikut:

1. **ICD-10 (WHO 2010 / Kemenkes RI):** Diagnosis utama dan sekunder (`Condition.code`), misal `A15.0` (*Tuberculosis of lung, confirmed by sputum microscopy*), `U84.3` / kode TB Resistan Obat sesuai pedoman koding Kemenkes.
2. **ICD-9-CM:** Prosedur medis dan tindakan (`Procedure.code`), misal `33.24` (*Closed bronchial biopsy* / Bronkoskopi), `89.37` (*Vital capacity determination* / Spirometri), `96.71`/`96.72` (Ventilasi mekanik).
3. **SNOMED-CT:** Keluhan utama, gejala klinis, lokasi anatomi (`bodySite`), jenis spesimen, temuan mikroorganisme, dan reaksi alergi.
   - *Contoh Khusus Paru/TB:* Spesimen sputum (`119334006`), *Mycobacterium tuberculosis* terdeteksi (`46628003`), Resistan Rifampisin (`424424003`), Sensitif Rifampisin (`394982007`).
4. **LOINC (Logical Observation Identifiers Names and Codes):** Kode tes lab, panel vital sign, dan tipe dokumen `Composition`.
   - *Tabel Referensi LOINC Kritis RSD Sidawangi:*
     - Tekanan Darah Panel: `85354-9` (`8480-6` Sistolik, `8462-4` Diastolik)
     - Nadi (`8867-4`), Laju Napas / RR (`9279-1`), Suhu Tubuh (`8310-5`), Saturasi Oksigen $\text{SpO}_2$ (`59408-5`)
     - Panel GeneXpert MTB/RIF (TCM TB): `89371-9` (*MTB complex DNA and rpoB RIF resistance mutation panel*)
     - Deteksi DNA MTB Sputum NAA: `7805-7`
     - Identifikasi Mutasi *rpoB* (Resistensi Rifampisin): `33634-7`
     - Resume Medis Pulang (`Composition.type`): `18842-5`
5. **KFA (Kamus Farmasi dan Alat Kesehatan):** Kode unik produk farmasi (KFA Virtual/Aktual) untuk seluruh obat OAT, bronkodilator inhalasi, antibiotik ICU, hingga BMHP/alkes (`http://sys-ids.kemkes.go.id/kfa`). Wajib menyertakan ekstensi `MedicationType`: `NC` (Non-Compound/Non-racikan), `EP` (Compound/Racikan), atau `SD` (*Da tales doses* / d.t.d).
6. **UCUM (Unified Code for Units of Measure):** Satuan terukur yang *case-sensitive* (`http://unitsofmeasure.org`), misal: `mm[Hg]`, `/min`, `Cel`, `%`, `mg`, `mL`, `L/min`, `10*3/uL`.

### 2.5 Strategi Transisi Masa Depan: FHIR R4 -> FHIR R5 & Migrasi ICD-10 -> ICD-11

Dalam horizon 10 tahun (2026–2036+), Kemenkes dan ekosistem kesehatan global akan bermigrasi dari **FHIR R4** menuju **FHIR R5** (dan seterusnya) serta dari **ICD-10** menuju **ICD-11**:
1. **Strategi Migrasi FHIR R4 -> R5 (Version-Agnostic Adapter Layer):**
   - **Perubahan Pemecah Kompatibilitas (*Breaking Changes*) di R5:**
     - `Subscription` monolitik R4 dirombak total menjadi **`SubscriptionTopic`** + `Subscription` + `SubscriptionStatus` pada R5 (atau menggunakan *Subscriptions R5 Backport IG* di R4).
     - `Encounter` mengalami perombakan mendalam pada struktur `status`, `class`, serta riwayat `location` dan `participant`.
     - `MedicationRequest` menyatukan `reasonCode` dan `reasonReference` menjadi elemen polimorfik `reason`.
     - `DiagnosticReport` mengubah `conclusion` dari `string` menjadi `markdown`, memperluas target `subject`, dan mengganti `imagingStudy` menjadi `study`/`supportingInfo`.
   - **Solusi Arsitektur di Integration Hub:** Modul klinis RME **tidak boleh menyimpan payload mentah FHIR R4 sebagai skema database utamanya**. Database internal menyimpan *Canonical Clinical Model* (atau openEHR archetypes), dan modul *SATUSEHAT Adapter* bertugas merender payload R4 saat ini. Ketika Kemenkes membuka endpoint `/fhir-r5/v1`, cukup menambahkan **Adapter R5 / HL7 Cross-Version `StructureMap`** di Integration Hub tanpa menyentuh tabel inti RME.
2. **Strategi Migrasi ICD-10 -> ICD-11 (Dual-Coding & WHO ICD-11 API):**
   - Karena pembiayaan BPJS (INA-CBG/iDRG) dan pelaporan historis masih bergantung pada ICD-10 sementara ICD-11 membawa struktur *digital-first* berbasis *Foundation Component*, URI unik, serta *post-coordination* (penggabungan kode diagnosis dengan keparahan, etiologi, dan *laterality*), SIMRS wajib menerapkan **Dual-Coding Engine**:
     - Integrasi **WHO ICD-11 REST/FHIR API** (disediakan kontainer lokal/on-prem WHO ICD-11 API Docker image agar latensi sub-10ms dan tetap jalan saat internet mati!) ke dalam modul *Clinical Coding*.
     - Tabel transaksi diagnosis menyimpan dua kolom paralel: `icd10_code` (wajib saat ini untuk BPJS/SIRS/SATUSEHAT R4) dan `icd11_uri` + `icd11_postcoordinated_code` (dipetakan otomatis menggunakan *WHO ICD-10 <-> ICD-11 Crosswalk Mapping Table* dengan verifikasi koder/DPJP).
     - Hal ini menjamin data epidemiologi penyakit paru 2026–2036+ tetap komparabel secara longitudinal lintas dekade.

---

## 3. Bridging Wajib #2 — Ekosistem BPJS Kesehatan & Casemix Lengkap

### 3.1 Matriks Layanan Bridging BPJS Kesehatan & E-Klaim/iDRG

Seluruh transaksi bridging BPJS Kesehatan pada FKRTL (Rumah Sakit) harus dikelola terpusat oleh Integration Hub untuk menghindari konflik *timestamp*, kebocoran kredensial, dan inkonsistensi antar-modul:

| Modul Bridging | Fungsi & Cakupan Layanan di RSD Sidawangi | Endpoint / Mekanisme Teknis Utama | Mode Eksekusi & Aturan Bisnis |
| :--- | :--- | :--- | :--- |
| **VClaim v2.0** | Verifikasi kepesertaan (NIK/No. Kartu), Penerbitan/Update/Hapus SEP (IGD, RJ, RI, Post-Ranap), Rujukan Faskes 1/RS, SPRI & Surat Kontrol, PRB, LPK, Monitoring Klaim & Jasa Raharja. | REST API VClaim v2 (`/Peserta/...`, `/SEP/2.0/insert`, `/RencanaKontrol/...`, `/SPRI/...`, `/monitoring/...`) | **Sinkron** untuk cek peserta & cetak SEP (dengan fallback antrean SEP tunda max 3x24 jam untuk IGD); **Asinkron** untuk LPK & tarik data monitoring klaim harian. |
| **Antrean Online (Antrol v2.0) & HFIS** | Sinkronisasi jadwal praktik dokter (HFIS), pendaftaran antrean Mobile JKN & APM (`antrean/add`), jadwal operasi (`jadwaloperasi`), pembaruan waktu tunggu (**Task ID 1–7 & 99**), dan dashboard SLA. | `/jadwaldokter/...`, `/antrean/add`, `/antrean/updatewaktu`, `/antrean/batal`, `/antrean/operasi/...`, `/dashboard/waktutunggu/...` | **Event-Driven Asinkron Berurut (FIFO per `kodebooking`)**: Transisi UI pendaftaran, panggil poli, selesai poli, resep farmasi, penyerahan obat wajib memicu Task ID secara berurut tanpa lompat. |
| **Aplicares** | Publikasi real-time ketersediaan tempat tidur rawat inap, ICU, dan **Isolasi Tekanan Negatif TB-MDR**, selaras **12 Kriteria KRIS (Perpres 59/2024)**. | `/rest/bed/create`, `/rest/bed/update`, `/rest/bed/delete`, `/rest/bed/read` | **Event-Driven dari Modul ADT/Bed Management**: Setiap pasien masuk/pindah/pulang/isolasi/cleaning selesai -> debouncing 30 detik -> kirim state kapasitas & sisa bed terbaru. |
| **i-Care JKN** | Menampilkan riwayat pelayanan kesehatan peserta JKN selama 1 tahun terakhir (kunjungan FKTP/FKRTL, diagnosis, tindakan, obat) kepada DPJP. | `/api/pcare/validate` / `/api/rs/validate` (mengembalikan URL web-view terautentikasi sementara) | **On-Demand Sinkron** dari tombol *"Riwayat i-Care JKN"* di dalam panel RME dokter (wajib mencatat audit trail akses DPJP). |
| **Apotek Online BPJS** | Validasi eligibilitas & penjaminan resep obat kronis/PRB/kemoterapi/khusus, kirim daftar obat racikan & non-racikan, serta monitoring klaim obat. | REST API Apotek Online BPJS (SEP Apotek, `/obat/nonracikan/v3/insert`, `/obat/racikan/v3/insert`, `/pelayanan/obat/hapus`) | **Asinkron / Semi-Sinkron** pasca-telaah & penyerahan obat di Depo Farmasi (terpisah dari paket tarif dasar bila masuk skema klaim obat terpisah). |
| **Frista & Biometrik** | Validasi identitas wajah (*Face Recognition*) dan Sidik Jari (*Fingerprint*) peserta JKN saat registrasi di APM/loket untuk mencegah *fraud* (kartu dipinjam/pasien fiktif). | Integrasi SDK/Local Agent **Frista** (terkoneksi BPJS & Dukcapil) + USB Fingerprint/Webcam di APM & Loket | **Sinkron di Loket/APM**; wajib menyediakan *exception workflow* resmi di SIMRS (misal pasien IGD tak sadar, balita, atau pasien TB-RO memakai masker respirator/kondisi wajah lemah -> mekanisme pengajuan persetujuan/surat keterangan DPJP ke BPJS). |
| **E-Klaim (INA-CBGs & Grouper iDRG)** | Pengiriman resume klaim, koding ICD-10/ICD-9-CM, eksekusi grouper tarif paket JKN (INA-CBGs eksisting dan skema baru **iDRG**), validasi konsistensi **"No RME, No Claim"**, finalisasi & kirim klaim. | Web Service JSON RPC Lokal/Server E-Klaim (`new_claim`, `set_claim_data`, `grouper`, `claim_final`, `send_claim_individual`) | **Asinkron Triggered by Casemix / Pre-Grouper Real-Time**: Mendukung mode **Dual-Running** (INA-CBG + simulasi iDRG) serta wajib lolos *Pre-Claim Gate* kesesuaian 100% E-Klaim <-> SATUSEHAT & SLA RME (SE Dirjen Keslan RS.01.04/D/8399/2026). |

### 3.2 Detail Sekuens Task ID 1–7 & 99 Antrean Online BPJS (Antrol)

Kegagalan mengirim atau terbaliknya urutan stempel waktu (`timestamp` milidetik) Task ID akan menurunkan skor kepatuhan integrasi RS pada Dashboard BPJS. SIMRS dan Integration Hub wajib mengunci urutan logika state machine berikut:
1. **Task ID 1 (Mulai Tunggu Admisi):** Saat pasien mengambil nomor antrean pendaftaran (via Mobile JKN, APM/Kiosk di lobi RS, atau WhatsApp/Sapawarga). *(Catatan: Pasien Mobile JKN yang sudah check-in langsung sesuai aturan terbaru tetap dicatat titik awal kedatangannya).*
2. **Task ID 2 (Mulai Dilayani Admisi):** Saat petugas loket memanggil antrean atau pasien melakukan *scan* validasi biometrik (Frista/Fingerprint) di APM.
3. **Task ID 3 (Selesai Admisi / Mulai Tunggu Poli):** Saat pendaftaran & pembuatan SEP selesai dan pasien diarahkan menunggu di ruang tunggu poliklinik (atau klinik Pagoda). **Aturan ketat:** `Task 3 >= Task 2 >= Task 1`.
4. **Task ID 4 (Mulai Dilayani Poli):** Saat perawat melakukan asesmen awal/panggil ke ruang periksa atau dokter membuka status `in-progress` pada antrean poli.
5. **Task ID 5 (Selesai Dilayani Poli / Mulai Menuju Farmasi):** Saat dokter menyelesaikan pemeriksaan dan menekan *"Selesai Konsultasi"* (atau mengirim e-Resep).
6. **Task ID 6 (Mulai Dilayani Farmasi):** Saat e-Resep masuk ke sistem farmasi dan mulai diproses/diracik oleh apoteker/TTK. *(Catatan: Untuk kunjungan tanpa resep obat, Task 6 dan 7 tidak dikirim, proses selesai di Task 5).*
7. **Task ID 7 (Selesai Layanan Farmasi):** Saat obat diserahkan kepada pasien (konfirmasi serah terima/konseling obat di loket farmasi).
8. **Task ID 99 (Batal Antrean):** Dikirim jika pasien membatalkan kunjungan atau tidak hadir (*no-show*) hingga batas waktu poli tutup.

**Jaminan Integritas di Integration Hub:** Worker Antrol menggunakan *per-booking ordered queue* dan mekanisme *timestamp monotonicity guard* (jika ada perbedaan jam lokal beberapa milidetik antar PC poli dan server, hub menggunakan *Server NTP Time* terpusat bukan jam lokal browser!).

### 3.3 Keselarasan Aplicares dengan KRIS 12 Kriteria (Perpres 59/2024) & Isolasi TB-MDR

Berdasarkan **Perpres No. 59 Tahun 2024**, ruang rawat inap non-intensif wajib memenuhi **12 Kriteria KRIS** (antara lain: kepadatan maksimal 4 tempat tidur per kamar dengan jarak minimal 1,5 meter, suhu ruangan 20–26°C, pemisahan berdasarkan jenis kelamin/usia/jenis penyakit infeksi vs non-infeksi, tirai privasi, kamar mandi dalam ramah disabilitas, dan outlet oksigen per bed).
- **Implikasi pada Bridging Aplicares:** Master `Location/Bed` di SIMRS harus memisahkan atribut **Kelas KRIS Standar**, **ICU/HCU/NICU/PICU**, serta **Ruang Isolasi Tekanan Negatif (Airborne/TB-MDR)** secara eksplisit. Ketika sensor/status di modul Bed Management mencatat bed dalam kondisi *Occupied*, *Cleaning/Sterilisasi UV*, atau *Maintenance HVAC Tekanan Negatif*, Integration Hub otomatis memotong kuota `tersedia` di Aplicares agar pasien rujukan SISRUTE/BPJS tidak diarahkan ke kamar isolasi yang sedang tidak layak huni.

### 3.4 Keamanan Kriptografi API BPJS & Bridging E-Klaim / iDRG

#### A. Header Autentikasi API BPJS Kesehatan (VClaim, Antrol, Aplicares, i-Care, Apotek Online)
Setiap request HTTP menuju Gateway BPJS wajib menyertakan 4 header keamanan dinamis:
- `X-cons-id`: Consumer ID resmi RSD Sidawangi dari BPJS Kesehatan.
- `X-timestamp`: Waktu saat request dibuat dalam detik **Unix Epoch UTC** (`Math.floor(Date.now() / 1000)`). Server wajib disinkronkan via NTP Stratum 1/2 agar *clock drift* tidak melebihi batas toleransi server BPJS.
- `X-signature`:
  $$\text{signature} = \text{Base64}\Big(\text{HMAC-SHA256}\big(\text{key} = \text{secret\_key},\ \text{message} = \text{cons\_id} + \text{"\&"} + \text{timestamp}\big)\Big)$$
- `user_key`: Kunci akses spesifik masing-masing layanan (User Key VClaim berbeda dengan User Key Antrean Online dan Apotek Online).

#### B. Pipeline Dekripsi Response API BPJS (AES-256-CBC + LZ-String)
Pada API BPJS v2.0, properti `response` dalam JSON balikan tidak berupa plaintext, melainkan *ciphertext* terkompresi. Adapter BPJS di Integration Hub mengeksekusi pipeline dekripsi berurutan berikut:
```text
[Raw JSON Response BPJS] -> Ambil field "response" (Base64 Ciphertext)
         |
         v
[1. Key & IV Derivation]
    key_material = cons_id + secret_key + timestamp_request (string concatenation!)
    sha256_hash  = SHA-256(key_material) -> 32 byte raw binary key
    iv           = 16 byte pertama dari sha256_hash
         |
         v
[2. AES-256-CBC Decryption]
    decrypted_str = AES_256_CBC_Decrypt(Base64Decode(ciphertext), key=sha256_hash, iv=iv, PKCS7)
         |
         v
[3. LZ-String Decompression]
    json_string   = LZString.decompressFromEncodedURIComponent(decrypted_str)
         |
         v
[4. Parse JSON & Validasi Skema] -> Kembalikan ke Canonical Handler
```
*Catatan Penting:* Nilai `timestamp` yang digunakan pada tahap Key Derivation **harus persis sama** dengan nilai header `X-timestamp` yang dikirim pada request tersebut.

#### C. Full Bridging Web Service E-Klaim v5.10+ / v6.x Dual-Running (`iDRG` & `INA-CBG`)
Transisi pembiayaan JKN bergerak dari **INA-CBG** menuju **iDRG (*Indonesian Diagnosis Related Groups*)** yang memiliki struktur kode 7 digit numerik (`MDC–DC–PTD–CL`, berjenjang **5 Complexity Level: 0 s.d. 4** berbasis CC/MCC) dan mewajibkan arsitektur **Dual-Running** selama masa transisi regulasi 2026+ (SE Menkes HK.02.02/MENKES/936/2025 & KMK HK.01.07/MENKES/177/2026).

##### 1. Siklus Lengkap & Urutan Method API Web Service E-Klaim (JSON RPC)
Integration Hub (`interop-hub`) mengelola seluruh *state machine* bridging ke server lokal E-Klaim NCC sesuai urutan baku berikut:
```text
[1. Inisialisasi & Koding Katalog]
    new_claim -> set_claim_data (16 komponen inti tarif_rs + obat_kronis/obat_kemoterapi & indikator klinis kritis)
    search_diagnosis_inagrouper / search_procedures_inagrouper (autocomplete ICD-10-IM & ICD-9-CM-IM)
         |
         v
[2. Jalur Grouping iDRG (Tahap 1 & 2)]
    idrg_diagnosa_set / idrg_diagnosa_get (separator "#")
    idrg_procedure_set / idrg_procedure_get (separator "#" & multiplicity "+N", mis. "81.51#86.28+2")
    idrg_grouper (Stage 1) ---> Jika ada topup_options: idrg_grouper (Stage 2 dg topup_codes "#")
    idrg_grouper_final (terblokir bila MDC 36 / ungroupable; buka lagi via idrg_grouper_reedit)
         |
         v
[3. Sinkronisasi Dual-Running iDRG -> INA-CBG]
    idrg_to_inacbg_import (konversi otomatis koding iDRG ke modul INA-CBG anti-input-ganda)
         |
         v
[4. Jalur Grouping INA-CBG (Stage 1 & Stage 2 Special CMG)]
    inacbg_diagnosa_set / inacbg_diagnosa_get
    inacbg_procedure_set / inacbg_procedure_get
    inacbg_grouper_stage1 ---> Jika ada special_cmg_option: inacbg_grouper_stage2
    inacbg_grouper_final (buka kembali via inacbg_grouper_reedit bila ada revisi koding)
         |
         v
[5. Pre-Claim Gate, Finalisasi & Pelacakan]
    [Gate "No RME, No Claim" (SEB 5 Lembaga & SE Keslan RS.01.04/D/8399/2026)]
         |
         v
    claim_final (buka kembali: reedit_claim) -> send_claim_individual / send_claim
    get_claim_status (pantau kdStatusSep) | claim_print (PDF Base64) | delete_claim (wajib coder_nik)
```

##### 2. Keamanan Payload, Field Klinis Kritis & Validasi Respons Grouper
- **Keamanan Payload E-Klaim JSON RPC:** Seluruh request & response antara `interop-hub` dan server E-Klaim NCC dienkripsi menggunakan **AES-256-CBC** dengan kunci simetris 256-bit (64 karakter hex dari Kemenkes, disimpan aman di **OpenBao KMS**) dan dilengkapi **10 byte pertama HMAC-SHA256** sebagai *Message Authentication Code* (format Base64 dari `signature_10B || iv_16B || ciphertext`) guna mencegah serangan *padding oracle* dan manipulasi data klaim.
- **Field Klinis Kritis pada `set_claim_data`:**
  1. **`tarif_rs` (16 Komponen Inti + Sub-komponen Obat Khusus = 18 Field JSON):** Pemetaan akurat ke `prosedur_non_bedah`, `prosedur_bedah`, `konsultasi`, `tenaga_ahli`, `keperawatan`, `penunjang`, `radiologi`, `laboratorium`, `pelayanan_darah`, `rehabilitasi`, `kamar`, `rawat_intensif`, `obat`, `obat_kronis`, `obat_kemoterapi`, `alkes`, `bmhp`, dan `sewa_alat` (nilai integer `0` bila tidak ada) sesuai skema JSON E-Klaim terbaru.
  2. **Indikator Keparahan & Ruang Intensif:** `icu_indikator` (`"1"`/`"0"`), `icu_los` (lama rawat ICU dalam hari), `ventilator_hour` (akumulasi tepat jam ventilator dari Flowsheet ICU untuk membedakan kode `96.71` vs `96.72`), `sistole` & `diastole`, `birth_weight` (gram untuk neonatus atau `"0"`), serta `discharge_status` (`1` APD, `2` Dirujuk, `3` APS, `4` Meninggal, `5` Lain-lain).
  3. **Indikator Naik Kelas:** `upgrade_class_ind`, `upgrade_class_class`, `upgrade_class_los`, serta `add_payment_pct` (selaras batas maks. 75% tarif kelas 1 pada PMK 3/2023 dan blokir PBI/Kelas 3).
- **Penanganan Atribut Validasi Kode & Grouper:**
  - **`validcode` (`"1"`/`"0"`):** Menolak atau mengarahkan ke DLQ/Casemix jika kode tidak valid (*non-billable/header code*).
  - **`accpdx` (*Acceptable Principal Diagnosis* — `"Y"`/`"N"`):** Mencegah penempatan kode yang dilarang menjadi diagnosis utama (seperti kode *manifestation/asterisk* atau kode gejala non-spesifik tertentu).
  - **`multiplicity` (`+N`):** Mendukung pengali prosedur berulang pada string `idrg_procedure_set` (misal `"86.28+2"`).
  - **`topup_codes` (`#`):** Ekstraksi `topup_options` dari respons `idrg_grouper` Stage 1 dan pengiriman pilihan kode top-up/prosthesis/implan dipisah `#` pada Stage 2.
- **Gate Kepatuhan "No RME, No Claim" (SEB 5 Lembaga 30 Juli 2026 & SE Dirjen Keslan No. RS.01.04/D/8399/2026):** Sebelum Integration Hub mengeksekusi `claim_final` / `send_claim_individual`, adapter E-Klaim wajib memverifikasi silang ke `integration_dispatch_log` bahwa: (a) RME telah dilengkapi sesuai SLA (**1x24 jam** RJ/IGD dan **2x24 jam** RI pasca-pulang), (b) transmisi 6 modul utama & 10 resource wajib ke **SATUSEHAT** berstatus `SUCCEEDED`, dan (c) terdapat **konsistensi 100%** antara data E-Klaim (`SEP`, diagnosis ICD-10, prosedur ICD-9-CM, identitas DPJP/IHS, tanggal masuk/pulang) dan payload yang telah terkirim ke SATUSEHAT.

##### 3. Pola *Shadow / Preview Simulation Bridge* untuk *Concurrent Coding* (`H+1 / H+3 / H+5`)
Untuk mendukung fitur *Concurrent Coding* dan KMKB (*Live Cost-vs-Tariff*) di dokumen `08` dan `10` saat pasien **masih aktif dirawat** tanpa mengotori status klaim resmi atau memicu `claim_final` dini:
1. **Isolated Async Preview Worker:** Perubahan fakta klinis signifikan (AGD gagal napas, akumulasi `ventilator_hour >= 96`, hasil PA `C78.2`, perubahan diagnosis kerja CPPT, atau jadwal kronologis `H+1`, `H+3`, `H+5`) memicu event ke NATS JetStream dengan prioritas rendah (*background lane*) dan *rate-limit* ketat agar tidak mengganggu trafik SEP/klaim pulang.
2. **State Guard & Distributed Lock per SEP:** Sebelum mengirim simulasi (`set_claim_data` -> `idrg_grouper` -> `idrg_to_inacbg_import` -> `inacbg_grouper_stage1/stage2`), worker memperoleh *distributed lock* per `nomor_sep` di Valkey dan memastikan status episode di SIMRS masih `ACTIVE_INPATIENT_PREVIEW`. Bila klaim sudah pernah di-finalisasi sementara di E-Klaim saat revisi koding berjalan, worker dilarang menyentuh klaim aktif tanpa aksi eksplisit koder (`idrg_grouper_reedit` / `inacbg_grouper_reedit` / `reedit_claim`).
3. **Zero-Finalization & Snapshot Persistence:** Worker simulasi **dilarang keras** memanggil `claim_final` atau `send_claim_individual`. Hasil keluaran grouper ganda (kode DRG/CBG, *Complexity Level*, *total_cost_weight*, `topup_options`, selisih tarif terhadap billing/ABC cost) disimpan sebagai baris imutabel baru di `casemix.dual_grouping_snapshots` (`snapshot_type = 'CONCURRENT_PREVIEW'`) untuk ditampilkan pada layar *Dual-Pane Workbench* koder dan *Traffic Light EWS* TKMKB.

---

## 4. Bridging Pelaporan Kemenkes, Program Prioritas & Dukcapil

### 4.1 SITB (Sistem Informasi Tuberkulosis) — Integrasi Kritis Klinik Pagoda TB-MDR/TB-RO

UOBK RSD Sidawangi sebagai pusat rujukan paru dan TB-MDR/TB-RO tidak boleh membiarkan perawat dan dokter Klinik Pagoda melakukan *input ganda* antara RME SIMRS dan portal `sitb.id`. Integration Hub wajib mengimplementasikan **Alur Single Input TB Terpadu** yang menyalurkan satu kali pencatatan klinis secara paralel ke **SITB Web Service** (`sirs.yankes.kemkes.go.id/sirsservice/sitb/sitb` & staging `sitbtraining/sitb` menggunakan kredensial `ID Kode RS` + `Key API`) dan **SATUSEHAT TB Use Case**:

```text
[1. Skrining Terduga TB (IGD/Poli)]
   Input gejala, faktor risiko DM/HIV -> SIMRS simpan & trigger Outbox
   --> Hub kirim ke SITB (modul: tb_terduga) -> Dapat `id_tb_06` / ID Terduga SITB
   --> Hub kirim ke SATUSEHAT (`Encounter` + `Condition` suspek + `QuestionnaireResponse`)
         |
         v
[2. Order & Hasil TCM GeneXpert (LIS Bidirectional)]
   Order Lab TCM dari RME -> Mesin Cepheid GeneXpert via ASTM/HL7 -> Hasil masuk LIS & RME
   --> Hub otomatis kirim ke SITB (`hasil_tcm` terikat `id_tb_06`: MTB, Rif Resistance, tgl hasil)
   --> Hub otomatis kirim ke SATUSEHAT (`ServiceRequest` -> `Specimen` -> `Observation` LOINC 89371-9)
         |
         v
[3. Penetapan Diagnosis & Registrasi TB-SO / TB-RO]
   DPJP Paru tetapkan klasifikasi (Paru/Ekstra, TB-SO/RR/MDR/Pre-XDR/XDR) & Regimen (mis. BPaL/BPaLM)
   --> Hub kirim ke SITB (`tb_konfirmasi` + regimen OAT) -> Terima No. Register TB-03 Nasional
   --> Hub kirim ke SATUSEHAT (`EpisodeOfCare` TB + `Condition` ICD-10 + `CarePlan` + `MedicationRequest` KFA)
         |
         v
[4. Monitoring Pengobatan, Follow-up Dahak/Kultur, MESO & Hasil Akhir]
   DOT/VOT harian, evaluasi dahak bulan ke-2/5/6/akhir, kultur MGIT, efek samping QTc/audiometri
   --> Hub sinkron ke SITB (follow-up lab, perubahan paduan, hasil akhir: Sembuh/Lengkap/Meninggal/LTFU)
   --> Hub sinkron ke SATUSEHAT (`MedicationAdministration` DOT + `Observation` follow-up) & e-MESO (jika KTD)
```

- **Aturan Sinkronisasi Vital:** `id_tb_06` (ID Terduga) dan `no_register_tb_03` yang dikembalikan oleh API SITB wajib disimpan kembali sebagai *external cross-reference ID* di database lokal SIMRS agar seluruh pembaruan hasil kultur lanjutan dan *outcome* pengobatan menempel pada episode pasien yang sama.

### 4.2 Ekosistem Pelaporan Kemenkes Lainnya & Dukcapil Kemendagri

| Sistem Eksternal | Domain & Urgensi di RSD Sidawangi | Mekanisme Bridging & Frekuensi | Catatan Implementasi & Keamanan Data |
| :--- | :--- | :--- | :--- |
| **SIHA 2.1 (HIV/AIDS)** | Krusial untuk skrining dan tata laksana **ko-infeksi TB-HIV** (layanan PDP/ART di RS Paru). | REST API / Integrasi Terstruktur Kemenkes & sinkronisasi dengan modul konseling/tes HIV (PITC). | Data ODHIV masuk kategori **Data Pribadi Spesifik sangat sensitif**; transmisi via TLS 1.3 + kontrol RBAC/ABAC ketat pada konsol monitoring DLQ. |
| **SIRS v6 Online** | Pelaporan wajib RS (RL 1 Data Dasar, RL 2 Ketenagaan, RL 3 Kegiatan Pelayanan, RL 4 Morbiditas/Mortalitas ICD-10, RL 5 Pengunjung, RL 6 Indikator Khusus). | REST API Bridging SIRS v6 Kemenkes menggunakan SSO Yankes/Kredensial RS (`POST JSON` agregat dari OLAP/Data Warehouse). | Dihitung oleh **OLAP Engine (ClickHouse/DuckDB)** pada malam hari agar tidak membebani DB RME; verifikasi validator internal sebelum *push* otomatis bulanan/tahunan. |
| **SISRUTE & SPGDT / PSC 119** | Rujukan antar-fasyankes terintegrasi (pasien gagal napas/TB-RO berat masuk/keluar) dan tanggap darurat ambulans Kab. Cirebon / Jawa Barat. | REST API SISRUTE (`rujukan` masuk/keluar, respon terima/tolak dalam SLA <10 menit) + Webhook/API PSC 119 untuk dispatch IGD. | Alert audio-visual langsung muncul di layar IGD & Ruang Isolasi saat rujukan masuk SISRUTE diterima agar tim menyiapkan tekanan negatif / ventilator. |
| **ASPAK** | Pendataan sarana, prasarana, & inventaris alkes (GeneXpert, Bronkoskop, Ventilator, X-Ray, HVAC Tekanan Negatif) untuk izin RS & akreditasi. | REST API / Sinkronisasi terstruktur dari modul CMMS/Aset BLUD (kode alkes, kalibrasi terakhir, status laik pakai). | Status laik/kedaluwarsa kalibrasi alat di ASPAK/CMMS disinkronkan agar alat yang belum dikalibrasi memunculkan peringatan pada RME/LIS. |
| **SKDR (Surveilans Wabah)** | Pelaporan mingguan penyakit menular berpotensi KLB (Suspek Difteri, Campak, Pneumonia Berat, Influenza-like Illness, TB, COVID/Patogen Baru). | Agregasi otomatis mingguan berbasis ICD-10 & keluhan sindromik IGD/Poli ke API/portal SKDR Dinas Kesehatan/Kemenkes. | Anomali lonjakan kasus infeksi saluran napas di IGD memicu sinyal peringatan dini internal Komite PPI sebelum pengiriman laporan SKDR mingguan. |
| **MPDN** | Pelaporan cepat kematian ibu dan perinatal (layanan VK Bersalin, Obgyn, & Perinatologi). | Trigger otomatis saat dokumen *Surat Kematian / Sebab Kematian (ICD-10)* ibu/perinatal difinalisasi -> siapkan payload/bridging MPDN. | Memastikan kepatuhan batas waktu pelaporan nasional kematian maternal/perinatal dan audit AMP. |
| **e-MESO BPOM** | Pelaporan Farmakovigilans / Kejadian Tidak Diinginkan (KTD) obat — **sangat kritis untuk pasien TB-MDR** (efek samping Bedaquiline, Linezolid, Levofloxacin, dll.). | Ekstraksi terstruktur dari form MESO Klinis / Farmasi -> konversi ke format standar pelaporan E2B/e-MESO BPOM (API atau *assisted submission*). | Dilengkapi pengaitan otomatis nomor batch obat dari modul gudang farmasi untuk kemudahan *recall* jika diperlukan. |
| **Dukcapil Kemendagri** | Verifikasi validitas NIK, Nama Lengkap, Tanggal Lahir, dan Foto KTP-el saat pendaftaran pasien baru/IGD agar EMPI bebas duplikasi. | **REST API via VPN Terowongan Khusus + IP Whitelist** (wajib Perjanjian Kerja Sama/PKS resmi antara UOBK RSD Sidawangi/Pemprov Jabar dengan Ditjen Dukcapil). | **Prinsip Minimisasi Data UU PDP:** Hanya menarik field yang diizinkan PKS, tanpa menyimpan *dump* database kependudukan di luar data pasien yang berobat; audit query per user petugas. |

---

## 5. Bridging Ekosistem Pemerintah Provinsi Jawa Barat & Keabsahan Digital

### 5.1 BSrE BSSN API v2 (Tanda Tangan Elektronik & Segel Elektronik Tersertifikasi)

Sesuai UU ITE (termasuk UU No. 1/2024), PP 71/2019, dan Permenkes 24/2022, keabsahan hukum Rekam Medis Elektronik (Resume Medis, e-Resep Narkotika/OAT, Laporan Operasi, General/Informed Consent, Surat Keterangan Medis) dijamin melalui Tanda Tangan Elektronik (TTE) Tersertifikasi dari **BSrE BSSN**.

#### A. Arsitektur Keamanan Penandatanganan (*Esign Client Service*)
Dokumen medis berisi Data Pribadi Spesifik tidak dikirim mentah melintasi internet publik tanpa perlindungan.
- **Topologi On-Premise:** Integration Hub terhubung ke **BSrE Esign Client Service** (container/service internal di DMZ/zona terisolasi jaringan RSD Sidawangi) atau menggunakan mekanisme *local PDF hash signing* (`POST /api/v2/sign/pdf`).
- **Format Dokumen Baku:** Sebelum dikirim ke BSrE, *Document Engine* (Typst/Gotenberg) merender dokumen klinis menjadi **PDF/A-3** (arsip jangka panjang 25 tahun dengan embedding metadata XML/FHIR bila perlu), lengkap dengan ruang spesimen QR Code verifikasi publik.
- **Pemisahan TTE Personal DPJP vs Segel Elektronik Instansi:**
  1. **TTE Personal (NIK Dokter/Nakes + Passphrase/TOTP/Passkey):** Wajib untuk tindakan klinis berisiko hukum personal (Resume Medis Pulang, Laporan Operasi, e-Resep, Visum/Surat Keterangan Medis). **Larangan Keras Kepatuhan BSrE:** Aplikasi SIMRS **dilarang keras** menyimpan `passphrase` di database, Redis, localStorage, maupun mengaktifkan *browser autocomplete*; input passphrase wajib ditransmisikan sekali pakai secara aman saat penandatanganan (atau menggunakan autentikasi TOTP/Passkey FIDO2 sesuai API v2 BSrE).
  2. **Segel Elektronik Instansi (*Electronic Seal*):** Menggunakan sertifikat elektronik institusi UOBK RSD Sidawangi secara otomatis untuk dokumen operasional massal tanpa tanda tangan personal (contoh: hasil PDF lab rutin tervalidasi, struk tagihan/kwitansi resmi BLUD, atau penutupan arsip log audit harian).

#### B. Validasi Sertifikat (CRL/OCSP) & Ketahanan Saat Gangguan (*Fallback Queue*)
- **Verifikasi Status Real-Time:** Endpoint verifikasi QR dokumen mengecek validitas sertifikat penandatangan melalui **OCSP (*Online Certificate Status Protocol*)** atau **CRL (*Certificate Revocation List*)** lokal yang di-cache berkala, serta menyematkan **TSA (*Time Stamping Authority*)** sehingga dokumen tetap valid secara forensik meski masa berlaku sertifikat dokter telah habis bertahun-tahun kemudian (*Long-Term Validation / LTV PAdES*).
- **Fallback Queue Saat Server BSrE Gangguan/Lambat:**
  - Jika Circuit Breaker BSrE berstatus `OPEN` (server BSSN lambat/down), layanan klinis **tidak boleh macet** (pasien pulang di kasir/farmasi tetap harus jalan).
  - Dokumen difinalisasi secara internal dengan *Cryptographic Internal Hash + Timestamp + User Auth Proof* (status `SIGNED_INTERNAL_PENDING_BSRE`).
  - Sistem menampilkan label *"Menunggu Pengesahan TTE BSrE (Terjadwal)"*. Begitu BSrE pulih: dokumen berjenis *Electronic Seal* otomatis disegel oleh worker antrean; sementara dokumen *Personal TTE* muncul dalam daftar **"Pending Batch TTE"** di dashboard DPJP sehingga dokter cukup memasukkan *passphrase* 1 kali untuk menandatangani antrean dokumen tertunda secara *batch*.

### 5.2 Integrasi Ekosistem Pemprov Jawa Barat & Tata Kelola BLUD

1. **Bank BJB Host-to-Host (H2H) — Pembayaran & Rekonsiliasi Otomatis:**
   - **Virtual Account (VA) & QRIS Dinamis:** Saat kasir atau APM menerbitkan tagihan pasien umum/selisih kelas VIP/deposit rawat inap, Integration Hub memanggil API Bank BJB H2H (via mTLS/VPN + IP Whitelist) untuk membangkitkan nomor VA atau string QRIS dinamis sesuai nominal pasti tagihan.
   - **Real-Time Settlement Webhook:** Saat pasien membayar melalui QRIS atau transfer VA, Bank BJB mengirim callback *webhook* (terverifikasi HMAC signature) ke Integration Hub -> status billing lunas otomatis dalam < 2 detik -> memicu cetak struk atau pelepasan antrean obat farmasi.
   - **Auto-Reconciliation Mutasi Rekening:** Penarikan rekening koran/mutasi harian (format ISO 20022 / MT940 / API Inquiry Bank BJB) tiap pukul 00:30 WIB untuk rekonsiliasi otomatis dengan buku kas Bendahara Penerimaan BLUD (termasuk dana pencairan klaim BPJS yang masuk ke rekening Bank BJB).
2. **SIPD-RI Kemendagri (Sinkronisasi Keuangan BLUD):**
   - Menyiapkan *Adapter Export & API Bridge* terstruktur dari modul Akuntansi SAP Akrual/BLUD menuju SIPD-RI untuk penyelarasan kode rekening BAS, pengesahan pendapatan/belanja **SP3B/SP2B**, serta realisasi RBA/DPA Pemprov Jawa Barat.
3. **E-Katalog LKPP v6 (INAPROC):**
   - Integrasi data katalog produk (`inaproc.id`), kode referensi obat/alkes (diselaraskan dengan kode KFA & kode barang BMD), harga kontrak e-purchasing, dan monitoring status paket pengadaan PPK/PPTK langsung ke modul Gudang Farmasi & Pengadaan SIMRS.
4. **Jabar Digital Service (Sapawarga, Open Data Jabar, SP4N-LAPOR! & Regional HIE Pemprov Jabar):**
   - **Sapawarga / Jabar Super Apps:** Mengekspos API jadwal poliklinik, ketersediaan tempat tidur KRIS/Isolasi, dan pendaftaran antrean online terstandar (sejalan dengan spesifikasi Antrol) melalui API Gateway yang diautentikasi mTLS/OAuth2 agar warga Cirebon dan Jawa Barat dapat mendaftar ke RSD Sidawangi langsung dari Sapawarga.
   - **Open Data Jabar:** *Automated Anonymized ETL Pipeline* yang hanya mengekspor statistik agregat (kunjungan penyakit paru, BOR, tren kasus tanpa PII/data individu sesuai UU PDP).
   - **Regional HIE Pemprov Jabar (Kesiapan Arsitektur):** Integrasi simpul pertukaran data rujukan klinis antar-RSUD milik Pemprov Jabar (seperti RSUD Al Ihsan, RSJ Provinsi Jabar, RSUD Kesehatan Kerja, dll.) berbasis profil IHE & FHIR.

---

## 6. Integrasi Alat Medis, Laboratorium, Radiologi & IoMT (Medical Device Interfacing)

Seluruh alat medis **dilarang terhubung langsung ke database inti SIMRS atau internet publik**. Arsitektur menggunakan **IoMT Edge Gateway / Interface Engine** (berbasis Mirth Connect / NextGen Connect atau Go/Rust dedicated daemon) yang ditempatkan di batas antara **VLAN Alkes/IoMT Terisolasi** dan **Integration Hub**.

### 6.1 LIS Interfacing (Bidirectional: Order Download -> Result Upload)

#### A. Protokol & Lapisan Transpor
- **ASTM E1381 / E1394 (atau CLSI LIS01-A2 / LIS02-A2):** Protokol standar paling umum untuk analyzer lab mid-to-high throughput. Menggunakan framing kontrol serial (`<ENQ>`, `<ACK>`, `<STX>`, `<ETB>/<ETX>`, checksum, `<EOT>`) di atas koneksi TCP/IP socket maupun melalui *Industrial Serial RS-232 to Ethernet Converter* (Moxa/Advantech) untuk alat lama.
- **HL7 v2.x (`ORM^O01` Order Message, `ORU^R01` Observation Result, `ACK`):** Berjalan di atas protokol **MLLP (*Minimal Lower Layer Protocol*)** via TCP/IP.
  - Alur Bidirectional: Dokter memesan lab di RME -> SIMRS generate nomor Barcode Tabung Spesimen -> Interface Engine kirim `ORM^O01` ke Middleware/Analyzer (atau analyzer melakukan *Host Query* saat barcode dibaca scanner alat) -> Alat memproses sampel -> Alat mengirim hasil mentah `ORU^R01` -> Interface Engine memvalidasi kode tes ke LOINC & satuan UCUM -> Masuk ke modul verifikasi ATLM/Dokter Patologi Klinik -> Pasca-verifikasi, masuk RME & Integration Hub (Outbox ke SATUSEHAT & SITB).
- **CLSI POCT1-A:** Standar komunikasi bidirectional khusus alat *Point-of-Care Testing* (glukometer ruangan, alat rapid molekuler portabel, blood gas portabel) yang mendukung sinkronisasi identitas operator tersertifikasi, kontrol QC harian, dan penguncian alat jika QC gagal.

#### B. Profil Integrasi Alat Kunci UOBK RSD Sidawangi

| Alat Medis / Modalitas | Protokol & Transpor | Skema Mapping Data Kunci | Alur Otomasi Khusus RSD Sidawangi |
| :--- | :--- | :--- | :--- |
| **Cepheid GeneXpert (TCM TB)** *(Kritis Klinik Pagoda)* | **ASTM E1381/E1394** atau **HL7 v2.5 (`ORM^O01` / `ORU^R01`)** via TCP/IP dari GeneXpert Dx Host Communication Module | Mapping Test Code ke LOINC `89371-9` (Panel), `7805-7` (MTB DNA), `33634-7` (rpoB RIF); ekstraksi nilai *MTB Detected* (High/Medium/Low/Very Low/Trace), status *Rif Resistance* (Detected/Not Detected/Indeterminate), serta CT values. | Begitu hasil divalidasi Dokter Sp.PK/Mikrobiologi: otomatis update status isolasi pasien jika RIF-Resistant, **push instan ke SITB (`hasil_tcm`)** dan **SATUSEHAT (`Observation`/`DiagnosticReport`)**, serta kirim alert *critical notification* ke DPJP Klinik Pagoda. |
| **Hematology & Clinical Chemistry Analyzer** | **HL7 v2.x** / **ASTM** (TCP/IP atau RS-232 converter) | Mapping parameter darah lengkap, fungsi hati (SGOT/SGPT/Bilirubin), fungsi ginjal (Ureum/Kreatinin/eGFR) — *krusial untuk monitoring toksisitas obat TB-MDR!* | Dilengkapi *Auto-Verification Rules* (Delta Check & Nilai Kritis). Jika SGPT > 3–5x batas normal atau kreatinin melonjak pada pasien TB-RO, memicu alert CDSS hepatotoksisitas/nefrotoksisitas di RME. |
| **Blood Gas Analyzer (AGD)** | **ASTM / HL7 v2.3+ / POCT1-A** (dari IGD & ICU) | Mapping `pH`, `pCO2`, `pO2`, `HCO3-`, `SaO2`, `Lactate` ke LOINC & UCUM; koreksi suhu/FiO2 pasien. | Nilai kritis (`pH < 7.20`, `pO2 < 50 mmHg`, `Lactate > 4.0 mmol/L`) memicu **Critical Value Alert** real-time ke IGD/ICU dengan wajib dokumentasi *Read-Back*. |
| **Mikrobiologi & BACTEC / MGIT 960** | **HL7 v2.x (`ORU^R01`)** (dari middleware mikrobiologi seperti EpiCenter/Synapsys) | Kultur BTA cair/padat (MGIT), identifikasi spesies, dan *Drug Susceptibility Testing* (DST lini 1 & 2: INH, RIF, Floroquinolone, Bedaquiline). | Mendukung **Preliminary Report** (tumbuh/negatif hari ke-X) dan **Final Antibiogram** (tabel MIC/S-I-R) yang tersinkron ke modul PPRA (*Antibiotic Stewardship*) dan SITB follow-up kultur TB-RO. |

### 6.2 RIS/PACS & Modalitas Diagnostik Pulmonologi/Komprehensif

Arsitektur pencitraan medis menggunakan VNA/PACS open-source kelas enterprise (**Orthanc** atau **dcm4chee-arc**) yang melayani dua standar secara simultan:
1. **DICOM DIMSE Tradisional (untuk Modalitas Lokal di VLAN Radiologi/Poli):**
   - **Modality Worklist (`MWL` — SOP Class `1.2.840.10008.5.1.4.31`):** Saat order radiologi/tindakan dibuat di RME, RIS menghasilkan Accession Number dan mengirimkannya ke MWL SCP. Petugas radiografer/perawat cukup memilih nama pasien di layar modalitas (X-Ray DR, CT-Scan, USG, Bronkoskopi, Spirometri) — mencegah 100% kesalahan ketik NoRM/Nama pasien.
   - **`C-STORE`:** Modalitas mengirim citra/video ke PACS SCP.
   - **`MPPS` (*Modality Performed Procedure Step* — `1.2.840.10008.3.1.2.3.3`):** Modalitas melapor otomatis ke RIS saat tindakan dimulai & selesai (termasuk metrik dosis radiasi CTDIvol/DLP dan jumlah eksposur) untuk auto-billing dan pencatatan dosis radiasi pasien.
   - **`C-FIND` / `C-MOVE`:** Query dan routing citra ke workstation radiolog atau mesin AI CAD Chest X-Ray lokal.
2. **DICOMweb Modern (untuk RME Zero-Footprint Viewer, Tele-radiologi & Regional HIE — DICOM PS3.18):**
   - **`QIDO-RS` (`GET`):** Pencarian metadata study/series berbasis JSON ringan tanpa menarik file piksel besar.
   - **`WADO-RS` (`GET`):** Streaming frame/study ke **Zero-Footprint HTML5 Viewer (OHIF Viewer)** langsung di dalam RME dokter tanpa instalasi aplikasi klien.
   - **`STOW-RS` (`POST`):** Pengunggahan objek DICOM baru (termasuk dokumen hasil/laporan terenkapsulasi) melalui HTTPS RESTful.

#### Integrasi Khusus Alat Unggulan Paru & Jantung ke VNA/PACS:
- **Spirometri (Pulmonary Function Test):**
  - Alat spirometri modern umumnya mengekspor laporan PDF, struktur XML/GDT, atau HL7. Edge Gateway mengonversi keluaran tersebut secara ganda:
    1. **Klinis Terstruktur:** Mengekstrak nilai numerik (`FVC`, `FEV1`, `FEV1/FVC Ratio`, `PEF`, *Bronchodilator Reversibility %*) ke dalam tabel terstruktur RME Paru dan FHIR `Observation`.
    2. **Arsip Visual PACS:** Membungkus kurva *Flow-Volume Loop* dan *Volume-Time* ke dalam **DICOM Encapsulated PDF Storage (`1.2.840.10008.5.1.4.1.1.104.1`)** dan/atau **DICOM Respiratory Waveform Storage (`1.2.840.10008.5.1.4.1.1.9.6.1`)** sehingga dokter dapat membandingkan grafik spirometri serial bertahun-tahun di satu viewer PACS.
- **Bronkoskopi (Endoskopi Saluran Napas):**
  - Video dan *still image* prosedur bronkoskopi dari menara endoskopi (melalui video capture card medis / DICOM box) dienkapsulasi ke dalam **DICOM Video Endoscopic Image Storage (`1.2.840.10008.5.1.4.1.1.77.1.1.1`)** menggunakan profil kompresi **MPEG-4 AVC/H.264** dan *VL Endoscopic Image Storage* terkait Accession Number MWL, lalu dipublikasikan ke RME lewat **WADO-RS** dan metadatanya (`ImagingStudy`) dilaporkan ke SATUSEHAT.
- **EKG 12-Lead (Monitoring QTc Pasien TB-MDR & Kardiologi):**
  - Disimpan sebagai **DICOM 12-lead ECG Waveform Storage (`1.2.840.10008.5.1.4.1.1.9.1.1`)** dan Encapsulated PDF, dengan ekstraksi otomatis nilai **QTc interval** (koreksi Fridericia/Bazett) ke RME Klinik Pagoda untuk mengantisipasi pemanjangan QTc akibat obat TB-RO (Bedaquiline, Delamanid, Clofazimine, Fluoroquinolone).

### 6.3 ICU / Isolasi Tekanan Negatif Bedside IoMT Streaming (`IEEE 11073 SDC`)

Untuk mengurangi beban pencatatan manual perawat di Ruang ICU dan Ruang Isolasi Tekanan Negatif (yang membutuhkan APD ketat sehingga membatasi akses fisik berulang), arsitektur bedside menggunakan standar masa depan **IEEE 11073 SDC (*Service-Oriented Device Connectivity*)** bersama adapter legacy:
- **Pilar Standar IEEE 11073 SDC:**
  - **`IEEE 11073-10207` (BICEPS):** Mendefinisikan *Medical Device Information Base (MDIB)* yang menstandarkan representasi parameter vital, pengaturan ventilator (`PEEP`, `FiO2`, `Tidal Volume`, `Mode`), laju pompa infus (*Infusion Pump* rate/drug library), dan kondisi alarm lintas merek vendor.
  - **`IEEE 11073-20702` (MDPWS):** Profil Web Services aman berbasis WS-Discovery dan **mTLS X.509 certificate** antar-perangkat medis dan *SDC Consumer Gateway*.
- **Arsitektur *Smart Downsampling* & Flowsheet ICU:**
  1. **Pengaitan Pasien (*Bed-Patient Association*):** Perawat memindai barcode gelang pasien dan barcode/RFID tempat tidur (atau terikat otomatis dari modul ADT) untuk mengaitkan *Device ID* ke `Encounter` aktif.
  2. **Edge Ingestion:** *IoMT Gateway* (Python/Go/Rust + library `sdc11073`/HL7 adapter) menerima aliran metrik kontinu (frekuensi 1 Hz untuk monitor/ventilator).
  3. **Filtering & Penyimpanan:** Data mentah gelombang/detik-demi-detik disimpan di **TimescaleDB** (kompresi *hypertable*), sedangkan data teragregasi interval klinis (misal setiap 5 atau 15 menit) dan **event anomali/alarm instan** (desaturasi $\text{SpO}_2 < 90\%$, apnea, hipertensi/hipotensi mendadak) diteruskan ke **ICU Flowsheet RME** untuk di-review perawat (*one-click validate*) dan disinkronkan ke FHIR `Observation`.

---

## 7. Standar Interoperabilitas Masa Depan (>10 Tahun: 2026–2036+)

Desain arsitektur SIMRS harus memastikan data medis yang dicatat pada tahun 2026 tetap utuh, tervalidasi secara klinis, dan dapat dikueri pada tahun 2036–2051 (retensi minimal 25 tahun PMK 24/2022) tanpa terjebak oleh perubahan versi API eksternal atau *vendor lock-in*.

### 7.1 Analisis Arsitektur Clinical Data Repository (CDR): Hybrid `openEHR + FHIR` vs `FHIR-Native CDR`

| Dimensi Evaluasi | Arsitektur `FHIR-Native CDR` | Arsitektur `Hybrid openEHR CDR + FHIR API Facade` (Rekomendasi Strategis 10+ Tahun) |
| :--- | :--- | :--- |
| **Fokus Desain Standar** | Dirancang optimal untuk **pertukaran data cepat & API aplikasi** (REST/JSON), namun skema berubah antar-rilis (R4 -> R5 -> R6). | **openEHR** (mis. **EHRbase**) dirancang khusus untuk **persistensi jangka panjang, semantik klinis mendalam, dan tata kelola klinis oleh dokter**; **FHIR** bertindak sebagai lapisan API pertukaran eksternal. |
| **Ketahanan Lintas Dekade & Anti-Lock-In** | Perubahan *breaking changes* (seperti `Encounter` di R4 ke R5) memaksa migrasi skema database penyimpanan atau konversi bertingkat yang berisiko kehilangan nuansa klinis. | Data disimpan sebagai **openEHR Archetypes & Templates** yang *versioned* dan tidak pernah usang. Perubahan ke FHIR R5/R6 atau SATUSEHAT versi mendatang cukup dilakukan di **Mapping Layer (`openFHIR` / `FHIRconnect` YAML)** tanpa menyentuh repositori inti. |
| **Kueri Analitik & Riset Paru/TB** | *FHIR Search* terbatas untuk kueri klinis kompleks bersarang lintas waktu. | **Archetype Query Language (AQL)** memungkinkan kueri longitudinal kompleks di level semantik (misal: *"Cari semua pasien TB-RO dengan QTc > 500 ms setelah minggu ke-4 Bedaquiline disertai kenaikan SGPT > 3x"*). |
| **Kompleksitas Awal & Talent** | Lebih rendah pada hari ke-1; ekosistem library sangat meluas di Indonesia karena mandat SATUSEHAT. | Kurva belajar arketipe lebih tinggi; membutuhkan disiplin pemodelan klinis di awal. |

**Keputusan Rekomendasi Arsitektur:** Gunakan **Pendekatan Evolusioner Bertahap**:
- **Tahap Awal (2026–2028):** Core RME menggunakan **PostgreSQL JSONB terstruktur berbasis Model Kanonik yang kompatibel arketipe openEHR** (atau langsung menanamkan **EHRbase** sebagai *Clinical Data Vault* sekunder untuk asesmen kompleks/riset paru) sambil mengekspos **FHIR R4 Facade** penuh untuk SATUSEHAT.
- **Tahap Matang (2028–2036+):** Konsolidasi penuh pada pola **Hybrid openEHR CDR + `openFHIR` / `FHIRconnect`**, sehingga RSD Sidawangi memiliki kemandirian mutlak atas data rekam medis 25 tahunnya dan bebas berpindah vendor aplikasi tanpa migrasi data menyakitkan.

### 7.2 Profil IHE (*Integrating the Healthcare Enterprise*) untuk Skala Enterprise & Regional

Untuk menjamin interoperabilitas lintas sistem dan antar-rumah sakit di lingkungan Pemprov Jawa Barat, Integration Hub mengadopsi profil standar IHE berikut:
- **`IHE PIXm` (*Patient Identifier Cross-Reference for Mobile*) & `PDQm` (*Patient Demographics Query for Mobile*):** Menyediakan antarmuka RESTful berbasis FHIR untuk mencocokkan ID lokal (NoRM RSD Sidawangi), IHS SATUSEHAT, NIK Dukcapil, dan NoRM RSUD rujukan lain di Jawa Barat.
- **`IHE MHD` (*Mobile access to Health Documents*) & `XDS.b` (*Cross-Enterprise Document Sharing*):** Mengatur publikasi dan pengambilan dokumen klinis terenkapsulasi (Resume Medis PDF/A-3 TTE, Laporan Bronkoskopi, Hasil Spirometri) menggunakan `DocumentReference` dan `List` FHIR di atas infrastruktur repositori dokumen.
- **`IHE ATNA` (*Audit Trail and Node Authentication*):** Mewajibkan seluruh komunikasi antar-node menggunakan **mTLS (Mutual TLS)** dan mencatat setiap akses/ekspor/perubahan data pasien ke server log terpusat (format **Syslog RFC 3881 / DICOM PS3.15** pada penyimpanan WORM/Object Lock).
- **`IHE CT` (*Consistent Time*):** Sinkronisasi waktu berbasis NTP/PTP di seluruh node server, Integration Hub, PACS, dan perangkat medis guna menjamin validitas kronologi hukum TTE dan log ICU.

### 7.3 Ekosistem Aplikasi & AI Klinis Terstandar: SMART on FHIR v2.2 & CDS Hooks v2.0

Agar inovasi 10 tahun ke depan (AI diagnosis, kalkulator farmakogenomik TB, aplikasi riset klinis) dapat dipasang tanpa membongkar kode inti SIMRS:
1. **SMART on FHIR v2.2 (App Launch Framework):**
   - Menggunakan **OAuth 2.0 + OpenID Connect (OIDC)** dengan kewajiban **PKCE (`S256`)** dan *granular scopes* (misal: `patient/Observation.rs`, `patient/Condition.rs`, `launch/encounter`).
   - Aplikasi pihak ketiga atau portal riset paru (misal *Dashboard Visualisasi Regimen & Mutasi WGS M. tuberculosis*) dapat di-*embed* langsung sebagai tab aman di dalam RME dengan mewarisi konteks pasien dan user dokter yang sedang login.
2. **CDS Hooks v2.0 (Integrasi AI Klinis & Decision Support):**
   - Antarmuka standar REST/JSON asinkron untuk menyambungkan mesin AI klinis internal/on-prem (sesuai regulasi UU PDP & PP 71/2019):
     - Hook **`patient-view`**: Saat DPJP membuka rekam medis pasien TB, mesin CDS memicu evaluasi risiko *Loss to Follow-Up* (LTFU) atau ringkasan tren QTc/SGPT.
     - Hook **`order-select` / `order-sign`**: Saat dokter meresepkan obat atau memesan X-Ray/CT Thorax, CDS Hooks mengevaluasi interaksi obat (khususnya interaksi OAT TB-RO dengan ARV HIV) atau menautkan hasil **AI CAD Chest X-Ray TB** sebagai *CDS Card* (*Information / Warning / Critical* dengan tombol aksi otomatis di RME).

### 7.4 Cetak Biru Regional HIE (Health Information Exchange) Antar-RSUD/RSD Pemprov Jawa Barat

Sebagai salah satu RSUD khusus unggulan milik Pemprov Jawa Barat, Integration Hub RSD Sidawangi dirancang siap terhubung ke **Regional HIE Pemprov Jabar** (bermitra dengan Jabar Digital Service dan Dinas Kesehatan Provinsi Jabar):
- **Topologi HIE Federasi (*Federated Hub-and-Spoke*):** Data mentah pasien tetap berada di *on-premise* masing-masing RSUD (mematuhi PP 71/2019 dan meminimalkan risiko sentralisasi kebocoran massal). Simpul Regional HIE hanya menyimpan **Regional EMPI (`PIXm`)** dan **Document Registry (`MHD/XDS.b`)** dengan penandaan *Patient Consent* (UU PDP).
- **Skenario Rujukan Paru & Penyakit Infeksius Terpadu:** Saat pasien dari RSUD di wilayah Ciayumajakuning atau Bandung dirujuk ke Klinik Pagoda TB-MDR RSD Sidawangi via SISRUTE:
  1. Dokter Sidawangi (berbekal persetujuan pasien & otorisasi aktif) menarik ringkasan riwayat klinis melalui **MHD / IPS (*International Patient Summary*)** dan mengakses **citra CT-Scan/X-Ray Thorax sebelumnya via DICOMweb (`QIDO-RS`/`WADO-RS`)** tanpa mengulang paparan radiasi dan tanpa membawa CD/film fisik.
  2. Setelah pasien stabil dan dirujuk balik ke RSUD kabupaten/kota asal untuk fase lanjutan, **Resume Medis TTE BSrE** dan **EpisodeOfCare TB** langsung tersedia di simpul Regional HIE dan SATUSEHAT.

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Keberhasilan arsitektur Integration Hub menuntut kontrak antarmuka (*cross-domain synchronization*) yang ketat dengan kelima domain tim arsitektur lainnya:

### 8.1 Dependensi ke Domain Regulasi, Hukum, RME & Akreditasi (`@reg-compliance-expert`)
- **Kontrak Persetujuan & Pelepasan Informasi (UU PDP):** Modul RME dan Portal Pasien wajib menyediakan struktur `Consent` granuler (izin akses KYC SATUSEHAT Mobile, izin berbagi rujukan ke Regional HIE/i-Care JKN, serta pengecualian dasar hukum pelaporan wajib epidemiologi seperti SITB, SKDR, MPDN, dan SIHA).
- **Retensi & Keabsahan Arsip 25 Tahun:** Dokumen yang ditandatangani via **BSrE BSSN** wajib dirender dalam format arsip **PDF/A-3** lengkap dengan penyematan LTV (*Long-Term Validation* CRL/OCSP + TSA Timestamp) agar tetap dapat diverifikasi secara hukum sepanjang masa retensi 25 tahun (PMK 24/2022).
- **Red Line Transfer Data Lintas Negara:** Seluruh adapter bridging (termasuk integrasi WHO ICD-11 API atau model AI melalui CDS Hooks) **wajib di-host di dalam wilayah Indonesia (On-Premise / Sovereign Cloud)** sesuai PP 71/2019 dan UU PDP.

### 8.2 Dependensi ke Domain Klinis, RME & Pulmonologi Sidawangi (`@clinical-emr-expert`)
- **Single-Input Data Completeness:** Form klinis RME (khususnya Asesmen Terduga TB, Klinik Pagoda TB-RO, CPPT, e-Resep, dan Resume Pulang) wajib mewajibkan elemen data terstruktur yang disyaratkan oleh SATUSEHAT, SITB, dan iDRG (misal: pemisahan keluhan SNOMED-CT vs diagnosis ICD-10, kode KFA di master farmasi, tipe spesimen sputum, dan *laterality* tindakan) sehingga Integration Hub tidak membuang pesan ke DLQ akibat field kosong.
- **Strict State Machine Antrol & Closed-Loop EMRAM 7:** Transisi status UI di Pendaftaran, Poli, Farmasi (e-Resep -> Telaah -> Serah Obat), dan Bedside (BCMA / DOT TB-RO) harus menembakkan event domain terurut untuk memenuhi **Task ID 1–7 Antrol BPJS** dan `MedicationAdministration` SATUSEHAT.
- **Critical Value & Auto-Verification Hook:** Modul LIS dan IoMT Gateway membutuhkan mekanisme UI di RME/LIS untuk mencatat persetujuan verifikasi ATLM/Sp.PK dan aksi **Read-Back Critical Value** (misal hasil GeneXpert RIF-Resistant atau AGD kritis) sebelum hasil dipublikasikan ke pasien/SATUSEHAT Mobile.

### 8.3 Dependensi ke Domain Back-Office, Keuangan BLUD & Casemix (`@blud-erp-expert` — Doc `03`, `08`, & `10`)
- **Master Mapping Terminologi & Tarif Terpadu:** Master item Farmasi/Alkes di ERP Gudang harus memiliki pemetaan wajib ke **kode KFA SATUSEHAT** dan **kode E-Katalog LKPP v6**; Master Tindakan/Kamar harus memetakan kode **ICD-9-CM**, **kelas KRIS 12 kriteria (Aplicares)**, serta status ruang **Isolasi Tekanan Negatif**.
- **Sinkronisasi Siklus Klaim & Optimalisasi INA-CBG/iDRG (Doc `10`):** Integration Hub menyediakan jalur *Shadow Preview Simulation Bridge* untuk *Concurrent Coding* (`H+1/H+3/H+5`) dan mengeksekusi siklus resmi `new_claim -> set_claim_data (16 komponen inti tarif_rs + obat_kronis/kemoterapi + ventilator_hour + icu_los) -> idrg_grouper -> idrg_to_inacbg_import -> inacbg_grouper_stage1/2 -> claim_final -> send_claim_individual` sesuai kaidah **Optimalisasi Klaim Sah** pada [10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md), berbekal validasi `validcode`, `accpdx`, `multiplicity`, `topup_codes`, dan berkas PDF/A-3 Resume Medis + Lab TCM + Laporan Operasi ber-TTE BSrE. Sebaliknya, modul Kasir & Akuntansi BLUD bergantung pada *webhook* **Bank BJB H2H** dan **API Mutasi Rekening** untuk penjurnalan otomatis kas/piutang JKN dan pelaporan **SIPD-RI**.
- **Keterkaitan CMMS & ASPAK:** Pembaruan inventaris alat medis, status kalibrasi, dan aset BMD di modul CMMS/IPSRS wajib memancarkan event pembaruan ke adapter **ASPAK Kemenkes**.

### 8.4 Dependensi ke Domain Arsitektur Teknis & Tech Stack (`@tech-architect-expert`)
- **Transactional Outbox & Event Backbone:** Database OLTP (PostgreSQL) wajib menyertakan tabel `integration_outbox` dengan partisi/retensi terkendali serta penggunaan **UUIDv7** sebagai primary key event dan `Correlation ID` untuk pelacakan end-to-end. Event Backbone (NATS JetStream atau Kafka/Redpanda) wajib mendukung pemisahan kanal per target (*Bulkhead*) dan *ordered delivery* per `kodebooking` / `patient_id`.
- **Valkey/Redis Token & Rate-Limit Store:** Menyediakan *distributed mutex* (*single-flight lock*) untuk caching token OAuth2 SATUSEHAT dan *token bucket rate limiter* untuk mencegah `HTTP 429`.
- **OLAP Terpisah untuk Pelaporan Berat:** Agregasi laporan bulanan **SIRS v6 (RL 1–6)**, *reconciliation job* harian, dan ekspor **Open Data Jabar** wajib mengambil data dari replika baca/OLAP (ClickHouse/DuckDB), bukan menjalankan query `GROUP BY` masif di atas database OLTP RME.
- **Local Device Agent (PC Loket/APM/Poli):** SDK **Frista Biometrik**, scanner barcode e-KTP/gelang, dan perangkat lokal penunjang tanda tangan memerlukan *Lightweight Local Device Bridge* (WebSocket localhost terautentikasi) di stasiun kerja pendaftaran dan loket.

### 8.5 Dependensi ke Domain Keamanan Siber, Infrastruktur HA & Visi 10 Tahun (`@sec-infra-future-expert`)
- **Segmentasi Jaringan & VLAN Ketat (Zero Trust Network):**
  1. **Zona VLAN Alkes/IoMT (Terisolasi Penuh):** Seluruh analyzer lab (GeneXpert, Hematology, AGD), modalitas DICOM (X-Ray, CT, Bronkoskop, Spirometri), dan perangkat ICU `IEEE 11073 SDC` berada di VLAN tertutup tanpa akses internet langsung; hanya diizinkan berkomunikasi lewat port tertentu (ASTM/MLLP/DICOM/MDPWS) ke **IoMT Edge Gateway**.
  2. **Zona DMZ Bridging & VPN:** Adapter outbound (BPJS, SATUSEHAT, SITB, Bank BJB H2H, Dukcapil) ditempatkan pada egress proxy dengan **Static Public IP terdaftar (IP Whitelist)**, terowongan **VPN khusus Dukcapil/Bank BJB**, dan **Esign Client Service BSrE** on-premise.
- **Manajemen Rahasia & Sertifikat Kriptografi (`OpenBao / KMS`):** Seluruh `client_secret` SATUSEHAT, `secret_key` & `user_key` BPJS, kunci 256-bit hex E-Klaim/iDRG, kredensial SITB, sertifikat mTLS Bank BJB, dan sertifikat X.509 perangkat **IEEE 11073 SDC** wajib disimpan di **OpenBao / KMS (Vault-API compatible, lisensi MPL 2.0)** dengan rotasi berkala — dilarang keras tersimpan plaintext di file konfigurasi atau repositori Git.
- **Kapasitas Storage & WORM Audit:** Perencanaan kapasitas VNA/PACS (Orthanc/dcm4chee) dan Object Storage S3-compatible (**Ceph RGW / SeaweedFS**, menghindari MinIO OSS yang telah diarsipkan) wajib menghitung pertumbuhan jangka panjang **Video Bronkoskopi (DICOM MPEG-4)**, kurva Spirometri/EKG, serta penyimpanan **WORM (Object Lock)** untuk arsip log audit **IHE ATNA** dan dokumen PDF/A-3 bertanda tangan BSrE selama minimal 25 tahun.

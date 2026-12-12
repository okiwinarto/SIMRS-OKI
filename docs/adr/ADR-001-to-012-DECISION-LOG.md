# Catatan Keputusan Arsitektur Resmi (Architecture Decision Records): ADR-001 s.d. ADR-012
**UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat — Proyek Mega-SIMRS (2026–2036+)**

- **ID Dokumen:** `ADR-LOG-001-012`
- **Versi Blueprint:** `v1.0.0-blueprint`
- **Status Seluruh ADR:** `Accepted — 12 Desember 2026` *(Hasil Penyelarasan & Penguncian Keputusan Terstruktur / Brainstorming Terkunci)*
- **Lingkup Institusi:** UOBK RSD Sidawangi Provinsi Jawa Barat (Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon 45558; BLUD Pemprov Jabar, RS Paru Kelas B bertransformasi menuju layanan subspesialis terpadu)
- **Dokumen Pengikat Terkait:** [`00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md`](../research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md), [`01-regulasi-hukum-rme-pdp-akreditasi.md`](../research/01-regulasi-hukum-rme-pdp-akreditasi.md), [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md), [`INFRA-DEPLOYMENT-RUNBOOK.md`](../ops/INFRA-DEPLOYMENT-RUNBOOK.md), dan [`TEST-STRATEGY.md`](../qa/TEST-STRATEGY.md)

---

## Ringkasan Indeks Keputusan Terkunci

| ID ADR | Judul Keputusan | Ringkasan Ketetapan Utama | Status |
| :--- | :--- | :--- | :--- |
| **ADR-001** | *Phased 2027-Deadline Release Strategy* | Rilis bertahap 3 gelombang: Wave 1 (MVP Kepatuhan Jan–Jul 2027), Wave 2 (Ekspansi 2027–2029), Wave 3–4 (Subspesialis 2030–2036+). | `Accepted` (12 Des 2026) |
| **ADR-002** | *Primary Tech Stack & Sustainable OSS* | Hybrid Modular Monolith (`Go 1.27.5`), `Python 3.15` (AI/Analitik), `React 19.3` + `Next.js 16.5 LTS`, `Flutter 3.50.x`, `PG 18 CNPG 1.31.0`, dan ekosistem OSS terverifikasi. | `Accepted` (12 Des 2026) |
| **ADR-003** | *Flagship Claim Optimization Engine (INA-CBG/iDRG)* | Mesin deterministik `cel-go/OPA` di Wave 1 + AI Layer 2 *Advisory Pasif* di Wave 2 pasca-DPIA Gate #1; kepatuhan mutlak 4 bukti kumulatif & anti-*upcoding bias*. | `Accepted` (12 Des 2026) |
| **ADR-004** | *Multi-Payer Bridging & Payment Gateway Phasing* | Wave 1 memprioritaskan Bridging Wajib Pemerintah/BPJS + Bank BJB RKUD (`SNAP BI`) + Non-BPJS Jabar; Wave 2 mengaktifkan `JR-Care`, `e-PLKK`, TPA (`POJK 36/2025`), & `VLAN-55` PCI-DSS. | `Accepted` (12 Des 2026) |
| **ADR-005** | *Expansion Module Priority & Dormant Architecture* | Wave 2 *Quick-Win* hanya untuk `mod_mcu.*`, `mod_executive.*`, dan `mod_travel_vac.*` (`e-ICV`); 26 modul ekspansi lainnya tetap *dormant* di balik *feature flag* `Flipt` & *License Gate*. | `Accepted` (12 Des 2026) |
| **ADR-006** | *100% Source Code Ownership & Delivery Model* | Kepemilikan kode sumber 100% milik UOBK RSD Sidawangi / Pemprov Jabar melalui kombinasi tim internal + tim dedikasi + alur kerja *AI-assisted* yang diaudit ketat. | `Accepted` (12 Des 2026) |
| **ADR-007** | *Dedicated Deployment + Multi-Facility Ready* | Deployment produksi terdedikasi untuk UOBK RSD Sidawangi, namun menyertakan kolom `facility_id` + PostgreSQL Row-Level Security (`RLS`) sejak Hari Pertama. | `Accepted` (12 Des 2026) |
| **ADR-008** | *Hybrid Sovereign On-Premise HA + Warm DR + LTO-9* | Klaster *on-prem* 4-Node Proxmox `9.3` / Ceph `20.2` / Kubernetes + Warm DR di PDN/Diskominfo Jabar + arsip pita `LTO-9` WORM *air-gapped* (strategi 3-2-1-1-0). | `Accepted` (12 Des 2026) |
| **ADR-009** | *Data Migration Strategy (Full ETL + Parallel Run)* | Migrasi historis lengkap berbasis ETL terverifikasi checksum SHA-256 + masa *Parallel Run 14–30 Hari* sebelum pengalihan *cutover* penuh tanpa toleransi kehilangan data IGD/BLUD. | `Accepted` (12 Des 2026) |
| **ADR-010** | *IoMT & Peripherals Phasing* | Wave 1 mengintegrasikan LIS (`ASTM/HL7` + TCM), PACS `Orthanc`, cetak ZPL, Smartcard NFC, & FRISTA BPJS; Wave 2 menambah `IEEE 11073 SDC` ICU & `ECR-EDC`. | `Accepted` (12 Des 2026) |
| **ADR-011** | *UI/UX & Field Authentication* | Bahasa desain *Clinical Precision Editorial* + *Night-Shift Adaptive* (`#0F172A`, *Deep Pulmonary Teal*, WCAG 2.2 AA), FIDO2/Smartcard NFC, tablet `Flutter 3.50` BCMA, & *Offline-First* `OPFS` IGD. | `Accepted` (12 Des 2026) |
| **ADR-012** | *Complete Post-Brainstorming SDLC Docs & Git Init* | Penerbitan tuntas seluruh paket dokumentasi SDLC `v1.0.0-blueprint` dan inisialisasi repositori Git lokal terproteksi sebelum pembangunan kode produksi Wave 1 dimulai. | `Accepted` (12 Des 2026) |

---

## ADR-001: Phased 2027-Deadline Release Strategy (Wave 1 MVP vs Wave 2 vs Wave 3–4)
- **Status:** Accepted — 12 Desember 2026
- **Context:** UOBK RSD Sidawangi menghadapi beberapa tenggat hukum keras secara berurutan: `1 Januari 2027` (`SE Dirjen Kesehatan Lanjutan No. RS.01.04/D/8399/2026` tentang SLA RME DPJP 1x24/2x24 jam, 6 modul/10 resource SATUSEHAT, dan 100% paritas Encounter E-Klaim), `16 Januari 2027` (`PP No. 33 Tahun 2026` pelaksana UU PDP), `Juni/Juli 2027` (`SEB 5 Lembaga` "No RME, No Claim"), serta `12 Juni 2028` (`Permenkes No. 6 Tahun 2026` tentang Rumah Sakit). Di sisi lain, arah strategis 2026–2036+ mencakup puluhan modul klinis subspesialis lanjutan.
- **Options Considered:**
  1. **Opsi A — Big-Bang Delivery:** Membangun seluruh RME, ERP BLUD, AI, gateway kartu, dan 29 modul subspesialis sekaligus sebelum peluncuran perdana. Ditolak karena berisiko tinggi meleset dari tenggat 2027 dan memperluas cacat produksi.
  2. **Opsi B — Phased Release 3 Gelombang Berbasis Tenggat Hukum (Dipilih):** Memprioritaskan MVP operasional inti dan kewajiban hukum 2027 di Wave 1, diikuti pengayaan komersial/AI/pembayaran di Wave 2, serta ekspansi subspesialis jangka panjang di Wave 3–4.
  3. **Opsi C — Sistem Komersial Sementara lalu Migrasi Ulang:** Memakai produk pihak ketiga untuk mengejar 2027 lalu menulis ulang dari nol. Ditolak karena pemborosan anggaran BLUD dan risiko migrasi berulang.
- **Decision Locked:** Proyek dieksekusi dalam 3 gelombang resmi:
  - **Wave 1 (MVP Kepatuhan 2026–2027):** RME inti (IGD 24 jam, RJ, RI, ICU, OK, VK/Perinatologi, Klinik Pagoda TB-MDR/TB-RO, TCM/GeneXpert, Bronkoskopi, Spirometri), Farmasi/e-Resep/BCMA, Lab/LIS & PACS `Orthanc`, *Bridging* Wajib (SATUSEHAT 6 modul/10 resource, BPJS VClaim/Antrol/Aplicare/i-Care, E-Klaim NCC deterministik, SITB, SIRS/SIRANAP/SIKNAS, BSrE TTE, Bank BJB RKUD `SNAP BI`, Skema Non-BPJS Jabar), Akuntansi BLUD SAP Akrual (`Permendagri 79/2018` & `77/2020`), dan Remunerasi/TPP.
  - **Wave 2 (Ekspansi & Optimalisasi 2027–2029):** AI Layer 2 *Advisory NLP* + OCR pasca-DPIA Gate #1, Payment Hub `VLAN-55` (`PCI-DSS v4.0.1` + `ECR-EDC`), Bridging `JR-Care`, `e-PLKK`, TPA (`POJK 36/2025`), `IEEE 11073 SDC`, serta 3 Modul Quick-Win (`mod_mcu.*` pasca-DPIA Gate #2, `mod_executive.*`, `mod_travel_vac.*`).
  - **Wave 3–4 (Transformasi 2030–2036+):** Aktivasi bertahap hingga 26 modul ekspansi *dormant* sesuai kesiapan izin klinis (`BAPETEN`, `KMK 951/2026`, `Komite Etik`) dan keputusan strategis manajemen RS.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Mengamankan kepatuhan 100% terhadap SE Kemenkes Jan 2027, PP 33/2026, dan SEB 5 Lembaga tanpa terganggu kompleksitas modul masa depan.
  - *Konsekuensi:* Tim produk wajib menegakkan larangan keras (*scope freeze*) agar fitur Wave 2–4 tidak menyusup ke backlog kritis Wave 1.
- **Compliance & Cross-References:** `SE RS.01.04/D/8399/2026`, `PP 33/2026`, `SEB 5 Lembaga 2026`, `PMK 6/2026`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 2 & [`ADR-005`](#adr-005-expansion-module-priority--dormant-architecture).

---

## ADR-002: Primary Tech Stack (`Go 1.27.5` + `Python 3.15` + `React 19.3` + `Next.js 16.5` + `Flutter 3.50` + `PG 18 CNPG` + Sustainable OSS)
- **Status:** Accepted — 12 Desember 2026
- **Context:** Desain SIMRS harus bertahan melampaui 10 tahun operasional (2026–2036+) dan menopang arsip RME 25 tahun hingga 2051+, dengan persyaratan latensi sub-detik di IGD/Farmasi, bebas biaya lisensi perangkat lunak berpemilik (*zero license lock-in*), dukungan standar internasional HL7 FHIR R4/R5, serta kemudahan pemeliharaan oleh tim teknik RSUD.
- **Options Considered:**
  1. **Opsi A — Monolith Skrip Tradisional (PHP/jQuery) dengan DB Tunggal:** Mudah dimulai, tetapi rentan *bottleneck* konkurensi integrasi IoMT/FHIR dan sulit menopang evolusi modular 10 tahun.
  2. **Opsi B — Microservices Terdistribusi Penuh (>25 Layanan Terpisah sejak Day 1):** Memberi isolasi layanan maksimal, tetapi menciptakan kompleksitas operasional berlebihan (*distributed monolith trap*) bagi tim RSUD.
  3. **Opsi C — Hybrid Modular Monolith (`Go 1.27.5`) + Layanan Khusus (`Python 3.15`) + Frontend Web/Mobile Modern + Ekosistem OSS Berkelanjutan (Dipilih):** Menggabungkan kesederhanaan operasi monolith modular yang terpartisi per domain dengan layanan terpisah hanya pada ranah yang memang membutuhkannya (AI/Analitik & Isolasi E-Klaim NCC).
- **Decision Locked:** Stack teknologi utama dikunci pada versi terverifikasi berikut:
  - **Core Backend & Interop Hub:** `Go 1.27.5` (arsitektur *Modular Monolith* terpisah per domain klinis, BLUD ERP, casemix, & hub integrasi).
  - **Layanan Analitik, AI/NLP Lokal & Ekstraksi Dokumen:** `Python 3.15` (dijalankan terpisah dari alur transaksi klinis inti).
  - **Web Frontend Klinis & Portal:** `React 19.3` + `Next.js 16.5 LTS` (dengan kemampuan *Offline-First* `OPFS` khusus terminal IGD).
  - **Aplikasi Mobile & Tablet Lapangan:** `Flutter 3.50.x` (BCMA tablet perawat, gudang farmasi, serta portal dokter/pasien).
  - **Penyimpanan Data & Mesin Pencarian/Analitik:** `PostgreSQL 18` di atas operator `CloudNativePG (CNPG) 1.31.0` + `TimescaleDB 2.32.2` + `pgvector 1.0.0+`; `Valkey 9.2.2` (cache/lock); `NATS JetStream 2.15.3` (antrean/event bus); `Typesense 30.2` (pencarian cepat); `ClickHouse 26.8 LTS` + `DuckDB 2.0.1 LTS` (BI & analitik KIP teragregasi); `Orthanc 1.13.1` (PACS DICOM); `Ceph RGW 20.2.x / SeaweedFS` (S3 WORM `COMPLIANCE Mode`).
  - **Orkestrasi, Aturan, Dokumen & Keamanan OSS:** `Temporal Go SDK v1.52.0`, `cel-go v0.31.0`, `OPA v1.23.1`, `Typst 0.15.1` + `Gotenberg 9.x`, `OpenFeature + Flipt 1.62.1`, `Keycloak 26.8.2`, `Cerbos/OPA`, `OpenBao v2.7.3`, `Cilium 1.20.5`, `Coraza WAF`, `Wazuh 4.14.11`, `Suricata 8.0.8`, `CrowdSec 1.8.3`, `Argo CD 3.6.6`.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Biaya lisensi perangkat lunak inti Rp 0, throughput transaksi Go sangat tinggi untuk `interop-hub`, dan isolasi kegagalan tetap terjaga antara layanan klinis inti dan beban analitik/AI Python.
  - *Konsekuensi:* Tim wajib mematuhi batas antarmuka antar-modul (*internal Go interfaces/contracts*), memelihara audit kerentanan lintas ekosistem (`govulncheck`, `npm audit`, `pip-audit`), serta mengunci *SBOM/Cosign* sebelum rilis ke produksi.
- **Compliance & Cross-References:** `PP 71/2019 Ps. 20`, `PMK 24/2022`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 3 & 6–7, serta [`TEST-STRATEGY.md`](../qa/TEST-STRATEGY.md).

---

## ADR-003: Flagship Claim Optimization Engine INA-CBG/iDRG (Deterministic Wave 1; Advisory AI Wave 2 post-DPIA)
- **Status:** Accepted — 12 Desember 2026
- **Context:** UOBK RSD Sidawangi menangani kasus Paru kompleks (TB-MDR/TB-RO, bronkoskopi, ventilator, efusi/keganasan paru) dan kasus bedah/spesialis berbiaya tinggi yang sangat sensitif terhadap akurasi kode primer/sekunder, derajat keparahan (`Severity Level`), dan *Special CMG*. Transisi nasional ke sistem **`iDRG`** 7-digit (`SE Menkes HK.02.02/MENKES/936/2025` & `KMK HK.01.07/MENKES/177/2026`) serta aturan ketat **Anti-Fraud JKN (`PMK 16/2019`)** menuntut akurasi tinggi tanpa toleransi terhadap *upcoding*.
- **Options Considered:**
  1. **Opsi A — Input Manual Murni di Aplikasi E-Klaim Eksternal:** Rawan *undercoding*, kesalahan kelengkapan bukti penunjang, dan kegagalan paritas SATUSEHAT (`SE RS.01.04/D/8399/2026`).
  2. **Opsi B — AI Generatif Otonom + Simulasi Tarif Rupiah di Layar DPJP:** Melanggar prinsip Anti-Fraud `PMK 16/2019` (mendorong bias *upcoding* finansial dan risiko *leading query*), serta berisiko masuk klasifikasi SaMD (`KMK 951/2026`) tanpa izin edar.
  3. **Opsi C — Mesin Aturan Deterministik Wave 1 + AI Layer 2 Advisory Pasif di Wave 2 Pasca-DPIA (Dipilih):** Mengamankan akurasi koding berbasis bukti klinis nyata terlebih dahulu dengan aturan deterministik, lalu menambah AI penunjang pasif sesudah lolos DPIA Gate #1.
- **Decision Locked:**
  - **Wave 1 (100% Mesin Aturan Deterministik):** Implementasi aturan **`cel-go v0.31.0` / `OPA v1.23.1`** untuk memvalidasi kaidah `ICD-10 2010`, `ICD-9-CM 2010`, `PMK 26/2021` (`MB1–MB5`, aturan `validcode`/`accpdx`/`multiplicity`), `BA Kesepakatan Kemenkes–BPJS`, ketentuan `PMK 3/2023`, dan struktur **`iDRG` (`CL 0–4`)**, termasuk mode *Dual-Running / Shadow Preview* antara `INA-CBG` dan `iDRG` di dalam kontainer terisolasi `ns-eklaim-grouper` (`VLAN-10`).
  - **Wave 2 (AI Layer 2 *Advisory Pasif* — Wajib Lulus DPIA Gate #1):** Layanan NLP lokal (`Python 3.15`) + OCR Tesseract hanya boleh membaca teks untuk mendeteksi *documentation gap* atau memberi saran referensi kandidat kode kepada koder/DPJP dalam panel terpisah dengan wajib *Human-in-the-Loop*.
  - **Pagari Mutlak Anti-Fraud (`Red Line #15`):**
    1. Setiap kode ber-tarif wajib memenuhi **4 Syarat Kumulatif Bukti Klinis** (tertulis DPJP di CPPT, didukung hasil penunjang objektif, memiliki terapi/tindakan terverifikasi di e-MAR/laporan tindakan, dan patuh kaidah koding resmi).
    2. **Dilarang** menampilkan simulasi nilai Rupiah klaim secara *real-time* di layar kerja DPJP (*Prevent Upcoding Bias*).
    3. **Dilarang** menampilkan *leading query* atau melakukan *auto-add diagnosis/procedure* ke dalam CPPT/RME.
    4. Koder/TKMKB bekerja dengan role **`READ_ONLY_CLAIM_EVIDENCE`**, sedangkan seluruh proses klarifikasi & grouping direkam permanen pada **`audit.claim_optimization_ledger`** + S3 WORM.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Mengoptimalkan pendapatan sah BLUD dari dokumentasi klinis yang lengkap, menyiapkan transisi mulus ke `iDRG`, serta memberikan pembuktian anti-fraud yang kuat jika diaudit BPJS Kesehatan, TKMKB, maupun KPK/BPK.
  - *Konsekuensi:* Pemeliharaan tabel aturan `cel-go/OPA` dan pemetaan `BA Kesepakatan` wajib dilakukan secara disiplin oleh tim gabungan Casemix + SIMRS setiap ada regulasi JKN baru.
- **Compliance & Cross-References:** `PMK 16/2019`, `PMK 26/2021`, `PMK 3/2023`, `SE 936/2025`, `KMK 177/2026`, `KMK 951/2026`, `UU PDP Ps. 34`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Red Line #15 & Bab 5–7.

---

## ADR-004: Multi-Payer Bridging & Payment Gateway Phasing (Wave 1 Mandatory/BJB/SNAP BI vs Wave 2 JR/BPJSTK/TPA/ECR-EDC)
- **Status:** Accepted — 12 Desember 2026
- **Context:** UOBK RSD Sidawangi memproses beragam sumber pembiayaan (BPJS Kesehatan JKN, Program Non-BPJS Pemprov Jabar–Pemkab Cirebon, pasien umum/tunai/non-tunai ke RKUD Bank BJB, Jasa Raharja untuk kecelakaan, BPJS Ketenagakerjaan JKK/PAK Paru, serta asuransi swasta/korporasi) sekaligus harus mematuhi `Permendagri 79/2018`, `SNAP BI`, dan `PCI-DSS v4.0.1`.
- **Options Considered:**
  1. **Opsi A — Seluruh Gateway Penjamin & Pembayaran Kartu Diaktifkan di Wave 1:** Berisiko memperluas cakupan audit `PCI-DSS v4.0.1` dan menunda fokus kepatuhan JKN/SATUSEHAT 2027.
  2. **Opsi B — Pentahapan Bridging Penjamin & Pembayaran Berbasis Prioritas Hukum & BLUD (Dipilih):** Mengamankan jalur wajib pemerintah, JKN, dan Bank BJB di Wave 1, lalu memperluas konektor *CoB* komersial & *Payment Hub* kartu di Wave 2.
- **Decision Locked:**
  - **Wave 1 (Wajib Beroperasi):** Seluruh bridging Kemenkes (`SATUSEHAT`, `SITB`, `SIRS/SIRANAP/SIKNAS`, `SISDMK/ASPAK/SISRUJUK`, `BSrE BSSN`), BPJS Kesehatan (`VClaim`, `Antrol`, `Aplicare`, `i-Care`, `E-Klaim NCC`), skema **`PROGRAM_GRATIS_NON_BPJS_JABAR`**, serta Gateway Bank BJB RKUD berbasis standar **`SNAP BI`** (`SHA256withRSA`, `HMAC-SHA512`, `X-TIMESTAMP <= 300s`, `X-EXTERNAL-ID` idempoten HTTP 409) dengan auto-settlement `H+0/H+1`.
  - **Wave 2 (Ekspansi Penjamin & Kartu):** Integrasi API Jasa Raharja (**`JR-Care`**), BPJS Ketenagakerjaan (**`e-PLKK`** untuk JKK & Penyakit Akibat Kerja Paru), Taspen/Asabri, Asuransi Swasta/TPA (**`POJK 36/2025`** & **`POJK 22/2023`**), dan pengaktifan **`VLAN-55` Payment Hub (`PCI-DSS v4.0.1 SAQ A` & `SAQ P2PE-HW` `ECR-EDC`)** dengan orkestrasi *Coordination of Benefit (CoB)*.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Cakupan `PCI-DSS` pada Wave 1 ditekan ke nol untuk data kartu (hanya VA/QRIS *server-to-server* RKUD BJB), mempercepat sertifikasi kesiapan 2027.
  - *Konsekuensi:* Selama Wave 1 sebelum bridging otomatis `JR-Care`/`e-PLKK`/TPA aktif, klaim penjamin sekunder tersebut tetap dicatat rapi melalui modul tagihan *CoB* semi-manual agar riwayat akuntansi BLUD tetap utuh.
- **Compliance & Cross-References:** `Permendagri 79/2018 Ps. 51 & 70`, `SNAP BI` (`SK GBI 23/10/KEP.GBI/2021`), `PCI-DSS v4.0.1`, `UU 33 & 34/1964`, `PP 44/2015`, `POJK 36/2025`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Red Line #4, #9, #13 & Bab 7.3.

---

## ADR-005: Expansion Module Priority (Quick-Win Wave 2 = MCU/Executive/e-ICV; 26 Dormant SPI Modules)
- **Status:** Accepted — 12 Desember 2026
- **Context:** Visi jangka panjang 2026–2036+ mencakup 29 modul pengembangan (`mod_*.*`), yang terdiri atas modul cepat menghasilkan nilai tambah layanan/BLUD dan puluhan modul subspesialis bernilai investasi alat tinggi (Cathlab, Radioterapi, Kedokteran Nuklir, Dialisis, Genomik Paru, Klinik Bergerak, dll.).
- **Options Considered:**
  1. **Opsi A — Membangun dan Mengaktifkan 29 Modul Secara Paralel:** Tidak realistis secara anggaran pengadaan alat medis maupun kapasitas pengembang.
  2. **Opsi B — Tanpa Menyediakan Titik Ekspansi pada Arsitektur Awal:** Akan memaksa perubahan struktur inti tabel RME dan event bus ketika layanan baru RS Paru/Subspesialis dibuka pada 2028–2036.
  3. **Opsi C — 3 Modul Quick-Win Wave 2 + 26 Modul Dormant Terstruktur (Dipilih):** Mengaktifkan modul bernilai balik cepat di Wave 2 sementara menjaga 26 modul lain siap secara arsitektural dalam status *dormant* terkunci.
- **Decision Locked:**
  - **Wave 2 Quick-Win (Hanya 3 Modul):** (1) `mod_mcu.*` (Portal MCU Korporasi & Hiperkes — wajib lulus **DPIA Gate #2** dan *Red Line #10* pembatasan diagnosis mentah ke HRD), (2) `mod_executive.*` (Dasbor Eksekutif Direksi berbasis data agregat `ClickHouse` bebas PII), dan (3) `mod_travel_vac.*` (Vaksinasi Internasional & `e-ICV` terintegrasi `SINKARKES`).
  - **26 Modul Dormant (Wave 3–4, 2030–2036+):** `mod_cathlab.*`, `mod_iccu.*`, `mod_cardio_diag.*`, `mod_chemo.*`, `mod_radiotherapy.*`, `mod_mdt.*`, `mod_palliative.*`, `mod_nucmed.*`, `mod_btkv.*`, `mod_stroke.*`, `mod_endoscopy.*`, `mod_urology.*`, `mod_dialysis.*`, `mod_sleeplab.*`, `mod_pft_adv.*`, `mod_genomics.*`, `mod_hbot.*`, `mod_nicu_picu.*`, `mod_child_dev.*`, `mod_ivf.*`, `mod_geriatric.*`, `mod_wound_aesthetic.*`, `mod_transplant.*`, `mod_homecare.*`, `mod_academic.*`, dan `mod_mobile_clinic.*`. Seluruhnya tetap **nonaktif total (*dormant*)** di balik *feature flag* **`OpenFeature + Flipt 1.62.1`** dan **Gerbang Kepatuhan/Izin (`License/Capability Gate`)** hingga terpenuhinya izin operasional terkait (`BAPETEN`, `PMK 812/2010`, `DPIA Gate #4`, `Komite Etik`).
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Mendorong kemandirian pendapatan BLUD melalui MCU korporasi dan layanan vaksinasi perjalanan pada Wave 2 tanpa memperbesar beban pemeliharaan atau permukaan kerentanan pada Wave 1.
  - *Konsekuensi:* UI dan endpoint modul *dormant* tidak boleh diekspos di rute produksi atau menu pengguna sampai *flag* dan izin regulasi aktif secara resmi.
- **Compliance & Cross-References:** `PMK 6/2026 Ps. 12`, `UU PDP Ps. 34`, `Per-02/MEN/1980`, `BAPETEN PP 33/2007`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Red Line #10, #12, #14 & Bab 5.

---

## ADR-006: 100% Source Code Ownership & Internal + Dedicated Team + AI-Assisted Workflow
- **Status:** Accepted — 12 Desember 2026
- **Context:** Proyek berskala >10 tahun memerlukan kelincahan merespons perubahan regulasi Kemenkes, BPJS Kesehatan, Pemprov Jawa Barat, dan temuan audit secara cepat tanpa terhambat lisensi vendor tertutup atau biaya *change request* eksesif.
- **Options Considered:**
  1. **Opsi A — Lisensi SaaS / Vendor Tertutup (*Closed Source*):** Cepat di awal namun berisiko tinggi menimbulkan *vendor lock-in*, pembatasan hak modifikasi, dan ketidakpatuhan kontrol kode sumber SPBE.
  2. **Opsi B — Pengembangan Tim Internal Penuh Tanpa Bantuan Eksternal:** Terbatas oleh kapasitas SDM TI operasional RS yang saat ini juga merangkap pemeliharaan infrastruktur harian.
  3. **Opsi C — 100% Kepemilikan Kode Sumber oleh RS/Pemprov Jabar dengan Tim Gabungan Internal + Tim Dedikasi + Alur Kerja *AI-Assisted* Terkontrol (Dipilih):** Mengombinasikan kecepatan tim pengembang dedikasi dengan transfer pengetahuan dan kendali penuh tim internal RS.
- **Decision Locked:**
  - Seluruh *source code*, skema database, konfigurasi IaC, *pipeline* CI/CD, dan dokumentasi arsitektur berstatus **100% milik UOBK RSD Sidawangi / Pemerintah Provinsi Jawa Barat**.
  - Eksekusi menggunakan model **Internal IT RS + Tim Pengembang Dedikasi** (*mandatory knowledge transfer, pairing, & joint code review*) berbantuan alur kerja *AI-assisted engineering* dengan pagar keamanan mutlak: dilarang mengirim data pasien nyata, rahasia konfigurasi (`OpenBao`), maupun kode terlarang ke AI publik (`Red Line #1`); setiap *merge* wajib lolos tinjauan rekayasa manusia, pengujian unit/integrasi otomatis, `govulncheck`/`npm audit`, serta pemindaian `Trivy`.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Kemandirian strategis jangka panjang dan keselarasan penuh dengan tata kelola perangkat lunak pemerintah daerah (`Perpres 95/2018` SPBE).
  - *Konsekuensi:* Kontrak kerja sama tim dedikasi wajib mencantumkan klausul penyerahan penuh hak kekayaan intelektual (*IP assignment*), penyimpanan eksklusif pada repositori Git milik institusi, dan kewajiban pendampingan pengambilalihan (*handover*).
- **Compliance & Cross-References:** `Perpres 95/2018`, `PP 71/2019`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 1 & Red Line #1.

---

## ADR-007: Dedicated Sidawangi Deployment + Multi-Facility Ready (`facility_id` + RLS Day 1)
- **Status:** Accepted — 12 Desember 2026
- **Context:** UOBK RSD Sidawangi beroperasi sebagai entitas BLUD mandiri di Kab. Cirebon. Namun dalam peta jalan 10 tahun, pemerintah provinsi dapat membuka unit layanan satelit, klinik bergerak (*mobile clinic* TB/Paru), atau mereplikasi sistem ke RSUD jejaring Jawa Barat lainnya.
- **Options Considered:**
  1. **Opsi A — Skema Single-Facility Hardcoded Tanpa Kolom Fasilitas:** Lebih ringkas di awal, tetapi membutuhkan perombakan basis data dan API total apabila ada unit cabang/satelit baru.
  2. **Opsi B — Infrastruktur Multi-Tenant SaaS Lintas RS sejak Wave 1:** Menambah kerumitan pemisahan Pengendali Data `UU PDP` dan risiko kebocoran data lintas-entitas pada fase krusial 2027.
  3. **Opsi C — Deployment Terdedikasi RSD Sidawangi + Kesiapan Multi-Fasilitas (`facility_id` + RLS sejak Hari Pertama) (Dipilih):** Isolasi operasional dan hukum penuh per instansi dengan fondasi skema siap ekspansi.
- **Decision Locked:** Klaster produksi diimplementasikan secara **terdedikasi** untuk UOBK RSD Sidawangi (kejelasan Pengendali Data tunggal di bawah Direktur RSD Sidawangi), sementara pada tingkat skema database (`PostgreSQL 18`), seluruh tabel entitas klinis, antrean, inventaris, keuangan BLUD, dan log audit wajib menyertakan kolom **`facility_id`** yang diproteksi kebijakan **`Row-Level Security (RLS)`** dan propagasi konteks `Keycloak/Cerbos` sejak Hari Pertama.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Nol risiko lintas-*tenant* antar rumah sakit saat ini, sekaligus menghemat biaya penulisan ulang arsitektur saat pembukaan unit satelit atau replikasi jejaring RSUD Pemprov Jabar.
  - *Konsekuensi:* Setiap kueri basis data dan *migration script* wajib melewati verifikasi otomatis keberadaan `facility_id` serta pengujian kebijakan RLS di `TEST-STRATEGY.md`.
- **Compliance & Cross-References:** `UU PDP Ps. 20 & 35`, `PP 71/2019`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 4 & 6.

---

## ADR-008: Hybrid Sovereign On-Premise HA (4-Node Proxmox/Ceph/K8s) + Warm DR PDN/Diskominfo Jabar + LTO-9
- **Status:** Accepted — 12 Desember 2026
- **Context:** Layanan IGD 24 jam, Ruang Isolasi TB-MDR, PACS Radiologi, dan farmasi tidak boleh berhenti akibat kegagalan satu server maupun gangguan internet ke luar RS. Di samping itu, `PP 71/2019 Ps. 20` mewajibkan PSE Lingkup Publik menempatkan sistem dan data elektronik di wilayah Indonesia, sedangkan proyeksi penyimpanan mencapai `~180–215 TB raw (10 tahun)` dan `~477 TB (25 tahun)`.
- **Options Considered:**
  1. **Opsi A — 100% Public Cloud Komersial:** Menimbulkan biaya operasional keluar-masuk data (khususnya citra PACS DICOM) yang tinggi dalam 10 tahun dan ketergantungan mutlak pada jalur internet WAN untuk layanan IGD.
  2. **Opsi B — On-Premise Lokal Saja Tanpa DR Luar Lokasi:** Rentan kehilangan data apabila terjadi bencana fisik lokal (kebakaran/gempa/banjir) di lokasi Cirebon.
  3. **Opsi C — Hybrid Sovereign On-Premise HA + Warm DR PDN/Diskominfo Jabar + Arsip Pita LTO-9 *Air-Gapped* (Dipilih):** Menggabungkan kecepatan dan kedaulatan *on-premise* HA dengan ketahanan bencana geografis dan imutabilitas pita jangka panjang.
- **Decision Locked:**
  - **Produksi Inti On-Premise HA:** Klaster **4-Node `Proxmox VE 9.3`** menjalankan penyimpanan terdistribusi **`Ceph 20.2`** (3-tier: NVMe Hot, Capacity Warm, S3 Object Lock WORM `COMPLIANCE Mode`) serta klaster Kubernetes (**`Talos v1.14.8` / `RKE2 v1.37.3`**) dengan **`CloudNativePG 1.31.0`** (`PostgreSQL 18` HA), `OpenBao v2.7.3`, `Harbor Air-Gapped`, dan `Argo CD 3.6.6`. Kontainer **`E-Klaim NCC`** diisolasi penuh pada namespace **`ns-eklaim-grouper` (`VLAN-10`)** dengan `Cilium mTLS`, *read-only rootfs*, `debounce 30–60s`, dan `PriorityClass: low-batch-casemix`.
  - **Warm Disaster Recovery (DR):** Replikasi asinkron terenkripsi ke node DR berdaulat di **Pusat Data Nasional (PDN) atau Data Center Diskominfo Pemprov Jawa Barat** (`RPO < 5 menit`, `RTO < 15 menit` untuk failover DR; `RPO 0`, `RTO < 30 detik` untuk HA lokal).
  - **Perlindungan Ransomware & Retensi 25 Tahun (3-2-1-1-0):** Perpustakaan pita **`LTO-9` WORM** *air-gapped* (*pull-based* dari **`VLAN-60`**) dengan duplikasi salinan fisik di brankas tahan api terpisah di dalam yurisdiksi RI.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Menjamin kepatuhan kedaulatan data `PP 71/2019 Ps. 20`, ketahanan layanan IGD 24 jam bahkan saat internet putus, isolasi kebisingan beban *grouper* klaim, dan efisiensi biaya penyimpanan PACS/RME 25 tahun.
  - *Konsekuensi:* Mengharuskan pemeliharaan fisik ruang server (UPS redundan, genset RS, pendingin presisi, dan perjanjian konektivitas VPN/MPLS ke PDN/Diskominfo Jabar) beserta jadwal *restore drill* triwulanan.
- **Compliance & Cross-References:** `PP 71/2019 Ps. 20`, `PMK 24/2022 Ps. 39`, `Perpres 95/2018`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 7–8, dan [`INFRA-DEPLOYMENT-RUNBOOK.md`](../ops/INFRA-DEPLOYMENT-RUNBOOK.md).

---

## ADR-009: Data Migration Strategy (`Full Historical ETL Migration + Parallel Run 14–30 Days`)
- **Status:** Accepted — 12 Desember 2026
- **Context:** Peralihan dari sistem pencatatan/SIMRS terdahulu ke SIMRS baru membawa ribuan berkas pasien aktif—khususnya pasien TB-MDR/TB-RO dengan regimen obat panjang di Klinik Pagoda, pasien rawat jalan kronis, citra PACS historis, serta saldo stok obat/kas/piutang JKN BLUD yang wajib diaudit BPK tanpa celah.
- **Options Considered:**
  1. **Opsi A — *Clean-Slate* (Migrasi Master Data Saja tanpa Riwayat Klinis):** Membahayakan keselamatan pasien (hilangnya riwayat resistensi obat TB & alergi di sistem baru) dan memaksa staf mencari-cari arsip lama saat pasien datang.
  2. **Opsi B — *Hard Cutover* Seketika (Tanpa *Parallel Run*):** Risiko kegagalan rekonsiliasi saldo kas/farmasi atau salah pemetaan koding klaim yang dapat melumpuhkan layanan IGD dan kasir.
  3. **Opsi C — *Full Historical ETL Migration + Parallel Run 14–30 Hari* (Dipilih):** Menjamin keutuhan riwayat medis & akuntansi sekaligus memvalidasi kinerja operasional sistem baru secara terukur sebelum pemutusan sistem lama.
- **Decision Locked:**
  - **Full Historical ETL Pipeline:** Seluruh master pasien (dengan proses EMPI anti-duplikasi NIK/IHI/No. RM lama), riwayat episode/diagnosis/alergi/obat TB-RO, hasil lab/PACS (`Orthanc`), dan saldo awal akuntansi BLUD (`SAP Akrual`), piutang penjamin, serta stok gudang farmasi diekstraksi, dinormalisasi ke FHIR/skema `PG 18`, dan dimigrasikan penuh dengan verifikasi *checksum SHA-256* + uji sampel manual lintas unit.
  - **Parallel Run Terkendali `14–30 Hari`:** Menjelang peralihan penuh (*cutover*), dijalankan masa uji operasional paralel selama **14 hingga 30 hari** dengan rekonsiliasi harian antara keluaran klaim, stok farmasi, mutasi kas RKUD Bank BJB, dan laporan IGD terhadap sistem sebelumnya. *Cutover* final hanya disahkan apabila memenuhi ambang toleransi **`0%` selisih saldo kas/stok/piutang** dan **`0` kehilangan transaksi IGD/TB-RO**.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Menjaga kesinambungan keselamatan pasien kronis Paru dan menjamin opini wajar tanpa pengecualian pada transisi laporan keuangan BLUD.
  - *Konsekuensi:* Memerlukan penjadwalan beban kerja tambahan sementara selama 14–30 hari (*migration war-room* bersama RM, Farmasi, Keuangan, dan IT) serta penetapan aturan *source-of-truth* harian agar tidak terjadi inkonsistensi entri ganda.
- **Compliance & Cross-References:** `PMK 24/2022 Ps. 39`, `PP 71/2010` (`SAP Akrual`), `KMK 1596/2024 MRMIK`, [`INFRA-DEPLOYMENT-RUNBOOK.md`](../ops/INFRA-DEPLOYMENT-RUNBOOK.md), dan [`TEST-STRATEGY.md`](../qa/TEST-STRATEGY.md).

---

## ADR-010: IoMT & Peripherals Phasing (Wave 1 LIS/PACS/ZPL/FRISTA vs Wave 2 `IEEE 11073 SDC` & `ECR-EDC`)
- **Status:** Accepted — 12 Desember 2026
- **Context:** UOBK RSD Sidawangi mengoperasikan keragaman perangkat medik dan periferal di puluhan ruangan (Lab Analisator, TCM/GeneXpert, Modalitas Radiologi/CT/CR, printer label gelang/obat ZPL, pembaca biometrik FRISTA BPJS, monitor pasien ICU/IGD, serta terminal pembayaran kartu).
- **Options Considered:**
  1. **Opsi A — Mengotomatiskan Seluruh Protokol IoMT & ECR-EDC di Wave 1:** Memerlukan pengujian perangkat keras beragam vendor monitor ICU dan kepatuhan `PCI-DSS P2PE` kartu secara bersamaan, yang membahayakan jadwal peluncuran MVP 2027.
  2. **Opsi B — Tanpa Integrasi Alat Sama Sekali di Wave 1:** Meningkatkan kesalahan transkripsi manual hasil Lab/TCM dan melanggar efisiensi alur RME.
  3. **Opsi C — Pentahapan IoMT & Periferal Terfokus (Dipilih):** Mengintegrasikan jembatan klinis & kepatuhan paling berdampak di Wave 1, lalu menambahkan streaming ICU `IEEE 11073 SDC` & `ECR-EDC` di Wave 2.
- **Decision Locked:**
  - **Wave 1 (Wajib Aktif di `VLAN-30/40`):** Integrasi **LIS dua arah (`ASTM / HL7 v2.x`)** mencakup alat **TCM/GeneXpert** terhubung ke RME & `SITB`, **PACS DICOM (`Orthanc 1.13.1`)** untuk Radiologi/Bronkoskopi, cetak termal langsung **ZPL/ESC-POS** (gelang identitas pasien SKP 1, label sampel lab, dan e-tiket BCMA farmasi), pembaca **Smartcard/NFC**, serta perangkat biometrik **FRISTA BPJS Kesehatan**.
  - **Wave 2 (Otomatisasi Lanjut):** Integrasi *streaming* otomatis monitor vital & ventilator ICU/IGD/Isolasi berbasis standar **`IEEE 11073 SDC`** ke `TimescaleDB`, serta integrasi terminal kasir **`ECR-EDC` (`SAQ P2PE-HW`)** di zona terisolasi **`VLAN-55`**.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Menghilangkan salah input hasil Lab/TCM dan foto rontgen sejak Hari Pertama tanpa memperlambat rilis Wave 1 oleh ketergantungan pengadaan konektor monitor ICU lama.
  - *Konsekuensi:* Pada Wave 1, pencatatan tanda vital dan parameter ventilator di ICU/IGD tetap dimasukkan secara terstruktur melalui formulir cepat *flowsheet* di UI perawat sebelum tersambung otomatis di Wave 2.
- **Compliance & Cross-References:** `KMK 1596/2024 SKP 1 & PAP`, `BAPETEN PP 33/2007`, `PCI-DSS v4.0.1`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 7.1.

---

## ADR-011: UI/UX & Field Auth (`Clinical Precision Editorial + Night-Shift Adaptive #0F172A Deep Pulmonary Teal`, FIDO2/Smartcard NFC, Tablet Flutter BCMA)
- **Status:** Accepted — 12 Desember 2026
- **Context:** Layanan IGD 24 jam, ruang isolasi tekanan negatif TB-MDR, ICU, dan instalasi farmasi menuntut antarmuka bebas gangguan (*zero clutter*), nyaman dibaca saat jaga malam, aman dioperasikan dengan sarung tangan medis, serta tidak mendorong kebiasaan berbahaya seperti berbagi akun karena proses autentikasi yang lambat.
- **Options Considered:**
  1. **Opsi A — Antarmuka Terang Generik + Login Username/Password Berulang:** Menyebabkan silau mata pada shift malam, kebisingan visual akibat dekorasi tidak fungsional, dan memicu staf meninggalkan sesi terbuka atau berbagi password.
  2. **Opsi B — Sistem Desain Khusus Klinis (`Clinical Precision Editorial + Night-Shift Adaptive`) + Autentikasi Cepat (`FIDO2/NFC`) + Tablet `Flutter 3.50` BCMA + `OPFS Offline-First` IGD (Dipilih):** Menjadikan ergonomi klinis, pencegahan kesalahan medis (*SKP*), dan keamanan *Zero Trust* saling memperkuat.
- **Decision Locked:**
  - **Sistem Desain & Aksesibilitas:** Mengadopsi **`Clinical Precision Editorial`** dengan palet **Deep Pulmonary Teal** dan mode **`Night-Shift Adaptive (#0F172A)`** sesuai standar kontras **`WCAG 2.2 AA`** — bebas estetika *template* generik/dekorasi berlebih (*Anti-AI-Slop*).
  - **Autentikasi Cepat Lapangan:** Stasiun kerja klinis (`VLAN-40`) mendukung **Smartcard/NFC Tap-Card** serta **`FIDO2/WebAuthn` hardware token** untuk pergantian pengguna cepat dan penguncian sesi otomatis (`idle timeout 120–180 detik (2–3 menit)`).
  - **Mobilitas & Ketahanan Sesaat:** Perawat bangsal & petugas gudang farmasi memakai aplikasi tablet **`Flutter 3.50.x`** untuk verifikasi barcode **BCMA/e-MAR** (*5 Benar Pemberian Obat*), sedangkan terminal Web **`React 19.3` RME SPA (`apps/simrs-desk` + `Serwist 9.x` + `SQLite Wasm 3.55.0` OPFS)** di **IGD** menerapkan strategi **`Offline-First OPFS`** agar triase dan catatan gawat darurat tetap tersimpan aman secara lokal dan otomatis tersinkronisasi saat konektivitas Wi-Fi/LAN pulih (sementara **`Next.js 16.5 LTS`** digunakan untuk **`apps/patient-portal-kiosk`**).
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Menurunkan kelelahan mata pada shift malam, menghilangkan praktik berbagi login demi kepatuhan `UU PDP` & `STARKES SKP/MRMIK`, serta menjaga ketangguhan triase IGD.
  - *Konsekuensi:* Mewajibkan pengadaan pembaca NFC/FIDO2 dan tablet bangsal pada paket pengadaan perangkat keras Wave 1, serta kebijakan pembersihan otomatis penyimpanan lokal `OPFS` sesudah sinkronisasi sukses & *logout* guna menjaga kerahasiaan data pasien.
- **Compliance & Cross-References:** `KMK 1596/2024 SKP & PKPO`, `UU PDP Ps. 35`, `WCAG 2.2 AA`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 6.1, dan [`TEST-STRATEGY.md`](../qa/TEST-STRATEGY.md).

---

## ADR-012: Complete Post-Brainstorming SDLC Documentation Suite + Local Git Initialization (`v1.0.0-blueprint`)
- **Status:** Accepted — 12 Desember 2026
- **Context:** Proyek berskala multi-tahun dan lintas-tim (klinis, hukum/PDP, keuangan BLUD, integrasi pemerintah, infrastruktur, QA) rentan mengalami ketidakselarasan kontrak API, celah kepatuhan, serta hilangnya jejak alasan keputusan apabila langsung memasuki fase penulisan kode tanpa dokumentasi resmi dan kontrol versi sejak awal.
- **Options Considered:**
  1. **Opsi A — Mulai Coding Segera dan Menulis Dokumentasi Belakangan:** Hampir selalu menghasilkan kesenjangan antara kode produksi, keamanan data, dan kewajiban audit STARKES/BPK/BSSN.
  2. **Opsi B — Menyelesaikan Seluruh Suite Dokumentasi SDLC `v1.0.0-blueprint` dan Menginisialisasi Repositori Git Lokal Sebelum Kode Produksi Wave 1 (Dipilih):** Mengunci kontrak teknis, tata kelola keamanan, strategi uji, serta penelusuran versi sejak titik nol.
- **Decision Locked:**
  - Sebelum penulisan kode aplikasi Wave 1 dimulai, seluruh paket dokumentasi SDLC resmi diselesaikan secara utuh tanpa penanda belum rampung ataupun *placeholder*, disinkronkan pada versi SemVer **`v1.0.0-blueprint`**, meliputi: `AGENTS.md`, `README.md`, `CHANGELOG.md`, `.gitignore`, `.env.example`, `ARCHITECTURE.md`, `DESIGN.md`, `docs/research/00–10`, `docs/business/MRD.md`, `docs/business/BRD.md`, `docs/product/PRD.md`, `docs/product/FRD.md`, `docs/architecture/TDD.md`, `docs/architecture/DATA-MODEL.md`, `docs/architecture/API-SPEC.md`, `docs/governance/SECURITY-COMPLIANCE.md`, `docs/adr/ADR-001-to-012-DECISION-LOG.md`, `docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md`, `docs/qa/TEST-STRATEGY.md`, serta `docs/IMPLEMENTATION-ROADMAP.md`.
  - Seluruh repositori diinisialisasi menggunakan **Git lokal** dengan `.gitignore` ketat (memastikan nol kredensial, `.env*`, kunci privat `*.pem`/`*.key`, atau data pasien mentah pernah masuk ke riwayat Git) serta penandaan tag SemVer konsisten pada setiap pencapaian rilis.
- **Consequences & Trade-Offs:**
  - *Keuntungan:* Memberikan sumber kebenaran tunggal (*Single Source of Truth*) yang siap diaudit oleh Direktur RS, Komite Medis, DPO, Inspektorat/BPK, maupun pengembang baru di tahun-tahun mendatang.
  - *Konsekuensi:* Setiap perubahan besar pasca-pengesahan blueprint harus diajukan secara resmi melalui penerbitan `ADR-013+` dan pembaruan serempak pada `CHANGELOG.md` serta dokumen kontrak terdampak.
- **Compliance & Cross-References:** `Perpres 95/2018` (SPBE), `KMK 1596/2024 MRMIK & TKRS`, `ISO/IEC 27001:2022 A.5`, [`SECURITY-COMPLIANCE.md`](../governance/SECURITY-COMPLIANCE.md) Bab 1 & 10.

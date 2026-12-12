# Market & Regulatory Requirements Document (MRD) — Mega Project SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat (2026–2036+)

**Dokumen:** `docs/business/MRD.md`  
**Versi:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat *(Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon 45558)*  
**Status:** Disetujui (*Aligned with ADR-001 s.d. ADR-012 & Dossier Riset `00`–`10`*)

---

## 1. Ringkasan Eksekutif & Profil Kelembagaan

**UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat** merupakan fasilitas pelayanan kesehatan rujukan milik Pemerintah Provinsi Jawa Barat yang berada pada titik transformasi historis, regulatif, dan pasar regional:

1. **Identitas Hukum & Transformasi Nomenklatur:**
   - Berakar historis sebagai *Sanatorium Sidawangi* (1939) dan *Rumah Sakit Paru Provinsi Jawa Barat* (Kelas B), institusi ini ditetapkan menerapkan Pola Pengelolaan Keuangan Badan Layanan Umum Daerah (**PPK-BLUD**) penuh melalui **Keputusan Gubernur Jawa Barat No. 900/Kep.1218-Yansos/2016** (22 November 2016).
   - Melalui **Keputusan Gubernur Jawa Barat No. 445/Kep.41-Dinkes/2026** (30 Januari 2026), nomenklatur institusi resmi berubah menjadi **Rumah Sakit Daerah (RSD) Sidawangi** di bawah koordinasi Dinas Kesehatan Provinsi Jawa Barat sebagai Unit Organisasi Bersifat Khusus (**UOBK**), menandai perluasan mandat dari RS khusus paru murni menjadi RS daerah dengan layanan spesialistik menyeluruh.
2. **Profil Kapasitas & Layanan Inti Saat Ini:**
   - Kapasitas operasional awal berkisar **~138+ tempat tidur** (terdiri atas VIP, Kelas I, Kelas II, Kelas III, ICU, dan **8 TT Ruang Isolasi Tekanan Negatif** untuk kasus infeksi *airborne* / TB-RO) dengan proyeksi ekspansi bertahap menuju **200–250 TT** selaras pemenuhan 12 kriteria **Kelas Rawat Inap Standar (KRIS)**.
   - **Layanan Unggulan Paru & Respirasi:** **Klinik Pagoda TB-MDR/TB-RO**, diagnostik molekuler **Cepheid GeneXpert (TCM)**, kultur MGIT/LPA/DST, Bronkoskopi, Spirometri, Terapi Inhalasi, Klinik Berhenti Merokok, dan Rehabilitasi Respirasi.
   - **Layanan RS Komprehensif:** IGD 24 jam, ICU/HCU, Instalasi Bedah Sentral (IBS/OK), Perinatologi & Kebidanan (VK PONEK), Poliklinik Penyakit Dalam, Bedah Umum, Bedah Anak, Orthopedi, Kardiologi, Anak, Obgyn, Gigi, Mata, THT-KL, Saraf, Psikiatri, Laboratorium lengkap (PK, PA, Mikrobiologi, BDRS), Radiologi (DR/CR, CT-Scan, USG), dan Farmasi 24 jam.

---

## 2. Dinamika Pasar Regional: Ciayumajakuning & Koridor Industri Rebana

Kebutuhan pasar terhadap sistem informasi rumah sakit modern di UOBK RSD Sidawangi dibentuk oleh dua kekuatan demografis dan ekonomi utama di Jawa Barat bagian timur:

### 2.1 Pusat Rujukan Respirasi Wilayah Ciayumajakuning
- RSD Sidawangi memikul peran sebagai simpul rujukan penyakit paru dan Tuberkulosis Resistan Obat (TB-MDR/TB-RO) bagi wilayah **Ciayumajakuning** (Kabupaten Cirebon, Kota Cirebon, Kabupaten Indramayu, Kabupaten Majalengka, dan Kabupaten Kuningan) serta wilayah perbatasan Jawa Barat–Jawa Tengah.
- Perawatan TB-RO menuntut kesinambungan jangka panjang (6–24 bulan dengan regimen **BPaLM/BPaL** maupun individual), pelacakan kepatuhan berobat (*DOT/VOT*), pemantauan efek samping obat aktif (*MESO*, QTcF EKG, fungsi hati/ginjal, audiometri), serta integrasi *single-input* ke **SITB Kemenkes** tanpa membebani klinisi dengan entri ganda.

### 2.2 Pertumbuhan Koridor Metropolitan Rebana (`Perpres No. 87 Tahun 2021`)
- Berdasarkan **Perpres No. 87 Tahun 2021**, kawasan **Rebana (Cirebon–Patimban–Kertajati)** yang mencakup 7 kabupaten/kota (Kab. Subang, Sumedang, Indramayu, Majalengka, Kab. Cirebon, Kota Cirebon, dan Kuningan) dipacu menjadi koridor industri manufaktur, logistik maritim (**Pelabuhan Patimban**), dan konektivitas udara (**Bandar Udara Internasional Jawa Barat / BIJB Kertajati**).
- Dampak langsung pada permintaan pasar layanan kesehatan di UOBK RSD Sidawangi meliputi:
  1. **Kesehatan Kerja, MCU Korporasi & PAK Paru:** Meningkatnya ribuan tenaga kerja pabrik/logistik membuka pasar langsung layanan **Medical Check-Up (MCU) massal**, pemeriksaan fungsi paru/audiometri okupasi, serta penanganan **Penyakit Akibat Kerja (PAK) Paru** (Silikosis, Asbestosis, Pneumokoniosis, Asma Kerja) di bawah skema **e-PLKK BPJS Ketenagakerjaan**.
  2. **Trauma & Kegawatdaruratan Koridor Tol/Industri:** Peningkatan mobilitas di koridor Tol Cipali–Cisumdawu meningkatkan kasus kecelakaan lalu lintas dan kerja yang membutuhkan koordinasi penjaminan real-time **Jasa Raharja (`JR-Care` / IRSMS)** -> **BPJS Ketenagakerjaan** -> **BPJS Kesehatan**.
  3. **Mobilitas Internasional (BIJB Kertajati) & Layanan Non-JKN:** Kedekatan dengan BIJB Kertajati memicu permintaan **Vaksinasi Internasional (`e-ICV Sinkarkes`)** untuk pekerja migran, jamaah Umrah/Haji, serta segmen pasien **Klinik Eksekutif / Paviliun Non-JKN** dari kalangan manajerial kawasan industri.

---

## 3. Tenggat Regulasi Mutlak & Penggerak Kepatuhan (2026–2028+)

Proyek SIMRS UOBK RSD Sidawangi bukan sekadar pembaruan perangkat lunak sukarela, melainkan **kewajiban kepatuhan hukum berbatas waktu tegas** dengan konsekuensi penghentian arus kas klaim JKN, sanksi denda administratif, hingga pencabutan izin operasional:

| Tanggal / Tenggat | Instrumen Regulasi | Mandat Kepatuhan & Dampak Bisnis Jika Gagal |
| :--- | :--- | :--- |
| **Berlaku Aktif** *(Baseline Des 2026)* | **UU 17/2023, PP 28/2024, PMK 24/2022, PP 71/2019 Ps. 20, STARKES KMK 1596/2024, KMK 951/2026 (SaMD), PMK 16/2019, PMK 26/2021, PMK 3/2023, Permendagri 79/2018 Ps. 51/70, SNAP BI, PCI-DSS v4.0.1** | RME terintegrasi SATUSEHAT & TTE BSrE; retensi **≥ 25 tahun** (*append-only* tanpa hapus); lokasi sistem/data PSE Publik & Biobank **wajib di Indonesia**; larangan pengendapan kas BLUD di agregator swasta (*auto-settlement* langsung ke **RKUD Bank BJB**); kepatuhan tarif Regional 1 Jabar & Anti-Fraud JKN. |
| **1 Januari 2027** *(Tenggat Segera)* | **SE Dirjen Kesehatan Lanjutan Kemenkes No. RS.01.04/D/8399/2026** *(terbit 4 Desember 2026)* | Batas maksimal pengisian RME oleh DPJP **≤ 1×24 jam (RJ/IGD)** & **≤ 2×24 jam pasca-pulang (RI)**; pengiriman 100% 6 modul/10 *resource* wajib **SATUSEHAT**; dan konsistensi **100% data E-Klaim <-> RME/SATUSEHAT**. |
| **16 Januari 2027** *(Tenggat Segera)* | **PP No. 33 Tahun 2026** *(Pelaksana UU PDP No. 27/2022, Ps. 225)* | Penunjukan **DPO/PPDP**, penyusunan **RoPA** elektronik, pelaksanaan **DPIA wajib** sebelum mengaktifkan AI klinis/casemix/IoMT/MCU, notifikasi *data breach* **≤ 3×24 jam**, serta ancaman denda administratif hingga **2% penerimaan tahunan**. |
| **Juni / Juli 2027** | **SEB 5 Lembaga (30 Juli 2026)** *(Kemenkes, KPK, Kemendagri, BPJS Kesehatan, BSSN)* — **"No RME, No Claim"** | Klaim JKN berbasis dokumen pindaian fisik/manual ditolak menyeluruh; 100% berkas klaim VEDIKA wajib bersumber langsung dari RME elektronik berbasis NIK terintegrasi SATUSEHAT dan bertanda tangan TTE BSrE BSSN. |
| **2026 – 2028** | **Tri-Reformasi JKN: KRIS (`Perpres 59/2024`), iDRG (`SE Menkes 936/2025` & `KMK 177/2026`), & RBKP** | Penataan tempat tidur 12 kriteria **KRIS** (pengecualian ICU/Isolasi/Perina); operasional *dual-running* **INA-CBG + iDRG** (kode 7 digit `MDC–DC–Split–PTD–CL 0–4/9`); serta alur **Rujukan Berbasis Kemampuan Pelayanan (RBKP)** menggantikan rujukan kelas kaku. |
| **12 Juni 2028** *(Tenggat Mutlak)* | **Pasal 83–84 Permenkes No. 6 Tahun 2026 tentang Rumah Sakit** *(diundangkan 12 Juni 2026)* | Pencabutan 21 Permenkes lama (termasuk PMK 82/2013 SIMRS, PMK 1171/2011 SIRS, PMK 40/2022, PMK 755/2011 Komite Medik, & PMK 49/2013 Komite Keperawatan); peralihan ke klasifikasi berbasis **kemampuan pelayanan** (*Dasar/Madya/Utama/Paripurna*) dan kewajiban laporan tahunan Dewan Pengawas ke Kemenkes. |

---

## 4. Segmentasi Pasien, *Payer Mix* & Persyaratan Layanan

SIMRS wajib melayani enam segmen pasien dan penjamin dengan aturan bisnis serta jalur pelaporan berbeda secara simultan:

| Segmen Pasien / Penjamin | Karakteristik & Volume Pasar | Kebutuhan Spesifik pada SIMRS |
| :--- | :--- | :--- |
| **1. Peserta JKN (BPJS Kesehatan — Reguler & Spesialistik)** | Tulang punggung volume pasien (IGD, Poli, Ranap, ICU, IBS, VK). | Bridging VClaim v2, Antrol Task 1–7, FRISTA biometrik, Aplicares KRIS, i-Care, E-Klaim *Dual-Running* (INA-CBG + iDRG) & VEDIKA, aturan naik kelas VIP maks 75% Kls 1 & *hard-block* PBI/Kls 3 (`PMK 3/2023`). |
| **2. Pasien Paru Rujukan & TB-RO (*Klinik Pagoda*)** | Pasien rujukan wilayah Ciayumajakuning dengan durasi pengobatan 6–24 bulan. | Manajemen suspek TB-06 s.d. TB-03, *Single-Input* **SITB**, penandaan obat **OAT dropping Rp0** di klaim JKN (`anti-double-counting`), pemantauan QTcF/audiometri/MESO aktif, **DOT/VOT**, & deteksi dini mangkir (LTFU). |
| **3. Warga Non-BPJS / Jamkesda Lintas Pemda (Kebijakan Okt 2026)** | Warga ber-KTP Jawa Barat yang tidak memiliki BPJS atau kepesertaannya nonaktif di Cirebon & sekitarnya. | Tipe penjamin `PROGRAM_GRATIS_NON_BPJS_JABAR`, cek NIK Dukcapil `32`/`3209` + VClaim anti-*double-funding*, penguncian layanan setara **Kelas III / KRIS**, serta *batch* penagihan terpisah **Pemprov Jabar vs Pemkab Cirebon**. |
| **4. Pekerja Korporasi Industri Rebana (MCU & BPJSTK)** | Pekerja pabrik/logistik dengan risiko paparan debu/bahan kimia paru & kecelakaan kerja. | Portal MCU Korporasi berbatas privasi UU PDP (*tampil Fit/Unfit saja untuk HRD*), alur **e-PLKK BPJSTK** (`KK1–KK3`), dan paket pembuktian 7 langkah **PAK Paru** (*Perpres 7/2019*). |
| **5. Korban Kecelakaan Lalu Lintas (Jasa Raharja & Spillover)** | Pasien IGD dari jalur pantura Cirebon & koridor Tol Cipali–Cisumdawu. | Validasi Laporan Polisi **IRSMS Polri** & e-GL **`JR-Care`**, pelacakan *real-time* plafon santunan PMK 16/2017 (maks. Rp20 juta), dan *auto-spillover* ke BPJSTK/BPJS Kesehatan tanpa input ulang. |
| **6. Pasien Eksekutif, Asuransi Swasta/TPA, Taspen, Asabri & Umum** | Segmen komersial penambah likuiditas BLUD (karyawan swasta, ASN, TNI/Polri, jamaah Kertajati). | Adapter `AdMedika` (*eks-Telkom/Fullerton*), `Mandiri Inhealth` COB, `Owlexa`, Taspen/Asabri; layanan Paviliun Eksekutif & **e-ICV**; pembayaran **`SNAP BI`** (`VA`, `QRIS Dinamis/Tap NFC`, `ECR-to-EDC`) ber-*auto-settlement* Bank BJB + e-Meterai. |

---

## 5. Positioning Kompetitif vs Benchmark Dunia & Nasional

Berdasarkan kajian dokumen `09`, SIMRS konvensional vendor komersial (berlisensi tertutup per tempat tidur dan terpecah antara RME vs Akuntansi BLUD) tidak mampu menjawab kebutuhan 10 tahun RSD Sidawangi. Positioning strategis produk SIMRS ini menggabungkan tiga keunggulan yang disepakati melalui **ADR-001 s.d. ADR-012**:

1. **Adopsi Praktik Terbaik Kelas Dunia Secara Pragmatis (`09`):** Mengadopsi *SmartSet/Order Set* & *Executable Clinical Pathway* ala **Epic/TrakCare**, *Bedside Tablet BCMA* ala **Epic Rover/MEDITECH PoC**, portal pasien dengan *caregiver/PMO proxy* & telefarmasi ala **Singapore Synapxe HealthHub**, *Bed Turnaround Command Center* ala **Johns Hopkins**, serta arsitektur *Zero-Alert-Fatigue* ala **Dedalus ORBIS** — sekaligus mengejar standar nasional **RSUP Persahabatan** (AI CXR TB & *i-ECHO*), **RSCM/Soetomo** (*Command Center*), dan **RSUD Welas Asih/Al Ihsan** (integrasi ekosistem Pemprov Jabar).
2. **Keunggulan "Jantung Rumah Sakit" (*Deterministic + Evidence-Anchored*):** Berbeda dari SIMRS biasa yang menumpuk berkas klaim setelah pasien pulang, sistem ini memadukan **Concurrent Coding H+1/H+3/H+5**, mesin aturan deterministik **BA Kesepakatan Kemenkes–BPJS**, dan **KMKB/VBHC ternormalisasi CMI** untuk menjaga arus kas BLUD sekaligus memproteksi rumah sakit dari sanksi fraud PMK 16/2019.
3. **Kedaulatan Penuh Sumber Kode, Data & Skala Provinsi (`ADR-006`, `ADR-007`, `ADR-008`):** 100% kode sumber menjadi milik UOBK RSD Sidawangi / Pemprov Jawa Barat di atas komponen *open-source* bebas risiko lisensi (`Go 1.27.5`, `PostgreSQL 18 CNPG`, `Valkey`, `OpenBao`, `Ceph/SeaweedFS`, `Flipt`), tersimpan lokal *on-premise* dengan DR di PDN/Diskominfo Pemprov Jabar, dan siap direplikasi ke RSUD Pemprov Jabar lainnya via isolasi `facility_id` + PostgreSQL RLS sejak Hari ke-1.

---

## 6. Matriks Persyaratan Pasar & Regulasi Terstruktur (`MR-001` s.d. `MR-020`)

| ID | Kategori Driver | Pernyataan Kebutuhan Pasar / Regulasi | Target Tenggat | Dokumen & ADR Acuan |
| :--- | :--- | :--- | :--- | :--- |
| **MR-001** | Regulasi Nasional | Kepatuhan penuh SLA RME DPJP (≤1×24j RJ/IGD, ≤2×24j RI), 100% 6 modul/10 resource SATUSEHAT, dan 100% paritas data E-Klaim <-> SATUSEHAT (*SE 8399/2026*). | **1 Jan 2027** | `01`, `02`, `04`, `08`; `ADR-001` |
| **MR-002** | Privasi Data | Pemenuhan UU PDP 27/2022 & PP 33/2026: DPO/PPDP, RoPA, DPIA AI/IoMT, enkripsi field PII + blind index, *masking* diagnosis sensitif, & SOP notifikasi kebocoran ≤72 jam. | **16 Jan 2027** | `01`, `06`; `ADR-003`, `ADR-008` |
| **MR-003** | Klaim JKN | Kesiapan penuh **"No RME, No Claim"** (*SEB 5 Lembaga 30 Jul 2026*): eliminasi berkas scan manual, bundel PDF/A-3 otomatis ber-TTE BSrE BSSN PAdES-LTV. | **Jun/Jul 2027** | `01`, `04`, `08`; `ADR-001` |
| **MR-004** | Reformasi JKN | Dukungan transisi paralel **INA-CBG (PMK 26/2021 & 3/2023)** <-> **iDRG 7-digit (KMK 177/2026)**, manajemen 12 kriteria **KRIS (Perpres 59/2024)**, & validasi rujukan **RBKP**. | **2026–2028** | `02`, `03`, `04`, `10`; `ADR-003` |
| **MR-005** | Tata Kelola RS | Adaptasi **Permenkes 6/2026 Ps. 83–84**: klasifikasi berbasis kemampuan layanan, kredensialing *table-driven* (pengganti PMK 755/2011 & 49/2013), laporan Dewas ke Pemilik & Kemenkes. | **12 Jun 2028** | `01`, `03`; `ADR-001` |
| **MR-006** | Anti-Fraud JKN | Penegakan **PMK 16/2019** dan **4 Syarat Kumulatif Bukti Klinis**: nol *upcoding*, nol *phantom billing*, nol *unbundling*, dan *immutable hash-chained audit trail*. | **Wave 1 MVP** | `01`, `06`, `08`, `10`; `ADR-003` |
| **MR-007** | Keunggulan Paru | Alur end-to-end **Klinik Pagoda TB-RO**: BPaLM/BPaL, QTcF/audiometri/MESO, VOT/PMO, **SITB Single-Input**, GeneXpert LIS bidirectional, & isolasi tekanan negatif (`-2,5 Pa`). | **Wave 1 MVP** | `02`, `04`; `ADR-001`, `ADR-010` |
| **MR-008** | Keuangan BLUD | Kepatuhan **Permendagri 79/2018**, **PP 71/2010 PSAP 13** (7 laporan SAP Akrual + hibah OAT non-kas), **SIPD-RI** (Kepmendagri 900.1.15.5, SP3B–SP2B), & Pergub Remunerasi **33/2023**. | **Wave 1–2** | `03`; `ADR-001`, `ADR-004` |
| **MR-009** | Pembayaran & Kas | Integrasi primer **Bank BJB H2H RKUD + QRIS SNAP BI** dengan wajib *auto-settlement* ke Kas BLUD, diikuti multi-bank SNAP BI & `ECR-to-EDC` (`VLAN-55`, PCI-DSS v4.0.1). | **Wave 1 -> 2** | `01`, `03`, `06`, `07`; `ADR-004`, `ADR-010` |
| **MR-010** | Jaminan Daerah | Dukungan pembiayaan **Layanan Gratis Non-BPJS Pemprov Jabar – Kab. Cirebon** (verifikasi KTP Jabar, kunci Kelas III/KRIS, rekap klaim lintas Pemda anti-*double-funding*). | **Wave 1 MVP** | `03`, `07`; `ADR-001` |
| **MR-011** | Pasar Industri Rebana | Dukungan penjaminan **Jasa Raharja (`JR-Care`/IRSMS)** + *auto-spillover*, **BPJSTK (`e-PLKK 2.0` JKK & PAK Paru)**, serta modul quick-win **MCU Korporasi** patuh UU PDP. | **Wave 2** | `01`, `07`, `09`; `ADR-004`, `ADR-005` |
| **MR-012** | Segmen Komersial | Layanan quick-win **Klinik Eksekutif / Paviliun** + **e-ICV Sinkarkes** serta bridging **TPA/Asuransi** (`AdMedika`, `Inhealth`, `Owlexa`, `Taspen`, `Asabri`). | **Wave 2** | `01`, `07`, `09`; `ADR-004`, `ADR-005` |
| **MR-013** | Retensi Arsip | Penyimpanan rekam medis, dokumen TTE, dan citra DICOM minimal **25 tahun** (*append-only* + S3 WORM `COMPLIANCE Mode`) serta arsip keuangan/pajak minimal **10 tahun**. | **Wave 1 MVP** | `01`, `05`, `06`; `ADR-008` |
| **MR-014** | Kedaulatan Data | Hosting *Primary On-Premise HA* di RSD Sidawangi + *Warm DR* di PDN/Diskominfo Pemprov Jabar tanpa transfer PHI ke cloud publik luar negeri; AI inference 100% *on-prem*. | **Fase 0 -> Wave 2** | `01`, `06`; `ADR-008` |
| **MR-015** | Kontinuitas 24/7 | Ketahanan layanan IGD/Ranap/Farmasi saat ISP putus maupun gangguan LAN melalui arsitektur *on-prem first* + *Offline-First OPFS* + backup **3-2-1-1-0 LTO-9** (SLA 99,95%–99,99%). | **Wave 1 MVP** | `05`, `06`; `ADR-002`, `ADR-008` |
| **MR-016** | UX & Keselamatan | Antarmuka *Clinical Precision Editorial* + *Night-Shift Adaptive* (`#0F172A`, WCAG 2.2 AA), *Patient Context Banner Lock*, *FIDO2/NFC*, & *BCMA Tablet ≥95%* (`EMRAM 7`). | **Wave 1 MVP** | `02`, `05`, `09`; `ADR-011` |
| **MR-017** | Akreditasi Nasional | Pemenuhan standar **STARKES KMK 1596/2024** (11 bab), **13 INM PMK 30/2022** (termasuk Kepatuhan CP ≥ 80%), IKP, ASPAK, & Limbah B3 (Festronik/SIRAJA/SIKELIM). | **Wave 1–2** | `01`, `02`, `03`, `08`; `ADR-001` |
| **MR-018** | Kemandirian Teknis | 100% kepemilikan source code (`ADR-006`) tanpa *vendor lock-in* & bebas lisensi bermasalah (*OpenBao, Ceph/SeaweedFS, Valkey, Flipt*) + siap multi-RS Pemprov Jabar (`facility_id`). | **Fase 0 -> Wave 1** | `05`, `06`; `ADR-002`, `ADR-006`, `ADR-007` |
| **MR-019** | Integritas Transisi | *Full Historical ETL Migration* + *Parallel Run 14–30 Hari* sebelum *cutover* guna menjaga nol kehilangan riwayat TB-RO, saldo piutang, stok FEFO, dan aset BMD. | **Wave 1 Cutover** | `03`, `05`, `06`; `ADR-009` |
| **MR-020** | Ekspansi 10+ Tahun | Kesiapan skema *Plug-and-Play* 26 modul *dormant* (`Cath Lab`, `Kemoterapi/Radioterapi`, `HD`, `Sleep Lab`, `BTKV/Stroke`, `Bus Mobile`, `BGSi WGS`) & *PQC crypto-agility*. | **Wave 3–4 (2030–2036+)** | `05`, `06`, `09`; `ADR-005`, `ADR-008` |

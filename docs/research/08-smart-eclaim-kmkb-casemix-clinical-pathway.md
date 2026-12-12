# Riset & Spesifikasi Arsitektur "Jantung Rumah Sakit": Smart Electronic Claim, KMKB, Casemix (iDRG/INA-CBG) & Executable Clinical Pathway — UOBK RSD Sidawangi (2026–2036+)

**Dokumen:** `docs/research/08-smart-eclaim-kmkb-casemix-clinical-pathway.md`  
**Status:** Final Riset Gelombang 2 — Domain Smart e-Claim, KMKB, Casemix & Clinical Pathway (Desember 2026)  
**Target Horizon Desain:** 2026–2036+ (10+ Tahun)  
**Institusi Target:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (RSUD Khusus Paru Kelas B berstatus BLUD Pemprov Jawa Barat)

---

## Ringkasan Eksekutif

Di era pembiayaan prospektif Jaminan Kesehatan Nasional (**INA-CBG menuju iDRG**), kebijakan **"No RME, No Claim"** (**SEB 5 Lembaga 30 Juli 2026** & **SE Dirjen Keslan Kemenkes No. RS.01.04/D/8399/2026** yang berlaku efektif penuh **1 Januari 2027**), serta penerapan bertahap **KRIS & RBKP** (**Perpres 59/2024** & **KMK No. HK.01.07/MENKES/177/2026**), keberlanjutan finansial dan mutu klinis UOBK RSD Sidawangi ditentukan oleh satu simpul terintegrasi: **Jantung Rumah Sakit** (*Smart e-Claim, KMKB, Casemix, dan Executable Clinical Pathway*).

Secara historis, rumah sakit sering mengalami tiga kegagalan sistemik akibat modul klinis dan modul keuangan berjalan terpisah: (1) **Klaim terhambat di hilir** (*pending rate* tinggi dan *Days in AR* membengkak karena Resume Medis/TTE/hasil lab baru dikejar setelah pasien pulang), (2) **Kehilangan pendapatan sah (*under-coding*) atau risiko sengketa/fraud (*upcoding/phantom billing*)** akibat dokumentasi DPJP tidak mencerminkan fakta komorbiditas/komplikasi (*CC/MCC*) sesuai **Berita Acara (BA) Kesepakatan Kemenkes–BPJS Kesehatan**, dan (3) **Pembengkakan biaya tak terdeteksi (*silent deficit*)** karena tidak ada kendali utilisasi harian saat pasien masih dirawat.

Dokumen ini merancang arsitektur tertutup (*closed-loop*) yang memadukan eksekusi **Clinical Pathway** langsung ke order klinis RME, telemetri **KMKB Real-Time** di ruang perawatan, **Concurrent Coding & CDI** sejak hari pertama rawat inap, **Hybrid Deterministic Rules Engine** (memverifikasi ratusan aturan BA Kesepakatan & "No RME, No Claim" sebelum klaim dikirim), **Multi-Payer e-Claim Hub** (BPJS/VEDIKA, JR-Care, e-PLKK, TPA, Non-BPJS Pemprov Jabar–Pemkab Cirebon), hingga rekonsiliasi otomatis Bank BJB dan umpan balik ke **Remunerasi Jaspel** serta **Supply Chain**. Untuk bedah teknis mendalam atas mekanika **INA-CBG (PMK 26/2021 & PMK 3/2023)**, **iDRG 7-digit (`MDC–DC–Split–PTD–CL`)**, **7 Pilar Optimalisasi Klaim Sah (*Ethical Revenue Integrity*)**, dan **6+ studi kasus klinis-koding khas RSD Sidawangi**, rujuk dokumen pasangan [10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md).

---

## 1. Arsitektur "Jantung Rumah Sakit" (*Closed-Loop Revenue, Clinical Quality & Cashflow Integrity*)

### 1.1 Alur Terpadu End-to-End (*Closed-Loop Telemetry*)

```mermaid
flowchart LR
    A["1. Admisi & RME Klinis<br/>(IGD/Poli/RI/ICU/IBS)"] --> B["2. Executable Clinical Pathway<br/>(Order Set H1–HN + Varian)"]
    B --> C["3. Auto-Charge & KMKB Telemetry<br/>(Billing Riil + ABC Unit Cost vs Plafon)"]
    C --> D["4. Concurrent Coding & CDI<br/>(H+1/H+3/H+5 Live Review)"]
    D --> E["5. Smart Pre-Claim Gate<br/>(No RME No Claim + BA Kesepakatan + Anti-Fraud)"]
    E --> F["6. Auto-Bundler PDF/A-3 TTE &<br/>Multi-Payer e-Claim Hub"]
    F --> G["7. Pencairan & Rekonsiliasi<br/>3-Arah Bank BJB"]
    G --> H["8. Remunerasi Jaspel BLUD &<br/>Replenishment Pengadaan Obat/BHP"]
    H -.->|"Feedback CMI, Profitabilitas iDRG & Mutu"| B
```

### 1.2 Prinsip Rekayasa Inti

1. **Shift-Left Quality & Revenue Integrity (*Concurrent, Bukan Retrospektif*)**: Penjaminan kelayakan klaim, kelengkapan bukti klinis, dan pengawasan biaya dilakukan **saat pasien masih aktif dirawat** (H+1, H+3, H+5), bukan seminggu setelah pasien pulang.
2. **Single Source of Truth Antar-Domain**: Satu episode perawatan memiliki `encounter_id` tunggal yang mengikat dokumen RME (SATUSEHAT), mutasi stok farmasi/implan (FEFO), baris ledger billing BLUD, dan payload klaim E-Klaim/multi-payer.
3. **Hybrid Rules + Traceable Evidence AI**: Aturan verifikasi klaim (BA Kesepakatan Kemenkes–BPJS, aturan iDRG/ICS, SLA "No RME, No Claim") dieksekusi oleh **mesin aturan deterministik berversi (`cel-go` / OPA Rego)** yang dapat diaudit baris demi baris, sementara AI/NLP hanya bertindak sebagai asisten ekstraksi fakta yang **wajib menautkan tautan bukti primer RME** (*zero ungrounded suggestion*).
4. **Pemisahan Ketat Beban Komputasi**: Evaluasi *real-time* per pasien berjalan berbasis event (*event-driven*), sedangkan analisis massal (simulasi *ABC Unit Cost*, *Peer Profiling* berbobot CMI, tren varian CP lintas tahun) berjalan di atas klaster **OLAP (ClickHouse / DuckDB)** tanpa mengganggu latensi IGD/ICU.

---

## 2. Smart Electronic Claim Engine (Target *First-Pass Clean Claim Rate* > 95%)

Mesin Smart Electronic Claim bekerja dalam **6 Tahap Berantai (*6-Stage Pipeline*)** untuk mengejar standar kinerja tertinggi (*Top Performer*): **First-Pass Clean Claim Rate (CCR) ≥ 95%** dan **Pending Rate < 2%**.

### 2.1 Stage 1 — *Pre-Admission & Admission Eligibility Gate*

Sebelum atau tepat pada saat registrasi pasien di loket/IGD/Anjungan Mandiri, mesin eligibilitas melakukan pengecekan serentak dalam < 2 detik:
- **Validasi Multi-Payer**:
  - **BPJS Kesehatan (VClaim + Frista Biometrik)**: Status kepesertaan aktif, kelas hak perawatan (atau status **KRIS**), pengecekan aturan **RBKP (Rujukan Berbasis Kemampuan Pelayanan)** sesuai **KMK No. HK.01.07/MENKES/177/2026** (memastikan rujukan FKTP/SATUSEHAT Rujukan sesuai kompetensi layanan Paru/spesialistik RSD Sidawangi), serta blokir otomatis permintaan naik kelas VIP apabila peserta berstatus **PBI / Kelas 3** (PMK 3/2023).
  - **Jasa Raharja (`JR-Care` + IRSMS Korlantas)** & **BPJS TK (`e-PLKK`)**: Untuk kasus trauma/kecelakaan lalu lintas atau kerja, mengaktifkan mode *First Payer* Jasa Raharja dan *auto-spillover* plafon.
  - **Asuransi Swasta / TPA (`AdMedika`, `Mandiri Inhealth`, `Owlexa`, dll.) & COB**: Pengecekan *e-GL*, *benefit sub-limit*, serta aturan *Coordination of Benefit (COB)*.
  - **Program Layanan Gratis Non-BPJS Pemprov Jabar – Pemkab Cirebon (Kebijakan Okt 2026)**: Validasi NIK/KTP domisili Jawa Barat bagi warga tidak ber-BPJS/nonaktif untuk penguncian skema layanan setara Kelas III/KRIS.
- **Deteksi Dini Readmisi ≤ 30 Hari**:
  - Saat admisi rawat inap, sistem memindai riwayat rawat inap pasien di RSD Sidawangi dalam **≤ 30 hari** terakhir.
  - Apabila diagnosis masuk/keluhan utama identik atau beririsan dengan episode sebelumnya, sistem langsung menampilkan **Alert Readmisi Pra-Rawat** kepada DPJP IGD/Poli & Casemix disertai **Checklist 4 Pengecualian Sah Readmisi** sesuai regulasi JKN:
    1. Kondisi kegawatdaruratan akut baru sesuai kriteria gawat darurat.
    2. Eksaserbasi/kekambuhan penyakit kronis (misalnya PPOK, Asma berat, Gagal Jantung, TB-MDR dengan komplikasi baru).
    3. Tindakan/prosedur lanjutan yang memang terjadwal bertahap secara medis (*staged procedure*).
    4. Episode sebelumnya berasal dari FKRTL berbeda atau rujukan naik kompetensi.
  - Jika masuk salah satu pengecualian, DPJP wajib menuliskan justifikasi klinis eksplisit sejak lembar Asesmen Awal agar klaim tidak ditolak/dipending oleh VEDIKA BPJS.

### 2.2 Stage 2 — *Live Concurrent Coding & Concurrent Review* (H+1, H+3, H+5 Saat Pasien Masih Dirawat)

Daripada menunggu pasien pulang (yang menyebabkan 70% keterlambatan pengajuan klaim dan hilangnya catatan komplikasi), tim Koder & Dokter Casemix mendapat **Antrean Kerja Harian (*Concurrent Worklist*)**:
- **Checkpoint Otomatis**:
  - **H+1 (≤ 24 jam admisi)**: Verifikasi kecocokan Asesmen Awal Medis, diagnosis kerja awal, hasil triase/IGD, SEP, dan aktivasi *Clinical Pathway* yang sesuai.
  - **H+3 (72 jam perawatan)**: Pengecekan keselarasan CPPT, hasil Lab/Mikrobiologi/TCM GeneXpert/Radiologi/CT-Thorax yang baru terbit, serta pemetaan kandidat diagnosis sekunder sementara (*working CC/MCC*).
  - **H+5 & Pra-Pulang (*Pre-Discharge*)**: Pemeriksaan kelengkapan tindakan (Bronkoskopi, WSD, Operasi IBS, ICU/Ventilator/HFNC), verifikasi draf Resume Medis, serta sinkronisasi awal *pre-grouper* terhadap biaya berjalan.
- **Live CDI Nudges (*Non-Leading Clinical Prompt*)**:
  - Saat hasil penunjang kritis masuk ke RME (contoh: AGD menunjukkan `PaO2 < 60 mmHg` atau `PaCO2 > 45 mmHg` dengan pH asidosis respiratorik, laktat serum meningkat, `Hb < 8 g/dL` disertai order transfusi PRC, atau albumin turun drastis disertai asesmen gizi ADIME), sistem menampilkan **CDI Card** di antarmuka DPJP agar DPJP mengevaluasi apakah kondisi tersebut merupakan komorbiditas/komplikasi aktif yang perlu didokumentasikan eksplisit.
  - Apabila Koder menemukan keraguan (misal hasil kultur sputum positif atau foto toraks menunjukkan efusi pleura masif yang belum tertulis di Resume), Koder mengirim **Structured Query** ke inbox tugas DPJP langsung di RME; **Koder dilarang mutlak mengubah diagnosis klinis tanpa sign-off TTE DPJP**.

### 2.3 Stage 3 — *Dual-Engine Smart Grouper* (INA-CBG + iDRG + Special CMG + Grounded AI)

- **Eksekusi Paralel (*Dual-Running* KMK 177/2026)**:
  - Mesin Casemix memanggil kedua modul grouper secara simultan untuk setiap episode JKN:
    1. **INA-CBG Grouper** (tarif pembayaran aktif selama masa transisi 2026): Kode 4-digit alfanumerik (`Severity Level I–III`) + **Special CMG / Top-Up** (*Special Procedures*, *Special Drugs* termasuk obat kronis/kemoterapi bila tersedia, *Special Investigations*, *Special Prosthesis* seperti implan orthopedi/stent, serta kelompok *Subacute* dan *Chronic Care*).
    2. **iDRG / INA-Grouper** (persiapan penuh pasca uji coba 2026): Kode **7-digit numerik** (`MDC - Disease Cluster - Patient Type - Complexity Level`), **Complexity Level 0–4** berbasis matriks *CC/MCC* (*ICD-10-IM*, *ICD-9-CM-IM*, *ICS*), perluasan MDC (MDC 10, 31, 32, 34, 35, 90), serta **Grouping Stage 2** (`topup_codes` dengan pemisah `#`).
- **AI Coding Assistant Berbasis Bukti Teraudit (*Traceable Evidence Link*)**:
  - Lapisan NLP/AI (berjalan *on-premise* sesuai UU PDP & PP 33/2026) membaca CPPT, laporan operasi, hasil lab, dan bacaan radiologi untuk merekomendasikan kandidat kode ICD-10-IM dan ICD-9-CM-IM beserta dampak *Complexity Level* CC/MCC-nya.
  - **Aturan Wajib Anti-Halusinasi**: Setiap saran kode dari AI **wajib** menyertakan *evidence anchor* yang dapat diklik Koder (misal: `[Bukti: Hasil Lab PK #L202612-0041 tgl 10 Des 2026 — Hb 6,8 g/dL; Order Transfusi PRC 2 kolf terverifikasi]`). Saran AI yang tidak memiliki tautan bukti primer RME otomatis dibuang (*filtered out*).
- **Rujukan Pendalaman Dual-Grouper & Optimalisasi Klaim Sah:** Rincian struktur kode 4-blok INA-CBG vs 7-digit iDRG (`MDC–DC–Split–PTD–CL 0–4/9`), algoritma *PCCL & CC/MCC Exclusion Matrix*, validasi `validcode`/`accpdx`/`multiplicity`, aturan reseleksi **MB1–MB5** & *Dagger-Asterisk*, **7 Pilar Optimalisasi Klaim Sah** (*Undercoding Eliminator, Live CC/MCC Radar, PDx Sequencing, Ventilator `96.71/96.72` + NIV `93.90` + HFNC `93.96` + Special CMG Capture, What-If Simulator, Gate, & CMI Recovery*), serta **6 studi kasus paru/non-paru Sidawangi** dibahas lengkap pada [10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md).

### 2.4 Stage 4 — *Smart Pre-Claim Deterministic Rules Engine*

Seluruh berkas klaim yang telah dikoding wajib melewati **3 Lapisan Gerbang Deterministik** (berbasis *versioned rules* `cel-go`/OPA Rego yang dapat diperbarui Tim Casemix tanpa *redeploy* aplikasi):

#### A. Gerbang Kepatuhan "No RME, No Claim" (SEB 5 Lembaga 30 Juli 2026 & SE Dirjen Keslan RS.01.04/D/8399/2026)
1. **SLA Ketepatan Waktu RME DPJP**: Validasi *timestamp* bahwa catatan klinis/CPPT dan Resume telah dilengkapi DPJP **≤ 1×24 jam** (Rawat Jalan & IGD) atau **≤ 2×24 jam** (Rawat Inap) sejak layanan/pulang.
2. **TTE BSrE BSSN Valid**: Resume Medis Pulang, Laporan Operasi, dan Surat Keterangan Medis wajib terverifikasi sertifikat elektronik BSrE yang valid (*OCSP/CRL checked*).
3. **100% SATUSEHAT Resource & Encounter Parity**: Sistem memeriksa status pengiriman *Integration Hub Outbox* untuk memastikan 6 modul utama & seluruh *resource* wajib SATUSEHAT (`Encounter`, `Condition`, `Procedure`, `MedicationDispense`, `Observation`, `DiagnosticReport`) berstatus `ACKNOWLEDGED_200`, serta memeriksa bahwa **100% kode ICD-10 utama/sekunder dan prosedur di E-Klaim identik dengan RME/SATUSEHAT**.

#### B. Katalog Aturan Koding Berita Acara (BA) Kesepakatan Kemenkes–BPJS Kesehatan
Mesin aturan memeriksa validitas bukti klinis objektif sebelum klaim dikunci (`claim_final`), dengan fokus prioritas pada kasus unggulan UOBK RSD Sidawangi:

| Topik / Kasus BA Kesepakatan | Aturan Validasi Deterministik di Pre-Claim Engine | Status & Eskalasi Jika Gagal |
| :--- | :--- | :--- |
| **Sepsis (`A41.x` / `R57.2` vs `R65`)** | Wajib ditemukan di RME: (1) skor klinis infeksi sistemik (SIRS/qSOFA/SOFA), (2) bukti permintaan/hasil **kultur darah** (atau bukti kondisi darurat sebelum kultur keluar), dan (3) riwayat pemberian **antibiotik spektrum luas adekuat** (misal karbapenem/sefalosporin gen-4/piperacillin-tazobactam) di e-MAR/BCMA. Jika antibiotik tidak adekuat/kriteria tak terpenuhi -> prompt evaluasi kode `R65` (SIRS). | **Warning / Hold Koding** -> Kirim query otomatis ke DPJP & Koder. |
| **Gagal Napas (`J96.x`) & Penggunaan HFNC / Ventilator** | Ditegakkan dengan bukti **AGD** / penurunan saturasi kritis **disertai** catatan tatalaksana oksigenasi/bantuan napas yang memadai. Sistem menegaskan aturan BA Kesepakatan bahwa **gagal napas tanpa ventilator tetap sah dikoding sebagai diagnosis sekunder** apabila memenuhi kriteria klinis dan tatalaksana di RME; untuk penggunaan **HFNC**, wajib melampirkan *flowsheet* observasi ICU/HCU dan kode prosedur ICD-9-CM dukungan napas non-invasif yang sesuai. | **Soft-Block** bila bukti AGD atau lembar observasi terapi O2/HFNC tidak terlampir. |
| **Syok (`R57.x` — Kardiogenik / Hipovolemik / Sepsis)** | Wajib ada pencatatan parameter hemodinamik objektif pada flowsheet TTV IGD/ICU (misal **TD < 90 mmHg tanpa inotropik** atau **< 80 mmHg dengan inotropik/vasopresor**, plus EF < 50% bila syok kardiogenik) dan bukti pemberian cairan/vasopresor di e-MAR. | **Hold Koding** bila syok dikode tanpa jejak TTV hipotensi maupun terapi syok. |
| **Anemia (`D64.9` / Spesifik)** | **Dilarang dikode** sebagai diagnosis sekunder apabila hanya berupa temuan laboratorium ringan tanpa intervensi. Wajib ada bukti **tatalaksana aktif** selama dirawat (transfusi PRC terverifikasi BDRS atau preparat besi parenteral/terapi spesifik di e-MAR) dan tertulis di Resume Medis. | **Auto-Drop / Flag** jika terdeteksi kode `D64.9` tanpa baris transfusi atau terapi koreksi anemia. |
| **Malnutrisi (`E40–E46`) vs *Cachexia* (`R64`)** | Kode malnutrisi wajib disertai hasil skrining gizi (MST/StrongKids/IMT/Z-score) dan **Asuhan Gizi ADIME** + intervensi diet/nutrisi terukur. Menegakkan aturan *excludes* ICD-10 antara `R64` (*Cachexia*) dan kode malnutrisi spesifik (misal kombinasi **TB dengan malnutrisi/marasmus `E41`** sesuai dokumentasi klinis). | **Flag Verifikasi Gizi** bila kode malnutrisi muncul tanpa formulir ADIME. |
| **Efusi Pleura (`J90` vs `C78.2`) & Pungsi (`34.91`) / WSD (`34.04`)** | Kode sekunder keganasan pleura **`C78.2` HANYA lolos jika hasil Patologi Anatomi / Sitologi cairan pleura positif sel ganas**; bila negatif/tidak terbukti ganas, sistem mengarahkan ke **`J90`** (atau `A15.6` untuk pleuritis TB). Untuk tindakan, sistem memeriksa konsistensi antara **Pungsi Pleura (`34.91`)** vs **Pemasangan WSD (`34.04`)** dan mewajibkan laporan tindakan ter-TTE serta melarang duplikasi klaim pungsi bersamaan dengan paket WSD tanpa indikasi klinis terpisah. | **Hard-Block** kode `C78.2` bila tidak ada hasil sitologi positif ganas yang tertaut. |
| **Pneumonia & PPOK (`J44.0` vs Kode Terpisah)** | Jika DPJP menuliskan PPOK eksaserbasi dengan infeksi saluran napas bawah akut/pneumonia bersamaan, mesin koding menyarankan penggunaan kode kombinasi **`J44.0`** sesuai kaidah ICD-10 dan BA Kesepakatan agar tidak dipending sebagai pemecahan kode. | **Coding Guidance Alert** pada panel Koder. |
| **Tuberkulosis & TB-MDR (`A15–A19` / Klinik Pagoda)** | Wajib memiliki ID register/status pelaporan **SITB Kemenkes**, hasil **TCM GeneXpert / BTA / LPA / Kultur**, serta validasi bahwa obat **OAT program dropping** bertarif **Rp 0** di `tarif_rs` (anti-*double counting*). | **Hard-Block** bila pasien TB aktif belum memiliki ID/pelaporan SITB. |
| **Kontrol Rawat Jalan (`Z09` / `Z51`) & Kronis** | Pasien kontrol rutin pasca-perawatan/tindakan atau kontrol penyakit kronis di poli wajib memposisikan kode **`Z09`** (*follow-up*) atau **`Z51`** (misal `Z51.1` kemoterapi, `Z51.5` paliatif) sebagai **Diagnosis Utama** dan penyakit dasarnya sebagai **Diagnosis Sekunder** sesuai PMK 26/2021 & BA Kesepakatan. | **Auto-Prompt Reorder** urutan diagnosis di layar Koder RJ. |
| **Bronkoskopi (`33.22` / `33.23` / `33.24`) & Bedah IBS** | Wajib tertaut dengan Laporan Tindakan Bronkoskopi/Laporan Operasi ber-TTE BSrE serta hasil biopsi PA (`33.24`) apabila kode biopsi digunakan. | **Hard-Block** bila kode prosedur invasif diklaim tanpa dokumen laporan tindakan. |

#### C. Validasi Finansial & Anti-Fraud (PMK No. 16 Tahun 2019)
- **Kelengkapan 16 Komponen `tarif_rs`**: Memastikan total komponen `tarif_rs` pada payload JSON E-Klaim sama persis (`Rp 0 variance`) dengan ledger billing bayangan RS (setelah mengecualikan obat program OAT Rp0).
- **Zero-Phantom-Billing & Anti-Unbundling**: Memastikan setiap prosedur bedah/penunjang memiliki jejak digital nyata (MPPS/RIS, LIS verified, BCMA, atau log kamar OK) dan mendeteksi pemecahan tindakan yang seharusnya masuk dalam satu paket (*unbundling*).

### 2.5 Stage 5 — *Smart Auto-Bundler PDF/A-3 TTE & Multi-Payer e-Claim Hub*

- **Auto-Bundler PDF/A-3**: Setelah lulus Stage 4, generator dokumen (*Typst / Gotenberg*) menyatukan berkas secara terstruktur dalam format **PDF/A-3** dengan *bookmark* standar **VEDIKA BPJS Kesehatan** (Cover Klaim -> SEP -> Resume Medis ber-TTE BSrE -> Laporan Operasi/Bronkoskopi/WSD ber-TTE -> Hasil Lab/TCM/Sitologi/Radiologi -> Billing RS Rincian -> Dokumen Pendukung Jasa Raharja/Consent Naik Kelas VIP).
- **Multi-Payer e-Claim Hub**: Satu antarmuka Casemix mengirimkan berkas elektronik ke kanal tujuan masing-masing (terintegrasi penuh dengan layanan *Integration Hub*):
  1. **BPJS Kesehatan (E-Klaim INA-CBG/iDRG & VEDIKA)** via web service JSON terenkripsi (`new_claim` -> `set_claim_data` -> `grouper` stage 1 & 2 -> `claim_final` -> `send_claim_online`).
  2. **Jasa Raharja (`JR-Care`)** dengan lampiran LP IRSMS & e-Billing plafon.
  3. **BPJS Ketenagakerjaan (`e-PLKK`)** untuk kasus JKK & Penyakit Akibat Kerja (PAK) Paru.
  4. **Asuransi Swasta / TPA (`AdMedika`, `Mandiri Inhealth`, `Owlexa`, dll.)** dengan pemisahan otomatis rincian COB & *masking* diagnosis sensitif sesuai izin pasien (UU PDP).
  5. **Klaim Layanan Gratis Non-BPJS Pemprov Jabar – Pemkab Cirebon** dengan rekapitulasi *batch* per domisili KTP kabupaten/kota asal.

### 2.6 Stage 6 — *Denial Management, Pending/Dispute SLA Tracker & Cash Reconciliation*

- **Taksonomi Akar Masalah Pending/Dispute VEDIKA**: Setiap status `PENDING` atau `DISPUTE` yang ditarik dari BPJS/Penjamin otomatis diklasifikasikan ke dalam 5 kategori akar masalah: `(1) Administrasi/SEP/Eligibilitas`, `(2) Kelengkapan RME/TTE`, `(3) Perbedaan Koding/BA Kesepakatan`, `(4) Sengketa Indikasi Medis/TKMKB`, dan `(5) Readmisi/COB/Spillover`.
- **Workflow Perbaikan Ber-SLA (≤ 3×24 Jam)**: Sistem langsung membentuk *task* tindak lanjut ke pihak yang bertanggung jawab (DPJP untuk klarifikasi klinis/revisi addendum RME; Koder untuk koreksi koding; Petugas Pendaftaran untuk perbaikan SEP), melacak pengajuan **Klaim Susulan**, hingga mengarsipkan **Berita Acara (BA) Layak** hasil pembahasan TKMKB/BPJS sebagai referensi pembelajaran aturan *Pre-Claim* berikutnya.
- **Cash Reconciliation**: Begitu dana masuk ke rekening BLUD **Bank BJB**, mutasi rekening koran H2H otomatis dicocokkan dengan daftar nomor klaim pada Berita Acara Layak/Pembayaran, menutup status siklus klaim menjadi `CAIR_TEREKONSILIASI` dan melepaskan hak distribusi ke modul **Remunerasi Jaspel BLUD**.

---

## 3. KMKB (Kendali Mutu & Kendali Biaya) & *Utilization Review* (UR) Engine

Berlandaskan **UU No. 40/2004 (SJSN)**, **Perpres No. 82/2018 Pasal 87**, **Permenkes No. 71/2013 Pasal 38**, dan **Peraturan BPJS Kesehatan No. 8/2016**, modul KMKB berfungsi sebagai kokpit bagi **Tim Kendali Mutu dan Kendali Biaya (TKMKB) Internal RS** untuk menyeimbangkan dua tujuan yang sering bertentangan: **kesembuhan pasien berstandar tinggi** dan **efisiensi biaya operasional BLUD**.

### 3.1 *Live Cost-vs-Tariff Telemetry* (Traffic Light EWS di Ruang Rawat & TKMKB)

Setiap hari pada pukul 01:00 WIB dan secara reaktif setiap kali ada order obat/tindakan bernilai besar, mesin KMKB membandingkan:
- **Sisi Biaya Aktual**: **Billing Riil RS Berjalan** (berdasarkan tarif layanan BLUD) dan **Estimasi ABC Unit Cost Riil** (harga pokok obat/BMHP + jasa pelaksana + overhead harian ruang perawatan/ICU).
- **Sisi Pendapatan Paket**: **Plafon Estimasi Tarif INA-CBG** dan **Simulasi iDRG** kelas hak peserta berdasarkan diagnosis sementara + tindakan hingga hari perawatan ke-$N$.

Tampilan *Traffic Light Early Warning System (EWS)* muncul langsung pada **Ward Census Board** perawat/DPJP dan **Dashboard TKMKB**:
- **Hijau (`< 70%` plafon klaim)**: Aman dan terkendali.
- **Kuning (`70% – 90%` plafon klaim)**: Peringatan dini kepada DPJP dan Kepala Ruangan saat *morning huddle/visite*, disertai daftar **Top 3 Cost Drivers** (contoh: *"42% biaya terserap pada antibiotik non-Fornas & pemeriksaan CT-Scan ulang; sisa estimasi margin Rp 1,4 juta"*).
- **Merah (`> 90%` atau `> 100%` plafon klaim)**: Memicu tiket otomatis **Concurrent Utilization Review (UR)** oleh TKMKB Internal untuk memverifikasi dua kemungkinan: (1) apakah memang terjadi perburukan klinis/komplikasi baru yang sah menaikkan *Severity / Complexity Level* (segera dokumentasikan di RME), atau (2) apakah terjadi pemborosan sumber daya (*over-utilization*) yang dapat dikendalikan secara klinis tanpa mengurangi keselamatan pasien.

### 3.2 *Utilization Review (UR)* & *LOS Bottleneck Tracker*

1. **Deteksi *Over-Utilization***:
   - **Duplikasi Penunjang**: Alert otomatis saat muncul order pemeriksaan laboratorium identik (misal darah lengkap, elektrolit, SGOT/SGPT) atau foto toraks berulang dalam jendela waktu `< 24–48 jam` tanpa perubahan status klinis/perintah ICU yang mendesak (meminta konfirmasi alasan klinis sebelum order dikirim ke LIS/RIS).
   - **Kendali Obat Non-Fornas / High-Cost**: Ketika DPJP meresepkan obat di luar Formularium Nasional (Fornas) atau antibiotik lini cadangan (kategori *Reserve* PPRA) untuk pasien JKN, CDSS menampilkan **estimasi dampak biaya terhadap sisa plafon CBG/iDRG** sekaligus menawarkan alternatif ekuivalen terapeutik yang masuk Fornas/Formularium RS.
2. **Deteksi *Under-Utilization* (Penjaga Mutu Klinis)**:
   - Kendali biaya yang keliru (*under-treatment*) membahayakan pasien dan memicu readmisi. Sistem memberi sinyal merah kepada Komite Mutu & TKMKB apabila pasien gagal menerima tindakan/terapi wajib sesuai *Clinical Pathway* (misal pasien pneumonia berat tanpa kultur sputum/darah awal, atau pasien TB-MDR tanpa monitoring EKG QTc/fungsi hati sesuai jadwal).
3. ***LOS (Length of Stay) Bottleneck Tracker***:
   - Melacak keterlambatan operasional non-klinis yang memperpanjang lama rawat inap (*avoidable bed-days*) di UOBK RSD Sidawangi:
     - **Bottleneck Penunjang**: Hasil bacaan Radiologi/CT-Scan atau Patologi Anatomi melebihi SLA waktu tunggu.
     - **Bottleneck Konsul & IBS**: Jawaban konsul antar-spesialis > 24 jam atau penundaan jadwal operasi IBS karena kamar operasi penuh/persiapan pra-anestesi belum lengkap.
     - **Bottleneck Proses Pulang (*Discharge Delay*)**: Waktu antara DPJP klik `Boleh Pulang` hingga pasien benar-benar keluar tempat tidur (dipecah per fase: menunggu Resume TTE DPJP -> menunggu obat pulang Depo Farmasi RI -> menunggu finalisasi kasir/administrasi penjamin).

### 3.3 *Value-Based Healthcare (VBHC)* & *Peer Profiling* Adil Berbasis CMI

Evaluasi kinerja KSM (Kelompok Staf Medis) dan DPJP tidak boleh menggunakan rata-rata biaya mentah (*raw cost per patient*), karena dokter sub-spesialis Paru/ICU yang menangani kasus gagal napas, sepsis, atau TB-MDR berat wajar memiliki biaya lebih tinggi daripada kasus ringan. Oleh karena itu, sistem menggunakan **Normalisasi CMI (*Case Mix Index*)**:

$$\text{CMI-Adjusted Cost Index}_d = \frac{\text{Rata-rata Biaya Riil per Pasien}_{d}}{\text{CMI}_{d} \times \text{Benchmark Biaya Standar RS}}$$

Dengan **CMI** dihitung dari rata-rata bobot (*cost weight*) INA-CBG/iDRG seluruh pasien yang ditangani oleh DPJP/KSM $d$. Hasilnya dipetakan dalam **Matriks 4 Kuadran Value-Based Healthcare**:
- **Sumbu Y (Mutu Outcome Klinis)**: Gabungan angka kesembuhan/stabilitas pulang, tingkat komplikasi/HAIs rendah, angka readmisi ≤ 30 hari rendah, kepatuhan CP, dan skor kepuasan pasien.
- **Sumbu X (Efisiensi Biaya Ternormalisasi CMI)**: Rasio kesesuaian biaya riil terhadap plafon klaim per unit CMI.
- **4 Kuadran Tindak Lanjut**:
  1. **Kuadran I (*High Quality, High Efficiency — Star Performers*)**: Dijadikan *role model* penyusunan Clinical Pathway standar & mendapat bobot penuh KPI Remunerasi.
  2. **Kuadran II (*High Quality, High Cost*)**: Audit utilisasi pola peresepan/penunjang bersama TKMKB untuk mencari peluang efisiensi tanpa menurunkan mutu.
  3. **Kuadran III (*Low Quality, High Efficiency*)**: Waspada potensi *under-utilization* / pemulangan terlalu dini (*premature discharge*).
  4. **Kuadran IV (*Low Quality, High Cost*)**: Prioritas pembinaan klinis terstruktur oleh Komite Medik & Direksi.

---

## 4. Executable Clinical Pathway (CP) Generasi Baru

Di banyak rumah sakit, *Clinical Pathway* hanya menjadi dokumen PDF di rak akreditasi yang diisi manual di akhir perawatan. Dalam rancangan SIMRS ini, **Executable Clinical Pathway** adalah **mesin orkestrasi klinis harian yang hidup di dalam RME**.

### 4.1 Arsitektur *Workflow & Order Set* Harian (Hari 1 s.d. Hari N)

- **Pemicuan Otomatis saat Admisi**: Ketika DPJP menetapkan Diagnosis Kerja saat admisi rawat inap (misal *Pneumonia Berat* atau *Efusi Pleura dengan WSD*), sistem menawarkan aktivasi template **Executable CP** yang sesuai.
- **Eksekusi Harian Multidisiplin (*Dag-Based Daily Care Matrix*)**:
  Untuk setiap hari rawat (`Hari 1`, `Hari 2`, ..., `Hari N`), CP secara langsung men-generate tugas dan *draft order* siap tanda tangan bagi masing-masing Profesional Pemberi Asuhan (PPA):
  1. **Medis / DPJP (CPOE)**: Paket order lab awal/serial, radiologi, terapi empiris Fornas/Fornas RS, konsultasi penunjang.
  2. **Keperawatan (3S PPNI: SDKI-SLKI-SIKI)**: Paket asesmen keperawatan, monitoring TTV/EWS/nyeri, perawatan WSD/oksigenasi/isolasi airborne.
  3. **Farmasi Klinis**: Telaah resep, rekonsiliasi obat, monitoring interaksi & efek samping (MESO).
  4. **Gizi Klinis (ADIME)**: Skrining gizi awal, penetapan diet standar penyakit (misal TKTP bagi pasien TB/Malnutrisi), evaluasi asupan harian.
  5. **Rehabilitasi & Edukasi Terintegrasi**: Jadwal fisioterapi dada/mobilisasi dini serta *checklist* edukasi pasien/keluarga.
  6. **Discharge Criteria Gates**: Kriteria objektif klinis kapan pasien layak pulang (misal bebas demam ≥ 24 jam, SpO2 ≥ 92–94% tanpa oksigen tambahan atau target stabil PPOK, drain WSD minimal/ekspansi paru penuh pada foto toraks kontrol).

### 4.2 Katalog Prioritas Clinical Pathway UOBK RSD Sidawangi

Mencakup **5 penyakit prioritas nasional INM (Permenkes 30/2022)** (TB, Hipertensi, Diabetes Melitus, HIV, Keganasan) sekaligus kasus unggulan Paru & layanan komprehensif Sidawangi:

| Kategori CP | Daftar Clinical Pathway Prioritas | Fokus Kendali Mutu & Biaya Spesifik |
| :--- | :--- | :--- |
| **Unggulan Paru & Respirasi** | 1. **TB Paru dengan Komplikasi** (Hemoptisis, Efusi, Gagal Napas)<br>2. **TB-RO / TB-MDR Rawat Inap** (Klinik Pagoda & Isolasi Tekanan Negatif)<br>3. **Pneumonia Berat / CAP**<br>4. **PPOK Eksaserbasi Akut**<br>5. **Asma Akut Berat / Status Asmatikus**<br>6. **Efusi Pleura Masif / Pneumotoraks (Prosedur WSD)**<br>7. **Kanker Paru / Prosedur Bronkoskopi Diagnostik & Terapeutik** | - Pengaturan isolasi tekanan negatif (`-2,5 Pa`) & edukasi kepatuhan OAT/VOT.<br>- Pemantauan EKG QTc/fungsi hati/ginjal pada regimen TB-RO.<br>- Penggunaan kode kombinasi `J44.0` (PPOK + infeksi bawah) & bukti sitologi `C78.2` vs `J90`.<br>- Evaluasi foto toraks kontrol & pelepasan WSD tepat waktu untuk menekan *avoidable LOS*. |
| **Penyakit Dalam & Intensif** | 8. **Sepsis & Syok Sepsis**<br>9. **Demam Berdarah Dengue (DBD)**<br>10. **Hipertensi Krisis / DM Komplikasi Akut** *(mendukung portofolio INM)* | - *Sepsis Bundle 1-Jam & 3-Jam* (laktat, kultur darah sebelum antibiotik spektrum luas, resusitasi cairan) -> menjamin bukti BA Kesepakatan Sepsis! |
| **Bedah, Obgyn & Orthopedi** | 11. **Apendisitis Akut / Apendektomi**<br>12. **Seksio Sesarea (SC)**<br>13. **Fraktur Ekstremitas / Tindakan Orthopedi** | - Profilaksis antibiotik bedah tepat waktu (<60 mnt pra-insisi, stop ≤24 jam pasca-bedah sesuai PPRA).<br>- Barcode scan implan konsinyasi & evaluasi *length of stay* pasca-bedah. |

### 4.3 *Live Variance Analytics*, Otomatisasi INM (Permenkes 30/2022) & *Pre-Approval Cost Simulator*

- **Pelacakan Varian Otomatis (*Live Variance Capture*)**:
  - Setiap kali PPA menambahkan pemeriksaan/obat di luar *order set* CP atau melewati jadwal hari yang ditetapkan (misal pemeriksaan CT tambahan atau perpanjangan rawat inap), sistem otomatis menandai sebagai **Varian** dan mewajibkan pemilihan kategori akar penyebab dalam 1 klik:
    1. **Varian Pasien / Kondisi Klinis** (komplikasi baru, alergi obat, komorbid memburuk — variasi medis sah).
    2. **Varian Klinisi / PPA** (preferensi dokter di luar PPK tanpa indikasi klinis kuat, lupa order).
    3. **Varian Sistem / Fasilitas** (alat radiologi rusak/kalibrasi, stok obat kosong, penundaan jadwal OK).
- **Otomatisasi Indikator Nasional Mutu (INM) Kepatuhan Alur Klinis (Permenkes 30/2022)**:
  - Mesin OLAP menghitung otomatis setiap bulan **Kepatuhan Terhadap Alur Klinis** dengan target nasional **≥ 80%**:
    $$\text{Kepatuhan CP (\%)} = \frac{\text{Jumlah pelayanan oleh PPA yang sesuai dengan Clinical Pathway}}{\text{Jumlah seluruh pelayanan oleh PPA pada Clinical Pathway yang diobservasi}} \times 100\%$$
  - Secara otomatis menerapkan **kriteria eksklusi resmi**: mengecualikan pasien **Pulang Atas Permintaan Sendiri (APS)**, pasien **meninggal dunia** sebelum rangkaian CP selesai, dan pasien dengan **variasi medis sah** yang terdokumentasi jelas.
- ***Pre-Approval Cost Simulator* (Simulasi Kelayakan Finansial CP)**:
  - Sebelum sebuah rancangan CP baru (atau pembaruan CP tahunan) disahkan oleh Komite Medik & Direktur BLUD, tim penyusun menjalankan **Cost Simulator**: sistem menjumlahkan seluruh estimasi biaya tindakan, obat, lab, radiologi, dan hari rawat dalam draf CP menggunakan basis **ABC Unit Cost aktual RSD Sidawangi**, lalu membandingkannya terhadap **Plafon Tarif iDRG/INA-CBG** (Kelas KRIS / Kelas 1–3). Jika biaya standar CP melebihi plafon paket klaim, tim segera merevisi desain efisiensi (misal pemilihan antibiotik lini pertama Fornas atau percepatan *switch* IV-ke-oral) sebelum CP diberlakukan di ruang rawat!

---

## 5. Casemix, TKMKB & *Revenue Command Center* (KPI Eksekutif)

Kokpit terpadu bagi Direktur, Wadir Pelayanan, Wadir Keuangan/BLUD, Ketua TKMKB, dan Kepala Instalasi Casemix menampilkan KPI utama secara *real-time* dari klaster OLAP (ClickHouse / DuckDB):

| Indikator Kinerja Utama (KPI) | Rumus / Definisi Operasional | Target Benchmark (2026–2036+) | Aksi Otomatis Sistem Saat Deviasi |
| :--- | :--- | :--- | :--- |
| **First-Pass Clean Claim Rate (CCR)** | `(Jumlah klaim lolos bayar pengajuan pertama / Total klaim diajukan) × 100%` | **≥ 95%** (Top Performer) | Drill-down per KSM/Koder/Alasan Tolak -> perketat aturan *Pre-Claim Gate* Stage 4. |
| **Pending & Dispute Rate JKN** | `(Total klaim berstatus Pending + Dispute VEDIKA / Total klaim diajukan) × 100%` | **< 2%** | Tugas revisi SLA ≤ 3×24 jam otomatis ke DPJP/Koder terkait. |
| **Case Mix Index (CMI)** | `Σ (Bobot / Cost Weight DRG atau CBG seluruh episode) / Total Episode Rawat` | Pemantauan tren & pembanding *peer* | Deteksi anomali *under-coding* (bila CMI turun drastis padahal kasus ICU/TB-RO meningkat). |
| **Days in Accounts Receivable (Days in AR)** | `Total Piutang Usaha Neto / Rata-rata Pendapatan Layanan Harian` | **< 35 – 40 hari** | Peringatan likuiditas ke Bendahara Penerimaan & eskalasi penagihan COB/Pemda/BPJS. |
| **Denial Recovery Rate (DRR)** | `(Nilai rupiah klaim pending/dispute yang berhasil dicairkan / Total nilai pending/dispute) × 100%` | **> 85%** | Evaluasi kualitas argumen BA Layak dan kelengkapan bukti penunjang RME. |
| **Cost Recovery Rate (CRR)** | `(Total Pendapatan Layanan BLUD Terakui / Total Beban Operasional Akrual) × 100%` | **> 100%** (Surplus sehat BLUD) | Input penyesuaian tarif Pergub/SK Direktur & analisis efisiensi ABC Unit Cost. |
| **30-Day Readmission Rate** | `(Jumlah rawat inap ulang ≤ 30 hari tidak terjadwal / Total pasien keluar hidup) × 100%` | **Tren menurun** sesuai standar tiap KSM | Audit medis TKMKB untuk menilai potensi *premature discharge* atau kegagalan edukasi/kontrol. |
| **INM Kepatuhan Clinical Pathway** | Mengacu rumus resmi Permenkes 30/2022 (eksklusi APS/meninggal/variasi medis sah) | **≥ 80%** | Tinjauan *Live Variance* (Pasien vs Klinisi vs Sistem) pada rapat bulanan Komite Mutu. |

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Sebagai "Jantung Rumah Sakit", dokumen `08` bergantung erat pada dan menetapkan kontrak sinkronisasi kepada seluruh dokumen riset domain lainnya (`01`–`07`, `09`), sekaligus berpasangan langsung dengan cetak biru flagship **[10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md)** (`10`):

### 1. Sinkronisasi dengan Modul Klinis & RME (`02`, `09` & `10`)
- **Eksekusi Clinical Pathway di UI RME**: Modul RME (`02`) wajib merender komponen **Executable Clinical Pathway H1–HN** sebagai *Order Set* interaktif di layar DPJP, Perawat (3S SDKI-SLKI-SIKI), Farmasi, dan Gizi (ADIME), bukan sekadar form rekap pasca-pulang, serta menangkap kategori alasan varian (*Pasien / Klinisi / Sistem*) saat terjadi penyimpangan.
- **Tampilan Live EWS, CDI Card & Automated Severity Capture (`02` Sub-bab 4.8 & `10`)**: Modul Rawat Inap & IGD (`02`) wajib menyediakan slot UI **Traffic Light Billing EWS**, **Alert Readmisi ≤ 30 hari**, **Panel *Clinical Evidence Chips*** (*anti-alert-fatigue*, bebas *leading query*), *Ventilator Cumulative Timer* (`96.71` vs `96.72`), pembedaan NIV (`93.90`) vs HFNC (`93.96`), qSOFA/SOFA, ADIME, sitologi PA, *laterality* iDRG, serta **Smart Resume Medis < 2 menit** ber-*Unspecified-Code Guard*.
- **Kepatuhan SLA & TTE**: Form DPJP di RME wajib menampakkan indikator hitung mundur SLA pengisian (**≤ 1×24 jam RJ/IGD**, **≤ 2×24 jam RI**) sesuai **SE Dirjen Keslan RS.01.04/D/8399/2026** dan **SEB 5 Lembaga 30 Juli 2026**.

### 2. Sinkronisasi dengan Back-Office, BLUD, ERP & Optimalisasi Klaim (`03` & `10`)
- **Sumber Data ABC Unit Cost & Ledger**: Mesin KMKB, *Pre-Approval Cost Simulator* CP, dan *Winner/Loser DRG & Revenue Leakage Dashboard* (`10`) menarik biaya perolehan obat/BMHP FEFO, tarif jasa sarana/pelayanan historis (`tariff_schedule_versions`), serta alokasi *ABC Unit Cost* dari modul Akuntansi/Logistik (`03`), dan memetakan 16 komponen inti `tarif_rs` (+ `obat_kronis`/`obat_kemoterapi`).
- **Umpan Balik ke Remunerasi & Kas**: Status klaim `CAIR_TEREKONSILIASI` di Bank BJB memicu distribusi **Remunerasi Jaspel** (`03` Bab 4), sementara nilai kepatuhan SLA RME/TTE & CP menjadi bobot pengurang/penambah indeks KPI individu pegawai.
- **Pengecualian Harga Obat Program & Batas Naik Kelas**: Aturan billing Rp0 pada `tarif_rs` untuk obat dropping OAT TB-MDR (`03` Bab 5) dan batas naik kelas VIP maks 75% Kls 1 / *hard-block* Kelas 3 PBI (PMK 3/2023 Ps. 48) wajib dipatuhi mesin *Pre-Claim Gate*.

### 3. Sinkronisasi dengan Interoperabilitas & Bridging (`04`, `07` & `10`)
- **Audit Parity SATUSEHAT <-> E-Klaim & Full API Dual-Running (`04` Sub-bab 3.4.C & `10`)**: `interop-hub` (`04`) wajib menyediakan status sinkronisasi real-time per `encounter_id` (**100% SATUSEHAT resource acknowledged & kesesuaian kode**), mengorkestrasi API E-Klaim v5.10+/v6.x (`new_claim` → `set_claim_data` → `idrg_grouper` → `idrg_to_inacbg_import` → `inacbg_grouper_stage1/2` → `claim_final`) dengan *Shadow Preview Bridge* ber-distributed lock Valkey.
- **Multi-Payer e-Claim Adapters**: Penyaluran klaim di Stage 5 menggunakan adaptor terstandar pada `04` (E-Klaim/VEDIKA, VClaim/Aplicares/Frista, SITB, BSrE BSSN) dan `07` (`JR-Care`/IRSMS Jasa Raharja, `e-PLKK` BPJS TK, TPA AdMedika/Inhealth/Owlexa, layanan Non-BPJS Pemprov Jabar–Pemkab Cirebon, serta rekonsiliasi mutasi Bank BJB & SNAP BI).

### 4. Sinkronisasi dengan Arsitektur Teknis (`05` & `10`)
- **Skema `casemix.*`, Hybrid Rules Engine & Dual-Pane Workbench (`05` Sub-bab 6.4)**: Seluruh aturan **BA Kesepakatan**, "No RME, No Claim", **Executable CP DAG H1–HN**, aturan **MB1–MB5** & **PMK 16/2019** berjalan di atas **Skema PostgreSQL 18 `casemix.*`** (`dual_grouping_snapshots`, `icd_im_catalog`, `cdi_evidence_triggers`, `coding_queries`), pipeline `NATS JetStream 2.15.3` (debounce `30–60 detik` configurable), `cel-go v0.31.0` + `OPA v1.23.1`, UI `React 19.3` **Dual-Pane Claim Optimization Workbench**, serta analitik `ClickHouse 26.8 LTS`.
- **PDF/A-3 Auto-Bundler**: Memanfaatkan layanan pembangkit dokumen *Typst / Gotenberg* + penandatanganan *PAdES-LTV BSrE* untuk bundel klaim VEDIKA ber-*bookmark*.

### 5. Sinkronisasi dengan Keamanan Siber, Regulasi & Infrastruktur (`01`, `06` & `10`)
- **Isolasi Container E-Klaim, Audit Forensik & Batas Legal Red Line #15 (`01` Sub-bab 3.13 & `06` Sub-bab 1.5)**: Container lokal E-Klaim NCC diisolasi pada `VLAN-10` / `ns-eklaim-grouper` (hanya diakses lewat `interop-hub` ber-mTLS + `PriorityClass: low-batch-casemix` agar nol gangguan IGD/ICU, kunci di OpenBao `v2.7.3`). AI *Concurrent CDI* berjalan *on-premise* patuh DPIA **PP 33/2026 Ps. 120–121** dan **Red Line #15** (*4 syarat bukti kumulatif*, *zero claim-value bias*, bebas *leading query*). Seluruh event `preview_grouping`, query CDI, respons DPJP, `claim_final`, dan `reedit_claim` direkam permanen pada **Hash-Chained Immutable Audit Log (`audit.claim_optimization_ledger` + WORM S3)** guna pembuktian audit **PMK 16/2019**, **BPK**, **KPK**, dan **VEDIKA BPJS**.
- **Pemisahan Hak Akses & Pembaruan Regulasi**: Akun Tim Casemix/Koder/TKMKB dipisahkan secara ketat (`READ_ONLY_CLAIM_EVIDENCE`), pengiriman ke TPA mematuhi masking UU PDP (`07`), dan setiap adendum **BA Kesepakatan** maupun uji coba **KMK 177/2026** dirilis sebagai *Rule Pack* berversi tanpa *redeploy* aplikasi.

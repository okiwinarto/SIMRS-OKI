# Business Requirements Document (BRD) — Mega Project SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat (2026–2036+)

**Dokumen:** `docs/business/BRD.md`  
**Versi:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Basis Keputusan:** `ADR-001` s.d. `ADR-012` & Dossier Riset `docs/research/00`–`10`

---

## 1. Visi Bisnis BLUD & Keselarasan 12 Keputusan Strategis (`ADR-001`–`ADR-012`)

Sebagai Unit Organisasi Bersifat Khusus (**UOBK**) berstatus **BLUD penuh** di bawah Pemerintah Provinsi Jawa Barat (**Kepgub Jabar No. 900/Kep.1218-Yansos/2016** & **No. 445/Kep.41-Dinkes/2026**), UOBK RSD Sidawangi mengemban misi ganda: menjaga pelayanan kesehatan rujukan paru/TB-RO dan layanan rumah sakit komprehensif berstandar tinggi sekaligus memastikan kemandirian, likuiditas, serta akuntabilitas keuangan daerah (**Permendagri No. 79 Tahun 2018**, **PP No. 71 Tahun 2010 PSAP 13**, dan **SIPD-RI Kemendagri**).

Visi bisnis SIMRS 2026–2036+ adalah menjadikan sistem informasi sebagai **"Jantung Rumah Sakit"** yang menutup kebocoran pendapatan (*revenue leakage*), mempercepat arus kas klaim, menekan biaya inefisiensi operasional secara klinis (*KMKB*), membuka jalur pendapatan komersial baru di koridor industri **Rebana**, dan menghapus ketergantungan lisensi vendor jangka panjang.

### Peta Penyelarasan Keputusan Bisnis (`ADR-001` s.d. `ADR-012`)

| Kode ADR | Keputusan Terkunci | Dampak Bisnis Langsung bagi UOBK RSD Sidawangi |
| :--- | :--- | :--- |
| **ADR-001** | *Phased 2027-Deadline Release Strategy* (Wave 1 MVP -> Wave 2 -> Wave 3–4) | Menjamin lolos tenggat hukum **1 Jan / 16 Jan / Jun–Jul 2027** ("No RME, No Claim" & PP 33/2026) tanpa menunda operasional IGD/TB-RO oleh kompleksitas ERP sekunder. |
| **ADR-002** | Stack `Go 1.27.5` + `Python 3.15` + `React 19.3` + `Next.js 16.5` + `Flutter 3.50` + `PG 18 CNPG` + OSS berkelanjutan | Menghindari biaya lisensi database/KMS/cache komersial serta risiko perubahan lisensi (*OpenBao, Ceph/SeaweedFS, Valkey, Flipt*). |
| **ADR-003** | *Flagship Claim Optimization Engine*: Deterministik Wave 1; Advisory AI NLP Wave 2 (*post-DPIA*) | Mengamankan arus kas JKN segera di Wave 1 dengan nol risiko halusinasi AI dan patuh penuh DPIA PP 33/2026 sebelum AI diaktifkan. |
| **ADR-004** | Multi-Payer & Payment Phasing (Wave 1 Wajib/BJB/QRIS SNAP BI; Wave 2 JR/BPJSTK/TPA/ECR-EDC) | Menjamin *auto-settlement* ke RKUD Bank BJB sejak Hari ke-1, lalu memperluas pasar kecelakaan/industri/asuransi di Wave 2. |
| **ADR-005** | Prioritas Ekspansi Wave 2 (*Quick-Win* = `mod_mcu.*`, `mod_executive.*`, `mod_travel_vac.*`; 26 modul lain *dormant*) | Memfokuskan modal BLUD pada 3 sumber pendapatan cepat di koridor Rebana & Kertajati tanpa membebani tim oleh 26 modul yang izin/SDM-nya belum siap. |
| **ADR-006** | Kepemilikan Source Code 100% + Tim In-House & Dedicated Engineers + AI-Assisted Workflow | Aset intelektual sepenuhnya milik RS/Pemprov Jabar; nol biaya *recurring license per-bed* selama 10+ tahun. |
| **ADR-007** | Deployment Terdedikasi Sidawangi + *Multi-Facility Ready* (`facility_id` + RLS Hari ke-1) | Melayani kebutuhan unik Sidawangi secara cepat sambil membuka opsi replikasi ke RSUD Pemprov Jabar lain di masa depan tanpa *refactor* skema DB. |
| **ADR-008** | Hybrid Sovereign On-Prem HA (4-Node Proxmox/Ceph/K8s) + Warm DR PDN/Diskominfo Jabar + LTO-9 | Mengoptimalkan CapEx BLUD melalui pengadaan bertahap Gelombang 1 & 2, patuh kedaulatan data PP 71/2019, dan tahan serangan ransomware. |
| **ADR-009** | Strategi Migrasi: *Full Historical ETL Migration + Parallel Run 14–30 Hari* | Menghindari gangguan layanan kasir, selisih stok obat FEFO, hilangnya histori TB-MDR 24 bulan, atau salah saldo piutang saat *cutover*. |
| **ADR-010** | Phasing IoMT & Periferal (Wave 1 LIS/PACS/ZPL/FRISTA; Wave 2 `IEEE 11073 SDC` & `ECR-EDC`) | Mendahulukan alat vital TB-RO/radiologi (`GeneXpert`, DR/CT/Bronkoskopi/Spirometri) & anti-fraud biometrik FRISTA sebelum otomasi sensor ICU/EDC. |
| **ADR-011** | UI/UX *Clinical Precision Editorial + Night-Shift Adaptive* (`#0F172A`, Deep Pulmonary Teal), FIDO2/NFC, Tablet Flutter BCMA | Menurunkan kelelahan klik (*click-fatigue*) dokter/perawat jaga malam dan menekan kesalahan pemberian obat/pasien. |
| **ADR-012** | Paket Dokumentasi SDLC Lengkap + Inisialisasi Git Lokal (`v1.0.0-blueprint`) | Menjamin disiplin rekayasa, auditabilitas perubahan versi, dan kejelasan kontrak lintas tim sebelum penulisan kode dimulai. |

---

## 2. Strategi *Ethical Revenue Integrity* (INA-CBG & iDRG) Tanpa Melanggar Anti-Fraud (`PMK 16/2019`)

### 2.1 Mengapa Optimalisasi Klaim Sah adalah Pilar Finansial Utama
Pada skema tarif prospektif JKN (**Permenkes No. 3 Tahun 2023** matriks **Regional 1 Jawa Barat — RS Pemerintah — Kelas B** dan masa transisi **iDRG** sesuai **SE Menkes No. HK.02.02/MENKES/936/2025** & **KMK No. HK.01.07/MENKES/177/2026**), nilai penggantian ditentukan oleh ketepatan pengelompokan diagnosis utama, komorbiditas/komplikasi (*CC/MCC* -> *Severity I–III* INA-CBG / *Complexity Level 0–4* iDRG), serta prosedur dan *Special CMG / Top-Up*.

Kerugian finansial di rumah sakit rujukan respirasi seperti UOBK RSD Sidawangi umumnya bukan disebabkan oleh rendahnya tarif semata, melainkan oleh:
1. **Kehilangan Dokumentasi Klinis (*Under-Documentation / Under-Coding*):** Kegagalan menuliskan komplikasi nyata (gagal napas, sepsis, syok, malnutrisi ADIME, anemia yang ditransfusi, efusi pleura ganas terkonfirmasi PA), salah menghitung durasi ventilator (`96.71` `<96j` vs `96.72` `≥96j`), atau salah membedakan NIV (`93.90`) vs HFNC (`93.96`).
2. **Kebocoran Billing & Klaim *Pending/Dispute*:** Ketidaksesuaian aturan **Berita Acara (BA) Kesepakatan Kemenkes–BPJS**, lupa melampirkan ID register **SITB**, gagal mengklaim **Special CMG** (*Special Drugs / Prosthesis*), atau keterlambatan Resume Medis TTE sehingga dana tertahan berbulan-bulan (*Days in AR* memanjang).

### 2.2 Tata Kelola 4 Bukti Kumulatif & Garis Merah Anti-Fraud (`PMK No. 16 Tahun 2019`)
Untuk menjamin 100% kepatuhan hukum di hadapan VEDIKA BPJS Kesehatan, TKMKB, BPK RI, Inspektorat Pemprov Jabar, dan KPK, SIMRS mengunci prinsip berikut (**Red Line #15** dokumen `01` & `10`):
- **Empat Syarat Kumulatif Wajib:** Setiap kode diagnosis sekunder atau prosedur yang menaikkan klaim wajib didukung serentak oleh: **(1) Indikator Klinis CPPT**, **(2) Penunjang Objektif LIS/RIS/PA/AGD**, **(3) Terapi/Prosedur Riil e-MAR/BCMA/IBS**, dan **(4) Penulisan Eksplisit & TTE BSrE DPJP**.
- **Larangan Mutlak *Upcoding Bias* & *Leading Query*:** Baik mesin deterministik (`cel-go`/OPA) di Wave 1 maupun Advisory AI (`Python 3.15`) di Wave 2 **dilarang** menyarankan kode hanya demi menaikkan nilai rupiah klaim. Setiap kartu *Clinical Evidence Chips* wajib menampilkan tautan bukti primer ter-hash (`evidence_sha256`) dan memberi opsi netral bagi DPJP untuk menolak jika tidak relevan secara klinis.
- **Perlindungan Obat Program & Split Billing:** Obat **OAT TB-MDR** skema *dropping* Kemenkes otomatis bernilai **Rp 0** pada komponen `tarif_rs` agar nol temuan *double counting*; kenaikan kelas VIP mengikuti batas maksimal **75% tarif INA-CBG Kelas 1** dengan **hard-block** mutlak untuk peserta **PBI dan Kelas 3** (`PMK 3/2023 Ps. 48`).
- **Penafian Simulasi Keuangan:** Seluruh contoh perbandingan selisih nilai klaim antar-level keparahan pada dokumen perancangan berstatus **Ilustrasi Simulasi** dan tidak mengarang angka lampiran tarif resmi pemerintah.

---

## 3. Target KPI Bisnis, Keuangan BLUD, Layanan & Dewan Pengawas

Seluruh KPI dipantau secara *real-time* dari klaster **OLAP (`ClickHouse 26.8 LTS` / `DuckDB`)** tanpa mengganggu performa database transaksi IGD/ICU:

| Domain KPI | Indikator Kinerja | Target Kuantitatif | Frekuensi & Pemilik Akuntabilitas |
| :--- | :--- | :--- | :--- |
| **Casemix & Revenue Integrity** | **First-Pass Clean Claim Rate (CCR)** | **≥ 95%** | Harian/Bulanan — Kepala Instalasi Casemix & Wadir Pelayanan |
| **Casemix & Revenue Integrity** | **Pending & Dispute Rate JKN (VEDIKA)** | **< 2%** (Tindak lanjut SLA **≤ 3×24 jam**) | Harian/Bulanan — Tim Casemix & TKMKB Internal |
| **Likuiditas & Arus Kas BLUD** | **Days in Accounts Receivable (Days in AR)** | **< 35 – 40 hari** | Mingguan/Bulanan — Pejabat Keuangan & Bendahara Penerimaan |
| **Pemulihan Klaim** | **Denial Recovery Rate (DRR)** | **> 85%** | Bulanan/Triwulanan — Casemix & Komite Medik |
| **Kemandirian BLUD** | **Cost Recovery Rate (CRR)** | **> 100%** (Surplus operasional BLUD sehat) | Bulanan/Semesteran — Direktur & Wadir Keuangan BLUD |
| **Kepatuhan RME ("No RME, No Claim")** | **Ketepatan Waktu RME & TTE DPJP (`SE 8399/2026`)** | **100% ≤ 1×24 jam (RJ/IGD)** & **≤ 2×24 jam (RI)** | Harian — Komite Medik, Rekam Medis & Remunerasi Gate |
| **Integrasi Nasional** | **SATUSEHAT & E-Klaim Data Parity** | **100%** 6 modul / 10 resource & konsistensi kode | Harian — IT Integration Hub & Casemix |
| **Akuntabilitas Kas Daerah** | **Auto-Settlement Kas BLUD Bank BJB & SP3B–SP2B SIPD-RI** | **100% rekonsiliasi 3-arah harian**; **0 pengendapan** dana | Harian/Bulanan — Bendahara Penerimaan/Pengeluaran & BPKAD Jabar |
| **Mutu Klinis Nasional** | **INM Kepatuhan Clinical Pathway (`PMK 30/2022`)** | **≥ 80%** (pada CP prioritas Paru/ICU/INM) | Bulanan — Komite Mutu & TKMKB |
| **Efisiensi Tempat Tidur** | **BOR / ALOS / TOI / BTO / NDR / GDR (Kemenkes)** | BOR **60–85%**, ALOS **6–9 hr**, TOI **1–3 hr**, BTO **40–50×/thn**, NDR **≤ 25‰**, GDR **≤ 45‰** | Harian/Bulanan — Command Center & Wadir Pelayanan |
| **Tata Kelola Dewan Pengawas** | **Pelaporan Pengawasan (`PMK 6/2026 Ps. 51–60`)** | **Semesteran** ke Pemprov Jabar & **Tahunan** ke Kemenkes | Semesteran/Tahunan — Portal Read-Only Dewan Pengawas BLUD |

---

## 4. Strategi Pertumbuhan Pendapatan BLUD & Prioritas Ekspansi (`ADR-005`)

Untuk memaksimalkan *Return on Investment (ROI)* tanpa memecah fokus implementasi inti, pertumbuhan layanan disusun dalam tiga lapis terukur:

1. **Wave 1 — Pengamanan Basis Pendapatan Inti (*Core Revenue Protection*):**
   - Menutup kebocoran tagihan di titik klinis (*Auto-Charge Capture* & *Missing Charge Detector* pra-pulang).
   - Menjamin 100% klaim JKN tetap lancar melewati gerbang wajib **"No RME, No Claim"** (Jan–Jul 2027) dan transisi **iDRG**.
   - Mengelola penagihan **Skema Layanan Gratis Non-BPJS Pemprov Jabar – Kab. Cirebon** secara terstruktur agar tidak bercampur dengan piutang BPJS maupun beban subsidi internal RS.
2. **Wave 2 — 3 Modul *Quick-Win* Pendapatan Non-JKN (`ADR-005`):**
   Sesuai keputusan **ADR-005**, hanya **3 modul komersial berbalik modal cepat** yang diaktifkan di Wave 2 melalui *Feature Flag* (`OpenFeature + Flipt 1.62.1`), memanfaatkan momentum kawasan **Rebana** dan **BIJB Kertajati**:
   - **`mod_mcu.*` (MCU Korporasi & Kesehatan Kerja / PAK Paru Rebana):** Menyediakan paket MCU pabrik/logistik massal, penjadwalan kolektif, pemeriksaan spirometri/audiometri/rontgen okupasi, integrasi **e-PLKK BPJSTK**, dan **Portal HRD Korporasi** yang hanya menampilkan status *Fit / Fit with Note / Unfit* (patuh UU PDP tanpa membuka diagnosis rinci tanpa persetujuan tertulis).
   - **`mod_executive.*` (Klinik Eksekutif / Paviliun Non-JKN & Penjaminan Swasta):** Melayani segmen kelas menengah kawasan industri Cirebon/Rebana, peserta asuransi swasta/TPA (`AdMedika`, `Mandiri Inhealth`, `Owlexa`), dan pasien naik kelas VIP dengan transparansi tagihan real-time dan pembayaran multi-kanal `SNAP BI` + `ECR-to-EDC`.
   - **`mod_travel_vac.*` (Vaksinasi Internasional `e-ICV Sinkarkes`):** Melayani calon jamaah Umrah/Haji dan pekerja lintas negara melalui BIJB Kertajati (vaksin meningitis, influenza, yellow fever) dengan manajemen *cold-chain* 2–8°C terpantau IoT dan penerbitan e-ICV resmi.
3. **Wave 3–4 — 26 Modul Ekspansi *Dormant* (2030–2036+):**
   - Seluruh 26 skema modul lanjutan lainnya (`Cath Lab/ICCU`, `Kemoterapi/Radioterapi/MDT/Nuklir`, `BTKV/Stroke/Endoskopi GI/Urologi`, `Hemodialisa/CAPD`, `Sleep Lab/PFT Lanjutan/Biobank/HBOT`, `NICU III/PICU/Geriatri/IVF`, `RS Pendidikan`, `Mobile Respiratory Bus`, dsb.) tetap berstatus **dormant** di arsitektur *Extension SPI*. Setiap aktivasi baru di masa depan wajib melalui uji kelayakan bisnis RBA, kesiapan izin **BAPETEN/Kemenkes**, dan ketersediaan SDM subspesialis.

---

## 5. Postur Investasi CapEx/OpEx Bertahap & Kemandirian Aset (`ADR-006`, `ADR-007`, `ADR-008`)

Mengacu pada **ADR-008**, pembiayaan infrastruktur fisik dan TI dirancang agar selaras dengan kapasitas kas BLUD/APBD Pemprov Jawa Barat tanpa *over-procurement* di Tahun ke-1:

1. **Gelombang 1 Investasi (Tahun 1–3 / 2026–2029 — Fondasi HA & Kepatuhan):**
   - **CapEx Inti On-Premise:** 4 unit Server Enterprise 2U (Proxmox VE `9.3` + Ceph `20.2` 3-Tier NVMe/Capacity/WORM ~95,4 TB baseline proyeksi 10 thn + Talos/RKE2 + CloudNativePG `1.31.0`), 1 Backup Appliance + **Tape Library LTO-9** (3-2-1-1-0 *air-gapped*), jaringan Core Switch HA + Wi-Fi 6E/7 klinis pita 6 GHz, serta kelistrikan UPS N+1 / PAC N+1.
   - **OpEx Terkendali:** Alokasi **Warm Sovereign DR Site** di **PDN / Diskominfo Pemprov Jabar** (32–64 vCPU awal, 128–256 GB RAM, 30 TB S3 WORM), Dual-ISP BGP/SD-WAN, biaya sertifikasi TTE BSrE / uji VAPT, serta tim pengembang internal + *dedicated engineers* (`ADR-006`).
   - **Penundaan CapEx GPU:** Pengadaan Node GPU Sovereign AI Pilot (1× GPU 48–80 GB VRAM) dijadwalkan menjelang **Wave 2** bersamaan dengan penyelesaian **DPIA PP 33/2026**, sehingga anggaran Wave 1 fokus penuh pada stabilitas infrastruktur dasar dan perangkat klinis ujung tombak (Tablet Flutter BCMA, APM Kiosk, scanner barcode/ZPL, pembaca e-KTP/FRISTA/NFC).
2. **Gelombang 2 Investasi (Tahun 4–10 / 2030–2036 — Ekspansi Storage & AI Penuh):**
   - Penambahan bertahap node compute/storage Ceph `EC 4+2` untuk menampung pertumbuhan citra modul ekspansi menuju proyeksi gabungan **~180–215 TB raw / 10 tahun** (dan arsip 25 tahun **~477 TB** pada baseline inti via Tier 3 WORM + LTO-9) serta upgrade klaster GPU 2–4× 80+ GB VRAM untuk *Ambient Voice-to-SOAP*.
3. **Nilai Ekonomis Kepemilikan Kode & Replikasi Provinsi (`ADR-006`, `ADR-007`):**
   - Karena 100% source code dan skema data dimiliki penuh oleh UOBK RSD Sidawangi / Pemprov Jabar, ekspansi jumlah tempat tidur (138 TT -> 250 TT) maupun potensi replikasi ke RSUD Pemprov Jabar lain (`facility_id` + RLS) tidak menimbulkan biaya lisensi per-user maupun per-bed dari vendor luar.

---

## 6. Dampak Bisnis & Operasional Strategi Migrasi: *Full Historical ETL + Parallel Run 14–30 Hari* (`ADR-009`)

Keputusan **ADR-009** menolak peralihan mendadak (*Big Bang tanpa uji paralel*) karena risiko finansial dan klinis yang fatal pada rumah sakit 24/7:
- **Dampak pada Kontinuitas Klinis & TB-RO:** *Full Historical ETL* memastikan seluruh riwayat pasien lama (EMPI ter-deduplikasi, riwayat alergi, hasil TCM/kultur/DST, regimen berjalan **Klinik Pagoda TB-RO** bulan ke-1 s.d. ke-24, dan citra DICOM lama) tersedia langsung pada Hari ke-1 agar dokter tidak buta terhadap riwayat pasien.
- **Dampak pada Integritas Neraca BLUD:** Seluruh saldo akhir **Kas BLUD, Piutang Klaim JKN/COB/Umum, Utang Usaha PBF, Stok Obat/BMHP per batch & expiry date FEFO, serta Register BMD** harus terekonsiliasi dengan toleransi **0% selisih** melalui verifikasi *SHA-256 checksum* dan *Trial Balance* pembuka sebelum *cutover*.
- **Beban Operasional Selama *Parallel Run 14–30 Hari*:**
  - Selama 2–4 minggu masa jalan paralel di unit terpilih/terbatas sebelum *cutover* penuh, manajemen wajib menyiapkan **dukungan tenaga pendamping (*floor walkers* / super-user)** di loket pendaftaran, farmasi, kasir, dan bangsal percontohan untuk memverifikasi kecocokan tagihan, stok FEFO, dan hasil *Shadow Grouping* antara sistem lama dan SIMRS baru (*Automated Diff Checker*).
  - **Kriteria *Go/No-Go Cutover*:** Sistem lama hanya boleh dinonaktifkan (*read-only archive*) setelah 14–30 hari uji paralel menunjukkan selisih finansial kas/billing **0%**, paritas SATUSEHAT/VClaim/SITB **100%**, dan nol insiden keselamatan pasien.

---

## 7. Matriks Kebutuhan Bisnis (`BR-001` s.d. `BR-025`) & Manajemen Risiko

### 7.1 Matriks Kebutuhan Bisnis Inti

| ID | Kebutuhan Bisnis Strategis | Fase Target | KPI Pengukur Keberhasilan |
| :--- | :--- | :--- | :--- |
| **BR-001** | Seluruh kunjungan RJ/IGD/RI tercatat dalam RME terstruktur terhubung SATUSEHAT & TTE BSrE sesuai tenggat SE 8399/2026 & SEB 5 Lembaga. | Wave 1 MVP | 100% SLA ≤1×24j (RJ/IGD) & ≤2×24j (RI); 100% SATUSEHAT parity. |
| **BR-002** | Eliminasi kehilangan tagihan layanan klinis melalui *Auto-Charge Capture* & *Missing Charge Detector* sebelum pasien pulang. | Wave 1 MVP | 0 kasus operasi/penunjang/ICU terlewat dari billing. |
| **BR-003** | Operasi paralel *Dual-Grouper* INA-CBG + iDRG (7-digit, PCCL/CL 0–4) sejak pasien masih dirawat (*Concurrent Coding H+1/3/5*). | Wave 1 MVP | Clean Claim Rate **≥ 95%**, Pending Rate **< 2%**. |
| **BR-004** | Penerapan mesin aturan deterministik **BA Kesepakatan Kemenkes–BPJS** & 4 bukti kumulatif anti-*upcoding/phantom billing*. | Wave 1 MVP | 0 temuan *fraud* PMK 16/2019 & DRR **> 85%**. |
| **BR-005** | Otomatisasi 5 *Executable Clinical Pathway* prioritas Paru/ICU sejak admisi hingga kriteria pulang beserta *Variance Tracker*. | Wave 1 MVP | Kepatuhan CP **≥ 80%** (INM PMK 30/2022). |
| **BR-006** | Manajemen layanan unggulan Klinik Pagoda TB-RO (BPaLM, QTcF, VOT, GeneXpert LIS, SITB Single-Input, OAT dropping Rp0). | Wave 1 MVP | 100% pasien TB-RO terlaporkan ke SITB tanpa entri ganda. |
| **BR-007** | Pengelolaan multi-skema tarif BLUD (Perda Jabar 9/2023), KRIS, naik kelas VIP ≤75% Kls 1, & Skema Non-BPJS Pemprov Jabar–Cirebon. | Wave 1 MVP | 100% kepatuhan blokir PBI/Kls 3 & akurasi penagihan lintas Pemda. |
| **BR-008** | Pembayaran non-tunai **Bank BJB H2H RKUD + QRIS SNAP BI** dengan *auto-settlement* ke Kas BLUD & rekonsiliasi 3-arah harian. | Wave 1 MVP | 0 pengendapan kas di luar Bank BJB; rekonsiliasi harian ≤ T+1. |
| **BR-009** | Pencegahan salah pasien & kesalahan obat melalui *Patient Context Banner Lock* (`409`), FIDO2/NFC, & Tablet BCMA Flutter. | Wave 1 MVP | ≥ 95% BCMA & ≥ 90% CPOE (standar EMRAM 7). |
| **BR-010** | Migrasi data historis penuh (*Full Historical ETL*) + *Parallel Run 14–30 hari* dengan verifikasi neraca pembuka & EMPI bersih. | Wave 1 Cutover | 0% selisih saldo kas/piutang/utang/stok/BMD saat *cutover*. |
| **BR-011** | Akuntansi Dual-Ledger **SAP Akrual (PSAP 13)** 7 laporan keuangan + penatausahaan **SP3B–SP2B SIPD-RI** & **CoreTax DJP**. | Wave 2 | Laporan keuangan & SP3B terbit tepat waktu bebas temuan BPK/BPKP. |
| **BR-012** | Pengendalian komitmen anggaran RBA & *Hard-Stop* **Ambang Batas Belanja BLUD** (`Permendagri 79/2018`). | Wave 2 | 0 pelampauan ambang batas belanja tanpa izin Kepala Daerah. |
| **BR-013** | Sistem Remunerasi Jaspel dinamis sesuai **Pergub Jabar 33/2023** (termasuk Indeks Risiko TB-MDR, gate SLA RME, & anti-ganda TPP). | Wave 2 | 100% transparansi slip poin; 0 pembayaran ganda TPP + Remunerasi. |
| **BR-014** | Rantai pasok Farmasi ketat FEFO/batch recall, konsinyasi implan UDI OK, integrasi **E-Katalog V6 INAPROC**, & *Cycle Count*. | Wave 2 | Penurunan obat kedaluwarsa & nol *stockout* obat vital/OAT. |
| **BR-015** | Manajemen Aset **BMD (Permendagri 108/2016 & 7/2024)**, sinkronisasi **ASPAK**, & *Safety Interlock* kalibrasi alkes ke RME/OK. | Wave 2 | 100% alat kritikal OK/ICU/RIS berstatus laik kalibrasi aktif. |
| **BR-016** | HRIS multi-status (PNS/PPPK SIAP Jabar & Non-ASN) dengan gate aktif **STR/SIP (UU 17/2023) & RKK/SPK** terhadap hak TTE di RME. | Wave 2 | 0 tindakan/TTE dilakukan oleh nakes dengan SIP/SPK kedaluwarsa. |
| **BR-017** | Mesin **KMKB & Utilization Review** (*Live Cost-vs-Tariff*, *LOS Bottleneck*, *CMI-Adjusted VBHC*, & *Cost Simulator* CP). | Wave 2 | Cost Recovery Rate (CRR) **> 100%** & penurunan *avoidable LOS*. |
| **BR-018** | Ekspansi penjaminan penuh: `JR-Care`/IRSMS + spillover, `e-PLKK` PAK Paru, TPA/COB, Multi-Bank SNAP BI, QRIS Tap, & `ECR-to-EDC`. | Wave 2 | Pemangkasan *Days in AR* < 35–40 hari & *zero manual EDC typing*. |
| **BR-019** | Aktivasi 3 modul *Quick-Win* pendapatan BLUD (`mod_mcu.*`, `mod_executive.*`, `mod_travel_vac.*`) di koridor Rebana–Kertajati. | Wave 2 | Pertumbuhan kontribusi pendapatan non-JKN BLUD secara terukur. |
| **BR-020** | Aktivasi *Layer 2 Advisory AI On-Prem* (`Python 3.15`) untuk CDI & CAD Chest X-Ray TB **setelah** pengesahan DPIA PP 33/2026 & KMK 951/2026. | Wave 2 | Percepatan koding & deteksi dini TB tanpa transfer data keluar RI. |
| **BR-021** | Portal *Read-Only* **Dewan Pengawas** (laporan semesteran Pemprov Jabar & tahunan Kemenkes PMK 6/2026) + CRM **SP4N-LAPOR!** & **IKM**. | Wave 2 | 100% kepatuhan jadwal lapor Dewas & peningkatan skor IKM. |
| **BR-022** | Kesiapan aktivasi bertahap 26 modul `mod_*.*` *dormant* (Onkologi, Cath Lab, HD, Sleep Lab, Bus Mobile, dll.) tanpa rombak inti. | Wave 3–4 | *Zero breaking change* saat modul baru diaktifkan lewat Flipt. |
| **BR-023** | Pencapaian standar maturitas **HIMSS Quadruple Stage 7** (EMRAM, INFRAM, DIAM, AMAM) & sertifikasi ISO 27001/27799/27701/42001. | Wave 3 | Lulus verifikasi asesmen internasional & Indeks KAMI BSSN. |
| **BR-024** | Kesiapan integrasi antar-RSUD Pemprov Jawa Barat (`facility_id` + Regional HIE) & riset genomik TB **BGSi Kemenkes** di wilayah RI. | Wave 3–4 | Pertukaran ringkasan pasien lintas RSUD Jabar & patuh MTA PP 28/2024. |
| **BR-025** | Ketahanan kriptografi jangka panjang (**PQC FIPS 203/204/205**) melindungi arsip RME 25 tahun hingga 2051+. | Wave 3–4 | Perlindungan *Harvest Now, Decrypt Later* terimplementasi penuh. |

### 7.2 Register Risiko Bisnis, Hukum & Operasional

| ID Risiko | Deskripsi Risiko Bisnis / Hukum | Dampak | Strategi Mitigasi Terkunci |
| :--- | :--- | :--- | :--- |
| **RSK-B01** | Keterlambatan kesiapan RME terintegrasi SATUSEHAT melewati batas **1 Jan / Jun–Jul 2027** (*"No RME, No Claim"*). | Tertahannya pencairan klaim BPJS (krisis likuiditas gaji/obat BLUD). | Prioritas mutlak **Wave 1 MVP** (`ADR-001`), *Monitoring Dashboard* paritas 100%, dan *Cutover* terencana sebelum Juni 2027. |
| **RSK-B02** | Temuan audit BPJS/BPK/KPK atas dugaan *upcoding* atau *phantom billing* akibat fitur optimalisasi klaim (`PMK 16/2019`). | Pengembalian dana klaim, denda, & sanksi hukum/etik. | Mesin deterministik `cel-go` wajib 4 bukti kumulatif + `evidence_sha256` (`ADR-003`), larangan *leading query*, dan `audit.claim_optimization_ledger` imutabel. |
| **RSK-B03** | Pelanggaran privasi **UU PDP / PP 33/2026** (misal kebocoran diagnosis TB/HIV ke HRD MCU korporasi atau transfer citra ke AI cloud asing). | Denda hingga 2% penerimaan tahunan & gugatan hukum pasien. | DPIA wajib 16 Jan 2027, portal MCU *Fit/Unfit only*, AI 100% *on-premise* (`ADR-008`), serta *field-level encryption* & *masking*. |
| **RSK-B04** | Pengendapan dana kas layanan pada rekening *aggregator* payment gateway melanggar **Permendagri 79/2018 Ps. 51 & 70**. | Temuan berat BPK RI atas tata kelola kas BLUD. | Kontrak **SNAP BI** mewajibkan *auto-settlement* langsung ke rekening RKUD/Kas BLUD **Bank BJB** dengan rekonsiliasi 3-arah harian. |
| **RSK-B05** | Gangguan layanan klinis, salah tagihan, atau selisih stok FEFO saat migrasi dari sistem lama. | Antrean IGD/farmasi menumpuk & ketidakcocokan laporan SP3B. | *Full Historical ETL* terverifikasi *SHA-256* + ***Parallel Run 14–30 Hari*** dengan *Automated Diff Checker* (`ADR-009`). |
| **RSK-B06** | Resistensi budaya kerja DPJP/perawat terhadap kewajiban TTE <2×24 jam, *Smart Resume*, & *BCMA Tablet*. | Tingginya klaim tertahan di Stage 4 & *workarounds* tidak aman. | Desain UI *Clinical Precision Editorial* <2 mnt (`ADR-011`), dukungan *FIDO2/NFC Tap-and-Go*, keterkaitan ke indeks KPI Remunerasi Pergub 33/2023, & *clinical champions*. |
| **RSK-B07** | Kekosongan SDM pengembang internal setelah fase proyek selesai (*bus factor*). | Ketergantungan kembali ke pihak eksternal atau sistem mandek. | Model tim **In-House IT + Dedicated Engineers** dengan transfer pengetahuan sejak Fase 0, 100% kepemilikan repo (`ADR-006`), dan SDLC terdokumentasi (`ADR-012`). |

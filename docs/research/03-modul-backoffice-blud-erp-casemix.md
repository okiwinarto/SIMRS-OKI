# Riset & Spesifikasi Arsitektur Modul Back-Office, Keuangan BLUD Pemprov Jawa Barat, Casemix (iDRG/INA-CBG) & Hospital ERP — UOBK RSD Sidawangi (2026–2036+)

**Dokumen:** `docs/research/03-modul-backoffice-blud-erp-casemix.md`  
**Status:** Final Riset Domain Back-Office, Keuangan BLUD, Casemix & Hospital ERP (Desember 2026)  
**Target Horizon Desain:** 2026–2036+ (10+ Tahun)  
**Institusi Target:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat — Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon (RSUD Khusus Paru Kelas B berstatus BLUD penuh sejak Kepgub Jabar No. 900/Kep.1218-Yansos/2016 tanggal 22 November 2016; penamaan resmi menjadi RSD Sidawangi ditetapkan melalui Kepgub Jabar No. 445/Kep.41-Dinkes/2026 tanggal 30 Januari 2026)

---

## Ringkasan Eksekutif & Peta Regulasi Terverifikasi (Desember 2026)

UOBK RSD Sidawangi beroperasi pada persimpangan unik antara rumah sakit khusus rujukan respirasi/paru (termasuk **Klinik Pagoda TB-MDR/TB-RO**, layanan TCM/GeneXpert, bronkoskopi, spirometri, serta ruang **Isolasi Tekanan Negatif**) dan rumah sakit umum komprehensif (IGD 24 jam, ICU, OK/IBS, Perinatologi, poli spesialis multidisiplin, laboratorium, radiologi, dan farmasi 24 jam) dengan kapasitas total sekitar 138+ tempat tidur (VIP, Kelas I, Kelas II, Kelas III, ICU, dan Isolasi Tekanan Negatif).

Sebagai **Unit Organisasi Bersifat Khusus (UOBK)** berstatus **Badan Layanan Umum Daerah (BLUD)** di bawah Dinas Kesehatan Pemerintah Daerah Provinsi Jawa Barat, sistem *Back-Office* dan *Hospital ERP* SIMRS tidak cukup sekadar mencatat kasir dan stok obat. Sistem wajib mengeksekusi **akuntansi ganda (SAP Akrual + Realisasi Anggaran BLUD)**, terhubung dengan ekosistem keuangan **Pemerintah Provinsi Jawa Barat** (**SIPD-RI Kemendagri**, **SP3B/SP2B BPKAD**, **Host-to-Host Bank BJB**, dan **SIAP Jabar/SiJITU**), siap menghadapi transisi **KRIS (Perpres 59/2024)** dan pengelompokan klaim **INA-CBG menuju iDRG (*Indonesian Diagnosis Related Groups*)**, patuh pada **Permenkes No. 6 Tahun 2026 tentang Rumah Sakit** (dengan masa transisi hingga **12 Juni 2028**), serta taat perpajakan era **CoreTax DJP** dan pengadaan **E-Katalog V6 INAPROC LKPP**.

### Matriks Regulasi Acuan Terverifikasi

| Klaster Regulasi | Nomor & Tahun Peraturan | Implikasi Kunci pada Modul Back-Office & ERP SIMRS |
| :--- | :--- | :--- |
| **Tata Kelola RS Nasional** | **Permenkes No. 6 Tahun 2026** (diundangkan 12 Juni 2026; mencabut 21 Permenkes via Pasal 84 termasuk PMK 82/2013, PMK 1171/2011, PMK 40/2022, PMK 755/2011, & PMK 49/2013; masa transisi 2 tahun s.d. 12 Juni 2028) | Klasifikasi berbasis **kemampuan pelayanan**; kewajiban integrasi SIKN; pengawasan **Dewan Pengawas (Pasal 51–60)** dengan pelaporan semesteran ke Pemilik (Pemprov Jabar) & tahunan ke Kemenkes; konsolidasi tata kelola komite medik/keperawatan. |
| **Kesehatan & SDM Nasional** | **UU No. 17 Tahun 2023** & **PP No. 28 Tahun 2024** | **STR seumur hidup** (via **SATUSEHAT SDMK**); **SIP berlaku 5 tahun** berbasis kecukupan SKP tanpa rekomendasi OP; penguatan RME dan pelaporan SIKN. |
| **JKN, KRIS & Tarif** | **Perpres No. 59 Tahun 2024**, **Permenkes No. 3 Tahun 2023** | Implementasi bertahap **KRIS (12 kriteria)** melebur Kelas 1–3; aturan **naik kelas VIP/selisih biaya maksimal 75% tarif Kelas 1** (dilarang untuk PBI & Kelas 3); aturan **COB/AKT**, Jasa Raharja (*first payer*), dan BPJS TK. |
| **Transisi Casemix iDRG** | **SE Menkes No. HK.02.02/MENKES/936/2025** & **KMK No. HK.01.07/MENKES/177/2026** | Uji coba nasional **iDRG**, KRIS, dan RBKP s.d. akhir 2026; skema *dual-running* INA-CBG & iDRG di E-Klaim; kode **7-digit numerik** dengan **Complexity Level (0–4)** berbasis *Indonesian Coding Standard (ICS)*, ICD-10-IM, dan ICD-9-CM-IM. |
| **Integrasi RME–Klaim ("No RME, No Claim")** | **SEB 5 Lembaga (30 Juli 2026)** (Kemenkes, KPK, Kemendagri, BPJS Kesehatan, BSSN) & **SE Dirjen Keslan No. RS.01.04/D/8399/2026 (4 Desember 2026)** | Kewajiban pengisian RME DPJP maks. **1×24 jam (RJ/IGD)** & **2×24 jam (RI)**, pengiriman 100% resource SATUSEHAT, dan kesesuaian **100% data E-Klaim <-> RME/SATUSEHAT** (efektif 1 Jan 2027 menuju wajib penuh Juni/Juli 2027). |
| **Anti-Fraud JKN** | **Permenkes No. 16 Tahun 2019** | Pencegahan dan deteksi dini *upcoding*, *unbundling*, *phantom billing*, dan readmisi berulang/fragmentasi; tata kerja Tim Pencegahan Fraud RS. |
| **Keuangan BLUD & SAP Akrual** | **Permendagri No. 79 Tahun 2018**, **PP No. 71 Tahun 2010 (PSAP 13)**, **Permendagri No. 77 Tahun 2020** | Penyusunan **RBA**, fleksibilitas & **Ambang Batas Belanja**, 7 laporan **SAP Akrual (LRA, LPSAL, Neraca, LO, LPE, LAK, CaLK)**, mekanisme **SP3B -> SP2B** ke BUD, perlakuan akuntansi hibah/dropping obat program (Pendapatan Hibah-LO Non-Kas). |
| **Klasifikasi Akun Daerah & SIPD** | **Permendagri No. 90 Tahun 2019** jo. **Kepmendagri seri 900.1.15.5** (a.l. 900.1.15.5-1317/2023 & 900.1.15.5-3406/2024) | Pemetaan otomatis kode rekening pendapatan, belanja, dan sub-kegiatan *Pelayanan dan Penunjang Pelayanan BLUD* untuk sinkronisasi **SIPD-RI Kemendagri**. |
| **Tarif & Remunerasi Pemprov Jabar** | **UU No. 1/2022 (HKPD)**, **PP No. 35/2023**, **Perda Jabar No. 9/2023**, **Pergub Jabar No. 89/2017**, **Pergub Jabar No. 33/2023**, **Pergub Jabar No. 67/2023** | Pengaturan retribusi pelayanan kesehatan & fleksibilitas tarif BLUD via Pergub/SK Direktur; aturan **Remunerasi UOBK BLUD Dinkes Jabar (Pergub 33/2023)**; TPP PPPK Pemprov Jabar (Pergub 67/2023). |
| **Pengadaan & E-Katalog** | **Perpres No. 46 Tahun 2025** (Perubahan Kedua Perpres 16/2018), **Pasal 76 Permendagri 79/2018**, **E-Katalog V6 (INAPROC LKPP)** | Pemisahan jalur pengadaan dana APBD (wajib PBJP penuh/E-Katalog V6) vs fleksibilitas dana operasional BLUD; kewajiban TKDN, izin edar, dan P3DN. |
| **Perpajakan & Bea Meterai** | **PP No. 58/2023 & PMK No. 168/2023**, **PP No. 49/2022**, **UU No. 10/2020**, **CoreTax DJP** | **PPh 21 TER** untuk pegawai tetap; **DPP 50% × Penghasilan Bruto × Tarif Progresif Pasal 17** untuk dokter bukan pegawai; jasa pelayanan kesehatan medis dibebaskan PPN; validasi NIK=NPWP & e-Bupot CoreTax; **e-Meterai Rp10.000** untuk kwitansi elektronik `> Rp5.000.000`. |
| **Aset BMD, Fasilitas & Lingkungan** | **Permendagri No. 108/2016**, **Permendagri No. 7/2024**, **Permenkes No. 31/2018 (ASPAK)**, **STARKES KMK No. HK.01.07/MENKES/1596/2024**, **PermenLHK P.68/2016**, **PP No. 22/2021** | Kodefikasi BMD & reklasifikasi aset rusak berat; wajib sinkronisasi ASPAK & kalibrasi alkes; standar MFK ruang isolasi **tekanan negatif TB-MDR**; manifes limbah B3 elektronik **Festronik/SIRAJA KLHK** & **SIKELIM Kemenkes**; baku mutu IPAL. |
| **Pelindungan Data & Siber** | **UU No. 27 Tahun 2022 (UU PDP)** & **PP No. 33 Tahun 2026** (efektif penuh 16 Januari 2027) | Perlindungan data finansial, NIK/NPWP, gaji/remunerasi, & masking diagnosis sensitif pada faktur pihak ketiga; DPIA untuk AI forecasting; retensi arsip keuangan/klaim dan audit trail WORM. |
| **Kredensialing & Mutu Publik** | **Permenkes No. 6 Tahun 2026** (mengonsolidasikan & mencabut PMK 755/2011 & PMK 49/2013), **Permenpan RB No. 14/2017**, **SP4N-LAPOR!** | Tata kelola kredensialing & penerbitan **RKK/SPK** adaptif selama masa transisi hingga 12 Juni 2028; survei **IKM** 9 unsur layanan; pelacakan pengaduan publik terintegrasi. |

---

## 1. Revenue Cycle Management (RCM) & Billing Terpadu Real-Time

Modul RCM berfungsi sebagai jantung pendapatan rumah sakit. Prinsip desain utama untuk 10+ tahun ke depan adalah **Zero Manual Re-entry** (setiap aktivitas klinis terverifikasi otomatis melahirkan tagihan), **Temporal Price Versioning** (perubahan SK Tarif atau Pergub tidak pernah merusak tagihan pasien yang sedang dirawat melintasi tanggal efektif), dan **Immutable Billing Ledger** (catatan transaksi bersifat *append-only*, anti-penghapusan sepihak).

### 1.1 Master Tarif Multi-Dimensi & Engine Versi Temporal

Untuk mengakomodasi Perda Jabar No. 9 Tahun 2023, fleksibilitas tarif layanan BLUD (Pergub/SK Direktur UOBK RSD Sidawangi), serta transisi tarif tunggal KRIS dan iDRG, struktur Master Tarif dirancang dalam matriks 5 dimensi:

1. **Dimensi Layanan / Item Tarif (`service_catalog`)**:
   - Meliputi Konsultasi (Umum, Spesialis Paru, Subspesialis, Bedah, Orthopedi, Kardiologi, Anak, Obgyn, Gigi, Psikiatri, dsb.), Tindakan Poliklinik & IGD, Tindakan Spesifik Paru (Bronkoskopi diagnostik/terapeutik, Spirometri + uji bronkodilator, Terapi Inhalasi/Nebulizer, Punksi Pleura/WSD), Tindakan Kamar Operasi (IBS) berjenjang (*Kecil, Sedang, Besar, Khusus/Canggih*), Jasa Anestesi, Pemeriksaan Lab (Patologi Klinik, Patologi Anatomi, Mikrobiologi/BTA/Kultur/DST, TCM GeneXpert), Radiologi (DR/CR Thorax, CT-Scan, USG), Akomodasi Ruang Perawatan, Gizi/Dietetik, Rehabilitasi Medik & Respirasi, Ambulans (berbasis zona jarak km + tipe pendamping perawat/dokter + alat emergensi), serta Pemulasaraan Jenazah.
2. **Dimensi Komponen Tarif (`tariff_components`)**:
   - Setiap item tarif dipecah eksplisit menjadi komponen pembentuk sesuai akuntansi BLUD dan aturan remunerasi:
     - `jasa_sarana` (komponen modal, depresiasi alat, utilitas, BHP dasar/non-tagih terpisah, pemeliharaan gedung).
     - `jasa_pelayanan` (basis perhitungan *pool* remunerasi tenaga medis, keperawatan, penunjang, dan manajemen).
     - `komponen_obat_bhp_paket` (bila layanan berbentuk paket inklusif).
   - Pemisahan ini memastikan perubahan rasio pembagian jasa sarana vs jasa pelayanan per kelas/layanan dapat dikonfigurasi langsung pada tabel aturan tanpa mengubah kode program.
3. **Dimensi Kelas Perawatan (`care_class`)**:
   - Mendukung pemetaan dinamis antara kelas eksisting (`Kelas III`, `Kelas II`, `Kelas I`, `VIP`, `VVIP`, `ICU/HCU`, `Perinatologi`, `Isolasi Tekanan Negatif`) dan kelas transisi **`KRIS` (Kelas Rawat Inap Standar)**.
   - Satu ruangan fisik di `Bed Management` menyimpan atribut kelas tarif dan atribut fasilitas klinis (misal: pasien BPJS kelas hak KRIS yang dirawat di Ruang Isolasi Tekanan Negatif TB-MDR tetap ditagihkan pada kelompok penjaminan JKN sesuai hak kelasnya, bukan didenda tarif VIP karena indikasi medis isolasi airborne!).
4. **Dimensi Penjamin (`payer_tier`)**:
   - `UMUM_MANDIRI` (mengacu pada Pergub/SK Direktur BLUD), `JKN_BPJS` (menghitung tarif riil RS sebagai pembanding *billing shadow* terhadap paket INA-CBG/iDRG), `ASURANSI_SWASTA_KORPORASI` (dapat memiliki *multiplier* atau perjanjian tarif PKS khusus), `JASA_RAHARJA`, `BPJS_TK`, dan `PROGRAM_PEMERINTAH_HIBAH` (seperti paket layanan TB-MDR / Jamkesda / SKTM).
5. **Dimensi Versi Temporal (`tariff_schedule_versions`)**:
   - Memiliki atribut `version_code`, `sk_reference` (nomor Pergub/SK Direktur), `effective_from` (timestamp), `effective_to`, dan `status` (`DRAFT`, `ACTIVE`, `ARCHIVED`).
   - **Aturan Penguncian Harga Episode (*Price Lock Policy*)**: Dapat dikonfigurasi per jenis layanan — secara default, harga tindakan mengikuti tanggal pelayanan dilakukan (*date of service*), sedangkan paket persalinan/operasi/MCU dapat dikunci berdasarkan tanggal registrasi paket. Tidak ada transaksi historis yang boleh berubah nominalnya ketika SK Tarif baru diaktifkan.

#### Aturan Pembulatan, Diskon & Keringanan Direktur BLUD
- **Pembulatan Moneter**: Dilakukan hanya pada level **ringkasan akhir tagihan (`invoice_grand_total`)** (misalnya pembulatan ke kelipatan Rp100 terdekat atau tanpa pembulatan untuk pembayaran non-tunai VA/QRIS!), **bukan** per baris item tindakan agar tidak menimbulkan selisih agregat pada jurnal akuntansi SAP Akrual dan laporan `tarif_rs` E-Klaim. Selisih pembulatan dicatat otomatis ke akun penampung `Selisih Pembulatan Kasir`.
- **Diskon, Penghapusan Denda & Keringanan Direktur (Fungsi Sosial BLUD)**:
  - Rumah sakit daerah wajib menjalankan fungsi sosial untuk pasien tidak mampu non-JKN atau kasus kemanusiaan.
  - Alur berjenjang wajib (*Maker-Checker-Approver*): Petugas Verifikasi/Pekerja Sosial menginput usulan keringanan (dengan dokumen SKTM/Berita Acara Verifikasi atau kode program bakti sosial/pegawai) -> Verifikasi Pejabat Keuangan BLUD -> **Approval Direktur UOBK RSD Sidawangi** (menggunakan PIN + TTE/Otorisasi di aplikasi).
  - Secara akuntansi, tagihan bruto tetap tercatat utuh, sementara nilai keringanan dicatat pada akun kontra **`Potongan / Keringanan Tarif Layanan BLUD`** sehingga tidak mengaburkan statistik produksi layanan rumah sakit dan tetap transparan saat audit BPK/Inspektorat.

### 1.2 Auto-Charge Capture & Audit Anti-Kebocoran Billing (*Missing Charges*)

Setiap modul klinis tidak memasukkan tarif secara manual, melainkan memancarkan *domain event* yang ditangkap oleh **Charge Capture Engine**. Prinsip emas anti-*phantom billing* (Permenkes 16/2019) adalah: **Order belum tentu menjadi tagihan; hanya eksekusi/verifikasi klinis nyata yang memicu posting billing**.

| Titik Layanan Klinis | Pemicu (*Event Trigger*) Auto-Charge | Aturan Khusus & Anti-Kebocoran (*Anti-Leakage*) |
| :--- | :--- | :--- |
| **IGD 24 Jam** | 1. Triase & Registrasi IGD selesai.<br>2. Tindakan resusitasi/jahit luka/oksigenasi ditandai selesai pada CPPT/Flowsheet IGD.<br>3. Pemakaian BHP emergensi via barcode scan. | Untuk pemakaian oksigen sentral/tabung dan monitor pasien IGD, durasi dihitung otomatis dari `timestamp_start` hingga `timestamp_stop` (atau transfer ke rawat inap/pulang). |
| **Rawat Jalan (Multi-Poli)** | 1. Check-in & verifikasi SOAP konsultasi dokter.<br>2. Tindakan poli (Spirometri, Bronkoskopi rawat jalan, Nebulisasi, Ekstraksi gigi, Injeksi intra-artikular, Ganti verban) ditandatangani pelaksana di RME. | Mencegah tagihan ganda konsultasi pada hari yang sama jika pasien hanya kembali untuk membacakan hasil lab penunjang (*kontrol baca hasil* bertarif Rp0 bila diatur dalam kebijakan RS). |
| **Rawat Inap, ICU & Isolasi** | **Nightly Room & Board Batch Engine** (dijalankan otomatis pukul 00:05 WIB) membaca tabel `bed_occupancy_active` beserta `visit_records` DPJP harian dan `nursing_care_level`. | Aturan *Cutoff* terkonfigurasi (misal: masuk sebelum pukul 12:00 atau dirawat ≥ 6 jam dihitung 1 hari; saat mutasi pindah kelas dari Bangsal ke ICU pada hari yang sama, hanya kelas dengan tarif tertinggi pada tanggal tersebut yang ditagihkan atau sesuai aturan jam rawat agar tidak *double billing*). |
| **IBS / Kamar Operasi & Anestesi** | **Sign-Out WHO Surgical Safety Checklist** & penyimpanan **Laporan Operasi / Laporan Anestesi**. | Sistem mengecek *coupling rule*: setiap tindakan operasi di IBS wajib berpasangan dengan tagihan sewa kamar OK, jasa operator, jasa dokter anestesi, jasa asisten/instrumentator, gas anestesi (berdasarkan durasi menit anestesi), dan scan barcode implan/konsinyasi. |
| **Laboratorium (LIS)** | Status spesimen berubah menjadi **`RESULT_VERIFIED`** (atau **`SPECIMEN_PROCESSED`** jika sampel rusak oleh kondisi klinis khusus yang disetujui analis). | Order lab yang dibatalkan sebelum pengambilan sampel (`CANCELLED`) otomatis batal tagihan (*zero phantom billing*). Pemeriksaan paket seperti TCM GeneXpert atau Kultur BTA/DST TB-MDR langsung dipetakan ke status penjamin/program. |
| **Radiologi (RIS/PACS)** | Status modalitas mengirim sinyal **MPPS Completed** atau dokter radiologi memverifikasi **Expertise/Bacaan Radiologi**. | Jika foto ulang (*repeat exposure*) terjadi akibat kesalahan teknis alat/radiografer, flag `TECHNICAL_REPEAT = true` mencegah pasien ditagih dua kali. |
| **Farmasi & Retur Obat** | Status e-Resep berubah menjadi **`DISPENSED`** (atau **`ADMINISTERED`** untuk sistem UDD/BCMA di rawat inap). | **Retur Obat Rawat Inap/IGD**: saat perawat/pasien mengembalikan obat utuh yang belum kedaluwarsa ke Depo Farmasi dan apoteker memverifikasi retur, sistem otomatis menerbitkan **Credit Memo (tagihan negatif)** pada episode billing pasien dan mengembalikan kuantitas ke batch/lot asal secara atomik. |
| **Gizi, Rehabilitasi, Ambulans, Pemulasaraan** | - Gizi: verifikasi distribusi diet khusus/non-paket.<br>- Rehab: konfirmasi sesi terapi fisik/respirasi.<br>- Ambulans: verifikasi *trip log* (km akhir - km awal + tim pendamping).<br>- Pemulasaraan: verifikasi surat kematian & serah terima jenazah. | Tagihan makan pasien kelas standar sudah termasuk tarif kamar; tagihan gizi terpisah hanya muncul untuk permintaan makanan pendamping/upgrade VIP atau nutrisi enteral/parenteral khusus di luar paket sesuai aturan tarif. |

#### Mesin Audit Anti-Kebocoran Harian (*Missing Charge Detector*)
Sebelum pasien dinyatakan siap pulang (*Pre-Discharge Billing Lock*) dan pada pekerjaan *batch* audit harian pukul 23:00 WIB, sistem menjalankan mesin aturan silang antara **Log Klinis RME** dan **Ledger Billing**:
- **Aturan 1 (Operasi vs Anestesi/OK):** Ada Laporan Operasi tersimpan di RME, tetapi belum ada tagihan Jasa Anestesi atau BHP OK -> muncul peringatan **`CRITICAL_MISSING_CHARGE`**, tombol finalisasi billing ditahan sementara hingga dikonfirmasi/ditambahkan.
- **Aturan 2 (ICU/Ventilator vs Akomodasi):** Ada aliran data IoMT/flowsheet Ventilator atau Infusion Pump aktif pada pasien, tetapi pasien masih tercatat di ruang perawatan biasa atau tagihan sewa ventilator harian nihil -> eskalasi ke Kepala Ruangan & Kasir Rawat Inap.
- **Aturan 3 (Hasil Penunjang vs Tagihan):** Ada file DICOM di PACS atau hasil lab terverifikasi di LIS pada nomor kunjungan aktif yang belum memiliki baris tagihan terkait.
- **Aturan 4 (BCMA/e-MAR vs Dispensasi):** Ada catatan pemberian obat di e-MAR perawat tanpa catatan dispensasi farmasi (kemungkinan pemakaian *floor stock* atau troli emergensi yang belum diinput penggantiannya).

### 1.3 Multi-Payer, Split Billing & Coordination of Benefit (COB)

Satu episode perawatan pasien di UOBK RSD Sidawangi dapat didanai oleh lebih dari satu sumber pembayaran secara bersamaan. Oleh karena itu, model data memisahkan **`episode_charges`** (nilai transaksi riil rumah sakit) dari **`payer_allocations`** (siapa membayar berapa untuk setiap item/paket).

1. **BPJS Kesehatan (JKN) + Naik Kelas / VIP (Permenkes 3/2023 & Perpres 59/2024)**:
   - Selama masa transisi menuju penerapan KRIS penuh (Perpres 59/2024), mesin kalkulator *Split Billing Naik Kelas* menerapkan aturan resmi Permenkes 3/2023 Pasal 48 secara otomatis:
     - **Hak Kelas 1 naik ke VIP/VVIP**: Selisih biaya yang dibebankan ke pasien/asuransi tambahan paling banyak **75% dari tarif INA-CBG Kelas 1** (atau selisih antara tarif riil RS kelas VIP dengan tarif INA-CBG Kelas 1 jika lebih rendah, sesuai ketentuan batas maksimum 75%).
     - **Hak Kelas 2 naik ke VIP/VVIP**: Pasien membayar **(Tarif INA-CBG Kelas 1 − Tarif INA-CBG Kelas 2) + paling banyak 75% dari tarif INA-CBG Kelas 1**.
     - **Hak Kelas 2 naik ke Kelas 1**: Pasien membayar **Tarif INA-CBG Kelas 1 − Tarif INA-CBG Kelas 2**.
   - **Hard-Block Regulasi**: Sistem secara otomatis **menolak/memblokir** proses pengajuan naik kelas dengan skema selisih biaya apabila peserta berstatus **PBI (Penerima Bantuan Iuran)**, **PBPU/BP Kelas 3**, atau **Pekerja Terkena PHK** yang iurannya ditanggung pemerintah.
   - **Kepatuhan Transparansi (Pasal 48 PMK 3/2023)**: Sebelum mutasi tempat tidur ke ruang VIP disetujui di SIMRS, sistem wajib mencetak dan mengarsipkan **Formulir Persetujuan Selisih Biaya** (estimasi selisih rupiah terpampang jelas) yang ditandatangani pasien/keluarga (digital/TTE), serta menampilkan tagihan BPJS dan selisih biaya dalam **satu kesatuan invoice terintegrasi**.
   - **Kesiapan Pasca-KRIS Penuh**: Mesin aturan bersifat *table-driven* sehingga ketika aturan tarif tunggal KRIS dan formula baru selisih biaya Perpres 59/2024 ditetapkan berlaku penuh, admin keuangan cukup memperbarui parameter tabel tanpa memodifikasi alur kasir.

2. **COB (Coordination of Benefit / KAPJ) dengan Asuransi Swasta & Korporasi**:
   - Mendukung skema *Asuransi Kesehatan Tambahan (AKT)* di mana BPJS Kesehatan menanggung porsi paket dasar JKN (misal kelas standar/KRIS atau kelas haknya) dan Asuransi Swasta/Pemberi Kerja menanggung selisih naik kelas VIP, obat/alat di luar cakupan JKN (jika diatur polis), atau *excess billing*.
   - Mendukung penagihan terpisah (e-Claim ke BPJS Kesehatan + Surat Tagihan/Invoice terperinci ke Asuransi Swasta rekanan + sisa *excess/co-share* ke kasir pasien).

3. **Koordinasi Kasus Kecelakaan (Jasa Raharja -> BPJS TK / BPJS Kesehatan)**:
   - Pada pasien IGD korban kecelakaan lalu lintas atau kecelakaan kerja:
     - **PT Jasa Raharja** bertindak sebagai **First Payer** hingga plafon santunan perawatan habis (wajib melampirkan verifikasi Laporan Polisi & Surat Jaminan Jasa Raharja).
     - Sistem memantau real-time akumulasi billing: begitu nilai billing melewati plafon Jasa Raharja, sistem otomatis melakukan **auto-spillover** sisa tagihan ke penjamin lapis kedua: **BPJS Ketenagakerjaan (JKK)** bila merupakan kecelakaan dalam hubungan/perjalanan kerja, atau **BPJS Kesehatan** bila kecelakaan non-hubungan kerja dan peserta JKN aktif.

4. **Pasien Program Pemerintah (TB-MDR / Klinik Pagoda, Hibah, Jamkesda / SKTM & Layanan Gratis Non-BPJS Lintas Pemda)**:
   - Obat OAT TB-MDR (seperti regimen BPaL/BPaLM) yang disuplai melalui mekanisme *dropping* gratis Kemenkes/Dinkes ditandai `funding_source = PROGRAM_HIBAH_APBN`. Pada invoice pasien maupun `tarif_rs` klaim BPJS, harga jual obat dropping tersebut di-nol-kan (`Rp 0`) agar **tidak terjadi *double counting*** atau temuan fraud/auditor BPK, sementara tindakan klinis, pemeriksaan TCM/Kultur/EKG/audiometri, dan rawat inap isolasi tetap ditagihkan ke BPJS Kesehatan (atau klaim program/Jamkesda jika pasien non-JKN belum ter-cover BPJS).
   - **Dukungan Skema Layanan Kesehatan Gratis Non-BPJS / Jamkesda Lintas Skema Pemprov Jabar – Pemkab Cirebon (Kebijakan Oktober 2026)**: Mengantisipasi implementasi kerja sama layanan gratis setara **Kelas III** bagi warga ber-KTP Jawa Barat tanpa jaminan BPJS atau dengan kepesertaan BPJS tidak aktif (yang melibatkan RSD Sidawangi, RSUD Waled, dan RSUD Arjawinangun di wilayah Cirebon), sistem wajib menyediakan tipe penjamin **`PROGRAM_GRATIS_NON_BPJS_JABAR`** dengan fitur: (1) verifikasi domisili NIK/KTP Jawa Barat (memisahkan kabupaten/kota asal pasien untuk penagihan lintas skema **Pemprov Jabar vs Pemkab Cirebon/Kabupaten asal** sesuai Kepgub/Juklak/Juknis pembagian pembiayaan yang ditetapkan), (2) pembatasan plafon & kelas layanan otomatis ke **setara Kelas III / KRIS**, serta (3) pembuatan *batch* tagihan/rekapitulasi klaim tersendiri ke BPKAD/Dinkes Pemprov Jabar maupun Pemkab terkait tanpa mencampuradukkannya dengan piutang BPJS Kesehatan.

### 1.4 Kasir, Deposit, Pembayaran Non-Tunai H2H Bank BJB & Kontrol Internal

- **Manajemen Deposit / Uang Muka**:
  - Pencatatan uang muka pasien umum/VIP/COB menerbitkan jurnal kewajiban (*Uang Muka Pasien / Pendapatan Diterima Dimuka*).
  - **Alert Saldo Deposit**: Ketika billing berjalan pasien rawat inap mencapai `80%` dari deposit (atau selisih plafon penjamin), sistem otomatis mengirim notifikasi ke kasir/administrasi ruangan untuk informasi tambahan deposit kepada keluarga pasien.
- **Pembayaran Non-Tunai Terintegrasi Host-to-Host Bank BJB**:
  - **Virtual Account (VA) Bank BJB**: Dibangkitkan otomatis per invoice/nomor billing (atau per episode rawat inap untuk isi ulang deposit) dengan masa kedaluwarsa terkonfigurasi.
  - **QRIS Dinamis Bank BJB**: Nilai nominal dan ID transaksi tertanam pada QR code yang tampil di layar kasir/layar pasien (*customer-facing display*) maupun portal WhatsApp pasien; begitu pasien memindai dan membayar, *webhook callback* ber-HMAC dari gateway Bank BJB langsung mengubah status invoice menjadi `LUNAS` dalam < 3 detik secara idempoten.
  - **Kartu Debit/Kredit (EDC) & Tunai**: Mendukung *split payment* dalam satu kuitansi (misal sebagian dari deposit, sebagian QRIS, sebagian tunai).
  - **Manajemen Shift Kasir (*Cashier Shift & Blind Close*)**: Saat menutup shift, kasir wajib menghitung fisik uang laci (*blind count* tanpa melihat saldo ekspektasi sistem terlebih dahulu); selisih lebih/kurang tercatat otomatis untuk klarifikasi, dan uang tunai wajib disetorkan ke Bendahara Penerimaan BLUD (dan disetor ke Rekening Kas BLUD Bank BJB maksimal 1×24 jam hari kerja).
- **Void, Koreksi & Refund Berotorisasi Ketat**:
  - Kasir tidak pernah memiliki hak hapus transaksi yang sudah dibukukan. Pembatalan kuitansi atau pengembalian kelebihan deposit (*refund*) wajib menggunakan alur: `Permintaan Koreksi + Alasan Terstruktur -> Verifikasi Kepala Kasir/Akuntansi -> Approval Pejabat Keuangan/Bendahara BLUD -> Penerbitan Credit Note / Transfer Refund H2H Bank BJB`.
- **Faktur, Kwitansi Elektronik & e-Meterai**:
  - Setiap pelunasan menerbitkan **Kwitansi Elektronik PDF/A-3** dengan QR verifikasi keaslian dan tanda tangan elektronik pejabat berwenang.
  - Sesuai **UU No. 10 Tahun 2020 tentang Bea Meterai**, apabila nominal pelunasan/kwitansi pasien umum atau penagihan piutang korporasi **lebih dari Rp5.000.000**, sistem secara otomatis menandai kewajiban pembubuhan **e-Meterai PERURI sebesar Rp10.000** sebelum dokumen PDF akhir diterbitkan.

---

## 2. Casemix & Klaim Generasi Baru (Transisi INA-CBG -> iDRG & Anti-Fraud)

Berdasarkan **SE Menkes No. HK.02.02/MENKES/936/2025** dan **KMK No. HK.01.07/MENKES/177/2026**, tahun 2026 merupakan fase uji coba nasional transisi **INA-CBG menuju iDRG (*Indonesian Diagnosis Related Groups*)**, **KRIS**, dan **RBKP** sebelum implementasi penuh. Oleh karena itu, modul Casemix SIMRS wajib dibangun dengan arsitektur **Dual-Engine Grouper Ready** agar mampu menjalankan simulasi iDRG secara paralel dengan klaim resmi INA-CBG saat ini sekaligus siap beralih 100% ke iDRG tanpa migrasi ulang sistem.

### 2.1 Perbedaan Fundamental INA-CBG vs iDRG & Dampak Arsitektur SIMRS

| Aspek Teknis & Klinis | Sistem Lama (INA-CBG) | Sistem Generasi Baru (iDRG / INA-Grouper) | Dampak Langsung pada Database & UI SIMRS |
| :--- | :--- | :--- | :--- |
| **Struktur Kode Grup** | 4-digit alfanumerik (misal `J-4-10-I`), berbasis UNU-Grouper (~1.075 grup). | **7-digit numerik** (`MDC - Disease Cluster - Patient Type - Complexity Level`), >1.300 grup. Tambahan MDC baru: **MDC 10** (*High-Cost/Rare*), **MDC 31** (*Multi-Significant Trauma*), **MDC 32** (*Burn*), **MDC 34** (*Neoplasma*), **MDC 35** (*Rehab RJ*), **MDC 90** (*Penunjang Diagnostik Signifikan*). | Tabel master casemix harus mendukung kedua format kode (`cbg_code` & `idrg_code`), pemetaan MDC 7-digit, serta logika blokir/validasi MDC khusus (misal MDC 36 / *top-up options* stage 2). |
| **Tingkat Keparahan / Kompleksitas** | 3 *Severity Level* (I: Ringan, II: Sedang, III: Berat). | **5 tingkat *Complexity Level (CL)* skala 0–4** (*0: No CC, 1: Mild CC, 2: Moderate CC, 3: Severe CC, 4: Catastrophic CC*, plus nilai khusus *Merge CC/9*) berbasis matriks **CC (*Complication/Comorbidity*)** dan **MCC (*Major CC*)** yang sensitif konteks MDC. | Memerlukan tabel referensi lokal matriks `ICD-10 -> CC/MCC Weight per MDC` dan `CC Exclusion Rules` agar mesin *Pre-Grouper* internal mampu mensimulasikan estimasi level kompleksitas 0–4 sebelum dikirim ke server E-Klaim. |
| **Standar Pengodean** | ICD-10 (2010) & ICD-9-CM (2010) umum. | **ICD-10-IM** & **ICD-9-CM-IM (*Indonesian Modification*)** sesuai ***Indonesian Coding Standard (ICS)***. | Master pencarian koding di RME dan Casemix wajib mendukung ekstensi kode IM (Indonesian Modification) serta validasi kesesuaian aturan ICS (termasuk aturan kode kombinasi, manifestasi, dan penyebab luar). |
| **Alur Web Service E-Klaim** | `new_claim` -> `set_claim_data` -> `grouper` (1/2) -> `claim_final` -> `send_claim_online`. | Mendukung **ekstensi iDRG**: set diagnosa & prosedur iDRG -> `grouper` (`grouper: "idrg"`, `stage: "1"` & `stage: "2"` untuk *top-up_codes* dengan delimiter `#`) -> `idrg_grouper_final` -> konversi/sinkronisasi `idrg_to_inacbg` saat masa *dual-running*. | Integration service harus menyimpan respons ganda (`response_inacbg` dan `response_idrg`) per nomor SEP untuk keperluan analisis selisih tarif (*gap analysis*) KMK 177/2026. |

#### Desain UI Khusus Dokter & Koder (*Clinical Documentation Improvement / CDI*)
Kegagalan mendokumentasikan kondisi penyerta secara eksplisit adalah penyebab utama turunnya *Complexity Level* iDRG dari Level 3/4 ke Level 0/1 (*under-coding* yang merugikan RS) atau menjadi sengketa *pending* klaim.
1. **CDI Nudges Real-Time untuk DPJP (Khusus Layanan UOBK RSD Sidawangi)**:
   - Pada layar **CPPT** dan **Resume Medis Pulang**, ketika dokter menginput diagnosis utama paru (misalnya TB Paru, PPOK Eksaserbasi Akut, Efusi Pleura, Pneumonia Berat, Empiema, Kanker Paru) dan terdeteksi hasil lab/penunjang kritis di RME (misalnya nilai PaO2 rendah / SpO2 <90% pada AGD, laktat tinggi, albumin <2,5 g/dL, Hb <8 g/dL, kreatinin meningkat, atau kalium rendah), sistem menampilkan **CDI Assistant Card** non-intrusif:
     - Contoh prompt: *"Terdeteksi hasil AGD PaO2 52 mmHg dan penggunaan HFNC/Ventilator. Apakah pasien memenuhi kriteria klinis **Gagal Napas Akut (J96.0)** atau **Hipoksemia** sebagai diagnosis sekunder? Jika ya, mohon dokumentasikan eksplisit beserta rencana tatalaksananya pada Resume Medis."*
   - **Prinsip Etika & Anti-Fraud**: CDI hanya menampilkan fakta klinis yang benar-benar ada di RME agar dokter tidak lupa mendokumentasikannya — **dilarang keras** menyarankan diagnosis yang tidak memiliki bukti klinis (*no leading query*).
2. **Dual-Pane Casemix Workbench untuk Koder**:
   - **Panel Kiri (Bukti Klinis Terkonsolidasi)**: Navigasi cepat 1-klik ke Resume Medis, CPPT, Hasil Lab/Mikrobiologi/TCM GeneXpert, Bacaan Radiologi/CT-Scan, Laporan Operasi, Bronkoskopi, Spirometri, serta Daftar Obat & BCMA (tanpa perlu membuka puluhan tab PDF!).
   - **Panel Kanan (Dual-Grouper Simulator & Query Chat)**: Koder memilih kode ICD-10-IM & ICD-9-CM-IM (didukung saran AI Casemix dengan bobot CC/MCC), melihat estimasi **tarif INA-CBG vs simulasi iDRG** secara berdampingan, dan memiliki fitur **Internal Query ke DPJP** (jika ada diagnosis ambigu, koder mengirim pertanyaan terstruktur ke antrean tugas DPJP; koder **dilarang** menambah/mengubah diagnosis klinis tanpa konfirmasi tertulis DPJP di RME!).

### 2.2 Pre-Grouper & Real-Time Kendali Biaya (EWS Billing di Ruang Rawat Inap)

Untuk mencegah defisit keuangan akibat biaya riil perawatan pasien rawat inap melampaui plafon paket klaim JKN, SIMRS menjalankan mesin **Pre-Grouper & Early Warning System (EWS) Kendali Biaya**:
- **Kalkulasi Berkelanjutan**: Setiap malam pukul 01:00 WIB (dan *on-demand* setiap kali DPJP memperbarui diagnosis kerja/tindakan utama di RME atau pasien pindah ke ICU), mesin *Pre-Grouper* mengambil diagnosis kerja sementara + prosedur yang sudah dilakukan -> menjalankan estimasi tarif paket INA-CBG/iDRG kelas hak peserta -> membandingkannya dengan **Akumulasi Billing Riil Berjalan (Obat + BHP + Penunjang + Akomodasi + Tindakan)**.
- **Indikator Lampu Lalu Lintas (*Billing EWS*)**:
  - **Hijau (`< 70%` plafon estimasi)**: Biaya terkendali.
  - **Kuning (`70% – 90%` plafon estimasi)**: Peringatan dini kepada DPJP dan Kepala Ruangan saat visite (disertai rincian 3 komponen biaya terbesar yang sedang terjadi).
  - **Merah (`> 90%` atau `> 100%` plafon estimasi)**: Alert prioritas kepada Tim Kendali Mutu dan Kendali Biaya (TKMKB) / Casemix untuk melakukan evaluasi *Utilization Review* (misal mengecek apakah ada pemeriksaan penunjang duplikat, obat non-Fornas mahal yang dapat disubstitusi generik Fornas setara, atau apakah memang ada komplikasi/komorbiditas berat baru yang belum terdokumentasi di diagnosis kerja sehingga plafon sebenarnya lebih tinggi).
- **Integrasi Clinical Pathway (CP)**: Setiap pasien yang masuk ke *Clinical Pathway* (misal CP TB Paru dengan Efusi/Gagal Napas, CP PPOK Eksaserbasi, CP Bedah Toraks/Orthopedi) dilacak varians hari rawat dan varians biayanya per hari dibandingkan *baseline* biaya standar CP.

### 2.3 Automated Claim Readiness, Bundling PDF Ber-TTE & Siklus Klaim

1. **Automated Claim Readiness Gate (Validasi Pra-Verifikasi — Kepatuhan "No RME, No Claim" 2026–2027)**:
   Mengimplementasikan mandat **SEB 5 Lembaga (30 Juli 2026)** (*Kemenkes, KPK, Kemendagri, BPJS Kesehatan, BSSN*) tentang kebijakan **"No RME, No Claim"** menuju kewajiban penuh Juni/Juli 2027 serta **SE Dirjen Kesehatan Lanjutan No. RS.01.04/D/8399/2026 (4 Desember 2026)** (masa transisi s.d. 31 Desember 2026, berlaku efektif penuh mulai **1 Januari 2027**), sistem tidak mengizinkan klaim berpindah ke status siap kirim sebelum lulus *checklist* digital otomatis:
   - **Kepatuhan SLA Pengisian RME & TTE**: Catatan RME oleh DPJP harus terisi lengkap dan sah dalam batas waktu **≤ 1×24 jam** untuk layanan Rawat Jalan/IGD dan **≤ 2×24 jam** untuk layanan Rawat Inap, serta Resume Medis Pulang lengkap ber-**TTE Tersertifikasi (BSrE BSSN)**.
   - **Validasi Konsistensi 100% E-Klaim <-> RME/SATUSEHAT**: Sistem memverifikasi otomatis bahwa seluruh *resource* wajib **SATUSEHAT** (pendaftaran/`Encounter`, diagnosis/`Condition`, prosedur/`Procedure`, obat/`MedicationDispense`, penunjang/`DiagnosticReport`) telah terkirim 100% sukses dan kode diagnosis/tindakan maupun identitas episode pada payload **E-Klaim** konsisten 100% dengan data RME yang tercatat di SATUSEHAT (mencegah perbedaan dokumen klaim vs rekam medis).
   - Nomor SEP aktif dan tanggal masuk/pulang sinkron dengan VClaim BPJS.
   - Dokumen penunjang wajib terlampir sesuai jenis klaim (Laporan Operasi & Laporan Anestesi ber-TTE untuk kasus bedah; Hasil Lab/TCM GeneXpert/Kultur/LPA dan ID register **SITB** untuk kasus TB/TB-MDR; Bacaan CT-Scan/Radiologi/Bronkoskopi/Spirometri untuk tindakan terkait; bukti LP/Surat Jaminan Jasa Raharja untuk kasus trauma lalu lintas; *Informed Consent* selisih biaya untuk pasien naik kelas VIP).
   - Validasi kecocokan 16 kelompok `tarif_rs` yang dipetakan dari billing ledger ke payload JSON `set_claim_data` E-Klaim.
2. **Auto-Assembly Bundel Klaim PDF/A-3 Ber-TTE**:
   - Satu klik (atau terjadwal otomatis pasca-finalisasi koding) menggabungkan seluruh berkas klinis & finansial ke dalam satu berkas **PDF/A-3** ber-*bookmark* terstandar BPJS Kesehatan (Urutan: Cover Klaim -> SEP -> Resume Medis ber-TTE -> Laporan Operasi/Tindakan -> Hasil Lab/Radiologi/TCM -> Rincian Billing RS -> Surat Keterangan Pendukung), terkompresi optimal tanpa mengaburkan teks, dan siap diunggah otomatis ke E-Klaim maupun portal verifikasi BPJS.
3. **State Machine Siklus Klaim & Pelacakan Aging Piutang**:
   - Alur status yang terlacak ketat dengan timestamp SLA:
     `DRAFT` -> `CODING_IN_PROGRESS` -> `INTERNAL_AUDIT` -> `READY_TO_SEND` -> `SENT_EKLAIM` -> `VERIFIKASI_BPJS` -> `[LAYAK_BA | PENDING_VERIFIKASI | DISPUTE | SUSULAN]` -> `CAIR_TEREKONSILIASI`.
   - **Manajemen Pending & Dispute**: Apabila verifikator BPJS mengembalikan berkas sebagai `PENDING` atau `DISPUTE`, petugas Casemix mencatat kode alasan pending terstruktur (misal: *Kurang Resume/TTE*, *Konfirmasi Koding CC/MCC*, *Ketidaksesuaian Indikasi Rawat Inap*, *Aturan Readmisi*), menugaskan tindak lanjut langsung ke DPJP/Unit terkait dengan SLA 3×24 jam, dan melacak pengajuan **Klaim Susulan** hingga terbit Berita Acara (BA) Layak.
   - **Aging Piutang Klaim**: Dashboard umur piutang berdasarkan tanggal pengajuan/BA Layak terbagi untuk JKN, COB Asuransi Swasta, Jasa Raharja, BPJS TK, Jamkesda, dan Pasien Umum dalam rentang `<30 hari`, `31–60 hari`, `61–90 hari`, `91–180 hari`, dan `>180 hari`.

### 2.4 Deteksi Dini Potensi Fraud JKN (Sesuai Permenkes No. 16 Tahun 2019)

Untuk melindungi UOBK RSD Sidawangi dari sanksi administratif maupun pengembalian dana akibat temuan audit BPJS Kesehatan / KPK / BPK, modul Casemix menyematkan **Internal Anti-Fraud Rules Engine** yang berjalan sebelum tahap `claim_final`:

| Jenis Fraud (PMK 16/2019) | Mekanisme Deteksi Otomatis di SIMRS | Tindakan Sistem (*Enforcement*) |
| :--- | :--- | :--- |
| ***Upcoding*** (Peningkatan Kode/Keparahan Fiktif) | Validasi silang diagnosis CC/MCC bernilai tinggi terhadap bukti objektif RME. Contoh: Kode **Sepsis** wajib disertai bukti parameter qSOFA/SOFA, kultur darah, laktat, atau antibiotik IV spektrum luas; kode **Gagal Napas** wajib memiliki bukti nilai AGD / SpO2 kritis / penggunaan ventilator atau HFNC; kode **Malnutrisi Berat** wajib ada skor skrining gizi + hasil IMT/albumin/asuhan ADIME. | Memunculkan flag `UPCODING_RISK_HIGH` dan mewajibkan klarifikasi klinis tertulis DPJP sebelum koder dapat mengunci klaim. |
| ***Unbundling*** (Pecah Tagihan/Paket) | Mendeteksi pemecahan tindakan yang secara aturan koding/ICS sudah termasuk dalam satu prosedur utama (misal menagihkan kode insisi/jahit/eksplorasi terpisah di dalam operasi utama, atau memecah satu kunjungan rawat jalan menjadi beberapa tagihan/SEP terpisah untuk memperbanyak klaim). | Memblokir *final grouping* dan memunculkan rekomendasi *bundling* kode sesuai ICS. |
| ***Phantom Billing*** (Tagihan Fiktif) | Memverifikasi jejak eksistensi pelayanan riil pada database RME: apakah terdapat *timestamp* log check-in pasien/frista, catatan CPPT/tindakan ter-TTE, hasil mentah alat LIS/PACS dengan ID spesimen valid, serta catatan pemberian obat BCMA. | Klaim dengan `zero clinical footprint` **diblokir mutlak (hard-stop)** dan diteruskan ke log audit Tim Pencegahan Fraud RS. |
| **Readmisi Dini / *Service Fragmentation*** | Deteksi otomatis apabila seorang pasien JKN mendaftar rawat inap kembali dalam rentang **≤ 30 hari** (khususnya **≤ 7 hari**) pasca-pulang dengan MDC/diagnosis utama yang identik atau berkaitan, atau kunjungan poli berulang di hari yang berdekatan tanpa alasan klinis jelas. | Memicu *pop-up* notifikasi ke Tim Casemix & Komite Medik untuk menilai apakah kasus merupakan komplikasi wajar tak terhindarkan atau pemecahan episode (*fragmentation*). |

---

## 3. Akuntansi & Keuangan BLUD Pemprov Jawa Barat (Dual Accounting & SIPD-RI)

Sebagai BLUD di bawah Pemerintah Provinsi Jawa Barat, pengelolaan keuangan UOBK RSD Sidawangi wajib patuh sekaligus pada **Permendagri No. 79 Tahun 2018**, **PP No. 71 Tahun 2010 (PSAP 13 tentang Penyajian Laporan Keuangan BLU/BLUD)**, **Permendagri No. 77 Tahun 2020**, serta standar klasifikasi akun **Permendagri No. 90 Tahun 2019 jo. Kepmendagri seri 900.1.15.5** yang digunakan pada **SIPD-RI Kemendagri**.

### 3.1 Perencanaan & Penganggaran: RBA, DPA & Pengendalian Ambang Batas Belanja

1. **Siklus Penyusunan RBA (Rencana Bisnis dan Anggaran)**:
   - Setiap unit/instalasi (Klinik Pagoda TB-MDR, Rawat Inap, IGD, Farmasi, Lab, Radiologi, IPSRS, Gizi, Administrasi) menyusun **Usulan Kegiatan & Rencana Kebutuhan** berbasis kinerja dan *Standar Pelayanan Minimal (SPM)*.
   - Konsolidasi menjadi **RBA Definitif** yang memisahkan sumber pendanaan:
     - Pendapatan Jasa Layanan BLUD (Umum, JKN, COB, Kerjasama).
     - Pendapatan Hibah (terikat & tidak terikat, termasuk estimasi hibah barang/obat program).
     - Pendapatan Hasil Kerjasama & Lain-lain Pendapatan BLUD yang Sah.
     - Alokasi Dana APBD Provinsi Jawa Barat (gaji ASN PNS/PPPK, belanja modal strategis, penugasan khusus).
   - **Pemetaan Otomatis ke Kode Rekening SIPD-RI**: Setiap mata anggaran RBA dipetakan ke kode rekening **Kepmendagri seri 900.1.15.5** (seperti Kepmendagri 900.1.15.5-3406 Tahun 2024 dan pemutakhiran tahun anggaran berjalan) di bawah sub-kegiatan ***Pelayanan dan Penunjang Pelayanan BLUD*** sehingga data RBA langsung siap ditarik/disinkronkan dengan **RKA/DPA SKPD di SIPD-RI**.
2. **Pengendalian Komitmen & Ambang Batas Belanja Real-Time (*Budget Encumbrance*)**:
   - **Encumbrance / Pre-Commitment Lock**: Pada saat unit mengajukan Permintaan Pembelian / Nota Dinas Pengadaan yang diverifikasi PPK/PPTK, sistem langsung memblokir/mengunci pagu anggaran unit terkait (`Committed Budget`) sebelum kontrak/PO terbit. Dengan demikian, dua pengadaan tidak dapat menghabiskan pagu yang sama secara bersamaan.
   - **Mekanisme Fleksibilitas & Ambang Batas Belanja BLUD (Permendagri 79/2018)**:
     - Sistem menyimpan parameter **Persentase Ambang Batas Belanja** yang tercantum dalam RBA/DPA (misal fleksibilitas peningkatan belanja akibat kenaikan pendapatan layanan operasional hingga batas persentase tertentu).
     - Saat realisasi pendapatan BLUD meningkat dan unit membutuhkan tambahan belanja obat/BHP operasional melebihi pagu awal DPA namun **masih di dalam batas persentase Ambang Batas**, sistem mengizinkan eksekusi sepanjang didukung kecukupan kas dan proyeksi pendapatan aktual.
     - Namun, apabila akumulasi komitmen + realisasi belanja mencapai **100% dari batas maksimal Ambang Batas**, sistem melakukan **Hard-Stop** otomatis dan mewajibkan proses **Perubahan RBA / Izin Gubernur Jawa Barat** terlebih dahulu sesuai regulasi.

### 3.2 Dual-Reporting Keuangan: Engine Jurnal Otomatis SAP Akrual (PSAP 13) & Manajerial SAK

SIMRS menerapkan arsitektur **Dual-Ledger / Multi-Basis Accounting Engine** secara atomik pada setiap kejadian ekonomi sehingga tidak perlu proses konversi manual yang rawan kesalahan di akhir tahun:

1. **Basis SAP Akrual (PP 71/2010 & PSAP 13)**:
   - Setiap transaksi menghasilkan jurnal akrual penuh (*Neraca & Laporan Operasional*) sekaligus menggerakkan jurnal pelaksanaan anggaran (*LRA*) saat kas diterima/keluar atau disahkan SP2B.
   - **Contoh Skenario Kunci #1 — Klaim BPJS Kesehatan**:
     - Saat klaim selesai verifikasi & diajukan/diakui hak tagihnya: `(Dr) Piutang Pendapatan Jasa Layanan BLUD` | `(Cr) Pendapatan Jasa Layanan BLUD-LO`.
     - Saat klaim cair ke Rekening Kas BLUD Bank BJB: `(Dr) Kas di BLUD` | `(Cr) Piutang Pendapatan Jasa Layanan BLUD`, sekaligus memicu pencatatan realisasi **`Pendapatan Jasa Layanan BLUD-LRA`**.
     - Bila terjadi selisih klaim (*dispute/kurang bayar final*): `(Dr) Koreksi/Penyesuaian Pendapatan-LO` | `(Cr) Piutang Pendapatan`.
   - **Contoh Skenario Kunci #2 — Obat OAT TB-MDR *Dropping* / Hibah Pemerintah (Krusial di RSD Sidawangi!)**:
     - Saat menerima dropping obat OAT dari Kemenkes/Dinkes Jabar (tanpa aliran kas): `(Dr) Persediaan Obat Program/Hibah` | `(Cr) Pendapatan Hibah Barang-LO (Non-Kas)` -> **Tidak dicatat di LRA** (patuh PSAP 13) dan diungkapkan otomatis pada **CaLK**!
     - Saat obat dipakai pasien di Klinik Pagoda / Rawat Inap: `(Dr) Beban Persediaan Obat` | `(Cr) Persediaan Obat Program/Hibah`.
2. **Output 7 Laporan Keuangan Wajib SAP Akrual (PSAP 13)** secara real-time/periodik:
   - **LRA** (Laporan Realisasi Anggaran — membandingkan anggaran RBA/DPA dengan realisasi berbasis kas/pengesahan SP2B).
   - **LPSAL** (Laporan Perubahan Saldo Anggaran Lebih — menghitung SiLPA BLUD yang dapat digunakan tahun berikutnya sesuai aturan).
   - **Neraca** (Posisi Kas di Bendahara Penerimaan/Pengeluaran/Bank BJB, Piutang Netto dikurangi Penyisihan Piutang Tak Tertagih, Persediaan Farmasi/BMHP/Gizi/Non-Medis, Aset Tetap/BMD & Akumulasi Penyusutan, Kewajiban/Utang Usaha/Utang Remunerasi/Uang Muka Pasien, serta Ekuitas).
   - **LO** (Laporan Operasional — menyandingkan Pendapatan-LO termasuk hibah non-kas dengan seluruh Beban Operasional Akrual termasuk beban penyusutan dan beban penyisihan piutang).
   - **LPE** (Laporan Perubahan Ekuitas).
   - **LAK** (Laporan Arus Kas — diklasifikasikan ke Aktivitas Operasi, Investasi Aset Non-Keuangan, Pendanaan, dan Transitoris).
   - **CaLK** (Catatan atas Laporan Keuangan — generator otomatis narasi dan tabel rincian lampiran pengungkapan PSAP 13).
3. **Pelaporan Manajerial Profitabilitas RS (Basis SAK / Cost Center)**:
   - Di samping format akun pemerintah (Permendagri 90/2019), sistem menyediakan tampilan *Cost Center P&L* (Laba/Rugi per Instalasi: IGD, Klinik Pagoda, Rawat Inap, ICU, IBS, Lab, Radiologi, Farmasi) untuk pengambilan keputusan bisnis internal Direksi.

### 3.3 Penatausahaan Keuangan BLUD, SP3B/SP2B, Bank BJB, Utang/Piutang & Perpajakan CoreTax

1. **Penatausahaan & Pemisahan Tugas (*Segregation of Duties*)**:
   - **Bendahara Penerimaan BLUD**: Mengelola Buku Kas Umum (BKU) Penerimaan, menerima setoran kasir dan verifikasi mutasi masuk VA/QRIS/klaim di Bank BJB, menerbitkan Surat Tanda Setoran (STS).
   - **Bendahara Pengeluaran BLUD**: Mengelola uang persediaan internal BLUD, menyusun **SPP (Surat Permintaan Pembayaran)** jenis UP/GU/TU/LS BLUD berdasarkan bukti belanja terverifikasi.
   - **Pejabat Keuangan / PPK-BLUD**: Memeriksa kelengkapan pertanggungjawaban SPP dan menerbitkan **SPM BLUD**.
   - **Pemimpin BLUD (Direktur)**: Mengotorisasi **SP2D Internal BLUD / Perintah Pemindahbukuan** melalui persetujuan elektronik (BSrE / token Bank BJB CMS).
2. **Mekanisme Pengesahan SP3B -> SP2B & Integrasi SIPD-RI Kemendagri**:
   - Karena kas operasional BLUD dikelola langsung oleh UOBK RSD Sidawangi di luar RKUD Pemprov Jabar, pengesahan ke Bendahara Umum Daerah (BUD / BPKAD Pemprov Jabar) wajib dilakukan secara berkala (bulanan/triwulanan):
   - Modul Akuntansi SIMRS secara otomatis mengompilasi BKU Penerimaan, BKU Pengeluaran, saldo awal/akhir kas BLUD, dan rincian sub-kegiatan/kode rekening Kepmendagri 900.1.15.5 menjadi dokumen **SP3B (Surat Permintaan Pengesahan Pendapatan dan Belanja)** beserta **SPTJ (Surat Pernyataan Tanggung Jawab)** dan lampiran rekening koran Bank BJB.
   - Sistem menghasilkan berkas ekspor terstruktur (format JSON/Excel/PDF sesuai skema unggahan modul **e-BLUD / Penatausahaan SIPD-RI**) dan mendukung koneksi API bila kanal integrasi BPKAD/SIPD-RI dibuka.
   - Setelah BUD BPKAD Pemprov Jabar menerbitkan **SP2B**, operator mencatat nomor dan tanggal SP2B di SIMRS sebagai kunci tutup buku periode (*period lock*) agar laporan konsolidasi LKPD Pemprov Jabar sinkron 100%.
3. **Rekonsiliasi Bank BJB Otomatis (Host-to-Host)**:
   - Penarikan mutasi rekening koran harian otomatis dari **Bank BJB** (API/SFTP MT940/CSV terenkripsi).
   - Mesin *Auto-Reconciliation* melakukan pencocokan 3 arah (*3-Way Bank Match*): `Mutasi Rekening Koran BJB` <-> `Log Payment Gateway VA/QRIS/EDC` <-> `Jurnal Kas Masuk/Keluar SIMRS`.
   - Selisih berupa jasa giro/bunga bank, biaya administrasi transfer, atau transaksi masuk tanpa nomor referensi VA (*unidentified deposit*) masuk ke antrean *Pending Reconciliation* untuk diselesaikan Bendahara Penerimaan sebelum tutup buku bulanan.
4. **Manajemen Kas, Utang Vendor (*3-Way Matching*) & Penyisihan Piutang**:
   - **Likuiditas & Cash Flow Forecasting**: Dasbor proyeksi kas 30/90/180 hari yang menggabungkan jadwal estimasi pencairan klaim BPJS/COB vs jadwal jatuh tempo utang obat/alkes PBF dan jadwal pembayaran gaji/remunerasi.
   - **Utang Usaha & 3-Way Matching Wajib**: Tagihan dari vendor/PBF hanya dapat dibukukan sebagai Utang Usaha dan diproses ke SPP jika lulus pencocokan otomatis antara: **(1) PO/SPK yang sah**, **(2) Berita Acara Serah Terima (BAST) dari Gudang Farmasi/Logistik**, dan **(3) Faktur Vendor / e-Faktur Pajak**.
   - **Piutang & Penyisihan Piutang Tak Tertagih**: Per akhir tahun/triwulan, sistem menjalankan klasifikasi umur piutang (*Lancar, Kurang Lancar, Diragukan, Macet*) sesuai Peraturan Gubernur tentang Kebijakan Akuntansi Pemprov Jabar dan menghitung otomatis beban **Penyisihan Piutang Tidak Tertagih** (baik untuk piutang pasien umum menunggak maupun potensi piutang klaim kedaluwarsa/dispute final) ke dalam LO dan Neraca.
5. **Kepatuhan Perpajakan Rumah Sakit (CoreTax DJP Ready)**:
   - Master data pegawai, dokter mitra, dan vendor wajib menyimpan **NIK/NPWP 16-digit tervalidasi CoreTax**.
   - **PPh Pasal 21 (PP 58/2023 & PMK 168/2023)**:
     - Untuk **Pegawai Tetap** (PNS, PPPK, Pegawai Tetap BLUD): perhitungan bulanan menggunakan **Tarif Efektif Rata-Rata (TER Kategori A/B/C)** sesuai status PTKP pada bulan Januari–November, dan penyesuaian tarif Pasal 17 tahunan di masa pajak Desember.
     - Untuk **Dokter Bukan Pegawai / Mitra** (tidak lagi membedakan berkesinambungan vs tidak berkesinambungan): otomatis menggunakan **Dasar Pengenaan Pajak (DPP) = 50% × Penghasilan Bruto Jasa Medis**, dikalikan **tarif progresif Pasal 17 ayat (1) huruf a UU PPh** secara akumulatif dalam tahun kalender berjalan.
   - **PPh Pasal 22, Pasal 23 & Pasal 4(2)**: Pemotongan otomatis saat pembuatan SPP/pembayaran vendor atas pembelian barang/alkes, jasa kalibrasi/maintenance/IT/konsultan, dan sewa gedung/peralatan.
   - **PPN (PP No. 49 Tahun 2022)**: Jasa pelayanan kesehatan medis di RSUD **dibebaskan dari PPN**; penyerahan obat pasien rawat inap yang menjadi satu kesatuan paket perawatan medis bebas PPN, sedangkan transaksi barang/jasa kena pajak (misal penjualan obat bebas non-pasien rawat inap, sewa ruang komersial/kantin/parkir, atau pungutan PPN WAPU atas pengadaan vendor PKP) dipisahkan kode pajaknya secara otomatis.
   - Seluruh pemotongan pajak dapat diekspor ke format XML/Excel siap impor ke portal **e-Bupot CoreTax DJP**.

### 3.4 Akuntansi Biaya & Unit Cost (Activity-Based Costing / ABC)

Agar Direksi UOBK RSD Sidawangi dapat menetapkan tarif layanan BLUD berbasis bukti ilmiah dan menganalisis kecukupan tarif iDRG secara akurat, sistem menyertakan mesin **Activity-Based Costing (ABC)** yang berjalan di atas gudang data OLAP:
- **Layer 1 — Biaya Langsung (*Direct Costs*)**: Konsumsi BHP/reagen/obat per tindakan (dari riwayat bill of materials/pemakaian aktual), depresiasi langsung alat medis spesifik di ruangan tersebut (misal depresiasi mesin Bronkoskop, GeneXpert, CT-Scan), dan jasa tenaga pelaksana langsung.
- **Layer 2 — Alokasi Biaya Penunjang (*Step-Down Overhead Allocation*)**: Biaya operasional unit non-penghasil pendapatan (*non-revenue centers*: IPSRS, Listrik/Genset, HVAC Ruang Isolasi Tekanan Negatif, IPAL, Limbah B3, Laundry/CSSD, Dapur/Gizi, Administrasi & Manajemen) didistribusikan secara berjenjang ke unit penghasil layanan menggunakan *cost driver* terukur (misal: `m²` luas lantai untuk biaya gedung/AC, `kWh`/titik daya untuk listrik, `kg` berat cucian untuk laundry, `jam teknisi` untuk IPSRS, `jumlah porsi` untuk gizi, dan `headcount` untuk SDM).
- **Output Analitis**: Menghasilkan **Unit Cost Riil per Tindakan, per Poliklinik, dan per Kode iDRG/INA-CBG**, membandingkan *Cost Recovery Rate (CRR)* setiap layanan agar manajemen mengetahui layanan mana yang mensubsidi layanan lain dan menyusun naskah akademik pembaruan Pergub/SK Tarif BLUD.

---

## 4. Sistem Remunerasi & Jasa Pelayanan (Jaspel) BLUD

Mengacu pada **Peraturan Gubernur Jawa Barat Nomor 33 Tahun 2023** tentang Remunerasi pada UOBK BLUD di Lingkungan Dinas Kesehatan Pemprov Jawa Barat (serta penyelarasan dengan **Pergub Jabar No. 67 Tahun 2023** mengenai TPP PPPK dan ketentuan pilihan skema penghasilan ASN di BLUD), modul Remunerasi dirancang dengan **Dynamic Formula Rule Engine (Zero Hardcode)**.

### 4.1 Arsitektur Rule Engine & Sumber Dana Remunerasi

- **Rule Engine Berbasis Versi (*Decision Table & Expression DSL*)**: Seluruh persentase pembagian jasa sarana vs jasa pelayanan, bobot indeks poin, dan porsi distribusi antar kelompok profesi disimpan dalam tabel konfigurasi berversi (`remuneration_rule_versions`) yang mengikuti SK Direktur / Pergub Jabar tanpa perlu mengubah kode sumber aplikasi.
- **Pemisahan Sumber Pendapatan (*Pool Separation*)**:
  1. **Jasa Pelayanan Pasien Umum / Asuransi / Korporasi**: Diambil langsung dari komponen `jasa_pelayanan` yang tertera pada item tarif saat tagihan berstatus **Lunas / Terbayar** (basis kas riil, sehingga RS tidak membayarkan jasa atas piutang yang belum cair!).
  2. **Jasa Pelayanan Klaim JKN (BPJS INA-CBG/iDRG) & Jamkesda**: Ditarik saat Berita Acara (BA) Layak / Dana Klaim **Cair ke Rekening Bank BJB**. Proporsi jasa pelayanan ditetapkan sesuai Pergub/SK Direktur (misal alokasi persentase dari total klaim bersih cair setelah dikurangi porsi biaya operasional/BHP tertentu jika diatur demikian), lalu dibagi menjadi dua kantong (*pool*):
     - **Pos Langsung (*Direct / Fee-for-Service Pool*)**: Dibagikan kepada DPJP, Dokter Operator, Dokter Anestesi, Dokter Jaga/IGD, dan Dokter Penunjang (Radiologi/Lab/PA) berdasarkan poin nilai relatif tindakan/visite/konsultasi yang benar-benar dilakukan dan diverifikasi di RME pada episode klaim tersebut.
     - **Pos Kebersamaan / Tidak Langsung (*Indirect / Point System Pool*)**: Dibagikan kepada seluruh pegawai fungsional & penunjang (Perawat, Bidan, Apoteker/TTK, Analis Lab, Radiografer, Fisioterapis, Nutrisionis, IPSRS, Rekam Medis, Casemix, Administrasi, dan Pejabat Pengelola/Manajemen BLUD).

### 4.2 Sistem Poin/Skor Multi-Indeks (Konteks Risiko Paru & TB-MDR Sidawangi)

Total skor poin bulanan seorang pegawai $i$ dihitung secara transparan sebagai fungsi perkalian/penjumlahan berbobot sesuai konfigurasi SK Direktur:

$$\text{Total Poin Pegawai}_i = (\text{Basic} + \text{Kompetensi} + \text{Risiko} + \text{Emergency/Beban}) \times \text{Faktor Kehadiran} \times \text{Faktor Kinerja/RME}$$

Dengan 5 dimensi indeks yang ditarik langsung dari modul HRIS, Klinis, dan Casemix:
1. **Indeks Dasar (*Basic Index*)**: Pendidikan terakhir, masa kerja di RS/Pemprov, pangkat/golongan atau status kepegawaian.
2. **Indeks Kompetensi & Tanggung Jawab (*Position & Grade Index*)**: Kelas jabatan, peran kepala instalasi/ruangan/komite/SPI/tim casemix/PPK, serta sertifikasi keahlian khusus (misal perawat bersertifikat ICU, OK, atau penatalaksanaan TB-RO).
3. **Indeks Risiko / Paparan Infeksius (*Hazard & Airborne Risk Index*)**: Fitur krusial khas **UOBK RSD Sidawangi**:
   - Bobot risiko tinggi diberikan secara otomatis berdasarkan penempatan unit kerja aktif dan jam shift aktual di area berisiko tinggi: **Klinik Pagoda TB-MDR/TB-RO**, **Ruang Isolasi Tekanan Negatif**, **Lab Mikrobiologi/BTA/GeneXpert**, **Ruang Bronkoskopi**, **IGD**, **ICU**, **Kamar Operasi**, **Radiologi (paparan radiasi pengion)**, dan **Petugas TPS Limbah B3/IPAL**.
4. **Indeks Beban Kerja & Kehadiran**: Persentase kehadiran aktual dari presensi biometrik/geofencing, bobot shift malam/hari libur nasional, jumlah pasien kelolaan, atau jumlah resep/sampel diverifikasi per unit.
5. **Indeks Kinerja (KPI) & Kepatuhan RME (*Compliance Penalty/Bonus Gate*)**:
   - Terintegrasi langsung dengan audit **KLPCM RME** dan **Casemix**:
     - Apabila seorang dokter memiliki tunggakan **Resume Medis Pulang belum ditandatangani TTE > 2×24 jam** atau ketidaklengkapan CPPT melewati ambang batas, sistem dapat memotong porsi KPI/menahan sementara (*hold*) pencairan jasa pelayanan individu yang bersangkutan hingga kewajiban dokumentasi diselesaikan!
     - Sebaliknya, ketepatan waktu dan kelengkapan dokumentasi CDI yang mencegah pending klaim memberi bobot skor KPI penuh/bonus kinerja.

### 4.3 Pengamanan Ganda ASN (TPP vs Remunerasi), Transparansi Slip Poin & Pajak

- **Pencegahan Pembayaran Ganda (*Double-Dipping Guard*)**: Sesuai kebijakan kepegawaian Pemprov Jawa Barat, pegawai ASN (PNS & PPPK) yang bertugas di UOBK BLUD hanya diperkenankan memilih salah satu skema penghasilan tambahan dalam satu tahun anggaran (**TPP APBD via SIAP Jabar/SiJITU** *atau* **Remunerasi BLUD**). Master HRIS mengunci flag `compensation_scheme_fy` per pegawai per tahun anggaran sehingga pegawai yang memilih TPP APBD otomatis dikecualikan dari komponen insentif/tunjangan remunerasi BLUD (atau hanya menerima porsi yang diperbolehkan aturan Pergub Jabar).
- **Siklus Persetujuan & Payroll Bank BJB**:
  1. Tarik data transaksi lunas/klaim cair + data absensi + data KLPCM RME (`T+1` s.d. `T+5` awal bulan).
  2. Terbitkan **Simulasi Draft Slip Poin** ke Portal Pegawai (jendela sanggahan *dispute window* 2–3 hari kerja agar pegawai dapat mengecek jika ada tindakan/shift yang terlewat).
  3. Verifikasi Tim Remunerasi & Pejabat Keuangan -> Persetujuan Direktur.
  4. Hitung otomatis potongan **PPh 21** (TER untuk PNS/PPPK/Pegawai BLUD; DPP 50% × tarif progresif Pasal 17 untuk dokter mitra bukan pegawai) dan potongan koperasi/pinjaman internal.
  5. Eksekusi pembayaran *payroll batch* via **Host-to-Host Bank BJB** dan terbitkan **Slip Remunerasi Digital** terperinci.

---

## 5. Supply Chain, Farmasi Logistik & Pengadaan (E-Katalog V6 LKPP)

Modul rantai pasok menyatukan kendali ketat obat, bahan medis habis pakai (BMHP), reagen laboratorium, implan bedah, dan barang non-medis agar tidak terjadi kekosongan obat vital (*stockout*) maupun kerugian akibat obat kedaluwarsa (*expired loss*).

### 5.1 Perencanaan Kebutuhan: RKO, ABC-VEN & AI Demand Forecasting

- **Penyusunan RKO (Rencana Kebutuhan Obat) & Perencanaan Tahunan/Triwulanan**:
  - **Metode Konsumsi**: Menghitung rata-rata pemakaian bulanan 12 bulan terakhir yang telah dikoreksi terhadap hari kekosongan stok (*adjusted average consumption*), ditambah *lead time* pengiriman PBF dan *safety stock* dinamis.
  - **Metode Morbiditas**: Mengestimasi kebutuhan obat berdasarkan jumlah kasus kunjungan klinis (khususnya proyeksi kohort pasien **TB Sensitif** dan **TB-MDR/TB-RO** Klinik Pagoda yang menjalani terapi jangka panjang 6–24 bulan agar stok regimen BPaL/BPaLM dan obat lini kedua tidak pernah terputus).
  - **Analisis Matriks ABC-VEN**: Mengelompokkan seluruh item ke dalam 9 sel (`AV, AE, AN, BV, BE, BN, CV, CE, CN`) sehingga komite farmasi & pengadaan memprioritaskan pengendalian stok ketat dan dana pada kategori **AV/AE** (menyerap dana besar sekaligus vital/esensial untuk menyelamatkan nyawa, seperti obat ICU, trombolitik, antibiotik lini akhir, inhalasi bronkodilator, dan reagen TCM GeneXpert).
- **AI Demand Forecasting (Visi 2026–2036+)**:
  - Model analitik prediktif di atas *Data Warehouse* menganalisis tren musiman (lonjakan ISPA/pneumonia/eksaserbasi asma-PPOK pada musim pancaroba/hujan di wilayah Cirebon), rencana jadwal operasi elektif IBS, serta perubahan target program TB Dinas Kesehatan untuk menghasilkan rekomendasi **Auto-Reorder Point (ROP)** dan simulasi penganggaran pengadaan 3–6 bulan ke depan.

### 5.2 Pengadaan BLUD & Integrasi E-Katalog V6 (INAPROC LKPP)

Mengacu pada **Perpres No. 46 Tahun 2025** (perubahan kedua Perpres 16/2018) serta **Pasal 76 Permendagri No. 79 Tahun 2018**, modul pengadaan mendukung pemisahan alur hukum sesuai sumber dana:

1. **Alur Dana APBD**: Wajib mengikuti ketentuan PBJP Pemerintah secara penuh, terhubung dengan identifikasi kode **RUP (SiRUP)** dan pemilihan paket pada **E-Katalog V6 (INAPROC LKPP)** (termasuk fitur *e-purchasing*, negosiasi harga, atau mini-kompetisi).
2. **Alur Dana Fleksibilitas Pendapatan BLUD (Pasal 76 ayat 2 Permendagri 79/2018)**: Mengikuti Peraturan Gubernur Jawa Barat tentang Pedoman Pengadaan Barang/Jasa pada BLUD yang lebih lincah untuk pengadaan obat CITO/reagen/alkes operasional, namun tetap memakai alur digital teraudit:
   - `Usulan Unit/Instalasi` -> `Cek Pagu RBA & Encumbrance (Akuntansi)` -> `Verifikasi Spesifikasi & Izin Edar (NIE/AKL/AKD) + Nilai TKDN` -> `Persetujuan PPK/PPTK/Pejabat Pengadaan` -> `Pemilihan Jalur (E-Katalog V6 INAPROC / Pengadaan Langsung BLUD / CITO)` -> `Penerbitan SPK/Kontrak & Jadwal Termin` -> `Pemeriksaan Barang oleh Tim Pemeriksa (PPHP/PjPHP) & Penerbitan BAST`.
3. **Kepatuhan TKDN & P3DN**: Setiap katalog barang pengadaan menyimpan persentase **TKDN (Tingkat Komponen Dalam Negeri)**, status Produk Dalam Negeri (PDN), nomor Izin Edar BPOM/Kemenkes, dan ID Produk INAPROC V6 guna pelaporan otomatis realisasi belanja P3DN kepada Pemprov Jawa Barat dan APIP/BPKP.

### 5.3 Manajemen Gudang Bertingkat, FEFO/FIFO, Konsinyasi & Stok Opname

- **Struktur Multi-Gudang & Pemisahan Kepemilikan Stok**:
  - **Gudang Farmasi Induk** (terbagi ke sub-lokasi fisik/rak dengan kontrol lingkungan: Obat Reguler, **Obat Program Pemerintah / Hibah Dropping TB-MDR** yang dipisahkan *virtual ledger*-nya meski disimpan di gudang farmasi, **Narkotika & Psikotropika** dengan otorisasi ganda & ekspor otomatis laporan **SIPNAP Kemenkes**, Sitostatika/B3 Farmasi, serta **Reagen & Vaksin *Cold-Chain* 2–8°C** dengan sensor IoT suhu otomatis).
  - **Gudang Non-Medis**: ATK, percetakan rekam medis/gelang/etiket, logistik rumah tangga, suku cadang IPSRS, bahan makanan kering/basah Gizi.
  - **Depo Satelit & Stok Ruangan**: Depo Rawat Jalan, Depo Rawat Inap (mendukung dispensing UDD/ODD), Depo IGD 24 jam, Depo IBS/OK, *Floor Stock* terstandar di bangsal, serta **Troli Emergensi** (pelacakan nomor segel plastik *tamper-evident*, cek kedaluwarsa mingguan, dan otomatis menerbitkan permintaan pengisian ulang ke depo farmasi begitu segel dibuka pada kejadian *Code Blue*).
- **Strict FEFO (*First Expired First Out*) & Recall Management**:
  - Setiap transaksi mutasi antar-gudang maupun dispensing pasien **wajib** mengikat `batch_number` dan `expiry_date`. Sistem secara default mengunci pilihan batch ke **FEFO** (kecuali kasus khusus yang membutuhkan justifikasi apoteker).
  - **Alert Kedaluwarsa Bertingkat**: Peringatan otomatis pada **H-180, H-90, H-60, dan H-30** sebelum kedaluwarsa. Untuk H-90/H-60, sistem menyarankan **Retur ke PBF/Vendor** (sesuai klausul kontrak retur ED) atau **Mutasi Redistribusi** ke depo dengan perputaran tinggi.
  - **Penarikan Produk (*Batch Recall*)**: Apabila BPOM/prinsipal mengumumkan penarikan nomor batch tertentu, apoteker cukup memasukkan `kode_obat + nomor_batch` -> dalam < 2 detik sistem mengkarantina seluruh sisa stok batch tersebut di semua depo sekaligus mencetak daftar seluruh pasien yang pernah menerima batch tersebut untuk tindak lanjut klinis!
- **Manajemen Konsinyasi Alkes & Implan (Khususnya Bedah & Orthopedi)**:
  - Barang konsinyasi (plate, screw, prosthesis orthopedi, stent, implan bedah) dicatat masuk ke Depo OK dengan status kepemilikan `CONSIGNMENT_VENDOR` (**tidak** menambah nilai persediaan atau utang di Neraca BLUD saat barang titip tiba).
  - Saat digunakan di kamar operasi, perawat OK memindai **Barcode UDI (Unique Device Identifier) / Lot Implan** pada form Laporan Operasi pasien -> dalam satu transaksi atomik sistem: (1) mengurangi stok konsinyasi, (2) mem-posting biaya implan ke Billing Pasien sesuai aturan penjamin, dan (3) menerbitkan **Bukti Pemakaian Konsinyasi** untuk memicu pembuatan PO/BAST resmi guna penagihan faktur ke vendor!
- **Stok Opname Mobile Barcode/RFID**:
  - Mendukung ***Cycle Count*** (opname bergilir harian/mingguan pada obat *fast-moving*, High-Alert, dan Narkotika tanpa menghentikan layanan RS) maupun ***Full Stock Opname*** periodik menggunakan perangkat mobile/scanner barcode & RFID.
  - Menerapkan fitur ***Blind Count*** (petugas penghitung tidak melihat angka saldo sistem di layar saat menginput hasil hitung fisik) untuk integritas audit, lalu menghasilkan Laporan Selisih Opname yang memerlukan otorisasi Direktur sebelum melakukan jurnal penyesuaian persediaan di Neraca.

---

## 6. Manajemen Aset, BMD Pemprov Jabar & Fasilitas RS (CMMS / IPSRS / MFK / ASPAK)

Modul ini menjamin keandalan fisik rumah sakit sekaligus menjaga kesesuaian 100% antara catatan aset internal RSUD dengan neraca Barang Milik Daerah (BMD) Pemerintah Provinsi Jawa Barat serta pelaporan fasilitas nasional Kemenkes.

### 6.1 Register Aset Tetap, Kodefikasi BMD Pemprov Jabar & Penyusutan Otomatis

- **Dual-Identity Asset Registry**: Setiap aset tetap memiliki **ID Aset Unik + QR/RFID Tag** untuk pelacakan lapangan serta wajib terpetakan ke **Kodefikasi BMD 7-level sesuai Permendagri No. 108 Tahun 2016** (Golongan, Bidang, Kelompok, Sub-Kelompok, Sub-Sub-Kelompok, hingga Register Barang) dan mengikuti tata kelola perubahan terbaru **Permendagri No. 7 Tahun 2024** tentang Pengelolaan Barang Milik Daerah.
- **Klasifikasi Kartu Inventaris Barang (KIB)**:
  - KIB A (Tanah), KIB B (Peralatan dan Mesin — termasuk seluruh alkes medis/non-medis), KIB C (Gedung dan Bangunan — termasuk bangunan bersejarah/heritage eks-Sanatorium 1939 yang memerlukan klasifikasi pemeliharaan khusus), KIB D (Jalan, Irigasi & Jaringan — termasuk jaringan gas medis dan IPAL), Aset Tak Berwujud (lisensi SIMRS/software), serta **Reklasifikasi Aset Rusak Berat / Usulan Penghapusan** sesuai Permendagri 7/2024 agar tidak mengotori aset produktif.
- **Penyusutan Otomatis & Rekonsiliasi BPKAD**:
  - Menghitung penyusutan bulanan otomatis (metode Garis Lurus sesuai masa manfaat yang ditetapkan dalam Perkada Pemprov Jabar), memposting **Beban Penyusutan (LO)** dan **Akumulasi Penyusutan (Neraca)** secara otomatis, serta mengekspor format rekonsiliasi mutasi BMD (perolehan, kapitalisasi pemeliharaan, mutasi antar-ruangan/KIR, penghapusan) ke sistem aset BPKAD Pemprov Jabar.

### 6.2 Sinkronisasi ASPAK, CMMS Kalibrasi & Patient Safety Interlock ke Modul Klinis

- **Integrasi ASPAK Kemenkes (Permenkes No. 31 Tahun 2018)**:
  - Master lokasi ruangan dan alat kesehatan SIMRS diselaraskan langsung dengan taksonomi ruangan & kode alat **ASPAK Kemenkes**, sehingga jumlah tempat tidur (termasuk kelas KRIS & isolasi tekanan negatif), ketersediaan ventilator, CT-Scan, X-Ray, bronkoskop, spirometer, dan GeneXpert siap diekspor/disinkronkan otomatis ke ASPAK (menunjang kepatuhan perizinan berbasis kemampuan layanan **Permenkes 6/2026**).
- **CMMS (Computerized Maintenance Management System) & Jadwal Kalibrasi**:
  - Penjadwalan otomatis *Preventive Maintenance (PM)* bulanan/triwulanan dan **Jadwal Kalibrasi Tahunan BPFK / Institusi Pengujian Terakreditasi** untuk seluruh alat kesehatan.
  - Menyimpan sertifikat hasil kalibrasi digital (PDF), nomor seri, riwayat perbaikan, biaya pemeliharaan kumulatif (untuk analisis kapan suatu alat lebih ekonomis diganti baru daripada terus diperbaiki), dan pengingat H-60/H-30 sebelum sertifikat kalibrasi habis.
- **Safety Interlock ke Modul Klinis/Penunjang**:
  - Status kalibrasi dan kelayakan alat di CMMS terhubung langsung ke RME/Penjadwalan Alat: apabila sebuah alat medis (misal Ventilator #03, Mesin Anestesi OK-2, Spirometer, atau CT-Scan) berstatus **`RUSAK / OUT_OF_SERVICE`** atau **`KALIBRASI_KEDALUWARSA`**, sistem menampilkan tanda peringatan merah keras pada modul Penjadwalan OK/RIS/LIS dan mencegah alat tersebut dipilih untuk tindakan elektif baru sampai IPSRS menutup tiket perbaikan/kalibrasi.
- **Work Order & SLA IPSRS**:
  - Petugas ruangan memindai stiker QR pada alat/fasilitas yang bermasalah dari tablet/PC ruangan -> tiket *Work Order* otomatis membawa identitas aset, lokasi ruangan, dan riwayat servis sebelumnya -> diklasifikasikan berdasarkan tingkat urgensi (*Kritis IGD/ICU/OK/Isolasi TB-MDR* SLA respon ≤ 15 menit; *Sedang* ≤ 4 jam; *Rutin* ≤ 24 jam) -> pemakaian suku cadang otomatis mengurangi stok gudang IPSRS.

### 6.3 Utilitas Kritis MFK (HVAC Isolasi TB-MDR), Linen, Gizi, Limbah B3 & IPAL

1. **Monitoring Utilitas Kritis MFK (STARKES KMK 1596/2024 Bab MFK & Kerangka Teknis Permenkes 6/2026, menggantikan PMK 40/2022)**:
   - **HVAC Ruang Isolasi Tekanan Negatif (TB-MDR/TB-RO)**: Pencatatan log harian (dan kesiapan integrasi sensor IoT kontinu) untuk memantau perbedaan tekanan udara ruangan terhadap koridor (**wajib negatif minimal -2,5 Pa**), laju pertukaran udara (**≥ 12 ACH**), suhu/kelembaban, serta jam operasional & jadwal penggantian **Filter HEPA**. Jika tekanan berubah menjadi positif atau sistem *exhaust* mati, alarm seketika dikirim ke IPSRS, Kepala Ruangan Isolasi, dan Komite PPI!
   - **Gas Medis Sentral**: Pemantauan level tangki Oksigen cair (VIE/Liquid Tank) & cadangan silinder manifold, tekanan pipa O2/N2O/Udara Tekan/Vakum di setiap zona lantai dengan peringatan batas isi ulang minimum.
   - **Genset & Kelistrikan (ATS/AMF)**: Pencatatan uji beban mingguan (*warming up* & simulasi transfer daya < 10 detik), stok BBM solar cadangan, serta status kesehatan baterai UPS ruang server, ICU, dan IBS.
2. **Manajemen Linen & Laundry (Pemisahan Infeksius Paru)**:
   - Penimbangan dan pelacakan siklus per kilogram antara **Linen Infeksius** (terutama dari Klinik Pagoda/Isolasi TB-MDR/OK/IGD, dimasukkan ke kantong infeksius kuning/larut air) vs **Linen Non-Infeksius**.
   - Pencatatan *turnaround* tiap tahap: `Pengambilan Ruangan -> Sortir & Timbang -> Cuci Disinfeksi Suhu Tinggi/Kimia -> Pengeringan & Setrika -> Penyimpanan Bersih -> Distribusi` untuk memastikan kepatuhan PPI serta menekan angka kehilangan linen ruangan.
3. **Manajemen Gizi / Dapur Instalasi Gizi**:
   - Terintegrasi dua arah dengan **Order Diet RME (ADIME)**: daftar diet seluruh pasien rawat inap per jam makan (termasuk penandaan khusus **Diet Tinggi Kalori Tinggi Protein (TKTP)** bagi pasien TB/TB-MDR, diet DM, rendah garam, cair/NGT, dan pasien alergi) otomatis menjadi *production sheet* dapur tanpa kertas catatan manual!
   - Pengelolaan **Resep Standar & Siklus Menu (Siklus 10 Hari + Hari ke-31)**, manajemen pembelian bahan makanan basah harian & bahan kering gudang, perhitungan otomatis **HPP (Harga Pokok Produksi) per porsi makan**, serta pencatatan **Sisa Makanan (*Plate Waste*)** untuk indikator mutu gizi dan efisiensi belanja dapur.
4. **Pengelolaan Limbah B3 Medis & IPAL (Terintegrasi KLHK & Kemenkes)**:
   - Pencatatan timbangan limbah harian per unit penghasil dengan kategori ketat (Infeksius, Benda Tajam/*Safety Box*, Patologis, Farmasi Kedaluwarsa, Sitotoksik/Kimia) dilengkapi cetak label QR sebelum masuk ke **TPS Limbah B3**.
   - Pengawasan batas waktu maksimal penyimpanan di TPS Limbah B3 (alarm jika mendekati batas waktu simpan sesuai suhu/peraturan PP 22/2021), pencatatan serah terima ke pihak pengangkut/pengolah berizin (*transporter*), serta ekspor data manifes siap lapor ke **Festronik & SIRAJA KLHK** dan **SIKELIM Kemenkes**.
   - **Log Harian IPAL**: Pencatatan debit harian air limbah (m³), pemakaian kaporit/koagulan, serta pencatatan hasil uji laboratorium berkala efluen IPAL (pH, BOD, COD, TSS, Amoniak, Total Coliform mengacu pada **PermenLHK P.68/2016** & standar baku mutu fasyankes) dengan peringatan dini apabila hasil mendekati ambang batas baku mutu lingkungan.

---

## 7. HRIS / Manajemen SDM Khusus UOBK BLUD Pemprov Jawa Barat

UOBK RSD Sidawangi mengelola tenaga kerja majemuk dalam satu atap pelayanan 24/7. Modul HRIS tidak hanya mengurus absensi dan cuti, melainkan berfungsi sebagai **otoritas gerbang legalitas klinis (*Clinical Compliance Gate*)**.

### 7.1 Pengelolaan Multi-Status Pegawai & Integrasi SIAP Jabar / SiJITU

Master Data Pegawai (`employees`) memisahkan atribut dasar kepegawaian dengan atribut kontrak/kompensasi per status:
1. **ASN PNS Pemprov Jawa Barat**: Mencatat NIP, pangkat/golongan ruang, jabatan fungsional/struktural, kelas jabatan, serta sinkronisasi data kehadiran dan aktivitas kinerja harian ke ekosistem kepegawaian Pemprov Jabar (**SIAP Jabar** dan **SiJITU** untuk koordinasi gaji APBD & opsi TPP vs Remunerasi BLUD).
2. **ASN PPPK Pemprov Jawa Barat**: Mencatat Nomor Induk PPPK (NI PPPK), masa berlaku perjanjian kerja kontrak, pengingat perpanjangan kontrak H-180/H-90, serta pemetaan hak penghasilan sesuai **Pergub Jabar No. 67 Tahun 2023** (atau skema Remunerasi BLUD sesuai pilihan tahun anggaran).
3. **Pegawai BLUD Non-ASN**: Dikelola penuh oleh UOBK RSD Sidawangi berbasis Pola Tata Kelola BLUD — meliputi kontrak kerja, evaluasi masa percobaan, skala gaji pokok BLUD, tunjangan, pemotongan iuran BPJS Kesehatan & BPJS Ketenagakerjaan (JKK, JKM, JHT, JP), serta pencadangan pesangon/manfaat pensiun sesuai Permendagri 79/2018.
4. **Dokter Tamu / Mitra / Peserta Didik (Co-Ass / PPDS)**: Mencatat PKS/MOU kerja sama pendidikan atau surat tugas mitra, jadwal praktik khusus, dan skema perhitungan jasa medis mitra (DPP 50% PPh 21).

### 7.2 Penjadwalan Shift 24/7 Kompleks, Presensi Biometrik/Geofencing & Cuti/Lembur

- **Smart Shift Rostering Engine**:
  - Dirancang untuk instalasi 24/7 (IGD, ICU, Bangsal Paru/Isolasi Tekanan Negatif, IBS/OK, Farmasi 24 jam, Lab, Radiologi, Keamanan, IPSRS).
  - Mendukung pola rotasi Pagi/Sore/Malam/Middle/On-Call, **Aturan Perlindungan Kelelahan (*Fatigue Rule*)** (misal blokir/warning penjadwalan shift pagi tepat setelah shift malam, atau batas maksimal shift malam berturut-turut), serta **Aturan Komposisi Kompetensi Shift** (contoh: setiap shift di ruang ICU dan Ruang Isolasi TB-MDR *wajib* memiliki minimal 1 perawat ketua tim bersertifikat pelatihan khusus ICU/TB-RO).
  - Fitur tukar shift antar-pegawai (*Shift Swap*) dengan validasi kesetaraan kompetensi dan persetujuan Kepala Ruangan secara elektronik.
- **Presensi Biometrik & Geofencing Mobile**:
  - Mendukung penarikan data real-time dari terminal wajah/sidik jari ruang perawatan serta aplikasi mobile pegawai yang memvalidasi koordinat **Geofencing** area gedung UOBK RSD Sidawangi + *anti-mock GPS detection* + *liveness selfie*.
  - Terhubung langsung dengan pengajuan Cuti (tahunan, sakit, melahirkan, alasan penting), Dinas Luar/Diklat, dan Surat Perintah Lembur (SPL) berotorisasi atasan agar perhitungan jam kerja aktual ke modul Remunerasi akurat hingga ke satuan menit.

### 7.3 Kredensialing, RKK, SPK, STR/SIP (UU 17/2023) & Kontrol Otorisasi RME

Mengadopsi penuh rezim hukum **UU No. 17 Tahun 2023** dan **PP No. 28 Tahun 2024**, serta mengantisipasi restrukturisasi tata kelola rumah sakit pasca **Permenkes No. 6 Tahun 2026** — di mana **Pasal 84 PMK 6/2026 secara resmi telah mencabut Permenkes No. 755/2011 (Komite Medik) dan Permenkes No. 49/2013 (Komite Keperawatan)** untuk dikonsolidasikan ke dalam kerangka tata kelola baru dengan masa transisi hingga **12 Juni 2028** — modul kredensialing HRIS dirancang **berbasis konfigurasi dinamis (*table-driven/policy-driven*, tidak di-*hardcode* pada struktur komite atau format surat regulasi lama)**:

1. **Tracking Legalitas Profesi Terintegrasi SATUSEHAT SDMK**:
   - **STR (Surat Tanda Registrasi)**: Dicatat sebagai **berlaku seumur hidup** (untuk WNI sesuai UU 17/2023) dengan menyimpan nomor registrasi dan verifikasi status terhadap **SATUSEHAT SDMK**.
   - **SIP / SIPA / SIK (Surat Izin Praktik)**: Berlaku **5 tahun**, dilacak tanggal kedaluwarsanya dengan notifikasi peringatan bertahap pada **H-180, H-90, H-30, dan H-7**, sekaligus memantau progres pengumpulan **SKP (Satuan Kredit Profesi)** pegawai yang disinkronkan dari portofolio Diklat / Plataran Sehat Kemenkes agar perpanjangan SIP tidak terlambat.
2. **Alur Kerja Kredensialing -> RKK -> SPK Digital**:
   - `Pengajuan Berkas Kredensial/Re-Kredensial (Ijazah, STR, SIP, Sertifikat Kompetensi)` -> `Asesmen & Sidang Subkomite Kredensial (Medik/Keperawatan/Nakes Lain)` -> `Penetapan Daftar RKK (Rincian Kewenangan Klinis)` dalam format terstruktur (terpetakan ke daftar kode tindakan di SIMRS!) -> `Penerbitan SPK (Surat Penugasan Klinis) oleh Direktur RSD Sidawangi ber-TTE BSrE`.
3. **Compliance Interlock ke Modul RME & IAM (Zero-Trust Access Gate)**:
   - Ini adalah fitur keselamatan pasien dan kepatuhan hukum paling krusial:
     - Apabila **SIP** atau **SPK** seorang dokter/perawat/apoteker melewati tanggal kedaluwarsa (`EXPIRED`) atau dicabut (`SUSPENDED/REVOKED`), HRIS secara otomatis memancarkan event ke modul IAM & RME untuk **mencabut kemampuan penandatanganan dokumen klinis legal** (tidak dapat menandatangani e-Resep, Resume Medis Pulang, atau Laporan Operasi; hanya akses *read-only* administratif atau harus dilakukan *co-sign* oleh supervisor yang izinnya aktif bila dalam status peserta didik!).
     - Apabila seorang dokter memesan atau mendokumentasikan tindakan spesialistik di luar daftar **RKK aktifnya**, sistem memblokir atau memicu *override alert* darurat khusus IGD yang tercatat ke Komite Medik.
4. **OPPE/FPPE & Manajemen Diklat / Penelitian Klinis**:
   - **FPPE (*Focused Professional Practice Evaluation*)** untuk staf medis baru/evaluasi khusus & **OPPE (*Ongoing Professional Practice Evaluation*)** periodik menarik metrik kinerja langsung dari RME dan Casemix (jumlah kasus ditangani, kepatuhan *Clinical Pathway*, angka komplikasi bedah/infeksi, ketepatan waktu Resume Medis & TTE, kepatuhan SKP).
   - **Diklat & Penelitian**: Melacak pemenuhan pelatihan wajib tahunan akreditasi STARKES (BHD/BLS, PPI, APAR/K3RS, Komunikasi Efektif, TB-RO), mengelola rotasi mahasiswa praktik/koas/residen, serta mencatat protokol dan izin komite etik untuk riset klinis paru/TB-MDR di Sidawangi.

---

## 8. Executive Business Intelligence (BI), CRM & Pengawasan Dewan Pengawas

Seluruh analitik eksekutif dijalankan di atas infrastruktur **OLAP / Data Warehouse terpisah** (bukan menembak database transaksi RME secara langsung) sehingga eksekusi kueri agregasi jutaan baris selama 10 tahun ke belakang berlangsung dalam hitungan milidetik tanpa pernah memperlambat pelayanan IGD maupun poliklinik.

### 8.1 Dashboard Eksekutif Real-Time, Indikator Layanan RS & Profitabilitas iDRG

1. **Indikator Efisiensi Tempat Tidur (Grafik Barber-Johnson & Standar Kemenkes)**:
   - Dihitung otomatis per hari, bulan, triwulan, tahun, serta dapat difilter per kelas perawatan (VIP, KRIS, ICU, Isolasi Tekanan Negatif TB-MDR):
     - **BOR (*Bed Occupancy Rate*)**: Target ideal **60% – 85%** (dengan pemantauan khusus pada ruang Isolasi Tekanan Negatif agar manajemen selalu memiliki buffer kapasitas rujukan TB-MDR wilayah Ciayumajakuning).
     - **ALOS (*Average Length of Stay*)**: Standar umum **6 – 9 hari** (disediakan segmentasi terpisah antara kasus paru akut/bedah vs kasus TB-MDR atau perawatan intensif jangka panjang agar tidak mendistorsi interpretasi kinerja).
     - **TOI (*Turn Over Interval*)**: Target ideal **1 – 3 hari** (memantau pula waktu *bed turnaround* dari status `Pasien Pulang` -> `Selesai Pembersihan/Dekontaminasi PPI` -> `Siap Pakai`).
     - **BTO (*Bed Turn Over*)**: Target ideal **40 – 50 kali/tahun** (atau >30 menurut standar grafik Barber-Johnson).
     - **NDR (*Net Death Rate*)**: Target **≤ 25‰** (kematian ≥ 48 jam per 1.000 pasien keluar).
     - **GDR (*Gross Death Rate*)**: Target **≤ 45‰** (total kematian per 1.000 pasien keluar).
2. **Proyeksi Arus Kas BLUD & Monitoring Realisasi RBA**:
   - Menampilkan kurva realisasi Pendapatan vs Belanja BLUD terhadap target RBA dan batas **Ambang Batas Belanja**, posisi kas harian Bank BJB, rasio **Cost Recovery Rate (CRR)**, serta proyeksi arus kas 30–90 hari mendatang.
3. **Analisis Profitabilitas Layanan & Gap iDRG**:
   - Membandingkan biaya riil (hasil perhitungan *ABC Unit Cost* + konsumsi farmasi/BHP aktual) terhadap nilai klaim **INA-CBG** dan **simulasi iDRG** per KSM, per dokter, dan per kode penyakit utama. Manajemen dapat langsung mengidentifikasi 10 diagnosis paru/non-paru yang mengalami defisit terbesar sekaligus melacak pemicu biayanya (obat, penunjang, atau kelebihan hari rawat).
4. **Dashboard Mutu & Kepatuhan Klinis**:
   - Mengagregasi capaian **Indikator Nasional Mutu (INM)**, kepatuhan **Clinical Pathway**, tren **Insiden Keselamatan Pasien (IKP)**, angka pending/dispute klaim BPJS, kepatuhan TTE Resume Medis < 48 jam, serta SLA waktu tunggu Antrol Rawat Jalan & IGD.

### 8.2 CRM, Pengaduan Terintegrasi SP4N-LAPOR! & Survei IKM (Permenpan RB 14/2017)

- **Omnichannel Complaint Ticketing & Integrasi SP4N-LAPOR! / Sapawarga**:
  - Setiap aduan pasien/keluarga dari loket Humas/PIPP, kotak saran QR di ruang tunggu, WhatsApp resmi RS, portal web, kanal **Sapawarga Pemprov Jabar**, maupun **SP4N-LAPOR!** masuk ke satu *ticket inbox* terpadu.
  - Sistem mengategorikan aduan (Layanan Medis, Keperawatan, Farmasi/Antrean Obat, Kebersihan/Fasilitas, Kasir/Billing/JKN), menetapkan *PIC* instalasi penanggung jawab, dan memantau SLA penyelesaian (misal respon awal ≤ 1×24 jam dan eskalasi otomatis ke Direktur apabila melewati SLA).
- **Survei Indeks Kepuasan Masyarakat (IKM) Otomatis**:
  - Pasca pasien menyelesaikan kunjungan poli/pulang rawat inap, sistem otomatis mengirimkan tautan kuesioner elektronik (via WhatsApp/QR pada struk kasir atau Portal Pasien) yang disusun sesuai **9 unsur pelayanan Permenpan RB No. 14 Tahun 2017**.
  - Sistem menghitung skor konversi IKM secara otomatis (Mutu Pelayanan `A` Sangat Baik 88,31–100, `B` Baik 76,61–88,30, `C` Kurang Baik 65,00–76,60, `D` Tidak Baik 25,00–64,99) dengan pemecahan skor per unit layanan (Poli, IGD, Farmasi, Kasir, Rawat Inap) siap lapor ke Biro Organisasi Pemprov Jawa Barat.

### 8.3 Portal Dewan Pengawas (Dewas) & Pelaporan Eksekutif Pemprov Jabar / Kemenkes

Sesuai amanat **Permendagri No. 79 Tahun 2018** dan penguatan akuntabilitas pengawasan dalam **Permenkes No. 6 Tahun 2026 Pasal 51–60**:
- **Portal Read-Only Dewan Pengawas BLUD**: Memberikan akses mandiri dan aman kepada Dewan Pengawas (termasuk unsur Dinkes Jabar, BPKAD Jabar, dan tenaga ahli independen) untuk memantau pencapaian RBA, indikator SPM, kinerja keuangan SAP Akrual, status tindak lanjut temuan SPI/Inspektorat/BPK/BPKP, serta daftar risiko strategis rumah sakit.
- **Generator Laporan Wajib Dewan Pengawas**:
  1. **Laporan Pengawasan Semesteran** kepada **Pemilik Rumah Sakit** (Gubernur Jawa Barat c.q. Dinas Kesehatan & BPKAD Pemprov Jabar).
  2. **Laporan Hasil Pengawasan Tahunan** kepada **Kementerian Kesehatan RI** (kewajiban baru sesuai Permenkes 6/2026).
- **Paket Pelaporan Rutin Pemprov Jabar & Kemenkes**: Ekspor terformat untuk **Laporan Keuangan Konsolidasi & BMD ke BPKAD Pemprov Jabar**, **Laporan Kinerja & SPM ke Dinas Kesehatan Provinsi Jawa Barat**, serta data agregat **SIRS v6 RL 1–6** ke Kementerian Kesehatan.

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Agar keseluruhan SIMRS UOBK RSD Sidawangi berjalan sebagai satu organisme digital yang utuh dan bertahan >10 tahun (2026–2036+), modul Back-Office, Keuangan BLUD, Casemix & Hospital ERP menetapkan kontrak integrasi lintas domain berikut kepada lima tim ahli lainnya:

### 1. Ke `clinical-emr-expert` (Modul Klinis & RME)
- **Kontrak Event Auto-Charge Capture**: Seluruh event klinis pembentuk tagihan (konsultasi, tindakan poli/IGD, Laporan Operasi/Anestesi IBS, hasil Lab terverifikasi, bacaan Radiologi terverifikasi, dispensasi & retur obat, BCMA/e-MAR, diet gizi, spirometri, bronkoskopi) wajib memancarkan event bertanda `status = VERIFIED/COMPLETED` beserta `encounter_id`, `service_code`, `executor_staff_id`, dan `timestamp_utc` — order berstatus `DRAFT/ORDERED/CANCELLED` **dilarang** memicu tagihan.
- **Dukungan CDI iDRG & SLA "No RME, No Claim" pada Form RME**: Form **CPPT** dan **Resume Medis Pulang** wajib menyediakan *structured prompt* & komponen eksplisitasi **CC/MCC** (misal derajat gagal napas, sepsis, efusi pleura, malnutrisi, komorbid DM/ginjal) serta memastikan ketepatan pengisian RME sesuai **SE Dirjen Keslan No. RS.01.04/D/8399/2026** (**≤ 1×24 jam RJ/IGD**, **≤ 2×24 jam RI**) dan TTE DPJP sebagai gerbang pengajuan klaim (**SEB 5 Lembaga 30 Juli 2026**) sekaligus input KPI Remunerasi.
- **Sinkronisasi ADT & Bed Management**: Mutasi ruang perawatan harus membawa atribut `billing_class` terpisah dari `clinical_isolation_type` (agar pasien JKN yang diisolasi tekanan negatif karena indikasi TB-MDR tidak otomatis ditagih tarif VIP), serta wajib memeriksa kelengkapan **Consent Selisih Biaya (PMK 3/2023)** dan blokir peserta PBI/Kelas 3 sebelum mengizinkan mutasi naik kelas ke VIP.
- **Interlock Keselamatan Klinis dari HRIS & Aset**: Modul order/tanda tangan RME wajib mengecek token klaim atau endpoint status aktif **SIP & SPK/RKK** dari HRIS sebelum mengizinkan TTE e-Resep/Resume/Laporan Operasi, serta mengecek status **Laik Kalibrasi Alkes** dari CMMS saat menjadwalkan alat penunjang/kamar operasi.
- **Pencatatan Implan Konsinyasi & Gas Medis**: Form Laporan Operasi dan Flowsheet ICU wajib memiliki *barcode scanner input* untuk UDI/Lot implan konsinyasi serta pencatatan jam mulai/selesai penggunaan ventilator/oksigen.

### 2. Ke `interop-hub-expert` (Interoperabilitas & Bridging Ekosistem)
- **Bridging E-Klaim Kemenkes (Dual Engine INA-CBG & iDRG) & Verifikasi Konsistensi SATUSEHAT**: Wajib mendukung antrean asinkron terenkripsi AES-256-CBC/HMAC untuk seluruh siklus JSON API (`new_claim`, `set_claim_data` 16 komponen `tarif_rs` + delimiter `#`, set diagnosis/prosedur iDRG, `grouper` stage 1 & stage 2 top-up, `idrg_grouper_final`, `idrg_to_inacbg`, `claim_final`, `send_claim_online`), dengan toleransi perubahan endpoint pasca-evaluasi KMK 177/2026 serta *pre-send check* kesesuaian **100% E-Klaim <-> RME/SATUSEHAT** (*SEB 5 Lembaga 30 Juli 2026* & *SE Dirjen Keslan RS.01.04/D/8399/2026*).
- **Bridging BPJS Kesehatan (VClaim, Antrol, Aplicares, Frista)**: Sinkronisasi kelas hak peserta & status PBI/Kelas 3 (untuk aturan naik kelas), status SEP, dan ketersediaan tempat tidur KRIS/Isolasi Tekanan Negatif.
- **Bridging Ekosistem Keuangan & Pengadaan Pemerintah**:
  - **Host-to-Host Bank BJB**: Pembangkitan VA, QRIS Dinamis, penerima *webhook callback* real-time terverifikasi signature, penarikan mutasi rekening koran otomatis (MT940/API), dan *batch disbursement* payroll remunerasi/pembayaran vendor.
  - **SIPD-RI Kemendagri**: Sinkronisasi master kode rekening Kepmendagri 900.1.15.5, ekspor RBA/DPA, serta antarmuka pelaporan **SP3B/SP2B** modul e-BLUD.
  - **E-Katalog V6 (INAPROC LKPP)** & **SIAP Jabar/SiJITU**: Penarikan referensi paket pengadaan/produk e-katalog serta ekspor presensi/kinerja ASN Pemprov Jabar.
  - **SATUSEHAT SDMK, ASPAK, BSrE BSSN, CoreTax DJP, Festronik/SIRAJA KLHK, SIKELIM & SP4N-LAPOR!**: Jalur sinkronisasi terstandar untuk validasi STR/SIP, pelaporan aset sarpras, TTE dokumen finansial/klaim/SPK, ekspor XML e-Bupot/e-Faktur, pelaporan manifes limbah B3, dan penarikan tiket aduan publik.
- **Bridging Obat Program TB-MDR (SITB <-> Farmasi)**: Ketika obat OAT program dropping didispensing ke pasien Klinik Pagoda di modul farmasi, event pemakaian obat harus sinkron ke pelaporan **SITB Kemenkes** tanpa mengurangi klaim JKN secara ilegal.

### 3. Ke `tech-architect-expert` (Arsitektur Teknis & Rekayasa Data)
- **Strict Concurrency & Locking Controls**:
  - Wajib menerapkan **Pessimistic / Advisory Lock** (atau `SELECT ... FOR UPDATE` / distributed lock terisolasi) pada transaksi: (1) Pemotongan stok **FEFO per batch/lot** di gudang/depo farmasi agar stok tidak pernah menjadi minus akibat dispensasi paralel; (2) Konsumsi stok konsinyasi implan; (3) Penguncian **Pagu Anggaran RBA & Ambang Batas Belanja** (*budget encumbrance*); dan (4) Generator nomor urut dokumen berketentuan audit hukum (Nomor Kwitansi/Faktur, Nomor SPP, SPM, SP3B, Nomor BAST).
- **Immutable Financial Ledger (Append-Only Double-Entry)**:
  - Tabel jurnal akuntansi (`journal_entries`, `journal_lines`) dan tabel tagihan ter-post (`billing_ledger_entries`) wajib **append-only**. Dilarang keras mengeksekusi `UPDATE` nominal atau `DELETE` fisik pada baris yang sudah ter-post/terjurnal; setiap pembatalan wajib menciptakan baris pembalik (*reversal / credit note*) yang tertaut ke ID transaksi asli.
- **Pemisahan Beban OLTP vs OLAP (ClickHouse / DuckDB / Read Replica)**:
  - Proses berat seperti kalkulasi **ABC Unit Cost**, pemindaian **EWS Billing massal rawat inap**, perhitungan **Aging Piutang**, kompilasi **7 Laporan Keuangan PSAP 13**, agregasi **Remunerasi bulanan**, dan **Dashboard BOR/ALOS/IKM/Dewas** wajib diarahkan ke *Data Warehouse / OLAP* terpisah agar tidak memicu *lock contention* ataupun memperlambat transaksi OLTP klinis RME di IGD/ICU.
- **Standar Waktu & Identitas**: Timestamp keuangan, kasir, payroll, dan logistik wajib sinkron via **NTP** dengan presisi zona waktu server UTC + tampilan `Asia/Jakarta` (WIB) untuk akurasi batas hari rawat (*cutoff* tengah malam) dan jatuh tempo kontrak/pajak.
- **Periferal & Generator PDF/A-3**: Mendukung cetak cepat kasir (ESC/POS), label barcode/QR stok gudang & stiker aset BMD (ZPL/TSPL), serta generator **PDF/A-3** (*Typst / Gotenberg*) untuk bundel berkas klaim E-Klaim, SP3B, dan Kwitansi ber-e-Meterai/TTE BSrE.

### 4. Ke `sec-infra-future-expert` (Keamanan Siber, UU PDP & Infrastruktur)
- **Segregation of Duties (SoD) & Maker-Checker-Approver pada IAM/RBAC**:
  - Kebijakan akses wajib memisahkan peran secara mutlak di level aplikasi & database: Kasir dilarang memiliki hak `void/refund` mandiri; Staf Pengadaan/PPK dilarang merangkap fungsi Pemeriksa Barang (PPHP) atau Bendahara Pengeluaran; Koder Casemix dilarang mengubah teks asli catatan medis DPJP; Admin IT dilarang memodifikasi data jurnal keuangan di luar aplikasi.
- **WORM / Tamper-Evident Financial Audit Trail**:
  - Seluruh peristiwa finansial sensitif (perubahan Master Tarif, persetujuan Diskon/Keringanan Direktur, Void/Reversal Kasir, Override Fraud Alert, pencairan Payroll Remunerasi, dan Penghapusan/Mutasi BMD) wajib dicatat ke log audit *immutable* (Object Lock/WORM) dengan penyimpanan *hash-chained* untuk keabsahan bukti audit BPK RI, Inspektorat Pemprov Jabar, dan BPKP.
- **Privasi Data Keuangan & Diagnosis Sensitif (Kepatuhan UU PDP 27/2022 & PP 33/2026 efektif 16 Januari 2027)**:
  - Enkripsi *field-level* + *blind indexing* untuk **NIK/NPWP, Nomor Rekening Bank Pegawai/Vendor, dan Nominal Gaji/Remunerasi**.
  - Pada invoice pasien umum, lampiran penagihan asuransi swasta/perusahaan pihak ketiga, atau slip pembayaran kasir, nama diagnosis atau rincian pemeriksaan sensitif (seperti status HIV atau TB-MDR) wajib menerapkan mekanisme **masking/agregasi deskripsi layanan** apabila pihak pembayar non-klinis tidak berhak melihat detail diagnosis medis pasien sesuai ketentuan UU PDP, PP 33/2026, & rahasia kedokteran, disertai pelaksanaan **DPIA** atas fitur *AI Demand Forecasting* dan *AI Casemix*.
- **Retensi Arsip Keuangan, Pajak & Klaim**:
  - Mendukung penyimpanan arsip transaksi pembukuan akuntansi, bukti potong pajak CoreTax, SP3B/SP2B, dan berkas BAST pengadaan minimal **10 tahun** (sesuai ketentuan perpajakan & keuangan negara) dan arsip berkas klaim/resume medis terkait minimal **25 tahun** di penyimpanan **Ceph RGW / SeaweedFS S3 *Object Lock* (COMPLIANCE mode)** lokal + replika DR Sovereign Cloud.

### 5. Ke `reg-compliance-expert` (Regulasi, Hukum & Akreditasi)
- **Pemantauan Transisi Regulasi 2026–2028**:
  - Menjadwalkan peninjauan kepatuhan rutin atas produk hukum turunan pasca-evaluasi uji coba iDRG & KRIS (**KMK No. HK.01.07/MENKES/177/2026** akhir 2026), kepatuhan penuh **"No RME, No Claim"** (**SEB 5 Lembaga 30 Juli 2026** & **SE Dirjen Keslan RS.01.04/D/8399/2026** efektif 1 Jan 2027 menuju Juni/Juli 2027), aturan turunan tata kelola & komite rumah sakit pengganti PMK 755/2011 dan PMK 49/2013 di bawah **Permenkes No. 6 Tahun 2026** sebelum tenggat **12 Juni 2028**, kepatuhan penuh **PP No. 33 Tahun 2026** per **16 Januari 2027**, pembaruan tahunan **Kepmendagri seri 900.1.15.5** untuk kode rekening SIPD-RI, serta finalisasi Kepgub/Juklak/Juknis **layanan kesehatan gratis non-BPJS Pemprov Jabar – Pemkab Cirebon**.
- **Harmonisasi Produk Hukum Internal & Pemprov Jabar**:
  - Memastikan SK Direktur tentang Tarif Layanan BLUD (turunan Perda Jabar 9/2023), SK Direktur Pedoman Teknis Remunerasi (turunan Pergub Jabar 33/2023), Kebijakan Akuntansi Penyisihan Piutang & Penyusutan BMD Pemprov Jabar, serta SOP Tim Pencegahan Fraud JKN (Permenkes 16/2019) terverifikasi secara berkala oleh bagian Hukum dan SPI sebelum parameter aturan baru dimasukkan ke *Rule Engine* SIMRS.

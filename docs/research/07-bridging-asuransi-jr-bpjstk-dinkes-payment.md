# Riset Mendalam Gelombang 2: Bridging Ekosistem Dinkes Daerah, Jasa Raharja, BPJS Ketenagakerjaan, Asuransi/TPA, dan Payment Gateway Multi-Kanal (SNAP BI & ECR-EDC)

**Institusi Target:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (Kab. Cirebon)  
**Domain:** Interoperabilitas Lanjutan — Penjaminan Multi-Payer, Pelaporan Daerah & Payment Orchestration  
**Dokumen Terkait:** Melengkapi [04-interoperabilitas-bridging-satusehat-bpjs-iomt.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md)  
**Horizon Desain:** >10 Tahun (2026–2036+) | **Tanggal Penyusunan:** Desember 2026  
**Landasan Hukum Utama:** Permendagri No. 79/2018 (BLUD), UU No. 33 & 34/1964 jo. PMK No. 16/PMK.010/2017 (Jasa Raharja), PP No. 44/2015 jo. PP No. 82/2019 jo. PP No. 49/2023 & Perpres No. 7/2019 (JKK & PAK BPJSTK), PP No. 70/2015 jo. PP No. 66/2017 (Taspen), PP No. 102/2015 jo. PP No. 54/2020 (Asabri), UU PDP No. 27/2022 & PP No. 33/2026, Regulasi SNAP BI / ASPI, serta PCI-DSS v4.0.1.

---

## Ringkasan Eksekutif & Cakupan Gelombang 2

Dokumen `04` memetakan tulang punggung Integration Hub (*Enterprise Healthcare Service Bus*) untuk SATUSEHAT, BPJS Kesehatan/iDRG, Kemenkes (SITB/SIRS/SISRUTE), BSrE BSSN, serta perangkat medis (IoMT/LIS/RIS-PACS). Namun sebagai rumah sakit rujukan paru kelas B milik Pemprov Jawa Barat yang melayani kasus trauma gawat darurat IGD 24 jam, berada di koridor industri **Metropolitan Rebana (Cirebon–Patimban–Kertajati)**, serta berstatus BLUD dengan pasien majemuk, RSD Sidawangi membutuhkan lapisan konektivitas tambahan pada empat klaster vital:
1. **Ekosistem Pemerintah & Dinkes Daerah (Pemprov Jabar & Kab. Cirebon):** Pelaporan Standar Pelayanan Minimal (SPM) RS, e-Monev, P2P daerah, serta alur digital **Skema Layanan Gratis Non-BPJS Pemprov Jabar – Pemkab Cirebon (Kebijakan Oktober 2026)** tanpa tumpang tindih dengan pelaporan Kemenkes.
2. **Penjaminan Kecelakaan & Penyakit Akibat Kerja:** Integrasi terpadu **Jasa Raharja (`JR-Care` & `IRSMS Korlantas Polri`)**, **BPJS Ketenagakerjaan (`e-PLKK 2.0` — JKK & PAK Paru Industri seperti Silikosis/Asbestosis)**, serta **Aplikasi Penjaminan Kecelakaan Kerja & Lalu Lintas Terpadu** untuk *auto-spillover* ke BPJS Kesehatan.
3. **Asuransi Swasta, TPA (*Third Party Administrator*), Korporasi & Penjamin Khusus ASN/TNI-Polri:** Adapter kanonik untuk **AdMedika** *(eks-Telkom Group, resmi diakuisisi **Fullerton Health Group** pada Juni 2026)*, **Mandiri Inhealth**, **Owlexa Healthcare**, **Medika Plaza**, **Meditap**, **Good Doctor**, **PT Taspen**, **PT Asabri**, serta portal **MCU Korporasi** kawasan industri Rebana.
4. **Payment Gateway Multi-Kanal Berbasis `SNAP BI` & `ECR-to-EDC`:** Topologi **Bank BJB sebagai Bank RKUD/BLUD Primer** yang dipadukan dengan aggregator multi-bank/e-wallet/QRIS Tap NFC berstandar **SNAP BI (`SHA256withRSA` + `HMAC-SHA512`)** dan *hardware bridge* **ECR-to-EDC** di meja kasir/APM dengan kepatuhan mutlak **auto-settlement BLUD (Permendagri 79/2018)** dan reduksi lingkup **PCI-DSS v4.0.1**.

```text
+---------------------------------------------------------------------------------------------------+
|                             UOBK RSD SIDAWANGI CORE SIMRS & INTEGRATION HUB                       |
|  [Admisi/EMPI]  [RME/Okupasi/IGD]  [Smart e-Claim/Casemix]  [Kasir/Billing BLUD]                  |
|                                               |                                                   |
|     +-----------------------------------------+-----------------------------------------+         |
|     |                          CANONICAL MULTI-PAYER & PAYMENT ADAPTER                  |         |
|     |   [Regional Health Bridge]   [Accident/PAK Orchestrator]   [TPA COB Engine]       |         |
|     |   [SNAP BI Payment Intent Orchestrator + Idempotency]      [ECR Device Bridge]    |         |
+-----+--------------------+-----------------------+------------------------+-------------+---------+
      |                    |                       |                        |             |
      v                    v                       v                        v             v
+---------------+  +---------------+  +-----------------------+  +----------------+  +--------------+
| DINKES & JDS  |  | JR & BPJSTK   |  | TPA / SWASTA / KORPORAT| | BANK BJB RKUD  |  | SNAP BI &    |
| - Dinkes Jabar|  | - JR-Care API |  | - AdMedika H2H/ISO8583|  | - H2H VA/QRIS  |  | HARDWARE EDC |
| - Dinkes Crb  |  | - IRSMS Polri |  | - Mandiri Inhealth SJP|  | - Auto-Settle  |  | - Himbara VA |
| - Skema Gratis|  | - e-PLKK 2.0  |  | - Owlexa / Meditap    |  |   Rek. Kas BLUD|  | - QRIS Tap   |
|   Non-BPJS    |  |   KK1/KK2/KK3 |  | - Fullerton/MedikaPlz |  | - ISO 20022 /  |  | - BI-FAST /  |
| - e-Monev/SPM |  | - PAK Rebana  |  | - Good Doctor/MCU HRD |  |   MT940 Mutasi |  |   e-Wallet   |
| - Open Data   |  | - Auto-Spill  |  | - Taspen & Asabri     |  |                |  | - ECR-to-EDC |
+---------------+  +---------------+  +-----------------------+  +----------------+  +--------------+
```

---

## 1. Ekosistem Dinas Kesehatan (Dinkes Provinsi Jawa Barat & Dinkes Kab. Cirebon)

Sebagai Unit Organisasi Bersifat Khusus (UOBK) milik Pemerintah Provinsi Jawa Barat yang berlokasi di Kabupaten Cirebon, RSD Sidawangi melayani pasien lintas wilayah administratif (Cirebon, Indramayu, Majalengka, Kuningan / Ciayumajakuning, hingga luar wilayah Jabar).

### 1.1 Matriks Pelaporan & Pembagian Kewenangan: Kemenkes vs Dinkes Provinsi vs Dinkes Kabupaten

Untuk mencegah duplikasi pekerjaan staf rekam medis/surveilans, Integration Hub menerapkan prinsip **Single Capture, Multi-Destination Fan-Out** dari *OLAP / Canonical Repository*:

| Klaster Data | Kewajiban Pusat (Kemenkes RI) | Kewajiban Provinsi (Dinkes Jabar / JDS) | Kewajiban Kab./Kota (Dinkes Kab. Cirebon) | Mekanisme Otomasi Hub |
| :--- | :--- | :--- | :--- | :--- |
| **SPM RS & Indikator Mutu** | SIRS v6 (RL 1–6), INM (13 Indikator), IKP (KNKP). | **e-Monev SPM RS Pemprov Jabar**, Laporan Kinerja BLUD & Dewas semesteran. | Koordinasi pencapaian SPM layanan rujukan dasar di wilayah Kab. Cirebon. | Query malam dari **ClickHouse/DuckDB OLAP** -> generator JSON/API/Excel tervalidasi tanpa menyentuh DB OLTP RME. |
| **Surveilans P2P & Wabah (TB, DBD, KLB)** | **SITB** (`tb_terduga`, TCM, TB-RO), **SKDR** mingguan, **SIHA 2.1**, **MPDN**. | Agregasi pemantauan TB-RO tingkat provinsi, **Open Data Jabar** (dataset statistik teranonimisasi), & sinyal KLB lintas kabupaten. | **Notifikasi Kasus Cepat P2P** (<24 jam untuk DBD/Difteri/Suspek Campak/KLB + *Contact Tracing* pasien TB-RO berdomisili Kab. Cirebon). | Event dari SITB/SKDR/MPDN di-mirror otomatis ke *District Surveillance Feed* dengan *geocoding* wilayah (Kode Kemendagri Kec/Kel) untuk investigasi kontak Puskesmas setempat. |
| **Rujukan & Layanan Non-JKN Daerah** | **SISRUTE**, **SPGDT / PSC 119** Nasional. | **Skema Layanan Gratis Non-BPJS Pemprov Jabar**, koordinasi rujukan RSUD milik Pemprov Jabar (Regional HIE). | **Jamkesda / SKTM / Skema Sharing Pemkab Cirebon**, serta dispatch **PSC 119 Kab. Cirebon**. | Router verifikasi domisili KTP-el & kepesertaan JKN saat admisi -> pengelompokan klaim daerah otomatis. |
| **Layanan Publik & Pengaduan** | - | **Sapawarga Super App** (pendaftaran antrean, bed availability, **SP4N-LAPOR!** Pemprov). | Integrasi kanal informasi ketersediaan ruang isolasi/IGD lokal Cirebon. | API Gateway mTLS/OAuth2 ke Jabar Digital Service (JDS) + sinkronisasi tiket CRM pengaduan. |

### 1.2 Arsitektur Bridging "Skema Layanan Gratis Non-BPJS Pemprov Jabar – Pemkab Cirebon" (Kebijakan Oktober 2026)

Menindaklanjuti kebijakan Pemprov Jawa Barat per **Oktober 2026** (yang melibatkan RSD Sidawangi bersama RSUD Waled dan RSUD Arjawinangun untuk menanggung layanan kesehatan kelas III/KRIS bagi warga ber-KTP Jawa Barat yang tidak memiliki JKN atau kepesertaannya nonaktif/menunggak, dengan koordinasi *cost-sharing* bersama Jamkesda Kab. Cirebon sesuai Kepgub dan Juklak/Juknis daerah), Integration Hub menyediakan modul **Regional Indigent & Uninsured Coverage Bridge**:
1. **Eligibility & Anti-Double-Funding Check saat Admisi:**
   - Saat pasien datang tanpa BPJS aktif, loket/APM memicu pengecekan berjenjang: (a) **Dukcapil NIK** (memastikan kode provinsi KTP = `32` Jawa Barat dan kode kabupaten/kota asal), (b) **BPJS VClaim** (memastikan status peserta benar-benar tidak aktif/belum terdaftar, bukan peserta aktif yang lupa kartu), dan (c) **Daftar Kuota / Eligibilitas Jamkesda Kab. Cirebon** (jika berdomisili Kab. Cirebon `3209`).
   - Jika pasien masuk kriteria skema gratis daerah, sistem menetapkan tipe penjamin **`PROGRAM_GRATIS_NON_BPJS_JABAR`** (atau *split/routing* `JAMKESDA_KAB_CIREBON` sesuai Juknis pembagian kewenangan Pemprov–Pemkab) dan mengunci kelas perawatan pada **Kelas III / Standar KRIS**.
2. **Validasi Berkas & e-Claim Daerah:**
   - Menghasilkan bundel tagihan PDF/A-3 ber-TTE BSrE (KTP-el hasil verifikasi Dukcapil, Resume Medis, Surat Pernyataan/SKTM digital atau berita acara darurat IGD, rincian billing tarif Perda/Pergub Jabar) dan mengekspor rekapitulasi klaim terstruktur siap unggah/API ke portal Dinkes Provinsi Jabar & Dinkes/BKAD Kab. Cirebon.

---

## 2. Jasa Raharja (`JR-Care` & `IRSMS Korlantas Polri`)

Pada kasus kecelakaan lalu lintas yang masuk ke IGD 24 jam RSD Sidawangi, keterlambatan verifikasi Laporan Polisi (LP) sering menjadi hambatan penagihan klaim atau menyebabkan pasien terlanjur ditagih sebagai pasien umum.

### 2.1 Alur Integrasi Teknis `IRSMS Korlantas Polri` <-> `JR-Care` (`jrcare.id`)

1. **Pemicu Kasus Laka Lantas di Triase IGD:** Perawat/dokter IGD menandai kunjungan sebagai kasus *Kecelakaan Lalu Lintas* (jenis: tabrakan ganda/angkutan umum vs kecelakaan tunggal) dan mencatat tanggal, waktu, serta lokasi kejadian (TKP).
2. **Validasi Laporan Polisi (`IRSMS`) & Penerbitan e-GL Jasa Raharja:**
   - Petugas admisi IGD/Jaminan memasukkan Nomor Laporan Polisi (LP) atau NIK korban ke Adapter **JR-Care (`jrcare.id`)** yang telah terhubung ke **IRSMS (*Integrated Road Safety Management System*) Korlantas Polri**.
   - Jika LP telah terverifikasi di IRSMS dan masuk ruang lingkup **UU No. 33 & 34 Tahun 1964**, Jasa Raharja menerbitkan **Guarantee Letter (e-GL / Surat Jaminan)** secara elektronik kembali ke SIMRS dalam hitungan menit. *(Bila korban masuk IGD dini hari sebelum LP terbit, SIMRS menandai status `PENDING_LP_IRSMS` selama maks. 3x24 jam dengan pemantauan oleh Casemix).*
3. **Sinkronisasi Master Tarif & Formularium `DC-FKMN-JR`:**
   - Platform **JR-Care** menetapkan standar tarif tindakan, obat, dan alkes berbasis **Diagnosa Cedera, Formularium, dan Kompendium Medis Nasional Jasa Raharja (`DC-FKMN-JR`)**.
   - Adapter JR-Care menyinkronkan katalog master obat/alkes `DC-FKMN-JR` ke SIMRS sehingga saat dokter meresepkan obat atau menagih tindakan di IGD/OK/Orthopedi, sistem langsung memetakan item tersebut ke kode JR-Care dan mengevaluasi kepatuhan plafon secara real-time.

### 2.2 Pengelolaan Plafon PMK 16/2017 & *Auto-Spillover* 3-Lembaga (Jasa Raharja <-> BPJSTK <-> BPJS Kesehatan)

Berdasarkan **PMK No. 16/PMK.010/2017**, Jasa Raharja bertindak sebagai **First Payer** (penjamin pertama) dengan batas plafon ketat:
- Biaya Perawatan & Pengobatan: **Maksimal Rp20.000.000**
- Biaya P3K: **Maksimal Rp1.000.000**
- Biaya Ambulans / Pengangkut Korban: **Maksimal Rp500.000**
- Santunan Meninggal Dunia / Cacat Tetap: **Maksimal Rp50.000.000** (dibayarkan langsung ke ahli waris/korban, bukan tagihan RS; Biaya Penguburan tanpa ahli waris Rp4.000.000).

**Mekanisme *Auto-Spillover* via Aplikasi Penjaminan Kecelakaan Kerja & Lalu Lintas Terpadu:**
```text
[Korban Laka Lantas Masuk IGD]
         |
         v
[1. Cek Status Kecelakaan Kerja?]
   |-- YA (Laka perjalanan pergi/pulang kerja atau saat dinas) ---> Routing ke BPJS KETENAGAKERJAAN (e-PLKK) / TASPEN / ASABRI
   |       (Jasa Raharja s.d. Rp20 Juta -> Kelebihan biaya otomatis dijamin Unlimited/At-Cost oleh BPJSTK/Taspen/Asabri!)
   |
   '-- BUKAN Kecelakaan Kerja (Laka Lantas Umum Terjamin JR):
           |
           v
   [2. JR-Care Live Plafon Meter di Billing SIMRS]
       - Monitor akumulasi billing terhadap plafon Rp20 Juta + P3K Rp1 Juta + Ambulans Rp500rb.
       - Saat estimasi/realisasi billing menyentuh ambang 80% (Rp16 Juta) atau melampaui Rp20 Juta:
           --> Trigger Integrasi Aplikasi Penjaminan Kecelakaan Lalu Lintas (JR <-> BPJS VClaim)
           --> Generate SEP BPJS Kesehatan (Status: Suplesi Jasa Raharja!) secara otomatis tanpa pasien mengulang antrean!
           --> Billing Engine melakukan Split Ledger: Porsi 1 (Rp0 s.d. Rp20 Jt) -> Piutang JR-Care; Porsi 2 (Selisih > Rp20 Jt) -> Klaim INA-CBG/iDRG BPJS Kesehatan.
```
*Catatan Kritis Kasus Laka Tunggal:* Jika hasil verifikasi IRSMS menyatakan kecelakaan lalu lintas tunggal (*single vehicle accident* tanpa keterlibatan kendaraan lain dan bukan angkutan umum) yang dikecualikan dari jaminan Jasa Raharja, **Surat Keterangan Penolakan/Tidak Dijamin Jasa Raharja** diterbitkan secara digital agar langsung memicu penerbitan **SEP BPJS Kesehatan** (selama bukan akibat mabuk/balap liar/kesengajaan sesuai regulasi JKN) atau jaminan BPJSTK jika terjadi saat bekerja.

---

## 3. BPJS Ketenagakerjaan (`e-PLKK 2.0` — JKK & Penyakit Akibat Kerja Paru)

Lokasi UOBK RSD Sidawangi di Kabupaten Cirebon berbatasan langsung dengan sentra industri padat karya, pertambangan batu/galian C, keramik, semen, konstruksi, dan pelabuhan di koridor **Metropolitan Rebana Jawa Barat**. Hal ini menjadikan RSD Sidawangi sebagai rumah sakit rujukan strategis bagi **Kecelakaan Kerja (JKK)** maupun **Penyakit Akibat Kerja (PAK) Respirasi**.

### 3.1 Bridging `e-PLKK` & Alur Digital Formulir KK1 / KK2 / KK3

1. **Validasi Kepesertaan Aktif JKK:** Saat admisi IGD/Poli Okupasi, Integration Hub memanggil layanan **e-PLKK BPJS Ketenagakerjaan** menggunakan **NIK** atau **Nomor KPJ** pekerja untuk memastikan status kepesertaan JKK aktif dan perusahaan pemberi kerja tidak dalam status blokir/menunggak berat.
2. **Otomasi Siklus Pelaporan JKK (KK1 -> KK3 -> KK2):**
   - **Formulir 3 (KK1 — Laporan Tahap I):** Wajib dikirim oleh perusahaan/HRD bersama RS dalam waktu maksimal **2 x 24 jam** sejak kejadian kecelakaan atau sejak diagnosis PAK ditegakkan. SIMRS secara otomatis mengirimkan notifikasi data kunjungan IGD/Poli, kronologi awal, dan kode faskes PLKK ke e-PLKK serta menyediakan tautan/konfirmasi digital bagi PIC HRD perusahaan untuk melengkapi surat tugas/kronologi perusahaan.
   - **Formulir 3b (KK3 — Surat Keterangan Dokter):** Dihasilkan langsung dari modul RME DPJP (kode diagnosis ICD-10, riwayat tindakan/operasi, status kesembuhan/kecacatan anatomis/fungsional, dan estimasi lama istirahat kerja/STMB), ditandatangani secara sah dengan **TTE BSrE BSSN**, dan dikirimkan terstruktur ke e-PLKK.
   - **Formulir 3a (KK2 — Laporan Tahap II & e-Claim):** Dihasilkan otomatis saat pasien selesai perawatan (sembuh, cacat, atau meninggal), menggabungkan seluruh rincian biaya layanan medis (Kelas I RS Pemerintah sesuai hak peserta JKK — *at cost* tanpa plafon selama sesuai indikasi medis), biaya ambulans/pengangkutan, dan laporan KK3 untuk pencairan klaim e-PLKK.

### 3.2 Alur Khusus Bridging Penyakit Akibat Kerja (PAK) Paru di Koridor Rebana

Berdasarkan **Perpres No. 7 Tahun 2019 tentang Penyakit Akibat Kerja**, penyakit respirasi kronis akibat pajanan lingkungan kerja dijamin penuh oleh program JKK BPJS Ketenagakerjaan. Untuk memenuhi pembuktian kausalitas medis, RME Okupasi/Paru dan Integration Hub membundel paket data khusus **Formulir PAK**:
- **Target Penyakit Prioritas di RSD Sidawangi:**
  1. **Silikosis** (`J62.8` — pekerja tambang batu alam Cirebon, keramik, pengecoran logam, konstruksi).
  2. **Asbestosis** (`J61`) & **Pneumokoniosis Lainnya** (`J63`/`J64`).
  3. **Asma Akibat Kerja** (`J45` + faktor pajanan okupasi) & **Bisinosis** (industri tekstil).
  4. **Tuberkulosis (TB / TB-RO) Akibat Kerja pada Tenaga Kesehatan** (perawat, dokter, analis lab yang tertular saat bertugas di ruang isolasi/poli paru!).
- **Paket Bukti Interoperabilitas ke e-PLKK:** Integration Hub merangkai **7 Langkah Penegakan Diagnosis PAK** menjadi satu *Structured Digital Claim Bundle*: (1) Riwayat Pajanan Okupasi Terstruktur, (2) Hasil **Spirometri** (DICOM Encapsulated PDF / nilai `FEV1`/`FVC`), (3) Citra & Ekspertise **X-Ray Thorax (klasifikasi ILO Pneumoconiosis) / CT-Scan Thorax** via DICOMweb, (4) Hasil **TCM GeneXpert / Kultur** (khusus TB akibat kerja nakes), serta (5) Penilaian dokter spesialis paru/okupasi (Form PAK / KK3 ber-TTE BSrE).

---

## 4. Asuransi Swasta, TPA (*Third Party Administrator*), Korporasi, PT Taspen & PT Asabri

Untuk melayani pasien Paviliun/VIP, eksekutif industri Rebana, peserta COB BPJS Kesehatan, ASN Pemprov Jabar, maupun anggota TNI/Polri, Integration Hub membangun **Canonical TPA & Commercial Payer Adapter** yang menstandarkan alur transaksi meski protokol setiap mitra berbeda.

### 4.1 Peta Mitra, Protokol Teknis & Mekanisme Integrasi

| Penjamin / TPA | Segmen Peserta di RSD Sidawangi | Protokol & Kanal Teknis | Spesifikasi Fitur & Mekanisme Operasional |
| :--- | :--- | :--- | :--- |
| **AdMedika** *(eks-Telkom Group; diakuisisi Fullerton Health Group Juni 2026)* | Ratusan perusahaan asuransi komersial & BUMN. | **Host-to-Host REST API AdMedika** *(eks-infrastruktur Telkom Group, JSON/TLS)* + opsi legacy **ISO 8583** / EDC Terminal & Web Portal Provider. | Mendukung baca kartu magnetik/QR/e-Card, cek eligibilitas *real-time*, pencetakan **e-GL (*Electronic Guarantee Letter*)**, pemantauan *excess* benefit, upload dokumen medis pulang, hingga e-Claim. |
| **Mandiri Inhealth** | Pegawai BUMN, korporasi besar, & peserta **COB** dengan BPJS Kesehatan. | **REST/SOAP API Bridging Mandiri Inhealth** (`CekEligibilitas`, `SimpanSJP`, `SimpanTindakan`, `SimpanObat`, `COB` Sync). | Penerbitan **SJP (*Surat Jaminan Pelayanan*)** real-time, validasi formularium khusus Obat Inhealth (FOI), serta koordinasi otomatis dengan VClaim untuk skema **COB** (naik kelas / top-up manfaat). |
| **Owlexa Healthcare** | Karyawan swasta & asuransi komersial mitra Owlexa. | **Owlexa Host-to-Host Provider API** & Provider Portal. | Verifikasi kartu/NIK, penerbitan GL rawat jalan/inap, *benefit & sub-limit inquiry*, serta pengajuan klaim elektronik. |
| **Fullerton Health, Medika Plaza, Meditap, Good Doctor** | Korporasi multinasional, manufaktur Rebana, & pasien telemedisin/rujukan digital. | **REST API / Webhook** (Meditap/Good Doctor) & **Structured H2H / Portal Bridge** (Fullerton/Medika Plaza). | Integrasi rujukan digital *telemedicine-to-hospital* (Good Doctor), *cashless e-Card* (Meditap), dan paket penjaminan korporat/MCU. |
| **Korporasi MCU & PKS Pabrik Kawasan Rebana** | Pemeriksaan berkala (*Annual MCU*), Pra-Kerja (*Pre-Employment*), & Skrining TB/Spirometri pabrik. | **Enterprise B2B Corporate Portal API** (OAuth2 + mTLS) & Batch CSV/Excel Importer untuk registrasi massal ratusan karyawan. | **Kepatuhan Ketat UU PDP:** Portal HRD perusahaan **dilarang keras** mengakses detail diagnosis klinis atau status HIV/TB individu; sistem hanya mengekspor status agregat/kelaikan kerja (*Fit / Fit with Note / Unfit*) kecuali ada *Explicit Written Consent* karyawan. |
| **PT Taspen (Persero)** | **ASN (PNS & PPPK) Pemprov Jabar** & Pemda Cirebon (khususnya **JKK & JKM** per **PP 70/2015 jo. PP 66/2017**). | **Bridging Portal Mitra / API Terstruktur Taspen** + integrasi modul HRIS kepegawaian. | Penjaminan biaya perawatan JKK ASN akibat kecelakaan tugas/perjalanan dinas **tanpa batas plafon hingga sembuh total**; wajib pelaporan awal **Form TASPEN-1 maks. 3x24 jam** beserta surat tugas & LP (bila laka lantas). |
| **PT Asabri (Persero)** | Prajurit TNI, Anggota Polri, & ASN Kemhan/Polri (**PP 102/2015 jo. PP 54/2020**). | **Portal Mitra / Bridging Terstruktur Asabri** + koordinasi rujukan RS TNI/Polri & Jasa Raharja. | Penjaminan JKK intensif, operasi, rehabilitasi medik, hingga implan/alkes akibat tugas operasi/latihan/dinas; menerapkan koordinasi *spillover* bila melewati plafon Rp20 juta Jasa Raharja. |

### 4.2 Siklus Kanonik Multi-Payer (`Pre-Auth -> Benefit Check -> COB Split -> Final GL -> e-Claim`)

Seluruh adapter asuransi/TPA di atas mengimplementasikan 6 fase transaksi kanonik yang seragam:
1. **Real-Time Eligibility:** Validasi nomor kartu/polis/NIK, status aktif polis, masa tunggu, dan pengecekan *pre-existing condition* atau pengecualian polis (misal: pengecualian penyakit kronis tertentu atau ketentuan kelas kamar).
2. **Pre-Authorization & e-GL / SJP:** Mengirim diagnosis awal (`ICD-10`), indikasi medis rawat inap/tindakan (misal rencana Bronkoskopi/CT-Scan/ICU), dan estimasi biaya awal -> menerima nomor **e-GL / SJP**.
3. **Benefit, Sub-Limit & Formularium Checking:** Mengambil batasan per item (batas tarif kamar per hari, plafon obat, plafon penunjang, atau daftar obat non-formularium) untuk memberi peringatan *real-time* kepada perawat ruangan & dokter bila pasien mendekati batas manfaat polis.
4. **COB (*Coordination of Benefits*) Split Calculator:** Bila pasien memiliki BPJS Kesehatan + Asuransi Komersial (misal Mandiri Inhealth/AdMedika COB):
   - Engine Billing menghitung secara deterministik porsi klaim primer (BPJS Kesehatan sesuai INA-CBG/iDRG atau hak kelas) dan selisih biaya/naik kelas VIP yang ditagihkan ke penjamin sekunder (Asuransi Tambahan) sesuai aturan COB yang berlaku, serta sisa **Excess Billing** (jika masih ada batas maksimal polis) yang langsung diterbitkan ke invoice kasir pasien.
5. **Discharge Approval (Final GL):** Saat pasien pulang, SIMRS mengirimkan Resume Medis ringkas, rincian billing final, dan bukti penunjang -> menerima **Final Approval Letter / Final GL** + penetapan angka **Guaranteed Amount vs Patient Excess** sebelum pasien menuju kasir.
6. **Structured e-Claim & Privasi UU PDP:** Mengirimkan bundel klaim digital terenkripsi (Invoice + Resume Medis TTE BSrE + Hasil Lab/Radiologi) ke TPA. **Guardrail UU PDP & PMK 24/2022:** Sebelum Resume Medis dikirim ke pihak ketiga/TPA, sistem memverifikasi adanya *Electronic Consent* pelepasan informasi medis yang ditandatangani pasien saat admisi (*General/Insurance Consent*) dan menerapkan *data minimization* (tidak mengirim catatan konseling jiwa/HIV yang tidak relevan dengan klaim perawatan tersebut).

---

## 5. Payment Gateway Modern Multi-Kanal & Standar Nasional (`SNAP BI` + `ECR-to-EDC`)

### 5.1 Spesifikasi Teknis `SNAP BI` (*Standar Nasional Open API Pembayaran*)

Untuk menjamin interoperabilitas jangka panjang lintas bank dan penyedia jasa pembayaran (PJP) di Indonesia, seluruh adapter pembayaran di Integration Hub wajib mematuhi standar **SNAP BI** dari Bank Indonesia & **ASPI**:

#### A. Alur Autentikasi OAuth 2.0 (`B2B` vs `B2B2C`)
1. **`POST /snap/oauth/v1.0/access-token/b2b` (System-to-System):** Digunakan Integration Hub untuk membuat Virtual Account, QRIS Dinamis, transfer BI-FAST, dan query mutasi/status transaksi.
   - Menggunakan **Asymmetric Signature (`SHA256withRSA`)** atas string:
     $$\text{stringToSign} = \text{ClientID} + \text{"|"} + \text{X-TIMESTAMP}$$
     yang ditandatangani menggunakan *Private Key RSA-2048* RSD Sidawangi yang tersimpan aman di **OpenBao KMS**.
2. **`POST /snap/oauth/v1.0/access-token/b2b2c` (User Consent / Account Binding):** Digunakan jika Portal Pasien/Mobile App mendukung *Account Binding* atau *Direct Debit* e-Wallet/rekening bank pasien atas persetujuan eksplisit pasien.

#### B. Keamanan Request Transaksional (`HMAC-SHA512`) & Header Wajib
Setiap pemanggilan API pembayaran SNAP BI setelah memperoleh `AccessToken` wajib menyertakan header standar dan **Symmetric Signature (`HMAC-SHA512`)**:
- `Authorization`: `Bearer <access_token>`
- `X-PARTNER-ID`: Kode institusi/merchant RSD Sidawangi yang diberikan oleh Bank/PJP.
- `X-TIMESTAMP`: Waktu ISO 8601 zona waktu WIB (`YYYY-MM-DDTHH:mm:ss+07:00`).
- `X-EXTERNAL-ID`: Nomor referensi unik per transaksi **yang wajib unik dalam hari yang sama** (berfungsi sebagai *anti-replay guard* — pengiriman ulang `X-EXTERNAL-ID` yang sama pada hari yang sama ditolak oleh gateway bank!).
- `CHANNEL-ID`: Kode kanal transaksi (misal: `95221` untuk Kasir SIMRS, `95222` untuk APM Kiosk, `95223` untuk Portal Pasien/Sapawarga).
- `X-SIGNATURE`: Dihitung menggunakan `HMAC-SHA512` dengan `ClientSecret`:
  $$\text{stringToSign} = \text{HTTPMethod} : \text{RelativeEndpointUrl} : \text{AccessToken} : \text{Lowercase}\big(\text{Hex}(\text{SHA-256}(\text{MinifiedJSONBody}))\big) : \text{X-TIMESTAMP}$$
  $$\text{X-SIGNATURE} = \text{Base64}\big(\text{HMAC-SHA512}(\text{ClientSecret},\ \text{stringToSign})\big)$$
- **Idempotensi Transaksi:** Menggunakan field body `partnerReferenceNo` yang dipetakan dari UUIDv7 `payment_intent_id` SIMRS.

### 5.2 Topologi Bank BJB RKUD/BLUD + Aggregator Multi-Kanal & Aturan Auto-Settlement BLUD

Berdasarkan **Permendagri No. 79 Tahun 2018** tentang BLUD, seluruh pendapatan operasional UOBK RSD Sidawangi wajib bermuara pada **Rekening Kas BLUD di Bank RKUD (Bank BJB)**.
- **Larangan Keras Pengendapan Dana:** Aggregator/Payment Gateway swasta (untuk memfasilitasi VA Himbara BRI/BNI/Mandiri/BSI, e-Wallet, atau Kartu Kredit) **hanya bertindak sebagai *switching/collecting channel*** — dilarang mengendapkan dana pelayanan daerah di saldo virtual aggregator tanpa jadwal kliring. Sistem harus mengonfigurasi **Mandatory Auto-Settlement (T+0 / T+1)** langsung ke Rekening Kas BLUD Bank BJB, dengan pencatatan biaya MDR/admin bank yang transparan (dibebankan/dicatat sesuai regulasi akuntansi BLUD dan ketentuan QRIS layanan publik BI).
- **Dukungan Kanal Pembayaran Lengkap:**
  1. **Bank BJB Host-to-Host (Primary Rail):** VA Bank BJB, QRIS Bank BJB, BI-FAST, dan penarikan mutasi rekening harian otomatis (**ISO 20022 / MT940 / SNAP Balance & Transaction History Inquiry**).
  2. **Multi-Bank Virtual Account & BI-FAST:** VA Bank Himbara (BRI, BNI, Mandiri, BSI) dan bank swasta utama agar keluarga pasien di seluruh Indonesia dapat membayar deposit/tagihan tanpa biaya transfer antarbank yang mahal.
  3. **QRIS Dinamis & `QRIS Tap NFC`:** Selain QRIS *Merchant-Presented Mode* (tampil di layar kasir/APM/PDF tagihan), terminal kasir dan APM mendukung **QRIS Tap berbasis NFC** (diluncurkan BI/ASPI Maret 2025, transaksi tap smartphone ~0,3 detik) yang sangat mempercepat antrean loket farmasi/kasir dan memanfaatkan tarif **MDR 0% untuk layanan publik/kesehatan pemerintah** sesuai kebijakan Bank Indonesia.
  4. **e-Wallet, Kartu Debit/Kredit & Cicilan Medis Terverifikasi:** Pembayaran kartu Debit/Kredit (Visa/Mastercard/JCB/GPN) serta opsi cicilan 0%/medis melalui *Hosted Payment Page* bank mitra untuk tagihan non-JKN/tindakan eksekutif bernilai besar.

### 5.3 Integrasi Hardware `ECR-to-EDC` melalui `simrs-device-agent`

Mengetik ulang nominal Rp14.750.250 secara manual oleh kasir ke mesin EDC adalah sumber klasik selisih kas (*human error*) dan memperlambat antrean pulang pasien.
- **Arsitektur `ECR-to-EDC Bridge`:**
  1. Kasir menekan *"Bayar via EDC / QRIS Tap"* pada billing SIMRS.
  2. Frontend kasir mengirim instruksi terautentikasi ke **`simrs-device-agent`** (daemon Go lokal yang berjalan di PC kasir/APM) lengkap dengan `payment_intent_id`, `invoice_no`, dan `exact_amount` (dalam integer Rupiah).
  3. `simrs-device-agent` berkomunikasi dengan terminal EDC bank (Bank BJB / BRI / Mandiri / BCA / Yokke) melalui salah satu dari 3 antarmuka standar:
     - **USB Serial / RS-232 Virtual COM** (protokol frame ECR standar bank: STX-Length-Data-ETX-LRC).
     - **TCP/IP LAN Socket** (ke IP statis mesin EDC di `VLAN-55` port lokal tertentu).
     - **Cloud Push ECR API** (untuk EDC Android modern berbasis Wi-Fi/4G di mana server Payment Gateway mem-push tagihan ke Terminal ID/TID tertentu).
  4. Mesin EDC langsung menampilkan nominal tagihan & siap tap/gesek/scan QRIS Tap.
  5. Setelah transaksi disetujui bank *acquirer*, EDC mengembalikan balikan terstruktur (*Approval Code*, *RRN / Retrieval Reference Number*, *Trace No*, *Card Type*, *Masked PAN `4111-XXXX-XXXX-1234`*, *MID/TID*) ke `simrs-device-agent` -> otomatis melunasi tagihan kasir dan mencetak kwitansi resmi RS tanpa kasir menyentuh keypad nominal EDC!

### 5.4 Keamanan Pembayaran (`PCI-DSS v4.0.1`), Webhook Idempotency & Rekonsiliasi 3 Arah

1. **PCI-DSS v4.0.1 Scope Reduction (Zero Sensitive Card Data di SIMRS):**
   - Server SIMRS dan database PostgreSQL **dilarang keras** menerima, memproses, atau menyimpan nomor kartu penuh (*Primary Account Number / PAN*), *CVV/CVC*, atau data *magnetic stripe*.
   - Transaksi online di Portal Pasien wajib menggunakan **Hosted Checkout / Hosted Fields + Tokenization** milik Payment Gateway tersertifikasi PCI-DSS (skema **SAQ A** dengan pengawasan integritas skrip **CSP/SRI Req. 6.4.3 & 11.6.1** anti-skimming); transaksi fisik kasir menggunakan terminal EDC berkemampuan **P2PE (*Point-to-Point Encryption*)** (skema **SAQ P2PE-HW**) yang terisolasi di **`VLAN-55`**.
2. **Webhook Idempotency & Active Inquiry Fallback:**
   - Endpoint penerima webhook SNAP BI memverifikasi `X-SIGNATURE`, IP Allowlist/mTLS gateway bank, *replay window* `X-TIMESTAMP` ($\le 300$ detik), serta menolak duplikasi `X-EXTERNAL-ID` pada hari yang sama (**HTTP `409 Conflict`**).
   - Proses pelunasan menggunakan kunci idempotensi `partnerReferenceNo` (`INSERT ... ON CONFLICT DO NOTHING` / state guard `PENDING -> PAID`).
   - Jika webhook terlambat atau hilang akibat gangguan ISP, worker rekonsiliasi mengeksekusi **Active Inquiry Fallback** (`/v1.0/qr/qr-mpm-inquiry`, `/v1.0/transfer-va/status`, `/v1.0/debit/status`) setiap 60 detik untuk transaksi berstatus `PENDING`.
3. **Rekonsiliasi 3 Arah Otomatis (*Three-Way Financial Reconciliation*):**
   - Setiap pukul 01:00 WIB, engine rekonsiliasi menyandingkan 3 sumber: **(1) Buku Kasir Billing SIMRS** vs **(2) Settlement Report Payment Gateway/EDC** vs **(3) Rekening Koran Mutasi Bank BJB (ISO 20022/MT940)**. Selisih nominal, transaksi *pending settlement* (T+1), atau biaya MDR langsung ditandai di dashboard Bendahara Penerimaan BLUD sebelum jurnal SAP Akrual diposting.

---

## 6. Matriks Ringkasan 30+ Titik Bridging Lengkap SIMRS UOBK RSD Sidawangi (Cakupan Dokumen 04 + 07)

Tabel berikut menyatukan seluruh **42 titik integrasi** lintas klaster nasional, daerah Jawa Barat, penjaminan multi-payer, pembayaran, dan alat medis yang dikelola terpusat oleh Integration Hub (`interop-hub` + `iomt-gateway` + `simrs-device-agent`):

| No | Titik Bridging / Mitra Eksternal | Klaster | Protokol & Standar Teknis | Pola Eksekusi & Ketahanan | Sumber Detail |
| :-: | :--- | :--- | :--- | :--- | :--- |
| 1 | **SATUSEHAT Auth & KYC** | Kemenkes | REST OAuth2 (`client_credentials`), `/kyc/v1/generate-url` | Token cache Valkey (TTL 3300s) + Single-Flight Lock | Doc `04` §2.1–2.2 |
| 2 | **SATUSEHAT FHIR R4 (22 Resource)** | Kemenkes | HL7 FHIR R4 ID Core (`Patient`, `Encounter`, `Condition`, `Observation`, `Medication*`, `Composition`, dll.) | Transactional Outbox + Graph Dependency Order + Conditional Create (`If-None-Exist`) | Doc `04` §2.3–2.4 |
| 3 | **WHO ICD-11 Local API** | Standar Masa Depan | REST/FHIR API (Container On-Premise WHO ICD-11) | Sinkron lokal sub-10ms + Dual-Coding (`icd10_code` + `icd11_uri`) | Doc `04` §2.5 |
| 4 | **BPJS VClaim v2.0** | JKN / BPJS | REST JSON + HMAC-SHA256 (`X-signature`), AES-256-CBC + LZ-String | Sinkron utk Peserta/SEP (+ fallback IGD tunda); Asinkron utk LPK/Monitoring | Doc `04` §3.1, §3.4 |
| 5 | **BPJS Antrean Online (Antrol v2) & HFIS** | JKN / BPJS | REST JSON terenkripsi, **Task ID 1–7 & 99** + Jadwal Dokter/OK | Ordered FIFO queue per `kodebooking` + NTP monotonicity guard | Doc `04` §3.2 |
| 6 | **BPJS Aplicares (KRIS & Isolasi)** | JKN / BPJS | REST JSON `/rest/bed/*` (12 Kriteria KRIS & Isolasi Tekanan Negatif) | Event-driven ADT/Bed Management + debouncing 30 detik | Doc `04` §3.3 |
| 7 | **BPJS i-Care JKN** | JKN / BPJS | REST `/api/rs/validate` -> Authenticated Web-View URL (1 thn riwayat) | On-Demand Sinkron dari RME DPJP + Audit Trail ATNA wajib | Doc `04` §3.1 |
| 8 | **BPJS Apotek Online** | JKN / BPJS | REST JSON terenkripsi (SEP Apotek, obat kronis/PRB racikan/non) | Asinkron pasca-telaah & serah obat di Depo Farmasi | Doc `04` §3.1 |
| 9 | **BPJS Frista & Fingerprint Biometrik** | JKN / BPJS | SDK/Local Agent Frista (Face Recognition + Dukcapil) & USB Finger | Sinkron di Loket/APM + *exception workflow* resmi pasien TB-RO/IGD | Doc `04` §3.1 |
| 10 | **Kemenkes E-Klaim (INA-CBG & iDRG)** | Casemix JKN | JSON RPC (`new_claim`, `set_claim_data`, `grouper`, `claim_final`) + AES-256-CBC + 10B HMAC | Dual-Running INA-CBG/iDRG + Pre-Claim Gate *"No RME, No Claim"* | Doc `04` §3.4 |
| 11 | **Kemenkes SITB (`sitb.id`)** | Kemenkes Prioritas | REST JSON Web Service (`tb_terduga`, `hasil_tcm`, `tb_konfirmasi`, OAT, outcome) | Single-Input TB Klinik Pagoda paralel ke SITB & SATUSEHAT | Doc `04` §4.1 |
| 12 | **Kemenkes SIHA 2.1 (HIV/AIDS)** | Kemenkes Prioritas | REST API / Integrasi Terstruktur (Ko-infeksi TB-HIV & PDP/ART) | TLS 1.3 + RBAC/ABAC ekstra ketat (Data Pribadi Spesifik) | Doc `04` §4.2 |
| 13 | **Kemenkes SIRS v6 Online (RL 1–6)** | Kemenkes Pelaporan | REST JSON via SSO Yankes (Agregasi RL 1 s.d. RL 6) | Batch terjadwal dari OLAP ClickHouse/DuckDB (nol beban OLTP) | Doc `04` §4.2 |
| 14 | **Kemenkes SISRUTE** | Kemenkes Rujukan | REST API Rujukan Vertikal/Horizontal RS (SLA respon <10 mnt) | Real-time push + Alert audio-visual IGD & Ruang Isolasi TB-RO | Doc `04` §4.2 |
| 15 | **Kemenkes ASPAK** | Kemenkes Sarpras | REST API / Sinkronisasi CMMS (Inventaris Alkes & Kalibrasi) | Event pembaruan aset & interlock status laik alat ke RME/LIS | Doc `04` §4.2 |
| 16 | **Kemenkes SPGDT / PSC 119** | Kegawatdaruratan | REST API / Webhook Dispatch Ambulans & Kesiapan Bed IGD | Sinkron/Event-driven terintegrasi PSC 119 Kab. Cirebon/Jabar | Doc `04` §4.2 |
| 17 | **Kemenkes SKDR** | Surveilans Wabah | Agregasi mingguan sindromik/ICD-10 ke API/Portal SKDR | Batch mingguan otomatis + deteksi dini internal Komite PPI | Doc `04` §4.2 |
| 18 | **Kemenkes MPDN** | Maternal Perinatal | API / Payload terstruktur kematian ibu & perinatal (VK/Obgyn) | Event-driven saat finalisasi Surat Kematian maternal/perinatal | Doc `04` §4.2 |
| 19 | **BPOM e-MESO** | Farmakovigilans | Format terstruktur E2B/e-MESO (KTD Obat / Efek Samping OAT TB-RO) | Trigger dari form MESO + tautan otomatis nomor batch gudang | Doc `04` §4.2 |
| 20 | **Dukcapil Kemendagri** | Kependudukan | REST API via **VPN Terowongan Khusus + IP Whitelist** (PKS resmi) | Sinkron saat registrasi pasien baru/IGD + minimisasi data UU PDP | Doc `04` §4.2 |
| 21 | **BSrE BSSN API v2 (TTE & Segel)** | Keabsahan Hukum | REST `/api/v2/sign/pdf` via **Esign Client Service On-Prem** (PDF/A-3 LTV) | Sinkron (tanpa simpan passphrase!) + *Fallback Queue* & Batch Sign DPJP | Doc `04` §5.1 |
| 22 | **SIPD-RI Kemendagri (BLUD)** | Keuangan Daerah | Adapter Bridge / Ekspor BAS SAP Akrual (RBA, DPA, SP3B/SP2B) | Batch sinkronisasi periodik dari modul Akuntansi BLUD | Doc `04` §5.2 |
| 23 | **E-Katalog LKPP v6 (INAPROC)** | Pengadaan | Sinkronisasi katalog produk (`inaproc.id`), kode KFA/BMD, & kontrak | Terjadwal + pembaruan master pengadaan PPK/PPTK | Doc `04` §5.2 |
| 24 | **LIS — Cepheid GeneXpert (TCM TB)** | Alat Medis / LIS | **ASTM E1381/E1394** atau **HL7 v2.5 (`ORM^O01`/`ORU^R01`)** via TCP/IP | Bidirectional melalui `iomt-gateway` (VLAN-30) -> RME, SITB & SATUSEHAT | Doc `04` §6.1 |
| 25 | **LIS — Hematology, Chemistry, AGD, BACTEC** | Alat Medis / LIS | **ASTM**, **HL7 v2.x (MLLP/RS-232 converter)**, **CLSI POCT1-A** | Bidirectional + Delta Check & Critical Value Read-Back Timer | Doc `04` §6.1 |
| 26 | **RIS/PACS — X-Ray DR/CR, CT, USG** | Alat Medis / PACS | **DICOM DIMSE** (`MWL`, `C-STORE`, `MPPS`, `C-FIND`) & **DICOMweb** (`QIDO/WADO/STOW-RS`) | MWL eliminasi salah nama + Zero-Footprint OHIF Viewer di RME | Doc `04` §6.2 |
| 27 | **Alat Pulmonologi/Jantung ke PACS** | Alat Medis / PACS | **DICOM Encapsulated PDF** (`...104.1`), **Respiratory Waveform** (`...9.6.1`), **Video Endoscopic MPEG-4** (`...77.1.1.1`), **12-Lead ECG** (`...9.1.1`) | Dual capture Spirometri/Bronkoskopi/EKG (ekstraksi numerik/QTc + arsip VNA) | Doc `04` §6.2 |
| 28 | **ICU/Isolasi Bedside IoMT Streaming** | Alat Medis / IoMT | **IEEE 11073 SDC** (**BICEPS** `10207` + **MDPWS** `20702` mTLS) + HL7 v2 | Streaming 1Hz ke **TimescaleDB** + smart downsampling ke Flowsheet ICU | Doc `04` §6.3 |
| 29 | **Regional HIE Pemprov Jabar & AI/App Ext.** | Ekosistem Masa Depan | **Hybrid openEHR + FHIR**, **IHE** (`PIXm/PDQm/MHD/XDS.b/ATNA/CT`), **SMART on FHIR v2.2**, **CDS Hooks v2.0** | Federated HIE lintas RSUD Pemprov Jabar & integrasi aman AI klinis | Doc `04` §7 |
| 30 | **Dinkes Provinsi Jabar & Kab. Cirebon** | Pemerintah Daerah | **e-Monev SPM RS**, Feed Surveilans P2P/TB-RO/KLB Daerah (Geocoded) | Batch otomatis dari OLAP + notifikasi cepat <24 jam kasus wabah | Doc `07` §1.1 |
| 31 | **Skema Layanan Gratis Non-BPJS & Jamkesda** | Penjamin Daerah | Engine verifikasi domisili KTP Jabar (`32`) / Cirebon (`3209`) & e-Claim Daerah | Gate admisi anti-double-funding + bundel klaim PDF/A-3 TTE BSrE | Doc `07` §1.2 |
| 32 | **Jabar Digital Service (JDS)** | Pemprov Jabar | API Gateway **Sapawarga** (OAuth2/mTLS), **Open Data Jabar**, **SP4N-LAPOR!** | Real-time slot antrean/bed ke Sapawarga + ETL anonim ke Open Data | Doc `04` §5.2 & `07` §1.1 |
| 33 | **Jasa Raharja (`JR-Care` & `IRSMS Polri`)** | Penjamin Kecelakaan | REST API **JR-Care (`jrcare.id`)**, Master `DC-FKMN-JR`, Validasi LP **IRSMS** | Sinkron cek LP -> e-GL; pemantauan live plafon Rp20 Jt (PMK 16/2017) | Doc `07` §2.1 |
| 34 | **Aplikasi Penjaminan Laka Kerja & Lintas** | Penjamin Kecelakaan | Orchestrator terpadu `Jasa Raharja <-> BPJSTK <-> BPJS Kesehatan` | **Auto-Spillover** ke SEP Suplesi BPJS/e-PLKK saat biaya > Rp20 juta | Doc `07` §2.2 |
| 35 | **BPJS Ketenagakerjaan (`e-PLKK 2.0`)** | JKK & PAK Industri | API/Portal **e-PLKK** (Cek KPJ/NIK, Form digital **KK1, KK2, KK3**, **Form PAK**) | Alur khusus PAK Paru Koridor Rebana (Silikosis, Asbestosis, TB Nakes) | Doc `07` §3 |
| 36 | **TPA AdMedika** *(eks-Telkom; akuisisi Fullerton Juni 2026)* | Asuransi / TPA | **Host-to-Host REST API** *(eks-Telkom)* / legacy **ISO 8583** / e-GL & e-Claim | Real-time Eligibility, e-GL, Benefit check, Discharge Final GL & Claim | Doc `07` §4.1–4.2 |
| 37 | **Mandiri Inhealth** | Asuransi / COB | **REST/SOAP API** (`CekEligibilitas`, `SimpanSJP`, Tindakan, Obat, COB) | Penerbitan SJP instan + validasi FOI + Split Billing COB BPJS | Doc `07` §4.1–4.2 |
| 38 | **Owlexa, Medika Plaza, Meditap, Good Doctor** | Asuransi / TPA / B2B | **H2H REST API / Webhook** + Portal **MCU Korporasi Pabrik Rebana** | Cashless e-Card, telemedisin referral, & hasil MCU terproteksi UU PDP | Doc `07` §4.1–4.2 |
| 39 | **PT Taspen & PT Asabri** | JKK ASN & TNI/Polri | Portal Mitra / Bridging Terstruktur (**Form TASPEN-1** <3x24j & klaim Asabri) | Unlimited *at cost* JKK ASN Pemprov Jabar & TNI/Polri + spillover JR | Doc `07` §4.1 |
| 40 | **Bank BJB Host-to-Host (Primary RKUD)** | Keuangan BLUD | H2H API (mTLS/VPN), VA, QRIS, BI-FAST, **ISO 20022 / MT940 Mutasi** | Kanal primer Kasir/APM + **Mandatory Auto-Settlement Kas BLUD** | Doc `07` §5.2 |
| 41 | **Payment Gateway Multi-Kanal (`SNAP BI`)** | Pembayaran Nasional | **SNAP BI** (`SHA256withRSA` B2B + `HMAC-SHA512`, `X-EXTERNAL-ID`), VA Himbara, **QRIS Tap NFC**, e-Wallet | Webhook idempoten + Active Inquiry Fallback + Rekonsiliasi 3 Arah | Doc `07` §5.1–5.4 |
| 42 | **Hardware Kasir `ECR-to-EDC` Bridge** | Periferal Pembayaran | **`simrs-device-agent`** via **USB Serial (RS-232)**, **TCP LAN**, atau **Cloud Push ECR** | Auto-push nominal exact ke EDC (P2PE/Tokenization PCI-DSS v4.0.1, VLAN-55) | Doc `07` §5.3–5.4 |

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Dokumen `07` ini mengikat keselarasan teknis dan tata kelola dengan dokumen domain lainnya:

### 1. Dependensi ke Domain Regulasi, Hukum, RME & Akreditasi (`@reg-compliance-expert` — Doc `01`)
- **Kepatuhan Dana BLUD (Permendagri 79/2018):** Kontrak kerja sama (PKS) dengan seluruh PJP/Payment Gateway SNAP BI wajib mencantumkan klausul **Auto-Settlement Langsung ke Rekening Kas BLUD Bank BJB** dan melarang pengendapan dana layanan daerah pada rekening aggregator swasta.
- **Privasi Data pada TPA & Portal MCU Korporasi (UU PDP & PP 33/2026):** Pengiriman Resume Medis ke TPA (AdMedika/Owlexa/Inhealth) wajib mengandalkan *Explicit Consent* tertulis pasien pada saat admisi dan menerapkan minimisasi data; Portal HRD perusahaan untuk MCU pabrik hanya diizinkan menampilkan status kelaikan kerja (*Fit/Unfit with Note*), dilarang membuka hasil lab/radiologi detail tanpa persetujuan spesifik karyawan.
- **Payung Hukum Penjaminan Lintas Lembaga:** Penanganan pasien Skema Gratis Non-BPJS Pemprov Jabar–Pemkab Cirebon tetap mengacu pada Kepgub/Juklak resmi; klaim JKK/PAK mengacu pada batas legal PMK 16/2017 (Jasa Raharja) dan Perpres 7/2019 (PAK BPJSTK).

### 2. Dependensi ke Domain Klinis, RME & Pulmonologi Sidawangi (`@clinical-emr-expert` — Doc `02` & `09`)
- **Form Okupasi & PAK Paru (7 Langkah Diagnosis):** Modul RME Paru/Klinik Okupasi wajib menyediakan elemen terstruktur untuk riwayat pajanan pekerjaan, jenis industri (tambang/keramik/tekstil/konstruksi/nakes), hasil Spirometri, klasifikasi radiologi ILO, dan status keterkaitan pekerjaan guna menyusun **Form KK3 / Form PAK e-PLKK BPJSTK** dan **Form TASPEN-1** secara otomatis.
- **Penandaan Triase Laka Lantas & Kecelakaan Kerja di IGD:** Layar triase IGD wajib memiliki *checkbox* pemicu awal (Laka Lantas Ganda / Laka Tunggal / Laka Perjalanan Kerja) agar alur verifikasi **IRSMS–JR-Care** dan **KK1 (<2x24 jam)** berjalan sejak jam pertama masuk rumah sakit.

### 3. Dependensi ke Domain Back-Office, BLUD, Casemix & Smart e-Claim (`@blud-erp-expert` — Doc `03` & `08`)
- **Split-Ledger & Plafon Telemetry:** Modul Billing & Casemix (`03`/`08`) wajib mendukung *Split Payer Account* (contoh: Jasa Raharja maks. Rp20 juta + BPJS Suplesi/BPJSTK, atau BPJS + COB Mandiri Inhealth + Patient Excess) serta menerima *feed* katalog tarif **DC-FKMN-JR** (JR-Care) dan **FOI** (Mandiri Inhealth).
- **Jurnal Otomatis 3-Way Reconciliation:** Bendahara Penerimaan & Akuntansi SAP Akrual membutuhkan hasil pencocokan otomatis (Kasir SIMRS <-> Settlement SNAP BI/EDC <-> Mutasi Bank BJB) termasuk pencatatan biaya administrasi/MDR sesuai ketentuan akuntansi BLUD.

### 4. Dependensi ke Domain Arsitektur Teknis & Tech Stack (`@tech-architect-expert` — Doc `05`)
- **Payment Intent State Machine & Idempotency:** Database inti dan `interop-hub` harus mengimplementasikan *Payment Intent State Machine* (`CREATED -> PENDING -> PAID / EXPIRED / REFUNDED`) dengan penyimpanan `partnerReferenceNo` (UUIDv7) dan generator `X-EXTERNAL-ID` unik harian SNAP BI.
- **Perluasan `simrs-device-agent` (`ECR-to-EDC`):** Daemon lokal Go di PC kasir dan APM Kiosk harus mendukung driver protokol Serial USB/TCP LAN ECR untuk terminal EDC bank dan mengembalikan *Approval Code, RRN, Trace No,* dan *Masked PAN* ke layar kasir tanpa input manual.

### 5. Dependensi ke Domain Keamanan Siber & Infrastruktur HA (`@sec-infra-future-expert` — Doc `06`)
- **Micro-Segmentasi `VLAN-55` (Payment & Terminal EDC/APM):** Seluruh terminal EDC fisik, mesin APM Kiosk berpembayaran kartu/QRIS Tap, dan lalu lintas ECR dipisahkan pada `VLAN-55` yang terisolasi dari VLAN Klinis dan VLAN IoMT Alkes (`VLAN-30`).
- **Scope Reduction PCI-DSS v4.0.1 & Penyimpanan Kunci di `OpenBao v2.7.3`:** Zero penyimpanan PAN penuh/CVV di SIMRS; seluruh *Private Key RSA-2048* (`SHA256withRSA` SNAP BI), *Client Secret* (`HMAC-SHA512`), serta kredensial API **JR-Care, e-PLKK, AdMedika, dan Mandiri Inhealth** wajib dikelola di **OpenBao KMS (MPL 2.0)** dengan *webhook signature verification* dan *IP Allowlist* di API Gateway/WAF.

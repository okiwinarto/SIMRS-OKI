# Spesifikasi Riset Arsitektur Klinis, Rekam Medis Elektronik (HIMSS EMRAM Stage 7) & Layanan Unggulan Pulmonologi — UOBK RSD Sidawangi Provinsi Jawa Barat (2026–2036+)

**Dokumen Riset Domain 02 — Proyek Strategis Desain Sistem Informasi Manajemen Rumah Sakit (SIMRS)**  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Alamat:** Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon, Jawa Barat 45558  
**Tanggal Penyusunan:** Desember 2026  
**Horizon Desain:** > 10 Tahun (2026–2036+)  
**Target Kematangan Klinis Digital:** HIMSS EMRAM Stage 7, Kepatuhan Penuh Permenkes No. 24 Tahun 2022, Permenkes No. 6 Tahun 2026, Perpres No. 59 Tahun 2024 (KRIS), dan Akreditasi STARKES Paripurna  

---

## Ringkasan Eksekutif & Baseline Standar Terverifikasi (Desember 2026)

UOBK RSD Sidawangi Provinsi Jawa Barat memiliki posisi strategis yang unik sekaligus menantang dalam peta pelayanan kesehatan regional Jawa Barat (khususnya wilayah Cirebon, Indramayu, Majalengka, dan Kuningan / Ciayumajakuning). Berakar dari Sanatorium Tuberkulosis yang diresmikan pada 21 November 1939 dan beroperasi sebagai RSUD Khusus Paru Kelas B (kapasitas eksisting sekitar 136–138 tempat tidur), RSD Sidawangi memadukan dua karakter layanan yang sama-sama kritis:
1. **Pusat Rujukan Unggulan Paru, Respirasi & TB Resistan Obat (TB-RO / TB-MDR):** Klinik Pagoda TB-MDR/TB-RO, diagnostik molekuler TCM/GeneXpert, Bronkoskopi, Spirometri, Terapi Inhalasi/Nebulizer, Klinik Berhenti Merokok, Rehabilitasi Respirasi, dan Rawat Inap Isolasi Tekanan Negatif.
2. **Rumah Sakit Daerah Komprehensif 24/7:** IGD 24 jam, ICU/HCU, Rawat Inap kelas perawatan menuju standar KRIS, VK Bersalin & Nifas (PONEK), Perinatologi, Penyakit Dalam, Bedah Umum, Bedah Anak, Orthopedi, Kardiologi, Anak, Obgyn, Gigi, Laboratorium lengkap (Patologi Klinik, Patologi Anatomi, Mikrobiologi, Bank Darah/BDRS), Radiologi (DR/CR, USG, CT-Scan), serta Farmasi 24 jam.

Memasuki periode pasca-pemberlakuan **Permenkes No. 6 Tahun 2026 tentang Rumah Sakit** (diundangkan 12 Juni 2026 dengan batas masa transisi hingga **12 Juni 2028**) yang menggeser sistem kelas A/B/C/D tunggal menuju klasifikasi berbasis **kemampuan pelayanan per kelompok layanan** (*Paripurna, Utama, Madya, Dasar*), serta kebijakan nasional **"No RME, No Claim"** (SEB 5 Lembaga pertengahan 2026 menuju 2027) dan peluncuran **SATUSEHAT RME** (September 2026), rancangan modul klinis SIMRS tidak lagi boleh bersifat sekadar pencatatan administratif (*billing-driven EMR*). SIMRS harus dibangun sebagai **Clinical-First, Safety-Driven, Discrete Data RME** yang mampu melampaui standar **HIMSS EMRAM Stage 7** dan bertahan adaptif hingga melampaui tahun 2036.

### Matriks Standar Acuan Terverifikasi

| Standar / Regulasi | Cakupan Utama yang Diterjemahkan ke Modul Klinis | Implikasi Langsung pada Desain RME & UX Klinis |
| :--- | :--- | :--- |
| **HIMSS EMRAM Stage 7 (Modernized)** | *Paperless*, Closed-Loop Medication Administration (CLMA/BCMA **$\ge 95\%$**), CPOE **$\ge 90\%$**, kontrol ketat narkotika/high-alert (rekonsiliasi ampul kosong $\le 24$ jam), *Clinical Data Repository* (CDR) terstruktur, *Patient Engagement* & *PGHD*, serta *Business Continuity/Disaster Recovery* teruji. | Wajib memiliki *barcode/DataMatrix bedside scanning*, CDSS 3-tier aktif, larangan *free-text* masif pada data klinis inti, pelacakan *exception/workaround*, portal pasien interaktif, dan mode kontinuitas saat jaringan padam. |
| **Permenkes No. 24 Tahun 2022** | Kewajiban RME terintegrasi SATUSEHAT (Pasal 21), isi minimum RME (Pasal 26 ayat 6), keabsahan TTE, pemberian *Resume Pulang* saat pulang/dirujuk, retensi minimal 25 tahun, larangan hapus/timpa data. | Model *append-only clinical ledger* (edit pasca-finalisasi wajib berbentuk **Addendum/Amendment** dengan jejak versi, waktu, aktor, dan alasan), penandatanganan elektronik tersertifikasi (BSrE). |
| **Permenkes No. 6 Tahun 2026** | Klasifikasi RS berbasis **Tingkat Kemampuan Pelayanan** per kelompok layanan (Paripurna/Utama/Madya/Dasar); tenggat penyesuaian **12 Juni 2028**. | RME & Master Layanan harus mendukung pelaporan kemampuan layanan spesifik per spesialisasi (misal Paripurna Paru & TB-RO vs layanan dasar/madya/utama spesialis lain) dan sinkron ke profil SATUSEHAT/SIRS. |
| **Perpres No. 59 Tahun 2024 (KRIS)** | **12 Kriteria KRIS** ruang rawat inap (Pasal 46A ayat 1), pemisahan jenis kelamin/usia/infeksi, maks. 4 TT/ruang, kamar mandi dalam & aksesibel, ventilasi $\ge 6$ ACH, suhu $20\text{--}26^\circ\text{C}$, pengecualian ruang intensif, perinatologi, isolasi, jiwa. | *Bed Management Engine* wajib memodelkan atribut KRIS per kamar/TT serta aturan *hard-constraint* kohorting infeksius (khususnya airborne TB/TB-RO). |
| **Transisi iDRG & SEB 5 Lembaga 2026** | Pengganti INA-CBG dengan $>1.300$ grup, 5 tingkat keparahan (*Complexity Level* 0–4), kode *Indonesia Modification* (IM) & *laterality*; kebijakan *No RME, No Claim*. | Dokumentasi klinis DPJP wajib terstruktur untuk diagnosis sekunder, komorbiditas, komplikasi, dan *laterality* (kiri/kanan/bilateral), serta kelengkapan TTE sebelum verifikasi klaim. |
| **Pedoman Nasional TB-RO Kemenkes** | Regimen standar **BPaLM** & **BPaL** (6 bulan/26 minggu; ekstensi 9 bulan), regimen jangka pendek/panjang, **MESO Aktif**, EKG/QTcF, hematologi/neuropati *Linezolid*, audiometri, **DOT/VOT**, investigasi kontak, integrasi **SITB**. | Membutuhkan modul longitudinal khusus Klinik Pagoda TB-MDR yang menyatukan alur lab molekuler/kultur, regimen dinamis berbasis BB, penjadwalan pemantauan toksisitas otomatis, dan pelacakan LTFU. |
| **STARKES (SKP 1–6) & PMK 30/2022 (13 INM)** | Identifikasi 2 identitas, SBAR/TULBAKON, *High-Alert*/LASA, *WHO Surgical Safety Checklist*, 5 Momen Cuci Tangan/HAIs, risiko jatuh, serta 13 Indikator Nasional Mutu RS. | Validasi keselamatan pasien dibangun sebagai **Digital Guardrails** (*hard-stop* dan *soft-stop* terukur) yang menghasilkan data mutu INM secara otomatis (*by-product of care*). |

### Prinsip Desain UX Klinis Mission-Critical (Lintas Seluruh Modul)

Untuk mencegah *clinician burnout* dan meminimalkan kesalahan medis selama 10+ tahun operasional 24/7:
1. ***Patient Context Banner Lock* (Anti-Salah Pasien):** Header persisten di bagian atas layar menampilkan Nama Lengkap, Tanggal Lahir + Umur presisi (hari/bulan untuk neonatus-anak), Jenis Kelamin, NoRM, NIK/IHS, Foto Verifikasi, Penjamin, Status Alergi (*banner* merah berkontras tinggi), Status Risiko (Jatuh/Airborne/DNR), dan Ruang/TT aktif. Membuka dua pasien dalam satu sesi menggunakan *isolated tab workspace* dengan konfirmasi konteks setiap kali berpindah tab atau menandatangani order.
2. ***Keyboard-First & Low-Click Documentation*:** Dokter dan perawat dapat menyelesaikan asesmen, memilih kode diagnosis/obat, dan berpindah bagian formulir menggunakan pintasan keyboard (`Ctrl+K` *command palette*, `Tab`, autofokus pencarian terstruktur) dengan target respons antarmuka $< 100\text{ ms}$.
3. ***Anti-Alert-Fatigue* (CDSS 3-Tier):** Peringatan klinis diklasifikasikan ketat menjadi:
   - **Tier 1 (Red Hard-Stop):** Blokir penuh atas kondisi mengancam nyawa/pelanggaran keselamatan mutlak (misal: alergi anafilaksis terdokumentasi, salah pasien saat BCMA, selisih hitung kassa OK, QTcF $> 500\text{ ms}$ pada order baru penginduksi QTc tanpa protokol khusus).
   - **Tier 2 (Amber Soft-Stop):** Peringatan klinis signifikan yang mewajibkan pilihan alasan *override* terstruktur + catatan (misal: interaksi obat mayor, penyesuaian eGFR, skor EWS kuning-oranye).
   - **Tier 3 (Blue Informational):** Saran pasif tanpa pop-up pemblokir (misal: saran alternatif Fornas, pengingat skrining komorbid).
4. **Mode Kontinuitas *Offline-First* di Titik Kritis:** IGD, ICU, IBS, dan Depo Farmasi/BCMA harus tetap dapat membaca ringkasan alergi, obat aktif, dan mencatat TTV/pemberian obat pada penyimpanan lokal terenkripsi saat jaringan lokal/ISP terganggu, lalu melakukan sinkronisasi berurutan (*idempotent*) begitu koneksi pulih.

---

## 1. Front-Office, Enterprise Master Patient Index (EMPI) & Patient Journey Omnichannel

### 1.1 Arsitektur EMPI Anti-Duplikasi & Manajemen Identitas Pasien

Sebagai RS rujukan regional dengan pasien kronis berulang (TB/TB-RO berbulan-bulan, PPOK, Asma, Kardiologi) maupun pasien gawat darurat non-identitas, duplikasi Nomor Rekam Medis (NoRM) adalah ancaman keselamatan pasien (terputusnya riwayat alergi, resistensi obat TB, dan rekaman EKG baseline).

* **Identitas Terstruktur (Master Pasien):**
  * `patient_uuid` (UUIDv7 internal), `no_rm` (8 digit berformat tetap, unik per pasien seumur hidup), `nik` (16 digit terenkripsi + *blind index* untuk pencarian cepat), `ihs_number` (ID unik SATUSEHAT hasil verifikasi KYC), `no_bpjs` (13 digit), `paspor_kitas` (WNA).
  * Atribut demografi wajib PMK 24/2022: Nama Lengkap (sesuai KTP/Akta tanpa gelar di field nama utama), Tempat & Tanggal Lahir, Jenis Kelamin (*Laki-laki, Perempuan, Tidak Dapat Ditentukan* untuk kondisi interseks/neonatus), Golongan Darah & Rhesus, Nama Ibu Kandung, Alamat Domisili vs Alamat KTP (Kode Wilayah Kemendagri hingga tingkat Kelurahan/Desa), Nomor Telepon/WhatsApp terverifikasi, Status Perkawinan, Pendidikan, Pekerjaan, Bahasa Utama & Kebutuhan Penerjemah/Disabilitas, serta Kontak Darurat/Penanggung Jawab.
* **Mesin Pencocokan Anti-Duplikasi (*Deterministic & Probabilistic Matching*):**
  * **Layer 1 — Deterministik (Auto-Match):** Pencocokan persis terhadap `NIK`, `IHS Number`, atau `No. Kartu BPJS`. Jika `NIK` sudah terdaftar di database lokal, sistem **memblokir** pembuatan NoRM baru (*hard-stop*) dan mengarahkan petugas ke profil eksisting.
  * **Layer 2 — Probabilistik (*Fuzzy Scoring* 0–100):** Menghitung skor kemiripan menggunakan algoritma Jaro-Winkler / Soundex Bahasa Indonesia atas kombinasi: `Nama Lengkap + Tanggal Lahir + Jenis Kelamin + Nama Ibu Kandung + 4 digit akhir No. HP`.
    * Skor $\ge 85$: *High-Probability Duplicate* — pop-up perbandingan berdampingan (*side-by-side*) sebelum menyimpan registrasi.
    * Skor $65\text{--}84$: *Possible Duplicate* — flagging antrean tinjauan petugas Rekam Medis (*Data Steward*).
* **Verifikasi Biometrik & Kependudukan:**
  * **FRISTA (*Face Recognition Integrated System Hospital*) BPJS & Sidik Jari (*Fingerprint*):** Terintegrasi langsung pada kamera/reader di loket dan Anjungan Pendaftaran Mandiri (APM). Validasi wajah/sidik jari menjadi gerbang otentikasi kepesertaan JKN sekaligus pencegahan penyalahgunaan identitas (anti-fraud).
  * **e-KTP Reader & Dukcapil Sync:** Membaca chip KTP-el secara langsung untuk mengurangi kesalahan ketik (*typo*) nama dan tanggal lahir.
* **Alur Pasien Tanpa Identitas (*Mr. X / Mrs. X*) & Bayi Baru Lahir:**
  * Di IGD, petugas dapat membuat registrasi cepat (*Quick Registration*) dalam $< 15$ detik dengan penanda `is_unknown_identity = true` dan foto wajah sementara (jika kondisi memungkinkan) plus deskripsi ciri khusus/surat pengantar dinas sosial/kepolisian (sesuai PMK 24/2022).
  * Bayi baru lahir di VK otomatis mendapat NoRM permanen yang tertaut melalui `mother_patient_uuid` ("By. Ny. [Nama Ibu]") hingga akta/NIK bayi terbit dan dimutakhirkan.
  * **Alur Merge & Unmerge EMPI:** Jika terbukti satu pasien memiliki dua NoRM, hanya Kepala Instalasi Rekam Medis / *EMPI Steward* berotorisasi yang dapat melakukan *Merge* dengan menetapkan satu *Survivor Record* (`master_no_rm`), memindahkan pointer seluruh riwayat kunjungan/lab/radiologi/obat tanpa menghapus catatan historis (*audit trail* permanen), serta menyediakan prosedur *Unmerge* apabila terjadi kekeliruan penggabungan.

### 1.2 Pendaftaran Omnichannel & Kepatuhan BPJS Antrol (Task ID 1–7)

Seluruh kanal pendaftaran bermuara pada satu *Unified Queue & Encounter Engine* agar tidak terjadi tabrakan slot dokter dan duplikasi antrean:

| Kanal Pendaftaran | Mekanisme Layanan & Fitur Kunci | Integrasi Eksternal & Target UX |
| :--- | :--- | :--- |
| **1. Loket Onsite (Reguler & Prioritas)** | Loket terpisah untuk pasien reguler, prioritas (lansia, ibu hamil, difabel), serta **Loket Khusus Infeksius/Paru** (pasien suspek TB atau pasien Klinik Pagoda). Pemanggilan via suara & layar antrean digital. | Pembacaan e-KTP, verifikasi VClaim SEP, kamera **FRISTA**, cetak struk antrean & gelang pasien barcode/QR ZPL. |
| **2. Anjungan Pendaftaran Mandiri (APM / Kiosk)** | Layar sentuh mandiri untuk pasien kontrol/terdaftar dengan *check-in* kode booking Mobile JKN atau tap e-KTP/input NIK. Verifikasi wajah **FRISTA** atau sidik jari otomatis di kiosk. | Penerbitan **SEP Otomatis** bagi pasien dengan rujukan FKTP/kontrol valid, pembaruan waktu check-in ke Antrol BPJS, cetak mandiri bukti pendaftaran/SEP. |
| **3. Mobile JKN & Antrean Online (Antrol)** | Sinkronisasi dua arah jadwal praktik dokter (HFIS), kuota poli per sesi (JKN vs Non-JKN), serta status rujukan/Surat Rencana Kontrol (SKDP). | Pelaporan real-time **Task ID 1 s.d. 7** (lihat tabel alur di bawah). |
| **4. Portal Pasien Web/App & WhatsApp Gateway** | Pendaftaran H-7 s.d. H-1 untuk pasien Umum/Asuransi/Kontrol, pra-registrasi unggah surat rujukan/KTP, pengingat jadwal H-1 via WhatsApp resmi RS, serta estimasi waktu panggil poli secara langsung. | Tautan autentikasi berbasis OTP terverifikasi dengan EMPI. |
| **5. Ekosistem Pemprov Jabar (Sapawarga)** | Dukungan API/tautan informasi ketersediaan tempat tidur, jadwal poli, portal rujukan keluhan (*Jabar Merawat* / SP4N-LAPOR!), dan kesiapan integrasi layanan kesehatan super-app Pemprov Jabar di masa depan. | Sinkronisasi status layanan publik & kanal informasi jadwal/antrean RS Daerah Pemprov Jabar. |

#### Pelacakan Presisi Antrean Online BPJS (Task ID 1–7)
Sistem merekam stempel waktu (*timestamp*) otomatis dari aktivitas aktual di tiap unit (bukan input manual mundur oleh staf):
* **Task ID 1:** Mulai waktu tunggu admisi — tercatat saat pasien mengambil nomor antrean di loket/kiosk atau melakukan *check-in* kedatangan di RS (pasien baru/onsite).
* **Task ID 2:** Akhir waktu tunggu admisi / mulai waktu layan admisi — saat petugas memanggil antrean loket (atau saat pasien *check-in* langsung di APM untuk pasien lama/Mobile JKN yang sudah memiliki data RME).
* **Task ID 3:** Akhir waktu layan admisi / mulai waktu tunggu poli — tercatat otomatis ketika SEP/registrasi poli selesai diverifikasi (RME elektronik otomatis siap di antrean perawat poli).
* **Task ID 4:** Akhir waktu tunggu poli / mulai waktu layan poli — tercatat otomatis saat perawat/dokter poli mengklik **"Panggil / Mulai Pemeriksaan"** pada antrean poliklinik.
* **Task ID 5:** Akhir waktu layan poli / mulai waktu tunggu farmasi — tercatat saat dokter menandatangani SOAP & mengirimkan e-Resep (atau saat status pelayanan poli ditutup bila tanpa resep).
* **Task ID 6:** Akhir waktu tunggu farmasi / mulai waktu layan farmasi — tercatat saat depo farmasi menerima & mulai melakukan telaah/penyiapan e-Resep.
* **Task ID 7:** Akhir waktu layan farmasi — tercatat saat obat diserahkan melalui pemindaian/konfirmasi serah obat kepada pasien disertai PIO.

#### Fitur Khusus Alur Pendaftaran: *Triage-at-Front-Door* (PPI Airborne)
Khusus UOBK RSD Sidawangi sebagai RS rujukan paru, setiap titik pra-registrasi (kuesioner cepat 3 pertanyaan di APM/Mobile/WhatsApp maupun petugas skrining di lobi/pintu masuk) menjalankan **Skrining Batuk & Risiko Airborne**:
* Pertanyaan cepat: *(1) Batuk $\ge 2$ minggu atau batuk darah? (2) Demam/keringat malam/penurunan BB? (3) Dalam pengobatan TB / TB-RO atau kontak erat pasien TB?*
* Jika **"Ya"**, sistem menandai kunjungan dengan flag `airborne_precaution = true`, memerintahkan petugas memberi masker bedah seketika, membypass antrean ruang tunggu umum, dan mengarahkan pasien ke **Zona Tunggu Berventilasi Khusus / Klinik Pagoda**.

### 1.3 Admission-Discharge-Transfer (ADT) & Manajemen Tempat Tidur Selaras KRIS (Perpres 59/2024)

Modul ADT mengelola siklus pasien masuk rawat inap (*Admission* dari IGD/Poli melalui SPRI), perpindahan antar-bangsal/kelas/ICU (*Transfer*), perubahan status klinis sementara (*Leave of Absence* jika dirujuk pemeriksaan luar), hingga pemulangan/meninggal (*Discharge*).

#### Pemodelan Master Tempat Tidur (Bed Master) Berbasis 12 Kriteria KRIS & Klasifikasi Pengecualian
Setiap kamar dan unit tempat tidur dalam master fasilitas dimodelkan dengan atribut kepatuhan **Perpres No. 59 Tahun 2024 Pasal 46A ayat (1)** sehingga dashboard manajemen dan tim penerimaan pasien mengetahui status kesiapan KRIS secara presisi:

1. **Komponen bangunan tidak berporositas tinggi** (atribut audit fisik kamar: Ya/Tidak).
2. **Ventilasi udara** ($\ge 6$ ACH untuk ruang rawat biasa — tercatat tanggal audit MFK terakhir).
3. **Pencahayaan ruangan** (terpenuhi sesuai standar lux kamar rawat).
4. **Kelengkapan tempat tidur** (*adjustable* 2–3 engkol/elektrik + *side rail*).
5. **Nakas per tempat tidur** (1 unit tersedia per TT).
6. **Temperatur ruangan** (rentang terjaga $20\text{--}26^\circ\text{C}$, terintegrasi sensor suhu bila tersedia).
7. **Pemisahan ruang rawat berdasarkan jenis kelamin, usia, dan jenis penyakit** (atribut *dinamis* di *Bed Allocation Engine* saat kamar terisi pasien pertama!).
8. **Kepadatan ruang rawat** (atribut `max_beds_in_room <= 4` dan jarak antar-tepi TT memenuhi standar).
9. **Tirai atau partisi antartempat tidur** (non-porositas, rel terpasang per TT).
10. **Kamar mandi dalam ruang rawat inap** (Ya/Tidak per kamar).
11. **Kamar mandi sesuai standar aksesibilitas** (*handrail*, lantai anti-slip, lebar pintu/buka keluar).
12. **Outlet oksigen** (sentral/siap pakai per nomor TT).

*Catatan Pengecualian Regulasi KRIS:* Atribut `is_kris_exempt = true` disematkan secara eksplisit pada ruang **ICU/HCU/PICU/NICU**, **Perinatologi**, **Ruang Isolasi Tekanan Negatif / Infeksius Khusus**, dan **Ruang Perawatan Jiwa**, sehingga ruang tersebut tetap terhitung valid dalam pelaporan Aplicares tanpa melanggar skoring audit KRIS.

#### *Smart Bed Allocation Engine* & Status Tempat Tidur
* **Aturan Penempatan Otomatis (*Hard Constraints*):**
  * **Proteksi Infeksius (Krusial RSD Sidawangi):** Kamar yang sudah terisi pasien berflag `tb_ro_active` atau `tb_bta_positif` **terkunci ketat** tidak dapat menerima pasien non-TB atau pasien TB sensitif obat (mencegah infeksi silang strain resistan!). Ruang isolasi tekanan negatif diprioritaskan bagi TB-RO fase awal/BTA(+), COVID-19/infeksi emerging, atau pasien imunokompromais berat.
  * **Aturan Gender & Usia KRIS:** Ketika pasien laki-laki dewasa menempati Bed 1 pada kamar KRIS berisi 4 TT, Bed 2–4 dalam kamar tersebut otomatis terkunci hanya untuk pasien **Laki-laki Dewasa** selama Bed 1 masih terisi (kecuali kamar berpartisi tertutup penuh/anak di bawah umur dengan pendamping sesuai kebijakan RS).
* **Siklus Status Bed Real-Time:** `Tersedia (Hijau)` $\rightarrow$ `Reserved / Booking IGD-OK (Biru)` $\rightarrow$ `Terisi (Merah)` $\rightarrow$ `Menunggu Pembersihan / Dekontaminasi (Kuning)` $\rightarrow$ `Dekontaminasi Terminal UV-C/HEPA (Khusus Ruang Isolasi, timer 30-60 mnt)` $\rightarrow$ `Siap Pakai (Hijau)`, serta status `Out-of-Service / Maintenance HVAC` (otomatis terpicu bila tekanan negatif gagal atau IPSRS menutup ruang).
* **Sinkronisasi Real-Time:** Setiap perubahan status TT otomatis memperbarui papan visual *Bed Board* RS, **Aplicares BPJS**, **SISRUTE**, dan **SIRS v6**.

### 1.4 Elemen Data, Validasi Keselamatan (SKP) & UX Front-Office
* **Validasi SKP 1 (Identifikasi Pasien):** Pencetakan gelang identitas rawat inap/IGD wajib mencantumkan **minimal 2 identitas** (Nama Lengkap + Tanggal Lahir + NoRM dalam teks terbaca manusia + Barcode/QR 1D/2D untuk pemindaian BCMA/LIS). Dilarang mencetak nomor kamar/bed pada label utama identifikasi sebagai pengenal tunggal.
* **Gelang Penanda Risiko Warna (Dicetak Otomatis dari Flag RME):**
  * **Biru/Merah Muda:** Identitas dasar (Laki-laki/Perempuan).
  * **Kuning:** Risiko Jatuh Tinggi (Morse $\ge 45$ / Humpty Dumpty $\ge 12$).
  * **Merah:** Riwayat Alergi Obat/Makanan/Kontras Terkonfirmasi.
  * **Ungu:** Status *Do Not Resuscitate* (DNR) dengan dokumen persetujuan tertaut.
* **Validasi Kelengkapan Legal Awal:** Sistem mencegah perubahan status pasien menuju ruang rawat inap definitif sebelum *General Consent* ditandatangani (secara elektronik oleh pasien/wali, kecuali pasien emergensi resusitasi yang masuk jalur *delayed consent* maksimal 1x24 jam).

---

## 2. Instalasi Gawat Darurat (IGD 24 Jam)

### 2.1 Triase Digital 5-Level (ESI / ATS) & Skrining Infeksius / PONEK

Setiap pasien yang masuk IGD wajib melewati titik **Triase Digital** dengan stempel waktu presisi (`triage_arrival_time`, `triage_start_time`, `triage_end_time` — target total triase $< 5$ menit untuk kasus non-resusitasi, dan $0$ menit *bypass* langsung ke ruang resusitasi untuk kasus henti napas/henti jantung).

* **Algoritma Digital *Emergency Severity Index* (ESI) 5-Level** (dengan opsi konversi tampilan ke kategori ATS untuk pelaporan):
  1. **Decision Point A — Apakah pasien membutuhkan intervensi penyelamatan nyawa segera (*Life-Saving Intervention*)?** (Jalan napas tidak paten, henti napas, henti jantung, syok berat, GCS $\le 8$, kejang aktif, **hemoptisis masif mengancam jalan napas**). Jika **Ya** $\rightarrow$ **ESI Level 1 (Merah / Resusitasi, waktu tanggap dokter 0 menit)**.
  2. **Decision Point B — Apakah pasien dalam situasi risiko tinggi, kebingungan/letargi/disorientasi akut, atau nyeri/distres berat (Skala Nyeri $\ge 7$)?** (Nyeri dada kardiak, sesak napas berat SpO2 $< 90\%$, stroke akut $< 4,5$ jam, curiga sepsis berat, kecemasan psikotik/bunuh diri). Jika **Ya** $\rightarrow$ **ESI Level 2 (Merah-Oranye / Gawat Darurat, target tanggap $\le 10$ menit)**.
  3. **Decision Point C — Prediksi Kebutuhan Sumber Daya IGD** (cek tanda vital bahaya: usia $> 8$ thn RR $> 20$, Nadi $> 100$, SpO2 $< 92\%$ — bila melewati batas bahaya, pertimbangkan naik ke ESI 2):
     * Butuh **$\ge 2$ sumber daya** (misal: Lab + Radiologi + Terapi IV/Nebulizer) $\rightarrow$ **ESI Level 3 (Kuning / Urgent, target $\le 30$ menit)**.
     * Butuh **$1$ sumber daya** (misal: jahit luka sederhana saja atau foto rontgen tunggal) $\rightarrow$ **ESI Level 4 (Hijau / Less Urgent, target $\le 60$ menit)**.
     * Butuh **$0$ sumber daya** (konsultasi, ganti balutan ringan, kontrol) $\rightarrow$ **ESI Level 5 (Hijau-Biru / Non-Urgent, target $\le 120$ menit atau diarahkan ke Poliklinik/Fast-Track)**.
* **Skrining Wajib Di Meja Triase IGD:**
  * **Skrining Infeksius Airborne (Khas RSD Sidawangi):** Checklist gejala TB/ISPA berat/riwayat TB-RO aktif. Bila positif, UI otomatis memunculkan banner *"ARAHKAN KE RUANG ISOLASI TEKANAN NEGATIF IGD — GUNAKAN APD LEVEL AIRBORNE (N95)"*.
  * **Skrining PONEK / Obstetri:** Jika pasien hamil/melahirkan/perdarahan obstetri $\rightarrow$ rute cepat ke **Triase PONEK / VK Bersalin** dan hitung skor MEOWS.
  * **Skrining Trauma vs Non-Trauma, Alergi, Risiko Jatuh cepat.**

### 2.2 Zona Layanan, Resusitasi & Trauma Flowsheet

Antarmuka IGD menggunakan konsep **Live IGD Tracking Board** (papan status seluruh bed IGD berdasarkan zona warna, lama berada di IGD/*Length of Stay* dengan peringatan bila LOS mendekati $> 4\text{--}6$ jam agar tidak terjadi penumpukan/*crowding*):

* **Zona Merah (Resusitasi & Trauma Flowsheet):**
  * Dirancang dengan mode *One-Click Timers & Rapid Charting* untuk perawat/dokter resusitasi:
  * **Survei Primer ABCDE terstruktur:** *Airway* (paten, sumbatan darah/sekret, terpasang OPA/NPA/ETT ukuran & kedalaman cm), *Breathing* (suara napas simetris/hilang, deviasi trakea, tusuk jarum/WSD darurat pada pneumotoraks spontan — kasus sering pada paru kronis/TB!), *Circulation* (nadi, akral, CRT, akses IV 2 jalur, bolus cairan), *Disability* (GCS E-V-M, pupil diameter & refleks cahaya), *Exposure* (suhu, pemeriksaan jejas kepala-ke-kaki / *log-roll*).
  * **Log Resusitasi / Code Blue Real-Time:** Metronome visual/audio CPR 100–120x/menit, tombol pencatatan 1-klik *"Epinefrin 1 mg IV"*, *"Amiodaron"*, *"Defibrilasi/Kardioversi (Joule)"*, *"ROSC / Waktu Henti Tindakan"* yang otomatis menyusun kronologi detik-demi-detik tanpa mengetik panjang.
  * **Trauma Flowsheet:** Skema tubuh manusia untuk penandaan luka, fraktur terbuka/tertutup, luas luka bakar (*Rule of Nines*), skor *Revised Trauma Score (RTS)*.
* **Zona Kuning (Observasi & Tindakan Akut):** Pencatatan terapi inhalasi serial, observasi nyeri dada, koreksi elektrolit/gula darah, dan pengawasan pasien menunggu keputusan rawat inap/rujukan.
* **Zona Hijau (*Fast-Track*):** Tampilan ringkas satu layar (*Single-Screen SOAP*) untuk ESI 4–5 (triase -> pemeriksaan dokter -> e-Resep/tindakan ringan -> pulang) agar pasien ringan selesai cepat dan tidak membebani antrean Zona Kuning/Merah.
* **Ruang Isolasi Tekanan Negatif IGD:** Dilengkapi protokol khusus penanganan kegawatan paru (hemoptisis masif dengan asam traneksamat/persiapan bronkoskopi emergensi, gagal napas hiperkapnia PPOK/eksaserbasi TB, pemasangan WSD darurat).

### 2.3 Skoring Early Warning Score (EWS) Otomatis & Eskalasi Klinis

Setiap input tanda vital di IGD (dan Rawat Inap) secara otomatis menghitung EWS sesuai kelompok usia/kondisi pasien tanpa kalkulasi manual:

1. **NEWS2 (*National Early Warning Score 2* — Pasien Dewasa $\ge 16$ Tahun):**
   * 7 Parameter: Laju Napas, **Saturasi Oksigen Skala 1** (normal) vs **Skala 2** (wajib dipilih oleh dokter bagi pasien gagal napas hiperkapnia seperti PPOK/bronkiektasis kronis — sangat krusial di RSD Sidawangi untuk menghindari hiperoksia iatrogenik!), Penggunaan Oksigen Tambahan (+2), Tekanan Darah Sistolik, Denyut Nadi, Kesadaran (ACVPU: *Alert, New Confusion, Voice, Pain, Unresponsive*), dan Suhu Tubuh.
   * **Ambang Batas & Aksi Sistem Otomatis:**
     * **Skor 0 (Hijau):** Pemantauan tiap 12 jam.
     * **Skor 1–4 (Kuning Rendah):** Pemantauan tiap 4–6 jam; notifikasi perawat penanggung jawab untuk evaluasi ulang.
     * **Skor 5–6 atau Skor 3 pada Parameter Tunggal (Kuning Tinggi/Oranye):** Pemantauan minimal tiap 1 jam; alert wajib lapor **Dokter Jaga IGD/Ruangan** ($\le 15\text{--}30$ menit) dan evaluasi terapi/diagnostik segera.
     * **Skor $\ge 7$ (Merah / Risiko Tinggi):** Pemantauan kontinyu; memicu **Alert Eskalasi Prioritas Tinggi** untuk aktivasi **Tim Respon Cepat (TRC) / Code Blue**, notifikasi DPJP, dan persiapan transfer ke Resusitasi/ICU/HCU.
2. **PEWS (*Pediatric Early Warning Score* — Anak $0\text{--}16$ Tahun):**
   * Menilai 3 komponen utama (Perilaku, Kardiovaskular termasuk CRT & warna kulit, serta Respirasi termasuk retraksi & kebutuhan O2) disesuaikan rentang usia pediatrik.
   * **Ambang Batas:** $0\text{--}2$ (Stabil, pantau per 4–8 jam), $3\text{--}4$ (Risiko Rendah, per 2–4 jam + asesmen perawat senior), $5\text{--}6$ (Risiko Sedang, per 1 jam + wajib lapor dokter jaga anak), $\ge 7$ (Risiko Tinggi, kontinyu 15–30 mnt + TRC Anak / persiapan PICU).
3. **MEOWS (*Modified Early Obstetric Warning Score* — Ibu Hamil $\ge 20$ minggu s.d. 6 minggu Nifas):**
   * Parameter disesuaikan fisiologi kehamilan: TD sistolik/diastolik (deteksi dini preeklamsia/syok perdarahan), Nadi, RR, SpO2, Suhu, Nyeri, dan Lokia/Urine Output.
   * **Ambang Batas:** Skor $0$ (Normal), $1\text{--}2$ pada 1 parameter (Kuning: evaluasi bidan 5–15 mnt & observasi per 4 jam), $\ge 3$ total atau **1 parameter Merah** (Tinggi: pantau tiap 30–60 mnt, wajib hubungi Dokter Obgyn/PONEK & aktivasi protokol kegawatan maternal).

### 2.4 Integrasi Pra-RS (SPGDT / PSC 119 / SISRUTE) & Serah Terima (SBAR)

* **Pre-Arrival Notification SPGDT / PSC 119:** Sebelum ambulans tiba, petugas IGD menerima *ticket* pra-hospital (jenis kasus, perkiraan ESI, TTV awal, foto lokasi trauma/strip EKG, status infeksius) sehingga tim resusitasi, ruang isolasi, atau tim PONEK siap sebelum pintu ambulans terbuka.
* **Integrasi SISRUTE (Masuk & Keluar):** Penerimaan rujukan dari Puskesmas/RS lain wilayah Ciayumajakuning langsung menarik data demografi, ringkasan klinis, hasil TCM/lab awal ke layar pra-triase IGD. Untuk rujukan keluar (misal memerlukan bedah saraf atau kateterisasi jantung koroner primer), RME mengirim paket resume IGD + hasil penunjang PDF ter-TTE ke SISRUTE dan mencetak surat rujukan resmi.
* **Serah Terima Terstruktur (SBAR) & Transfer Intra-RS:**
  * Perpindahan pasien dari IGD ke Rawat Inap / ICU / IBS wajib mengisi formulir **Transfer & Handover SBAR** (*Situation, Background, Assessment, Recommendation*) yang mencakup status kestabilan TTV saat berangkat, jalur IV/oksigen/drain yang terpasang, hasil kritis tertunda, serta **Tanda Tangan Elektronik Serah-Terima** oleh perawat pengirim dan perawat penerima di ruangan tujuan (SKP 2).
  * **Ringkasan Pelayanan Gawat Darurat (PMK 24/2022):** Otomatis terkompilasi saat pasien dipulangkan dari IGD (berisi triase, jam masuk-keluar, TTV, tindakan/obat IGD, diagnosis ICD-10, instruksi pulang, TTE Dokter Jaga IGD).

---

## 3. Rawat Jalan Multi-Poliklinik & Arsitektur Ekspansi >10 Tahun

### 3.1 Arsitektur *Dynamic Form-Builder* Berbasis Metadata (Kesiapan Ekspansi 2026–2036+)

Agar RSD Sidawangi dapat membuka poliklinik atau layanan subspesialisasi baru sepanjang 10+ tahun ke depan (misalnya Bedah Toraks Kardiovaskular/BTKV, Onkologi Paru, Geriatri Terpadu, Psikologi Klinis, atau Klinik Sleep Apnea) **tanpa mengubah kode inti (*core codebase*) atau merusak data lama**, modul Rawat Jalan dibangun di atas **Metadata-Driven Clinical Form Engine**:

* **Struktur Definisi Form (JSON Schema + Terminology Binding):**
  * Setiap formulir spesialisasi didefinisikan sebagai dokumen *versioned schema* (`form_template_id`, `version`, `effective_from`, `effective_to`, `specialty_code`).
  * Setiap elemen input (*field*) wajib terikat (*bound*) ke kode standar semantik (`loinc_code` atau `snomed_code` atau `openehr_archetype_path`) dan aturan validasi (tipe data, rentang normal fisiologis, wajib/opsional, *conditional visibility*).
  * **Kompatibilitas Historis 25 Tahun:** Saat dokter membuka kunjungan tahun 2027 pada tahun 2035, renderer membacakan *snapshot* versi schema yang berlaku pada 2027 sehingga tata letak dan makna klinis catatan medis tetap utuh 100%.
* **UX Split-Screen Poliklinik (3-Column Clinical Workspace):**
  * **Panel Kiri (25%):** *Patient Longitudinal Timeline* — riwayat kunjungan terdahulu, masalah aktif (*Problem List*), alergi, obat rutin (OAT/kardio/inhaler), riwayat hasil lab/TCM/spirometri/radiologi (klik 1 kali langsung buka DICOM/grafik trend tanpa pindah halaman).
  * **Panel Tengah (50%):** Area kerja SOAP aktif (Asesmen Perawat otomatis tampil di atas, diikuti Form Spesialisasi Dokter, *Clinical Diagram Annotator*, dan *Order Entry* Diagnosis/Tindakan).
  * **Panel Kanan (25%):** *Smart Order Cart & CDSS Live Panel* — e-Resep (KFA), Order Lab/Radiologi/Spirometri, *Clinical Pathway/Template Order Set*, Konsul Internal Poli, dan Rencana Kontrol/SPRI/SKDP.

### 3.2 Alur SOAP Terstruktur & Form Spesialisasi Klinis Lengkap

Sebelum masuk ke ruang dokter, perawat poli melakukan **Pengkajian Awal Rawat Jalan**: TTV (BB, TB, IMT otomatis, TD, Nadi, RR, Suhu, SpO2), Skrining Nyeri, Skrining Risiko Jatuh (*Get Up and Go* / Morse / Humpty), Skrining Gizi cepat, Skrining Psikososial/Fungsional/Hambatan Edukasi, serta Skrining Infeksius/Batuk.

Berikut spesifikasi elemen data klinis terstruktur untuk seluruh poliklinik UOBK RSD Sidawangi:

1. **Poliklinik Paru & Respirasi (Layanan Unggulan):**
   * *Anamnesis Respirasi Terstruktur:* Durasi batuk, hemoptisis (estimasi volume cc/24 jam), sesak napas skala **mMRC (0–4)**, nyeri dada pleuritik, keringat malam, penurunan BB.
   * *Paparan & Faktor Risiko:* Status merokok (**Indeks Brinkman** = jumlah batang/hari $\times$ lama tahun merokok; serta *pack-years*), paparan debu industri/biomassa/asap rokok pasif, riwayat OAT sebelumnya (kategori kambuh/putus obat/gagal), kontak erat TB.
   * *Kuesioner Penyakit Kronis:* **CAT (*COPD Assessment Test*, skor 0–40)** & klasifikasi **GOLD (A/B/E)**; **ACT (*Asthma Control Test*, skor 5–25)** & tingkat kontrol **GINA**; jumlah eksaserbasi/rawat inap setahun terakhir.
   * *Integrasi Inline:* Grafik tren hasil **Spirometri**, foto toraks/CT-Scan PACS, dan hasil **TCM/BTA/Kultur** di satu tampilan.
2. **Poliklinik Penyakit Dalam:**
   * *Evaluasi Metabolik & Organ:* Trend HbA1c, GDP/GD2PP, profil lipid, kalkulasi otomatis **eGFR (CKD-EPI)** & staging CKD (G1–G5, A1–A3), *Charlson Comorbidity Index*, status kaki diabetik (monofilamen/ABI), tiroid, reumatologi.
   * *Manajemen Komorbid TB-DM:* Alert CDSS khusus interaksi/penyesuaian target glikemik dan fungsi hati/ginjal pada pasien ko-morbiditas Tuberkulosis + Diabetes Melitus.
3. **Poliklinik Bedah Umum & Bedah Anak:**
   * *Status Lokalis Interaktif:* Kanvas anotasi anatomi tubuh dewasa dan tubuh anak/neonatus (penandaan massa, luka, ulkus, abses, hernia, kelainan kongenital seperti atresia/hirschsprung/bibir sumbing).
   * *Wajib Laterality:* Selector **Kiri / Kanan / Bilateral / Midline** (*mandatory field* pada kasus organ berpasangan demi kepatuhan **SKP 4** dan akurasi grouper **iDRG**!).
   * *Kesiapan Pra-Bedah:* Checklist skrining kelayakan operasi (skor ASA estimasi, kebutuhan lab/foto toraks/EKG pra-op, status penghentian antikoagulan, order booking jadwal IBS).
4. **Poliklinik Orthopedi:**
   * *Peta Muskuloskeletal & ROM:* Evaluasi *Look–Feel–Move*, derajat *Range of Motion* (ROM) per sendi, tes provokasi khusus, status neurovaskular distal, skor nyeri VAS/NRS, *laterality* wajib, pencatatan riwayat implan/fiksasi internal/eksternal serta kebutuhan pra-order **implan konsinyasi** ke farmasi/logistik.
5. **Poliklinik Kardiologi:**
   * *Klasifikasi Fungsional & Risiko:* Kelas fungsional **NYHA (I–IV)**, CCS angina, skor risiko kardiovaskular, evaluasi edema/JVP/ronki.
   * *Integrasi Diagnostik Jantung:* Pembacaan EKG 12-sadapan terstruktur (irama, HR, aksis, segmen ST-T, **interval PR, QRS, dan nilai QTcF** — terhubung langsung dengan pemantauan efek obat jantung maupun obat **TB-RO Bedaquiline/Moxifloxacin**!), hasil Ekokardiografi (LVEF %, TAPSE, katup, hipertensi pulmonal/cor pulmonale akibat penyakit paru kronis!), serta manajemen terapi antikoagulan (target INR).
6. **Poliklinik Anak:**
   * *Kurva Tumbuh Kembang Otomatis:* Input BB (kg), PB/TB (cm), Lingkar Kepala (cm), Lingkar Lengan Atas (LILA) otomatis terplot ke **Kurva Pertumbuhan WHO (0–5 tahun) & CDC (5–18 tahun)** dengan kalkulasi otomatis **Z-Score** (BB/U, PB/TB-U, BB/TB, IMT/U) dan alert dini *Stunting*, *Wasting*, atau Gizi Buruk.
   * *Skrining Perkembangan & Imunisasi:* KPSP (Kuesioner Pra Skrining Perkembangan), riwayat imunisasi dasar & lanjutan (sinkronisasi antigen & lot ke SATUSEHAT Imunisasi), kalkulator **dosis obat pediatrik otomatis berbasis BB (mg/kgBB/hari)**.
7. **Poliklinik Obgyn (Kebidanan & Kandungan):**
   * *Kartu Ibu / ANC Terpadu:* Paritas (**G-P-A** + riwayat SC/komplikasi), HPHT, kalkulator otomatis **HPL & Usia Gestasi (minggu+hari)**, TFU (cm), Leopold I–IV, DJJ (dpm), indeks risiko **Skor Poedji Rochjati** (alert hijau/kuning/merah untuk rujukan terencana persalinan PONEK), riwayat pemeriksaan Triple Eliminasi (HIV, Sifilis, Hepatitis B), dan integrasi gambar USG Obstetri/Ginekologi dari PACS.
8. **Poliklinik Gigi & Mulut:**
   * ***Odontogram Digital Interaktif* (Standar WHO & FDI Two-Digit System):**
     * Mendukung penomoran 2 digit lengkap: Gigi Permanen (**11–18, 21–28, 31–38, 41–48**) dan Gigi Sulung (**51–55, 61–65, 71–75, 81–85**).
     * Klik per gigi atau per permukaan spesifik (**Mesial, Distal, Oklusal/Insisal, Bukal/Labial, Lingual/Palatal**) dengan simbol warna baku (karies, tambalan amalgam/komposit/GIC, mahkota, sisa akar/radix, *missing*, impaksi, implan, perawatan saluran akar).
     * Membedakan **Status Awal (*Existing*)**, **Rencana Perawatan (*Treatment Plan*)**, dan **Tindakan Selesai**, menghitung indeks **DMF-T / def-t** otomatis, menyimpan riwayat perubahan (*forensic/DVI-grade audit trail*), serta memetakan tiap elemen gigi ke **FHIR Observation SATUSEHAT**.
9. **Poliklinik Mata, THT-KL, Saraf & Psikiatri (Integrasi Multidisiplin & Toksisitas TB-RO):**
   * **Poli Mata:** Tajam penglihatan (*Visus* Snellen/LogMAR koreksi dan tanpa koreksi), Tekanan Intraokular (TIO), pemeriksaan **Buta Warna Ishihara** dan tes lapang pandang/kontras — terhubung langsung sebagai rujukan wajib evaluasi **neuritis optik akibat Linezolid atau Etambutol** pada pasien TB/TB-RO!
   * **Poli THT-KL:** Temuan otoskopi, rinoskopi, laringoskopi/endoskopi THT, serta form & grafik **Audiometri Nada Murni** (ambang dengar telinga kanan/kiri 250–8000 Hz) untuk pemantauan dini ototoksisitas obat injeksi TB-RO.
   * **Poli Saraf (Neurologi):** GCS, pemeriksaan 12 nervus kranialis, kekuatan motorik (0–5), refleks fisiologis/patologis, **modul skrining neuropati perifer terstruktur** (skor nyeri/kebas ekstremitas untuk monitoring Linezolid/INH), serta skala stroke **NIHSS** & kemandirian **Indeks Barthel**.
   * **Poli Psikiatri / Kesehatan Jiwa:** Pemeriksaan status mental terstruktur (penampilan, afek, proses pikir, persepsi, tilikan), skrining **PHQ-9** (depresi), **GAD-7** (ansietas), evaluasi risiko bunuh diri & efek samping neuropsikiatrik obat TB-RO (misal Sikloserin), disertai penanda **Data Sensitif Khusus (`is_restricted_mental_health = true`)** sehingga catatan narasi psikoterapi tidak dapat dibuka oleh poli lain tanpa hak akses/BTG.

### 3.3 General Consent, Informed Consent Elektronik & Surat Keterangan Medis

* **General Consent & Informed Consent Elektronik (PMK 24/2022 & STARKES):**
  * Formulir digital menyediakan materi edukasi terstruktur per tindakan (risiko, manfaat, alternatif, prognosis, perkiraan biaya bila relevan) dalam Bahasa Indonesia yang mudah dipahami.
  * Penangkapan **Tanda Tangan Elektronik ganda**: Tanda tangan pasien/keluarga pemberi persetujuan (via *Signature Pad* / kanvas layar sentuh berstempel waktu + verifikasi KTP/foto) **AND** TTE tersertifikasi (BSrE) dokter pemberi penjelasan serta saksi, menghasilkan arsip permanen **PDF/A-3** yang dikunci (*immutable*) ke Object Storage WORM.
* **Resume Rawat Jalan / PRMRJ (Profil Ringkas Medis Rawat Jalan):**
  * Wajib terisi otomatis untuk pasien dengan diagnosis kompleks (penyakit kronis paru/PPOK, TB-RO, multi-morbiditas, $\ge 3$ kunjungan/poliklinik) sesuai standar Akreditasi AKP/MRMIK, meringkas diagnosis, obat aktif, alergi, dan prosedur penting lintas poli dalam satu tampilan ringkas.
* **Surat Keterangan Medis Ber-QR & TTE BSrE:**
  * Mencakup Surat Keterangan Sehat, Surat Keterangan Sakit/Istirahat, Surat Keterangan Bebas TB/Hasil Pengobatan (kebutuhan kerja/pendidikan/haji), Surat Keterangan Kematian, dan Surat Keterangan Medis lainnya.
  * Setiap surat memiliki **Kode QR unik** yang dapat dipindai oleh pihak ketiga/instansi pada halaman verifikasi publik RS (menampilkan status validitas dokumen, nama dokter penandatangan, tanggal terbit, dan hash dokumen tanpa membocorkan rincian diagnosis rahasia pasien).

---

## 4. Rawat Inap & Perawatan Intensif (ICU / HCU / Perinatologi / PICU / NICU)

### 4.1 Asesmen Awal & Ulang Multidisiplin (< 24 Jam)

* **SLA Ketat Asesmen Awal:** Segera setelah pasien di-*admit* ke bed rawat inap, sistem memulai **Timer SLA 24 Jam** untuk penyelesaian:
  * Asesmen Awal Keperawatan (target operasional $< 2$ jam sejak masuk ruangan).
  * Asesmen Awal Medis oleh DPJP/Dokter Ruangan (wajib selesai **$< 24$ jam** atau lebih cepat sesuai urgensi pasien).
  * Skrining Gizi Awal (MST/STRONGkids) dan Skrining Farmasi Awal (Rekonsiliasi Obat saat admisi).
* **Indikator Visual & Kepatuhan:** Jika mendekati jam ke-18 belum selesai, sistem menampilkan peringatan kuning di *banner* DPJP/perawat ruangan; melewati jam ke-24 memicu status **Varian KLPCM** secara otomatis.

### 4.2 Asuhan Keperawatan Terstruktur Berbasis SDKI – SLKI – SIKI (3S PPNI)

Modul Asuhan Keperawatan (*e-Askep*) dirancang **relasional murni** mengikuti buku standar PPNI agar perawat tidak menulis ulang secara manual dan data luaran pasien dapat diukur secara kuantitatif:

```
[Pengkajian S & O] ──(Auto-Suggest Algorithm)──> [Diagnosis SDKI (D.xxxx)]
                                                        │
                 ┌──────────────────────────────────────┴──────────────────────────────────────┐
                 ▼                                                                             ▼
      [Luaran SLKI (L.xxxx)]                                                        [Intervensi SIKI (I.xxxx)]
  - Kriteria Hasil & Ekspektasi                                                 - Observasi, Terapeutik,
  - Skor Awal (1-5) vs Target (1-5)                                               Edukasi, Kolaborasi
                 │                                                                             │
                 └─────────────────────────> [Care Plan per Shift & Implementasi] <────────────┘
                                                        │
                                                        ▼
                                       [Evaluasi SOAP + Update Skor SLKI]
```

* **Validasi Logika Klinis:** Master `rel_sdki_slki` dan `rel_sdki_siki` menyaring pilihan luaran dan intervensi yang relevan saja bagi diagnosis SDKI terpilih (misal pada pasien paru RSD Sidawangi: `D.0001 Bersihan Jalan Napas Tidak Efektif` atau `D.0003 Gangguan Pertukaran Gas` otomatis memunculkan `L.01001 Bersihan Jalan Napas` dan `I.01011 Manajemen Jalan Napas` / `I.01014 Pemantauan Respirasi`).
* **Smart Checkbox & Shift Carry-Over:** Perawat shift berikutnya cukup meninjau *Care Plan* aktif, mencentang tindakan yang telah dilaksanakan beserta jamnya, dan memperbarui skor SLKI (1–5) untuk melihat grafik perbaikan atau perburukan pasien.

### 4.3 Asuhan Gizi (ADIME) & Asuhan Farmasi Klinis

* **Asuhan Gizi Terstruktur (ADIME):**
  * Dipicu otomatis oleh hasil skrining **MST** (skor $\ge 2$) atau **STRONGkids** (skor $\ge 1\text{--}4$) atau diagnosis berisiko malnutrisi tinggi (TB Paru, TB-RO, PPOK berat, luka bakar, pasca-bedah mayor).
  * **A (Assessment):** Antropometri (BB, TB, LILA, IMT/status gizi), Biokimia (Albumin, Hb, GDS, Elektrolit otomatis ditarik dari LIS), Fisik Klinis, Riwayat Gizi.
  * **D (Diagnosis Gizi):** Format PES (*Problem - Etiology - Signs/Symptoms*) berbasis kamus standar IDNT.
  * **I (Intervensi):** Perhitungan kebutuhan kalori/protein/mikronutrien (misal kebutuhan tinggi kalori tinggi protein **TKTP** pasien TB-RO), edukasi gizi, dan **Diet Order Elektronik** terhubung langsung ke Instalasi Gizi.
  * **M/E (Monitoring & Evaluasi):** Terhubung dengan log sisa makanan harian dari dapur dan tren berat badan pasien selama dirawat.
* **Asuhan Farmasi Klinis (CPPT Apoteker):**
  * Formulir Pemantauan Terapi Obat (PTO), dokumentasi identifikasi **DRP (*Drug-Related Problems*)** (indikasi tanpa obat, obat tanpa indikasi, dosis subterapi/berlebih, interaksi, ADR/MESO), pemantauan *Therapeutic Drug Monitoring* / fungsi organ, dan tombol **"Kirim Rekomendasi ke DPJP"** yang tampil sebagai notifikasi di layar DPJP.

### 4.4 CPPT Terintegrasi & Alur Verifikasi DPJP

* **Unified Multidisciplinary Timeline:** Dokter (DPJP & Konsulen), Perawat, Bidan, Apoteker, Dietisien, dan Fisioterapis/Terapis Respirasi menulis pada satu aliran kronologis **CPPT (Catatan Perkembangan Pasien Terintegrasi)** dalam format **SOAP** (dengan label warna profesi berbeda agar mudah dipindai mata saat visite).
* **Immutability & Addendum (Permenkes 24/2022):** Setelah catatan CPPT disimpan dan ditandatangani (*Sign*), catatan tersebut **terkunci permanen** (`is_locked = true`). Koreksi hanya dapat dilakukan melalui tombol **"Buat Addendum/Koreksi"** yang menambahkan catatan baru tertaut ke ID catatan awal dengan alasan koreksi dan stempel waktu asli tidak tertimpa.
* **Mekanisme Verifikasi DPJP (Wajib Akreditasi PAP/MRMIK):**
  * Catatan dari PPA lain maupun instruksi dokter jaga malam berstatus `Menunggu Verifikasi DPJP`.
  * Saat visite, DPJP memiliki mode **"Review & Verifikasi CPPT Batch"** (memeriksa catatan 24 jam terakhir dan membubuhkan tanda tangan/TTE DPJP) serta fitur **TULBAKON Verification** untuk instruksi verbal/telepon darurat malam hari (batas konfirmasi maksimal **1x24 jam**).

### 4.5 Grafik Terpadu TTV, EWS, Nyeri & Skoring Keselamatan Pasien

Satu dashboard grafik interaktif (*Single-Pane Vital & Safety Flowsheet*) menampilkan kurva waktu sinkron antara:
* **Tanda Vital & Oksigenasi:** Tekanan Darah (sistolik/diastolik/MAP), Nadi, Suhu, Laju Napas, SpO2, serta mode/aliran Oksigen (Nasal Kanul, NRM, HFNC, Ventilator) dan parameter **NEWS2 / PEWS / MEOWS** di bawahnya agar korelasi demam/hipoksia dengan terapi langsung terlihat.
* **Skala Nyeri Teradaptasi Usia & Kondisi:**
  * Dewasa sadar: **NRS / VAS (0–10)**.
  * Anak 3–8 tahun / sulit bicara: **Wong-Baker FACES**.
  * Anak $< 3$ tahun / non-verbal: **FLACC** (*Face, Legs, Activity, Cry, Consolability*).
  * Neonatus: **NIPS** (*Neonatal Infant Pain Scale*).
  * Pasien kritis tersedasi/terintubasi di ICU: **CPOT** (*Critical-Care Pain Observation Tool*).
  * *Re-assessment timer:* Jika nyeri $\ge 4$ dan diberikan analgesik, sistem otomatis mengingatkan perawat melakukan asesmen ulang nyeri dalam 30–60 menit (sesuai rute obat).
* **Risiko Jatuh (SKP 6):**
  * **Morse Fall Scale (Dewasa):** 6 parameter (riwayat jatuh, diagnosis sekunder, alat bantu jalan, terpasang IV/heparin lock, gaya berjalan, status mental). Skor: $0\text{--}24$ Rendah, $25\text{--}44$ Sedang, **$\ge 45$ Tinggi** (otomatis memicu order cetak gelang/stiker kuning & checklist intervensi pencegahan jatuh per shift!).
  * **Humpty Dumpty Scale (Anak):** 7 parameter (usia, gender, diagnosis, gangguan kognitif, faktor lingkungan, respons pembedahan/sedasi, medikasi). Skor: $7\text{--}11$ Rendah, **$\ge 12$ Tinggi**.
* **Risiko Luka Tekan (*Pressure Injury*):**
  * **Braden Scale:** 6 sub-skala (persepsi sensorik, kelembapan, aktivitas, mobilitas, nutrisi, gesekan/pergeseran; skor total 6–23). Jika skor $\le 14$ (sedang-berat), sistem otomatis menyisipkan jadwal *turning/alih baring* tiap 2 jam ke *Care Plan* SIKI perawat.

### 4.6 ICU / HCU / Perinatologi / PICU / NICU Flowsheet

Modul perawatan intensif dirancang sebagai **24-Hour High-Density Electronic Flowsheet** yang menerima aliran otomatis (*auto-charting*) dari alat samping tempat tidur melalui gateway IoMT (IEEE 11073 SDC / HL7 v2) dengan prinsip *Nurse Validate-and-Sign* per jam:

* **Panel Hemodinamik & Monitor:** HR, Irama EKG, BP non-invasif & *Arterial Line* (IBP/MAP), CVP, SpO2, EtCO2, Suhu inti.
* **Panel Respirasi & Ventilator Settings (Kritis untuk RS Paru):**
  * Mode ventilasi (VC-AC, PC-AC, SIMV, PSV, CPAP, BiPAP/NIV, HFNC), **FiO2 (%)**, **PEEP ($\text{cmH}_2\text{O}$)**, Tidal Volume (set vs aktual ml & ml/kgBB ideal), Minute Ventilation, Peak Inspiratory Pressure ($P_{\text{peak}}$), Plateau Pressure ($P_{\text{plat}}$), Driving Pressure, Rasio I:E.
  * Terintegrasi dengan hasil **Analisa Gas Darah (AGD)** dari LIS untuk menghitung otomatis **Rasio $\text{PaO}_2/\text{FiO}_2$ (P/F Ratio)** sebagai skrining keparahan ARDS.
  * **VAP (*Ventilator-Associated Pneumonia*) Prevention Bundle Checklist** harian: elevasi kepala 30–45°, *oral hygiene* klorheksidin, *daily sedation vacation*, *spontaneous breathing trial* (SBT), profilaksis ulkus stres & DVT.
* **Panel *Fluid Balance* Kumulatif (Input–Output Otomatis):**
  * **Input:** Cairan infus utama, *syringe pump* (titrasi), obat bolus IV, produk darah, nutrisi enteral/parenteral.
  * **Output:** *Urine Output* (otomatis dihitung dalam **$\text{ml/kgBB/jam}$**; alert kuning/merah bila oliguria $< 0,5\text{ ml/kgBB/jam}$ selama 2 jam berturut-turut), output NGT, muntah, feses cair, serta **Output Drain WSD (*Water Seal Drainage*)** (volume cc, warna serosa/hemoragik/purulen, ada tidaknya *undulasi* & *air leak/bubble* — fitur vital bagi pasien paru dengan pneumotoraks, efusi pleura masif, atau pasca-torakotomi!), ditambah estimasi IWL (*Insensible Water Loss*).
  * Ringkasan otomatis per jam, per shift (8 jam), per 24 jam, dan **Balance Kumulatif sejak masuk ICU**.
* **Panel *Infusion & Titration Calculator*:** Kalkulasi otomatis laju pompa ($\text{ml/jam} \leftrightarrow \text{mcg/kgBB/menit}$) untuk Norepinefrin, Epinefrin, Dopamin, Dobutamin, Midazolam, Fentanil, Propofol, maupun *sliding scale* Insulin IV — mewajibkan verifikasi ganda (*Double-Check*) setiap perubahan dosis titrasi.
* **Sub-Modul Perinatologi / NICU:** Kalkulator **Ballard Score** maturitas gestasi, **APGAR Score** (menit ke-1, 5, 10), kurva pertumbuhan prematur **Fenton**, manajemen suhu inkubator/warmer, log **Fototerapi** (jam mulai/selesai, jenis lampu, proteksi mata, kadar bilirubin), dan pencatatan **ASI Perah / Bank ASI Internal** dengan barcode identifikasi ibu-bayi.

### 4.7 Clinical Pathway Elektronik & Discharge Planning / Resume Medis Pulang

* **Clinical Pathway (CP) Elektronik dengan Pelacakan Varian:**
  * Paket CP pra-konfigurasi untuk kasus bervolume & berbiaya tinggi di RSD Sidawangi: *TB Paru dengan Komplikasi, TB-RO Rawat Inap Awal, Pneumonia Komunitas (CAP), PPOK Eksaserbasi Akut, Efusi Pleura/Pneumotoraks (WSD), Demam Berdarah Dengue, Apendisitis Akut, Sectio Caesarea, Fraktur Ekstremitas*.
  * Tampilan matriks Hari-1 s.d. Hari-$N$ mencakup asesmen, pemeriksaan penunjang, terapi/obat, nutrisi, edukasi, dan target LOS.
  * Jika dokter menambah pemeriksaan atau obat di luar CP, atau LOS melewati target hari ke-$N$, sistem otomatis memunculkan dialog ringkas pencatatan **Varian CP** (kategori: *Kondisi Klinis Pasien / Komplikasi*, *Keputusan Klinis/Keluarga*, atau *Keterlambatan Sistem/Penunjang*).
  * Terhubung langsung ke panel estimasi tarif **iDRG** vs tagihan berjalan (*Real-Time Cost Control*) dan otomatis menghasilkan angka **INM Kepatuhan terhadap Clinical Pathway**.
* **Discharge Planning Terstruktur:**
  * Dimulai sejak 24–48 jam pertama rawat inap melalui *Screening Kriteria Pasien Kompleks* (lansia hidup sendiri, ketergantungan alat seperti **konsentrator oksigen/tabung O2 rumah/nebulizer**, perawatan luka/WSD, terapi OAT jangka panjang).
  * Menghasilkan checklist edukasi pasien/keluarga multidisiplin dan surat koordinasi rujuk balik/pendampingan ke Puskesmas atau Klinik Pagoda sebelum hari kepulangan.
* **Resume Medis Pulang Otomatis (Wajib PMK 24/2022 & Klaim iDRG):**
  * Sistem melakukan *auto-populate* seluruh isi wajib: Identitas pasien, tanggal masuk & keluar, cara masuk/ruang rawat, ringkasan anamnesis & temuan fisik saat masuk, hasil penunjang bermakna (Lab kritis, TCM/BTA/Kultur, Radiologi, Spirometri), tindakan/prosedur selama dirawat (terkode ICD-9-CM), terapi obat selama dirawat, **Diagnosis Utama & Sekunder/Komorbid/Komplikasi (ICD-10 + kode IM + Laterality)**, kondisi saat pulang (sembuh/membaik/pulang paksa/rujuk/meninggal), **Rekonsiliasi Obat Pulang**, serta tanggal kontrol/instruksi kedaruratan.
  * **Hard-Gate Kepulangan & Klaim:** Pasien tidak dapat diproses *final discharge* di kasir/administrasi (kecuali alur khusus PAP/meninggal dengan otorisasi) dan berkas tidak dapat masuk antrean verifikasi klaim BPJS sebelum Resume Pulang ditandatangani secara elektronik (**TTE BSrE**) oleh DPJP dan salinannya diserahkan ke pasien (cetak / Portal Pasien / SATUSEHAT).

### 4.8 *Point-of-Care CDI UX*, *Automated Severity/Complexity Evidence Capture* & *Smart Resume Medis*

Untuk menjamin kelengkapan klinis yang mendasari **INA-CBG Severity Level (I–III)** dan **iDRG Complexity Level (CL 0–4)** tanpa memicu *alert fatigue* maupun praktik terlarang *leading query* (PMK No. 16 Tahun 2019), RME mengintegrasikan mesin **Clinical Documentation Integrity (CDI) Berbasis Bukti Primer** langsung di titik pelayanan dokter:

#### 1. Prinsip Desain Anti-Alert-Fatigue & Anti-Leading-Query
* **Nol Pengarahan Tarif (*Zero Financial Prompting*):** Antarmuka RME klinisi **tidak pernah** menampilkan kalimat ajakan bernuansa finansial atau *upcoding* (seperti *"Tambahkan kode X agar klaim naik"*). Sistem hanya memaparkan **fakta klinis objektif** yang tercatat pada penunjang/flowsheet namun belum terangkum pada daftar diagnosis atau prosedur DPJP.
* **Penampilan Kontekstual 2-Tahap:** Selama pasien dirawat (H+1/H+3/H+5), sinyal perbedaan fakta muncul senyap sebagai **Panel *Clinical Evidence Chips*** di sisi kanan layar SOAP/CPPT (*Tier 3 Informational* — tanpa pop-up pemblokir!). Barulah pada saat finalisasi pulang, aturan penjaga mutu (*Unspecified-Code Guard*) beroperasi sebagai *Tier 2 Soft-Stop* yang dapat diselesaikan dalam hitungan detik.

#### 2. Mekanisme Penarikan Otomatis Fakta Penentu Grouper dari Data Primer RME

| Kondisi Klinis & Kode Terkait | Sumber Data Primer di RME | Logika Ekstraksi & Validasi Otomatis | Dampak Koding Sah (INA-CBG & iDRG) |
| :--- | :--- | :--- | :--- |
| **Gagal Napas (`J96.0` Akut / `J96.1` Kronis / `J96.9`)** | Hasil **AGD (LIS)** + **Flowsheet Terapi O2 / ICU / IGD** | Menarik otomatis nilai **$\text{PaO}_2 < 60\text{ mmHg}$**, rasio $\text{PaO}_2/\text{FiO}_2 \le 300$, atau **$\text{PaCO}_2 > 45\text{--}50\text{ mmHg}$ dengan $\text{pH} < 7,35$** yang berpasangan dengan pemberian terapi oksigen lanjut (NRM/HFNC/NIV/Ventilator). | Menampilkan *Evidence Chip* AGD + O2 agar DPJP mengonfirmasi kegagalan napas akut/kronis sebagai komplikasi berat (pemicu sah Severity III / CL 3–4). |
| **Ventilator Invasif (`96.71` vs `96.72`) & HFNC/NIV (`93.90` / `93.96`)** | **ICU / IGD / IBS Flowsheet** (`intubation_at`, mode ventilator per jam, `extubation_at`) | **Ventilator Cumulative Timer** menghitung durasi mekanik invasif kontinu detik-demi-detik (terpisah dari mode CPAP/BiPAP masker **`93.90`** maupun oksigenasi HFNC **`93.96`**). Pada jam ke-90 muncul tanda proyeksi; melewati **$\ge 96$ jam kontinu** otomatis mengunci bukti jam untuk **`96.72`** (vs **`96.71`** $< 96$ jam). | Mencegah kesalahan hitung manual antara $< 96$ jam vs $\ge 96$ jam dan melampirkan tabel log ventilator per jam ke berkas klaim. |
| **Sepsis & Syok Septik (`A41.9` / Spesifik `A40–A41`, `R57.2`)** | TTV/Lab (**Kalkulator qSOFA & SOFA**) + **Kultur Darah (LIS)** + **e-MAR (Antibiotik / Vasopresor)** | Mengevaluasi skor **qSOFA ($\ge 2$)** dan **SOFA ($\ge 2$)** secara otomatis dari $\text{PaO}_2/\text{FiO}_2$, Trombosit, Bilirubin, MAP/Norepinefrin, GCS, Kreatinin yang disertai order kultur & pemberian antibiotik spektrum luas di e-MAR. Jika kultur darah positif kuman spesifik atau infus vasopresor aktif, sistem menautkan bukti untuk **`R57.2`** dan kode kuman spesifik. | Mencegah *overcoding* sepsis tanpa disfungsi organ sekaligus mencegah *undercoding* syok septik menjadi syok umum (`R57.9`). |
| **Malnutrisi (`E43` Berat, `E44.0/1` Sedang-Ringan, `E46`)** | **MST / STRONGkids** + **Asuhan Gizi ADIME** + **Albumin (LIS)** + **Order Diet TKTP / Enteral / Parenteral** | Mengagregasi skor skrining, **IMT / Z-Score antropometri**, penurunan BB, kadar albumin, dan **bukti nyata intervensi diet gizi + monitoring sisa makanan**. | Memastikan diagnosis malnutrisi pasien TB-RO/PPOK/kanker memiliki 4 pilar bukti ADIME lengkap sehingga tidak terkena koreksi/pending verifikator. |
| **Efusi Pleura Ganas vs Non-Ganas & Tindakan Pleura (`C78.2` vs `J90` / `A15.6` + `34.91` / `34.04`)** | **Radiologi PACS** + **Laporan Torakosentesis (`34.91`) / WSD (`34.04`)** + **Patologi Anatomi (Sitologi) / Mikrobiologi (TCM/ADA)** | Menautkan foto/CT efusi pleura dengan laporan prosedur punksi/WSD + catatan drain WSD ICU/bangsal. Apabila hasil **PA Sitologi cairan pleura positif sel ganas**, sistem menautkan hasil PA ke klarifikasi **`C78.2`**; bila bukti **TCM/histologi TB pleura positif**, mengarahkan ke **`A15.6`**. | Menghindari pemakaian kode generik `J90` atau `A16.9` saat bukti ganas (`C78.2`) atau TB terkonfirmasi (`A15.6`) sudah ada di LIS/PA. |
| **Penegakan *Laterality* (Kiri / Kanan / Bilateral)** | **Form Poli Spesialis + Site Marking IBS + Laporan Radiologi** | Mengunci atribut `laterality` terstruktur sejak pengkajian awal dan sinkronisasi otomatis ke kode tindakan maupun diagnosis. | Memenuhi prasyarat wajib **kode *Indonesia Modification* (IM) iDRG** dan keselamatan **SKP 4**. |
| **Anemia & Tata Laksana Terukur (`D64.9` vs `D50.x` / `D62` / `D63.8`)** | **Hb, MCV/MCH, Feritin/SI (LIS)** + **Transfusi PRC BDRS (BCMA Darah)** + **e-MAR Besi IV / Eritropoietin** | Hanya mengangkat *Evidence Chip* anemia apabila nilai Hb turun bermakna **DAN** disertai bukti tata laksana aktif (transfusi PRC, preparat besi IV/oral, atau eritropoietin); menyarankan penajaman jenis anemia sesuai indeks eritrosit/etiologi klinis. | Menghindari pencantuman diagnosis anemia tanpa terapi (risiko audit) sekaligus memfasilitasi pengodean anemia spesifik yang akurat. |

#### 3. Desain *Smart Resume Medis* (Target Penyelesaian DPJP $< 2$ Menit)
Untuk menghapus beban ketik berulang DPJP saat pasien pulang tanpa mengorbankan akurasi koding INA-CBG/iDRG:
* ***Single-Screen Pre-Populated Draft*:** Begitu tombol *"Buat Resume Pulang"* ditekan, sistem telah mengisi $> 85\%$ kolom dari RME (kronologi masuk, ringkasan fisik, hasil kritis AGD/TCM/PA/Radiologi bermakna, kalkulasi jam ventilator/tindakan IBS/WSD, serta tabel **Rekonsiliasi Obat Pulang**).
* ***Structured Causal Linkage* (Penautan Hubungan Sebab-Akibat Klinis):** DPJP cukup mengklik atau menarik tautan kausal antara **Kondisi Primer $\rightarrow$ Komplikasi/Manifestasi Sekunder $\rightarrow$ Prosedur Penunjang** (contoh: *Pneumonia K. pneumoniae (`J15.0`) $\rightarrow$ menimbulkan Gagal Napas Akut (`J96.0`) $\rightarrow$ ditangani Ventilator Invasif $\ge 96$ jam (`96.72`)* atau *Efusi Pleura Masif (`C78.2`) $\rightarrow$ ditangani WSD (`34.04`)*), sehingga kalimat narasi resume terbentuk alami dan urutan Diagnosis Utama vs Sekunder mengikuti aturan morbiditas ICD-10 (MB1–MB5) tanpa ambiguitas.
* ***Unspecified-Code Guard* (Penjaga Spesifisitas Kode):** Sebelum tombol TTE aktif, mesin aturan deterministik memeriksa apakah terdapat kode umum yang sebenarnya sudah memiliki bukti spesifik di RME:
  * **`J18.9`** (*Pneumonia, unspecified*) $\rightarrow$ memunculkan daftar 1-klik organisme dari hasil kultur LIS atau pneumonia aspirasi/komunitas terkait.
  * **`A16.9`** (*TB paru tanpa konfirmasi bakteriologis/histologis*) $\rightarrow$ **Soft-Stop blokir** jika hasil **TCM GeneXpert / BTA / Kultur / PA** positif sudah terbit di LIS (arahkan 1-klik ke **`A15.0`–`A15.9`**).
  * **`D64.9`** (*Anemia, unspecified*) $\rightarrow$ menawarkan pilihan 1-klik berdasarkan data MCV/Feritin, perdarahan akut (`D62`), atau penyakit kronis/keganasan (`D63.x`).
  * **`R57.9`** (*Shock, unspecified*) $\rightarrow$ mengarahkan konfirmasi **`R57.2`** (Syok Septik), **`R57.0`** (Kardiogenik), atau **`R57.1`** (Hipovolemik) sesuai temuan flowsheet/echo/kultur.
* **Alur Eksekusi $< 2$ Menit:** (1) Review draf otomatis + *Evidence Chips* ($\sim 45$ detik) $\rightarrow$ (2) Verifikasi *Causal Linkage* & selesaikan *Unspecified-Code Guard* ($\sim 45$ detik) $\rightarrow$ (3) Konfirmasi instruksi kontrol/obat pulang & **1-klik TTE BSrE** ($\sim 20$ detik) $\rightarrow$ otomatis menerbitkan **PDF/A-3** Resume Pulang ke Pasien, Portal, SATUSEHAT, dan gerbang *Smart e-Claim*.

---

## 5. Instalasi Bedah Sentral (IBS), Anestesi & Kebidanan (VK)

### 5.1 Instalasi Bedah Sentral (IBS) & Anestesi

Modul IBS menangani pembedahan umum, bedah anak, orthopedi, kebidanan (SC/kuretase), maupun tindakan bedah toraks/paru (torakotomi, dekortikasi, biopsi pleura/paru, pemasangan WSD kompleks) dengan kendali keselamatan pasien tingkat tertinggi (**SKP 4**):

* **Penjadwalan Kamar Operasi (*OR Scheduling Board*):**
  * Membedakan antrean **Elektif** (pengajuan dari poli/bangsal H-1) vs **Cito / Emergensi** (langsung dari IGD/VK/ICU; untuk SC Emergensi otomatis memicu timer SLA **$\le 30$ menit**).
  * Validasi pra-booking otomatis: Cek ketersediaan ruang OK (termasuk **OK Bertekanan Negatif / Protokol Airborne** apabila pasien terkonfirmasi TB/TB-RO aktif!), jadwal Tim Bedah & Tim Anestesi, ketersediaan set instrumen **CSSD**, kepastian stok **BDRS (kantong darah)**, dan status kedatangan **implan konsinyasi** (khususnya kasus Orthopedi/Bedah).
  * Setiap perubahan jadwal/pembatalan operasi elektif wajib mengisi alasan terstruktur untuk pelaporan **INM Penundaan Operasi Elektif**.
* **Asesmen Pra-Anestesi & Pra-Bedah Terpadu:**
  * **Asesmen Pra-Bedah (DPJP Bedah):** Evaluasi indikasi, rencana prosedur & kode tindakan, penandaan lokasi operasi (**Site Marking Digital** pada sketsa tubuh interaktif dengan wajib pilih **Laterality: Kiri / Kanan / Bilateral / Multilevel**), serta verifikasi hasil penunjang pra-op.
  * **Asesmen Pra-Anestesi (Dokter Sp.An):** Klasifikasi status fisik **ASA (I–VI + E untuk Emergensi)**, skor jalan napas (**Mallampati I–IV**, jarak tiromental, buka mulut, mobilitas leher — sangat penting pada pasien gangguan paru kronis atau pasca-TB dengan deviasi trakea!), komorbid respirasi/kardiak, rencana teknik anestesi (GA/Spinal/Epidural/Blok Saraf Perifer/MAC), dan instruksi puasa/premedikasi.
  * **Hard-Stop Sebelum Masuk OK:** Pasien tidak dapat masuk status *In-OR* apabila **Informed Consent Bedah** DAN **Informed Consent Anestesi** belum ditandatangani (pasien/wali + dokter).
* ***WHO Surgical Safety Checklist* Digital Terkunci (*Hard-Stop Gates*):**
  Sistem membagi alur kamar operasi ke dalam tiga gerbang digital berurutan yang **tidak dapat dilompati** (*sequential hard-lock*):
  1. **Fase 1 — *Sign-In* (Sebelum Induksi Anestesi):**
     * Konfirmasi identitas (minimal 2 identitas — SKP 1), lokasi, prosedur, dan *Informed Consent* (verifikasi perawat sirkuler & penata/dokter anestesi).
     * Verifikasi **Site Marking** sudah dilakukan atau tidak berlaku (*not applicable*).
     * Keamanan mesin anestesi & obat-obatan lengkap, *pulse oximeter* terpasang dan berfungsi.
     * Cek ulang riwayat **Alergi**, risiko **Jalan Napas / Aspirasi**, dan **Risiko Kehilangan Darah $> 500\text{ ml}$** ($> 7\text{ ml/kg}$ pada pasien bedah anak — memastikan 2 akses IV & ketersediaan darah BDRS).
  2. **Fase 2 — *Time-Out* (Jeda Sesaat Sebelum Insisi Kulit):**
     * Seluruh tim memperkenalkan nama dan peran masing-masing.
     * Konfirmasi verbal kolektif (Operator Bedah, Anestesi, Perawat): **Tepat Pasien, Tepat Lokasi/Sisi, Tepat Prosedur** (**SKP 4**).
     * Antisipasi kejadian kritis (Operator: durasi, estimasi perdarahan, langkah tak terduga; Anestesi: kekhawatiran spesifik kondisi paru/jantung; Perawat: sterilitas indikator CSSD & kesiapan alat).
     * Validasi **Antibiotik Profilaksis** sudah diberikan dalam **$\le 60$ menit sebelum insisi** (integrasi langsung dengan e-MAR untuk audit PPRA & pencegahan Infeksi Daerah Operasi/IDO!).
     * Validasi penayangan hasil **Radiologi / CT-Scan / Rontgen** yang relevan di monitor PACS ruang OK.
  3. **Fase 3 — *Sign-Out* (Sebelum Pasien Meninggalkan Kamar Operasi):**
     * Konfirmasi nama tindakan aktual yang dikerjakan (menyesuaikan jika ada perluasan prosedur).
     * ***Hard-Stop* Penghitungan Kassa, Jarum & Instrumen:** Sistem menampilkan jumlah awal vs tambah vs akhir (kassa, jarum bedah, instrumen tajam). Apabila **hitungan belum 100% cocok**, sistem **mengunci penutupan laporan operasi** dan memaksa protokol pencarian/foto rontgen intra-op serta pencatatan insiden apabila ditemukan selisih.
     * Verifikasi pelabelan **spesimen Patologi Anatomi (PA)** atau kultur mikrobiologi (2 identitas pasien + lokasi jaringan).
     * Catatan masalah/malfungsi alat (otomatis menerbitkan *work order* ke IPSRS/CSSD) dan rencana kunci pemulihan pasca-operasi.
* **Laporan Operasi & Grafik Anestesi Intra-Operatif:**
  * **Grafik Anestesi Digital:** Pencatatan tiap 5 menit (atau *auto-capture* dari monitor anestesi/ventilator OK) untuk TD, Nadi, SpO2, EtCO2, gas inhalasi (Sevofluran/Isofluran/Desfluran), obat induksi/pelumpuh otot/analgetik, keseimbangan cairan, jumlah perdarahan, dan komplikasi intra-operatif.
  * **Laporan Operasi Terstruktur:** Jam mulai-selesai anestesi, jam insisi-tutup luka, diagnosis pra & pasca-bedah, prosedur ICD-9-CM, rincian temuan bedah, **barcode/lot/serial number implan** yang terpasang (langsung terikat ke pasien & penagihan/recall tracking), instruksi pasca-bedah, dan **TTE BSrE Operator**.
* **Ruang Pemulihan (*Post-Anesthesia Care Unit* / PACU):**
  Pemantauan berkala hingga pasien memenuhi kriteria skor keluar ke ruang rawat inap atau ICU:
  * **Skor Aldrete** *(Dewasa pasca-anestesi umum)*: 5 parameter (Aktivitas Motorik, Respirasi, Sirkulasi/TD, Kesadaran, Warna Kulit/Oksigenasi; skor 0–2 per item). **Syarat keluar ke bangsal: Total Skor $\ge 8$** (atau $\ge 9\text{--}10$ sesuai kebijakan klinis RS tanpa nilai 0 pada item kritis).
  * **Skor Steward** *(Anak/Pediatrik)*: 3 parameter (Kesadaran, Pernapasan, Motorik; skor 0–2 per item). **Syarat keluar: Total Skor $\ge 5$**.
  * **Skor Bromage** *(Pasien Anestesi Regional / Spinal / Epidural)*: Skala blok motorik tungkai $0$ (gerakan penuh) s.d. $3$ (blok total). **Syarat keluar: Skor $\le 2$** (ideal menuju $0\text{--}1$).
  * Transfer dari PACU ke bangsal/ICU wajib menutup serah terima **SBAR** pasca-bedah dengan tanda tangan perawat OK dan perawat ruangan.

### 5.2 Kebidanan (VK Bersalin, Nifas) & PONEK / Perinatologi

Mendukung layanan obstetri komprehensif dan rujukan kegawatdaruratan maternal-neonatal (PONEK 24 jam):

* **Partograf Digital Berbasis *WHO Labour Care Guide* (LCG):**
  Mengadopsi standar terbaru WHO yang menggantikan *modified WHO partograph* lama, menekankan *women-centred care* dan deteksi dini klinis individual:
  * **Fase Aktif Dimulai pada Pembukaan Serviks $5\text{ cm}$** (bukan $4\text{ cm}$), dengan pemantauan fase laten tetap terekam rapi sebelum $5\text{ cm}$.
  * **7 Bagian LCG Terstruktur dalam 1 Kanvas Kronologis:**
    1. *Identitas & Faktor Risiko Masuk VK* (paritas, onset persalinan, pecah ketuban, status risiko TB/HIV/Preeklamsia).
    2. *Supportive Care:* Pendamping persalinan (Ada/Tidak), manajemen nyeri, posisi/mobilisasi ibu, asupan cairan/nutrisi oral.
    3. *Care of the Baby (Janin):* DJJ *baseline* (alert otomatis $< 110$ atau $> 160\text{ dpm}$), variasi/deselerasi, cairan ketuban (jernih, mekonium, darah), molase tulang kepala (0, +, ++, +++), posisi presentasi/caput.
    4. *Care of the Woman (Ibu):* Nadi, TD (alert hipertensi $\ge 140/90$ atau $\ge 160/110$), Suhu, Volume Urine, Proteinuria/Aseton.
    5. *Labour Progress:* Frekuensi & durasi kontraksi per 10 menit, kemajuan pembukaan serviks (jam-ke-jam dibandingkan **referensi durasi maksimum per cm dari WHO LCG**, memicu *Action Trigger* bila melewati ambang batas waktu tanpa progresi kaku $1\text{ cm/jam}$), dan penurunan kepala (*station* / perlimaan).
    6. *Medication:* Dosis titrasi Oksitosin (tetes/menit atau mIU/mnt), cairan IV, antihipertensi, $\text{MgSO}_4$.
    7. *Shared Decision-Making:* Evaluasi setiap penilaian dan rencana tindakan (lanjut observasi, augmentasi, atau alih SC Emergensi).
* **Alur PONEK Terpadu & Waktu Tanggap SC Emergensi:**
  * Tombol **"Aktivasi Kode PONEK / SC Emergensi"** langsung memulai **Timer INM Waktu Tanggap SC Emergensi (Target $\le 30$ menit)** dari saat keputusan operasi ditetapkan dokter Obgyn hingga insisi di ruang OK PONEK/IBS, memancarkan notifikasi simultan ke Tim OK, Anestesi, Perinatologi/Dokter Anak, dan BDRS.
  * Protokol terstruktur **Perdarahan Pascasalin (HPP)** (estimasi perdarahan terukur, aktivasi paket obat uterotonika & asam traneksamat, tata laksana atonia/retensio/robekan), **Preeklamsia Berat / Eklampsia** (protokol *loading & maintenance* $\text{MgSO}_4$ + pemantauan refleks patela, RR, dan produksi urine!), serta **Resusitasi Neonatus** (waktu lahir presisi, APGAR 1/5/10 menit, IMD, Vit K1, salep mata, Hb0, penimbangan & antropometri).
  * **Keamanan Identifikasi Ibu–Bayi (SKP 1 & Anti-Tukar/Penculikan Bayi):** Setiap kelahiran langsung menghasilkan *pair-link* `mother_patient_uuid` $\leftrightarrow$ `baby_patient_uuid`, cetak sepasang gelang pengenal ibu-bayi dengan nomor registrasi pasangan yang identik, pencatatan sidik telapak kaki/foto digital bayi, serta verifikasi pemindaian ganda saat rawat gabung (*rooming-in*) maupun pemulangan bayi.

---

## 6. Farmasi Klinis & *Closed-Loop Medication Management* (Syarat Mutlak HIMSS EMRAM Stage 7)

Untuk mencapai dan mempertahankan **HIMSS EMRAM Stage 7**, sistem manajemen obat harus menutup seluruh celah kesalahan antara peresepan hingga pemberian obat di samping tempat tidur pasien (*bedside*) dengan target enterprise: **$\ge 90\%$ CPOE** dan **$\ge 95\%$ kepatuhan BCMA (*Closed-Loop Medication Administration*)**.

```
[1. CPOE + CDSS 3-Tier] ──> [2. Telaah Resep 7 Benar] ──> [3. UDD/ODD + Label DataMatrix FEFO]
          ▲                                                                  │
          │ (Koreksi/Stop/MESO)                                              ▼
[5. e-MAR + Analitik Mutu/KFT] <── [4. BCMA Bedside: Scan Gelang + Scan Obat (+ Double-Check High-Alert)]
```

### 6.1 CPOE & e-Resep Terstruktur (Kamus Farmasi & Alkes / KFA)

Seluruh obat dan BMHP dalam master farmasi wajib terikat kode **KFA Kemenkes**, kode kelas terapi **ATC**, kategori **Fornas / Formularium RS**, kelompok **AWaRe (PPRA)**, dan atribut risiko (*High-Alert, LASA, Narkotika/Psikotropika, Sitostatika, OAT TB-RO*).

* **Jenis Peresepan Digital yang Didukung:**
  * **Non-Racikan:** Pemilihan dosis terstruktur (kekuatan sediaan, dosis per pemberian, rute, frekuensi, durasi/jumlah, aturan pakai sebelum/sesudah makan, PRN dengan indikasi jelas & batas maks harian).
  * **Racikan (Puyer / Kapsul / Salep / Sirup Campur):** Kalkulator formula otomatis (input dosis per bungkus $\times$ jumlah bungkus atau total kebutuhan zat aktif $\rightarrow$ konversi otomatis jumlah tablet/vial utuh dari master KFA untuk pemotongan stok akurat + tambahan *excipient*/pengemas).
  * **Resep Kronis / PRB (Program Rujuk Balik) & Resep Pulang:** Mendukung skema pemisahan klaim obat 7 hari vs 23 hari kronis JKN (terhubung ke Apotek Online BPJS) dan sinkronisasi otomatis ke daftar **Rekonsiliasi Obat Pulang**.
  * **Protokol Khusus OAT TB-RO / TB-MDR:** *Order Set* otomatis berdasarkan regimen terpilih (**BPaLM / BPaL / Jangka Pendek / Individual**) dan **Berat Badan terkini pasien** sehingga tidak terjadi kesalahan perhitungan dosis tablet Bedaquiline/Pretomanid/Linezolid/Moxifloxacin/Levofloxacin/Clofazimine/Sikloserin.
  * **Obat *High-Alert* & LASA (*Look Alike, Sound Alike*):**
    * Obat **LASA** ditampilkan di seluruh layar CPOE, farmasi, dan e-MAR menggunakan metode ***Tall Man Lettering*** (contoh: `DOPamine` vs `DOBUTamine`, `epINEPHrine` vs `ePHEDrine`, `ceFAZolin` vs `cefTAZidime`) disertai penanda warna/ikon LASA.
    * Obat ***High-Alert*** (elektrolit konsentrat seperti KCl $\ge 2\text{ mEq/ml}$, $\text{NaCl } 3\%$, $\text{MgSO}_4 \ge 50\%$, Insulin, Heparin/Antikoagulan, Narkotika IV, Sitostatika) ditandai badge merah mencolok, mewajibkan indikasi eksplisit pada CPOE dan memicu aturan *Independent Double-Check* saat verifikasi maupun pemberian.
  * **Narkotika, Psikotropika & Prekursor:** Wajib verifikasi **SIP aktif dokter** dan **TTE**, pembatasan jumlah per resep sesuai kebijakan RS, serta alur **Pemulihan Ampul Kosong (*Empty Ampoule Recovery*)** dan **Rekonsiliasi Selisih Stok Narkotika $\le 24$ Jam** (syarat ketat audit Stage 7).
  * **Sitostatika / Onkologi Paru (Kesiapan 10 Tahun):** Peresepan berbasis Luas Permukaan Tubuh (**BSA / Mosteller** atau AUC Calvert untuk Karboplatin), verifikasi protokol siklus kemoterapi oleh dokter konsulen + apoteker onkologi, dan pencatatan penyiapan di ruang *cleanroom* BSC.

### 6.2 *Clinical Decision Support System* (CDSS) Aktif Anti-Alert-Fatigue

CDSS berjalan *real-time* saat dokter mengetik e-Resep (dan diulang saat telaah apoteker), terbagi dalam 3 tingkat ketegasan agar dokter tidak mengalami kebosanan peringatan (*alert fatigue*):

| Domain Pemeriksaan CDSS | Contoh Kondisi Pemicu di RSD Sidawangi | Tier & Aksi Sistem |
| :--- | :--- | :--- |
| **Alergi Obat & Reaksi Silang** | Peresepan amoksisilin pada pasien tercatat alergi penisilin berat/anafilaksis (termasuk pengecekan silang kelas beta-laktam). | **Tier 1 (Hard-Stop)** untuk riwayat anafilaksis/SJS; **Tier 2 (Soft-Stop)** untuk alergi ringan/intoleransi. |
| **Interaksi Obat–Obat Kritis** | Peresepan kombinasi penginduksi kuat CYP3A4 (misal Rifampisin) bersama **Bedaquiline**; atau kombinasi **Bedaquiline + Moxifloxacin + Clofazimine/Ondansetron/Amiodaron** yang memperpanjang **interval QTc**. | **Tier 1** untuk kontraindikasi absolut; **Tier 2** wajib alasan *override* + saran pemantauan EKG QTc berkala. |
| **Penyesuaian Fungsi Ginjal & Hati** | Order obat eliminasi ginjal (misal Levofloksasin, Etambutol, Amikasin, Vancomycin, Meropenem) saat **eGFR terkini $< 30\text{ atau } < 50\text{ ml/mnt}$**; atau order Pirazinamid/INH/Rifampisin/Pretomanid saat **SGOT/SGPT $> 3\times\text{--}5\times$ ULN** / Bilirubin naik. | **Tier 2 (Soft-Stop)** menampilkan nilai lab terbaru + saran dosis/interval penyesuaian. |
| **Duplikasi Terapi** | Dua obat berbeda dalam kelas terapi sama aktif bersamaan (misal dua NSAID sistemik, dua beta-blocker, atau dua bronkodilator SABA tanpa indikasi). | **Tier 2 (Soft-Stop)**; meminta dokter membatalkan salah satu atau memberi alasan klinis. |
| **Batas Dosis Maksimum & Pediatrik** | Dosis melebihi dosis maksimum harian dewasa atau batas **mg/kgBB** pasien anak (ditarik otomatis dari BB terkini). Dosis salah ketik $10\times$ lipat. | **Tier 1 (Hard-Stop)** untuk dosis letal ($> 2\times$ maks toksik); **Tier 2** untuk rentang kehati-hatian. |
| **Status Kehamilan / Menyusui & Geriatrik** | Peresepan obat teratogenik (misal Florokuinolon/Aminoglikosida/ACEi/Valproat) pada pasien dengan flag `is_pregnant = true` atau usia subur belum skrining. | **Tier 1 / Tier 2** sesuai kategori keamanan kehamilan. |
| **Kendali Formularium & PPRA** | Obat non-Fornas atau antibiotik kelompok **Reserve** (WHO AWaRe). | **Tier 3 (Informational)** saran ekuivalen Fornas; **Tier 2** wajib pengisian formulir justifikasi PPRA untuk *Reserve*. |

### 6.3 Telaah Resep, Telaah Obat (7 Benar) & Unit Dose Dispensing (UDD / ODD)

* **Alur Kerja Apoteker Depo Farmasi:**
  1. **Telaah Resep (Pra-Penyiapan):** Checklist digital wajib sebelum pencetakan etiket: Kejelasan tulisan/dosis elektronik, Tepat Pasien, Tepat Obat, Tepat Dosis, Tepat Rute, Tepat Waktu/Frekuensi, Tidak Ada Duplikasi, Tidak Ada Alergi/Interaksi Berbahaya. Jika ada ketidaksesuaian, apoteker menekan tombol **"Klarifikasi ke Dokter"** yang mengirim pesan terstruktur ke antrean CPOE dokter (jejak audit komunikasi TULBAKON).
  2. **Penyiapan & *Unit Dose Dispensing* (UDD / ODD):**
     * Pasien rawat inap disiapkan obat dalam kemasan **dosis tunggal per waktu pemberian (UDD)** (misal: Pagi 06.00, Siang 12.00, Sore 18.00, Malam 22.00) atau *One Daily Dose* (ODD) untuk kasus tertentu.
     * Setiap kemasan dosis tunggal dicetakkan label barcode/DataMatrix ZPL berisi: Nama Pasien + Tgl Lahir + NoRM (SKP 1), Nama Obat (*Tall Man Lettering* bila LASA), Dosis/Kekuatan, Jam Jadwal Pemberian, Nomor Batch & Tanggal Kedaluwarsa (**FEFO**), dan `medication_administration_token_id` unik + stiker merah *"HIGH-ALERT"* bila termasuk obat waspada tinggi.
  3. **Telaah Obat (Saat Penyerahan):** Verifikasi ulang kesesuaian obat siap serah terhadap resep (7 Benar) sebelum masuk keranjang pengiriman bangsal (*trolley*) atau diserahkan di loket rawat jalan (memicu **Antrol Task ID 7**).

### 6.4 *Barcode Medication Administration* (BCMA) & e-MAR Bedside

BCMA adalah jantung validasi keselamatan obat pada HIMSS EMRAM Stage 7. Perawat menggunakan tablet klinis atau perangkat genggam (*handheld PDA*) dengan pemindai barcode terintegrasi di samping tempat tidur:

1. **Langkah 1 — Verifikasi Pasien (SKP 1):** Perawat memindai barcode/QR pada **gelang identitas pasien** di tangan pasien (sistem mengunci konteks layar e-MAR tepat untuk pasien tersebut; memindai gelang pasien lain langsung memicu blokir suara & layar merah *"SALAH PASIEN"*).
2. **Langkah 2 — Verifikasi Jadwal & Obat:** Perawat memindai **barcode/DataMatrix pada kemasan UDD obat**.
3. **Langkah 3 — Mesin Validasi 7 Benar Real-Time:**
   * Apakah obat ini milik pasien tersebut? (*Salah Pasien / Salah Obat* $\rightarrow$ **Hard-Stop**).
   * Apakah dosis sesuai dengan jumlah kemasan yang dipindai? (misal order 2 tablet 500 mg untuk dosis 1000 mg $\rightarrow$ layar memberi panduan *"Pindai 2 unit atau konfirmasi dosis 1000 mg"*).
   * Apakah rute cocok? (memblokir upaya pemberian obat oral via jalur IV atau sebaliknya).
   * Apakah berada dalam **Jendela Waktu Aman** (misal $\pm 30\text{--}60$ menit dari jam jadwal e-MAR)? Jika terlalu dini $\rightarrow$ **Hard-Stop**; jika terlambat $\rightarrow$ wajib pilih alasan keterlambatan.
   * Apakah kondisi klinis prasyarat aman? (misal saat akan memindai *Digoxin* atau *Beta-Blocker* atau *Antihipertensi*, e-MAR menampilkan **Nadi / TD terakhir**; jika TD sistolik $< 90\text{ mmHg}$ atau HR $< 50\text{x/mnt}$, sistem menampilkan *Soft-Stop Alert* untuk menahan pemberian dan melapor DPJP!).
4. **Langkah 4 — *Independent Double-Check* (Obat *High-Alert* & Transfusi):**
   * Untuk obat *High-Alert* (Insulin, Antikoagulan, Elektrolit Pekat, Narkotika, Sitostatika, Titrasi Vasopresor), sistem meminta **Perawat Kedua** memindai ID Badge + memasukkan PIN/biometrik di perangkat yang sama sebagai saksi verifikasi independen sebelum status berubah menjadi *"Given"*.
5. **Langkah 5 — Dokumentasi Otomatis e-MAR & *Closed-Loop* Retur/Exception:**
   * Begitu konfirmasi klik **"Berikan"** selesai, e-MAR langsung merekam waktu nyata, pelaksana, dan nomor batch obat, sekaligus memicu pemotongan stok pasien dan auto-billing.
   * Jika pasien menolak, puasa, atau obat dihentikan DPJP (*Hold/Discontinue*), perawat memilih status *"Not Given — [Alasan]"* yang otomatis menerbitkan instruksi **Retur Obat UDD** ke depo farmasi agar tagihan pasien dibatalkan otomatis.
   * **Audit *Workaround* & *Exception*:** Bila barcode tidak terbaca/rusak atau terjadi kondisi darurat *Code Blue*, perawat dapat menggunakan fitur *Manual Override* dengan foto/alasan baku, namun setiap kejadian langsung masuk ke **Dashboard Kepatuhan BCMA Komite Mutu & KFT** agar rasio kepatuhan terjaga $\ge 95\%$.

### 6.5 Rekonsiliasi Obat, PIO & MESO

* **Rekonsiliasi Obat 3 Titik Transisi (SKP / PKPO):**
  * **Saat Admisi:** Mencatat seluruh obat yang dibawa pasien dari rumah (termasuk OAT dari Puskesmas, obat warung/herbal, inhaler) dan membandingkannya berdampingan dengan order terapi baru DPJP (*Lanjut / Sesuaikan Dosis / Stop*).
  * **Saat Transfer Antar-Ruang** (misal IGD $\rightarrow$ ICU $\rightarrow$ Bangsal Biasa): Memastikan tidak ada obat kritis yang tercecer atau terduplikasi saat alih rawat.
  * **Saat Pulang (*Discharge Medication Reconciliation*):** Membandingkan obat sebelum masuk vs obat selama rawat inap vs resep pulang agar resume pasien pulang jelas menyebutkan obat mana yang **dilanjutkan**, **diubah dosisnya**, atau **dihentikan**.
* **PIO (*Pelayanan Informasi Obat*) & Konseling:** Pencatatan digital edukasi pasien/keluarga (cara pakai alat **Inhaler MDI/DPI/Turbuhaler**, cara simpan insulin, kepatuhan minum **OAT TB-RO** dan pengenalan gejala efek samping bahaya).
* **MESO (*Monitoring Efek Samping Obat*):** Formulir terstruktur algoritme Naranjo + tingkat keparahan, dengan integrasi ganda ke **e-MESO BPOM** dan modul **MESO Aktif SITB** untuk kasus TB-RO.

---

## 7. Penunjang Medis Lengkap

### 7.1 Laboratory Information System (LIS)

Dirancang sebagai modul *end-to-end* terintegrasi penuh ke CPOE dan alat analyzer (bidirectional ASTM E1381/E1394 & HL7 v2) dengan cakupan empat sub-unit spesifik UOBK RSD Sidawangi:

* **Alur *Order-to-Result* & Rantai Pengawasan Spesimen (*Chain of Custody*):**
  1. Dokter membuat order lab di CPOE (terikat otomatis kode **LOINC** dan indikasi klinis).
  2. Perawat/flebotomis memindai gelang pasien (SKP 1), mengambil sampel, dan mencetak **label barcode ZPL tabung/pot dahak** di titik sampling (tabung berbeda per jenis pemeriksaan/antikoagulan EDTA/Sitrat/Plain/Pot Sputum TB).
  3. Tracking status presisi: `Ordered` $\rightarrow$ `Collected (jam ambil & petugas)` $\rightarrow$ `Received at Lab (jam terima & cek kelayakan sampel/hemolisis/volume dahak)` $\rightarrow$ `Processing / Alat Analyzer` $\rightarrow$ `Technical Validation (Analis/ATLM)` $\rightarrow$ `Medical Verification (Sp.PK / Sp.MK / Sp.PA)` $\rightarrow$ `Released`.
  4. **Delta Check Otomatis:** Membandingkan hasil baru dengan hasil pasien sebelumnya dalam rentang waktu tertentu (misal penurunan Hb $> 2\text{ g/dL}$ dalam 24 jam atau perubahan ekstrem kreatinin) untuk mencegah kesalahan sampel tertukar (*wrong blood in tube*).
* **Cakupan Sub-Unit Laboratorium:**
  * **Patologi Klinik:** Hematologi lengkap, Kimia Klinik (hati, ginjal, profil lipid, diabetes, elektrolit), Urinalisis, Analisa Gas Darah (AGD — terhubung ke kalkulator P/F Ratio ICU), Hemostasis, Imunoserologi (HIV, HBsAg, Sifilis, CRP, Procalcitonin).
  * **Patologi Anatomi (PA):** Sitologi cairan pleura/sputum/bilasan bronkus (*BAL Bronkoskopi*), Biopsi Aspirasi Jarum Halus (FNAB), Histopatologi jaringan operasi/biopsi bronkoskopi dengan pelacakan blok parafin, slide kaca, unggahan foto mikroskop, dan pelaporan terstandar TNM/klasifikasi keganasan paru.
  * **Mikrobiologi Klinik (Kritis untuk RS Khusus Paru):**
    * Pewarnaan BTA (skoring skala IUATLD: Negatif, Scanty, 1+, 2+, 3+), Pewarnaan Gram, Jamur/KOH.
    * **TCM / GeneXpert MTB/RIF & XDR:** Integrasi langsung ke mesin Cepheid GeneXpert dengan pelaporan diskrit (`MTB Not Detected`, `MTB Detected Very Low/Low/Medium/High`, `Rif Resistance Detected / Not Detected / Indeterminate`, serta resistensi INH/Fluorokuinolon/SLID pada cartridge XDR).
    * **Kultur & Uji Kepekaan (DST):** Media padat Lowenstein-Jensen (LJ) & media cair otomatis **BACTEC MGIT** (pelacakan inkubasi harian s.d. 42 hari), **LPA (*Line Probe Assay*) Lini 1 & Lini 2**, serta **DST fenotipik** per obat OAT (R, H, Z, E, S, Mfx, Lfx, Bdq, Lzd, Cfz, Amk) + kultur darah/sputum bakteri aerob-anaerob & antibiogram (terhubung ke Modul **PPRA**!).
  * **Bank Darah Rumah Sakit (BDRS) & *Hemovigilance*:**
    * Permintaan darah elektronik (Golongan ABO/Rh, jenis komponen PRC/TC/FFP/Cryo, jumlah kantong, indikasi klinis & Hb terakhir).
    * Pencatatan stok kantong darah (barcode **ISBT 128** / kode PMI, uji saring IMLTD, uji silang serasi/*crossmatch* mayor/minor/autocontrol).
    * **Closed-Loop Transfusion Verification (BCMA Darah):** Di samping tempat tidur, 2 petugas melakukan scan gelang pasien + scan barcode kantong darah sebelum menusuk selang transfusi; sistem merekam TTV sebelum transfusi, **15 menit pertama pasca-mulai**, per jam, dan selesai transfusi.
    * **Pelaporan Reaksi Transfusi (*Hemovigilance*):** Tombol darurat *"Hentikan & Lapor Reaksi Transfusi"* (demam, urtikaria, sesak/TRALI, hemolisis akut) otomatis menerbitkan alert ke dokter jaga, BDRS (permintaan cek ulang sisa kantong & sampel darah ulang), dan Komite Mutu (IKP).
* ***Critical Value Alert* (Nilai Kritis) dengan Read-Back & Escalation Timer:**
  * Master ambang Nilai Kritis (misal: K $< 2,8$ atau $> 6,0\text{ mEq/L}$, Na $< 120$ atau $> 160$, GDS $< 40$ atau $> 500\text{ mg/dL}$, Hb $< 6,0\text{ g/dL}$, Trombosit $< 20.000$, Troponin positif tinggi, pH AGD $< 7,20$, atau hasil **TCM MTB Rifampisin Resistan / Kultur Darah Positif**).
  * Begitu Sp.PK/Sp.MK memverifikasi nilai kritis, sistem memicu **Banner Merah Berkedip & Notifikasi Push** di layar Dokter/Perawat ruangan sekaligus memulai **Timer SLA INM (target lapor $\le 15\text{--}30$ menit)**.
  * Dokter/perawat penerima wajib mengklik **"Konfirmasi Baca & TULBAKON (Read-Back)"** sebelum notifikasi berhenti. Jika dalam 15 menit belum terbaca, sistem otomatis mengirim eskalasi ke Kepala Ruangan, DPJP utama, hingga Manajer Pelayanan Medik (*duty manager*).

### 7.2 Radiology Information System (RIS) & PACS

* **Order & Keselamatan Radiologi:** Order CPOE disertai pertanyaan wajib skrining keselamatan: status kemungkinan hamil (untuk wanita usia subur), riwayat alergi zat kontras iodin, dan penarikan otomatis **nilai eGFR / Kreatinin terakhir** sebelum order CT-Scan dengan kontras (memicu *Soft-Stop* bila eGFR $< 30\text{ ml/mnt}$ guna cegah nefropati kontras).
* **Penjadwalan & *DICOM Modality Worklist* (MWL):** Jadwal antrean X-Ray DR/CR, CT-Scan, USG otomatis terkirim ke mesin modalitas via DICOM MWL sehingga radiografer tidak perlu mengetik ulang nama/NoRM pasien di konsol alat (menghilangkan kesalahan identitas citra!).
* ***Zero-Footprint DICOM Viewer* Terintegrasi RME:** Dokter di Poli Paru, IGD, ICU, atau IBS dapat membuka citra radiologi beresolusi diagnostik langsung dari peramban tanpa instalasi aplikasi tambahan, lengkap dengan *window/level* paru (*lung window* vs *mediastinal window*), pengukuran luas kavitas/nodul, *side-by-side comparison* foto toraks seri bulan ke-0 vs bulan ke-2 vs bulan ke-6 TB, serta penayangan overlay *heatmap* AI CAD Chest X-Ray TB.
* ***Structured Reporting* & Teleradiologi:** Template pelaporan terstandar (misal struktur pelaporan TB paru: lesi aktif/inaktif, kavitas, efusi, milier, limfadenopati; klasifikasi **Fleischner** untuk nodul paru; **BI-RADS**; stroke CT) yang disahkan dengan **TTE BSrE Sp.Rad** (mendukung *teleradiology* aman saat dokter radiologi *on-call* di luar jam kerja).
* ***Radiation Dose Tracking*:** Merekam otomatis parameter dosis radiasi (**CTDIvol, DLP, DAP**) dari tag DICOM SR setiap pemeriksaan dan mengakumulasi dosis paparan kumulatif pasien jangka panjang (penting bagi pasien paru kronis yang menjalani CT-Scan berulang).

### 7.3 Gizi Klinis, Rehabilitasi Medik/Respirasi, CSSD & Pemulasaraan Jenazah

* **Gizi Klinis Terintegrasi Dapur:**
  * Skrining wajib (**MST** dewasa / **STRONGkids** anak) memicu otomatis order konsultasi ahli gizi (**ADIME**).
  * **Diet Order Elektronik** mengalir real-time ke unit produksi dapur: jenis diet (Biasa, Lunak, Cair/NGT, DM, Rendah Garam, Rendah Protein, atau **TKTP/Tinggi Kalori Tinggi Protein** untuk pasien TB/TB-RO malnutrisi), alergi bahan makanan, jadwal makan (Pagi/Siang/Sore/Snack), cetak label baki makanan berisi **2 identitas (SKP 1) + jenis diet + kode kamar**.
  * Petugas pramusaji mencatat **Monitoring Sisa Makanan** (skala visual Comstock: Habis 100%, 75%, 50%, 25%, Utuh 0%) via tablet saat mengangkat baki, yang langsung muncul sebagai grafik asupan pada lembar **ADIME** ahli gizi dan CPPT.
* **Rehabilitasi Medik & Rehabilitasi Respirasi (Unggulan Paru):**
  * Asesmen Dokter Sp.KFR, pencatatan program terapi (Fisioterapi, Okupasi Terapi, Terapi Wicara, Ortotik-Prostetik) untuk kunjungan seri (kontrol batas paket kunjungan BPJS).
  * **Sub-Modul Rehabilitasi Respirasi Khusus Paru:** Pencatatan program latihan ketahanan napas (*pursed-lip breathing*, *diaphragmatic breathing*, *chest physiotherapy*, *postural drainage* bronkiektasis/pasca-operasi toraks), serta formulir terstruktur **6-Minute Walk Test (6MWT)** (jarak tempuh meter vs prediksi, SpO2 & HR pre/post/nadir, **Skala Borg** sesak & kelelahan pre/post, alasan berhenti dini) untuk mengevaluasi perbaikan kapasitas fungsional pasien PPOK, pasca-TB, dan ILD.
* **CSSD (*Central Sterile Supply Department*):**
  * Manajemen siklus instrumen bedah, set bronkoskopi/laringoskopi, dan set tindakan steril dari penerimaan barang kotor (*dekontaminasi*) $\rightarrow$ pengemasan (*packing*) $\rightarrow$ sterilisasi (autoklaf uap / plasma suhu rendah, pencatatan nomor mesin, siklus, indikator kimiawi & uji biologis spora) $\rightarrow$ pemberian **barcode batch steril & tanggal kedaluwarsa**.
  * Pada saat operasi di **IBS** atau tindakan di poli/IGD, perawat **memindai barcode set instrumen CSSD ke kasus pasien tersebut**, menciptakan *full bi-directional traceability* antara pasien, dokter operator, set instrumen, dan siklus mesin sterilisasi apabila suatu saat terjadi audit Infeksi Daerah Operasi (IDO).
* **Pemulasaraan Jenazah & Forensik:**
  * Pencatatan verifikasi kematian oleh dokter (jam deklarasi meninggal klinis, **Surat Keterangan Kematian / Penyebab Kematian ICD-10 sesuai aturan WHO**), penandaan **Protokol Pemulasaraan Jenazah Penyakit Menular Airborne/Khusus** (perawatan jenazah infeksius TB-MDR/COVID/emerging sesuai PPI), log penyimpanan kamar jenazah/pendingin, serta berita acara serah terima ke keluarga/kepolisian dengan verifikasi KTP pengambil.

---

## 8. Modul Unggulan Khusus UOBK RSD Sidawangi (Pulmonologi & TB-RO / TB-MDR)

Sebagai ciri pembeda utama UOBK RSD Sidawangi yang tidak dimiliki SIMRS RS umum generik, modul ini menyatukan tata laksana **Klinik Pagoda TB-RO/TB-MDR** dan seluruh tindakan diagnostik/terapeutik **Pulmonologi** dalam satu ekosistem klinis longitudinal.

### 8.1 Alur Klinis End-to-End Klinik Pagoda TB-MDR / TB-RO

```
[Skrining Terduga IGD/Poli/Bangsal/Rujukan] ──> [Order TCM GeneXpert / LPA / Kultur / DST]
                                                               │
                 (Rifampisin Resistan / Pre-XDR / MDR)         ▼
[Registrasi Terkonfirmasi TB-RO & Sinkron SITB] <──────────────┘
         │
         ├──> [Asesmen Kelayakan & Penentuan Regimen: BPaLM | BPaL | Jangka Pendek | Individual]
         │             │
         │             ▼ (Auto-Generate Jadwal Baseline & Monitoring 6–24 Bulan)
         ├──> [CPOE OAT Berbasis BB + Kontrol QTcF EKG, Hb/Hematologi, Neuropati, Visus, Audiometri]
         │             │
         │             ▼
         ├──> [DOT (Tatap Muka) & VOT (Video Observed Therapy) + Alert Mangkir / LTFU (H+1/3/7/14)]
         │
         └──> [MESO Aktif (e-MESO & SITB) + Investigasi Kontak Serumah & TPT]
```

#### 1. Registrasi Terduga, Pelacakan Molekuler & Penegakan Diagnosis
* **Penjaringan Terduga Otomatis:** Setiap pasien dengan diagnosis suspek TB, batuk $\ge 2$ minggu pada skrining pendaftaran, atau order pemeriksaan dahak TCM/BTA otomatis tercatat pada **Register Terduga TB-06 Digital** (mencegah kasus hilang antar-poli/*lost pre-treatment*).
* **Pelacakan Diagnostik Berantai (*Diagnostic Cascade*):**
  * Hasil **TCM/GeneXpert** dari LIS yang menunjukkan *MTB Detected + Rifampicin Resistance Detected* memicu **Alert Prioritas Tinggi** ke tim Klinik Pagoda dan dokter peminta, sekaligus membuka form **Konseling Awal & Persiapan Pengobatan TB-RO**.
  * Melacak hasil lanjutan **LPA Lini 1 & Lini 2** (status mutasi *inhA, katG, gyrA, rrs*), Kultur (LJ/MGIT), dan DST untuk menentukan status pasti (**TB RR, TB-MDR, TB Pre-XDR, atau TB XDR**).
  * Data terpetakan langsung ke format register **SITB (Sistem Informasi Tuberkulosis) Kemenkes** tanpa staf Klinik Pagoda mengetik ulang ke web SITB.

#### 2. *Decision Support* Penentuan Regimen Nasional (BPaLM, BPaL, Jangka Pendek & Individual)
Berdasarkan Petunjuk Teknis Penatalaksanaan TB-RO terbaru Kemenkes, sistem membantu dokter paru / Tim Ahli Klinis (TAK) TB-RO memilih paduan tepat melalui *eligibility checklist*:
* **Paduan BPaLM (6 Bulan / 26 Minggu — Dapat Diperpanjang hingga 9 Bulan / 39 Minggu jika konversi lambat/indikasi khusus):**
  * *Komposisi:* **B**edaquiline + **P**retomanid + **L**inezolid + **M**oxifloxacin.
  * *Indikasi:* Pasien **TB RR / TB-MDR** dengan hasil uji kepekaan fluorokuinolon masih **sensitif** (atau belum resistan).
* **Paduan BPaL (6 Bulan / 26 Minggu):**
  * *Komposisi:* **B**edaquiline + **P**retomanid + **L**inezolid *(tanpa Moxifloxacin)*.
  * *Indikasi:* Pasien **TB Pre-XDR** (resistan rifampisin sekaligus resistan fluorokuinolon).
* **Validasi Kriteria Eligibilitas Otomatis BPaL/BPaLM di RME:**
  * Usia pasien $\ge 14$ tahun (otomatis dihitung dari DOB).
  * Tipe penyakit: TB paru terkonfirmasi atau TB ekstra-paru **KECUALI** keterlibatan Sistem Saraf Pusat/Meningitis TB, Osteoartikular (tulang/sendi), dan TB Diseminata/Milier (checklist pengecualian wajib diverifikasi!).
  * Riwayat paparan obat sebelumnya: Belum pernah mendapat *Bedaquiline, Pretomanid, Linezolid,* atau *Delamanid* $> 1$ bulan tanpa bukti kepekaan.
* **Paduan Alternatif (Jika Tidak Memenuhi Kriteria BPaL/M):**
  * **Paduan Jangka Pendek All-Oral (9–11 bulan)** atau **Paduan Jangka Panjang / Individual (18–24 bulan)** (untuk anak $< 14$ tahun, meningitis TB/tulang, ibu hamil/menyusui tertentu, atau resistensi/intoleransi terhadap BPaL/M).
* **Informed Consent Khusus & Penetapan PMO:** Wajib unggah/TTE persetujuan pengobatan TB-RO serta penetapan Pengawas Menelan Obat (PMO) sebelum resep pertama dilepas farmasi.

#### 3. Jadwal Pemantauan Toksisitas Otomatis & MESO Aktif
Begitu regimen diinisiasi (`treatment_start_date`), kalender klinis otomatis menjadwalkan pemeriksaan *baseline* (Minggu-0), Minggu-2, Bulan-1, s.d. Bulan-6 (atau Bulan-9/18/24) lengkap dengan pengingat di layar dokter/perawat Klinik Pagoda & Portal Pasien:

| Parameter Pemantauan | Obat Terkait & Risiko Toksisitas | Jadwal Terotomasi | Aturan Alert CDSS / Tindakan Terpicu |
| :--- | :--- | :--- | :--- |
| **EKG 12-Lead & Interval QTcF** | **Bedaquiline, Moxifloxacin, Clofazimine, Delamanid** $\rightarrow$ Pemanjangan QT & aritmia *Torsades de Pointes*. | Baseline, Minggu ke-2, Minggu ke-4, lalu setiap bulan hingga selesai. | Kalkulator otomatis **QTcF (Fridericia)**. Jika **QTcF $> 500\text{ ms}$** (atau kenaikan $> 60\text{ ms}$ dari baseline): **Alert Merah Kritis**, hentikan sementara obat pemanjang QTc, cek ulang EKG & koreksi elektrolit (K, Mg, Ca), wajib evaluasi TAK. |
| **Hematologi (Hb, Leukosit, Trombosit)** | **Linezolid** $\rightarrow$ Supresi sumsum tulang (anemia berat, neutropenia, trombositopenia). | Baseline, Minggu ke-2, lalu tiap bulan (atau lebih sering bila turun). | Jika **Hb $< 8\text{ g/dL}$** atau turun $> 2\text{ g/dL}$ dari baseline / Neutrofil $< 1000$: **Alert Oranye/Merah** panduan pengurangan dosis Linezolid (misal 600 mg $\rightarrow$ 300 mg) atau hentikan sementara sesuai juknis Kemenkes. |
| **Skrining Neuropati Perifer & Optik** | **Linezolid**, INH dosis tinggi, Etambutol $\rightarrow$ Neuropati perifer & neuritis optik ireversibel. | Baseline & evaluasi rutin tiap bulan. | Kuesioner gejala kesemutan/nyeri terbakar ekstremitas + form tes **Visus Snellen & Uji Buta Warna Ishihara** bulanan; deteksi gejala dini langsung memicu rujukan kilat ke Poli Mata / Saraf dan stop Linezolid/Etambutol. |
| **Audiometri** | Aminoglikosida injeksi (Amikasin/Kanamisin/Streptomisin pada regimen individual) $\rightarrow$ Ototoksisitas. | Baseline & setiap bulan selama fase injeksi. | Grafik audiogram ambang dengar; penurunan $\ge 15\text{--}20\text{ dB}$ memicu alert ganti regimen non-injeksi. |
| **Fungsi Hati, Ginjal, Elektrolit & TSH** | Pretomanid, Bedaquiline, Z, Eto, Cfz, PAS $\rightarrow$ Hepatotoksisitas, nefrotoksisitas, hipokalemia, hipotiroidisme. | Baseline & berkala (bulanan; TSH tiap 3–6 bln bila pakai Eto/PAS). | Alert otomatis bila SGOT/SGPT $> 3\times$ dengan gejala atau $> 5\times$ ULN asimtomatik; alert hipokalemia ($< 3,5$) / hipomagnesemia. |
| **Bakteriologi (BTA & Kultur Sputum)** | Evaluasi konversi & kesembuhan. | Baseline + setiap bulan selama terapi. | Tracking *Time to Culture Conversion*, peringatan dini bila bulan ke-4 masih positif (*evaluasi gagal pengobatan*). |

* **Formulir MESO Aktif Terstruktur:** Setiap temuan efek samping dicatat dalam modul MESO Aktif (kode gejala, derajat keparahan **Grade 1–4**, penilaian kausalitas terhadap masing-masing komponen obat, keputusan modifikasi regimen, serta luaran pemulihan) yang otomatis menghasilkan laporan ke **SITB** dan **e-MESO BPOM**.

#### 4. Kepatuhan Terapi (DOT & VOT), Investigasi Kontak & Peringatan Mangkir (LTFU)
* **DOT (*Directly Observed Therapy*) & VOT (*Video Observed Therapy*):**
  * Untuk pasien datang ke Klinik Pagoda/Puskesmas satelit: pencatatan **DOT Harian** (scan barcode pasien/kartu TB-01 digital + verifikasi obat diminum).
  * Untuk pasien rawat jalan jarak jauh (wilayah Cirebon/Kuningan/Majalengka/Indramayu): fitur **VOT** di Portal Pasien/WhatsApp aman — pasien merekam video singkat berstempel waktu & tanggal saat memperlihatkan tablet dosis harian dan menelannya; petugas Klinik Pagoda memverifikasi antrean video VOT per hari dalam tampilan *batch gallery* cepat.
* **Pelacakan Kontak Serumah & TPT:** Kartu keluarga/daftar anggota kontak serumah pasien TB-RO tertaut pada profil pasien (nama, usia, status skrining batuk, hasil foto toraks/TST/IGRA, serta status pemberian **Terapi Pencegahan Tuberkulosis / TPT** misal Levofloksasin).
* **Sistem Peringatan Dini Mangkir / *Loss to Follow-Up* (LTFU):**
  * **H+1** tidak absen DOT/VOT atau telat ambil obat: Alert kuning ke perawat/case manager Klinik Pagoda + pengingat WhatsApp otomatis ramah ke pasien & PMO.
  * **H+3:** Tugas pelacakan aktif (*case management call log*) ke pasien/PMO dan notifikasi ke koordinator Puskesmas satelit.
  * **H+7 hingga H+14:** Eskalasi status **Risiko Tinggi Mangkir / Calon LTFU** ke Dinas Kesehatan Kab/Kota terkait untuk kunjungan rumah petugas TB wilayah.

### 8.2 *Structured Clinical Modules* Spesialisasi Paru & Respirasi

1. **Modul Spirometri Terintegrasi (Standar ATS/ERS 2021/2022 & Persamaan GLI):**
   * Mendukung impor langsung hasil uji dari mesin spirometer (PDF + data diskrit XML/HL7/CSV) atau input terstruktur.
   * **Parameter Wajib:** $\text{FVC}$ (Liter & % prediksi), $\text{FEV}_1$ (Liter & % prediksi), Rasio $\text{FEV}_1/\text{FVC}$ (nilai aktual vs **Lower Limit of Normal / LLN** dan **Z-Score** berdasarkan persamaan multi-etnis **GLI — Global Lung Function Initiative** yang memperhitungkan usia, tinggi badan, dan jenis kelamin biologis), $\text{FEF}_{25\text{--}75\%}$, dan $\text{PEF}$.
   * **Kurva Visual:** Penampilan grafik *Flow-Volume Loop* dan *Volume-Time Curve* (Pra-Bronkodilator vs Pasca-Bronkodilator).
   * **Kalkulator *Bronchodilator Response* (BDR) Sesuai Pembaruan ATS/ERS 2021/2022:**
     $$\text{BDR (\% dari Nilai Prediksi)} = \left(\frac{\text{Nilai Post-BD} - \text{Nilai Pre-BD}}{\text{Nilai Prediksi GLI}}\right) \times 100$$
     Sistem secara otomatis menandai **Respons Bronkodilator Signifikan (Positif)** apabila peningkatan **$> 10\%$ dari nilai prediksi** pada $\text{FEV}_1$ atau $\text{FVC}$ (serta tetap menampilkan selisih absolut $\text{ml}$ dan $\%$ perubahan *baseline* sebagai referensi komparatif bagi dokter).
   * **Template Interpretasi Terstruktur oleh Dokter Sp.P:** Klasifikasi gangguan ventilasi (Normal, Obstruksi ringan/sedang/berat berdasarkan Z-score/$\text{FEV}_1$, Kemungkinan Restriksi, Campuran, Uji Bronkodilator Positif/Negatif) beserta **TTE BSrE**.
2. **Modul Bronkoskopi (Pra / Intra / Pasca Tindakan & PACS Video):**
   * **Pra-Bronkoskopi:** Checklist keamanan (hasil trombosit/PT/APTT/INR, puasa $\ge 6$ jam, persetujuan tindakan ber-TTE, hasil CT-Scan toraks tertaut, evaluasi SpO2/EKG, kesediaan kamar isolasi/APD airborne bila curiga TB).
   * **Intra-Bronkoskopi:** Peta diagram **Pohon Trakeobronkial** interaktif (Trakea, Karina, Bronkus Utama Kanan/Kiri hingga segmen B1–B10) untuk menandai posisi massa, stenosis, hiperemia, perdarahan, sekret mukopurulen, atau benda asing; pencatatan prosedur (*BAL / Bronchoalveolar Lavage*, *Bronchial Washing*, *Brushing*, *Endobronchial/Transbronchial Biopsy*, *TBNA*, Ekstraksi Benda Asing, Koagulasi/Tamponade perdarahan), obat anestesi lokal/sedasi, serta tanda vital & komplikasi (desaturasi/laringospasme/perdarahan/pneumotoraks).
   * **Integrasi Foto & Video Endoskopi ke PACS:** Tangkapan gambar diam & klip video dari menara bronkoskopi dienkapsulasi sebagai objek **DICOM** dan tersimpan ke VNA/PACS sehingga dapat diputar langsung dari RME pasien tanpa kabel/USB eksternal!
   * **Pelacakan Sampel BAL/Biopsi:** Tombol 1-klik menghasilkan order label spesimen ke **Mikrobiologi** (TCM/BTA/Kultur Jamur/Bakteri) dan **Patologi Anatomi** (Sitologi/Histopatologi) langsung dari laporan bronkoskopi.
   * **Pasca-Bronkoskopi:** Timer observasi 2 jam di ruang pulih endoskopi (TTV, pengawasan hemoptisis/nyeri dada, verifikasi kembalinya **refleks menelan/*gag reflex*** sebelum pasien diperbolehkan minum/makan).
3. **Modul Terapi Inhalasi / Nebulizer & Ruang Tindakan Paru:**
   * Order terapi nebulisasi/inhalasi terstruktur (kombinasi obat bronkodilator SABA/SAMA/kortikosteroid/mukolitik atau NaCl 3% untuk induksi sputum), pencatatan status klinis **Pre- & Post-Inhalasi** (RR, SpO2, *wheezing*, skor sesak, APE/*Peak Flow*), dan pelacakan pemakaian bilik **Nebulisasi / Induksi Sputum Bertekanan Negatif** lengkap dengan timer ventilasi pembersihan udara antar-pasien.
4. **Klinik Asma, PPOK, *Interstitial Lung Disease* (ILD) & Klinik Berhenti Merokok (KBM):**
   * **Klinik Asma / PPOK / ILD:** Grafik longitudinal eksaserbasi, kepatuhan penggunaan perangkat inhaler (checklist 7 langkah teknik MDI/DPI/Soft Mist Inhaler), skor **ACT**, **CAT**, **mMRC**, **GOLD ABE**, **GINA**, dan pelacakan terapi antifibrotik/oksigen jangka panjang (LTOT) pada ILD.
   * **Klinik Berhenti Merokok (KBM):** Formulir skrining ketergantungan nikotin (**Fagerström Test for Nicotine Dependence**, skor 0–10), pengukuran **Kadar Karbon Monoksida Udara Ekspirasi (CO Analyzer, dalam ppm & %COHb)**, klasifikasi tahapan perubahan perilaku (*Stages of Change*), dokumentasi protokol konseling **5A (*Ask, Advise, Assess, Assist, Arrange*)** & **5R**, penetapan **Tanggal Berhenti Merokok (*Quit Date*)**, farmakoterapi penghentian rokok (NRT/Vareniklin/Bupropion), dan pengingat *follow-up* otomatis bulan ke-1, ke-3, ke-6, dan ke-12.
5. **Monitoring PPI Airborne & Integrasi Status Isolasi Tekanan Negatif:**
   * Dashboard klinis bangsal isolasi & Klinik Pagoda terhubung dengan sistem utilitas gedung (IPSRS/IoMT sensor tekanan ruangan):
     * Menampilkan metrik real-time per kamar isolasi: **Selisih Tekanan Udara** (batas minimum standar **$-2,5\text{ Pa}$**, rentang operasional aman **$-5\text{ Pa}$ s.d. $-15\text{ Pa}$**), laju pertukaran udara **$\ge 12\text{ ACH}$**, status pintu *anteroom* tertutup, serta masa pakai filter **HEPA** & lampu **UVGI**.
     * **Alarm Keselamatan Airborne:** Jika tekanan negatif hilang ($> -2,5\text{ Pa}$ atau berubah positif) selama $> 60$ detik atau pintu tertahan terbuka, sistem membunyikan peringatan visual di *nurse station* bangsal isolasi & mengirim tiket darurat otomatis ke IPSRS/PPI serta menandai kamar tidak layak menerima pasien baru hingga tekanan pulih.

---

## 9. Rekam Medis, Terminologi Klinis, Mutu & Patient Engagement (>10 Tahun)

### 9.1 Pengodean Klinis, Terminologi Terstandar & Kesiapan Transisi ICD-11

RME berfungsi sebagai *Single Source of Truth* bagi komunikasi klinis, interoperabilitas nasional **SATUSEHAT**, pelaporan epidemiologi, dan pembiayaan **iDRG**:

* **Arsitektur Terminologi Berlapis (*Dual-Layer Clinical Coding*):**
  1. **Lapisan Klinisi (*Point-of-Care*):** Dokter memilih keluhan, temuan fisik, alergi, dan diagnosis kerja menggunakan istilah medis alamiah Bahasa Indonesia/Inggris yang di belakangnya sudah tertaut ke kode **SNOMED-CT** (*Clinical Terms*), sehingga dokter tidak dipaksa menghafal kode statistik yang kaku saat memeriksa pasien. Mekanisme penangkapan bukti otomatis (*Point-of-Care CDI UX*) dan *Unspecified-Code Guard* pada Sub-bab **4.8** membantu dokter mengonfirmasi fakta klinis spesifik tanpa menyisipkan *leading query*.
  2. **Lapisan Pengodean Koder / PMIK (*Coding Workbench*):** Koder Rekam Medis meninjau catatan klinis + hasil penunjang + laporan operasi dalam tampilan *split-screen* untuk menetapkan/memvalidasi kode **ICD-10** (Diagnosis Utama, Diagnosis Sekunder, Komorbiditas, Komplikasi) beserta tambahan **Kode *Indonesia Modification* (IM) & *Laterality*** (Kiri/Kanan/Bilateral) yang dipersyaratkan mesin grouper **iDRG** (5 tingkat kompleksitas / *Complexity Level* 0–4, $> 1.300$ grup kasus), serta **ICD-9-CM** untuk prosedur/tindakan medis.
  3. **Pengikatan Master Otomatis:** Pemeriksaan Laboratorium & TTV otomatis mengikat kode **LOINC** dan satuan standar **UCUM**; Obat & Alkes otomatis mengikat kode **KFA Kemenkes** (serta mapping *FHIR R4/R5 CodeableConcept*).
* **Kesiapan Transisi Menuju ICD-11 (2026–2036+):**
  * Meskipun operasional harian Indonesia hingga Desember 2026 masih menggunakan ICD-10 & ICD-9-CM (dengan penguatan kode IM iDRG), struktur basis data diagnosis RME dirancang *future-proof* dengan kolom paralel: `icd10_code`, `icd10_im_extension`, `laterality`, `snomed_ct_id`, serta **`icd11_foundation_uri`**, **`icd11_mms_code`**, **`icd11_postcoordination_cluster`** (mendukung *stem code + extension codes* khas ICD-11), dan `terminology_mapping_version`.
  * Ketika Kemenkes menetapkan migrasi resmi ke ICD-11 dalam rentang 10 tahun mendatang, data historis 25 tahun tetap terbaca utuh sementara kunjungan baru dapat beroperasi secara *dual-coding* tanpa migrasi destruktif.

### 9.2 KLPCM Otomatis (Ketidaklengkapan Pengisian Catatan Medis) & Retensi 25 Tahun

* **Audit KLPCM Otomatis (*Real-Time Completeness Engine*):**
  Sistem memindai kelengkapan setiap episode perawatan secara terus-menerus tanpa menunggu audit sampel kertas manual di akhir bulan:
  * **Rawat Jalan & IGD:** Identitas valid, Asesmen Awal Perawat, SOAP Dokter, Diagnosis ICD-10, Order/Resep (bila ada), TTE Dokter (SLA selesai di hari pelayanan yang sama / H+0).
  * **Rawat Inap:** Identitas & *General Consent*, Asesmen Awal Medis & Keperawatan ($< 24$ jam), CPPT terverifikasi DPJP per hari, *Informed Consent* TTE + Laporan Operasi + *WHO Checklist* (bila bedah), Rekonsiliasi Obat, dan **Resume Medis Pulang TTE** (SLA $\le 2\times 24$ jam pasca-pulang, dan **hard-gate saat pulang** untuk persyaratan *No RME, No Claim*).
  * **Pelaporan & Umpan Balik:** Persentase KLPCM ditampilkan per dokter, per perawat, dan per unit secara transparan serta menjadi salah satu masukan KPI ke sistem remunerasi BLUD.
* **Siklus Hidup Arsip & Retensi Minimal 25 Tahun (Permenkes 24/2022):**
  * **Fase Aktif:** Tersimpan pada database OLTP cepat selama pasien aktif berkunjung hingga 5 tahun sejak kunjungan terakhir.
  * **Fase Inaktif ($> 5$ s.d. $\ge 25$ tahun):** Dipindahkan ke partisi arsip terkompresi dan Object Storage *immutable* (PDF/A-3 + JSON FHIR ter-hash) dengan tetap menjaga kemampuan panggil ulang seketika bila pasien datang kembali (*seamless reactivation*).
  * **Pemusnahan Legal ($\ge 25$ Tahun) & Retensi Abadi:** Sistem menandai rekam medis yang melampaui batas retensi 25 tahun untuk proses penilaian oleh Komite Rekam Medis & penerbitan Berita Acara Pemusnahan (kecuali arsip bernilai guna hukum, riset TB/paru jangka panjang, atau catatan kelahiran/kematian yang dapat ditandai *Retensi Permanen*).

### 9.3 Modul Mutu, Keselamatan Pasien (IKP), PPI/HAIs & PPRA

Data mutu dihasilkan langsung sebagai produk sampingan (*by-product*) dari aktivitas klinis harian RME agar tidak terjadi manipulasi angka atau pencatatan ganda:

1. **Dashboard 13 Indikator Nasional Mutu (INM) Rumah Sakit (Permenkes No. 30 Tahun 2022):**
   * **Otomatis dari Log RME:** (a) Kepatuhan Identifikasi Pasien (rasio scan SKP 1/BCMA), (b) Waktu Tanggap Seksio Caesarea Emergensi ($\le 30$ mnt dari log VK–IBS), (c) Waktu Tunggu Rawat Jalan (Task ID 3–4 Antrol), (d) Penundaan Operasi Elektif (log jadwal IBS), (e) Kepatuhan Waktu Visite Dokter (stempel waktu CPPT visite DPJP harian), (f) Pelaporan Hasil Kritis Laboratorium (timer LIS $\rightarrow$ Read-Back), (g) Kepatuhan Penggunaan Formularium Nasional (rasio item e-Resep Fornas), (h) Kepatuhan Terhadap *Clinical Pathway* (persentase kepatuhan poin CP tanpa varian tak beralasan), (i) Kepatuhan Upaya Pencegahan Risiko Jatuh (kelengkapan Morse/Humpty + checklist intervensi jatuh).
   * **Audit Observasi Terintegrasi:** (j) Kepatuhan Kebersihan Tangan (5 Momen Cuci Tangan WHO oleh tim PPI via form mobile), (k) Kepatuhan Penggunaan APD (termasuk audit N95 ruang isolasi TB-RO!), (l) Kecepatan Waktu Tanggap Terhadap Komplain (integrasi tiket CRM/Sapawarga), (m) Kepuasan Pasien (survei IKM digital pasca-kunjungan via WhatsApp/Kiosk).
2. **Pelaporan Insiden Keselamatan Pasien (IKP):**
   * Formulir cepat pelaporan **KPC** (*Kondisi Potensial Cedera*), **KNC** (*Kondisi Nyaris Cedera*), **KTC** (*Kondisi Tidak Cedera*), **KTD** (*Kejadian Tidak Diharapkan*), dan **Kejadian Sentinel** — mendukung pelaporan anonim yang aman (*just culture / blame-free*).
   * Otomatis memetakan gradasi risiko (*Matriks Grading Risiko Biru/Hijau/Kuning/Merah*): Biru/Hijau ditangani investigasi sederhana unit ($\le 1\text{--}2$ minggu), Kuning/Merah wajib eskalasi Komite Mutu & Keselamatan Pasien untuk **RCA (*Root Cause Analysis*) maksimal 45 hari** dan pelaporan ke KNKP Kemenkes.
3. **Surveilans PPI & HAIs (*Healthcare-Associated Infections*):**
   * Penarikan otomatis *denominator* harian (**Patient-Days**, **Ventilator-Days**, **Central Line-Days**, **Urinary Catheter-Days**, dan jumlah operasi bersih/kontaminasi) langsung dari ICU Flowsheet, SDKI-SIKI, dan IBS.
   * Penandaan *numerator* infeksi (**VAP, IADP, ISK, IDO**) oleh IPCN dengan algoritma konfirmasi kultur mikrobiologi dari LIS untuk menghitung angka insidensi per $1.000$ hari pemakaian alat atau per $100$ tindakan operasi.
4. **Modul PPRA — Program Pengendalian Resistensi Antimikroba (Permenkes No. 8 Tahun 2015):**
   * **Kendali Prospektif (AWaRe & *Automatic Stop Order*):** Klasifikasi antibiotik **Access, Watch, Reserve** pada CPOE; antibiotik kelompok *Reserve* memerlukan persetujuan elektronik Tim PPRA/Konsulen Infeksi setelah $> 24\text{--}72$ jam atau terbit *Automatic Stop Order* pengingat de-eskalasi berdasarkan hasil kultur mikrobiologi.
   * **Evaluasi Kuantitas Otomatis (DDD):** Menghitung **DDD (*Defined Daily Dose*) per 100 *patient-days*** secara otomatis dari data pemberian nyata **e-MAR** (bukan sekadar pengeluaran gudang farmasi!) per ruangan dan per kelas antibiotik.
   * **Evaluasi Kualitas (*Alur Metode Gyssens*):** Workbench audit bagi Tim PPRA untuk menilai rasionalitas terapi antibiotik pasien rawat inap ke dalam **Kategori 0** (Tepat/Bijak), **Kategori I–IIB** (Tidak tepat waktu/dosis/interval), **Kategori IIIA–IIIB** (Durasi terlalu lama/singkat), **Kategori IVA–IVB** (Ada pilihan lebih efektif/aman/spektrum sempit/murah), **Kategori V** (Tanpa indikasi), dan **Kategori VI** (Data RM tidak lengkap), serta penyusunan **Antibiogram Tahunan RS** otomatis dari data kultur LIS.

### 9.4 *Patient Engagement*, Portal Pasien & Telemedisin (Mandat HIMSS EMRAM 7)

Sesuai pembaruan kriteria **HIMSS EMRAM Stage 7** yang mewajibkan interaksi dua arah pasien (bukan portal satu arah statis), Portal Pasien UOBK RSD Sidawangi (berjalan di Web/Aplikasi Mobile & terhubung WhatsApp Resmi / kanal Jabar) mencakup:

* **Akses Riwayat & Dokumen Medis:** Melihat riwayat kunjungan, jadwal kontrol, hasil pemeriksaan Laboratorium/TCM (dengan penahanan rilis otomatis untuk hasil sensitif seperti HIV/patologi ganas sampai dokter melakukan konseling terlebih dahulu bila diatur kebijakan klinis!), laporan Radiologi & Spirometri, serta mengunduh **Resume Medis Pulang & Surat Keterangan Medis ber-QR/TTE**.
* ***Patient-Generated Health Data* (PGHD) & *Patient-Reported Outcomes* (PROs):**
  * Pasien dapat mengunggah catatan mandiri dari rumah: tekanan darah, gula darah, suhu, saturasi oksigen, berat badan, dan mengisi kuesioner pra-kontrol (**ACT Asma, CAT PPOK, PHQ-9, atau kuesioner gejala efek samping OAT**) sebelum datang ke poliklinik sehingga menghemat waktu anamnesis dokter.
  * Seluruh PGHD masuk ke tab terpisah (*"Data Laporan Pasien / PGHD"*) dalam RME untuk divalidasi dokter sebelum masuk catatan resmi medis.
* **Modul Kepatuhan Obat & VOT:** Jadwal minum obat interaktif, pengingat dosis harian, pengunggah video **VOT** pasien TB-RO Klinik Pagoda, serta edukasi video/leaflet digital (cara pakai inhaler, etika batuk, diet TKTP).
* **Telemedisin Klinis Terintegrasi RME:**
  * Sesi konsultasi video terenkripsi untuk pasien kronis stabil (Asma/PPOK kontrol rutin, konsultasi lanjutan pasca fase intensif TB-RO, pemantauan efek samping obat ringan, konseling berhenti merokok, konseling gizi).
  * Dokter membuka layar RME yang sama, menulis **SOAP Telemedisin**, menerbitkan **e-Resep** (dengan pilihan ambil obat di loket fast-track atau layanan antar obat kurir), dan meminta **Tele-Consent** pasien secara digital.

### 9.5 Kesiapan Fitur Klinis Masa Depan (>10 Tahun: 2026–2036+)

Arsitektur klinis disiapkan sejak hari pertama untuk mengakomodasi evolusi kedokteran dekade mendatang:

1. ***Hospital-at-Home* & *Remote Patient Monitoring* (RPM):**
   * Endpoint pengumpulan data berkala (*FHIR Observation*) dari perangkat pasien di rumah: *Bluetooth Pulse Oximeter*, *Smart Inhaler* (sensor jumlah hisapan & kepatuhan teknik), *Portable Home Spirometer*, dan konsentrator O2 pintar bagi pasien PPOK berat, ILD, dan TB-RO stabil.
   * Dilengkapi *Virtual Ward Dashboard* di IGD/Poli Paru dengan *Remote EWS Alert* yang memicu panggilan perawat komunitas atau pengiriman ambulans PSC 119 bila SpO2 pasien turun drastis di rumah.
2. **Kesiapan Genomik & *Pharmacogenomic* (PGx) Alerts (Sinergi BGSi Kemenkes):**
   * Struktur RME mampu menyimpan data varian genetik pasien (*FHIR MolecularSequence / DiagnosticReport Genomic*), baik hasil **Whole Genome Sequencing (WGS) *Mycobacterium tuberculosis*** (memetakan profil mutasi resistensi obat secara cepat sebelum kultur fenotipik selesai!) maupun penanda **Farmakogenomik Pasien** (contoh: status *NAT2 slow/rapid acetylator* yang menentukan risiko hepatotoksisitas Isoniazid, atau varian *G6PD* / *HLA-B* untuk pencegahan reaksi alergi obat berat SJS/TEN) yang langsung dibaca oleh mesin **CDSS CPOE**.
3. ***Clinical Research* & *Disease Registry* Paru/TB:**
   * Sebagai RS khusus paru bersejarah dan pusat rujukan Jawa Barat Timur, RME menyediakan modul *Research Cohort Builder & Case Report Form (eCRF)* yang menarik data klinis diskrit secara ter-**pseudonimisasi/anonimisasi** (kepatuhan ketat UU PDP + persetujuan *Informed Consent* riset) untuk mendukung penelitian multinasional BPaL/BPaLM, kanker paru, asma berat, dan penyakit paru akibat kerja/lingkungan tanpa salin-tempel manual ke Excel.

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Untuk menjamin seluruh desain modul klinis di atas dapat beroperasi secara utuh, aman, patuh hukum, dan berkelanjutan selama $> 10$ tahun, berikut adalah kontrak dependensi dan titik sinkronisasi eksplisit terhadap 5 domain proyek lainnya:

### 1. Sinkronisasi dengan Domain Regulasi, Hukum & Akreditasi (`01-regulasi-hukum-rme-pdp-akreditasi.md`)
* **Immutability & Addendum RME:** Seluruh dokumen klinis (Asesmen, CPPT, Laporan Operasi, e-MAR, Resume Pulang) wajib mengimplementasikan model *append-only* pasca-finalisasi; perbaikan hanya diizinkan via **Addendum/Amendment** dengan alasan dan jejak audit agar patuh Permenkes 24/2022.
* **Keabsahan TTE & Dokumen Hukum:** *General Consent*, *Informed Consent* tindakan/bedah/anestesi/TB-RO, e-Resep Narkotika/Psikotropika, Resume Medis Pulang, Surat Keterangan Medis, dan Hasil Penunjang kritis wajib mendapat tanda tangan elektronik tersertifikasi (**BSrE BSSN**) maupun tanda tangan biometrik pasien sesuai bobot hukum masing-masing dokumen.
* **Perlindungan Data Pribadi Spesifik (UU PDP):** Status HIV, TB-MDR/TB-RO, dan catatan narasi Psikiatri wajib memiliki penanda *Restricted / Sensitive Record Flag* dengan persetujuan pemrosesan yang jelas, serta pemisahan kebijakan retensi minimal **25 tahun** vs prosedur de-identifikasi/anonimisasi untuk riset/analitik AI.
* **Bukti Kepatuhan Akreditasi STARKES & PMK 6/2026:** Pemetaan langsung dari log RME ke Elemen Penilaian bab **SKP 1–6, AKP, PP, PAP, PAB, PKPO, PPI, MRMIK**, 13 **INM**, serta pemutakhiran data profil tingkat kemampuan layanan RS (*Paripurna/Utama/Madya/Dasar*) menjelang batas transisi **12 Juni 2028**.

### 2. Sinkronisasi dengan Domain Back-Office, BLUD, Casemix & Optimalisasi Klaim (`03-modul-backoffice-blud-erp-casemix.md`, `08-smart-eclaim-kmkb-casemix-clinical-pathway.md` & `10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md`)
* **Auto-Charge Capture Real-Time & Retur Obat:** Setiap tindakan IGD, Poli, Rawat Inap, ICU, IBS, Lab, Radiologi, Gizi, Rehabilitasi, dan setiap pemberian unit dosis **BCMA** di e-MAR harus memicu *billing event* otomatis secara real-time, sedangkan pembatalan obat (*Not Given / Hold*) di e-MAR harus memicu *credit/return event* otomatis agar tidak ada *missing charges* maupun *phantom billing* (validasi 16 komponen `tarif_rs`).
* **Pasokan Bukti Granular untuk Optimalisasi Klaim Sah (INA-CBG & iDRG) & KMKB (`08` & `10`):** Sub-bab **4.8** (*Point-of-Care CDI UX* & *Smart Resume Medis*) menyediakan bukti primer otomatis bagi mesin *Dual-Grouper Preview* & *Ethical Revenue Integrity Engine* di dokumen `10`: nilai AGD (`J96.x`), timer ventilator akurat (`96.71` vs `96.72`) & HFNC/NIV (`93.90`/`93.96`), skor qSOFA/SOFA + kultur + e-MAR (sepsis `A41.9`/`R57.2`), 4 pilar ADIME (malnutrisi `E43–E46`), hasil PA/TCM cairan pleura (`C78.2` vs `A15.6`/`J90` + `34.91`/`34.04`), ***Laterality* (Kiri/Kanan/Bilateral)** untuk kode IM iDRG, jejak transfusi PRC/besi IV, serta pencegahan kode kabur (*Unspecified-Code Guard*) guna menghilangkan *undercoding* sekaligus mematuhi aturan anti-fraud PMK 16/2019 dan *Executable Clinical Pathway* KMKB (`08`).
* **Sinkronisasi Logistik Farmasi & Implan Konsinyasi:** CPOE dan Depo UDD bergantung penuh pada engine **FEFO batch/expired date** di gudang farmasi (terutama untuk kontrol stok obat program OAT TB-RO/BPaL-M Rp0 anti-double-counting dan peringatan stok kritis), serta integrasi pencatatan barcode UDI **implan konsinyasi Orthopedi/Bedah/Cath Lab** dari IBS ke modul utang konsinyasi vendor dan *Special Prosthesis* klaim (`10`).
* **Kontrol Akses Berbasis Kredensial HRIS (STR/SIP/RKK/SPK) & Remunerasi Jaspel:** Status aktif **STR, SIP, SIPA, dan RKK/SPK** dari modul HRIS wajib otomatis mengontrol hak menulis CPOE (terutama resep Narkotika/High-Alert), melakukan tindakan bedah/anestesi di IBS, dan menandatangani RME (selaras konsolidasi PMK 6/2026 Ps. 84). Sebaliknya, modul klinis memasok skor **KLPCM, ketepatan waktu visite/asesmen $< 24$ jam & Resume $< 2$ menit (SE Dirjen Keslan 2026), dan volume tindakan** sebagai input objektif ke *Rule Engine* Remunerasi Jaspel BLUD.
* **Sinkronisasi Kelaikan Alat (IPSRS/ASPAK) & Mutu MFK:** Status kalibrasi alat medis (spirometer, ventilator, CT-Scan, autoklaf CSSD) dan status tekanan negatif HVAC ruang isolasi dari CMMS/IPSRS wajib tampil sebagai indikator laik-pakai di antarmuka order klinis dan *Bed Management*.

### 3. Sinkronisasi dengan Domain Interoperabilitas, Bridging Nasional & Multi-Payer (`04-interoperabilitas-bridging-satusehat-bpjs-iomt.md` & `07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`)
* **Kontrak Data SATUSEHAT (FHIR R4/R5):** Seluruh elemen klinis (Encounter, Condition, Observation TTV/Gizi/Odontogram/Spirometri, Procedure, ServiceRequest, Specimen, DiagnosticReport, ImagingStudy, MedicationRequest/Dispense/Administration, CarePlan SDKI-SLKI-SIKI, Composition Resume Medis, Consent) harus dipetakan ke terminologi **ICD-10, ICD-9-CM, SNOMED-CT, LOINC, KFA, UCUM** dan dikirim lewat *Transactional Outbox* agar dokter tidak pernah terhambat menunggu respons server eksternal, serta menjamin konsistensi 100% `Encounter ID` untuk *"No RME, No Claim"*.
* **Bridging Nasional Khusus Sidawangi, BPJS & Multi-Payer (`04` & `07`):**
  * **SITB & e-MESO BPOM:** Sinkronisasi otomatis dua arah untuk terduga TB-06, hasil TCM/LPA/Kultur/DST, registrasi TB-RO, regimen BPaL/BPaLM, monitoring QTc/lab, DOT/VOT, dan pelaporan MESO Aktif tanpa input ulang manual (sekaligus memasok ID SITB sebagai syarat BA Kesepakatan klaim TB).
  * **Ekosistem BPJS & E-Klaim v5.10+/v6.x:** VClaim (SEP/SPRI/SKDP), **Antrol Task ID 1–7** otomatis dari event loket/APM/poli/farmasi, **Aplicares** (ketersediaan bed selaras KRIS & isolasi), **FRISTA** (biometrik pendaftaran & layanan serial), **i-Care JKN** (tombol akses riwayat FKTP/RS lain langsung di layar dokter Poli & IGD!), **Apotek Online** (PRB/Kronis), serta pengiriman variabel klinis presisi (`icu_indikator`, `icu_los`, `ventilator_hour`, `sistole`/`diastole`, `birth_weight`, `discharge_status`) ke **E-Klaim Dual-Running (iDRG & INA-CBG)** (`04` & `10`).
  * **Penjamin Non-BPJS & Pembayaran (`07`):** Alur penjaminan **Jasa Raharja (`JR-Care` / IRSMS)** & **BPJSTK (`e-PLKK` PAK Paru/JKK)** dari IGD/Poli Paru/MCU, persetujuan **TPA Asuransi Swasta / Taspen / Asabri** via RME Resume/e-GL, Skema Layanan Gratis Non-BPJS **Pemprov Jabar–Pemkab Cirebon**, serta **SPGDT / PSC 119 / SISRUTE / SIRS v6 / BSrE**.
* **Bridging Alat Medis (LIS / PACS / IoMT):**
  * Protokol bidirectional **ASTM / HL7 v2** ke mesin **Cepheid GeneXpert**, **BACTEC MGIT**, Hematologi, Kimia Klinik, dan AGD.
  * Protokol **DICOM MWL / C-STORE / DICOMweb** untuk X-Ray DR, CT-Scan, USG, serta enkapsulasi foto/video **Bronkoskopi** dan kurva/PDF **Spirometri** ke PACS/VNA.
  * Aliran data **IEEE 11073 SDC / HL7** dari Patient Monitor, Ventilator, dan Infusion Pump ke **ICU Flowsheet** (yang memasok timer akurat ventilator `96.71`/`96.72`).

### 4. Sinkronisasi dengan Domain Arsitektur Teknis & Tech Stack (`05-arsitektur-teknis-tech-stack-detail.md`)
* **Engine Formulir & Performa UX Klinis:** Membutuhkan *Metadata-Driven Dynamic JSON Schema Form Engine* (dengan dukungan versioning 25 tahun), target latensi antarmuka $< 100\text{ ms}$, navigasi *keyboard-first*, serta **Patient Context Banner Lock** + isolasi tab antar-pasien.
* **Model Konkurensi & Integritas Transaksi:** Memerlukan **Optimistic Locking (`version`)** pada penulisan CPPT/Asesmen agar dua dokter/perawat tidak saling menimpa, **Pessimistic/Advisory Lock** pada pemotongan batch FEFO farmasi dan booking slot OK/poli, serta **UUIDv7 + UTC + NTP/PTP sync** untuk ketepatan urutan kronologis medis (terutama IGD resusitasi, LCG, dan log BCMA).
* **Periferal Klinik & Local Print Agent:** Membutuhkan *Local Device/Print Daemon* ringan di PC unit layanan untuk pencetakan instan label **ZPL/TSPL** (gelang pasien SKP 1, label tabung spesimen lab, etiket DataMatrix UDD/ODD farmasi), struk ESC/POS antrean, pembacaan **e-KTP reader, kamera FRISTA, barcode scanner 2D, dan Signature Pad**, serta rendering dokumen **PDF/A-3** siap tempel TTE BSrE.
* **Ketahanan *Offline-First* / *Degraded Continuity Mode*:** Modul kritis (IGD Triase & Resusitasi, e-MAR/BCMA Rawat Inap, ICU Flowsheet, dan Depo Farmasi) wajib memiliki cache lokal terenkripsi (*IndexedDB/SQLite-WASM*) sehingga tim klinis tetap dapat melihat daftar alergi, obat aktif, dan mencatat TTV/pemberian obat saat jaringan terputus, dengan rekonsiliasi *idempotent* otomatis saat pulih.

### 5. Sinkronisasi dengan Domain Keamanan Siber, Infrastruktur HA & Visi 10 Tahun (`06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`)
* **Kontrol Akses Klinis (RBAC + ABAC) & *Break-the-Glass* (BTG):** Hak baca/tulis RME dibatasi secara dinamis pada hubungan perawatan aktif/unit layanan pasien (*care-team relationship*). Dalam kondisi gawat darurat IGD/Code Blue di luar unit, dokter dapat mengaktifkan **Break-the-Glass (BTG)** dengan wajib mengisi alasan klinis yang memicu *alert* instan ke Kepala RM/DPO, batas waktu akses otomatis, dan jejak audit forensik WORM.
* **Infrastruktur HA On-Premise 24/7 & Jaringan Klinis:** Layanan IGD, ICU, IBS, Farmasi/BCMA, dan Klinik Pagoda wajib berjalan penuh di klaster *on-premise High-Availability* (zero dependency terhadap koneksi internet ISP untuk operasi klinis inti!) didukung Wi-Fi klinis berkeandalan tinggi untuk tablet perawat BCMA & visite bedside.
* **Integrasi *On-Premise Medical AI* (Visi 2026–2036+):** Seluruh inferensi AI klinis dijalankan secara berdaulat (*on-premise/private GPU*) demi kepatuhan UU PDP:
  * **AI CAD Chest X-Ray & CT-Thorax TB:** Menampilkan skor probabilitas TB & *heatmap* langsung pada *Zero-Footprint DICOM Viewer* dokter Paru/IGD.
  * **Ambient Clinical AI (*Voice-to-SOAP* Bahasa Indonesia):** Membantu dokter mengisi SOAP terstruktur & draft SDKI-SLKI-SIKI dengan prinsip wajib *Human-in-the-Loop Sign-Off*.
  * **Predictive Clinical Analytics:** Model prediksi dini risiko sepsis/dekompensasi ICU serta prediksi risiko putus berobat (**LTFU TB-RO**) yang menyuntikkan sinyal peringatan terukur ke modul klinis tanpa memicu *alert fatigue*, serta keterlacakan hash bukti klinis pada *Immutable Claim Optimization Audit Trail* (selaras `06` & `10`).

### 6. Sinkronisasi dengan Domain Benchmark & Ekspansi Masa Depan (`09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`)
* **Kontrak Inti *Plug-and-Play* 29 Modul Ekspansi:** Seluruh modul masa depan (Klaster Kardiovaskular/Cath Lab, Onkologi/Kemoterapi/Radioterapi, BTKV/Code Stroke, Hemodialisa, Sleep Lab/PFT Lanjutan/Biobank, NICU III/Geriatri/Wound, hingga MCU Rebana/RS Pendidikan *Co-Sign* DPJP/Mobile Bus TB) mewarisi satu EMPI, CPOE+CDSS+BCMA, *WHO Checklist*, CPPT *append-only*, serta tata letak UX benchmark dunia (*SmartSet*, *Bedside Tablet*, *Command Center*, dan *PGHD Portal*) dari dokumen `02` tanpa menduplikasi data klinis inti.

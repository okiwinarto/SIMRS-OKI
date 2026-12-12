# Master Tata Kelola Keamanan Informasi, Kepatuhan Hukum, Pelindungan Data Pribadi & Anti-Fraud (SECURITY-COMPLIANCE)
**UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat — Rancangan SIMRS Jangka Panjang (2026–2036+ / Retensi 2051+)**

- **ID Dokumen:** `GOV-SEC-COMP-001`
- **Versi:** `v1.0.0-blueprint`
- **Tanggal Pengesahan:** 12 Desember 2026
- **Status:** Final / Mandatori Eksekusi SDLC (`ADR-001` s.d. `ADR-012` Terkunci)
- **Entitas Pengendali Data & Penyelenggara PSE Lingkup Publik:** UOBK RSD Sidawangi Provinsi Jawa Barat (Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon 45558; BLUD penuh Pemprov Jawa Barat berdasarkan Kepgub Jabar No. 900/Kep.1218-Yansos/2016 & Kepgub Jabar No. 445/Kep.41-Dinkes/2026)
- **Acuan Induk Terverifikasi:** [`00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md`](../research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md), [`01-regulasi-hukum-rme-pdp-akreditasi.md`](../research/01-regulasi-hukum-rme-pdp-akreditasi.md), serta [`ADR-001-to-012-DECISION-LOG.md`](../adr/ADR-001-to-012-DECISION-LOG.md)

---

## 1. Tujuan, Ruang Lingkup & Prinsip Mandatori

Dokumen ini menetapkan aturan eksekusi tata kelola keamanan informasi, kepatuhan hukum kesehatan, pelindungan data pribadi (UU PDP), akreditasi rumah sakit (STARKES 2024), tata kelola pembayaran BLUD, serta pencegahan kecurangan klaim JKN (*Anti-Fraud*) yang **mengikat secara teknis** seluruh pengembangan kode, infrastruktur, integrasi eksternal (*bridging*), dan operasi harian SIMRS UOBK RSD Sidawangi.

Setiap keputusan arsitektur dalam `v1.0.0-blueprint` wajib memenuhi enam prinsip dasar:
1. **Kedaulatan Data & On-Premises Sovereign:** Seluruh data kesehatan spesifik dan operasional inti berada di infrastruktur *on-premises* Indonesia (`Proxmox VE 9.3`, `Talos v1.14.8` / `RKE2`, `Ceph RGW/SeaweedFS`, `LTO-9`) sesuai `PP No. 71 Tahun 2019 Ps. 20` dan `ADR-001`.
2. **Auditabilitas Mutlak & Imutabilitas Medikolegal:** Rekam Medis Elektronik (RME) dan jejak klaim bersifat *append-only* (`Addendum`) dan dimeterai ke penyimpanan WORM (*Write-Once-Read-Many*) *COMPLIANCE Mode* + *Merkle Root* harian.
3. **Zero Trust & Minimisasi Hak Akses:** Tidak ada kepercayaan implisit antar-layanan maupun antar-pengguna; seluruh komunikasi antarkontainer memakai SPIFFE mTLS (`Cilium 1.20.5`), sedangkan hak akses data medis menggunakan kombinasi `Keycloak 26.8.2` + `Cerbos/OPA` RBAC/ABAC/DS4P.
4. **Anti-Fraud & Pemisahan Kewenangan Klinis vs Finansial:** DPJP memegang kedaulatan bukti klinis; Koder/TKMKB beroperasi dengan peran `READ_ONLY_CLAIM_EVIDENCE` tanpa kemampuan mengubah CPPT atau memicu bias *upcoding*.
5. **Privacy & Security by Design (PP 33/2026 & ISO 27701/27799):** RoPA hidup dan DPIA *Mandatory Gate* menjadi prasyarat pengaktifan fitur berisiko tinggi (AI Layer 2, MCU Korporasi HRD, Gateway Pembayaran `VLAN-55`, dan modul Wave 3–4).
6. **Kepatuhan Terukur Berbasis Gerbang CI/CD:** Tidak ada rilis produksi tanpa lolos *compliance gate*, uji penetrasi berkala, pemindaian rahasia di `OpenBao v2.7.3`, dan verifikasi aturan kebijakan `OPA/cel-go`.

---

## 2. Matriks Eksekusi Tenggat Hukum Aktif (2026–2051+)

| Tenggat Waktu Wajib | Instrumen Hukum & Pasal Acuan | Kewajiban Spesifik yang Mengikat SIMRS | Kontrol Teknis & Target Implementasi di RSD Sidawangi | Pemilik Akuntabel |
| :--- | :--- | :--- | :--- | :--- |
| **1 Januari 2027** | **SE Dirjen Kesehatan Lanjutan Kemenkes No. RS.01.04/D/8399/2026** (4 Desember 2026) | 100% pengisian RME DPJP (`<= 1x24 jam` Rawat Jalan/IGD; `<= 2x24 jam` pasca-pulang Rawat Inap); 100% kepatuhan 6 modul / 10 resource SATUSEHAT; 100% keselarasan `Encounter ID` SATUSEHAT dengan E-Klaim. | Timer SLA otomatis pada dasbor DPJP + eskalasi ke Ka. Komite Medis/Direktur Pelayanan; *hard pre-flight gate* pada `interop-hub` memblokir pengajuan E-Klaim jika `SATUSEHAT Encounter ID` belum `ACK`. | Ka. Instalasi SIMRS, Kepala RM, Komite Medis |
| **16 Januari 2027** | **PP No. 33 Tahun 2026** (12 Bab, 225 Pasal; Ps. 225 berlaku efektif 6 bulan pasca-pengundangan 16 Juli 2026) jo. **UU No. 27 Tahun 2022 (UU PDP)** | Penunjukan DPO/PPDP resmi; pemeliharaan RoPA; eksekusi DPIA untuk pemrosesan risiko tinggi; kesiapan notifikasi pelanggaran data `<= 3x24 jam`; mekanisme pelaksanaan hak subjek data; eksposur sanksi denda hingga `2%` pendapatan tahunan (`UU PDP Ps. 57`). | SK Direktur penetapan DPO/PPDP; dokumen RoPA & Template DPIA operasional di Bab 4 & Bab 5; aktivasi `Wazuh 4.14.11` + Playbook TTIS `<= 72 jam` di Bab 9; portal hak subjek data. | Direktur RS, DPO/PPDP, CISO/Ka. SIMRS |
| **Juni / Juli 2027** | **SEB 5 Lembaga** (30 Juli 2026: Kemenkes, KPK, Kemendagri, BPJS Kesehatan, BSSN) | Penerapan penuh kebijakan **"No RME, No Claim"** pasca-peluncuran SATUSEHAT RME (1 September 2026); klaim JKN wajib berbasis RME terstandar & terverifikasi integritasnya. | Penguncian bundel klaim digital (*Claim Evidence Bundle*): klaim JKN tidak dapat difinalisasi tanpa TTE BSrE Resume Medis, pengiriman SATUSEHAT sukses, dan lolos aturan `cel-go`/`OPA`. | Tim Casemix, `interop-hub`, Ka. Instalasi RM |
| **12 Juni 2028** | **Permenkes No. 6 Tahun 2026 tentang Rumah Sakit** (Ps. 83–84; pencabutan 21 PMK termasuk PMK 82/2013, 1171/2011, 3/2020, 40/2022, 755/2011, 49/2013) | Transisi tuntas 2 tahun ke klasifikasi RS berbasis kompetensi layanan (`Dasar/Madya/Utama/Paripurna`), kewajiban pencatatan & pelaporan terintegrasi ke SIKNAS, serta tata kelola organisasi/SDM terbarui. | Pemetaan kapabilitas layanan Paru/Tuberkulosis MDR-RO & spesialis pada master faskes; migrasi laporan RL/SIRS ke skema SIKNAS terbaru pada `interop-hub`; *feature flag* struktur komite sesuai PMK 6/2026. | Direktur RS, Bagian Perencanaan & Hukum |
| **2027–2029 (Wave 2)** | **PCI-DSS v4.0.1**, **SNAP BI**, **Permendagri 79/2018**, **KMK 951/2026**, **UU PDP Ps. 34** | Isolasi pembayaran kartu di `VLAN-55` (`SAQ A` Req 6.4.3 & 11.6.1 / `SAQ P2PE-HW`); rekonsiliasi RKUD Bank BJB; lulus DPIA sebelum mengaktifkan AI Layer 2 NLP & Portal MCU Korporasi HRD. | Penambahan `VLAN-55` terpisah mutlak dari jaringan klinis; penandatanganan *DPIA Approval Gate* untuk `mod_mcu.*` & AI Layer 2 (`ADR-003`, `ADR-005`); verifikasi kontrak *Hosted Payment* & EDC P2PE. | Bendahara Penerimaan BLUD, DPO/PPDP, Ka. SIMRS |
| **2026–2051+ (Siklus 25 Tahun)** | **PMK No. 24 Tahun 2022 Ps. 39** & **UU PDP Ps. 43, 44, 50** | Kewajiban retensi RME aktif & inaktif minimal **25 tahun** sejak kunjungan terakhir + mekanisme pemusnahan legal dengan Berita Acara resmi tanpa melanggar prinsip minimisasi UU PDP. | Tiering penyimpanan otomatis `Hot NVMe (0–5 thn)` -> `Warm Ceph S3 WORM (5–15 thn)` -> `Cold LTO-9 Dual-Copy (15–25+ thn)`; status `LEGAL_HOLD_RESTRICTED_ARCHIVE` jika pasien mengajukan penghapusan akun portal. | Kepala RM, DPO/PPDP, Infra Lead |

---

## 3. Operasionalisasi 15 Larangan Keras ("Hard Red Lines") dalam Desain & Kode

Setiap larangan berikut bersifat **mutlak (*non-negotiable*)**. Pelanggaran terhadap salah satu butir memicu pemblokiran otomatis pada tingkat infrastruktur/aplikasi serta menjadi temuan kritis (*blocker*) pada tinjauan kode dan audit kepatuhan.

| No | Larangan Keras (Red Line) & Dasar Hukum | Bentuk Pelanggaran yang Dicegah | Implementasi Kontrol Teknis & Kebijakan di SIMRS | Gerbang Verifikasi Audit & CI/CD |
| :--- | :--- | :--- | :--- | :--- |
| **RL-01** | **Zero Data Kesehatan di Cloud Publik Luar Negeri**<br>(`PP 71/2019 Ps. 20`, `UU PDP Ps. 56`, `ADR-001`) | Mengirim payload pasien, teks CPPT, gambar DICOM, atau token identik ke API LLM publik/cloud di luar yurisdiksi RI. | Kebijakan egres `Cilium 1.20.5` memblokir semua trafik keluar non-whitelist dari `VLAN-10/20/30`; seluruh LLM/OCR berjalan lokal *on-prem*; `OpenBao v2.7.3` dilarang menyimpan kredensial SaaS AI asing. | Uji kebijakan egress `Cilium` otomatis di staging; audit statis konfigurasi `OpenBao` & variabel lingkungan tiap rilis. |
| **RL-02** | **Zero Hard-Delete / Overwrite RME**<br>(`PMK 24/2022 Ps. 26 & 39`, `KMK 1596/2024 MRMIK`) | Mengubah/menghapus catatan medis secara diam-diam (`SQL UPDATE/DELETE`) setelah periode pengisian `<= 2x24 jam` atau menghapus rekam medis < 25 tahun. | Izin peran DB aplikasi (`PostgreSQL 18`) mencabut hak `DELETE` & `UPDATE` pada tabel klinis pasca-kunci `48 jam`; koreksi hanya via baris `Addendum` baru ber-TTE; ekspor WORM S3 `COMPLIANCE Mode`. | *Migration linter* memblokir skrip migrasi yang menambah perintah `DELETE` tanpa jalur Berita Acara Pemusnahan >25 thn. |
| **RL-03** | **Zero Edit/Hapus Resep & Klaim Pasca-Dispensasi/Kunci**<br>(`PMK 24/2022 Ps. 29`, `PMK 16/2019`, `PMK 30/2022`) | Mengubah jumlah/jenis obat pada e-Resep yang sudah diserahkan farmasi atau mengubah berkas klaim yang sudah terkunci. | Transisi mesin status transaksi bersifat satu arah (*immutable ledger*); pembatalan obat wajib lewat dokumen **Retur / Reversal Farmasi** bertaut ke resep asli; log tertulis ke `audit` + WORM. | Audit integritas rantai *hash* transaksi farmasi dan *ledger* klaim bulanan. |
| **RL-04** | **Zero Pembayaran Non-RKUD Bank BJB**<br>(`Permendagri 79/2018 Ps. 51 & 70`, `SNAP BI`) | Menyalurkan dana pembayaran pasien/penjamin ke rekening penampungan pribadi, dompet digital non-resmi, atau di luar RKUD Bank BJB. | Konfigurasi rekening tujuan pada modul kasir & `SNAP BI` terkunci di `OpenBao` dengan otorisasi ganda (Bendahara Penerimaan + Direktur Keuangan BLUD); *auto-settlement* ke RKUD Bank BJB H+0/H+1; cek `X-EXTERNAL-ID` (HTTP 409). | Rekonsiliasi harian otomatis kasir SIMRS ↔ Mutasi Rekening Koran Bank BJB dengan ambang toleransi selisih `Rp 0`. |
| **RL-05** | **Zero Dokumen Medikolegal Tanpa TTE Tersertifikasi**<br>(`UU 1/2024 Ps. 5, 11, 13`, `PMK 24/2022`) | Menerbitkan Resume Medis pulang, Surat Keterangan Medis/Visum/e-ICV, e-Resep Narkotika/Psikotropika, atau Informed Consent elektronik tanpa TTE BSrE. | Integrasi `interop-hub` ke layanan BSrE BSSN wajib pada alur finalisasi dokumen medikolegal; `Typst 0.15.1` menanamkan segel TTE PAdES + QR verifikasi hash SHA-256 + penanda waktu otoritatif. | Sampel audit kuartalan MRMIK 100% dokumen final memiliki validasi sertifikat BSrE aktif (*LTV / OCSP*). |
| **RL-06** | **Zero Ekspose Rahasia Medis via PPID / Portal KIP**<br>(`UU KIP 14/2008 Ps. 17(h)(2) & 18(2)`, `UU 17/2023 Ps. 296`) | Membuka riwayat penyakit, identitas pasien, atau rincian billing individu melalui layanan keterbukaan informasi publik atau dasbor eksekutif tanpa anonimisasi. | Dasbor eksekutif & pelaporan KIP (`ClickHouse 26.8 LTS`) hanya mengonsumsi tabel teragregasi (*k-anonymity*) tanpa kolom NIK, Nama, No. RM, maupun alamat; pelepasan informasi individu wajib modul resmi + surat kuasa tertulis/penetapan pengadilan. | Pemindaian skema *analytics* dari PII langsung (*PII schema guard*) pada pipeline ETL ke ClickHouse. |
| **RL-07** | **Zero Akses Data Sensitif (TB-MDR/HIV/Psikiatri/Obgyn) Tanpa DS4P**<br>(`UU PDP Ps. 4(2)`, `KMK 1596/2024 MRMIK 10`, `PMK 67/2016`) | Membiarkan staf pendaftaran umum atau poli non-terkait membaca hasil tes HIV, status TB-MDR/TB-RO Pagoda, atau konseling sensitif tanpa relasi perawatan aktif. | Penandaan label sensitivitas FHIR/DS4P (`N`, `R`, `V`) pada rekaman klinis; `Cerbos/OPA` memverifikasi Care Team aktif; akses darurat lintas unit wajib jalur **Break-the-Glass (BTG)** dengan *step-up MFA* & alasan tertulis. | Peninjauan log BTG oleh DPO/Kepala RM dalam `< 24 jam`; peringatan *real-time* ke `Wazuh 4.14.11`. |
| **RL-08** | **Zero Pengajuan Klaim Lewat SLA & Mismatch SATUSEHAT**<br>(`SE RS.01.04/D/8399/2026`, `SEB 5 Lembaga 2026`) | Mengajukan klaim E-Klaim ketika RME belum ditandatangani DPJP atau tanpa `Encounter ID` SATUSEHAT yang sinkron. | Gate pra-pengajuan di modul Casemix memeriksa status *Final Signed* RME (`<=1x24h` RJ/IGD, `<=2x24h` RI) dan status `200 OK` 10 resource SATUSEHAT sebelum paket dikirim ke `ns-eklaim-grouper`. | Dasbor kepatuhan SLA RME harian & laporan rasio paritas `Encounter ID` SATUSEHAT ↔ E-Klaim (target 100%). |
| **RL-09** | **Zero Penyimpanan Data Kartu Pembayaran di Server SIMRS**<br>(`PCI-DSS v4.0.1`) | Menyimpan nomor kartu penuh (PAN), CVV/CVC, Track Data, atau PIN nasabah pada database PostgreSQL, log aplikasi, maupun cache Valkey. | Isolasi penuh ke `VLAN-55` (Wave 2) via skema `SAQ A` (*Hosted Payment Page* + kebijakan `Req 6.4.3` & `11.6.1` CSP/SRI) atau `SAQ P2PE-HW` untuk EDC; pola Luhn/PAN disensor di log agregator. | Audit jaringan segmentasi `VLAN-55` dan pemindaian pola PAN/CVV pada seluruh penyimpanan log oleh `Wazuh`. |
| **RL-10** | **Zero Ekspose Diagnosis Rinci ke HRD pada MCU Korporasi**<br>(`Per-02/MEN/1980`, `PP 88/2019`, `UU PDP Ps. 4`) | Mengirimkan rincian hasil lab, foto toraks/TCM, atau diagnosis klinis pekerja langsung ke akun HRD perusahaan pemesan MCU. | Portal HRD pada modul `mod_mcu.*` (Wave 2, wajib DPIA) hanya menerima sertifikat **Laik Kerja (*Fit / Fit with Restriction / Unfit*)** dan statistik agregat perusahaan; hasil klinis rinci hanya ke akun pasien & dokter perusahaan berizin. | Uji penetrasi kontrol akses BOLA/IDOR pada API `mod_mcu.*` & persetujuan DPIA Gate #2 sebelum *go-live*. |
| **RL-11** | **Zero Pelanggaran Kelas 3/PBI Naik VIP & Standar KRIS**<br>(`PMK 3/2023 Ps. 48`, `Perpres 59/2024 Ps. 46A & 103B`) | Mengizinkan peserta PBI/hak Kelas 3 naik kelas ke VIP/di atas Kelas 1, atau memungut selisih VIP > 75% tarif Kelas 1, atau mengisi tempat tidur melampaui kapasitas KRIS. | Aturan validasi `cel-go v0.31.0` / `OPA v1.23.1` pada modul admisi & kasir melakukan *hard-block* kenaikan kelas VIP bagi PBI/Kelas 3 serta mengunci plafon selisih `<= 75%` tarif INA-CBG Kelas 1; master tempat tidur dipetakan terhadap 12 kriteria KRIS. | Pengujian unit & integrasi mesin aturan pada setiap pembaruan tabel tarif/regulasi JKN. |
| **RL-12** | **Zero Layanan Radiologi/HD/AI-SaMD Tanpa Izin Aktif**<br>(`BAPETEN PP 33/2007, 4/2020, 4/2024`, `PMK 812/2010`, `KMK 951/2026`) | Mengizinkan order pemeriksaan modalitas radiasi berizin BALIS-OSS kadaluarsa atau mengaktifkan fitur AI sebagai diagnostik otonom (SaMD) tanpa izin edar. | Master alat radiologi menyimpan masa berlaku sertifikat BAPETEN & PPR aktif; order diblokir otomatis bila izin kedaluwarsa. Fitur AI dibatasi ketat pada **Layer 1 & Layer 2 (Advisory pasif)** sesuai `ADR-003`; modul SaMD ditolak di produksi tanpa nomor izin edar `KMK 951/2026`. | Audit periodik master izin BALIS-OSS & pemeriksaan berkala kode terhadap daftar fitur AI aktif di `Flipt 1.62.1`. |
| **RL-13** | **Zero Double Billing Antar-Penjamin Multi-Payer**<br>(`PMK 16/2019`, `UU 33 & 34/1964`, `Perpres 7/2019`, `POJK 36/2025`) | Menagihkan episode perawatan yang sama secara ganda ke BPJS Kesehatan, Jasa Raharja (`JR-Care`), BPJS Ketenagakerjaan (`e-PLKK`), Skema Non-BPJS Jabar, dan Asuransi Swasta. | Mesin *Coordination of Benefit (CoB)* mewajibkan satu penjamin primer terkunci per garis tagihan & bukti resmi `Surat Jaminan / Penolakan` penjamin primer sebelum porsi penjamin sekunder dibuka. | Rekonsiliasi silang nomor SEP/klaim antar-penjamin sebelum ekspor tagihan bulanan. |
| **RL-14** | **Zero Training AI / Riset Pendidikan Tanpa De-Identifikasi & Etik**<br>(`UU PDP`, `ISO/IEC 42001`, `KMK 951/2026`, `Permenkes Pendidikan`) | Melatih model AI/NLP atau mempublikasikan data penelitian menggunakan data pasien teridentifikasi tanpa de-identifikasi tervalidasi & persetujuan Komite Etik. | Jalur ekstraksi data riset (`mod_academic` dormant Wave 3–4 & eksperimen AI) wajib melewati skrip penghapusan 18 pengenal HIPAA/UU PDP + persetujuan Komite Etik terverifikasi; catatan peserta didik wajib mekanisme **Co-Sign DPJP**. | Audit dataset pelatihan & pemeriksaan catatan `Co-Sign` pada modul pendidikan saat aktif kelak. |
| **RL-15** | **Zero Fraud Klaim & Bias Upcoding dalam Optimalisasi Klaim JKN**<br>(`PMK 16/2019`, `PMK 26/2021`, `PMK 3/2023`, `SE 936/2025`, `KMK 177/2026`) | Praktik *upcoding*, *phantom billing*, *services unbundling*, *cloning* CPPT, *inflated bills*, *readmission* artifisial, atau menampilkan simulasi tarif Rupiah dan *leading query* ke DPJP. | **1) 4 Syarat Kumulatif Wajib** sebelum usulan kode/Special CMG dapat diklaim: (a) tertulis eksplisit di CPPT/Asesmen DPJP, (b) terbukti hasil penunjang objektif (Lab/TCM/Radiologi/Spirometri/Bronkoskopi), (c) terdapat terapi/tindakan terverifikasi di e-MAR/laporan tindakan, (d) patuh aturan `ICD-10 2010`, `ICD-9-CM 2010`, `PMK 26/2021` (`MB1–MB5`) & `iDRG` 7-digit (`CL 0–4`).<br>**2) Batas UI/AI:** Dilarang menampilkan simulasi nilai Rupiah klaim pada layar DPJP (*Prevent Upcoding Bias*); dilarang *leading query* atau *auto-add diagnosis*; Koder/TKMKB memakai role `READ_ONLY_CLAIM_EVIDENCE`.<br>**3) Jejak Audit:** Semua klarifikasi DPJP↔Koder & grouping `ns-eklaim-grouper` tercatat permanen di `audit.claim_optimization_ledger` + WORM. | Audit Anti-Fraud triwulanan oleh TKMKB/SPI atas sampling klaim ber-CC tinggi, *Special CMG*, dan log `audit.claim_optimization_ledger`. |

---

## 4. Record of Processing Activities (RoPA) Operasional (`UU PDP Ps. 31` & `PP 33/2026`)

Tabel di bawah merupakan **Daftar Kegiatan Pemrosesan Data Pribadi (RoPA) Operasional Resmi** untuk UOBK RSD Sidawangi yang dikelola oleh **Petugas Pelindung Data Pribadi (DPO/PPDP)** dan dimutakhirkan minimal setiap 6 bulan atau setiap perubahan arsitektur modul.

| ID Proses | Aktivitas Pemrosesan | Kategori Data Pribadi (`UU PDP Ps. 4`) | Subjek Data | Dasar Pemrosesan Sah (`UU PDP Ps. 20` & UU Sektoral) | Penerima / Transfer Data | Lokasi Penyimpanan & Isolasi | Masa Retensi & Mekanisme Akhir |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **ROPA-01** | Registrasi, Identifikasi IHI, Antrean & Admisi Pasien (IGD, RJ, RI) | Umum (NIK, Nama, Alamat, No. HP, Kontak Darurat) & Spesifik (Biometrik antrean/foto identitas opsional, Status JKN) | Pasien, Wali/Keluarga Pasien | Kewajiban Hukum (`UU 17/2023`, `PMK 24/2022`), Kepentingan Pelayanan Kesehatan, Persetujuan Eksplisit (untuk biometrik opsional) | Kemenkes SATUSEHAT (MPI/IHI), BPJS Kesehatan (`VClaim/Antrol`) | `VLAN-10` PostgreSQL 18 (enkripsi disk + kolom sensitif via `OpenBao`) | Mengikuti siklus aktif+inaktif RME **25 tahun** sejak kunjungan terakhir; token antrean sementara dihapus `<= 30 hari`. |
| **ROPA-02** | Pelayanan Klinis RME, CPPT, Asesmen, & Layanan Khusus Paru (Pagoda TB-MDR/RO, Bronkoskopi, Spirometri, ICU, IGD, VK) | **Data Spesifik Kesehatan** (diagnosis, riwayat alergi, catatan TB/HIV/Obgyn bertag DS4P `R`/`V`, laporan operasi/tindakan, resume medis) | Pasien Rawat Jalan, IGD, & Rawat Inap | Pelayanan Kesehatan & Kewajiban Hukum (`UU 17/2023 Ps. 296`, `PMK 24/2022`), Kepentingan Vital (IGD darurat) | Kemenkes SATUSEHAT (6 modul / 10 resource), BSrE BSSN (hash/metadata TTE), Faskes Rujukan via `SISRUJUK` | `VLAN-10` PostgreSQL 18 + `Ceph S3 WORM COMPLIANCE` & Vault `LTO-9` (`VLAN-60`) | **Minimal 25 tahun** sejak kunjungan terakhir (`PMK 24/2022 Ps. 39`), termasuk transisi *Cold Archive* `LTO-9` setelah tahun ke-15; pemusnahan hanya via Berita Acara Resmi. |
| **ROPA-03** | Penunjang Diagnostik (LIS, PACS DICOM Radiologi, TCM/GeneXpert) & Farmasi (e-Resep, e-MAR, Obat Program TB) | **Data Spesifik Kesehatan** (citra radiologi DICOM, hasil lab mikrobiologi/patologi, riwayat pengobatan & narkotika/OAT) | Pasien | Pelayanan Kesehatan & Kewajiban Hukum (`PMK 24/2022`, `BAPETEN PP 33/2007`, `UU Narkotika`) | SATUSEHAT (`DiagnosticReport`, `MedicationDispense`), SIPNAP (pelaporan agregat/regulasi narkotika), `SITB` (hasil TCM/TB) | `VLAN-30` (IoMT/Orthanc PACS) + `VLAN-10` DB + Ceph S3 Tiering | Citra PACS & hasil penunjang mengikuti masa retensi **25 tahun** (tiering Hot -> Ceph Warm -> LTO-9 Cold); log alat IoMT/HL7 raw dibersihkan setelah `3 tahun` pasca-verifikasi. |
| **ROPA-04** | Layanan Telemedisin Resmi (RS-ke-Pasien & Konsultasi Antar-Faskes) | **Data Spesifik Kesehatan** (telekonsultasi video/audio metadata, foto lesi klinis, e-Resep terenkripsi) + Umum | Pasien, Dokter Mitra Faskes | Persetujuan Eksplisit Pasien (`PP 28/2024`, `UU PDP Ps. 20(2)(a)`) & Pelayanan Kesehatan | Kemenkes SATUSEHAT (`Encounter Telemedicine`), Apotek internal RSD Sidawangi | `VLAN-10/20` (WebRTC on-prem terenkripsi SRTP/DTLS); transkrip/ringkasan ke RME | Ringkasan/catatan konsultasi masuk ke RME (**25 tahun**); rekaman audio/video mentah (bila direkam dengan izin eksplisit) disimpan maks **90 hari** atau diarsipkan khusus medikolegal. |
| **ROPA-05** | Manajemen Klaim Multi-Payer & Optimalisasi Klaim JKN (`E-Klaim NCC`, `JR-Care`, `e-PLKK`, Non-BPJS Jabar, Asuransi Swasta) | **Data Spesifik Kesehatan** (resume klinis, kode ICD-10/ICD-9-CM/iDRG, nilai klaim) + Data Identitas/Kepesertaan | Pasien Peserta JKN, Korban Kecelakaan, Pekerja JKK/PAK, Pasien Non-BPJS Jabar | Kewajiban Hukum & Kontrak Penjaminan (`PMK 26/2021`, `PMK 3/2023`, `SEB 5 Lembaga 2026`, `UU 33 & 34/1964`, `PP 44/2015`, `POJK 36/2025`) | BPJS Kesehatan (`E-Klaim NCC`), PT Jasa Raharja (`JR-Care`), BPJS TK (`e-PLKK`), Dinkes Pemprov Jabar, Asuransi Rekanan (dengan surat kuasa/CoB) | `VLAN-10` (`ns-eklaim-grouper` terisolasi mTLS) + `audit.claim_optimization_ledger` | Arsip transaksi keuangan & klaim BLUD disimpan minimal **10 tahun** (`UU Dokumen Perusahaan` & `SAP Akrual`), sedangkan bukti klinis penyerta mengikuti RME **25 tahun**. |
| **ROPA-06** | Sistem Pembayaran Digital BLUD & Rekonsiliasi RKUD Bank BJB (`SNAP BI` & `PCI-DSS v4.0.1`) | Data Keuangan/Transaksi (VA, QRIS ref, kode otorisasi pembayaran ter-tokenisasi; **NOL PAN/CVV**) + Umum (Nama/NIK Pembayar) | Pasien, Penanggung Jawab Biaya | Pelaksanaan Perjanjian & Kewajiban Hukum Keuangan Daerah (`Permendagri 79/2018`, `PP 71/2010`, `PADG 23/15/2021`) | Bank BJB (RKUD via `SNAP BI`), Penyedia Gateway Pembayaran Tersertifikasi PCI-DSS (redirect `SAQ A` / EDC `P2PE-HW`) | `VLAN-55` (terpisah total di Wave 2) + Ledger Keuangan BLUD `VLAN-10` | Bukti transaksi akuntansi & rekonsiliasi keuangan BLUD disimpan **10 tahun** sesuai ketentuan pemeriksaan BPK & SAP Akrual; data tokenisasi gateway mengikuti siklus validasi transaksi. |
| **ROPA-07** | Portal MCU Korporasi & Layanan Kesehatan Kerja Hiperkes *(Wave 2 — Wajib DPIA Gate #2)* | **Data Spesifik Kesehatan** (hasil uji laboratorium kerja, audiometri/spirometri pekerja) + Data Kepegawaian Korporasi | Pekerja / Peserta MCU Korporasi | Pelaksanaan Perjanjian MCU & Kewajiban Hukum Kesehatan Kerja (`Per-02/MEN/1980`, `PP 88/2019`); **Persetujuan Eksplisit** untuk pelepasan rincian non-laik-kerja | Perusahaan Pemberi Kerja (**hanya sertifikat *Fit/Unfit* & agregat anonim**); Dokter Perusahaan berizin & Pasien (hasil lengkap) | `VLAN-10` (`mod_mcu.*` terisolasi tenant perusahaan dengan ABAC ketat) | Rekam medis MCU disimpan **25 tahun** (`PMK 24/2022`, minimal **30 tahun** untuk paparan risiko karsinogenik/asbes kerja sesuai praktik K3); akses portal HRD kadaluarsa dalam **1 tahun**. |
| **ROPA-08** | Fitur AI Layer 2 *Advisory NLP* (Peringkas/Saran Koding Pasif) & OCR Tesseract Dokumen Eksternal *(Wave 2 — Wajib DPIA Gate #1)* | **Data Spesifik Kesehatan** (teks CPPT/asesmen terproses sementara, pindaian rujukan eksternal) | Pasien & Dokter Pengisi (jejak interaksi saran) | Kepentingan Pelayanan Kesehatan & Optimalisasi Mutu Internal (`ADR-003` — murni penunjang pasif *Human-in-the-Loop*) | **TIDAK ADA transfer eksternal** (100% pemrosesan *on-premises* GPU/CPU lokal RSD Sidawangi) | `VLAN-10` klaster AI lokal; bebas penyimpanan persisten teks mentah di cache inferensi (`Valkey` TTL 0/memory-only) | Dokumen rujukan hasil OCR yang diverifikasi masuk ke RME (**25 tahun**); jejak audit saran NLP ke `audit.claim_optimization_ledger` disimpan **10 tahun**; cache inferensi sementara terhapus otomatis `<= 24 jam`. |
| **ROPA-09** | Pelaporan Wajib Negara, Surveilans Epidemiologi & Perizinan (`SITB`, `SIRS`, `SIRANAP`, `e-ICV`, `BALIS-OSS`, `INM/IKP`, `SIPD`) | **Data Spesifik Kesehatan** (kasus TB/MDR, vaksinasi internasional e-ICV, insiden keselamatan) + Data Agregat Mutu & Keuangan | Pasien Terinfeksi/Vaksinasi, Pelaku Pelaporan Nakes | Kewajiban Hukum Pemerintah & Kepentingan Umum Kesehatan Masyarakat (`PMK 67/2016`, `PMK 6/2026`, `PMK 30/2022`, `PMK 11/2017`, `UU 17/2023`) | Kemenkes (`SITB`, `SIKN`, `SINKARKES`, `KNKP`), BKK/Karantina, BAPETEN (`BALIS-OSS`), Pemprov Jabar (`SIPD`/BPKAD) | `VLAN-20` (`interop-hub` antrean keluar terenkripsi + log respons) | Salinan jejak pengiriman & *payload* konfirmasi integrasi disimpan **10 tahun** (atau **25 tahun** untuk sertifikat e-ICV/data RME terkait). |
| **ROPA-10** | Manajemen SDM, Kredensial Profesi, Remunerasi (`Pergub 33/2023`), & TPP (`Pergub 67/2023`) | Umum (NIP, NIK, NPWP, Rekening BJB Pegawai), Data Kepegawaian & Kredensial (STR, SIP, SPK/RKK, sertifikat BSrE, catatan kinerja/jasa medis) | ASN, PPPK, & Pegawai Non-ASN BLUD RSD Sidawangi | Kewajiban Hukum Kepegawaian & Kontrak Hubungan Kerja (`UU PDP Ps. 20(2)(b)/(c)`, `KMK 1596/2024 KPS`) | BKD Pemprov Jabar, BPKAD, Bank BJB (payroll), Kemenkes (`SISDMK`), BSrE BSSN (registrasi sertifikat TTE nakes) | `VLAN-10` skema HR/Payroll terenkripsi (terpisah RBAC dari skema klinis) | Arsip kepegawaian & daftar gaji/remunerasi disimpan **10–30 tahun** pasca-pensiun/berhenti sesuai retensi kepegawaian Pemda/ANRI. |
| **ROPA-11** | Keamanan Siber, Pemantauan SIEM, Peninjauan *Break-the-Glass* & Manajemen Backup Imutabel | Metadata Teknis (IP, SID, user-agent, query log, kejadian BTG), serta salinan cadangan terenkripsi seluruh data di atas | Seluruh Pengguna SIMRS & Subjek Data | Kewajiban Hukum Keamanan Sistem Elektronik & Pelindungan Data (`UU PDP Ps. 35`, `PP 71/2019`, `Perban BSSN 8/2020`) | Internal TTIS/CISO/DPO; dalam insiden P1 ke `Health-CSIRT`, `JabarProv-CSIRT`, & `Lembaga PDP` | `VLAN-10` (`OpenBao`, Ceph S3 WORM) & `VLAN-60` (`Wazuh 4.14.11` / `Suricata 8.0.8` / *Pull-Based Air-Gap Backup* `LTO-9`) | Log keamanan SIEM & jejak audit BTG disimpan minimal **5 tahun** (*online*) + arsip **10 tahun**; salinan cadangan mengikuti retensi sumber (maks **25 tahun** untuk snapshot RME). |

---

## 5. Data Protection Impact Assessment (DPIA) — Template & Mandatory Gate (`UU PDP Ps. 34`)

### 5.1 Daftar Pemrosesan Wajib Lulus DPIA Gate
Sesuai `UU PDP Ps. 34` dan `PP 33/2026`, proyek atau fitur pada daftar berikut **DILARANG diaktifkan di lingkungan produksi** (`Flipt 1.62.1` flag wajib `OFF`) sebelum Dokumen DPIA disetujui dan ditandatangani oleh seluruh Pejabat Gate:
1. **DPIA-GATE-01 (Pra-Aktivasi Wave 2):** Modul **AI Layer 2 Advisory NLP / ICD Suggestion & OCR Dokumen** (`ADR-003`) — mengevaluasi risiko halusinasi AI, bias *upcoding*, paparan data teks bebas CPPT, dan keamanan *pipeline* GPU lokal.
2. **DPIA-GATE-02 (Pra-Aktivasi Wave 2):** Modul **Portal MCU Korporasi & Hiperkes (`mod_mcu.*`)** (`ADR-005`) — mengevaluasi risiko kebocoran data diagnostik spesifik karyawan kepada divisi HRD perusahaan.
3. **DPIA-GATE-03 (Pra-Aktivasi Wave 2):** **Payment Hub / Gateway `VLAN-55` (`PCI-DSS v4.0.1`) & Portal Ekspansi Pasien/Telemedisin** — mengevaluasi keamanan transaksi keuangan & autentikasi publik.
4. **DPIA-GATE-04 (Pra-Aktivasi Wave 3–4):** Modul **Biobank/Genomik Paru (`mod_genomics`)**, **Riset Pendidikan (`mod_academic`)**, dan **Klinik Bergerak (`mod_mobile_clinic`)** (`ADR-005`) — data genetik memiliki risiko identifikasi keluarga biologis seumur hidup.

### 5.2 Template Operasional DPIA UOBK RSD Sidawangi

```markdown
# FORMULIR PENILAIAN DAMPAK PELINDUNGAN DATA PRIBADI (DPIA)
**UOBK RSD SIDAWANGI PROVINSI JAWA BARAT**

## A. Identitas & Ringkasan Proyek
- **Kode DPIA / Tanggal:** DPIA-[YYYY]-[NNN] | [DD Bulan YYYY]
- **Nama Fitur / Sistem / Perubahan:** [Nama Modul / Fitur & ID RoPA Terkait]
- **Pemilik Proses (Business Owner):** [Jabatan / Nama]
- **Penanggung Jawab Teknis:** [Ka. Instalasi SIMRS / Tech Lead]
- **Pemicu Wajib (`UU PDP Ps. 34`):** [ ] Pemrosesan Otomatis/AI  [ ] Data Spesifik Skala Luas  [ ] Pihak Ketiga/HRD  [ ] Teknologi Baru (`VLAN-55`/Biobank)

## B. Pemetaan Aliran Data (*Data Flow*) & Kebutuhan (*Necessity & Proportionality*)
1. **Jenis Data Pribadi yang Diproses (Umum & Spesifik):** [Daftar kolom DB/resource FHIR yang diakses]
2. **Dasar Hukum Sah (`UU PDP Ps. 20`):** [Sebutkan pasal UU PDP & UU Sektoral/PMK]
3. **Aliran Data End-to-End (Sumber -> Proses -> Simpan -> Hapus):** [Lampiran diagram aliran & VLAN terkait]
4. **Uji Proporsionalitas:** Mengapa pemrosesan ini tidak dapat dicapai dengan data yang lebih minim atau teranonimisasi sepenuhnya?

## C. Matriks Penilaian Risiko terhadap Hak & Kebebasan Subjek Data
*(Skor Kemungkinan 1–5 × Skor Dampak 1–5: Rendah 1–5 | Sedang 6–12 | Tinggi 15–19 | Kritis 20–25)*
| ID Risiko | Skenario Ancaman / Kebocoran / Bias | Dampak ke Pasien/Karyawan | Skor Awal (K×D) | Kontrol Mitigasi Teknis & Organisasional | Skor Sisa (Residual) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R-01 | [Contoh: HRD membaca diagnosis TB pekerja pada portal MCU] | Diskriminasi kerja & pelanggaran UU PDP Ps. 4 | [mis. 4×5=20 Kritis] | Isolasi schema `mod_mcu`, output HRD dikunci hanya `Fit/Unfit`, uji BOLA CI/CD | [mis. 1×5=5 Rendah] |
| R-02 | [Contoh: LLM lokal memberi leading diagnosis non-bukti di CPPT] | Bias upcoding & temuan Anti-Fraud PMK 16/2019 | [mis. 4×4=16 Tinggi] | Hanya advisory pasif di panel terpisah, tanpa nilai Rp, wajib 4 bukti kumulatif | [mis. 1×4=4 Rendah] |

## D. Verifikasi Kepatuhan Wajib Sebelum Go-Live
- [ ] Seluruh pemrosesan berlangsung di infrastruktur on-prem Indonesia (`PP 71/2019`).
- [ ] Tidak ada skor **Risiko Sisa (Residual Risk) >= 15 (Tinggi/Kritis)** yang belum disetujui atau dimitigasi.
- [ ] Kebijakan `Cerbos/OPA`, `Cilium`, & pencatatan audit WORM telah diuji di lingkungan staging.
- [ ] Dokumen persetujuan (*informed consent*) / pemberitahuan privasi pasien telah diperbarui.

## E. Keputusan Gerbang Persetujuan (*Mandatory Approval Gate*)
- **Status Keputusan:** [ ] **APPROVED** (Lulus Produksi) | [ ] **CONDITIONAL** (Wajib Uji Ulang) | [ ] **REJECTED** (Dilarang Aktif)
- **Syarat & Tenggat Penyelesaian (jika Conditional):** [Uraian syarat konkret]

| Peran Penandatangan Gate | Nama Lengkap & NIP | Keputusan | Tanggal & TTE BSrE |
| :--- | :--- | :--- | :--- |
| **1. DPO / PPDP UOBK RSD Sidawangi** | [Diisi pejabat SK] | [Setuju/Tolak] | [TTE BSrE] |
| **2. Ka. Instalasi SIMRS / CISO** | [Diisi pejabat SK] | [Setuju/Tolak] | [TTE BSrE] |
| **3. Ketua Komite Medis / Etik** *(wajib untuk AI/Klinis)* | [Diisi pejabat SK] | [Setuju/Tolak] | [TTE BSrE] |
| **4. Direktur UOBK RSD Sidawangi** *(Otorisasi Final)* | [Diisi pejabat SK] | [Setuju/Tolak] | [TTE BSrE] |
```

---

## 6. Tata Kelola Zero Trust IAM, DS4P, Break-the-Glass & Peran Akses Klaim

### 6.1 Identitas, Autentikasi & Manajemen Sesi (`Keycloak 26.8.2`)
- **Identitas Tunggal & Siklus Hidup:** Integrasi kepegawaian BLUD/ASN otomatis menonaktifkan akun dalam `<= 15 menit` apabila pegawai mutasi, pensiun, atau dicabut Surat Tugas/SIP-nya (`KMK 1596/2024 KPS`).
- **Autentikasi Kuat & Kontekstual:**
  - Administrator infrastruktur (via Bastion FIDO2 `VLAN-60`), Pengelola `OpenBao` (`VLAN-10`), Tim TTIS, dan DPO wajib **MFA FIDO2/WebAuthn hardware token**.
  - DPJP, Dokter IGD, Apoteker Penanggung Jawab, dan Perawat pada stasiun kerja klinis (`VLAN-40`) mendukung **Passkey/FIDO2** atau **Smartcard/NFC Tap-Card + PIN** untuk pergantian jaga cepat tanpa meninggalkan sesi terbuka.
  - Batas *idle timeout* ketat: **`120–180 detik (2–3 menit)`** pada terminal terbuka IGD/Nurse Station/Depo Farmasi; **`15 menit`** pada stasiun kerja kantor/manajemen; **`0` sesi persisten** untuk modul TTE BSrE dan transaksi finansial.

### 6.2 Kebijakan Otorisasi Terpadu (`Cerbos / OPA v1.23.1`: RBAC + ABAC + DS4P)
Setiap permintaan API ke *modular monolith* dievaluasi secara *real-time* oleh Policy Decision Point (`Cerbos/OPA`) menggunakan empat dimensi wajib:
1. **RBAC (Peran Profesi):** Dokter DPJP, PPDS/Residen *(bila aktif di masa depan dengan wajib `Co-Sign`)*, Perawat, Apoteker, Analis Lab, Radiografer, Koder Casemix, TKMKB, Bendahara BLUD, DPO/PPDP.
2. **ABAC (Atribut Konteks):** Unit/Poli tugas saat ini, status SIP/STR aktif, kepemilikan jaga (*shift active*), zona VLAN asal permintaan, dan status kasus (*Aktif / Pulang / Terkunci >48 jam*).
3. **ReBAC (*Care Team Relationship*):** Tenaga klinis hanya dapat mengakses RME pasien yang memiliki penugasan aktif pada episode berjalan (`CareTeam` / rujukan internal aktif).
4. **FHIR DS4P (*Data Segmentation for Privacy*):**
   - `N` (*Normal*): Data demografi umum & pelayanan reguler (mengikuti akses tim perawatan aktif).
   - `R` (*Restricted*): Catatan TB-MDR/TB-RO Klinik Pagoda, kasus kekerasan dalam rumah tangga/visum, kesehatan jiwa, serta hasil konseling genetik.
   - `V` (*Very Restricted*): Status HIV/IMS tertentu atau data pasien pejabat publik/pegawai internal RS yang memerlukan izin khusus eksplisit atau *Break-the-Glass*.

### 6.3 Tata Kelola Peran `READ_ONLY_CLAIM_EVIDENCE`
Untuk mencegah manipulasi rekam medis oleh unit penagihan atau klaim (`Red Line #15` & `PMK 26/2021`):
- Koder Casemix, Verifikator Internal, Tim TKMKB, dan Auditor SPI/BPK diberikan peran **`READ_ONLY_CLAIM_EVIDENCE`**.
- **Hak yang Diizinkan:** Membaca seluruh bukti klinis dalam lingkup episode terkait (CPPT, Asesmen, Resume, Lab, TCM, Radiologi, e-MAR, Laporan Tindakan), menyusun lembar kerja pengodean ICD-10/ICD-9-CM/iDRG di ruang terpisah, serta mengirimkan tiket **Permintaan Klarifikasi DPJP** terstruktur (non-leading).
- **Larangan Mutlak Teknis:** Endpoint mutasi CPPT, Resume, Resep, dan Penunjang mengembalikan `HTTP 403 Forbidden` dan menulis pelanggaran ke log keamanan apabila dipanggil dengan token `READ_ONLY_CLAIM_EVIDENCE`.

### 6.4 Prosedur Wajib *Break-the-Glass* (BTG)
Apabila tenaga medis di luar tim perawatan perlu membuka rekam medis darurat (`IGD / Kode Biru / Konsultasi Mendadak`):
1. **Trigger:** Sistem menolak akses reguler (`403`) dan menawarkan tombol *"Akses Darurat (Break-the-Glass)"*.
2. **Step-Up MFA & Alasan Wajib:** Pengguna wajib memvalidasi ulang identitas (*FIDO2/TOTP/NFC*) serta mengisi kategori alasan darurat dan penjelasan singkat (minimal 20 karakter bermakna).
3. **Token Terbatas Waktu:** `Cerbos/Keycloak` menerbitkan token baca sementara berdurasi **`30 menit` (maksimal `60 menit` untuk prosedur operasi/resusitasi)** khusus untuk 1 ID Pasien tersebut.
4. **Peringatan Seketika & Audit `< 24 Jam`:** Event BTG langsung mengirim notifikasi *real-time* ke **DPO/PPDP**, **Kepala Instalasi Rekam Medis**, dan korelasi **`Wazuh 4.14.11`**. DPO/Kepala RM wajib menuntaskan verifikasi kewajaran medisnya dalam **`< 24 jam`**; penyalahgunaan BTG diproses sebagai pelanggaran disiplin berat dan insiden UU PDP.

---

## 7. Tata Kelola Segmentasi Jaringan, Payment (`VLAN-55`), & Isolasi E-Klaim NCC

### 7.1 Matriks Segmentasi 8 VLAN & Kebijakan Mikro-Segmentasi (`Cilium 1.20.5`)
| ID VLAN | Nama Segmen | Beban Kerja & Aset Utama | Kebijakan Akses Masuk/Keluar (`Cilium` / Firewall) |
| :--- | :--- | :--- | :--- |
| **VLAN-10** | *Core Compute & Data* | `simrs-core` (`Go 1.27.5`), PostgreSQL 18 (CNPG), Valkey, NATS, Typesense, Ceph S3 WORM, `OpenBao v2.7.3`, `Keycloak 26.8.2`, `ns-eklaim-grouper`, & AI Lokal (Wave 2) | Tanpa akses internet langsung; akses DB hanya dari pod aplikasi beridentitas SPIFFE mTLS; `ns-eklaim-grouper` hanya berbicara dengan `VLAN-20` (`interop-hub`). |
| **VLAN-20** | *Interop DMZ & WAF* | `Envoy/APISIX`, `Coraza WAF`, `CrowdSec 1.8.3`, `interop-hub`, `doc-signer-service`, Portal Pasien, Telemedisin, & Portal MCU (Wave 2) | Satu-satunya zona penerima trafik publik HTTPS terproteksi WAF/rate-limit & egress *allowlist* FQDN/IP endpoint resmi pemerintah/mitra dengan TLS 1.3 + mTLS. |
| **VLAN-30** | *IoMT & PACS* | `Orthanc 1.13.1`, `iomt-device-gateway`, LIS `ASTM/HL7`, TCM/GeneXpert, Bronkoskopi, Spirometri, & `IEEE 11073 SDC` (Wave 2) | Terisolasi dari internet & workstation umum; hanya boleh mengirim paket DICOM/HL7/SDC terautentikasi ke gateway penerima menuju `VLAN-10`. |
| **VLAN-40** | *Terminal Klinis & Wi-Fi 6E/7* | PC RME IGD/Poli/Ranap/Farmasi, Tablet `Flutter 3.50` BCMA, APM/FRISTA, Smartcard NFC, & `simrs-device-agent` | Akses terkontrol menuju `VLAN-20` (`Envoy/APISIX`/WAF) & endpoint layanan terizin dengan *idle timeout* `120–180 detik`; USB storage diblokir via kebijakan MDM/endpoint. |
| **VLAN-50** | *Back-Office & Administrasi* | BLUD SAP Akrual, Casemix/TKMKB (`READ_ONLY_CLAIM_EVIDENCE`), HRIS, Gudang Logistik, & Manajemen/Eksekutif | Akses peran terpisah ABAC/RBAC menuju aplikasi inti melalui gateway terotorisasi; terisolasi dari port IoMT (`VLAN-30`) dan konsol manajemen `VLAN-60`. |
| **VLAN-55** | *Payment Hub & `ECR-to-EDC`* **(Wave 2)** | Terminal EDC `P2PE-HW`, Integrasi *Hosted Payment Page* (`PCI-DSS v4.0.1 SAQ A`), Terminal Pembayaran Mandiri | **Isolasi Keras:** Nol akses ke `VLAN-10 DB`, `VLAN-30 IoMT`, maupun `VLAN-40` klinis; hanya berkomunikasi via token referensi pesanan/invoice dengan `VLAN-20` (`interop-hub`). |
| **VLAN-60** | *OOB Management, SIEM & Air-Gap Backup* | `Wazuh 4.14.11`, `Suricata 8.0.8`, `Argo CD 3.6.6`, Bastion FIDO2, Proxmox/Talos OOB Mgmt, & *Pull-Based Air-Gap Backup* `LTO-9` | Akses manajemen terbatas bagi admin terautentikasi FIDO2 via Bastion; model **Pull-Only** untuk cadangan `LTO-9` sehingga host produksi `VLAN-10` tidak memiliki kredensial hapus/timpa backup. |
| **VLAN-70** | *Tamu & Publik (Guest Wi-Fi)* | Wi-Fi Pengunjung, Pasien Umum, & Akses Internet Publik Terbuka | **Isolasi Total (*Client Isolation*):** Hanya akses internet keluar terfilter; **nol *routing* dan blokir mutlak ke seluruh `VLAN-10..60`**. |

### 7.2 Protokol Isolasi E-Klaim NCC (`ADR-008`)
Untuk mematuhi `SEB 5 Lembaga 2026`, `PMK 26/2021`, dan mencegah efek samping performa atau kebocoran terhadap inti klinis SIMRS:
1. **Isolasi Jaringan & Runtime:** Modul *bridging* / kontainer `E-Klaim NCC` ditempatkan eksklusif di namespace Kubernetes **`ns-eklaim-grouper` (`VLAN-10`)** dengan *read-only root filesystem*, non-root UID, serta `Cilium NetworkPolicy` yang memblokir semua trafik kecuali mTLS SPIFFE dari/ke `interop-hub` (`VLAN-20`).
2. **Proteksi Sumber Daya (*Noisy Neighbor Shield*):** Diterapkan `ResourceQuota`, `LimitRange`, dan **`PriorityClass: low-batch-casemix`** agar proses *batch grouping* klaim tidak pernah merebut CPU/IOPS layanan klinis kritis (IGD, Farmasi, CPPT).
3. **Mekanisme *Debounce* `30–60 Detik`:** Perubahan beruntun pada resume/kode di layar koder tidak langsung memicu panggilan *grouper* sinkron berulang; antrean NATS menerapkan *debounce* `30–60 detik` sehingga hanya kondisi final termutakhir yang di-*group*.
4. **Manajemen Kunci & Ledger Audit:** Kunci enkripsi lokal NCC, token `Key` Kemenkes/BPJS, dan kredensial API tersimpan di **`OpenBao v2.7.3`** dengan rotasi berkala. Setiap permintaan *grouping*, hasil iDRG/INA-CBG, maupun klaim ulang direkam ke tabel **`audit.claim_optimization_ledger`**, disinkronkan ke S3 WORM `COMPLIANCE Mode`, dan dimeterai **Merkle Root harian**.

### 7.3 Pengendalian Pembayaran Digital BLUD & `PCI-DSS v4.0.1` (`VLAN-55`, Wave 2)
- **Rekening Tunggal RKUD Bank BJB (`Permendagri 79/2018`):** Seluruh kanal pembayaran (VA, QRIS, transfer antarbank, kanal kartu) bermuara langsung ke **RKUD Bank BJB** dengan rekonsiliasi otomatis `H+0/H+1`.
- **Keamanan `SNAP BI`:** Integrasi API ke Bank BJB mematuhi `SK GBI 23/10/KEP.GBI/2021` dan `PADG 23/15/PADG/2021`: tanda tangan asimetris `SHA256withRSA` untuk token akses, tanda tangan simetris `HMAC-SHA512` untuk muatan transaksi, validasi `X-TIMESTAMP <= 300 detik`, serta idempotensi `X-EXTERNAL-ID` (mengembalikan `HTTP 409 Conflict` untuk duplikasi).
- **Cakupan `PCI-DSS v4.0.1` Minimal:** RSD Sidawangi menghindari status *Merchant Level* penyimpanan kartu dengan menerapkan **(a) `SAQ A`** (*Hosted Payment Page / Redirect* tervalidasi kepatuhan kontrol skrip klien `Req 6.4.3` & deteksi modifikasi header/halaman `Req 11.6.1`), dan **(b) `SAQ P2PE-HW`** untuk mesin EDC fisik berenkripsi perangkat keras dari bank pengakuisisi resmi.

---

## 8. Tata Kelola Retensi RME 25 Tahun & Rekonsiliasi Hak Penghapusan UU PDP

### 8.1 Arsitektur Penyimpanan Berjenjang (25+ Tahun, `~477 TB` Proyeksi)
| Tahap Siklus Hidup | Rentang Waktu (Pasca-Kunjungan Terakhir) | Media & Lokasi Penyimpanan | Kebijakan Akses & Perlindungan | Dasar Hukum |
| :--- | :--- | :--- | :--- | :--- |
| **Tahap 1: Aktif (*Hot*)** | **Tahun ke-0 s.d. ke-5** | Cluster `PostgreSQL 18 (NVMe RAID-10)` & `Ceph Fast Pool` (`VLAN-10`) | Akses baca real-time (`<200 ms`) bagi tim perawatan aktif & Casemix sesuai RBAC/ABAC/DS4P; replikasi sinkron + backup harian. | `PMK 24/2022 Ps. 39` |
| **Tahap 2: Inaktif Online (*Warm*)** | **Tahun ke-5 s.d. ke-15** | `Ceph RGW / SeaweedFS` S3 **Object Lock WORM (`COMPLIANCE Mode`, `VLAN-10`)** + Indeks metadata di PostgreSQL | Akses baca terdekripsi *on-demand* dalam beberapa detik bagi pasien yang kembali berobat (*reactivation*); tidak dapat diubah atau dihapus sebelum tanggal retensi berakhir. | `PMK 24/2022 Ps. 39`, `UU 17/2023` |
| **Tahap 3: Arsip Hukum (*Cold*)** | **Tahun ke-15 s.d. ke-25+** | **LTO-9 Tape Library WORM** (`VLAN-60` *Pull-Based Air-Gapped*, 2 salinan: 1 *on-site vault* + 1 *off-site fireproof safe* di wilayah hukum RI) | Mode *Air-Gapped*; pemulihan memerlukan otorisasi ganda (Kepala RM + DPO/PPDP) untuk pasien lama kembali atau permintaan resmi pengadilan. | `PMK 24/2022 Ps. 39`, `PP 71/2019 Ps. 20` |

### 8.2 Alur Kerja Teknis Penyelesaian Konflik `Right to Erasure` (`UU PDP Ps. 43`) vs `Retensi Wajib 25 Tahun` (`PMK 24/2022 Ps. 39`)
Berlandaskan **`UU PDP Ps. 50`** (pengecualian hak penghapusan demi pelaksanaan kewajiban hukum dan kepentingan pelayanan/kesehatan masyarakat), SIMRS menjalankan alur kerja otomatis terverifikasi berikut ketika Subjek Data mengajukan permintaan penghapusan data:
1. **Verifikasi Identitas Pemohon:** Pengajuan diterima melalui Portal Hak Subjek Data atau Loket Informasi RM dengan autentikasi KTP/IHI dan tanda tangan elektronik/basah terverifikasi.
2. **Pemisahan Data Non-Wajib vs Data Wajib Hukum (Otomatis):**
   - **Lajur A — Penghapusan Segera (`<= 3x24 jam`):** Akun login Portal Pasien, token notifikasi WhatsApp/FCM, preferensi komunikasi non-klinis, log aktivitas portal opsional, serta foto profil non-medis **langsung dihapus permanen** dari basis data produksi.
   - **Lajur B — Pembatasan Pemrosesan (*Legal Hold*) untuk RME `< 25 Tahun` (`UU PDP Ps. 44` & `Ps. 50`):** Rekam Medis, hasil lab/PACS, resume pulang, resep, serta faktur BLUD/klaim **TIDAK BOLEH dihapus** dan otomatis berpindah status menjadi **`LEGAL_HOLD_RESTRICTED_ARCHIVE`**:
     - Data dikeluarkan dari seluruh indeks pencarian rutin (`Typesense 30.2`), analitik (`ClickHouse`), maupun pelatihan/pemrosesan AI.
     - Kunci enkripsi salinan kerja non-arsip dimusnahkan secara kriptografis (*Cryptographic Shredding* pada cache/salinan sekunder), menyisakan berkas hukum primer terkunci di WORM S3/`LTO-9` yang **hanya dapat dibuka kembali** untuk: (i) perawatan medis gawat darurat pasien bersangkutan atas persetujuannya, atau (ii) perintah resmi pengadilan/otoritas hukum.
   - Pemohon menerima **Surat Keterangan Status Pelaksanaan Hak Subjek Data** ber-TTE BSrE yang merinci data apa saja yang telah dihapus permanen (Lajur A) serta dasar hukum (`PMK 24/2022 Ps. 39` jo. `UU PDP Ps. 50`) atas retensi arsip klinis terkunci (Lajur B).
3. **Pemusnahan Legal Pasca-25 Tahun:** Setelah melewati genap **25 tahun sejak tanggal kunjungan terakhir** (dan tidak tersangkut perkara medikolegal aktif atau catatan kronis/genetik bernilai permanen seperti kasus TB-MDR resisten historis/onkologi), **Tim Pemusnah RME RS** (ditetapkan melalui SK Direktur) melakukan penilaian nilai guna, menyusun **Berita Acara Pemusnahan Resmi**, mengeksekusi penghapusan kunci kriptografis di `OpenBao` + degaussing/penghancuran fisik pita LTO kedaluwarsa, serta menyimpan berita acara pemusnahan beserta ringkasan nilai guna secara permanen.

---

## 9. Playbook Respons Insiden Siber & Notifikasi Pelanggaran Data `<= 72 Jam` (`UU PDP Ps. 46` & `PP 33/2026`)

### 9.1 Struktur Tim Tanggap Insiden Siber (TTIS / CSIRT Internal RSD Sidawangi)
- **Ketua Pengarah Insiden:** Direktur UOBK RSD Sidawangi (pemegang otorisasi pengumuman publik & pelaporan ke Kepala Daerah/Gubernur Jawa Barat).
- **Komandan Operasi & Pelindungan Data:** **DPO/PPDP** bersama **CISO / Kepala Instalasi SIMRS**.
- **Tim Teknis Forensik & Infrastruktur:** Tim Keamanan Jaringan (`Wazuh`, `Suricata` `VLAN-60`, `Cilium`, `OpenBao`), Tim DBA/Storage (`PostgreSQL`, `Ceph WORM`, `LTO-9`), serta Tim Aplikasi.
- **Mitra Koordinasi Eksternal Wajib:** **JabarProv-CSIRT** (Diskominfo Pemprov Jawa Barat), **Health-CSIRT** (Pusdatin Kemenkes RI), **BSSN**, serta **Lembaga Pelindungan Data Pribadi (Lembaga PDP)**.

### 9.2 Klasifikasi Tingkat Keparahan Insiden
- **P1 (Kritis):** Enkripsi *ransomware*, akses ilegal ke DB RME (`VLAN-10`), eksfiltrasi Data Spesifik Kesehatan (`TB/HIV/RME`), pencurian kunci di `OpenBao`, atau lumpuhnya layanan klinis/IGD `> 30 menit`. (**Wajib memicu jalur Notifikasi `<= 72 Jam` jika menyangkut Data Pribadi**).
- **P2 (Tinggi):** Penyalahgunaan akun *Break-the-Glass* tidak sah, eksposur data terbatas (< 50 pasien tanpa data sensitif DS4P `V`), kompromi 1 stasiun kerja `VLAN-40`, atau kegagalan integritas header `VLAN-55`.
- **P3 (Sedang) & P4 (Rendah):** Percobaan *brute force* terblokir `CrowdSec`, pelanggaran kebijakan WAF terisolasi, atau kesalahan otorisasi lokal tanpa kebocoran payload.

### 9.3 Garis Waktu Eksekusi Ketat (*Timeline* Penanganan & Pelaporan Resmi)
| Jendela Waktu | Fase Playbook | Tindakan Konkret Wajib & Output Terukur |
| :--- | :--- | :--- |
| **`T+0 s.d. T+1 Jam`** | **Deteksi, Isolasi & Preservasi Bukti** | 1. Korelasi peringatan otomatis `Wazuh 4.14.11` + `Suricata 8.0.8` + `CrowdSec 1.8.3` memicu *pager* ke Tim On-Call TTIS.<br>2. Terapkan `Cilium NetworkPolicy` isolasi *quarantine* pada pod/VLAN terdampak; bekukan token sesi terkait di `Keycloak 26.8.2` dan rotasi rahasia terkait di `OpenBao v2.7.3`.<br>3. **Dilarang mematikan paksa host tanpa *memory/log snapshot*** agar jejak forensik tetap utuh untuk pembuktian hukum. |
| **`T+1 s.d. T+6 Jam`** | **Triase Forensik & Penentuan Status Pelanggaran PDP** | 1. DPO/PPDP, CISO, dan Direktur melakukan rapat darurat.<br>2. Tentukan ruang lingkup terdampak (jumlah subjek data, apakah mencakup Data Spesifik Kesehatan, apakah data telah terenkripsi kuat tanpa kunci bocor).<br>3. Jika terbukti atau patut diduga terjadi kegagalan pelindungan Data Pribadi, **jam hitung mundur `72 Jam (3x24 Jam)` resmi dimulai** terhitung sejak pertama kali diketahui secara meyakinkan oleh TTIS. |
| **`T+6 s.d. T+24 Jam`** | **Eradikasi, Uji Restore Imutabel & Draf Notifikasi** | 1. Tutup celah eksploitasi; uji pemulihan layanan ke lingkungan bersih dari backup `Ceph WORM COMPLIANCE` / `LTO-9` yang terisolasi (*clean-room verification*).<br>2. DPO menyusun **Draf Laporan Tertulis Resmi (`UU PDP Ps. 46(2)`)** yang wajib memuat 3 elemen hukum: **(a)** Data Pribadi apa yang terungkap, **(b)** Kapan dan bagaimana pelanggaran terjadi, serta **(c)** Upaya penanganan dan pemulihan yang telah dilakukan.<br>3. Koordinasi teknis awal dengan **JabarProv-CSIRT** dan **Health-CSIRT**. |
| **`<= T+72 Jam` (`3x24 Jam`)** | **Batas Mutlak Pengiriman Notifikasi Hukum Resmi** | 1. Kirimkan **Notifikasi Tertulis Resmi** kepada **Lembaga PDP**.<br>2. Kirimkan **Notifikasi Langsung** kepada **Subjek Data terdampak** melalui kanal terverifikasi (WhatsApp resmi/email/surat tercatat) lengkap dengan panduan mitigasi mandiri bagi pasien.<br>3. Apabila pelanggaran mengganggu layanan publik atau berisiko luas bagi masyarakat (`PP 33/2026`), Direktur RS menerbitkan **Pengumuman Publik Resmi** pada laman utama UOBK RSD Sidawangi dan siaran resmi Pemprov Jabar. |
| **`T+7 s.d. T+30 Hari`** | **Pasca-Insiden, Audit Eksternal & Penguatan Kontrol** | 1. Terbitkan Laporan Penutupan Forensik (*Post-Incident Review*) beserta evaluasi akar masalah (*RCA*).<br>2. Mutakhirkan aturan `Cerbos/OPA`, `Coraza WAF`, `Suricata`, RoPA, dan DPIA.<br>3. Serahkan laporan tindak lanjut kepada Inspektorat Pemprov Jabar, Kemenkes, dan Lembaga PDP. |

---

## 10. Program Audit Berkelanjutan & Indikator Kepatuhan (KPI 2026–2036)

| Frekuensi | Kegiatan Audit & Verifikasi Wajib | Target Kepatuhan / Ambang Lulus (`KPI`) | Penanggung Jawab |
| :--- | :--- | :--- | :--- |
| **Harian (Otomatis)** | Verifikasi *Merkle Root* ledger RME & klaim; rekonsiliasi transaksi `SNAP BI` ↔ RKUD Bank BJB; pemeriksaan SLA RME DPJP (`<=1x24h` / `<=2x24h`). | Paritas WORM `100%`; selisih RKUD `Rp 0`; kepatuhan SLA pengisian RME DPJP `>= 98%` (target mutlak `100%` per Jan 2027). | `interop-hub`, Bendahara BLUD, Kepala RM |
| **Bulanan** | Peninjauan seluruh insiden *Break-the-Glass* (BTG); audit sampel acak `audit.claim_optimization_ledger`; verifikasi kepatuhan 6 modul/10 resource SATUSEHAT. | `100%` event BTG diaudit dalam `< 24 jam`; `0` temuan bias upcoding/leading query; paritas Encounter SATUSEHAT ↔ E-Klaim `100%`. | DPO/PPDP, TKMKB, Tim Casemix |
| **Triwulanan** | Uji pemulihan (*Restore Drill*) dari backup S3 WORM & pita `LTO-9`; peninjauan ulang hak akses IAM (`Keycloak/Cerbos`); pemindaian kerentanan internal & eksternal. | *Restore Drill* berhasil `100%` dalam target RTO/RPO; `0` akun pegawai purnatugas/nonaktif yang masih hidup; `0` kerentanan *High/Critical* tak tertambal `> 14 hari`. | Infra Lead, CISO, Tim SDM |
| **Semesteran** | Penilaian mandiri **Indeks KAMI v5.0 (BSSN)**; peninjauan dan pemutakhiran RoPA serta daftar *DPIA Gate* aktif. | Skor **Indeks KAMI minimal Kategori "Baik"** (target menuju "Tinggi" pada kategori IIV Kesehatan); RoPA `100%` mutakhir. | DPO/PPDP, CISO, TTIS |
| **Tahunan** | Audit eksternal **STARKES 2024**, simulasi **Tabletop Exercise TTIS `<= 72 jam`**, kepatuhan **`PCI-DSS v4.0.1 SAQ`** (mulai Wave 2), serta kesiapan sertifikasi **`ISO/IEC 27001:2022`**, **`ISO 27799`**, **`ISO/IEC 27701`**, dan **`ISO/IEC 42001`**. | Lulus akreditasi Paripurna STARKES; waktu respons simulasi TTIS `< 72 jam`; lolos asesmen sertifikasi ISO bertahap sesuai roadmap 10 tahun. | Direktur RS, Komite Mutu, DPO, CISO |

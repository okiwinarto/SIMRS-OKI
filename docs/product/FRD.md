# Functional Requirements Document (FRD) — SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat (2026–2036+)

**Versi Dokumen:** `1.0.0-blueprint` *(Pasca-Penguncian Keputusan ADR-001 s.d. ADR-012)*  
**Tanggal:** 12 Desember 2026  
**Basis Referensi:** `PRD.md`, `docs/research/00`–`10`, dan `ADR-001` s.d. `ADR-012`  
**Cakupan:** **126 Spesifikasi Fungsional Teruji (`FR-001` s.d. `FR-126`)** mencakup RME EMRAM Stage 7, Pulmonologi/TB-RO Pagoda, Optimalisasi Klaim INA-CBG & iDRG, Back-Office BLUD, Bridging Wave 1–2, Quick-Win Ekspansi Wave 2, serta Gerbang Kepatuhan & *Parallel Run*.

---

## Panduan Struktur & Kontrak Kepatuhan Lintas FR
Setiap spesifikasi fungsional dalam dokumen ini bersifat **deterministik dan siap diuji (*testable*)**. Seluruh fungsi wajib mematuhi kontrak lintas modul berikut:
1. **Keamanan Konteks Pasien (`X-Context-Patient-Id`):** Mutasi klinis lintas tab yang tidak sesuai pasien aktif wajib mengembalikan **`HTTP 409 Conflict`** sebelum menyimpan.
2. **Audit Append-Only (PMK 24/2022 Ps. 7(4), 29–30):** Catatan klinis final tidak dapat dihapus/ditimpa (`DELETE`/`UPDATE` destruktif diblokir trigger DB); koreksi $> 0\text{ detik}$ pasca-TTE (dan koreksi $\le 2\times 24$ jam s.d. seterusnya) wajib memakai mekanisme **Addendum** bertanda aktor, waktu UTC/NTP, dan alasan.
3. **Empat Syarat Kumulatif Bukti Klinis & Red Line #15:** Tidak ada fitur klaim yang boleh menyarankan kode atau menaikkan tarif tanpa (i) Indikator Klinis, (ii) Penunjang Objektif, (iii) Konsumsi Sumber Daya/Terapi, dan (iv) Penulisan + TTE BSrE DPJP.
4. **Multi-Facility Ready (ADR-007):** Seluruh tabel transaksional dan API membawa `facility_id` dengan Row-Level Security (RLS) PostgreSQL 18.

---

## Modul A — Front-Office, EMPI, Omnichannel Antrol & Bed Management KRIS (`FR-001` s.d. `FR-012`)

### `FR-001` | Wave 1 MVP | EMPI Master Identitas & Anti-Duplikasi Deterministik–Probabilistik
* **User Story:** Sebagai Petugas Front-Office / EMPI Steward (`P-09`), saya ingin sistem mendeteksi pasien terdaftar secara deterministik dan probabilistik sebelum membuat NoRM baru agar riwayat alergi dan TB-RO pasien tidak pernah terpecah.
* **Aturan Bisnis:**
  1. Generate `patient_uuid` (UUIDv7) dan `no_rm` 8-digit dengan *check-digit* (Damm/Luhn).
  2. Pencocokan Layer 1 (Deterministik): `NIK` (terenkripsi AES-256-GCM + Blind Index HMAC-SHA256), `ihs_number`, atau `no_bpjs` sama persis $\rightarrow$ **Hard-Stop** pembuatan NoRM baru.
  3. Pencocokan Layer 2 (Probabilistik): Skor Jaro-Winkler/Soundex Bahasa Indonesia pada `Nama + Tgl Lahir + Gender + Nama Ibu Kandung + 4 digit akhir HP`. Skor $\ge 85$ memunculkan perbandingan *side-by-side*; skor $65\text{--}84$ menandai antrean tinjauan *Data Steward*.
* **Edge Cases:** Bayi baru lahir belum memiliki NIK menggunakan `mother_patient_uuid` ("By. Ny. [Nama Ibu]") hingga akta terbit; WNA menggunakan Paspor/KITAS; pasien tuna wisma memakai surat pengantar Dinsos sesuai PMK 24/2022.
* **Acceptance Criteria:** Pencarian EMPI di `Typesense 30.2` selesai $< 15\text{ ms}$; percobaan membuat NoRM baru dengan NIK yang sudah tersimpan ditolak dengan tautan profil eksisting.

### `FR-002` | Wave 1 MVP | Registrasi Cepat Tanpa Identitas (*Mr. X / Mrs. X*) & Merge/Unmerge EMPI
* **User Story:** Sebagai Petugas IGD/Front-Office (`P-02`/`P-09`), saya ingin mendaftarkan pasien koma/kecelakaan tanpa identitas dalam $< 15$ detik dan menggabungkan NoRM bila ternyata pasien lama, agar penanganan resusitasi tidak tertunda.
* **Aturan Bisnis:** Flag `is_unknown_identity = true` dengan foto sementara dan ciri khusus; hanya peran `EMPI_STEWARD` (Kepala RM) yang boleh menjalankan *Merge* (memindahkan seluruh pointer kunjungan ke `master_no_rm` tanpa menghapus log asal) dan *Unmerge* bila salah gabung.
* **Edge Cases:** Jika dua pasien sama-sama sudah punya `Encounter` aktif di waktu bersamaan saat merge, sistem mengunci merge sementara sampai salah satu *encounter* diselesaikan atau ditautkan manual.
* **Acceptance Criteria:** *Quick Registration* Mr. X selesai dalam $\le 3$ input wajib; aksi Merge dan Unmerge tercatat pada `audit.empi_lineage` dengan alasan wajib dan aktor terautentikasi.

### `FR-003` | Wave 1 MVP | Verifikasi Biometrik FRISTA, Sidik Jari BPJS & e-KTP Reader
* **User Story:** Sebagai Petugas Pendaftaran (`P-09`), saya ingin memverifikasi identitas dan kepesertaan JKN via e-KTP reader, kamera FRISTA, atau fingerprint di loket dan APM agar validasi SEP sah dan bebas penyalahgunaan kartu.
* **Aturan Bisnis:** Terintegrasi melalui `simrs-device-agent` (`ws://127.0.0.1`); verifikasi wajah FRISTA / sidik jari wajib menjadi gerbang pencetakan SEP pasien kontrol poli (dan wajib penuh di Wave 3 untuk HD/Radioterapi).
* **Edge Cases:** Pasien luka bakar/edema wajah, pasien lansia sidik jari aus, atau pasien IGD kritis/penurunan kesadaran dapat memakai **Biometric Exception Workflow** dengan alasan baku dan persetujuan pengawas pendaftaran.
* **Acceptance Criteria:** Pemindaian e-KTP otomatis mengisi NIK, Nama, Alamat Kemendagri dalam $< 2$ detik; kegagalan kamera FRISTA membuka jalur *Exception* ber-audit log tanpa menghalangi triase gawat darurat.

### `FR-004` | Wave 1 MVP | Pendaftaran Omnichannel & Unified Queue Engine
* **User Story:** Sebagai Pasien / Petugas Loket (`P-12`/`P-09`), saya ingin mendaftar melalui Loket, APM Kiosk, Mobile JKN, Portal Web, WhatsApp, atau tautan Sapawarga tanpa bentrok kuota jadwal dokter.
* **Aturan Bisnis:** Satu sumber kebenaran slot dokter per sesi (sinkron HFIS BPJS); kuota terkunci dengan *atomic counter* di `Valkey 9.2.2`; dukungan cetak struk ESC/POS dan tiket QR check-in.
* **Edge Cases:** Dokter cuti mendadak memicu *broadcast* pembatalan/penjadwalan ulang otomatis melalui WhatsApp Gateway resmi ke seluruh pemegang nomor antrean sesi tersebut.
* **Acceptance Criteria:** Dua kanal tidak pernah memperoleh nomor antrean atau slot waktu poli yang ganda; APM Kiosk menerbitkan SEP mandiri untuk pasien rujukan valid dalam $< 30$ detik.

### `FR-005` | Wave 1 MVP | Pelacakan Otomatis BPJS Antrol Task ID 1–7 & Task 99
* **User Story:** Sebagai Manajemen & Petugas Casemix (`P-07`/`P-11`), saya ingin sistem mencatat Task ID 1–7 otomatis dari event klinis aktual tanpa ketik manual mundur agar mutu waktu tunggu dan kepatuhan Antrol BPJS mencapai 100%.
* **Aturan Bisnis:** Stempel waktu berbasis server UTC/NTP Stratum-2 lokal: Task 1 (ambil antrean/check-in pasien baru), Task 2 (panggil admisi/APM check-in pasien lama), Task 3 (verifikasi SEP selesai & RME siap di poli), Task 4 (klik "Panggil/Mulai Layani" di poli), Task 5 (klik "Tanda Tangan SOAP & Kirim Resep" dokter), Task 6 (depo farmasi mulai telaah/siapkan obat), Task 7 (obat diserahkan + PIO), Task 99 (batal antrean).
* **Edge Cases:** Pasien poli pulang tanpa resep obat $\rightarrow$ Task 5 otomatis menutup siklus antrean sesuai aturan Antrol tanpa menggantung ke Task 6/7; saat server Antrol BPJS lambat/down, event tersimpan di Outbox PostgreSQL dan dikirim berurutan saat pulih.
* **Acceptance Criteria:** Selisih urutan waktu antar-Task tidak pernah bernilai negatif (`Task N+1 >= Task N`); seluruh payload Antrol terkirim ke `interop-hub` Outbox dengan *Idempotency-Key*.

### `FR-006` | Wave 1 MVP | *Triage-at-Front-Door* Skrining Batuk & Jalur Tunggu Airborne
* **User Story:** Sebagai Petugas Skrining / Perawat Pagoda (`P-04`/`P-09`), saya ingin setiap pasien diskrining gejala batuk/TB saat registrasi agar pasien suspek airborne langsung terpisah dari ruang tunggu umum.
* **Aturan Bisnis:** Kuesioner 3 poin (batuk $\ge 2$ minggu/hemoptisis, demam/keringat malam/turun BB, riwayat OAT/TB-RO/kontak erat) di APM/Loket/Portal; jika "Ya" $\rightarrow$ flag `airborne_precaution = true`, notifikasi cetak instruksi pakai masker bedah, dan rute antrean diarahkan ke **Zona Tunggu Berventilasi Khusus / Loket Klinik Pagoda**.
* **Edge Cases:** Pasien anak imunokompromais atau lansia non-TB tidak pernah ditempatkan di satu nomor panggil ruang tunggu dengan pasien berflag `airborne_precaution = true`.
* **Acceptance Criteria:** Flag `airborne_precaution` langsung tampil sebagai badge peringatan di layar Perawat Poli, IGD, LIS Flebotomi, dan Radiologi.

### `FR-007` | Wave 1 MVP | Identifikasi Pasien SKP 1 & Pencetakan Gelang Risiko Warna ZPL
* **User Story:** Sebagai Perawat / Petugas Admisi (`P-03`/`P-09`), saya ingin mencetak gelang identitas barcode/DataMatrix berisi minimal 2 identitas dan penanda warna risiko pasien untuk mencegah kesalahan identifikasi (SKP 1 & SKP 6).
* **Aturan Bisnis:** Gelang wajib memuat **Nama Lengkap + Tanggal Lahir + NoRM + Barcode/QR**; **dilarang** menjadikan nomor kamar/bed sebagai pengenal utama; memicu cetak gelang penanda risiko tambahan: **Kuning** (Morse $\ge 45$ / Humpty $\ge 12$), **Merah** (Alergi terkonfirmasi), **Ungu** (DNR sah).
* **Edge Cases:** Gelang bayi baru lahir memuat `By. Ny. [Nama Ibu]`, tanggal/jam lahir, jenis kelamin, dan pasangan ID barcode ibu (`mother_patient_uuid`).
* **Acceptance Criteria:** Label ZPL tercetak lewat `simrs-device-agent` $< 2$ detik; setiap perubahan status alergi/risiko jatuh/DNR di RME memicu notifikasi cetak ulang gelang warna kepada perawat ruangan.

### `FR-008` | Wave 1 MVP | Master Tempat Tidur Selaras 12 Kriteria KRIS (Perpres 59/2024 Ps. 46A)
* **User Story:** Sebagai Kepala Instalasi Rawat Inap / Manajemen (`P-11`), saya ingin setiap kamar dan tempat tidur dimodelkan menurut 12 kriteria KRIS dan status pengecualian ruang khusus agar kesiapan RS terhadap standar KRIS terpantau otomatis.
* **Aturan Bisnis:** Setiap kamar menyimpan status 12 kriteria (porositas komponen bangunan, ventilasi $\ge 6\text{ ACH}$, pencahayaan, bed *adjustable*, nakas, suhu $20\text{--}26^\circ\text{C}$, pemisahan gender/usia/infeksi, kepadatan `max_beds_in_room <= 4`, tirai/partisi, kamar mandi dalam, aksesibilitas kamar mandi, outlet O2); flag `is_kris_exempt = true` disematkan khusus pada ICU/HCU/NICU/PICU, Perinatologi, Isolasi Tekanan Negatif, dan Ruang Jiwa.
* **Edge Cases:** Kamar yang sedang diperbaiki salah satu kriterianya (misal outlet O2 rusak) otomatis turun status kepatuhan KRIS-nya di dashboard MFK/Aplicares tanpa menghapus data historis.
* **Acceptance Criteria:** Dashboard KRIS menghitung persentase kesiapan TT per bangsal secara *real-time* dan memisahkan pelaporan TT KRIS vs TT *Exempt* ke Aplicares BPJS.

### `FR-009` | Wave 1 MVP | *Smart Bed Allocation Engine* (Kunci Kohort TB-RO & Gender/Usia)
* **User Story:** Sebagai Petugas Admisi Rawat Inap (`P-09`), saya ingin sistem mencegah penempatan pasien TB-RO atau beda jenis kelamin/usia dalam satu kamar non-isolasi secara keliru demi mencegah infeksi nosokomial dan pelanggaran KRIS.
* **Aturan Bisnis:** **Hard-Constraint:** (1) Pasien berflag `tb_ro_active` / `tb_bta_positif` hanya boleh masuk kamar **Isolasi Tekanan Negatif** atau kamar kohort TB-RO sejenis — **diblokir keras** menempati kamar non-TB atau TB sensitif obat; (2) Dalam satu kamar KRIS multi-bed, pengisian Bed 1 oleh pasien Laki-laki Dewasa mengunci Bed 2–4 hanya untuk Laki-laki Dewasa selama Bed 1 terisi.
* **Edge Cases:** Keadaan wabah/lonjakan (*surge capacity*) hanya memperbolehkan *override* antar-pasien sesama diagnosis dengan persetujuan Komite PPI dan otorisasi Kepala Bidang Pelayanan.
* **Acceptance Criteria:** Percobaan menempatkan pasien non-TB ke kamar yang dihuni pasien `tb_ro_active` ditolak dengan pesan pelanggaran kohort PPI dan daftar kamar alternatif yang aman.

### `FR-010` | Wave 1 MVP | Siklus Status Tempat Tidur, Dekontaminasi UV-C/HEPA & Aplicares Sync
* **User Story:** Sebagai Petugas Kebersihan/Sanitasi & Perawat Ruangan (`P-03`), saya ingin menerima pemicu pembersihan otomatis saat pasien pulang dan mengunci kamar isolasi selama proses dekontaminasi UV-C/HEPA selesai sebelum pasien baru masuk.
* **Aturan Bisnis:** State machine bed: `Tersedia` $\rightarrow$ `Reserved` $\rightarrow$ `Terisi` $\rightarrow$ `Menunggu Pembersihan` $\rightarrow$ `Dekontaminasi Terminal UV-C/HEPA` (khusus ruang isolasi dengan timer minimum 30–60 menit) $\rightarrow$ `Siap Pakai` (+ `Out-of-Service` bila HVAC gagal). Perubahan status otomatis mengirim update ke Aplicares BPJS dan SISRUTE lewat Outbox.
* **Edge Cases:** Jika sensor tekanan negatif kamar isolasi gagal ($> -2,5\text{ Pa}$ selama $> 60$ detik), kamar otomatis beralih ke `Out-of-Service / Maintenance HVAC` dan memicu tiket IPSRS.
* **Acceptance Criteria:** Bed kamar isolasi pasca-pasien TB-RO tidak dapat di-*book* selama timer dekontaminasi terminal masih berjalan; update Aplicares masuk antrean Outbox dalam $< 5$ detik.

### `FR-011` | Wave 1 MVP | Alur Admission-Discharge-Transfer (ADT) & *Discharge Lounge*
* **User Story:** Sebagai Perawat Ruangan & Admisi (`P-03`/`P-09`), saya ingin alur masuk (SPRI), pindah ruang/ICU, cuti sementara, dan pulang berjalan rapi serta mendukung *Discharge Lounge* agar pergantian bed IGD lebih cepat.
* **Aturan Bisnis:** Admisi wajib tertaut ke SPRI dari Poli/IGD; pemindahan ruang tidak memutus nomor episode atau tagihan; *Discharge Lounge* membebaskan status bed fisik menjadi `Menunggu Pembersihan` sementara pasien menunggu obat pulang/jemputan di ruang tunggu pulang ber-monitor.
* **Edge Cases:** Pasien meninggal di ruang rawat inap mengubah status bed ke `Menunggu Pembersihan` dan menerbitkan tiket Pemulasaraan Jenazah.
* **Acceptance Criteria:** Mutasi perpindahan ruang langsung memperbarui header *Patient Context Banner*, indeks kamar pada e-MAR, dan perhitungan tarif ruang rawat harian secara otomatis.

### `FR-012` | Wave 1 MVP | General Consent Elektronik & *Delayed Consent* Emergensi
* **User Story:** Sebagai Petugas Admisi (`P-09`), saya ingin memastikan General Consent pasien ditandatangani secara digital sebelum rawat inap definitif agar hak dan kewajiban pasien patuh PMK 24/2022 & UU PDP.
* **Aturan Bisnis:** Penangkapan tanda tangan biometrik pasien/wali pada Signature Pad + verifikasi petugas, dirender menjadi **PDF/A-3** dan diarsip ke S3 WORM; proses persetujuan mencakup klausul pemrosesan data medis & SATUSEHAT.
* **Edge Cases:** Pasien IGD ESI 1/2 tanpa keluarga pendamping diperbolehkan masuk melalui jalur **`delayed_consent`** dengan timer kewajiban pelengkapan maksimal $1\times 24$ jam setelah keluarga hadir/pasien sadar.
* **Acceptance Criteria:** Sistem menolak finalisasi admisi non-emergensi tanpa tanda tangan *General Consent*; berkas PDF/A-3 tertaut langsung di tab Dokumen Hukum pasien.

---

## Modul B — Instalasi Gawat Darurat / IGD 24 Jam (`FR-013` s.d. `FR-022`)

### `FR-013` | Wave 1 MVP | Triase Digital 5-Level (ESI / ATS) & Timer Tanggap
* **User Story:** Sebagai Perawat Triase IGD (`P-02`/`P-03`), saya ingin melakukan triase 5-level ESI secara cepat dan otomatis memulai timer waktu tanggap dokter agar pasien gawat tertangani tepat waktu.
* **Aturan Bisnis:** Mencatat `arrival_time`, `triage_start_time`, `triage_end_time`; algoritma terpandu Decision Point A (ESI 1: *Life-Saving* 0 menit), Point B (ESI 2: risiko tinggi/nyeri $\ge 7$/letargi $\le 10$ menit), Point C (ESI 3: $\ge 2$ sumber daya $\le 30$ menit; ESI 4: 1 sumber daya $\le 60$ menit; ESI 5: 0 sumber daya $\le 120$ menit) + konversi otomatis kode kategori ATS untuk SIRS/audit.
* **Edge Cases:** Tanda vital zona bahaya (dewasa/anak $> 8$ thn RR $> 20$, Nadi $> 100$, SpO2 $< 92\%$) memicu peringatan naik dari ESI 3 ke ESI 2.
* **Acceptance Criteria:** Form triase dapat diselesaikan $\le 90$ detik; pasien ESI 1–2 memicu bunyi/indikator visual di *Live IGD Tracking Board*.

### `FR-014` | Wave 1 MVP | Skrining PONEK & Infeksius Airborne di Pintu IGD
* **User Story:** Sebagai Perawat Triase IGD (`P-03`), saya ingin sistem mengarahkan pasien ibu hamil ke jalur PONEK dan pasien curiga TB/hemoptisis aktif ke Ruang Isolasi Tekanan Negatif IGD seketika.
* **Aturan Bisnis:** Checklist triase wajib mencakup: (1) Skrining Gejala Airborne/TB-RO $\rightarrow$ alert kuning-oranye penggunaan N95 & rute ke bed Isolasi Tekanan Negatif IGD; (2) Skrining Obstetri/PONEK $\rightarrow$ langsung membuka lembar **MEOWS** dan memberi notifikasi ke Bidan VK.
* **Edge Cases:** Pasien hamil dengan kecurigaan TB aktif/batuk darah diarahkan ke ruang isolasi PONEK/kebidanan bertekanan negatif dengan pengawasan simultan Dokter Paru & Obgyn.
* **Acceptance Criteria:** Pemilihan "Ya" pada skrining airborne mengunci pilihan bed IGD hanya pada slot bed berlabel `Isolasi Tekanan Negatif`.

### `FR-015` | Wave 1 MVP | Live IGD Tracking Board & Peringatan LOS Crowding
* **User Story:** Sebagai Dokter Penanggung Jawab IGD (`P-02`), saya ingin memantau seluruh pasien di Zona Merah, Kuning, Hijau (Fast-Track), dan Isolasi beserta durasi lama tinggalnya di IGD agar tidak terjadi penumpukan (*ED boarding*).
* **Aturan Bisnis:** Menampilkan status real-time per bed: ESI, EWS terakhir, status order lab/rad tertunda, timer LOS IGD (peringatan kuning pada $> 4$ jam dan merah pada $> 6$ jam); Zona Hijau memakai mode *Single-Screen Fast-Track SOAP* agar cepat selesai.
* **Edge Cases:** Pasien Zona Hijau mengalami perburukan saat menunggu $\rightarrow$ tombol *"Eskalasi Zona & Re-Triase"* memindahkan pasien ke Zona Kuning/Merah tanpa memutus riwayat kunjungan.
* **Acceptance Criteria:** Tracking board memperbarui status hasil lab/radiologi selesai dalam $< 5$ detik tanpa me-refresh peramban.

### `FR-016` | Wave 1 MVP | Resusitasi ABCDE, Code Blue Metronome & Trauma Flowsheet
* **User Story:** Sebagai Dokter & Perawat Resusitasi IGD (`P-02`/`P-03`), saya ingin mencatat kronologi resusitasi ABCDE, obat RJP, defibrilasi, dan jejas trauma dalam 1-klik waktu nyata agar tidak ada detik kejadian yang terlupa.
* **Aturan Bisnis:** Survei Primer ABCDE terstruktur (termasuk penandaan ukuran ETT & pemasangan tusuk jarum/WSD darurat pneumotoraks); *Code Blue Real-Time Logger* dilengkapi metronome visual 100–120 bpm, tombol 1-klik (`Epinefrin 1 mg IV`, `Amiodaron`, `Defib Joule`, `ROSC`), diagram luka bakar (*Rule of Nines*), & skor *Revised Trauma Score (RTS)*.
* **Edge Cases:** Klik berulang pada tombol obat RJP tetap mencatat tiap dosis dengan stempel detik unik (`UUIDv7` + NTP lokal) dan mengirim permintaan isi ulang troli emergensi ke farmasi.
* **Acceptance Criteria:** Setiap klik intervensi RJP muncul dalam log kronologis berurut detik dan langsung terkompilasi ke dalam ringkasan gawat darurat.

### `FR-017` | Wave 1 MVP | Skoring Otomatis NEWS2 (Skala 1 & 2 Hiperkapnia), PEWS & MEOWS
* **User Story:** Sebagai Perawat & Dokter IGD/Rawat Inap (`P-02`/`P-03`), saya ingin sistem menghitung skor EWS otomatis sesuai usia/kondisi (termasuk Skala 2 SpO2 PPOK/hiperkapnia) agar perburukan klinis pasien paru tertangkap tanpa salah target saturasi.
* **Aturan Bisnis:**
  1. **NEWS2 ($\ge 16$ thn):** 7 parameter dengan pilihan eksplisit **SpO2 Skala 1** vs **Skala 2** (target $88\text{--}92\%$ bagi pasien gagal napas hiperkapnia/PPOK kronis); threshold: `0` (Hijau/12j), `1–4` (Kuning Rendah/4–6j), `5–6` atau `3 tunggal` (Kuning Tinggi/1j + wajib lapor dokter jaga $\le 15\text{--}30$ mnt), `>=7` (Merah/Kontinyu + TRC/Code Blue).
  2. **PEWS ($0\text{--}16$ thn):** Perilaku, Kardiovaskular, Respirasi; threshold `0–2`, `3–4`, `5–6`, `>=7` TRC Anak/PICU.
  3. **MEOWS ($\ge 20$ mgg s.d. 6 mgg nifas):** Threshold `0`, `1–2` Kuning, `>=3` atau `1 Merah` (panggil Dokter Obgyn/PONEK).
* **Edge Cases:** Jika dokter belum memilih Skala 2 pada pasien dengan riwayat PPOK/hiperkapnia tercatat di Problem List, sistem menampilkan pengingat pasif memilih Skala 2 agar tidak terjadi hiperoksia.
* **Acceptance Criteria:** Perubahan satu nilai TTV langsung memperbarui total skor, warna ambang, dan jadwal timer asesmen ulang di dasbor perawat.

### `FR-018` | Wave 1 MVP | Integrasi Pra-Rumah Sakit SPGDT / PSC 119 & SISRUTE
* **User Story:** Sebagai Tim Jaga IGD (`P-02`), saya ingin menerima tiket kedatangan ambulans PSC 119 dan data rujukan SISRUTE sebelum pasien tiba, serta mengirim paket rujukan keluar otomatis.
* **Aturan Bisnis:** *Pre-Arrival Ticket* memuat ETA ambulans, estimasi ESI, foto EKG/TTV pra-RS, dan kebutuhan ruang isolasi/PONEK; rujukan keluar via SISRUTE otomatis melampirkan ringkasan IGD + hasil lab/PACS PDF ber-TTE BSrE.
* **Edge Cases:** Ambulans datang tanpa registrasi SISRUTE sebelumnya tetap diproses melalui triase cepat IGD dan ditautkan setelahnya.
* **Acceptance Criteria:** Tiket SISRUTE/PSC 119 yang diterima mengimpor data demografi & ringkasan rujukan ke formulir pra-triase IGD dalam 1 klik.

### `FR-019` | Wave 1 MVP | Serah Terima Pasien SBAR & Transfer Intra-RS (SKP 2)
* **User Story:** Sebagai Perawat IGD dan Perawat Bangsal/ICU (`P-03`), saya ingin melakukan serah terima SBAR terstruktur secara elektronik saat pasien pindah dari IGD ke ruang rawat agar informasi kritis (jalur IV, oksigen, drain, alergi) tersampaikan utuh.
* **Aturan Bisnis:** Formulir wajib SBAR (*Situation, Background, Assessment, Recommendation*) memuat TTV pra-berangkat, alat terpasang, hasil lab/nilai kritis tertunda, dan **Tanda Tangan Elektronik Ganda** (perawat pengirim + perawat penerima di ruangan tujuan) sebelum status transfer selesai.
* **Edge Cases:** Pasien Cito ke IBS langsung dari IGD melewati jalur serah terima SBAR pra-bedah bersama perawat OK.
* **Acceptance Criteria:** Perawat penerima di ruangan tidak dapat mengonfirmasi *Bed Occupied* transfer sebelum memverifikasi dan menandatangani formulir SBAR pengiriman.

### `FR-020` | Wave 1 MVP | Ringkasan Pelayanan Gawat Darurat Otomatis (PMK 24/2022)
* **User Story:** Sebagai Dokter IGD (`P-02`), saya ingin ringkasan gawat darurat terbentuk otomatis dari triase, SOAP, tindakan, obat, hingga instruksi pulang/rawat agar pasien pulang IGD selalu membawa salinan sah sesuai PMK 24/2022.
* **Aturan Bisnis:** Wajib memuat jam masuk-keluar, skor triase, TTV awal-akhir, diagnosis ICD-10, tindakan ICD-9-CM, obat pulang, kondisi pulang (Pulang/Rawat Inap/Rujuk/APS/Meninggal), serta TTE BSrE Dokter Jaga IGD.
* **Edge Cases:** Pasien pulang atas permintaan sendiri (APS) memicu *Informed Refusal* elektronik bertanda tangan pasien/wali + saksi sebelum ringkasan dicetak.
* **Acceptance Criteria:** Ringkasan gawat darurat selesai diterbitkan sebagai PDF/A-3 ter-TTE dan dikirim ke Portal Pasien serta SATUSEHAT `Composition`.

### `FR-021` | Wave 1 MVP | Mode Kontinuitas *Offline-First* IGD & Bangsal Kritis (`SQLite Wasm OPFS`)
* **User Story:** Sebagai Dokter & Perawat IGD (`P-02`/`P-03`), saya ingin tetap bisa melihat daftar alergi/obat aktif pasien dan mencatat TTV/tindakan walaupun jaringan lokal terputus sementara, agar layanan darurat tidak lumpuh.
* **Aturan Bisnis:** Service Worker `Serwist 9.x` + `SQLite Wasm 3.55.0` OPFS terenkripsi kunci sesi menyimpan salinan baca pasien IGD/ranap aktif serta antrean mutasi lokal (*offline write queue*) dengan `UUIDv7` & `Idempotency-Key`; saat koneksi kembali, antrean disinkronkan berurutan tanpa menimpa catatan server.
* **Edge Cases:** Sesi peramban dibersihkan atau operator berganti shift saat masih *offline* $\rightarrow$ mutasi lokal tetap terenkripsi hingga pengguna terautentikasi mengunggahnya sebelum *purge* otomatis.
* **Acceptance Criteria:** Dalam simulasi pemutusan LAN total selama 30 menit, petugas IGD tetap mampu mencatat triase, TTV, dan catatan resusitasi lalu tersinkronisasi 100% ke PostgreSQL saat LAN tersambung kembali.

### `FR-022` | Wave 1 MVP | Mekanisme *Break-the-Glass* (BTG) Kegawatdaruratan Lintas Unit
* **User Story:** Sebagai Dokter Jaga / Tim Code Blue (`P-02`), saya ingin membuka rekam medis pasien di luar unit perawatan saya secara darurat menggunakan *Break-the-Glass* agar keselamatan nyawa pasien tidak terhambat batas akses ABAC.
* **Aturan Bisnis:** Tombol **BTG** memerlukan otentikasi ulang (*step-up* FIDO2/TOTP), pemilihan kode alasan klinis darurat + deskripsi singkat, memberikan token akses terbatas **30–60 menit**, memicu **alert instan ke DPO / Kepala RM / SIEM Wazuh**, dan wajib diaudit forensik dalam $< 24$ jam.
* **Edge Cases:** Penyalahgunaan BTG (misal membuka rekam medis VIP/rekan kerja tanpa keterlibatan klinis) terdeteksi dalam laporan audit harian DPO.
* **Acceptance Criteria:** Setiap aktivasi BTG langsung mencatat baris imutabel di `audit.btg_events` dan otomatis mencabut akses sementara setelah durasi token habis.

---

## Modul C — Rawat Jalan Multi-Poliklinik Dinamis & Dokumen Hukum (`FR-023` s.d. `FR-036`)

### `FR-023` | Wave 1 MVP | *Metadata-Driven Dynamic JSON Schema Form Engine* (Ekspansi 10+ Tahun)
* **User Story:** Sebagai Admin Klinis / Komite Medis (`P-01`), saya ingin membuat atau memodifikasi formulir poliklinik spesialisasi baru melalui metadata JSON Schema berversi tanpa mengubah kode sumber inti dan tanpa merusak data historis 25 tahun.
* **Aturan Bisnis:** Setiap form didefinisikan oleh `form_template_id`, `version`, `effective_from/to`, `specialty_code`; setiap elemen input terikat ke kode standar (`loinc_code` / `snomed_code` / `openehr_path`); pengisian kunjungan lama selalu dirender dengan versi schema historisnya.
* **Edge Cases:** Pembaruan schema v2 saat terdapat draf kunjungan belum selesai pada v1 tetap menyelesaikan draf tersebut pada v1.
* **Acceptance Criteria:** Penambahan 1 form poliklinik subspesialisasi baru (misal Onkologi Paru) dapat dipublikasikan dan dirender di antarmuka klinis $< 5$ menit tanpa *redeploy* aplikasi Go/React.

### `FR-024` | Wave 1 MVP | Workspace 3-Kolom Poliklinik *Keyboard-First* & Pengkajian Awal Perawat
* **User Story:** Sebagai Dokter & Perawat Poli (`P-01`/`P-03`), saya ingin antarmuka 3-kolom cepat dengan pintasan keyboard (`Ctrl+K`) agar dapat memeriksa riwayat longitudinal, menulis SOAP, dan mengirim order tanpa berpindah halaman.
* **Aturan Bisnis:** Panel Kiri 25% (*Timeline, Problem List, Alergi, Obat Rutin, Lab/PACS*), Panel Tengah 50% (Pengkajian Perawat + SOAP Dokter), Panel Kanan 25% (*Order Cart, CDSS, Evidence Chips*); waktu respons interaksi $< 100\text{ ms}$; Pengkajian Perawat mencakup TTV, BB/TB/IMT otomatis, nyeri, risiko jatuh, gizi cepat, psikososial, dan skrining batuk.
* **Edge Cases:** Dokter membuka 2 pasien pada 2 tab browser berbeda dilindungi **Patient Context Banner Lock** (`X-Context-Patient-Id`), menolak penyimpanan apabila token tab tidak cocok dengan konteks header.
* **Acceptance Criteria:** Pengisian kunjungan kontrol poli standar dengan e-Resep dapat diselesaikan seluruhnya memakai keyboard dalam $\le 60$ detik.

### `FR-025` | Wave 1 MVP | Modul Form Spesialisasi Poli Paru & Respirasi (Layanan Unggulan)
* **User Story:** Sebagai Dokter Spesialis Paru (`P-01`), saya ingin formulir khusus respirasi terstruktur (mMRC, CAT, ACT, Indeks Brinkman, GOLD/GINA, paparan kerja) terhubung langsung dengan grafik spirometri, PACS toraks, dan TCM di layar yang sama.
* **Aturan Bisnis:** Kalkulasi otomatis **Indeks Brinkman** (batang/hari $\times$ tahun merokok) & *pack-years*, skor **mMRC (0–4)**, **CAT (0–40)**, **ACT (5–25)**, klasifikasi **GOLD (A/B/E)** & **GINA**, durasi batuk, estimasi volume hemoptisis, dan panel tren hasil spirometri/TCM/foto toraks *side-by-side*.
* **Edge Cases:** Pasien dengan skor CAT $\ge 10$ atau riwayat $\ge 2$ eksaserbasi sedang dalam setahun otomatis diklasifikasikan ke kelompok risiko tinggi GOLD E.
* **Acceptance Criteria:** Seluruh skor kuesioner terpetakan ke elemen diskrit JSONB dan *FHIR Observation* SATUSEHAT secara otomatis saat SOAP ditandatangani.

### `FR-026` | Wave 1 MVP | Modul Form Spesialisasi Poli Penyakit Dalam & Ko-Morbiditas TB-DM
* **User Story:** Sebagai Dokter Penyakit Dalam (`P-01`), saya ingin sistem menghitung otomatis eGFR CKD-EPI, melacak tren HbA1c, dan menandai interaksi manajemen ko-morbiditas TB + Diabetes Melitus.
* **Aturan Bisnis:** Kalkulasi **eGFR (CKD-EPI)** otomatis dari kreatinin LIS + usia + jenis kelamin dengan staging CKD (G1–G5); grafik tren HbA1c/GDP/GD2PP/lipid; *Charlson Comorbidity Index*; status kaki diabetik; flag otomatis pasien ko-morbiditas **TB–DM** untuk koordinasi dosis & kontrol glikemik ketat.
* **Edge Cases:** Penurunan eGFR $< 30\text{ ml/mnt}$ langsung menerbitkan sinyal ke CDSS CPOE untuk penyesuaian dosis obat eliminasi ginjal (seperti Etambutol/Levofloksasin).
* **Acceptance Criteria:** eGFR dan staging CKD tampil otomatis pada header panel Penyakit Dalam begitu hasil kreatinin baru dirilis dari LIS.

### `FR-027` | Wave 1 MVP | Modul Form Spesialisasi Poli Bedah Umum, Bedah Anak & Orthopedi
* **User Story:** Sebagai Dokter Bedah, Bedah Anak & Orthopedi (`P-01`), saya ingin kanvas anotasi anatomi dewasa/anak, evaluasi ROM sendi, kebutuhan implan konsinyasi, serta kewajiban memilih *Laterality* sebelum menyimpan diagnosis/rencana operasi.
* **Aturan Bisnis:** Kanvas SVG anotasi status lokalis dewasa dan anak/neonatus; skor nyeri VAS/NRS; derajat *Range of Motion* (ROM) sendi & status neurovaskular distal; **Mandatory Laterality Selector (`Kiri / Kanan / Bilateral / Midline`)** pada setiap organ berpasangan atau rencana tindakan; tombol pra-booking ruang OK IBS & permintaan implan konsinyasi.
* **Edge Cases:** Jika dokter lupa mengisi *Laterality* pada diagnosis fraktur ekstremitas/hernia inguinalis/abses lokasi berpasangan, tombol finalisasi melakukan *Tier 2 Soft-Stop* meminta konfirmasi sisi anatomi.
* **Acceptance Criteria:** Data *Laterality* dari poli otomatis terisi ke formulir *Site Marking* Pra-Bedah IBS dan kode **IM iDRG** tanpa diketik ulang.

### `FR-028` | Wave 1 MVP | Modul Form Spesialisasi Poli Kardiologi (Integrasi QTc & Kor Pulmonale)
* **User Story:** Sebagai Dokter Spesialis Jantung (`P-01`), saya ingin mencatat klasifikasi NYHA, temuan Ekokardiografi, dan pembacaan EKG 12-lead beserta nilai QTcF agar terhubung langsung dengan evaluasi pasien paru/TB-RO.
* **Aturan Bisnis:** Form terstruktur **NYHA (I–IV)**, CCS angina, EKG 12-lead (irama, HR, aksis, ST-T, PR, QRS, **QTcF** dengan alert $> 500\text{ ms}$), Ekokardiografi (**LVEF %, TAPSE, hipertensi pulmonal / cor pulmonale**), dan pemantauan target INR pengguna antikoagulan.
* **Edge Cases:** Nilai QTcF $> 500\text{ ms}$ yang disimpan di Poli Kardiologi pada pasien Klinik Pagoda TB-RO langsung memicu notifikasi kritis ke DPJP Paru.
* **Acceptance Criteria:** Pembacaan QTcF tercatat sebagai variabel numerik diskrit yang memicu aturan CDSS obat pemanjang QT.

### `FR-029` | Wave 1 MVP | Modul Form Spesialisasi Poli Anak (Kurva WHO/CDC, Imunisasi & Dosis BB)
* **User Story:** Sebagai Dokter Spesialis Anak (`P-01`), saya ingin sistem memplot otomatis berat, tinggi, lingkar kepala ke kurva WHO/CDC dan menghitung dosis obat berbasis kgBB untuk mencegah salah dosis pediatrik.
* **Aturan Bisnis:** Plotting otomatis **Z-Score Kurva WHO (0–5 thn) & CDC (5–18 thn)** (`BB/U`, `PB/TB-U`, `BB/TB`, `IMT/U`, Lingkar Kepala) dengan alert dini *Stunting*, *Wasting*, atau Gizi Buruk; skrining **KPSP**; riwayat imunisasi (nomor batch/antigen sinkron ke SATUSEHAT Imunisasi); serta kalkulator otomatis dosis **mg/kgBB/hari** di CPOE Anak.
* **Edge Cases:** Anak berat badan $> 50\text{ kg}$ tetap dibatasi agar perhitungan dosis mg/kgBB tidak melebihi dosis maksimum dewasa (*cap at adult max dose*).
* **Acceptance Criteria:** Grafik kurva pertumbuhan WHO tergambar otomatis dan dapat dicetak/diakses orang tua di Portal Pasien.

### `FR-030` | Wave 1 MVP | Modul Form Spesialisasi Poli Obgyn / ANC Terpadu
* **User Story:** Sebagai Dokter Obgyn & Bidan Poli (`P-01`/`P-03`), saya ingin kartu ANC elektronik menghitung HPL/usia gestasi otomatis, memetakan skor risiko Poedji Rochjati, dan menyertakan gambar USG untuk rujukan terencana PONEK.
* **Aturan Bisnis:** Pencatatan G-P-A, HPHT $\rightarrow$ kalkulasi otomatis HPL & usia gestasi (minggu+hari), TFU, Leopold I–IV, DJJ, **Skor Poedji Rochjati** (Hijau/Kuning/Merah risiko tinggi PONEK), riwayat Triple Eliminasi (HIV/Sifilis/Hep-B), dan lampiran citra USG dari PACS.
* **Edge Cases:** Jika flag `is_pregnant = true` aktif, seluruh modul CPOE di poli lain maupun IGD otomatis mengaktifkan pemeriksaan teratogenisitas obat.
* **Acceptance Criteria:** Penetapan usia gestasi $\ge 20$ minggu mengaktifkan template **MEOWS** bila ibu masuk IGD/VK/Rawat Inap.

### `FR-031` | Wave 1 MVP | Modul Form Spesialisasi Poli Gigi & Odontogram Digital Interaktif (WHO/FDI)
* **User Story:** Sebagai Dokter Gigi (`P-01`), saya ingin odontogram digital interaktif standar FDI dua digit yang membedakan kondisi awal, rencana perawatan, dan tindakan selesai serta terhubung ke SATUSEHAT.
* **Aturan Bisnis:** Penomoran **FDI Two-Digit System** lengkap: gigi permanen (**11–48**) & gigi sulung (**51–85**); anotasi per permukaan (**Mesial, Distal, Oklusal/Insisal, Bukal, Lingual**) dengan simbol baku; pemisahan *Existing*, *Treatment Plan*, dan *Done*; kalkulasi indeks **DMF-T / def-t** otomatis; jejak audit historis tingkat forensik DVI; pemetaan tiap elemen ke *FHIR Observation*.
* **Edge Cases:** Perubahan kondisi gigi pada kunjungan berikutnya menyimpan riwayat historis sebelum diubah (*timeline odontogram*).
* **Acceptance Criteria:** Klik permukaan gigi pada kanvas odontogram langsung memperbarui skor DMF-T dan menyusun item tindakan ICD-9-CM serta FHIR payload SATUSEHAT.

### `FR-032` | Wave 1 MVP | Modul Poli Mata, THT-KL, Saraf & Psikiatri (Sinergi Toksisitas TB-RO & DS4P)
* **User Story:** Sebagai Dokter Spesialis Mata, THT, Saraf, dan Jiwa (`P-01`), saya ingin formulir terstruktur yang juga mendukung evaluasi efek samping obat TB-RO (neuritis optik, ototoksisitas, neuropati perifer, psikiatri) serta perlindungan data sensitif kejiwaan.
* **Aturan Bisnis:**
  1. **Mata:** Visus Snellen/LogMAR, TIO, **Tes Buta Warna Ishihara** & lapang pandang (wajib untuk monitoring Linezolid/Etambutol TB-RO).
  2. **THT-KL:** Otoskopi/rinoskopi/laringoskopi & grafik **Audiometri Nada Murni** (250–8000 Hz untuk monitoring ototoksisitas aminoglikosida TB-RO).
  3. **Saraf:** GCS, 12 nervus kranialis, kekuatan motorik (0–5), **skor skrining neuropati perifer** (monitoring Linezolid/INH), **NIHSS** & **Indeks Barthel**.
  4. **Psikiatri:** Status mental, **PHQ-9**, **GAD-7**, risiko bunuh diri/efek Sikloserin, bertanda **`is_restricted_mental_health = true` (DS4P)** — catatan narasi psikoterapi **tersembunyi** dari poli lain tanpa izin eksplisit/BTG.
* **Edge Cases:** Pasien Klinik Pagoda dengan hasil Ishihara menurun atau ambang dengar turun $\ge 15\text{--}20\text{ dB}$ otomatis mengirim alert kritis ke tim DPJP Paru TB-RO.
* **Acceptance Criteria:** Pengguna dokter poli non-psikiatri yang membuka riwayat pasien hanya melihat ringkasan obat aktif (untuk keamanan interaksi CDSS) dan tidak dapat membaca narasi psikoterapi terkunci DS4P.

### `FR-033` | Wave 1 MVP | *Informed Consent* Elektronik Ganda & Penolakan Tindakan
* **User Story:** Sebagai Dokter & Pasien (`P-01`/`P-12`), saya ingin menandatangani persetujuan/penolakan tindakan medis secara digital menggunakan Signature Pad pasien dan TTE BSrE dokter agar sah secara hukum tanpa kertas.
* **Aturan Bisnis:** Menampilkan edukasi terstruktur (diagnosis, prosedur, indikasi, risiko, komplikasi, alternatif, prognosis); menangkap tanda tangan pasien/keluarga (Signature Pad + verifikasi hubungan wali) **DAN** TTE BSrE dokter pemberi informasi + saksi; dikunci sebagai **PDF/A-3** di Ceph/SeaweedFS S3 WORM; berlaku pula untuk formulir penolakan tindakan (*Informed Refusal*).
* **Edge Cases:** Kegagalan layanan BSrE sementara menempatkan dokumen di antrean penandatanganan *fallback queue* tanpa menahan tindakan darurat penyelamatan jiwa.
* **Acceptance Criteria:** Dokumen *Informed Consent* yang telah ditandatangani kedua belah pihak tidak dapat diubah isinya dan memiliki stempel waktu serta segel verifikasi PAdES-LTV valid.

### `FR-034` | Wave 1 MVP | Profil Ringkas Medis Rawat Jalan (PRMRJ)
* **User Story:** Sebagai DPJP Poliklinik (`P-01`), saya ingin PRMRJ terbentuk otomatis bagi pasien penyakit kronis kompleks atau kunjungan berulang $\ge 3$ kali agar riwayat penting lintas poli terbaca seketika (AKP/MRMIK STARKES).
* **Aturan Bisnis:** Otomatis memicu flag PRMRJ bila pasien memiliki $\ge 3$ diagnosis aktif, kunjungan berulang $\ge 3$ kali/bulan, atau pasien **TB-RO / PPOK / Asma / Kanker**; berisi ringkasan diagnosis kronis, alergi, operasi terdahulu, obat jangka panjang, dan riwayat rawat inap terakhir.
* **Edge Cases:** Penambahan alergi atau diagnosis kronis baru di poli mana pun langsung memutakhirkan tampilan kartu PRMRJ secara *real-time*.
* **Acceptance Criteria:** Kartu PRMRJ tampil menonjol di Panel Kiri workspace seluruh poliklinik dan IGD pada pasien berkriteria kronis.

### `FR-035` | Wave 1 MVP | Penerbitan Surat Keterangan Medis Ber-QR & TTE BSrE
* **User Story:** Sebagai Dokter (`P-01`) & Pasien (`P-12`), saya ingin menerbitkan Surat Keterangan Sehat, Sakit, Bebas TB/Hasil Terapi, atau Keterangan Medis lainnya dengan TTE BSrE dan QR Code verifikasi publik yang menjaga privasi diagnosis.
* **Aturan Bisnis:** Penandatanganan wajib TTE BSrE; dokumen PDF/A-3 memuat **QR Code Verifikasi Publik** yang saat dipindai membuka halaman portal terverifikasi berisi *Status Keabsahan, Nomor Surat, Tanggal Terbit, Nama Dokter Penandatangan, dan Inisial/Nama Terbatas* — **tanpa menampilkan detail diagnosis sensitif** (patuh UU PDP).
* **Edge Cases:** Dokter melakukan revisi surat yang salah ketik tanggal istirahat $\rightarrow$ surat lama otomatis dicabut statusnya (`status = REVOKED`) sehingga QR lama menampilkan peringatan *"Dokumen Telah Dicabut/Digantikan"*.
* **Acceptance Criteria:** Pemindaian QR surat yang masih berlaku menampilkan status valid `ACTIVE` beserta kecocokan SHA-256 hash dokumen; QR surat yang dicabut menampilkan status `REVOKED`.

### `FR-036` | Wave 1 MVP | Layanan Telemedisin Terintegrasi RME & Telefarmasi Rawat Jalan
* **User Story:** Sebagai Dokter Paru & Pasien Kronis Stabil (`P-01`/`P-12`), saya ingin konsultasi video jarak jauh tercatat langsung di RME utama disertai e-Resep terpadu pengiriman obat agar pasien kronis/TB stabil tidak harus mengantre fisik.
* **Aturan Bisnis:** Sesi video konsultasi terenkripsi (*peer-to-peer/WebRTC* on-prem atau kanal terotorisasi) terikat pada `Encounter` Telemedisin; dokter menulis SOAP di layar RME yang sama, menerbitkan *Tele-Consent*, dan mengirim e-Resep ke depo farmasi untuk diambil di loket cepat atau dikirim kurir (obat non-narkotika).
* **Edge Cases:** Penulisan obat golongan Narkotika/Psikotropika pada e-Resep Telemedisin **diblokir keras (*Hard-Stop*)** sesuai regulasi telemedisin Kemenkes.
* **Acceptance Criteria:** Konsultasi telemedisin menghasilkan *Encounter* SATUSEHAT `VR` (Virtual) dan memicu penagihan tarif paket telemedisin secara otomatis.

---

## Modul D — Modul Unggulan Pulmonologi & Klinik Pagoda TB-MDR/TB-RO (`FR-037` s.d. `FR-048`)

### `FR-037` | Wave 1 MVP | Penjaringan Otomatis Terduga TB (`Register TB-06`) & Kaskade Diagnostik Molekuler
* **User Story:** Sebagai Perawat / Case Manager Klinik Pagoda (`P-04`), saya ingin setiap pasien suspek TB dari IGD, Poli, atau Bangsal otomatis masuk ke Register TB-06 Digital beserta status sampel TCM/LPA/Kultur/DST agar tidak ada kasus hilang sebelum pengobatan (*lost pre-treatment*).
* **Aturan Bisnis:** Pemicu otomatis: (a) skrining batuk positif, (b) diagnosis kerja suspek TB, atau (c) order pemeriksaan sputum BTA/TCM GeneXpert; melacak status sampel hingga hasil TCM, LPA Lini 1 & 2, Kultur (LJ/MGIT), dan DST fenotipik; menyinkronkan data terduga secara **Single-Input ke SITB** via `interop-hub`.
* **Edge Cases:** Hasil TCM dari mesin GeneXpert menunjukkan `MTB Detected + Rifampicin Resistance Detected` $\rightarrow$ langsung menerbitkan **Alert Merah Prioritas Tinggi** ke Klinik Pagoda dan DPJP peminta dalam $< 10$ detik.
* **Acceptance Criteria:** Zero input ganda manual ke web SITB untuk register terduga TB-06; seluruh pasien dengan hasil TCM Rif-Resistan tanpa tindak lanjut $> 48$ jam tereskalasi di dashboard Pagoda.

### `FR-038` | Wave 1 MVP | *Decision Support* Penentuan Regimen TB-RO Nasional (BPaLM / BPaL / Jangka Pendek / Individual)
* **User Story:** Sebagai Dokter Paru / TAK Klinik Pagoda (`P-01`), saya ingin formulir kelayakan terpandu untuk memilih paduan **BPaLM, BPaL, Jangka Pendek, atau Individual** beserta perhitungan dosis otomatis berbasis berat badan agar sesuai Pedoman Nasional Kemenkes.
* **Aturan Bisnis:** Evaluasi otomatis kriteria kelayakan **BPaLM/BPaL** (usia $\ge 14$ tahun dari DOB, status resistensi fluorokuinolon: **BPaLM** jika sensitif/belum resistan, **BPaL** jika Pre-XDR resistan fluorokuinolon; durasi 6 bulan / 26 minggu dengan opsi ekstensi 9 bulan / 39 minggu); **Checklist Pengecualian Wajib** (bukan meningitis TB/SSP, osteoartikular, atau diseminata/milier, serta belum terpapar Bdq/Pa/Lzd/Dlm $> 1$ bulan); bila tidak memenuhi syarat, sistem memandu ke **Paduan Jangka Pendek All-Oral (9–11 bln)** atau **Individual (18–24 bln)**; wajib *Informed Consent* TB-RO + penetapan PMO sebelum resep pertama dilepas.
* **Edge Cases:** Penurunan berat badan pasien saat kontrol memicu saran penyesuaian kelompok rentang dosis berat badan pada peresepan OAT berikutnya.
* **Acceptance Criteria:** Dokter tidak dapat merilis resep perdana regimen BPaL/BPaLM sebelum checklist pengecualian SSP/tulang/milier, *Informed Consent* TB-RO, dan data PMO tersimpan.

### `FR-039` | Wave 1 MVP | Kalender Pemantauan Toksisitas Otomatis & Alert Kritis QTcF / Linezolid
* **User Story:** Sebagai Tim Klinis Klinik Pagoda (`P-01`/`P-04`), saya ingin sistem otomatis menjadwalkan dan memantau EKG QTcF, darah rutin, visus/Ishihara, neuropati perifer, audiometri, serta fungsi organ sesuai regimen TB-RO agar efek samping fatal dicegah sejak dini.
* **Aturan Bisnis:** Begitu `treatment_start_date` ditetapkan, kalender otomatis membuat jadwal *Baseline (M0), Minggu-2, Minggu-4, lalu Bulanan s.d. akhir terapi*:
  1. **EKG & Kalkulator QTcF (Fridericia):** Jika **QTcF $> 500\text{ ms}$** (atau kenaikan $> 60\text{ ms}$ dari baseline) $\rightarrow$ **Alert Merah Kritis**, instruksi hentikan sementara Bedaquiline/Moxifloxacin/Clofazimine, cek elektrolit (K/Mg/Ca), dan eskalasi evaluasi TAK.
  2. **Hematologi Linezolid:** Jika **Hb $< 8\text{ g/dL}$**, turun $> 2\text{ g/dL}$, atau Neutrofil $< 1.000$ $\rightarrow$ Alert panduan evaluasi penurunan dosis $600\text{ mg} \rightarrow 300\text{ mg}$ atau penghentian sementara.
  3. **Neuropati Perifer & Optik:** Kuesioner skrining kesemutan/kebas + tautan pemeriksaan **Visus & Ishihara** ke Poli Mata + **Audiometri** ke Poli THT (jika regimen injeksi aminoglikosida).
  4. **Kimia Klinik & Bakteriologi:** SGOT/SGPT ($> 3\times$ bergejala / $> 5\times$ ULN), Ureum/Kreatinin, Elektrolit, TSH, serta tren konversi kultur BTA/MGIT bulanan.
* **Edge Cases:** Jika pemeriksaan terjadwal di Minggu ke-2/Bulan ke-N terlewat saat pasien datang kontrol poli, sistem menyorot pesanan lab/EKG yang tertunda di Panel Order Dokter.
* **Acceptance Criteria:** Input hasil QTcF $512\text{ ms}$ langsung memicu banner peringatan merah pada layar Klinik Pagoda, Kardiologi, dan CDSS CPOE saat resep OAT dibuka.

### `FR-040` | Wave 1 MVP | Modul MESO Aktif TB-RO & Integrasi e-MESO BPOM / SITB
* **User Story:** Sebagai Apoteker & Perawat Klinik Pagoda (`P-04`/`P-05`), saya ingin mencatat kejadian efek samping obat (MESO Aktif) lengkap dengan derajat CTCAE dan kausalitas sehingga otomatis terlaporkan ke SITB dan e-MESO BPOM.
* **Aturan Bisnis:** Mencatat kode efek samping, tanggal onset, **derajat keparahan CTCAE (Grade 1–4)**, penilaian kausalitas tiap obat regimen, tindakan pada obat (*Lanjut / Kurangi Dosis / Stop Sementara / Stop Permanen*), dan luaran; dikirim lewat Outbox ke SITB dan e-MESO BPOM.
* **Edge Cases:** Kejadian Efek Samping Serius (*Serious Adverse Event* / SAE Grade 3–4 atau rawat inap/ancaman nyawa) memicu notifikasi segera ke Ketua TAK TB-RO dan Komite Mutu (IKP) dalam $< 24$ jam.
* **Acceptance Criteria:** Laporan MESO Grade 3 tersimpan dengan tautan ID episode TB-RO dan masuk antrean sinkronisasi SITB serta e-MESO tanpa entri ganda.

### `FR-041` | Wave 1 MVP | Modul DOT (*Directly Observed Therapy*) & VOT (*Video Observed Therapy*)
* **User Story:** Sebagai Pasien TB-RO (`P-12`) & Case Manager Pagoda (`P-04`), saya ingin mengunggah video minum obat harian ter-timestamp dari rumah (VOT) dan memverifikasinya secara massal (*batch*) agar kepatuhan menelan obat terjaga lintas kabupaten.
* **Aturan Bisnis:** **DOT** mencatat kehadiran fisik tatap muka via scan kartu/gelang; **VOT** menerima unggahan video singkat harian dari Portal Pasien/WhatsApp berstempel waktu & lokasi terverifikasi; Case Manager melihat antrean **Batch Video Gallery** dengan tombol 1-klik (`Valid Ditelan / Minta Ulang / Telepon Pasien`).
* **Edge Cases:** Video gagal diunggah karena sinyal desa lemah tetap tersimpan di antrean aplikasi pasien untuk diunggah otomatis saat sinyal pulih, sambil mencatat timestamp asli rekaman.
* **Acceptance Criteria:** Petugas Pagoda dapat memverifikasi 30 kiriman video VOT harian dalam $< 5$ menit dan status kepatuhan langsung memperbarui kartu pengobatan digital pasien & SITB.

### `FR-042` | Wave 1 MVP | Investigasi Kontak Serumah, TPT & Peringatan Dini Mangkir (LTFU)
* **User Story:** Sebagai Case Manager Klinik Pagoda (`P-04`), saya ingin memetakan daftar anggota keluarga serumah, melacak Terapi Pencegahan Tuberkulosis (TPT), dan menerima peringatan berjenjang bila pasien telat minum obat/kontrol agar angka *Loss to Follow-Up* (LTFU) ditekan maksimal.
* **Aturan Bisnis:** Sub-modul *Contact Investigation* terikat ke `patient_uuid` indeks kasus (daftar kontak serumah, usia, gejala, status foto toraks/TST/IGRA, regimen TPT misal Levofloksasin); mesin **Alert LTFU Otomatis**: **H+1** tidak absen DOT/VOT/ambil obat (Alert kuning Pagoda + WA pengingat ramah pasien & PMO), **H+3** (tugas panggilan telepon terstruktur ke pasien/PMO + notif Puskesmas satelit), **H+7 s.d. H+14** (status **Risiko Tinggi LTFU** + laporan kunjungan rumah ke Dinkes Kab/Kota).
* **Edge Cases:** Pasien pindah alamat atau rujuk balik ke faskes asal mengubah status menjadi *Pindah Pengobatan (Transfer Out)* ke SITB sehingga tidak memicu alert palsu LTFU.
* **Acceptance Criteria:** Ketidakhadiran pasien melebihi 24 jam dari jadwal ambil obat/VOT secara otomatis mengirim pesan WhatsApp pengingat ke pasien & PMO serta membuka tugas tindak lanjut di dashboard Pagoda.

### `FR-043` | Wave 1 MVP | Modul Spirometri Terstruktur (Standar ATS/ERS 2021/2022 & Persamaan GLI)
* **User Story:** Sebagai Dokter Paru & Teknisi Spirometri (`P-01`/`P-06`), saya ingin mengimpor hasil spirometer otomatis dan menghitung Bronchodilator Response (BDR) sesuai standar ATS/ERS 2021/2022 berbasis nilai prediksi GLI tanpa kalkulasi manual.
* **Aturan Bisnis:** Mengimpor PDF + data diskrit (`XML/HL7/CSV`) atau input terstruktur: `FVC`, `FEV1`, `FEV1/FVC`, `FEF25-75%`, `PEF`, nilai prediksi **GLI**, **Z-Score**, & **Lower Limit of Normal (LLN)** serta grafik *Flow-Volume Loop* & *Volume-Time Curve*; **Kalkulator BDR ATS/ERS 2021/2022**: $\text{BDR} = \frac{\text{Post-BD} - \text{Pre-BD}}{\text{Nilai Prediksi GLI}} \times 100\%$, otomatis menandai **Positif/Signifikan** jika **$> 10\%$ dari nilai prediksi** pada `FEV1` atau `FVC` (sambil menampilkan selisih absolut ml sebagai referensi); diakhiri interpretasi terstruktur + TTE BSrE Sp.P.
* **Edge Cases:** Perubahan tanggal lahir atau tinggi badan pasien sebelum uji memicu peringatan kalibrasi ulang prediksi GLI.
* **Acceptance Criteria:** Berkas hasil spirometri diarsipkan ke Orthanc PACS sebagai *Encapsulated PDF* / *Waveform* dan nilai BDR terhitung persis $\frac{\text{Post}-\text{Pre}}{\text{Pred}} \times 100\%$ sesuai standar ATS/ERS 2021/2022.

### `FR-044` | Wave 1 MVP | Modul Bronkoskopi Terpadu (Peta Trakeobronkial, DICOM Video & Pelacakan BAL)
* **User Story:** Sebagai Dokter Paru Intervensi (`P-01`), saya ingin mencatat laporan bronkoskopi menggunakan diagram pohon trakeobronkial, melampirkan foto/klip video langsung dari menara endoskopi ke PACS, dan mengirim sampel BAL ke Lab dalam 1 klik.
* **Aturan Bisnis:** Checklist Pra-Bronkoskopi (faal hemostasis, puasa $\ge 6$ jam, *Informed Consent* TTE, CT-Thorax, SpO2, APD airborne bila suspek TB); Intra-Bronkoskopi (diagram trakea/karina/segmen B1–B10, prosedur BAL/washing/brushing/biopsi/TBNA/ekstraksi benda asing, sedasi/anestesi, komplikasi); tangkapan foto & klip video H.265 langsung masuk **Orthanc PACS** (*DICOM Video Endoscopic*); tombol 1-klik cetak label barcode spesimen BAL ke **Mikrobiologi (TCM/BTA/Kultur)** & **PA**; serta timer observasi 2 jam pasca-tindakan termasuk verifikasi pulihnya **refleks menelan (*gag reflex*)**.
* **Edge Cases:** Pasien belum pulih refleks menelannya pasca-anestesi topikal laring $\rightarrow$ sistem menandai larangan asupan oral pada lembar instruksi perawat/gizi.
* **Acceptance Criteria:** Video & foto bronkoskopi tampil di *Zero-Footprint DICOM Viewer* dalam RME pasien dan kode prosedur ICD-9-CM (`33.22–33.24`) otomatis tercatat ke episodenya.

### `FR-045` | Wave 1 MVP | Modul Terapi Inhalasi / Nebulizer & Bilik Induksi Sputum Tekanan Negatif
* **User Story:** Sebagai Dokter & Perawat Ruang Tindakan Paru (`P-01`/`P-03`), saya ingin memesan terapi inhalasi/induksi sputum, mencatat respons klinis pre/post, serta menjamin jeda pembersihan udara antar-pasien di bilik bertekanan negatif.
* **Aturan Bisnis:** Order dosis kombinasi obat bronkodilator/mukolitik/kortikosteroid atau NaCl 3% induksi sputum; form observasi pre- & post-tindakan (RR, SpO2, *wheezing*, APE/*Peak Flow*); pelacakan pemakaian bilik nebulisasi/induksi bertekanan negatif dengan timer jeda ventilasi pengenceran aerosol antar-pasien.
* **Edge Cases:** Pasien TB/suspek TB dilarang menjalani nebulisasi di ruang tindakan umum tanpa bilik bertekanan negatif (*Hard-Stop* pemilihan ruangan).
* **Acceptance Criteria:** Riwayat respons APE/SpO2 pre dan post-nebulisasi langsung terlihat di grafik observasi IGD/Poli Paru dan memicu *auto-charge* obat/tindakan.

### `FR-046` | Wave 1 MVP | Modul Klinik Asma, PPOK, ILD & Klinik Berhenti Merokok (KBM)
* **User Story:** Sebagai Dokter Paru & Konselor KBM (`P-01`), saya ingin memantau tren jangka panjang Asma/PPOK/ILD serta mengelola pasien Klinik Berhenti Merokok (skor Fagerström, CO Analyzer, 5A/5R) secara terstruktur.
* **Aturan Bisnis:** Grafik longitudinal eksaserbasi, checklist 7 langkah teknik inhaler (MDI/DPI/Turbuhaler), skor ACT/CAT/mMRC, tracking antifibrotik & LTOT pada ILD; sub-modul **KBM**: **Fagerström Test (0–10)**, input kadar **CO ekspirasi (ppm & %COHb)**, protokol konseling **5A & 5R**, penetapan **Quit Date**, farmakoterapi (NRT/Vareniklin/Bupropion), dan pengingat follow-up otomatis Bulan ke-1, 3, 6, 12 via WhatsApp/Portal.
* **Edge Cases:** Pasien dengan riwayat eksaserbasi berulang memicu peninjauan ulang teknik inhaler di formulir edukasi perawat sebelum menaikkan dosis obat.
* **Acceptance Criteria:** Pengingat otomatis follow-up KBM Bulan ke-1/3/6/12 terjadwal secara otomatis begitu *Quit Date* disimpan.

### `FR-047` | Wave 1 MVP | Monitoring PPI Airborne & Sensor Ruang Isolasi Tekanan Negatif
* **User Story:** Sebagai Kepala Ruangan Isolasi & Komite PPI (`P-03`/`P-08`), saya ingin melihat status tekanan negatif ($\text{Pa}$) dan pertukaran udara ($\text{ACH}$) ruang isolasi TB-MDR secara langsung di *nurse station* dengan alarm otomatis bila tekanan gagal.
* **Aturan Bisnis:** Integrasi pembacaan sensor ruangan isolasi: batas minimum **$-2,5\text{ Pa}$** (rentang aman operasional **$-5\text{ s.d. } -15\text{ Pa}$**), laju **$\ge 12\text{ ACH}$**, status pintu *anteroom*, usia filter **HEPA** & lampu **UVGI**; jika tekanan hilang ($> -2,5\text{ Pa}$) $> 60$ detik $\rightarrow$ alarm visual nurse station + tiket otomatis ke IPSRS/PPI + penguncian penerimaan pasien baru di kamar tersebut.
* **Edge Cases:** Sensor terputus (*offline*) lebih dari 5 menit menampilkan status *"Sensor Offline — Wajib Cek Manometer Magnehelic Manual"* alih-alih menampilkan angka palsu "Hijau".
* **Acceptance Criteria:** Simulasi kehilangan tekanan negatif ke $0\text{ Pa}$ selama 65 detik memicu alarm di dashboard bangsal, tiket IPSRS, dan memblokir *Bed Allocation* kamar tersebut.

### `FR-048` | Wave 1 MVP | Register & Pelaporan Program TB Nasional Lintas Unit (`Prognas TB`)
* **User Story:** Sebagai Tim DOTS / Komite Mutu (`P-04`/`P-08`), saya ingin ringkasan kinerja Prognas TB (angka penjaringan, penemuan kasus, konversi dahak, keberhasilan pengobatan, dan cakupan TB-HIV) terkompilasi otomatis untuk akreditasi STARKES & Dinkes.
* **Aturan Bisnis:** Agregasi otomatis dari modul Klinik Pagoda, Poli Paru, IGD, Bangsal, LIS Mikrobiologi, dan SIHA 2.1 (skrining HIV wajib pada seluruh pasien TB terkonfirmasi).
* **Edge Cases:** Pasien TB tanpa catatan status tes HIV memunculkan pengingat *Tier 3* order skrining HIV di panel kunjungan berikutnya.
* **Acceptance Criteria:** Laporan Prognas TB & rekap bulanan Dinkes Kab. Cirebon dapat diekspor dalam 1 klik dengan angka yang 100% cocok terhadap register SITB.

---

## Modul E — Rawat Inap, Askep 3S, ADIME, ICU, IBS & VK PONEK (`FR-049` s.d. `FR-064`)

### `FR-049` | Wave 1 MVP | SLA Asesmen Awal Medis & Keperawatan Multidisiplin (< 24 Jam)
* **User Story:** Sebagai DPJP & Perawat Rawat Inap (`P-01`/`P-03`), saya ingin sistem memulai penghitung waktu SLA asesmen awal sejak admisi (target $< 24$ jam medis & $< 2$ jam keperawatan) agar keselamatan awal pasien dan kepatuhan SE Dirjen Keslan 8399/2026 terjaga.
* **Aturan Bisnis:** Timer dimulai saat `admitted_to_bed_at`; peringatan kuning pada jam ke-18; melewati jam ke-24 menandai **Varian KLPCM** dan menekan skor indikator kepatuhan asesmen.
* **Edge Cases:** Pasien masuk hari libur/malam hari di-handle awal oleh Dokter Jaga Ruangan, namun tetap wajib diverifikasi DPJP pada visite pertama maksimal $1\times 24$ jam.
* **Acceptance Criteria:** Daftar pasien rawat inap menampilkan badge sisa waktu SLA asesmen awal secara real-time di dashboard DPJP dan Kepala Ruangan.

### `FR-050` | Wave 1 MVP | Asuhan Keperawatan Relasional Terstruktur (3S PPNI: SDKI – SLKI – SIKI)
* **User Story:** Sebagai Perawat Rawat Inap (`P-03`), saya ingin menegakkan diagnosis SDKI, luaran SLKI dengan target skala 1–5, dan intervensi SIKI secara relasional tanpa mengetik bebas berulang di tiap shift.
* **Aturan Bisnis:** Tabel referensi `m_sdki` (`D.xxxx`), `m_slki` (`L.xxxx`), `m_siki` (`I.xxxx`), dan mapping `rel_sdki_slki` / `rel_sdki_siki` menyaring pilihan luaran & intervensi linier; perawat menetapkan skor awal vs target SLKI (1–5) dan mencentang aktivitas *Care Plan* (Observasi, Terapeutik, Edukasi, Kolaborasi) tiap shift.
* **Edge Cases:** Jika perawat butuh intervensi tambahan lintas diagnosis sekunder, dapat menambahkan *Care Plan* pendukung tanpa merusak garis tautan SDKI utama.
* **Acceptance Criteria:** Pemilihan `D.0001 Bersihan Jalan Napas Tidak Efektif` langsung menyaring opsi `L.01001` & `I.01011`/`I.01014` serta menghasilkan payload *FHIR CarePlan* SATUSEHAT.

### `FR-051` | Wave 1 MVP | Asuhan Gizi Klinis Terstruktur (ADIME, MST, STRONGkids & Sisa Makanan)
* **User Story:** Sebagai Dietisien / Ahli Gizi (`P-03`), saya ingin menerima rujukan otomatis saat skrining MST ($\ge 2$) atau STRONGkids ($\ge 1$) berisiko, menyusun rencana **ADIME**, dan memantau sisa makanan Comstock pasien.
* **Aturan Bisnis:** **A** (antropometri, albumin/Hb/GDS dari LIS, klinis), **D** (PES IDNT), **I** (hitung kebutuhan energi/protein termasuk diet **TKTP** pasien TB-RO + order elektronik ke dapur), **M/E** (kurva BB & log sisa makanan visual Comstock $0\%, 25\%, 50\%, 75\%, 100\%$); hasil ADIME otomatis terekam sebagai 4 pilar bukti malnutrisi untuk casemix.
* **Edge Cases:** Penurunan berat badan berlanjut meski mendapat diet TKTP memicu konsul nutrisi enteral/oral nutrition supplement (ONS) ke DPJP.
* **Acceptance Criteria:** Skor MST $\ge 2$ pada asesmen perawat langsung membuat tiket konsul gizi otomatis di antrean Ahli Gizi dalam $< 5$ detik.

### `FR-052` | Wave 1 MVP | CPPT Terintegrasi Multidisiplin, *Optimistic Locking* & Verifikasi DPJP (TULBAKON)
* **User Story:** Sebagai DPJP, Dokter Jaga, Perawat, Apoteker & Dietisien (`P-01`/`P-03`/`P-05`), saya ingin menulis SOAP pada satu linimasa CPPT terpadu yang tidak saling menimpa dan dapat diverifikasi oleh DPJP via TTE.
* **Aturan Bisnis:** Setiap catatan diberi warna profesi berbeda; memakai **Optimistic Locking (`version`)** agar dua pengguna tidak menimpa draf bersamaan; setelah di-*Sign*, catatan **terkunci permanen** (`append-only`, koreksi wajib lewat **Addendum**); instruksi lisan/telepon darurat wajib konfirmasi **TULBAKON** DPJP dalam $\le 1\times 24$ jam (SKP 2).
* **Edge Cases:** Apabila dua PPA menyunting episode bersamaan, penyimpan kedua mendapat notifikasi perbedaan versi tanpa kehilangan teks yang sudah diketiknya (*merge preview*).
* **Acceptance Criteria:** Percobaan `UPDATE`/`DELETE` langsung pada catatan CPPT ter-TTE ditolak oleh trigger DB; mode *"Verifikasi Batch DPJP"* menandatangani catatan PPA 24 jam terakhir.

### `FR-053` | Wave 1 MVP | Grafik Klinis Terpadu TTV, Nyeri Multi-Skala, Risiko Jatuh & Braden Scale
* **User Story:** Sebagai Perawat & DPJP (`P-03`/`P-01`), saya ingin melihat kurva TTV, EWS, nyeri, risiko jatuh, dan risiko luka tekan dalam satu grafik kronologis agar evaluasi kondisi dan intervensi pasien akurat.
* **Aturan Bisnis:** Skala nyeri otomatis menyesuaikan usia/status: **NRS/VAS (0–10)** dewasa, **Wong-Baker FACES** anak 3–8 thn, **FLACC** anak $< 3$ thn, **NIPS** neonatus, **CPOT** ICU tersedasi/terintubasi + timer re-asesmen 30–60 menit pasca-analgesik; Risiko Jatuh **Morse Fall Scale** ($\ge 45$ tinggi) & **Humpty Dumpty** ($\ge 12$ tinggi); **Braden Scale** (6–23, skor $\le 14$ otomatis menyisipkan jadwal alih baring tiap 2 jam ke *Care Plan*).
* **Edge Cases:** Perubahan kondisi pasien pasca-operasi atau perubahan kesadaran otomatis membuka pengingat asesmen ulang risiko jatuh dan Braden.
* **Acceptance Criteria:** Skor Morse $\ge 45$ otomatis menampilkan badge kuning pada banner pasien dan mencetak instruksi gelang kuning SKP 6.

### `FR-054` | Wave 1 MVP | ICU / HCU Flowsheet (Ventilator Timer, Fluid Balance WSD & Titrasi Double-Check)
* **User Story:** Sebagai Perawat & Dokter Intensif ICU (`P-01`/`P-03`), saya ingin flowsheet 24 jam yang melacak setting ventilator, rasio P/F, fluid balance termasuk drain WSD, dan kalkulator titrasi infus dengan *Double-Check* aman.
* **Aturan Bisnis:** Input/tampilan per jam: Mode ventilasi, FiO2, PEEP, Vt, $P_{\text{peak}}/P_{\text{plat}}$, **PaO2/FiO2 Ratio** dari AGD LIS, **VAP Bundle Checklist** harian; **Ventilator Cumulative Timer** presisi memisahkan invasif (`96.71/96.72`) vs NIV (`93.90`) vs HFNC (`93.96`); **Fluid Balance** menghitung Input vs Output (termasuk *Urine Output* $\text{ml/kgBB/jam}$ — alert oliguria $< 0,5\text{ ml/kgBB/jam}$, dan **Drain WSD** volume/warna/undulasi/*air leak*) per shift, 24 jam, dan kumulatif; kalkulator titrasi ($\text{ml/jam} \leftrightarrow \text{mcg/kgBB/mnt}$) mewajibkan verifikasi **Perawat Kedua** setiap perubahan laju obat kritis.
* **Edge Cases:** Pasien keluar ICU sementara untuk CT-Scan tetap menjaga kesinambungan timer ventilator portabel jika masih terintubasi.
* **Acceptance Criteria:** Kalkulator balans cairan dan urine output per kgBB/jam memperbarui ringkasan kumulatif instan setiap entri per jam, serta perubahan laju norepinefrin ditolak sebelum ID & PIN perawat kedua terverifikasi.

### `FR-055` | Wave 2 | Streaming Otomatis Bedside Monitor, Ventilator & Infusion Pump via `IEEE 11073 SDC`
* **User Story:** Sebagai Perawat ICU (`P-03`), saya ingin data tanda vital, parameter ventilator, dan laju pompa infus mengalir otomatis ke flowsheet ICU setiap jam untuk diverifikasi (*validate-and-sign*) tanpa mengetik satu per satu.
* **Aturan Bisnis:** `iomt-device-gateway` di `VLAN-30` menerjemahkan aliran protokol **IEEE 11073 SDC / HL7** ke `TimescaleDB 2.32.2`; data masuk berstatus `UNVERIFIED_DEVICE_STREAM` hingga perawat meninjau artefak/noise dan mengklik **Validate-and-Sign** per jam agar sah masuk RME resmi.
* **Edge Cases:** Kabel SpO2 terlepas memicu nilai nol artifak $\rightarrow$ perawat menandai titik tersebut *Invalid Artifact* sebelum tanda tangan jam sehingga tidak memicu alert palsu.
* **Acceptance Criteria:** Aliran data monitor dan ventilator muncul pada baris draf jam berjalan ICU Flowsheet dalam $< 5$ detik setelah pembacaan alat di `VLAN-30`.

### `FR-056` | Wave 1 MVP | Sub-Modul Flowsheet Perinatologi / NICU Dasar
* **User Story:** Sebagai Dokter Anak & Perawat Perinatologi (`P-01`/`P-03`), saya ingin mencatat Ballard Score, APGAR, kurva Fenton prematur, fototerapi, dan log ASI perah ber-barcode ibu-bayi.
* **Aturan Bisnis:** Form khusus **Ballard Score**, **APGAR (1/5/10 mnt)**, grafik pertumbuhan **Fenton**, kontrol suhu inkubator/warmer, durasi **Fototerapi** + proteksi mata + bilirubin kontrol, serta pelacakan barcode botol **ASI Perah** yang harus cocok dengan gelang bayi sebelum diberikan (*BCMA ASI*).
* **Edge Cases:** Percobaan memindai botol ASI milik ibu lain pada gelang bayi memicu **Hard-Stop Merah** ("SALAH BAYI / ASI TERTUKAR").
* **Acceptance Criteria:** Pemberian ASI perah tercatat setelah verifikasi scan gelang bayi dan label botol ASI ibu yang terpasang padanya.

### `FR-057` | Wave 1 MVP | *Discharge Planning* & Pengaturan Peralatan Medis Rumah
* **User Story:** Sebagai Perawat Penanggung Jawab Asuhan (`P-03`), saya ingin menyusun *Discharge Planning* sejak 24–48 jam awal admisi agar pasien paru dengan kebutuhan O2/nebulizer atau OAT jangka panjang siap pulang dengan aman.
* **Aturan Bisnis:** Skrining kompleksitas dalam 24–48 jam admisi; checklist edukasi multidisiplin (perawat, apoteker PIO, gizi, fisioterapis respirasi); koordinasi surat rujuk balik ke FKTP/Puskesmas atau Klinik Pagoda sebelum tanggal kepulangan.
* **Edge Cases:** Perubahan mendadak kebutuhan alat oksigen rumah pada H-1 pulang memicu pemberitahuan otomatis ke tim edukasi & farmasi/alkes.
* **Acceptance Criteria:** Seluruh poin edukasi *Discharge Planning* terkompilasi ke ringkasan instruksi pasien pada Resume Pulang.

### `FR-058` | Wave 1 MVP | Penjadwalan Kamar Operasi IBS (Elektif, Cito & Isolasi Airborne)
* **User Story:** Sebagai Koordinator IBS (`P-03`/`P-01`), saya ingin papan jadwal operasi memvalidasi ketersediaan ruang OK (termasuk OK Tekanan Negatif), tim bedah/anestesi, CSSD, BDRS, dan implan konsinyasi sebelum jadwal dikunci.
* **Aturan Bisnis:** Pemisahan **Elektif** vs **Cito** (untuk PONEK SC Emergensi langsung menyalakan timer SLA $\le 30$ menit); *Pessimistic Lock* slot ruang OK mencegah bentrok jam; cek otomatis flag `airborne_precaution` pasien untuk mewajibkan ruang OK berprotokol airborne; pembatalan/penundaan operasi elektif wajib pilih alasan terstruktur untuk **INM Penundaan Operasi Elektif**.
* **Edge Cases:** Masuknya kasus Cito menggeser jadwal elektif $\rightarrow$ memicu alur penjadwalan ulang otomatis dengan kode alasan *"Tergeser Kasus Emergensi/Cito"* untuk audit INM.
* **Acceptance Criteria:** Booking slot OK bentrok jam atau tanpa set CSSD/implan konsinyasi yang siap memberikan peringatan sebelum konfirmasi final.

### `FR-059` | Wave 1 MVP | Asesmen Pra-Anestesi, Pra-Bedah, *Site Marking* & *Informed Consent* Hard-Stop
* **User Story:** Sebagai Dokter Bedah & Anestesi (`P-01`), saya ingin asesmen pra-bedah, penandaan lokasi (*Site Marking* dengan laterality), skor ASA/Mallampati, dan cek kelengkapan *Informed Consent* wajib beres sebelum pasien masuk ruang OK.
* **Aturan Bisnis:** Pra-Bedah mencatat *Site Marking* di diagram tubuh + wajib *Laterality*; Pra-Anestesi mencatat **ASA (I–VI + E)**, **Mallampati (I–IV)**, komorbid respirasi, dan teknik anestesi; **Hard-Stop** menolak status pasien menjadi `In-OR` apabila *Informed Consent* Bedah & Anestesi belum ber-TTE sah.
* **Edge Cases:** Pasien Cito tidak sadar tanpa keluarga mengikuti jalur penyelamatan nyawa sesuai ketentuan medikolegal dengan dokumentasi dua dokter penanggung jawab.
* **Acceptance Criteria:** Tombol *"Masuk Ruang OK"* terkunci apabila salah satu dari Asesmen Pra-Anestesi, Pra-Bedah, atau *Informed Consent* masih kosong.

### `FR-060` | Wave 1 MVP | *WHO Surgical Safety Checklist* Digital 3-Gerbang Terkunci (*Hard-Stop*)
* **User Story:** Sebagai Tim Bedah, Anestesi & Perawat OK (`P-01`/`P-03`), saya ingin menjalankan Sign-In, Time-Out, dan Sign-Out digital yang berurutan dan terkunci agar insiden salah sisi/kassa tertinggal mustahil terjadi (SKP 4).
* **Aturan Bisnis:** Tiga gerbang berurutan (*sequential hard-lock*):
  1. **Sign-In** (sebelum induksi: identitas SKP 1, *site mark*, consent, mesin anestesi/oksigen, alergi, risiko jalan napas & perdarahan $> 500\text{ ml}$ / $7\text{ ml/kg}$ anak).
  2. **Time-Out** (sebelum insisi: perkenalan tim, konfirmasi Tepat Pasien/Lokasi/Prosedur SKP 4, antibiotik profilaksis $\le 60$ menit pra-insisi terhubung e-MAR, penayangan radiologi PACS).
  3. **Sign-Out** (sebelum keluar OK: nama tindakan aktual, **penghitungan kassa/jarum/instrumen 100% cocok** — **Hard-Stop mutlak** mengunci penutupan operasi bila ada selisih sebelum protokol pencarian/foto rontgen & IKP dijalankan!, pelabelan spesimen PA, dan masalah alat ke IPSRS).
* **Edge Cases:** Terdapat perluasan operasi di tengah prosedur $\rightarrow$ catatan nama prosedur aktual di *Sign-Out* memperbarui tagihan tindakan dan kode ICD-9-CM otomatis.
* **Acceptance Criteria:** Laporan Operasi tidak dapat di-TTE final selama hitungan kassa/jarum/instrumen pada *Sign-Out* menunjukkan selisih $\ne 0$.

### `FR-061` | Wave 1 MVP | Laporan Operasi, Log Implan Barcode & Grafik Anestesi Intra-Operatif
* **User Story:** Sebagai Dokter Operator & Penata/Dokter Anestesi (`P-01`/`P-03`), saya ingin mencatat grafik anestesi 5-menitan, obat/cairan/perdarahan intra-op, dan nomor lot/UDI implan langsung ke Laporan Operasi ber-TTE.
* **Aturan Bisnis:** Grafik TTV 5-menitan; pencatatan waktu insisi–tutup luka; diagnosis pra & pasca-bedah; prosedur ICD-9-CM; barcode/lot/serial number implan terikat ke pasien & vendor konsinyasi; TTE BSrE operator.
* **Edge Cases:** Tindakan melibatkan dua operator spesialis berbeda (misal Bedah Umum + Bedah Anak/Orthopedi) mendukung entri laporan gabungan atau terpisah dalam satu episode OK.
* **Acceptance Criteria:** Pemindaian barcode implan di OK otomatis menautkan nomor seri implan ke Resume Medis pasien dan ke tagihan/pengakuan utang konsinyasi.

### `FR-062` | Wave 1 MVP | Ruang Pemulihan PACU (Skor Aldrete, Steward & Bromage) & SBAR Pasca-Bedah
* **User Story:** Sebagai Perawat Pemulihan PACU (`P-03`), saya ingin memantau skor pemulihan sesuai jenis anestesi dan usia (Aldrete, Steward, Bromage) hingga pasien aman dipindahkan ke bangsal atau ICU.
* **Aturan Bisnis:** Kalkulator otomatis: **Aldrete** dewasa GA (keluar $\ge 8\text{--}9$), **Steward** anak (keluar $\ge 5$), **Bromage** regional/spinal (keluar $\le 2$); wajib menutup serah terima **SBAR** dengan perawat ruangan tujuan sebelum transfer selesai.
* **Edge Cases:** Pasien dengan skor Aldrete tidak kunjung mencapai $\ge 8$ setelah 2 jam observasi memicu pemberitahuan otomatis ke Dokter Sp.An untuk evaluasi pindah ke HCU/ICU.
* **Acceptance Criteria:** Tombol *"Transfer Keluar PACU ke Bangsal"* memblokir perpindahan apabila skor pemulihan masih di bawah ambang batas tanpa persetujuan khusus Dokter Anestesi.

### `FR-063` | Wave 1 MVP | Partograf Digital *WHO Labour Care Guide* (LCG — Fase Aktif 5 cm)
* **User Story:** Sebagai Bidan & Dokter Obgyn VK (`P-03`/`P-01`), saya ingin mencatat persalinan menggunakan Partograf *WHO Labour Care Guide* (fase aktif mulai $5\text{ cm}$) dengan pemicu peringatan klinis individual otomatis.
* **Aturan Bisnis:** Fase aktif dimulai pada pembukaan serviks **$5\text{ cm}$**; kanvas kronologis 7 bagian LCG (*Identitas/Risiko, Supportive Care [pendamping/posisi/oral/nyeri], Janin [DJJ $<110/>160$ alert, ketuban, molase], Ibu [TD, Nadi, Suhu, Urine], Labour Progress [kontraksi/10 mnt & perbandingan durasi per cm dengan referensi LCG], Medication [Oksitosin/$\text{MgSO}_4$], Shared Decision-Making*); memicu *Action Trigger* otomatis apabila durasi pembukaan melampaui batas referensi WHO LCG.
* **Edge Cases:** Ibu datang sudah pembukaan $\ge 6\text{ cm}$ langsung membuka fase aktif LCG dari angka pembukaan saat tiba tanpa kehilangan histori observasi awal.
* **Acceptance Criteria:** Melewati batas waktu referensi WHO LCG pada suatu sentimeter pembukaan langsung menyorot kolom merah pada kanvas LCG dan memunculkan prompt evaluasi ke Dokter Obgyn.

### `FR-064` | Wave 1 MVP | Alur PONEK 24 Jam, Timer SC Emergensi $\le 30$ Menit & Identifikasi Ibu-Bayi
* **User Story:** Sebagai Tim PONEK VK & Perinatologi (`P-01`/`P-03`), saya ingin aktivasi kode SC Emergensi menyalakan timer INM $\le 30$ menit serta mengikat identitas pasangan ibu–bayi sejak lahir untuk mencegah tertukarnya bayi.
* **Aturan Bisnis:** Tombol *"Kode PONEK / SC Emergensi"* memulai timer **INM Waktu Tanggap SC Emergensi ($\le 30$ menit)** hingga waktu insisi IBS dan memicu alert ke OK/Anestesi/Anak/BDRS; protokol terstruktur HPP, Preeklamsia ($\text{MgSO}_4$ chart), & Resusitasi Neonatus; setiap kelahiran mengikat `mother_patient_uuid` $\leftrightarrow$ `baby_patient_uuid`, cetak gelang ganda identik, dan verifikasi pindai ganda saat rawat gabung & pulang.
* **Edge Cases:** Kelahiran kembar (*gemelli*) otomatis membuat 2+ NoRM bayi berurutan (`By. Ny. X I`, `By. Ny. X II`) tertaut pada ibu yang sama dengan label urutan jelas.
* **Acceptance Criteria:** Perawat VK tidak dapat memulangkan bayi sebelum pemindaian silang gelang ibu dan gelang bayi terkonfirmasi cocok 100%.

---

## Modul F — *Point-of-Care CDI UX* & *Smart Resume Medis < 2 Menit* (`FR-065` s.d. `FR-072`)

### `FR-065` | Wave 1 MVP | *Clinical Evidence Chips* Non-Blocking Tanpa *Leading Query* (H+1/H+3/H+5)
* **User Story:** Sebagai DPJP Rawat Inap (`P-01`), saya ingin menerima ringkasan fakta klinis objektif dari hasil lab/flowsheet yang belum tercantum di Problem List secara senyap tanpa pop-up mengganggu dan tanpa pengarahan tarif rupiah.
* **Aturan Bisnis:** **Dilarang keras** menampilkan estimasi nilai klaim rupiah atau kalimat *leading query* di layar klinis DPJP (**Red Line #15**); fakta baru dari LIS/ICU/ADIME tampil sebagai *Clinical Evidence Chips* pasif (*Tier 3 Informational*) pada panel kanan dengan 3 tombol netral: `[Tambahkan ke Diagnosis]`, `[Bukan Diagnosis Klinis + Alasan]`, atau `[Tunda Evaluasi]`.
* **Edge Cases:** Bila DPJP mengklik *"Bukan Diagnosis Klinis"* (misal albumin rendah sementara pasca-operasi bukan malnutrisi kronis), chip tidak muncul berulang untuk item yang sama selama episode tersebut.
* **Acceptance Criteria:** Audit konten UI memastikan nol informasi nominal rupiah klaim atau saran penambah tarif tampil di antarmuka dokter klinis; seluruh respons DPJP tercatat di log non-leading query.

### `FR-066` | Wave 1 MVP | Ekstraksi Otomatis Bukti AGD Gagal Napas (`J96.0`/`J96.1`) & Timer Ventilator (`96.71` vs `96.72`)
* **User Story:** Sebagai DPJP Paru/ICU (`P-01`) & Koder (`P-07`), saya ingin sistem menarik otomatis hasil AGD kritis dan menghitung tepat jam pemakaian ventilator invasif kontinu vs HFNC/NIV agar tidak ada salah hitung `< 96 jam` vs `>= 96 jam`.
* **Aturan Bisnis:**
  1. Tarik AGD LIS: $\text{PaO}_2 < 60\text{ mmHg}$, $\text{PaO}_2/\text{FiO}_2 \le 300$, atau $\text{PaCO}_2 > 45\text{--}50\text{ mmHg}$ + $\text{pH} < 7,35$ berpasangan terapi O2 lanjut $\rightarrow$ chip evaluasi `J96.0`/`J96.1`.
  2. **Ventilator Cumulative Timer:** Menghitung jam mekanik invasif kontinu dari `intubation_at` hingga `extubation_at` (terpisah tegas dari **NIV/CPAP/BiPAP `93.90`** dan **HFNC `93.96`**); proyeksi pada jam ke-90; pada **$\ge 96\text{ jam}$ kontinu** otomatis mengunci bukti jam untuk **`96.72`** (vs **`96.71`** $< 96\text{ jam}$) beserta tabel log per jam.
* **Edge Cases:** Pasien diekstubasi lalu direintubasi dalam periode jeda weaning singkat vs episode terpisah mengikuti kaidah pengisian `ventilator_hour` E-Klaim resmi (mencatat jam aktual on-ventilator).
* **Acceptance Criteria:** Uji kasus ventilator 95 jam 50 menit masuk ke `96.71`, sedangkan 96 jam 05 menit masuk ke `96.72` secara deterministik dengan lampiran log jam lengkap.

### `FR-067` | Wave 1 MVP | Kalkulator Bukti Sepsis/Syok Septik (qSOFA/SOFA + Kultur + e-MAR)
* **User Story:** Sebagai DPJP (`P-01`) & Auditor TKMKB (`P-08`), saya ingin pengajuan diagnosis Sepsis (`A41.9`/spesifik) dan Syok Septik (`R57.2`) selalu didukung otomatis oleh skor disfungsi organ SOFA/qSOFA, order kultur, dan antibiotik/vasopresor e-MAR.
* **Aturan Bisnis:** Mengevaluasi otomatis **qSOFA ($\ge 2$)** dan **SOFA ($\ge 2$)** dari parameter klinis & LIS; hanya memunculkan *Evidence Chip* sepsis bila **SOFA $\ge 2$ + order kultur + terapi antibiotik spektrum luas** terpenuhi; bila Norepinefrin/vasopresor titrasi aktif, menyarankan penegasan **`R57.2`** (bukan `R57.9`); bila kultur darah LIS positif kuman spesifik, memicu spesifikasi kode (`A40.-`/`A41.0–A41.5`).
* **Edge Cases:** Pasien dengan skor SOFA $\ge 2$ akibat penyakit kronis stabil tanpa kecurigaan infeksi tidak otomatis disarankan kode sepsis.
* **Acceptance Criteria:** Koder tidak dapat memfinalisasi kode `A41.9` atau `R57.2` bila salah satu dari bukti disfungsi organ (SOFA/qSOFA) atau tata laksana e-MAR tidak tertaut.

### `FR-068` | Wave 1 MVP | Agregasi 4 Pilar Bukti Malnutrisi ADIME & Anemia Terukur
* **User Story:** Sebagai DPJP & Dietisien (`P-01`/`P-03`), saya ingin bukti malnutrisi (`E43–E46`) dan anemia (`D64.9`/spesifik) dirangkum otomatis lengkap dengan terapi aktifnya agar klaim pasien TB-RO/kronis tidak terkena koreksi verifikator.
* **Aturan Bisnis:**
  1. **Malnutrisi:** Mengagregasi skor **MST/STRONGkids** + antropometri **IMT/Z-Score** + kadar **Albumin** + bukti **Diet TKTP/enteral/parenteral & log sisa makanan**.
  2. **Anemia:** Hanya memunculkan chip jika nilai **Hb** turun bermakna **DAN** terdapat bukti tata laksana nyata di RME (transfusi **PRC `99.04` di BDRS/BCMA**, **Besi IV**, atau **Eritropoietin di e-MAR**), sambil menyediakan pilihan kode spesifik (`D63.8*`, `D50.x`, `D62`) dari indeks MCV/feritin/etiologi.
* **Edge Cases:** Kadar Hb $11,5\text{ g/dL}$ tanpa intervensi transfusi/terapi besi tidak dimunculkan sebagai *Evidence Chip* klaim sekunder.
* **Acceptance Criteria:** Setiap diagnosis malnutrisi atau anemia yang terkonfirmasi DPJP pada *Smart Resume* otomatis menyematkan 4 tautan bukti ke berkas PDF Resume/lampiran klaim.

### `FR-069` | Wave 1 MVP | Tautan Otomatis PA/TCM Cairan Pleura (`C78.2` vs `A15.6`/`J90`) & Laterality
* **User Story:** Sebagai DPJP Paru (`P-01`), saya ingin sistem menghubungkan laporan tindakan WSD (`34.04`)/Torakosentesis (`34.91`) dengan hasil sitologi PA atau TCM cairan pleura agar diagnosis efusi pleura ganas atau TB terlaporkan akurat.
* **Aturan Bisnis:** Jika prosedur `34.91` atau `34.04` tercatat dan hasil **Patologi Anatomi cairan/biopsi pleura** positif sel ganas $\rightarrow$ arahkan ke **`C78.2`**; jika hasil **TCM/histologi pleura** positif TB $\rightarrow$ arahkan ke **`A15.6`**; sekaligus mengikat atribut **`laterality` (Kiri/Kanan/Bilateral)** dari radiologi/tindakan ke kode IM iDRG.
* **Edge Cases:** Pasien pulang sebelum hasil PA keluar $\rightarrow$ sistem menandai berkas masuk jalur klaim susulan/tunda verifikasi sampai PA dirilis atau menggunakan diagnosis kerja sesuai aturan BA Kesepakatan.
* **Acceptance Criteria:** Laporan WSD (`34.04`) selalu berpasangan dengan catatan volume drain di flowsheet & foto toraks kontrol PACS pada lampiran bukti.

### `FR-070` | Wave 1 MVP | Desain *Smart Resume Medis* Satu Layar (< 2 Menit Penyelesaian DPJP)
* **User Story:** Sebagai DPJP (`P-01`), saya ingin membuat dan menandatangani Resume Medis Pulang lengkap dalam $< 2$ menit karena $> 85\%$ ringkasan sudah dirangkai otomatis dari data klinis RME.
* **Aturan Bisnis:** *Auto-populate* identitas, keluhan masuk, pemeriksaan fisik awal, penunjang kritis bermakna (AGD, TCM/Kultur, PA, Radiologi, Spirometri), prosedur (`96.71/96.72`, `34.04`, `33.24`, dll.), **Rekonsiliasi Obat Pulang**, kondisi pulang, dan rencana kontrol; wajib **TTE BSrE DPJP** sebelum kasir *final discharge* (kecuali alur khusus PAP/meninggal terotorisasi) dan sebelum masuk Pre-Claim Gate.
* **Edge Cases:** Pasien pulang paksa atau meninggal di luar jam dinas $\rightarrow$ tetap mengikuti batas SLA maksimal $\le 2\times 24$ jam (SE Dirjen Keslan 8399/2026) sebelum klaim diproses.
* **Acceptance Criteria:** Pengujian UAT menunjukkan waktu penyelesaian Resume Pulang standar oleh DPJP rata-rata $\le 120$ detik dengan kelengkapan isi PMK 24/2022 sebesar $100\%$.

### `FR-071` | Wave 1 MVP | *Structured Causal Linkage* (Penautan Sebab-Akibat Klinis Diagnosis)
* **User Story:** Sebagai DPJP & Koder (`P-01`/`P-07`), saya ingin menautkan hubungan sebab-akibat antar-diagnosis dan prosedur di Resume Medis secara visual agar kronologi klinis dan urutan Diagnosis Utama–Sekunder patuh kaidah MB1–MB5.
* **Aturan Bisnis:** Antarmuka pengelompokan interaktif: `[Kondisi Dasar/Primer] -> [Komplikasi/Manifestasi Sekunder] -> [Prosedur Terkait]` yang menghasilkan kalimat narasi ringkas otomatis pada dokumen PDF/A-3 Resume Pulang dan memudahkan koder memvalidasi aturan reseleksi MB1–MB5 serta pasangan *Dagger-Asterisk* (`†`/`*`).
* **Edge Cases:** Kondisi komorbiditas independen (misal DM Tipe 2 stabil pada pasien Pneumonia) ditandai sebagai *Ko-morbiditas* terpisah tanpa dipaksa menjadi rantai sebab-akibat.
* **Acceptance Criteria:** PDF/A-3 Resume Pulang menampilkan secara jelas relasi kausal dan daftar terurut Diagnosis Utama, Sekunder Komplikasi, Sekunder Komorbid, serta Prosedur.

### `FR-072` | Wave 1 MVP | *Unspecified-Code Guard* Pra-TTE Resume Pulang
* **User Story:** Sebagai DPJP & Koder (`P-01`/`P-07`), saya ingin dicegah memilih kode diagnosis tidak spesifik (`J18.9`, `A16.9`, `D64.9`, `R57.9`, `J90`) pada saat finalisasi Resume apabila hasil penunjang spesifik sudah tersedia di RME.
* **Aturan Bisnis:** *Tier 2 Soft-Stop* sebelum TTE Resume Pulang apabila terdeteksi: (a) `J18.9` padahal kultur LIS/radiologi spesifik sudah rilis; (b) `A16.9` padahal hasil **TCM GeneXpert/BTA/Kultur/PA** positif sudah terbit (arahkan ke **`A15.0`–`A15.9`**); (c) `D64.9` saat data MCV/feritin/perdarahan tersedia; (d) `R57.9` saat fokus syok (`R57.0/1/2`) tercatat; (e) `J90` saat sitologi PA positif ganas (`C78.2`) atau TB pleura (`A15.6`).
* **Edge Cases:** Jika pemeriksaan kultur negatif/tidak tumbuh dan tidak ada identifikasi klinis spesifik lainnya, dokter boleh memilih alasan *"Kultur Negatif / Tidak Terspesifikasi Secara Klinis"* untuk melewati *Soft-Stop*.
* **Acceptance Criteria:** Upaya menandatangani Resume dengan kode `A16.9` pada pasien ber-hasil TCM `MTB Detected` memunculkan kotak pilihan 1-klik ke kode `A15.0` beserta bukti lab TCM-nya.

---

## Modul G — Farmasi Klinis & *Closed-Loop Medication Management* (`FR-073` s.d. `FR-083`)

### `FR-073` | Wave 1 MVP | CPOE & e-Resep Terstruktur Berbasis Kamus Farmasi & Alkes (KFA)
* **User Story:** Sebagai Dokter (`P-01`/`P-02`), saya ingin meresepkan obat non-racikan, racikan, kronis/PRB, pulang, dan protokol OAT TB-RO secara elektronik berbasis kode KFA agar target CPOE $\ge 90\%$ HIMSS Stage 7 tercapai.
* **Aturan Bisnis:** Master obat wajib terikat kode **KFA Kemenkes**, ATC, status Fornas/Formularium RS, dan kelompok AWaRe; mendukung racikan (konversi otomatis ke jumlah tablet/vial utuh stok FEFO), resep kronis 7+23 hari (Apotek Online BPJS), dan paket OAT TB-RO berbasis BB terkini; seluruh e-Resep RJ memicu **Antrol Task ID 5**.
* **Edge Cases:** Kekosongan stok di depo aktif otomatis menampilkan informasi stok depo lain atau menyarankan alternatif ekuivalen zat aktif yang tersedia di Fornas.
* **Acceptance Criteria:** Setiap obat pada e-Resep memiliki kode KFA valid dan langsung menghasilkan `FHIR MedicationRequest` di Outbox SATUSEHAT.

### `FR-074` | Wave 1 MVP | Pengendalian Obat *High-Alert*, LASA (*Tall Man Lettering*), Narkotika & Sitostatika
* **User Story:** Sebagai Apoteker & Perawat (`P-05`/`P-03`), saya ingin pembedaan visual ketat untuk obat LASA, *High-Alert*, dan kontrol SIP/ampul kosong untuk Narkotika guna mencegah kesalahan fatal (SKP 3).
* **Aturan Bisnis:** Obat **LASA** wajib memakai ***Tall Man Lettering*** di CPOE, label ZPL, & e-MAR (`DOPamine` vs `DOBUTamine`); obat ***High-Alert*** (KCl pekat, $\text{NaCl } 3\%$, insulin, heparin, antikoagulan, narkotika) wajib badge merah + indikasi CPOE; **Narkotika/Psikotropika** hanya dapat diresepkan dokter ber-**SIP aktif** (validasi HRIS) + TTE BSrE + wajib alur **Empty Ampoule Recovery** & rekonsiliasi stok $\le 24$ jam (HIMSS Stage 7).
* **Edge Cases:** Resep Narkotika yang dibuat saat masa SIP dokter habis pada hari itu diblokir otomatis sebelum masuk depo farmasi.
* **Acceptance Criteria:** Rekonsiliasi ampul kosong narkotika terlacak dengan status selisih `0` atau memicu investigasi wajib dalam $< 24$ jam.

### `FR-075` | Wave 1 MVP | CDSS Farmasi Aktif 3-Tier (Alergi, Interaksi QTc, Ginjal/Hati, Duplikasi & Pediatrik)
* **User Story:** Sebagai Dokter & Apoteker (`P-01`/`P-05`), saya ingin sistem mendeteksi alergi, interaksi obat kritis (termasuk pemanjangan QTc obat TB-RO), batas dosis ginjal/hati, duplikasi, dan overdosis pediatrik tanpa *alert fatigue*.
* **Aturan Bisnis:** **Tier 1 (Red Hard-Stop):** Alergi anafilaksis/SJS terdokumentasi, dosis letal ($> 2\times$ batas toksik), atau kontraindikasi absolut (Rifampisin + Bedaquiline); **Tier 2 (Amber Soft-Stop wajib alasan override):** interaksi mayor pemanjang QTc, penyesuaian eGFR/fungsi hati, duplikasi kelas terapi, batas dosis pediatrik mg/kgBB, dan antibiotik *Reserve* PPRA; **Tier 3 (Blue Info):** saran ekuivalen Fornas.
* **Edge Cases:** Pasien belum ditimbang berat badannya di poli/bangsal $\rightarrow$ sistem mewajibkan input BB sebelum menghitung dosis pediatrik mg/kgBB.
* **Acceptance Criteria:** Upaya meresepkan Amoksisilin pada pasien tercatat alergi Penisilin anafilaksis diblokir keras (*Tier 1*); interaksi moderat menampilkan dialog alasan *override* yang tersimpan ke audit apoteker.

### `FR-076` | Wave 1 MVP | Telaah Resep, Klarifikasi TULBAKON & Telaah Obat (7 Benar)
* **User Story:** Sebagai Apoteker Depo (`P-05`), saya ingin menjalankan checklist Telaah Resep dan Telaah Obat (7 Benar) elektronik serta mengirim permintaan klarifikasi terstruktur langsung ke layar dokter pembuat resep.
* **Aturan Bisnis:** Penerimaan e-Resep oleh depo mencatat **Antrol Task ID 6**; Telaah Resep wajib mengecek 7 Benar sebelum pencetakan etiket; ketidaksesuaian memicu tombol *"Klarifikasi ke Dokter"* (notifikasi prioritas ke CPOE dokter + log komunikasi); penyerahan obat RJ bersama PIO mencatat **Antrol Task ID 7**.
* **Edge Cases:** Dokter tidak merespons klarifikasi resep Cito/IGD $> 15$ menit $\rightarrow$ farmasi dapat menelpon dokter dan mencatat hasil **TULBAKON** untuk konfirmasi dokter $\le 1\times 24$ jam.
* **Acceptance Criteria:** Etiket obat tidak dapat dicetak sebelum checklist Telaah Resep diselesaikan oleh user berizin SIPA/SKP Farmasi aktif.

### `FR-077` | Wave 1 MVP | *Unit Dose Dispensing* (UDD / ODD) & Pencetakan Label DataMatrix FEFO ZPL
* **User Story:** Sebagai Petugas Farmasi Rawat Inap (`P-05`), saya ingin menyiapkan obat per waktu minum tunggal (UDD) atau harian (ODD) dengan label barcode/DataMatrix FEFO unik agar siap dipindai BCMA di ruang rawat.
* **Aturan Bisnis:** Memotong stok batch berdasarkan aturan **FEFO (*First Expired First Out*)** dengan *Pessimistic Row Lock* di database; mencetak label **ZPL** per unit dosis memuat Nama, Tgl Lahir, NoRM, Nama Obat (*Tall Man* jika LASA), Dosis, Jam Jadwal e-MAR, Batch & ED, serta `medication_administration_token_id` unik (+ badge merah *High-Alert*).
* **Edge Cases:** Obat kemasan multidosis (inhaler MDI/DPI, salep, botol tetes mata, pen insulin) diberi barcode unik *per-patient-dispenser* sehingga tetap bisa dipindai berulang pada tiap jam jadwal e-MAR tanpa menghabiskan stok batch ganda.
* **Acceptance Criteria:** Satu resep rawat inap frekuensi $3\times 1$ selama 3 hari otomatis menghasilkan 9 token jadwal UDD ter-barcode FEFO siap pindai.

### `FR-078` | Wave 1 MVP | *Barcode Medication Administration* (BCMA) Bedside via Tablet Flutter
* **User Story:** Sebagai Perawat Rawat Inap / ICU (`P-03`), saya ingin memindai gelang pasien dan barcode obat UDD di samping tempat tidur lewat tablet Flutter agar tercapai kepatuhan Closed-Loop $\ge 95\%$ (syarat mutlak EMRAM Stage 7).
* **Aturan Bisnis:** Urutan wajib: (1) Scan gelang pasien (mengunci pasien, salah gelang = **Hard-Stop**); (2) Scan DataMatrix kemasan UDD; (3) Mesin memvalidasi **7 Benar** + jendela waktu ($\pm 30\text{--}60$ menit; terlalu dini = *Hard-Stop*, terlambat = wajib alasan) + cek TTV prasyarat (tahan/konfirmasi bila Digoxin/Antihipertensi pada HR $< 50$ atau TD sistolik $< 90$); (4) Obat *High-Alert* wajib **Independent Double-Check** (scan badge + PIN/biometrik Perawat Kedua); (5) Konfirmasi langsung mencatat ke **e-MAR** dan memicu *auto-charge* billing.
* **Edge Cases:** Barcode rusak/tidak terbaca atau kondisi *Code Blue* mengizinkan **Exception Override** dengan foto kemasan + alasan baku yang langsung masuk ke antrean audit Komite Farmasi & Terapi (KFT) agar rasio workaround $< 5\%$.
* **Acceptance Criteria:** Uji pemindaian obat milik Pasien B pada gelang Pasien A memicu bunyi alarm error & blokir tombol "Berikan" $100\%$ dari percobaan; pemindaian valid memicu `FHIR MedicationAdministration` & event billing dalam $< 1$ detik.

### `FR-079` | Wave 1 MVP | Retur Otomatis UDD (`Not Given / Hold / Stop`) & Audit Workaround BCMA
* **User Story:** Sebagai Perawat & Kepala Depo Farmasi (`P-03`/`P-05`), saya ingin obat UDD yang batal diberikan (pasien puasa, menolak, pulang cepat, atau dihentikan DPJP) otomatis menjadi dokumen retur ke depo dan membatalkan tagihan pasien.
* **Aturan Bisnis:** Status e-MAR `Not Given — [Alasan]` atau perintah `Discontinue` DPJP otomatis menghasilkan tiket **Retur UDD**; petugas farmasi memindai barcode obat kembali ke stok layak pakai (`batch + ED` masih utuh) dan memicu *credit/reversal event* billing otomatis (*zero phantom billing*).
* **Edge Cases:** Obat sudah dibuka dari segel blister atau terkontaminasi di ruang isolasi TB-RO dicatat sebagai *Retur Rusak / Limbah Farmasi* (tidak masuk kembali ke stok jual, tetap diaudit selisih).
* **Acceptance Criteria:** Pembatalan 1 dosis UDD pada e-MAR membatalkan tagihan dosis tersebut otomatis setelah depo mengonfirmasi penerimaan retur fisik.

### `FR-080` | Wave 1 MVP | Rekonsiliasi Obat Lintas 3 Titik Transisi (Admisi, Transfer & Pulang)
* **User Story:** Sebagai Apoteker Klinis & DPJP (`P-05`/`P-01`), saya ingin membandingkan daftar obat dari rumah, obat selama dirawat, antar-ruang, dan resep pulang pada satu layar untuk mencegah duplikasi atau hilangnya terapi kronis (khususnya OAT/jantung).
* **Aturan Bisnis:** Wajib pada 3 titik: (1) **Admisi** (obat dibawa pasien termasuk OAT Puskesmas/inhaler vs order baru); (2) **Transfer** (ICU $\leftrightarrow$ Bangsal); (3) **Pulang** (kejelasan status *Lanjut / Ubah Dosis / Hentikan* yang otomatis dicetak di Resume Pulang).
* **Edge Cases:** Pasien membawa obat tanpa kemasan asli $\rightarrow$ apoteker mendeskripsikan identitas obat atau menandai *"Obat Tidak Teridentifikasi — Dititipkan Keluarga"*.
* **Acceptance Criteria:** Resume Pulang menampilkan tabel terpisah berisi obat lama yang dihentikan, obat dilanjutkan, dan obat baru yang diresepkan.

### `FR-081` | Wave 1 MVP | PIO (*Pelayanan Informasi Obat*) & Pelacakan Troli Emergensi
* **User Story:** Sebagai Apoteker & Perawat Unit (`P-05`/`P-03`), saya ingin mencatat edukasi PIO terstruktur (termasuk cara pakai inhaler & efek samping OAT) dan memantau segel serta kedaluwarsa obat pada Troli Emergensi IGD/ICU/Bangsal.
* **Aturan Bisnis:** Log edukasi PIO dengan tanda tangan pasien/keluarga; setiap **Troli Emergensi** memiliki nomor segel sekali pakai ber-barcode yang diperiksa berkala dan wajib di-isi ulang otomatis dalam $< 2$ jam setelah segel dibuka untuk Code Blue.
* **Edge Cases:** Terdapat obat di dalam troli emergensi yang mendekati kedaluwarsa $< 90$ hari $\rightarrow$ alert kuning otomatis ke depo farmasi untuk penukaran FEFO sebelum kedaluwarsa.
* **Acceptance Criteria:** Pembukaan segel troli emergensi tercatat dalam log unit beserta item yang terpakai dan memicu permintaan *replenishment* otomatis ke depo.

### `FR-082` | Wave 1 MVP | Pengendalian Stok Depo FEFO, Batch Recall & Pemisahan OAT Program Rp0
* **User Story:** Sebagai Petugas Gudang & Depo Farmasi (`P-05`/`P-10`), saya ingin stok obat dipantau per nomor batch/tanggal kedaluwarsa (FEFO 90/60/30 hari), mendukung *Batch Recall* seketika, dan memisahkan mutlak stok OAT dropping APBN bernilai Rp0.
* **Aturan Bisnis:** Setiap item stok memiliki `source_funding` (`BLUD_REGULER` vs `HIBAH_PROGRAM_OAT`); item `HIBAH_PROGRAM_OAT` selalu bernilai tagihan pasien **Rp 0** (*hard-constraint* anti-double-counting); tombol **Batch Recall** melacak seluruh pasien aktif/pulang yang menerima nomor batch ditarik BPOM dalam $< 5$ detik.
* **Edge Cases:** Resep obat OAT menggunakan stok reguler saat stok hibah kosong sementara $\rightarrow$ memerlukan otorisasi Kepala Instalasi Farmasi dan penyesuaian aturan penjaminan program.
* **Acceptance Criteria:** Pencarian nomor batch recall menampilkan daftar lengkap seluruh pasien penerima batch tersebut beserta nomor telepon untuk penarikan segera.

### `FR-083` | Wave 1 MVP | Manajemen Asuhan Farmasi Klinis (PTO & DRP) Terhubung CPPT
* **User Story:** Sebagai Apoteker Klinis (`P-05`), saya ingin mendokumentasikan Pemantauan Terapi Obat (PTO) dan temuan *Drug-Related Problems* (DRP) langsung ke aliran CPPT dengan notifikasi rekomendasi ke DPJP.
* **Aturan Bisnis:** Kategori DRP terstandar (tanpa indikasi, butuh obat tambahan, salah obat, dosis kurang/lebih, interaksi, ADR, ketidakpatuhan); tombol *"Kirim Rekomendasi ke DPJP"* tampil di layar visite DPJP dan terhitung sebagai CPPT terverifikasi bila disetujui DPJP.
* **Edge Cases:** Rekomendasi kritis terkait toksisitas organ (misal penurunan eGFR dengan obat nefrotoksik) berstatus prioritas tinggi.
* **Acceptance Criteria:** Rekomendasi DRP apoteker muncul pada lini waktu CPPT pasien dan mencatat status respons DPJP (*Diterima / Ditolak dengan Alasan*).

---

## Modul H — Penunjang Medis Lengkap (`FR-084` s.d. `FR-093`)

### `FR-084` | Wave 1 MVP | LIS *Order-to-Result*, Label Tabung ZPL & *Chain of Custody* Spesimen
* **User Story:** Sebagai Dokter, Perawat & Analis Lab (`P-01`/`P-03`/`P-06`), saya ingin order lab LOINC langsung mencetak barcode tabung ZPL di titik sampling dan melacak status spesimen hingga verifikasi dokter spesialis lab.
* **Aturan Bisnis:** Master tes terikat kode **LOINC**; cetak barcode tabung ZPL di titik flebotomi setelah scan gelang SKP 1; tracking status (`Ordered -> Collected -> Received -> Processing -> Tech Validated -> Med Verified Sp.PK/MK/PA -> Released`); **Delta Check** otomatis membandingkan hasil ekstrem terhadap hasil pasien sebelumnya sebelum rilis.
* **Edge Cases:** Sampel hemolisis, volume kurang, atau pot dahak terlalu cair (saliva) ditolak di penerimaan lab dengan status `Specimen Rejected` yang memicu permintaan sampling ulang ke ruangan.
* **Acceptance Criteria:** Delta Check memicu konfirmasi wajib analis saat selisih Hb $> 2\text{ g/dL}$ dalam 24 jam tanpa catatan perdarahan/transfusi.

### `FR-085` | Wave 1 MVP | LIS Mikrobiologi Khusus Paru (GeneXpert TCM, BTA, BACTEC MGIT, LPA & DST) & PA
* **User Story:** Sebagai Dokter Sp.MK/Sp.PA & Tim Klinik Pagoda (`P-06`/`P-04`), saya ingin hasil Cepheid GeneXpert mengalir otomatis lewat ASTM/HL7 serta melacak kultur MGIT 42 hari, LPA, DST, dan sitologi/histopatologi PA secara diskrit.
* **Aturan Bisnis:** Interfacing bidirectional **ASTM E1381/E1394 & HL7 v2** ke Cepheid GeneXpert, Hematology, Chemistry, AGD, dan BACTEC MGIT; hasil GeneXpert (`MTB Detected Level`, `Rif Resistance`, `INH/FQ/SLID XDR`), BTA skala IUATLD, LPA Lini 1–2, dan DST fenotipik per obat OAT tersimpan sebagai data diskrit terstruktur yang memicu alur Klinik Pagoda & SITB; PA melacak blok parafin, slide, foto mikroskop, dan staging TNM/sitologi pleura.
* **Edge Cases:** Hasil *Rifampicin Resistance Indeterminate* pada GeneXpert otomatis menyarankan pengulangan spesimen kedua sesuai algoritma Kemenkes.
* **Acceptance Criteria:** Hasil GeneXpert selesai di mesin langsung tampil di layar Klinik Pagoda, LIS, dan memicu payload `FHIR Observation` (LOINC GeneXpert) tanpa diketik manual analis.

### `FR-086` | Wave 1 MVP | Bank Darah (BDRS), BCMA Transfusi 2-Petugas & *Hemovigilance*
* **User Story:** Sebagai Petugas BDRS & Perawat (`P-06`/`P-03`), saya ingin melacak stok kantong darah ISBT 128, uji crossmatch, memindai kantong darah saat transfusi bedside bersama 2 petugas, dan menangani reaksi transfusi cepat.
* **Aturan Bisnis:** Order darah menyertakan golongan ABO/Rh, komponen, dan Hb terakhir; stok ter-barcode **ISBT 128** + hasil IMLTD + crossmatch mayor/minor/autocontrol; **BCMA Darah** mewajibkan 2 petugas memindai gelang pasien + barcode kantong darah sebelum menusuk; rekam TTV pre, **15 menit pertama**, per jam, & post; tombol *"Reaksi Transfusi"* menghentikan aliran log, memicu order pemeriksaan ulang BDRS, & lapor IKP.
* **Edge Cases:** Kantong darah sudah dipesan (*crossmatched*) namun tidak jadi dipakai dalam 24–48 jam kembali ke stok reservasi/batal sesuai waktu dingin bank darah.
* **Acceptance Criteria:** Pemindaian kantong darah golongan yang inkompatibel atau milik pasien lain diblokir keras (*Hard-Stop*) sebelum transfusi dimulai.

### `FR-087` | Wave 1 MVP | *Critical Value Alert* Lab dengan Wajib Read-Back (TULBAKON) & Escalation Timer
* **User Story:** Sebagai Dokter Penanggung Jawab Lab & DPJP (`P-06`/`P-01`), saya ingin hasil laboratorium bernilai kritis langsung berbunyi di layar unit pasien dengan timer SLA INM dan wajib konfirmasi *Read-Back* (SKP 2).
* **Aturan Bisnis:** Begitu Sp.PK/Sp.MK memverifikasi nilai di atas/bawah ambang kritis (K, Na, GDS, Hb, Trombosit, pH AGD, TCM Rif-Resistan, kultur darah positif), timer **INM Pelaporan Hasil Kritis ($\le 15\text{--}30$ mnt)** dimulai + pop-up merah di layar dokter/perawat unit; wajib klik **"Konfirmasi Baca & TULBAKON"**; jika $> 15$ menit belum terkonfirmasi, sistem eskalasi otomatis ke Kepala Ruangan, DPJP utama, dan *Duty Manager*.
* **Edge Cases:** Pasien rawat jalan sudah pulang saat nilai kritis keluar $\rightarrow$ sistem memicu tugas panggilan darurat ke nomor HP/WA pasien tercatat dengan log bukti usaha kontak.
* **Acceptance Criteria:** Nilai kritis tidak akan hilang dari layar notifikasi sebelum tombol konfirmasi Read-Back terautentikasi diklik dan dicatat waktunya untuk audit INM.

### `FR-088` | Wave 1 MVP | RIS, *DICOM Modality Worklist* (MWL) & Skrining Keselamatan Radiologi
* **User Story:** Sebagai Dokter Pemesan & Radiografer (`P-01`/`P-06`), saya ingin order radiologi melakukan skrining kehamilan/eGFR kontras otomatis dan mengirim jadwal langsung ke mesin DR/CT/USG lewat DICOM MWL tanpa mengetik ulang.
* **Aturan Bisnis:** Order CT kontras otomatis mengecek nilai **eGFR/Kreatinin terkini** (memicu *Soft-Stop* bila eGFR $< 30\text{ ml/mnt}$) dan skrining alergi kontras/kehamilan; jadwal terkirim lewat **DICOM MWL** ke modalitas; pencatatan parameter dosis radiasi (**CTDIvol, DLP, DAP**) otomatis dari **DICOM RDSR** ke profil pasien.
* **Edge Cases:** Pasien emergensi Code Stroke / Trauma IGD tanpa hasil kreatinin dapat melakukan bypass kontras dengan konfirmasi risiko tertulis dokter IGD.
* **Acceptance Criteria:** Nama, Tgl Lahir, NoRM, dan ID Studi otomatis muncul di layar konsol alat CT-Scan/DR saat radiografer memilih pasien dari Worklist.

### `FR-089` | Wave 1 MVP | *Zero-Footprint DICOM Viewer* RME, *Structured Reporting* & Teleradiologi TTE
* **User Story:** Sebagai Dokter Paru, IGD & Sp.Rad (`P-01`/`P-06`), saya ingin membuka citra X-Ray/CT-Scan/Bronkoskopi langsung di peramban RME dengan *lung window*, membandingkan foto serial TB, dan menandatangani laporan teleradiologi ber-TTE.
* **Aturan Bisnis:** Viewer berbasis web DICOMweb (`WADO-RS`/`QIDO-RS`) di **Orthanc `1.13.1`** tanpa instalasi plugin lokal; mendukung *lung/mediastinal window*, ukur diameter lesi/kavitas, *side-by-side serial comparison*, *overlay heatmap* (Wave 2 AI CAD CXR); template pelaporan terstruktur (**Fleischner, pola TB paru, BI-RADS**) dengan **TTE BSrE Sp.Rad** (mendukung akses aman VPN/Zero Trust untuk *teleradiology on-call*).
* **Edge Cases:** Citra lama hasil konversi bus keliling atau rujukan eksternal berformat JPEG/DICOM dapat diimpor dan ditautkan ke episode terkait.
* **Acceptance Criteria:** Citra CT-Scan Thorax 300+ slice dapat digulir (*scroll*) halus di tab viewer RME dan laporan ter-TTE langsung memunculkan hasil di Panel Kiri DPJP.

### `FR-090` | Wave 1 MVP | Gizi Klinis Terintegrasi Dapur (Diet Order TKTP, Label Tray & Comstock)
* **User Story:** Sebagai Ahli Gizi & Pramusaji (`P-03`), saya ingin order diet elektronik (termasuk diet TKTP pasien TB-RO) langsung mengalir ke dapur produksi dengan label baki 2 identitas dan input sisa makanan Comstock via tablet.
* **Aturan Bisnis:** Sinkronisasi otomatis perubahan kelas/kamar ADT & status puasa OK/tindakan ke dapur sebelum jam distribusi (Pagi/Siang/Sore); cetak label baki memuat **2 identitas SKP 1 + jenis diet + pantangan alergi + kamar**; input skala sisa makanan Comstock ($0\text{--}100\%$) langsung mengisi evaluasi ADIME.
* **Edge Cases:** Pasien baru pulang atau pindah ke status puasa IBS $< 30$ menit sebelum jam makan otomatis mengeluarkan pembatalan tray di layar dapur.
* **Acceptance Criteria:** Perubahan alergi makanan atau instruksi puasa di RME langsung mengubah warna indikator tray pasien di layar Instalasi Gizi secara real-time.

### `FR-091` | Wave 1 MVP | Rehabilitasi Medik & Rehabilitasi Respirasi (6MWT & Skala Borg)
* **User Story:** Sebagai Dokter Sp.KFR & Fisioterapis Respirasi (`P-01`/`P-03`), saya ingin mencatat program rehabilitasi paru dan hasil *6-Minute Walk Test* (6MWT) beserta skala Borg secara terstruktur untuk mengevaluasi perbaikan kapasitas pasien PPOK/pasca-TB.
* **Aturan Bisnis:** Form asesmen Sp.KFR & log sesi seri (kontrol batas kuota kunjungan JKN); sub-modul **6MWT** mencatat jarak tempuh aktual (meter vs prediksi), HR & SpO2 pre/post/nadir, **Skala Borg** sesak/kelelahan, kebutuhan O2 saat uji, dan alasan berhenti dini; latihan *chest physiotherapy / postural drainage*.
* **Edge Cases:** Penurunan SpO2 $< 88\%$ saat uji 6MWT menyorot peringatan penghentian/pemberian oksigen pada form dan langsung tampil di grafik evaluasi DPJP Paru.
* **Acceptance Criteria:** Grafik perbandingan jarak 6MWT kunjungan awal vs pasca-rehabilitasi dapat ditampilkan pada ringkasan poli Paru & Rehab Medik.

### `FR-092` | Wave 1 MVP | CSSD *Instrument Cycle & Sterility Traceability* per Kasus IBS
* **User Story:** Sebagai Petugas CSSD & Perawat IBS (`P-03`), saya ingin melacak siklus sterilisasi autoklaf hingga pemindaian barcode set instrumen pada pasien operasi tertentu agar jejak infeksi daerah operasi (IDO) terlacak 100%.
* **Aturan Bisnis:** Log penerimaan barang kotor $\rightarrow$ dekontaminasi $\rightarrow$ packing $\rightarrow$ siklus mesin autoklaf/plasma (indikator kimiawi & biologi spora) $\rightarrow$ cetak label barcode ZPL batch steril + ED steril; perawat OK **memindai barcode set CSSD** pada form intra-operasi pasien; **Hard/Soft-Stop** bila tanggal steril kedaluwarsa atau indikator biologi gagal (*recall set steril*).
* **Edge Cases:** Kegagalan uji spora biologis pada mesin sterilisasi langsung melacak dan menahan seluruh set instrumen dari nomor batch/siklus mesin tersebut.
* **Acceptance Criteria:** Audit infeksi IDO pada satu pasien dapat menelusuri nomor mesin autoklaf, tanggal sterilisasi, dan petugas CSSD penanggung jawab set instrumen dalam 1 klik.

### `FR-093` | Wave 1 MVP | Pemulasaraan Jenazah, Penyebab Kematian ICD-10 WHO & Protokol Infeksius
* **User Story:** Sebagai Dokter & Petugas Kamar Jenazah (`P-02`/`P-09`), saya ingin mencatat deklarasi kematian, penyebab kematian sesuai aturan ICD-10 WHO, serta menandai protokol pemulasaraan jenazah menular airborne secara aman.
* **Aturan Bisnis:** Dokter mencatat jam kematian, form **Surat Keterangan Kematian (SMK)** & sertifikat medis penyebab kematian berjenjang (langsung, antara, dasar — ICD-10 WHO); flag otomatis **Protokol Jenazah Infeksius (TB-MDR/Airborne/Khusus)** bila pasien berstatus infeksi menular aktif; log ruang pendingin dan berita acara serah terima ke keluarga/kepolisian (verifikasi KTP pengambil).
* **Edge Cases:** Pasien meninggal di IGD (*Death on Arrival* / DOA) atau kasus forensik kepolisian memiliki alur pengisian *Visum et Repertum* dan kunci pembebasan jenazah oleh otoritas berwenang.
* **Acceptance Criteria:** Status pasien meninggal otomatis membebaskan status tempat tidur ke `Menunggu Pembersihan/Dekontaminasi`, menghentikan billing kamar/obat terjadwal berikutnya, dan menerbitkan SMK ber-TTE.

---

## Modul I — Mutu (13 INM, KLPCM, IKP, HAIs, PPRA), Retensi 25 Tahun & Portal Pasien (`FR-094` s.d. `FR-100`)

### `FR-094` | Wave 1 MVP | Pengodean Dual-Layer (SNOMED-CT/LOINC/KFA/ICD-10-IM) & Kesiapan ICD-11
* **User Story:** Sebagai Dokter & Koder PMIK (`P-01`/`P-07`), saya ingin dokter cukup memilih istilah klinis natural ber-SNOMED-CT sementara koder memvalidasi kode ICD-10-IM/ICD-9-CM-IM/Laterality tanpa memutus kesiapan migrasi ICD-11 di masa depan.
* **Aturan Bisnis:** Diagnosis menyimpan `snomed_ct_id`, `icd10_code`, `icd10_im_extension`, `laterality`, `icd11_foundation_uri`, `icd11_mms_code`, dan `icd11_postcoordination_cluster`; LOINC & UCUM terikat di master Lab/TTV; KFA terikat di master Farmasi/BMHP.
* **Edge Cases:** Kode ICD-10 yang mengalami pembaruan versi IM Kemenkes menyertakan `terminology_mapping_version` agar koding historis tidak berubah saat kamus baru dimuat.
* **Acceptance Criteria:** Setiap entri diagnosis dokter otomatis memetakan minimal `snomed_ct_id` + `icd10_code` dalam satu payload siap dikirim ke SATUSEHAT `Condition`.

### `FR-095` | Wave 1 MVP | Audit KLPCM Otomatis Real-Time & Retensi Arsip RME Minimal 25 Tahun
* **User Story:** Sebagai Kepala Instalasi Rekam Medis & Tim Mutu (`P-08`), saya ingin audit kelengkapan berkas (KLPCM) berjalan otomatis real-time per episode dan arsip rekam medis terjaga *append-only* hingga $\ge 25$ tahun.
* **Aturan Bisnis:** Cek otomatis kelengkapan item wajib (Identitas, *General Consent*, Asesmen $< 24$ jam, CPPT terverifikasi DPJP, *Informed Consent*, Laporan OK/Checklist, Rekonsiliasi Obat, Resume Pulang TTE); SLA sesuai SE Dirjen Keslan 8399/2026 ($\le 1\times 24$ jam RJ/IGD, $\le 2\times 24$ jam RI); fase Aktif (0–5 thn di NVMe OLTP) $\rightarrow$ Inaktif (5–$\ge 25$ thn di partisi arsip & Ceph/SeaweedFS S3 WORM `COMPLIANCE Mode`) dengan reaktivasi instan saat pasien datang kembali; penandaan **Retensi Permanen** untuk arsip hukum/riset TB-RO dan Berita Acara Pemusnahan legal $\ge 25$ tahun.
* **Edge Cases:** Pasien TB-RO kembali berkunjung pada tahun ke-10 $\rightarrow$ arsip dari fase inaktif dipulihkan mulus ke tampilan timeline aktif $< 2$ detik tanpa kehilangan catatan lama.
* **Acceptance Criteria:** Skor KLPCM terhitung otomatis per dokter dan unit setiap hari tanpa sampling manual, dan percobaan penghapusan berkas $< 25$ tahun diblokir keras oleh kebijakan WORM.

### `FR-096` | Wave 1 MVP | Dashboard Otomatis 13 Indikator Nasional Mutu (INM — PMK 30/2022)
* **User Story:** Sebagai Komite Mutu RS (`P-08`), saya ingin ke-13 INM RS dihitung otomatis dari log operasional RME & audit PPI/IKM untuk pelaporan langsung ke Kemenkes.
* **Aturan Bisnis:** 9 INM otomatis dari log RME (*Identifikasi Pasien BCMA/SKP1, Waktu Tanggap SC Emergensi $\le 30$ mnt, Waktu Tunggu RJ Antrol, Penundaan Operasi Elektif, Waktu Visite DPJP, Hasil Kritis Lab Read-Back, Kepatuhan Fornas, Kepatuhan Clinical Pathway $\ge 80\%$, Risiko Jatuh*) + 4 INM audit/layanan (*Kebersihan Tangan 5 Momen, Penggunaan APD termasuk N95 Isolasi, Waktu Tanggap Komplain, Kepuasan Pasien IKM*).
* **Edge Cases:** Pembilang/penyebut kosong (misal 0 kasus SC emergensi dalam bulan tertentu) tampil sebagai *N/A* sesuai pedoman hitung INM Kemenkes, bukan kesalahan pembagian nol (`NaN`).
* **Acceptance Criteria:** Grafik 13 INM per bulan menampilkan numerator, denominator, capaian %, dan target Kemenkes beserta daftar episode pengecualian yang dapat ditelusuri.

### `FR-097` | Wave 1 MVP | Pelaporan Insiden Keselamatan Pasien (IKP) *Blame-Free* & RCA 45 Hari
* **User Story:** Sebagai Staf Klinis & Komite Keselamatan Pasien (`P-03`/`P-08`), saya ingin melaporkan KPC, KNC, KTC, KTD, dan Kejadian Sentinel secara anonim/aman dan melacak investigasi hingga RCA 45 hari.
* **Aturan Bisnis:** Akses pelaporan anonim terenkripsi (memisahkan identitas pelapor dari tabel tampilan unit agar budaya *just culture* terjaga); matriks grading risiko (*Biru/Hijau/Kuning/Merah*); grading Kuning/Merah memicu alur **RCA maksimal 45 hari** & pelaporan ke TKPRS/KNKP dalam $\le 2\times 24$ jam (PMK 11/2017).
* **Edge Cases:** KTD terkait obat (*medication error* dari bypass BCMA) atau selisih hitung kassa IBS dapat langsung dibuat sebagai draf IKP dari tombol insiden di modul terkait.
* **Acceptance Criteria:** Laporan bergradasi Merah otomatis memunculkan countdown 45 hari RCA pada dashboard Ketua Komite Mutu & Direktur.

### `FR-098` | Wave 1 MVP | Surveilans PPI & HAIs (VAP, IADP, ISK, IDO) Otomatis *Device-Days*
* **User Story:** Sebagai Tim PPI / IPCN (`P-08`), saya ingin *denominator* hari rawat dan hari pemasangan ventilator, kateter vena sentral, serta kateter urin ditarik otomatis dari Flowsheet ICU/Bangsal untuk menghitung angka HAIs akurat.
* **Aturan Bisnis:** Agregasi otomatis harian *Patient-Days, Ventilator-Days, Central Line-Days, Urinary Catheter-Days*, dan jumlah tindakan IBS; pencocokan dengan hasil kultur Mikrobiologi LIS oleh IPCN untuk mengonfirmasi kasus **VAP, IADP, ISK, dan IDO** per $1.000$ hari alat atau $100$ operasi.
* **Edge Cases:** Pasien dengan dua jalur terpasang bersamaan (misal Ventilator + CVP) dihitung secara terpisah pada masing-masing *device-days* sesuai standar surveilans PPI.
* **Acceptance Criteria:** Laporan surveilans bulanan PPI memproduksi angka insidensi VAP, IADP, ISK, dan IDO lengkap dengan daftar kultur pengonfirmasi.

### `FR-099` | Wave 1 MVP | Modul PPRA: Klasifikasi AWaRe, *Automatic Stop Order*, DDD & Alur Gyssens (PMK 8/2015)
* **User Story:** Sebagai Tim PPRA & Apoteker Klinis (`P-08`/`P-05`), saya ingin mengendalikan antibiotik kelompok *Reserve*, menghitung kuantitas DDD per 100 *patient-days* dari e-MAR nyata, dan menilai kualitas resep lewat Alur Gyssens.
* **Aturan Bisnis:** Klasifikasi **Access, Watch, Reserve** pada CPOE; antibiotik *Reserve* memicu persetujuan Tim PPRA/Konsulen Infeksi setelah $24\text{--}72$ jam + *Automatic Stop Order*; kalkulasi **DDD / 100 patient-days** bersumber dari dosis nyata yang diberikan pada **e-MAR**; workbench evaluasi kualitas **Metode Gyssens (Kategori 0 s.d. VI)** terhubung hasil kultur/antibiogram LIS; generator **Antibiogram Tahunan RS**.
* **Edge Cases:** Pemberian antibiotik lini lanjut untuk indikasi profilaksis bedah $> 24$ jam pasca-operasi ditandai pada filter audit Gyssens PPRA.
* **Acceptance Criteria:** Dashboard PPRA menampilkan tren DDD/100 patient-days per ruangan & kelas antibiotik dan memperbarui proporsi Kategori 0–VI Gyssens seketika.

### `FR-100` | Wave 1 MVP | Portal Pasien Interaktif, PGHD, Reminder OAT & Tautan Sapawarga (EMRAM 7)
* **User Story:** Sebagai Pasien / Keluarga / PMO (`P-12`), saya ingin mengakses riwayat berobat, hasil lab/radiologi/resume ber-QR, mengunggah video VOT & PGHD pra-kontrol, serta menerima pengingat obat dari Portal & WhatsApp resmi.
* **Aturan Bisnis:** Berjalan di `Next.js 16.5 LTS` (Web/Mobile PWA) terhubung WhatsApp resmi & tautan Sapawarga; penahanan otomatis rilis hasil sensitif (HIV/patologi ganas) sampai DPJP melakukan konseling & klik *Release to Patient*; input **PGHD** (TD, gula, SpO2, kuesioner ACT/CAT/PHQ-9) masuk ke tab terpisah RME dokter untuk validasi; dukungan mode **PMO / Caregiver Proxy**.
* **Edge Cases:** Pasien yang tidak memiliki smartphone tetap mendapatkan pengingat kontrol lewat SMS/WhatsApp nomor pendamping (PMO) yang didaftarkan.
* **Acceptance Criteria:** Pasien dapat mengunduh PDF Resume Medis Pulang ter-TTE & melihat QR verifikasinya langsung dari Portal setelah DPJP menandatangani Resume.

---

## Modul J — Flagship Optimalisasi Klaim INA-CBG & iDRG + BA Kesepakatan + 5 Executable CP + KMKB (`FR-101` s.d. `FR-112`)

### `FR-101` | Wave 1 MVP | Admission Eligibility Gate & Deteksi Dini Readmisi $\le 30$ Hari (Stage 1)
* **User Story:** Sebagai Petugas Admisi & Tim Casemix (`P-09`/`P-07`), saya ingin sistem memeriksa eligibilitas seluruh penjamin (SEP/VClaim/FRISTA/RBKP) serta mendeteksi episode rawat inap berulang $\le 30$ hari sejak awal masuk agar klaim bebas risiko ditolak/fragmentasi.
* **Aturan Bisnis:** Cek otomatis kesesuaian rujukan RBKP (KMK 177/2026) & batas naik kelas VIP PMK 3/2023 Ps. 48 (**maks. 75% Kls 1**, **Hard-Block Kelas 3 PBI/Non-PBI**); deteksi riwayat pulang rawat inap $\le 30$ hari dengan diagnosis terkait dan menanyakan justifikasi klinis dari 4 pengecualian sah (*kegawatdaruratan baru, prosedur bertahap terencana, kekambuhan alami kronis, atau komplikasi di luar kontrol*).
* **Edge Cases:** Pasien PBI Kelas 3 yang tetap memaksa menempati kamar VIP atas biaya pribadi seluruhnya mengikuti ketentuan tegas penjamin JKN atau pencabutan penjaminan sesuai SK/peraturan RS yang disetujui tertulis.
* **Acceptance Criteria:** Sistem secara otomatis memblokir opsi pilih naik kelas VIP saat peserta teridentifikasi berhak rawat Kelas 3 / PBI di respons VClaim.

### `FR-102` | Wave 1 MVP | *Live Concurrent Coding* (H+1/H+3/H+5) & *Shadow Preview Simulation Bridge*
* **User Story:** Sebagai Koder Casemix (`P-07`), saya ingin mengode dan menyimulasikan hasil *grouping* INA-CBG dan iDRG sejak pasien masih dirawat (H+1, H+3, H+5) tanpa mengubah catatan medis atau memicu `claim_final` dini.
* **Aturan Bisnis:** Pipeline *event-driven*: mutasi RME/Lab/ICU/e-MAR $\rightarrow$ PostgreSQL Outbox CDC $\rightarrow$ NATS JetStream (`debounce 30–60 detik` configurable per `encounter_id`) $\rightarrow$ `cel-go` evidence trigger $\rightarrow$ Async Preview Worker (`PriorityClass: low-batch-casemix`, Valkey distributed lock per SEP) memanggil kontainer E-Klaim terisolasi (`VLAN-10`) dalam mode `ACTIVE_INPATIENT_PREVIEW` tanpa pernah memanggil `claim_final`/`send_claim_individual`; hasil snapshot tersimpan di `casemix.dual_grouping_snapshots`.
* **Edge Cases:** Lonjakan beban IGD/ICU menunda sementara antrean preview berprioritas rendah tanpa menyentuh latensi RME klinis ($< 100\text{ ms}$).
* **Acceptance Criteria:** Snapshot preview INA-CBG dan iDRG berdampingan tersedia di *Dual-Pane Workbench* dalam $\le 90$ detik setelah hasil AGD atau timer ventilator berubah, dengan status klaim tetap `DRAFT_PREVIEW`.

### `FR-103` | Wave 1 MVP | *Dual-Engine Grouper Orchestrator* & Full Bridging Web Service E-Klaim v5.10+/v6.x
* **User Story:** Sebagai Koder Casemix (`P-07`), saya ingin menjalankan alur penuh *Dual-Running* iDRG dan INA-CBG hingga pengiriman final secara langsung dari *workbench* tanpa input ganda di aplikasi E-Klaim terpisah.
* **Aturan Bisnis:** Orkestrasi lengkap payload terenkripsi `AES-256-CBC` + 10-byte `HMAC-SHA256` (kunci dari OpenBao `v2.7.3`): `new_claim` $\rightarrow$ `set_claim_data` (16 komponen inti `tarif_rs` + `obat_kronis` & `obat_kemoterapi` = 18 field JSON, `icu_indikator`, `icu_los`, `ventilator_hour`, `sistole`/`diastole`, `birth_weight`, `discharge_status`) $\rightarrow$ `search_diagnosis/procedures_inagrouper` $\rightarrow$ `idrg_diagnosa/procedure_set` (`#` & `multiplicity +N`) $\rightarrow$ `idrg_grouper` Stage 1/2 $\rightarrow$ `idrg_grouper_final` $\rightarrow$ **`idrg_to_inacbg_import`** $\rightarrow$ `inacbg_grouper_stage1` & `stage2` (*Special CMG*) $\rightarrow$ `inacbg_grouper_final` $\rightarrow$ `claim_final` $\rightarrow$ `send_claim_individual` (serta `reedit` bila koreksi resmi).
* **Edge Cases:** Ketidaksesuaian nilai `tarif_rs` dengan total billing aktif atau OAT dropping $\ne \text{Rp } 0$ memblokir pemanggilan `claim_final`.
* **Acceptance Criteria:** Seluruh 22+ method Web Service E-Klaim dapat dijalankan berurutan pada kontainer E-Klaim NCC dengan log request/response ter-hash di `audit.claim_optimization_ledger`.

### `FR-104` | Wave 1 MVP | *Live CC/MCC & PCCL Radar* + *Dual-Pane Claim Optimization Workbench*
* **User Story:** Sebagai Koder & Verifikator Internal (`P-07`), saya ingin melihat Panel Bukti RME ter-highlight, hasil INA-CBG (Severity I–III), hasil iDRG 7-digit (`MDC-DC-Split-PTD-CL 0–4`), dan radar *Missing Attestation Gap* dalam satu layar berdampingan.
* **Aturan Bisnis:** **Dual-Pane Workbench** menampilkan: (Kiri) *Highlighted Evidence Inspector* klik-langsung ke sumber CPPT/AGD/Lab/ICU/ADIME; (Tengah) Matriks Koding Ganda INA-CBG + iDRG lengkap dengan skor **PCCL** & daftar CC/MCC yang terkena *Exclusion Matrix*; (Kanan) Simulator *What-If* non-destruktif, tombol **Kirim Kueri Non-Leading ke DPJP**, dan *Pre-Claim Gate Checklist*. Role koder hanya memiliki izin **`READ_ONLY_CLAIM_EVIDENCE`** (dilarang keras mengubah catatan CPPT/RME dokter!).
* **Edge Cases:** Koder menguji skenario *What-If* $\rightarrow$ perubahan simulasi tidak pernah masuk ke payload resmi sebelum dikonfirmasi dengan 4 bukti kumulatif & TTE DPJP.
* **Acceptance Criteria:** Klik salah satu item bukti di Panel Kiri langsung membuka kutipan asli catatan klinis/lab beserta `evidence_sha256`-nya tanpa memodifikasi RME.

### `FR-105` | Wave 1 MVP | *Principal Diagnosis Selection* & *Sequencing Optimizer* (MB1–MB5, `†/*`, `accpdx`)
* **User Story:** Sebagai Koder (`P-07`), saya ingin sistem mendeteksi pelanggaran aturan urutan diagnosis utama/sekunder (Rule MB1–MB5, pasangan Dagger-Asterisk, dan atribut `accpdx`) agar pengajuan klaim patuh Indonesian Coding Standards (ICS).
* **Aturan Bisnis:** Evaluasi otomatis: (1) Aturan **MB1–MB5** ICD-10 Volume 2 (misal mendeteksi gejala Bab XVIII kode `R` ditempatkan di PDx padahal penyebab definitif tercatat, atau kondisi minor di PDx sementara penyebab utama konsumsi sumber daya ada di SDx); (2) Penjaga **`accpdx = Y`** (menolak kode berflag `accpdx = N` sebagai PDx); (3) Penjaga pasangan ***Dagger (`†`) & Asterisk (`*`)*** (kode `*` seperti `D63.8*` tidak boleh berdiri sendiri tanpa kode `†` seperti `A15.0†`, dan simbol `†`/`*` otomatis dibersihkan saat JSON dikirim ke E-Klaim).
* **Edge Cases:** Reseleksi urutan yang disarankan oleh optimizer wajib mendapat persetujuan tertulis/TTE DPJP bila mengubah diagnosis utama klinis Resume Medis.
* **Acceptance Criteria:** Memasukkan kode asterisk `D63.0*` sebagai Diagnosis Utama langsung diblokir dengan saran pengurutan kode dagger pasangannya.

### `FR-106` | Wave 1 MVP | *Special CMG / Top-Up Stage 2* & *Procedure / Multiplicity Capture*
* **User Story:** Sebagai Koder Casemix (`P-07`), saya ingin memastikan seluruh tindakan berbiaya/bobot tinggi (Bronkoskopi, WSD, Ventilator $\ge 96$ j, Prosedur berulang `multiplicity`, Prosthesis UDI, Obat Kemoterapi/Kronis) tertangkap otomatis di Stage 1 & Stage 2.
* **Aturan Bisnis:** Menarik otomatis kode ICD-9-CM-IM & jumlah pengulangan (`+n` *multiplicity* iDRG) dari IBS, ICU, Hemodialisa/Penunjang, dan BDRS (`33.22–33.24`, `34.04`, `34.91`, `96.71`/`96.72`, `93.90`/`93.96`, `31.1`, `99.04`); memindai pemicu **6 Special CMG Stage 2 INA-CBG** (`YY`, `DD`, `II`, `RR`, `SA`, `CA`) dan **`topup_codes` `#` iDRG**.
* **Edge Cases:** Bronkoskopi dilakukan 2 kali pada rawat inap berbeda waktu dalam satu episode $\rightarrow$ `multiplicity = +2` dengan dua laporan tindakan terpisah tertaut.
* **Acceptance Criteria:** Episode dengan implan konsinyasi UDI yang terpasang di IBS dan obat kemoterapi khusus di e-MAR otomatis menandai kelayakan pengajuan Stage 2 *Special Prosthesis* (`RR`) dan *Special Drugs* (`DD`).

### `FR-107` | Wave 1 MVP | Mesin Aturan Deterministik *BA Kesepakatan Kemenkes–BPJS* & Gerbang "No RME, No Claim"
* **User Story:** Sebagai Koder & Verifikator (`P-07`/`P-08`), saya ingin seluruh klaim melewati gerbang deterministik `cel-go v0.31.0` + `OPA v1.23.1` yang memvalidasi aturan **BA Kesepakatan** dan **"No RME, No Claim"** sebelum `claim_final`.
* **Aturan Bisnis:** **5 Lapis Gerbang Pre-Claim:**
  1. **Kamus & Demografi:** `validcode = 1`, `accpdx = Y`, age/sex edit.
  2. **Kombinasi & Excludes ICS:** Wajib **`J44.0`** untuk PPOK + infeksi saluran napas bawah akut; cek *excludes* `E40–E46` vs `R64`.
  3. **Katalog Aturan BA Kesepakatan (Paru/Dalam/IGD/ICU/Bedah):** Validasi bukti wajib RME pada **Sepsis, Gagal Napas/HFNC/NIV, Syok, Anemia, Malnutrisi, Efusi Pleura (`J90` vs `C78.2`) + WSD (`34.04`)/Pungsi (`34.91`), TB/TB-RO (+ ID Register SITB + OAT Rp0), Kontrol Kronis (`Z09`/`Z51`), dan Bronkoskopi**.
  4. **Penegakan "No RME, No Claim" (SEB 5 Lembaga & SE Keslan 8399/2026):** SLA RME DPJP ($\le 1\times 24$j RJ/IGD, $\le 2\times 24$j RI), TTE BSrE valid, & **100% Encounter ID Parity E-Klaim $\leftrightarrow$ SATUSEHAT**.
  5. **Anti-Fraud PMK 16/2019 & Red Line #15:** Verifikasi 4 syarat bukti kumulatif & zero phantom billing (`tarif_rs` cocok 100% billing terverifikasi).
* **Edge Cases:** Perubahan BA Kesepakatan baru Kemenkes–BPJS dimuat melalui **Hot-Reloadable Rule Pack (`cel-go`/OPA)** bertanda versi tanpa kompilasi ulang aplikasi utama.
* **Acceptance Criteria:** Pengajuan klaim dengan kode `J44.9` + `J18.9` atau klaim Sepsis tanpa bukti lab/SOFA diblokir oleh Gerbang Pre-Claim dengan pesan nomor aturan BA Kesepakatan yang jelas.

### `FR-108` | Wave 1 MVP | Auto-Bundling Berkas Klaim PDF/A-3 TTE & Denial / Pending SLA Tracker ($\le 3\times 24$ Jam)
* **User Story:** Sebagai Petugas Klaim / Casemix (`P-07`), saya ingin merakit otomatis bundel PDF/A-3 ber-TTE BSrE (SEP, Resume, Lab, Radiologi, Laporan OK/WSD, Billing) dalam 1 klik dan melacak penyelesaian klaim pending/dispute $\le 3\times 24$ jam.
* **Aturan Bisnis:** **Typst `0.15.1` + Gotenberg `9.x`** mengkompilasi berkas klaim **PDF/A-3** lengkap bertanda tangan PAdES-LTV BSrE; State Machine siklus klaim (`Draft -> Concurrent Review -> Ready -> Sent -> Layak / Pending / Dispute / Susulan -> Cair`); klaim berstatus `Pending` atau `Dispute` otomatis memicu tiket revisi ke DPJP/Koder dengan **SLA $\le 3\times 24$ jam**.
* **Edge Cases:** Klaim tertahan hanya karena menunggu hasil PA setelah pasien pulang otomatis masuk antrean terpisah `SUSULAN_MENUNGGU_PA`.
* **Acceptance Criteria:** Satu berkas klaim rawat inap lengkap tersusun menjadi bundel PDF/A-3 terurut tanpa pemindaian kertas manual dalam $< 5$ detik.

### `FR-109` | Wave 1 MVP | 5 *Executable Clinical Pathways* (CP) Awal Paru/ICU (`Temporal DAG`) & INM Kepatuhan CP
* **User Story:** Sebagai DPJP & Tim Mutu (`P-01`/`P-08`), saya ingin 5 Clinical Pathway prioritas berjalan sebagai alur eksekusi harian aktif (Hari 1–N) yang memicu *Order Set* otomatis, menangkap varian, dan menghitung INM Kepatuhan CP.
* **Aturan Bisnis:** Berjalan di atas **Temporal Go SDK `v1.52.0`** pada Wave 1 untuk 5 CP prioritas: *(1) TB-RO Rawat Inap Awal, (2) Pneumonia Berat / CAP, (3) PPOK Eksaserbasi Akut, (4) Efusi Pleura / Pneumotoraks (WSD), (5) Sectio Caesarea / PONEK* (bertambah menjadi 13+ CP pada Wave 2); tiap hari perawatan memicu draf *Order Set* CPOE/Lab/Askep 3S/ADIME; deviasi tindakan/LOS memicu dialog ringkas pencatatan **Varian CP** (*Pasien / Klinisi / Sistem*) dan menghitung **INM Kepatuhan CP (Target $\ge 80\%$)**.
* **Edge Cases:** Pasien mengalami perburukan mendadak ke ICU di tengah jalur CP Pneumonia $\rightarrow$ CP otomatis keluar/alih ke mode ICU dengan mencatat varian klinis sah *"Eskalasi Kondisi Klinis ke ICU"*.
* **Acceptance Criteria:** Mengaktifkan CP Pneumonia Hari-1 langsung memunculkan daftar order standar Hari-1 siap tanda tangan DPJP tanpa mencari satu per satu.

### `FR-110` | Wave 2 | Layer 2 Advisory AI NLP Concurrent CDI & *Winner/Loser iDRG Gap Analytics*
* **User Story:** Sebagai Koder Casemix & Direksi (`P-07`/`P-11`), saya ingin asisten AI NLP mengekstrak kandidat fakta klinis dari catatan teks bebas (pasca-DPIA PP 33/2026) dan melihat analitik komparatif *Winner/Loser* tarif INA-CBG vs iDRG di ClickHouse.
* **Aturan Bisnis:** **Hanya aktif di Wave 2 setelah DPIA PP 33/2026 disetujui** (**ADR-003**); layanan `Python 3.15` on-premise mengekstrak kandidat fakta dari teks bebas CPPT dengan **wajib melampirkan `evidence_anchor` (ID dokumen + kutipan + SHA-256)** sebelum dievaluasi mesin deterministik `cel-go`; **Winner/Loser Analyzer** di `ClickHouse 26.8 LTS` membandingkan estimasi iDRG vs INA-CBG vs ABC Unit Cost tanpa mengganggu DB OLTP.
* **Edge Cases:** AI menandai kalimat ketidakpastian (*"suspek", "dd/", "kemungkinan"*) $\rightarrow$ aturan deterministik secara tegas **menolak** menganggap kondisi *rule-out* rawat inap sebagai diagnosis pasti kecuali memenuhi kaidah koding resmi.
* **Acceptance Criteria:** Setiap saran kandidat fakta dari AI NLP memiliki tautan klik ke kalimat sumber CPPT asli dan tidak pernah diizinkan mengubah status klaim tanpa konfirmasi manual & bukti kumulatif.

### `FR-111` | Wave 2 | *Live KMKB Cost-vs-Tariff Telemetry*, *Utilization Review* & *LOS Bottleneck Tracker*
* **User Story:** Sebagai Komite TKMKB & Kepala Ruangan (`P-08`/`P-01`), saya ingin memantau real-time biaya berjalan vs plafon iDRG/INA-CBG (*Traffic Light*), mendeteksi *over/under-utilization*, dan melacak penyebab keterlambatan pulang (*LOS bottleneck*).
* **Aturan Bisnis:** Menghitung rasio `Real Billing + Estimasi ABC Unit Cost / Plafon Estimasi DRG`: **Hijau ($< 75\%$)**, **Kuning ($75\text{--}89\%$)**, **Oranye ($90\text{--}100\%$)**, **Merah ($> 100\%$)** beserta 3 *Top Cost Drivers*; *Utilization Review* mendeteksi duplikasi lab/CT $< 24\text{--}48$ jam atau pemakaian obat non-Fornas mahal; *LOS Bottleneck Tracker* mengukur jam tunggu ekspertise radiologi, jadwal OK, konsul spesialis, & proses pulang farmasi/kasir.
* **Edge Cases:** Kasus TB-RO berat atau syok ICU yang sah melewati plafon biaya (*Merah*) memicu tinjauan kolaboratif TKMKB & DPJP untuk memeriksa kelayakan *Special CMG* atau optimasi alur klinis tanpa pernah menghentikan terapi penyelamatan nyawa.
* **Acceptance Criteria:** Dashboard KMKB menampilkan top 10 pasien rawat inap aktif dengan rasio biaya $> 90\%$ beserta rincian penundaan layanan penunjang yang menahan kepulangan.

### `FR-112` | Wave 2 | *CMI-Adjusted VBHC Peer Profiling* & *Post-Claim Revenue Leakage Dashboard*
* **User Story:** Sebagai Direksi & Ketua Komite Medik/TKMKB (`P-11`/`P-08`), saya ingin membandingkan kinerja mutu dan efisiensi biaya antar-DPJP/KSM secara adil (dinormalisasi terhadap *Case Mix Index* / CMI) serta melacak potensi kebocoran klaim.
* **Aturan Bisnis:** Matriks **4 Kuadran Value-Based Healthcare (VBHC)** (Mutu Outcome: kesembuhan/komplikasi/readmisi/IKM vs Efisiensi Biaya/LOS) dikoreksi terhadap bobot **CMI** sehingga DPJP yang menangani kasus berat ICU/TB-RO tidak dirugikan oleh rata-rata kasar; Dashboard *Revenue Leakage* melacak selisih *Potential CMI vs Actual CMI*, kasus `unspecified`, dan angka pemulihan klaim pending.
* **Edge Cases:** KSM dengan jumlah kasus $< 10$ per periode ditandai ber-sampel kecil agar tidak memicu kesimpulan statistik yang bias.
* **Acceptance Criteria:** Grafik 4 Kuadran VBHC per KSM/DPJP menampilkan nilai CMI masing-masing dan memisahkan beban kasus berat dari kasus ringan.

---

## Modul K — Back-Office BLUD, SAP Akrual/SIPD-RI, Remunerasi, Supply Chain, BMD & HRIS (`FR-113` s.d. `FR-120`)

### `FR-113` | Wave 1 MVP | Master Tarif Multi-Dimensi, *Auto-Charge Capture* & *Missing Charge Detector*
* **User Story:** Sebagai Petugas Billing & Keuangan BLUD (`P-09`/`P-10`), saya ingin tarif layanan (Perda Jabar 9/2023 & SK Direktur) menangkap biaya otomatis dari semua titik klinis dengan audit anti-kebocoran tagihan (*missing charges*).
* **Aturan Bisnis:** Master Tarif 5-dimensi (Jasa Sarana, Jasa Pelayanan, Kelas/KRIS/Isolasi tanpa penalti tarif VIP, Paket Tindakan, Temporal Versioning); *Auto-Charge* dari IGD/Poli/Ranap/ICU/OK/Lab/Rad/BCMA/Gizi/Rehab; *Missing Charge Detector* mencocokkan tindakan tercatat di RME (misal laporan Bronkoskopi/WSD/Lab rilis) terhadap ledger billing sebelum penutupan tagihan.
* **Edge Cases:** Koreksi/Void billing pasca-finalisasi hanya diizinkan melalui alur **Credit Note / Koreksi Berotorisasi (*Maker-Checker*)** yang tercatat imutabel.
* **Acceptance Criteria:** Pasien tidak dapat melakukan *final settlement* kasir apabila *Missing Charge Detector* masih mendeteksi item RME/Penunjang/BCMA yang belum masuk tagihan atau belum diselesaikan statusnya.

### `FR-114` | Wave 1 MVP | Split Billing, Layanan Gratis Non-BPJS Jabar–Cirebon & Kasir Bank BJB H2H / QRIS SNAP BI
* **User Story:** Sebagai Petugas Kasir (`P-09`), saya ingin memproses *Split Billing* (selisih naik kelas VIP, penjamin program non-BPJS Pemprov Jabar–Pemkab Cirebon, pasien umum) serta menerima pembayaran VA/QRIS dinamis dengan *auto-settlement* ke RKUD Bank BJB.
* **Aturan Bisnis:** Mendukung `PROGRAM_GRATIS_NON_BPJS_JABAR` (cek NIK Jabar/Cirebon + VClaim anti-*double-funding*, terkunci standar Kelas III/KRIS); pembayaran non-tunai Bank BJB H2H & QRIS Dinamis **`SNAP BI`** (`SHA256withRSA` + `HMAC-SHA512` + `X-EXTERNAL-ID` idempoten) dengan kewajiban **auto-settlement ke Rekening Kas BLUD Bank BJB (Permendagri 79/2018 Ps. 51 & 70)**; fitur `Blind Cash Close` kasir saat tutup shift; Kwitansi PDF/A-3 + **e-Meterai Rp10.000** untuk nominal $> \text{Rp } 5\text{ juta}$ (UU 10/2020).
* **Edge Cases:** Webhook pembayaran terlambat/gagal $\rightarrow$ mesin *Active Inquiry Fallback* mengecek status transaksi ke gateway secara berkala sebelum kasir membatalkan faktur.
* **Acceptance Criteria:** Pembayaran via QRIS dinamis Bank BJB otomatis mengubah status faktur menjadi `PAID` dan memposting jurnal kas BLUD dalam $< 3$ detik setelah notifikasi webhook terverifikasi.

### `FR-115` | Wave 2 | Bridging Multi-Payer: Jasa Raharja (`JR-Care`), BPJSTK (`e-PLKK`), TPA & `ECR-to-EDC` (`VLAN-55`)
* **User Story:** Sebagai Petugas Penjaminan & Kasir (`P-09`), saya ingin mengelola klaim kecelakaan lalu lintas (JR-Care + IRSMS + Auto-Spillover), BPJSTK JKK/PAK Paru (`e-PLKK`), TPA/Swasta (AdMedika/Inhealth/Owlexa/Taspen/Asabri), serta mengirim nominal tagihan langsung ke mesin EDC via `ECR-to-EDC`.
* **Aturan Bisnis:**
  1. **Jasa Raharja:** Cek LP IRSMS Polri $\rightarrow$ e-GL `JR-Care`, pantau live plafon **PMK 16/2017** (maks Rp20 jt rawatan / Rp1 jt P3K / Rp500 rb ambulans), dan otomatis picu **Auto-Spillover** ke `e-PLKK BPJSTK` / `SEP Suplesi BPJS` saat melewati plafon.
  2. **BPJSTK (`e-PLKK 2.0`):** Cek KPJ, siklus digital **KK1 ($\le 2\times 24$j) $\rightarrow$ KK3 (TTE Dokter) $\rightarrow$ KK2**, dan alur khusus **PAK Paru** (Silikosis/Asbestosis/Asma Kerja/TB Kerja) manfaat kelas I *unlimited*.
  3. **TPA/Taspen/Asabri:** Adapter kanonik (`Pre-Auth -> Sub-Limit -> COB Split -> Final GL -> e-Claim` patuh UU PDP & POJK 36/2025) untuk AdMedika *(eks-Telkom Group; diakuisisi Fullerton Health Jun 2026)*, Inhealth, Owlexa, Fullerton, Medika Plaza, Meditap, Good Doctor, Taspen (`TASPEN-1`), Asabri.
  4. **`ECR-to-EDC` & Multi-Bank SNAP BI + QRIS Tap NFC:** Nominal faktur dikirim via `simrs-device-agent` (`VLAN-55`) ke terminal EDC P2PE dan menerima Approval Code/RRN otomatis (**zero-PAN/CVV di SIMRS** — PCI-DSS v4.0.1).
* **Edge Cases:** Sinyal EDC putus di tengah transaksi $\rightarrow$ terminal melakukan *Reversal* dan kasir dapat melakukan *Inquiry* sebelum mencetak ulang struk tanpa *double debit*.
* **Acceptance Criteria:** Kasir tidak pernah mengetik angka nominal pada mesin EDC secara manual; biaya laka lantas yang menembus Rp20.000.000 otomatis memecah sisa kelebihan tagihan ke penjamin tingkat kedua (*Auto-Spillover*).

### `FR-116` | Wave 2 | Akuntansi Dual-Ledger SAP Akrual (PSAP 13), RBA/DPA & Bridging `SIPD-RI`
* **User Story:** Sebagai Akuntan & Bendahara BLUD (`P-10`), saya ingin jurnal SAP Akrual dan laporan manajerial SAK/ABC Unit Cost terbentuk otomatis dari transaksi klinis/gudang serta menghasilkan paket pengesahan SP3B–SP2B ke SIPD-RI Pemprov Jabar.
* **Aturan Bisnis:** RBA/DPA berkode rekening Kepmendagri seri 900.1.15.5 dengan **Budget Encumbrance & Hard-Stop Ambang Batas** (Permendagri 79/2018); Dual-Ledger menghasilkan **7 Laporan Keuangan SAP Akrual PSAP 13** (LRA, LPSAL, Neraca, LO, LPE, LAK, CaLK) + jurnal hibah non-kas OAT dropping; rekonsiliasi 3-arah otomatis mutasi Bank BJB; perpajakan **CoreTax DJP** (PPh 21 TER pegawai & DPP 50% progresif Ps. 17 dokter mitra per PP 58/2023 & PMK 168/2023; bebas PPN jasa medis PP 49/2022); integrasi pelaporan **SP3B $\rightarrow$ SP2B e-BLUD SIPD-RI**.
* **Edge Cases:** Belanja melampaui pagu anggaran unit tanpa pergeseran RBA sah diblokir saat verifikasi usulan pengadaan PPTK/PPK.
* **Acceptance Criteria:** Rekonsiliasi 3-arah Bank BJB menandai setiap selisih mutasi $\ge \text{Rp } 1$ dalam laporan tutup buku harian; penyusunan paket SP3B bulanan terkompilasi dari jurnal LRA terverifikasi.

### `FR-117` | Wave 2 | Engine Remunerasi & Jasa Pelayanan BLUD (Pergub Jabar 33/2023)
* **User Story:** Sebagai Tim Remunerasi & SDM Keuangan (`P-10`), saya ingin menghitung pembagian Jasa Pelayanan (Jaspel) secara transparan melalui *Rule Engine* dinamis yang memperhatikan indeks risiko TB-RO, kepatuhan KLPCM, dan sinkronisasi TPP ASN Pemprov Jabar.
* **Aturan Bisnis:** Pool kas berbasis penerimaan lunas (*cash basis* klaim cair/pasien bayar); pemisahan Pos Langsung vs Pos Kebersamaan; 5 Indeks Poin (**Indeks Dasar, Kompetensi, Risiko Paparan Infeksius TB-MDR/Isolasi/Lab/Radiasi, Kinerja/KPI, Beban Kerja**) tanpa hardcode; **Gate Penalti/Pemotongan Poin KLPCM** jika pengisian RME melewati SLA $2\times 24$ jam; pengamanan ganda mencegah tumpang tindih TPP APBD (SIAP Jabar/Pergub 67/2023) vs Jaspel BLUD; slip poin pegawai transparan & *payroll* Bank BJB.
* **Edge Cases:** Klaim BPJS *pending* atau *dispute* belum masuk pool pembagian Jaspel hingga berstatus cair (*Paid*) di mutasi Bank BJB.
* **Acceptance Criteria:** Simulasi distribusi Jaspel 100% pegawai dapat diaudit balik sampai ke nomor transaksi tindakan dan poin KLPCM masing-masing penerima.

### `FR-118` | Wave 2 | Supply Chain, Pengadaan E-Katalog V6 INAPROC, 3-Way Matching & Gudang Bertingkat
* **User Story:** Sebagai Pejabat Pengadaan / PPK / Kepala Gudang (`P-10`), saya ingin menyusun RKO berbasis ABC-VEN & AI *forecasting*, memproses pengadaan E-Katalog V6 INAPROC/fleksibilitas BLUD, serta melakukan *3-Way Matching* pembayaran vendor.
* **Aturan Bisnis:** RKO konsumsi + morbiditas kohort TB-RO + ABC-VEN; jalur APBD (Perpres 46/2025 & **E-Katalog V6 INAPROC**, cek TKDN/P3DN) vs fleksibilitas dana BLUD (Ps. 76 Permendagri 79/2018); AP **3-Way Matching** (SPK/PO $\leftrightarrow$ Berita Acara Penerimaan Gudang $\leftrightarrow$ Faktur Vendor); gudang bertingkat dengan *Blind/Cycle Count* mobile barcode.
* **Edge Cases:** Barang datang dengan masa kedaluwarsa kurang dari batas kontrak minimum (misal $< 12$ bulan) ditolak otomatis oleh sistem penerimaan gudang.
* **Acceptance Criteria:** Bagian keuangan tidak dapat menerbitkan SPM/pencairan utang vendor sebelum dokumen PO, BAST gudang, dan faktur lolos *3-Way Matching*.

### `FR-119` | Wave 2 | Manajemen Aset BMD Pemprov Jabar, ASPAK, CMMS *Safety Interlock* & Limbah B3
* **User Story:** Sebagai Pengelola BMD & Kepala IPSRS (`P-10`), saya ingin mendata aset kode Permendagri 108/2016 & 7/2024, menyinkronkan ASPAK, mengunci penggunaan alat medis yang belum dikalibrasi di RME (*Safety Interlock*), dan mencatat manifest limbah B3/IPAL.
* **Aturan Bisnis:** Register BMD + penyusutan otomatis BPKAD; sinkronisasi **ASPAK Kemenkes**; **CMMS Kalibrasi Safety Interlock** (alat ber-status kedaluwarsa kalibrasi / rusak berat seperti CT-Scan, Ventilator, Spirometer, Autoklaf memicu peringatan/kunci di antarmuka order RME/IBS); utilitas MFK (HVAC tekanan negatif TB-RO, gas medis O2, genset, laundry infeksius, limbah B3 **Festronik/SIRAJA/SIKELIM**, IPAL PermenLHK P.68/2016).
* **Edge Cases:** Alat cadangan sementara disewa/dipinjam (*KSO*) didaftarkan dengan status `NON_BMD_KSO` agar tetap masuk jadwal kalibrasi CMMS tanpa mengacaukan neraca aset BMD.
* **Acceptance Criteria:** Penandaan status `OUT_OF_CALIBRATION` pada mesin CT-Scan di CMMS otomatis memblokir penjadwalan order baru di RIS sampai kalibrasi/perbaikan ditutup teknisi IPSRS.

### `FR-120` | Wave 1 MVP & Wave 2 | HRIS Multi-Status, Rostering 24/7 & *Credential Access Gate* (STR/SIP/RKK/SPK)
* **User Story:** Sebagai Pengelola SDM & Komite Profesi (`P-10`), saya ingin mengelola data PNS/PPPK (SIAP Jabar), BLUD Non-ASN, dan Dokter Mitra, menyusun shift 24/7, serta otomatis mencabut hak TTE/CPOE di RME bila masa berlaku STR/SIP/RKK habis.
* **Aturan Bisnis:** Integrasi status **STR seumur hidup (SATUSEHAT SDMK)**, **SIP (5 tahun) & SKP**, serta **Kredensialing RKK/SPK** *table-driven* (menyesuaikan konsolidasi komite baru Pasal 84 PMK 6/2026 pasca-pencabutan PMK 755/2011 & 49/2013); peringatan H-90/H-60/H-30 sebelum SIP/RKK kedaluwarsa; saat tanggal kadaluarsa terlewati, sistem otomatis mengunci hak CPOE/Resep Narkotika/Operasi/TTE klinisi di Keycloak/Cerbos (**Credential Gate**); OPPE/FPPE & rostering shift 24/7 anti-*fatigue* di Wave 2.
* **Edge Cases:** Dokter sedang dalam proses perpanjangan SIP di DPMPTSP dengan surat keterangan resmi hanya dapat membuka perpanjangan grace period sementara melalui persetujuan Direktur.
* **Acceptance Criteria:** Dalam $< 60$ detik setelah tanggal SIP klinisi di HRIS melewati batas kedaluwarsa, upaya menandatangani e-Resep atau Resume Medis ditolak oleh sistem dengan pesan pembaruan SIP/RKK.

---

## Modul L — Quick-Win Wave 2 (`mod_mcu`, `mod_executive`, `mod_travel_vac`), *Parallel Run* & Gate 26 Modul Dormant (`FR-121` s.d. `FR-126`)

### `FR-121` | Wave 2 (Quick-Win) | Modul `mod_mcu.*`: MCU Korporasi Rebana, Hiperkes, PAK Paru & Portal HRD UU PDP
* **User Story:** Sebagai Dokter Okupasi/Hiperkes (`P-01`), HRD Perusahaan Rebana (`P-12`), & Tim Penjaminan, saya ingin mengelola MCU massal karyawan, mendeteksi Penyakit Akibat Kerja (PAK) Paru (`e-PLKK`), dan membagikan status kelaikan kerja tanpa membocorkan diagnosis rahasia ke HRD.
* **Aturan Bisnis:** Impor batch peserta per PKS perusahaan; sirkuit khusus MCU terpisah dari ruang tunggu TB aktif; integrasi hasil Spirometri (tren $\text{FEV}_1$ tahunan), Audiometri (250–8000 Hz), EKG, Lab, dan AI CAD Toraks; **Portal HRD Terproteksi UU PDP** hanya mengekspos **`Fit to Work / Fit with Note / Temporary Unfit / Unfit`** + rekap agregat teranonimisasi (dilarang keras menayangkan diagnosis penyakit pribadi karyawan tanpa persetujuan tertulis!); kecurigaan **PAK Paru** (Silikosis, Asbestosis, Pneumokoniosis, Asma Kerja, TB Kerja Nakes) memicu alur 7-langkah diagnosis & pelaporan **e-PLKK BPJSTK**; penagihan korporasi gabungan (*batch invoicing*).
* **Edge Cases:** Hasil foto toraks MCU karyawan pabrik menunjukkan kecurigaan TB aktif $\rightarrow$ sistem menjaga privasi hasil ke HRD (hanya berstatus *"Temporary Unfit — Perlu Evaluasi Medis Lanjutan"*) sambil mengarahkan karyawan tersebut rahasia ke Poli Paru/Klinik Pagoda.
* **Acceptance Criteria:** Akun login HRD perusahaan pada Portal MCU secara teknis tidak memiliki endpoint maupun izin melihat nilai lab individual atau diagnosis ICD-10 karyawan.

### `FR-122` | Wave 2 (Quick-Win) | Modul `mod_executive.*`: Klinik Eksekutif / Paviliun Non-JKN & *Medical Wellness*
* **User Story:** Sebagai Pasien Eksekutif (`P-12`) & Petugas Paviliun (`P-09`), saya ingin layanan jalur cepat non-JKN dengan pemilihan dokter langsung, tarif khusus BLUD, pembayaran *cashless* TPA/`ECR-EDC`, dan paket *wellness* tanpa mengganggu antrean pasien JKN.
* **Aturan Bisnis:** Pemisahan `encounter_class = EXECUTIVE_NON_JKN`; penjadwalan slot tersendiri agar tidak mengambil kuota HFIS JKN; tarif Perda/Pergub/SK Direktur BLUD non-JKN; *patient-friendly transparent billing*; mendukung paket berhenti merokok eksekutif & skrining paru *Low-Dose CT*.
* **Edge Cases:** Pasien awal masuk via Eksekutif mengalami komplikasi kritis yang membutuhkan perawatan intensif menggunakan penjaminan JKN harus melewati persetujuan administratif alih penjamin yang terdokumentasi jelas tanpa pelanggaran anti-fraud.
* **Acceptance Criteria:** Transaksi poli eksekutif tidak pernah memotong kuota antrean JKN maupun tercatat sebagai kunjungan klaim E-Klaim BPJS.

### `FR-123` | Wave 2 (Quick-Win) | Modul `mod_travel_vac.*`: *Travel Medicine* & Vaksinasi Internasional (**e-ICV Sinkarkes**)
* **User Story:** Sebagai Dokter Travel Medicine & Jemaah Haji/Umrah (`P-01`/`P-12`), saya ingin menerbitkan sertifikat vaksinasi internasional digital **e-ICV** terintegrasi **Sinkarkes Kemenkes** dan **SATUSEHAT Mobile** lengkap dengan pelacakan rantai dingin kulkas vaksin.
* **Aturan Bisnis:** Validasi ejaan nama & nomor paspor aktif; skrining kontraindikasi; pemindaian barcode batch vial vaksin terikat **Cold-Chain Sensor ($2\text{--}8^\circ\text{C}$)** (alert otomatis jika suhu menyimpang); observasi KIPI 15–30 menit; pengiriman data ke **Sinkarkes Kemenkes** untuk penerbitan **e-ICV** yang langsung muncul di aplikasi SATUSEHAT Mobile pasien.
* **Edge Cases:** Suhu kulkas vaksin menyentuh $> 8^\circ\text{C}$ atau $< 2^\circ\text{C}$ selama $> 30$ menit $\rightarrow$ batch vial di dalam kulkas otomatis berstatus `QUARANTINED_COLD_CHAIN` hingga dinilai Apoteker penanggung jawab.
* **Acceptance Criteria:** Pemberian vaksin meningitis dengan pemindaian batch valid langsung mengirim record imunisasi ke Sinkarkes dan menerbitkan nomor sertifikat e-ICV resmi.

### `FR-124` | Wave 1 MVP | Manajemen Migrasi *Full Historical ETL* & Rekonsiliasi *Parallel Run 14–30 Hari* (ADR-009)
* **User Story:** Sebagai Tim Transisi & Kepala Unit (`P-07`/`P-09`/`P-10`), saya ingin memantau keselarasan 100% data historis hasil ETL serta hasil *Parallel Run 14–30 hari* antara SIMRS lama dan baru sebelum *cutover* penuh tanpa risiko kehilangan data IGD atau piutang.
* **Aturan Bisnis:** Pipeline ETL mengimpor seluruh riwayat EMPI, alergi/TB-RO aktif, stok batch FEFO, saldo piutang JKN/BLUD, & BMD dengan validasi **SHA-256 checksum baris & saldo keuangan 0% selisih**; selama **14–30 hari Parallel Run**, *Automated Diff Checker* harian membandingkan jumlah kunjungan, mutasi stok, penerimaan kasir Bank BJB, dan nilai grouping klaim antara kedua sistem hingga tercapai kriteria *Go/No-Go Cutover Gate*.
* **Edge Cases:** Ditemukan selisih 1 transaksi atau ketidaksesuaian NoRM duplikat selama hari ke-N *parallel run* $\rightarrow$ sistem menandai tiket rekonsiliasi yang wajib ditutup sebelum hitung mundur *cutover* dilanjutkan.
* **Acceptance Criteria:** Laporan *Parallel Run Daily Sign-Off* menampilkan selisih Rp 0 pada penerimaan kasir, 0 item selisih pada stok obat kritis/OAT, dan 100% paritas jumlah klaim ter-grouping selama minimal 14 hari berturut-turut.

### `FR-125` | Wave 1–4 | *Extension SPI Feature Flag Gate* & Penguncian 26 Modul Ekspansi *Dormant* (ADR-005)
* **User Story:** Sebagai Administrator Sistem & DPO/Direktur (`P-11`), saya ingin memastikan 26 modul ekspansi masa depan (`09`) tetap terkunci *dormant* selama Wave 1–2 dan hanya bisa diaktifkan di Wave 3–4 setelah prasyarat izin regulasi, kalibrasi alat, dan DPIA terpenuhi.
* **Aturan Bisnis:** Setiap modul dalam **26 modul non-Quick-Win** (`mod_cathlab.*`, `mod_iccu.*`, `mod_cardio_diag.*`, `mod_chemo.*`, `mod_radiotherapy.*`, `mod_mdt.*`, `mod_palliative.*`, `mod_nucmed.*`, `mod_btkv.*`, `mod_stroke.*`, `mod_endoscopy.*`, `mod_urology.*`, `mod_dialysis.*`, `mod_sleeplab.*`, `mod_pft_adv.*`, `mod_genomics.*`, `mod_hbot.*`, `mod_nicu_picu.*`, `mod_child_dev.*`, `mod_ivf.*`, `mod_geriatric.*`, `mod_wound_aesthetic.*`, `mod_transplant.*`, `mod_homecare.*`, `mod_academic.*`, `mod_mobile_clinic.*`) berjalan di skema PostgreSQL terisolasi dan dikunci oleh **OpenFeature + Flipt `1.62.1`** + **License & Permission Gate** (misal izin BAPETEN untuk Cath Lab/Radioterapi/Nuklir/Mobile Bus, izin Dialisis & wajib FRISTA untuk HD, Komite Etik/MTA untuk Biobank, wajib **Co-Sign TTE DPJP** atas draf peserta didik untuk `mod_academic.*`, serta mode *Disconnected Edge LUKS2+TPM 2.0* untuk `mod_mobile_clinic.*`).
* **Edge Cases:** Upaya mengaktifkan flag `mod_radiotherapy` di Flipt saat dokumen nomor izin BAPETEN BALIS Online belum diunggah atau telah kedaluwarsa ditolak secara programatis oleh *Extension SPI Registry*.
* **Acceptance Criteria:** Pada instalasi Wave 1 dan Wave 2, seluruh menu UI dan endpoint API ke-26 modul *dormant* berstatus `DISABLED` (`HTTP 404/403 Feature Disabled`) sementara tabel skemanya tetap kompatibel untuk aktivasi tanpa *downtime* di masa depan.

### `FR-126` | Wave 2–4 | Portal Dewas, *Command Center* Eksekutif & Kesiapan *Multi-Facility* Pemprov Jabar (ADR-007)
* **User Story:** Sebagai Direksi, Dewan Pengawas Pemprov Jabar (`P-11`) & Tim Replikasi Jabar, saya ingin memantau indikator Barber-Johnson, arus kas BLUD, kepuasan IKM/SP4N-LAPOR!, dan kesiapan replikasi sistem ke RSUD Pemprov Jabar lainnya dari satu arsitektur *multi-facility*.
* **Aturan Bisnis:** Seluruh kueri analitik berat dieksekusi pada **ClickHouse `26.8 LTS`** (nol beban ke OLTP PostgreSQL); menampilkan BOR, ALOS, TOI, BTO, NDR, GDR, proyeksi arus kas BLUD, skor IKM (Permenpan RB 14/2017), aduan Sapawarga/SP4N-LAPOR!, serta pelaporan semesteran/tahunan Kemenkes (PMK 6/2026 Ps. 51–60); arsitektur data memisahkan tenant fasilitas menggunakan `facility_id` + PostgreSQL RLS sejak Hari ke-1 (`ADR-007`).
* **Edge Cases:** Koneksi akun eksekutif tingkat Dinas Kesehatan Pemprov Jabar di masa depan (Regional HIE) hanya diizinkan membaca statistik agregat lintas-`facility_id` tanpa mengakses PII klinis individual tanpa dasar hukum/consent.
* **Acceptance Criteria:** Pengujian isolasi RLS membuktikan kueri dengan `X-Facility-Id: SIDAWANGI` tidak pernah dapat membaca maupun mengekspor baris milik `facility_id` uji lainnya.

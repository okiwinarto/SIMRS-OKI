# Riset & Spesifikasi Flagship: Optimalisasi Klaim Sah (*Ethical Revenue Integrity*), Mekanika Grouping INA-CBG & iDRG Mastery — UOBK RSD Sidawangi (2026–2036+)

**Dokumen:** `docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md`  
**Status:** Final Riset Gelombang 3 — Domain Optimalisasi Klaim & Dual-Grouper Mastery (Desember 2026)  
**Target Horizon Desain:** 2026–2036+ (10+ Tahun)  
**Institusi Target:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat — RSUD Khusus Paru Kelas B (Regional 1 Jawa Barat, Status BLUD Pemprov Jabar)

---

## Ringkasan Eksekutif

Bagi UOBK RSD Sidawangi Provinsi Jawa Barat yang melayani kasus respirasi kompleks (TB-MDR/TB-RO Klinik Pagoda, pneumonia berat, gagal napas ICU/ventilator, efusi pleura masif/WSD, PPOK eksaserbasi, keganasan toraks/bronkoskopi) sekaligus kasus multidisiplin (bedah, orthopedi, kebidanan, penyakit dalam), **Optimalisasi Klaim Sah (*Ethical Revenue Integrity*)** merupakan simpul finansial terpenting rumah sakit. Setiap ketidaklengkapan dokumentasi klinis DPJP atau kesalahan pengurutan kode menyebabkan rumah sakit kehilangan hak penggantian sah (*under-coding*), sebaliknya pengodean tanpa bukti objektif melanggar **Permenkes No. 16 Tahun 2019 (Anti-Fraud JKN)**.

Dokumen ini membedah secara teknis mekanika grouping **INA-CBG** (**PMK No. 26 Tahun 2021** & **PMK No. 3 Tahun 2023**) maupun sistem generasi baru **iDRG (*Indonesian Diagnosis Related Groups*)** (**SE Menkes No. HK.02.02/MENKES/936/2025**, **KMK No. HK.01.07/MENKES/177/2026**, & **E-Klaim v5.10+ / v6.x**), merumuskan batas hukum tegas antara optimalisasi sah vs kecurangan, merancang **7 Pilar Fitur Flagship Optimalisasi Klaim**, serta menyajikan **6+ studi kasus klinis-koding mendalam khas UOBK RSD Sidawangi** lengkap dengan arsitektur sinkronisasi lintas dokumen `01`–`09`.

> **Catatan Metodologis:** Seluruh angka nominal Rupiah yang muncul pada studi kasus di dokumen ini merupakan **Ilustrasi Simulasi** untuk memperjelas dampak pergeseran *Severity Level / Complexity Level* dan tidak menggantikan lampiran tarif resmi pada PMK No. 3 Tahun 2023 maupun keputusan tarif iDRG Kemenkes RI.

---

## 1. Bedah Mekanika Grouping INA-CBG (PMK No. 26/2021 & PMK No. 3/2023)

### 1.1 Anatomi 4 Blok Alfanumerik INA-CBG

Berdasarkan **PMK No. 26 Tahun 2021**, setiap episode pelayanan JKN dikelompokkan oleh *UNU-Grouper* ke dalam kode 4 blok alfanumerik (contoh: `J-4-10-II` atau `Q-5-44-0`):

```text
[Blok 1: CMG] - [Blok 2: Tipe Kasus] - [Blok 3: Spesifikasi CBG] - [Blok 4: Severity Level]
     J        -          4          -             10            -           II
```

1. **Blok 1 — CMG (*Casemix Main Groups*, 1 Huruf Kapital `A`–`Z`)**: Mewakili sistem organ tubuh atau kelompok pelayanan utama (29 CMG reguler + Special CMG). Pemetaan CMG dominan di **UOBK RSD Sidawangi**:
   - **`J` (*Respiratory System Groups*)**: Tulang punggung volume layanan RSD Sidawangi — pneumonia, TB paru/TB-RO, PPOK, asma, efusi pleura, pneumotoraks, gagal napas, bronkoskopi, WSD.
   - **`A` (*Infectious and Parasitic Diseases Groups*)**: Sepsis, syok sepsis, DBD, infeksi sistemik non-organ tunggal.
   - **`I` (*Cardiovascular System Groups*)**: Hipertensi emergensi, gagal jantung (termasuk kor pulmonale), infark miokard, syok kardiogenik.
   - **`O` (*Newborns & Neonates Groups*)**: Perawatan neonatus/perinatologi.
   - **`W` (*Deliveries Groups*)**: Persalinan normal maupun Seksio Sesarea (SC) beserta komplikasi kebidanan.
   - **`Z` (*Factors Influencing Health Status & Other Contacts*)**: Kunjungan kontrol/tindak lanjut pasca-terapi (`Z09`) dan perawatan kronis/spesifik (`Z51`), serta layanan penunjang/MCU tertentu.
   - *(CMG pendukung lain di RSD Sidawangi: **`K`** Pencernaan/Apendisitis, **`M`** Muskuloskeletal/Orthopedi, **`B`/`C`/`D`/`G`/`L`** sesuai perluasan poli spesialistik).*
2. **Blok 2 — Tipe Kasus / *Case Groups* (1 Digit Numerik `0`–`9`)**:
   - `1` = Prosedur Bedah Rawat Inap (*Inpatient Surgical*)
   - `2` = Prosedur Besar Rawat Jalan / Non-Bedah Rawat Inap tertentu
   - `3` = Prosedur / Tindakan Rawat Jalan Signifikan (*Outpatient Significant Procedures*)
   - `4` = Rawat Inap Bukan Prosedur / Medis (*Inpatient Medical*)
   - `5` = Rawat Jalan Bukan Prosedur (*Outpatient Medical*)
   - `6` = Rawat Inap Kebidanan; `7` = Rawat Jalan Kebidanan; `8` = Rawat Inap Neonatal; `9` = Rawat Jalan Neonatal
   - `0` = *Error Group / Ungroupable* (harus dicegah sebelum klaim dikirim!)
3. **Blok 3 — Spesifikasi Kelompok Kasus (2 Digit Numerik `01`–`99`)**: Menunjukkan sub-kelompok diagnosis atau prosedur homogen berdasarkan kemiripan klinis dan konsumsi sumber daya.
4. **Blok 4 — *Severity Level* (`0`, `I`, `II`, `III`)**:
   - **`0`**: Khusus untuk seluruh kelompok pelayanan **Rawat Jalan** (*Outpatient*).
   - **`I` (Ringan)**: Rawat inap tanpa komplikasi maupun komorbiditas yang bermakna (*no CC*).
   - **`II` (Sedang)**: Rawat inap dengan komplikasi/komorbiditas ringan-sedang yang memicu pergeseran bobot di *UNU-Grouper*.
   - **`III` (Berat)**: Rawat inap dengan komplikasi/komorbiditas mayor (*Major CC*) atau prosedur penunjang kritis (seperti gagal napas, sepsis, syok, ventilasi mekanik kontinu ≥ 96 jam) yang menaikkan konsumsi sumber daya secara signifikan.

### 1.2 Penentuan *Severity Level*, *Special CMG (Stage 2)* & Konteks Regional 1 Jawa Barat

- **Mekanisme Penentuan *Severity Level***: Sistem *UNU-Grouper* mengevaluasi **Diagnosis Sekunder** (komorbiditas saat masuk + komplikasi selama dirawat) dan **Prosedur ICD-9-CM** terpilih terhadap matriks bobot grup CBG bersangkutan. Satu atau lebih diagnosis sekunder bermakna (yang tidak tereksklusi oleh grup utamanya) menggeser *Severity Level* dari `I -> II -> III`.
- **Special CMG / *Top-Up Payment* (E-Klaim Stage 2)**: Pada kasus berbiaya tinggi di mana tarif dasar INA-CBG tidak mencukupi, E-Klaim menyediakan pengajuan *Special CMG* pada **Stage 2** (`inacbg_grouper_stage2`) melalui 6 kategori:
  1. ***Special Procedures*** (`YY`): Tindakan berbiaya tinggi spesifik di luar paket dasar (misal prosedur vaskular/intervensi tertentu sesuai daftar PMK 3/2023).
  2. ***Special Drugs*** (`DD`): Obat-obatan khusus berbiaya tinggi yang masuk dalam daftar *Special Drugs* JKN (seperti agen kemoterapi, terapi biologis/target tertentu, atau obat kronis/Fornas khusus).
  3. ***Special Investigations*** (`II`): Pemeriksaan diagnostik mahal tertentu (misal CT/MRI kompleks atau kedokteran nuklir sesuai kriteria).
  4. ***Special Prosthesis*** (`RR`): Implan/alat medis tanam berbiaya tinggi (seperti prostesis orthopedi tertentu, katup jantung, *graft* vaskular).
  5. ***Subacute Cases*** (`SA`): Perawatan sub-akut spesifik (misal psikiatri/kusta) yang memenuhi skor klinis dan batas LOS.
  6. ***Chronic Cases*** (`CA`): Perawatan kronis jangka panjang yang memenuhi parameter regulasi.
- **Konteks Tarif Regional 1 Jawa Barat & Kelas B Pemerintah (PMK No. 3 Tahun 2023)**:
  - Provinsi **Jawa Barat** termasuk dalam **Tarif Regional 1** (bersama DKI Jakarta, Banten, Jawa Tengah, DI Yogyakarta, dan Jawa Timur).
  - UOBK RSD Sidawangi menggunakan matriks tarif **Regional 1 — Rumah Sakit Pemerintah — Kelas B**.
  - **16 Komponen Inti `tarif_rs` (+ 2 Field Khusus `obat_kronis` & `obat_kemoterapi` = 18 Field JSON)** pada `set_claim_data` wajib dipetakan tepat dari ledger billing BLUD (`prosedur_non_bedah`, `prosedur_bedah`, `konsultasi`, `tenaga_ahli`, `keperawatan`, `penunjang`, `radiologi`, `laboratorium`, `pelayanan_darah`, `rehabilitasi`, `kamar`, `rawat_intensif`, `obat`, `alkes`, `bmhp`, `sewa_alat`, ditambah `obat_kronis` dan `obat_kemoterapi`) dengan **pengeluaran harga Rp0 untuk obat program dropping OAT TB-MDR**.
  - **Batas Naik Kelas VIP (PMK 3/2023 Ps. 48)**: Hak Kelas 1 naik ke VIP membayar selisih paling banyak **75% dari tarif INA-CBG Kelas 1**; hak Kelas 2 ke VIP membayar **(Tarif Kls 1 − Tarif Kls 2) + maks. 75% Tarif Kls 1**; **hard-block** mutlak untuk peserta **PBI dan Kelas 3** serta wajib *Informed Consent* selisih biaya ber-TTE.

---

## 2. Bedah Mekanika Grouping iDRG (SE Menkes 936/2025, KMK 177/2026 & E-Klaim v5.10+)

Untuk mengatasi tingginya kasus *ungroupable* dan keterbatasan 3 tingkat keparahan pada INA-CBG, Kemenkes menguji coba nasional **iDRG (*Indonesian Diagnosis Related Groups*)** bersama **KRIS** dan **RBKP** melalui **SE Menkes No. HK.02.02/MENKES/936/2025** dan **KMK No. HK.01.07/MENKES/177/2026**.

### 2.1 Anatomi Kode 7 Digit Numerik iDRG & MDC 04 Sistem Pernapasan

Struktur kode **7 digit numerik** iDRG dirancang jauh lebih granular dan eksplisit secara klinis:

```text
[Digit 1-2: MDC] [Digit 3-4: DC / PDC] [Digit 5: Split] [Digit 6: Jenis Layanan PTD] [Digit 7: Complexity Level CL]
      04                   12                 1                       1                            3
```

1. **Digit 1–2 — MDC (*Major Diagnostic Category*)**:
   - Mencakup klaster *Pre-MDC* (kasus sangat kompleks seperti trakeostomi dengan ventilasi mekanik jangka panjang atau transplantasi) dan sistem organ standar, di mana **MDC 04** adalah **Sistem Pernapasan (*Respiratory System*)** — jantung utama kasus RSD Sidawangi.
   - Perluasan MDC baru pada iDRG meliputi antara lain: **MDC 10** (*High-Cost / Rare Disease* / Pre-MDC), **MDC 31** (*Multi-Significant Trauma*), **MDC 32** (*Burn / Luka Bakar*), **MDC 34** (*Neoplasma* kompleks), **MDC 35** (*Rehabilitasi Medis Rawat Jalan*), dan **MDC 90** (*Penunjang Diagnostik Signifikan* berbiaya tinggi).
2. **Digit 3–4 — DC / PDC (*Disease Cluster / Partition Treatment*)**: Memisahkan secara tegas antara klaster **Surgical/Bedah**, **Prosedur Signifikan Non-Bedah**, dan **Medical/Konservatif** di dalam MDC bersangkutan.
3. **Digit 5 — *Split / Sub-Kategori Klinis***: Pembagian lanjutan berdasar faktor klinis spesifik (kelompok usia pediatrik/dewasa, cara pulang, atau sub-tipe tindakan).
4. **Digit 6 — Jenis Layanan / PTD (*Patient Type Designation*)**: Membedakan secara struktural antara pelayanan **Rawat Inap (`1`)** dan **Rawat Jalan (`2`)**, sehingga pada iDRG layanan rawat jalan kompleks tetap memiliki struktur klaster & kompleksitas yang lebih presisi daripada sekadar angka `0`.
5. **Digit 7 — *Complexity Level (CL)* Skala `0–4` (dan Kode Khusus `9`)**:
   Menggantikan 3 level keparahan INA-CBG dengan **5 tingkat kompleksitas berbasis skor PCCL (*Patient Clinical Complexity Level*)**:
   - **`0` (*No CC*)**: Tanpa komplikasi atau komorbiditas bermakna.
   - **`1` (*Mild CC*)**: Komplikasi/komorbiditas ringan.
   - **`2` (*Moderate CC*)**: Komplikasi/komorbiditas sedang.
   - **`3` (*Severe CC*)**: Komplikasi/komorbiditas berat (*Severe/Major CC*).
   - **`4` (*Catastrophic CC*)**: Kondisi komplikasi/komorbiditas katastrofik atau akumulasi multipel *MCC*.
   - **`9` (*Merge CC / No Split*)**: Nilai khusus pada DC tertentu yang *decision tree*-nya tidak memecah tingkat kompleksitas menjadi 0–4.

### 2.2 Perhitungan PCCL, Standar `ICD-10-IM` / `ICD-9-CM-IM`, Atribut Validasi API & *Dual-Running*

- **Algoritma PCCL (*Patient Clinical Complexity Level*)**:
  1. Grouper membaca Diagnosis Utama untuk mengunci *Base DC* & *MDC*.
  2. Setiap Diagnosis Sekunder diuji terhadap **CC/MCC Exclusion Matrix** (jika diagnosis sekunder merupakan gejala wajar atau bagian inheren dari Diagnosis Utama pada MDC tersebut, status CC-nya **dibatalkan/excluded**).
  3. Diagnosis sekunder yang lolos menghasilkan bobot individual **CCL (*Complication and Comorbidity Level*)** sesuai konteks MDC-nya.
  4. Akumulasi seluruh CCL non-duplikat dihitung menjadi nilai **PCCL (`0`–`4`)** yang menentukan Digit ke-7 (*Complexity Level*).
- **Standar Kode Nasional (`ICD-10-IM`, `ICD-9-CM-IM`, dan `ICS`)**:
  - iDRG menggunakan modifikasi Indonesia (**Indonesian Modification / IM**) atas ICD-10 dan ICD-9-CM yang diselaraskan dengan **Indonesian Coding Standards (ICS)** guna menampung kekhasan penyakit dan tindakan di Indonesia (termasuk kode lebih spesifik untuk kasus TB/infeksi tropis dan prosedur klinis nasional).
- **Atribut Validasi Wajib pada Web Service E-Klaim v5.10+ / v6.x**:
  - **`validcode` (`1` / `0`)**: Menjamin kode terdaftar aktif di kamus resmi grouper (`0` = otomatis *ungroupable/reject*).
  - **`accpdx` (*Acceptable Principal Diagnosis*, `Y` / `N`)**: Memvalidasi apakah kode ICD-10 tersebut **sah menjadi Diagnosis Utama**; jika `accpdx = N` (contoh: kode manifestasi `*`, gejala tidak spesifik tertentu, atau komplikasi yang hanya boleh menjadi Diagnosis Sekunder), grouper/validasi menolak penggunaannya sebagai Diagnosis Utama.
  - **`multiplicity` (`kode+jumlah`)**: Pada iDRG/E-Klaim terbaru, tindakan yang dilakukan berulang kali dalam satu episode atau tindakan multipel (misalnya beberapa sesi hemodialisa, bronkoskopi ulang, atau pemasangan stent/komponen multipel) dicatat dengan parameter **multiplicity** agar bobot sumber daya terekam akurat.
- **Grouping Stage 1, Stage 2 (`topup_codes` `#`) & Alur *Dual-Running***:
  - Pada E-Klaim v5.10+ / v6.x era KMK 177/2026, alur berjalan berurutan: Input koding iDRG (`idrg_diagnosa_set` & `idrg_procedure_set`) -> `idrg_grouper` Stage 1 & Stage 2 (`topup_codes` dipisahkan `#`) -> `idrg_grouper_final` (atau `idrg_grouper_reedit` bila koreksi) -> pemanggilan **`idrg_to_inacbg_import`** untuk menyalin/memetakan koding ke modul INA-CBG -> `inacbg_grouper_stage1` & `stage2` -> `inacbg_grouper_final` (`inacbg_grouper_reedit` bila koreksi) -> `claim_final` -> `send_claim_individual`.

---

## 3. Tabel Perbandingan Menyeluruh: INA-CBG vs iDRG

| Dimensi Perbandingan | INA-CBG (PMK 26/2021 & PMK 3/2023) | iDRG / INA-Grouper (KMK 177/2026) | Implikasi Desain Fitur SIMRS RSD Sidawangi |
| :--- | :--- | :--- | :--- |
| **1. Format Kode Grup** | 4 blok alfanumerik (`J-4-10-II`) | **7 digit numerik** (`0412113`) | Dual-schema pada DB `casemix` & tampilan berdampingan di UI. |
| **2. Jumlah Kelompok** | ~1.075 grup (29 CMG reguler) | **>1.300 grup** + MDC baru (10, 31, 32, 34, 35, 90) | Mengurangi kasus *ungroupable* pada kasus kompleks/neoplasma/trauma. |
| **3. Tingkat Keparahan** | 3 level (`I`, `II`, `III`) RI; `0` RJ | **5 *Complexity Level* (`0`–`4`)** + `9` | Sensitif terhadap dokumentasi komorbiditas kumulatif (*PCCL*). |
| **4. Mekanisme Penentuan Level** | *UNU-Grouper severity lookup* | **PCCL Engine + CC/MCC Exclusion Matrix** per MDC | Butuh *Live PCCL Simulator* & filter *CC Exclusion* lokal. |
| **5. Standar Klasifikasi** | ICD-10 & ICD-9-CM (edisi 2010) | **ICD-10-IM & ICD-9-CM-IM + ICS** | Kamus pencarian ICD harus menandai flag `IM` & aturan `ICS`. |
| **6. Validasi Diagnosis Utama** | Mengikuti aturan ICD-10 manual/VEDIKA | Validasi eksplisit flag **`accpdx`** (`Y`/`N`) & **`validcode`** | *Hard-stop* jika DPJP/Koder memilih kode `accpdx = N` sebagai PDx. |
| **7. Tindakan Berulang** | Tidak selalu sensitif jumlah pengulangan | Mendukung **`multiplicity`** (`+n`) pada prosedur | Form IBS/Penunjang/HD wajib menghitung frekuensi tindakan tepat. |
| **8. Ekstra Pembiayaan** | *Special CMG* Stage 2 (`YY/DD/II/RR/SA/CA`) | *Grouping* Stage 2 **`topup_codes`** (pemisah `#`) | Dukungan API Stage 2 ganda saat *dual-running*. |
| **9. Granularitas Rawat Jalan** | Umumnya seragam dengan akhiran `-0` | **PTD Digit 6 (`2`)** + klaster spesifik (misal MDC 35/90) | Prosedur paru RJ (Bronkoskopi/Spirometri/CT) terpetakan presisi. |
| **10. Keterkaitan Rujukan** | Berjenjang kelas RS (D -> C -> B -> A) | Selaras **RBKP** (Rujukan Berbasis Kemampuan Pelayanan) | Gate Stage 1 mengecek kecocokan kompetensi layanan Paru/RS. |
| **11. Dampak Kasus Paru/TB-RO** | Kasus TB berat/gagal napas sering terkompresi di 3 level | Pecahan hingga CL 3–4 memisahkan kasus ringan vs katastrofik | Peluang **revenue recovery** besar bila CC/MCC terdokumentasi sah. |
| **12. Dampak Keuangan BLUD** | Tarif acuan bayar aktual s.d. akhir masa uji coba | Simulasi tarif bayangan + penentu proyeksi RBA 2027+ | *Winner/Loser DRG Gap Analyzer* untuk negosiasi & efisiensi unit cost. |

---

## 4. Framework Optimalisasi Klaim Sah (*Ethical Revenue Integrity Engine* vs Larangan Fraud PMK 16/2019)

Optimalisasi klaim di UOBK RSD Sidawangi **bukan** merekayasa kode agar tarif naik, melainkan memastikan **100% layanan klinis dan kondisi medis riil yang sudah diberikan kepada pasien terdokumentasi akurat dan terkonversi penuh menjadi hak klaim rumah sakit yang sah**.

### 4.1 Empat Syarat Kumulatif Bukti Klinis (*The 4-Pillar Evidence Rule*)

Suatu diagnosis sekunder (`CC/MCC`) atau prosedur klinis **hanya boleh** dimasukkan ke dalam klaim dan dipertahankan terhadap audit BPJS/TKMKB/BPK apabila memenuhi **4 syarat kumulatif secara bersamaan**:
1. **Indikator Klinis (*Clinical Indicator*)**: Terdapat tanda/gejala klinis atau kondisi patologis nyata tercatat pada CPPT/Asesmen Awal/Flowsheet (misal TD < 90 mmHg, sesak/SpO2 < 90%, demam/skor qSOFA).
2. **Penunjang Objektif (*Objective Diagnostic Evidence*)**: Tersedia hasil terverifikasi di LIS/RIS/PA/TCM/AGD (misal hasil AGD, kultur darah, nilai Hb/laktat/albumin, hasil PA sitologi pleura, foto toraks/CT-Scan).
3. **Terapi / Prosedur / Sumber Daya (*Resource Consumption*)**: Terbukti mengonsumsi sumber daya perawatan di e-MAR/BCMA/IBS/Gizi/ICU (misal antibiotik spektrum luas, transfusi PRC `99.04`, pemasangan WSD `34.04`, terapi ventilator/HFNC, intervensi gizi ADIME).
4. **Penulisan Eksplisit & TTE DPJP (*Explicit Physician Attestation*)**: DPJP secara sadar menuliskan diagnosis/tindakan tersebut secara eksplisit di **Resume Medis Pulang** (atau catatan klarifikasi *Query Response*) dengan **TTE BSrE BSSN**.

### 4.2 Garis Merah Tegas: *True Clinical Capture* vs *Fraud* (PMK No. 16 Tahun 2019)

| Dimensi Praktik | *Ethical Revenue Integrity* (*Anti-Undercoding* Sah) | Kecurangan / *Fraud* (Dilarang Keras — PMK 16/2019) | Kontrol Pengaman (*Guardrail*) di SIMRS |
| :--- | :--- | :--- | :--- |
| **Penegakan CC/MCC** | Mengingatkan DPJP bahwa pasien memiliki hasil AGD PaO2 kritis + memakai HFNC sehingga layak dievaluasi apakah terjadi *Gagal Napas Akut*. | Menambahkan kode *Gagal Napas* atau *Sepsis* padahal tidak ada gangguan oksigenasi/kultur/antibiotik yang sesuai (*Upcoding*). | **No Leading Query** + wajib *Evidence Anchor* SHA-256 + DPJP punya opsi klik *"Bukan Diagnosis Klinis"*. |
| **Pengodean Tindakan** | Memastikan durasi ventilator invasif dihitung akurat (misal 102 jam -> `96.72`, bukan salah ketik `<96 jam` `96.71`). | Menagihkan tindakan bronkoskopi/WSD/lab yang tidak pernah dilakukan (*Phantom Billing*). | Wajib tautan log alat LIS/DICOM/IBS/BCMA; *zero footprint* = **Hard-Stop**. |
| **Pemisahan Episode** | Memisahkan klaim JKN bila memenuhi 4 pengecualian sah readmisi (misal kegawatdaruratan baru/prosedur bertahap). | Memulangkan pasien yang belum sembuh untuk disuruh daftar ulang esok hari demi klaim baru (*Fragmentation / Unbundling*). | Alert otomatis **Readmisi ≤ 30 hari** + audit medis TKMKB. |
| **Koding Kontrol / Obat** | Memposisikan `Z09`/`Z51` + diagnosis dasar sesuai aturan PMK 26/2021 dan menagihkan *Special Drugs* Fornas yang benar-benar diberikan. | Menagihkan obat program dropping OAT TB-MDR seolah-olah dibeli pasien (*Double Billing / Inflated Bill*). | Obat `PROGRAM_HIBAH_APBN` otomatis bernilai **Rp 0** di `tarif_rs`. |

---

## 5. Tujuh Pilar Fitur Flagship Optimalisasi Klaim

### Pilar 1 — *Undercoding & Unspecified Diagnosis Eliminator*
Mesin *rule-check* aktif sebelum Resume Medis ditandatangani dan saat koding berlangsung untuk mencegah penggunaan kode "sampah" atau kode terlalu umum (*unspecified*) padahal bukti spesifik sudah ada di sistem:
- **`J18.9` (*Pneumonia, unspecified*)**: Jika di LIS/Mikrobiologi sudah ada hasil kultur sputum/darah (misal *Klebsiella*, *Pseudomonas*, *Streptococcus pneumoniae*) atau radiologi menunjukkan lobar/bronkopneumonia spesifik, sistem menyarankan DPJP memilih kode pneumonia spesifik organisme/lokasinya.
- **`A16.9` (*Respiratory TB unspecified, without confirmation*)**: Pada pasien Klinik Pagoda / Rawat Inap Paru, bila hasil **TCM GeneXpert**, **BTA Sputum**, **Kultur MGIT**, atau **Patologi Anatomi** sudah terverifikasi positif di LIS, sistem memblokir `A16.9` dan mengarahkan ke kode konfirmasi bakteriologis/histologis spesifik (`A15.x`) atau kode resistensi obat (`U84.3` / kode IM terkait TB-RO).
- **`D64.9` (*Anemia, unspecified*)**: Meminta klarifikasi tipe anemia bila ada hasil MCV/MCH/ferritin/penyakit kronis/keganasan (`D63.0*`), sekaligus otomatis menyaring apakah ada terapi aktif (transfusi/besi IV) sesuai BA Kesepakatan.
- **`R57.9` (*Shock, unspecified*)**: Bila pasien mendapat vasopresor dengan fokus infeksi/sepsis (`R57.2`), perdarahan (`R57.1`), atau gangguan pompa jantung (`R57.0`), sistem memandu spesifisitas jenis syok.

### Pilar 2 — *Live CC/MCC & PCCL Radar* (Sejak H+1, H+3, H+5)
Dashboard radar dinamis bagi Tim Casemix dan DPJP untuk setiap pasien rawat inap aktif:
- Memantau skor berjalan **Severity Level INA-CBG (`I -> II -> III`)** dan **PCCL iDRG (`0 -> 1 -> 2 -> 3 -> 4`)**.
- Mengidentifikasi **Peluang Dokumentasi Tertinggal (*Missing Attestation Gap*)**: ketika data primer RME (AGD, elektrolit, albumin, Hb, kultur, skor SOFA, catatan ADIME) menunjukkan kondisi komorbiditas/komplikasi bermakna yang **belum masuk daftar diagnosis kerja DPJP**, sistem menghitung potensi selisih *Complexity Level* yang belum tertangkap dan mengirimkan *CDI Prompt* secara sopan ke DPJP sejak H+1/H+3.

### Pilar 3 — *Principal Diagnosis Selection & Sequencing Optimizer*
Mengimplementasikan mesin verifikasi urutan diagnosis berdasarkan **Indonesian Coding Standards (ICS)** dan **Aturan Reseleksi ICD-10 Volume 2 (Rule MB1 – MB5)**:
- **Otomatisasi Aturan Reseleksi MB1–MB5**:
  - **MB1** (Kondisi minor di PDx padahal ada kondisi mayor yang lebih menghabiskan sumber daya di SDx -> usulkan pertukaran dengan persetujuan DPJP).
  - **MB2** (Multipel kondisi di PDx -> urutkan berdasar spesialisasi utama & konsumsi sumber daya tertinggi).
  - **MB3** (Gejala/tanda Bab XVIII kode `R` ditulis di PDx padahal penyebab definitifnya sudah ditemukan -> pindahkan penyebab definitif ke PDx).
  - **MB4** (Istilah umum di PDx padahal deskripsi lebih spesifik tersedia -> arahkan ke kode spesifik).
  - **MB5** (Manifestasi alternatif -> arahkan ke penyakit dasar).
- **Penjaga Aturan *Dagger (`†`) & Asterisk (`*`)***: Memastikan kode asterisk (`*`, misal `D63.0*`) **tidak pernah** berdiri sendiri maupun menjadi Diagnosis Utama, otomatis memasangkannya dengan kode dagger (`†`), serta membersihkan simbol `†`/`*` saat payload JSON dikirim ke E-Klaim.
- **Validasi `accpdx` & Pemilihan Kondisi *Most Resource-Intensive***: Jika terdapat dua kondisi akut bersamaan yang sama-sama dirawat sejak masuk (misalnya PPOK eksaserbasi + Gagal Napas Akut + Pneumonia), simulator *Principal Diagnosis Sequencing* menguji urutan yang **sah secara klinis dan aturan ICS** (mana yang menjadi alasan utama perawatan/paling banyak mengonsumsi sumber daya) serta memastikan `accpdx = Y`.

### Pilar 4 — *Procedure, Ventilator & Special CMG / Top-Up Capture*
Engine otomatis membaca log alat dan catatan tindakan untuk memastikan tidak ada prosedur bernilai bobot tinggi yang terlewat oleh Koder:
- **Kalkulator Presisi Durasi Ventilator Invasif (`96.71` vs `96.72`), NIV (`93.90`) & HFNC (`93.96`)**: Menghitung selisih jam kontinu dari `intubation_or_ventilator_start_ts` hingga `extubation_or_weaning_stop_ts` di Flowsheet ICU (`IEEE 11073 SDC`/input perawat). Jika durasi **`≥ 96 jam`**, sistem otomatis mengarahkan ke **`96.72`** (bukan `96.71` `< 96 jam`) — selisih 1 jam yang salah tercatat sering menurunkan nilai klaim ICU secara drastis! Turut membedakan secara tegas pemasangan **NIV/CPAP/BiPAP (`93.90` — *Non-invasive mechanical ventilation*)** vs **HFNC (`93.96` — *Other oxygen enrichment*)** dan **Trakeostomi (`31.1`)**.
- **Prosedur Unggulan Paru & Penunjang Kritis**: Penangkapan otomatis **Bronkoskopi (`33.22` fleksibel, `33.23` lainnya, `33.24` dengan biopsi endoskopik)**, **Pemasangan WSD (`34.04`)**, **Torakosentesis (`34.91`)**, **Transfusi PRC (`99.04`)**, CT-Scan kontras, hingga integrasi **Multiplicity (`+n`)** pada iDRG untuk tindakan berulang.
- **Detektor Peluang *Special CMG / Top-Up Stage 2***: Memindai penggunaan implan/prostesis UDI konsinyasi di OK (*Special Prosthesis*), obat kemoterapi/target/kronis Fornas (*Special Drugs*), prosedur/investigasi khusus (*Special Procedures / Investigations*), serta lama rawat *Subacute/Chronic*.

### Pilar 5 — *Dual-Grouper Side-by-Side "What-If" Simulation & Winner/Loser DRG Analyzer*
- Pada *Dual-Pane Casemix Workbench*, Koder dan Tim Casemix dapat melakukan **simulasi "What-If" tanpa mengubah data resmi RME/mengunci klaim** (*Shadow Preview*): membandingkan hasil **INA-CBG (kode 4-blok + Special CMG)** berdampingan dengan **iDRG (kode 7-digit + PCCL/CL 0–4 + Stage 2 Top-Up)**.
- **Winner / Loser DRG Analyzer (OLAP)**: Setiap bulan, klaster ClickHouse menganalisis selisih estimasi tarif **iDRG vs INA-CBG vs Billing Riil/ABC Unit Cost** per MDC dan per kelompok kasus di UOBK RSD Sidawangi (menghasilkan laporan kesiapan strategis kepada Direksi dan Tim Uji Coba KMK 177/2026).

### Pilar 6 — *Ungroupable, Pending & Reject Prevention Gate*
Gerbang verifikasi deterministik (`cel-go`/OPA Rego) yang mengeksekusi validasi 5 lapis sebelum klaim diizinkan final:
1. **Validasi Kamus & Demografi**: Cek `validcode = 1`, `accpdx = Y`, kompatibilitas umur/jenis kelamin ICD-10/9-CM (mencegah *ungroupable* `0` atau kode *reject*).
2. **Aturan Kombinasi & *Excludes* ICS**: Deteksi otomatis kombinasi wajib seperti **`J44.0`** (PPOK dengan infeksi saluran napas bawah akut/pneumonia), aturan *excludes* `E40–E46` vs `R64`, dan pasangan `†/*`.
3. **Katalog Aturan BA Kesepakatan Kemenkes–BPJS**: Verifikasi bukti objektif RME untuk *Sepsis*, *Gagal Napas/HFNC*, *Syok*, *Anemia*, *Malnutrisi*, *Efusi Pleura `J90` vs `C78.2`*, *WSD vs Pungsi*, *Kontrol `Z09/Z51`*, dan *Bronkoskopi*.
4. **Penegakan "No RME, No Claim"**: Verifikasi SLA RME DPJP (≤1×24j RJ/IGD, ≤2×24j RI), TTE BSrE valid, ID register **SITB** untuk TB, serta kesesuaian **100% E-Klaim <-> SATUSEHAT**.
5. **Validasi Finansial & Naik Kelas**: Cek 16 komponen `tarif_rs` + obat program Rp0 + batas naik kelas VIP maks 75% Kls 1 & blokir PBI/Kelas 3.

### Pilar 7 — *Post-Claim Revenue Leakage & CMI Recovery Dashboard*
- **Audit Pasca-Klaim (*Retrospective Leakage Hunter*)**: Membandingkan klaim yang sudah cair pada kuartal berjalan dengan riwayat catatan RME/ICU/LIS untuk menemukan kasus-kasus yang terlanjur diklaim dengan kode *Severity I* atau *CL 0–1* padahal bukti RME memenuhi kriteria lebih tinggi (*missed CC/MCC* atau prosedur `96.72`/`34.04` terlewat), menjadi dasar perbaikan aturan *Pre-Claim* dan pelatihan berkala KSM/Koder.
- **Pelacakan Pemulihan CMI (*CMI Recovery*)** & **Denial Recovery Rate** per KSM dan per kategori pending VEDIKA.

---

## 6. Enam Studi Kasus Klinis-Koding Mendalam Khas UOBK RSD Sidawangi (*Before Undercoding vs After Ethical Optimization*)

> **Penafian Simulasi:** Seluruh angka nominal Rupiah dan contoh tarif grup pada 6 studi kasus berikut adalah **Ilustrasi Simulasi** konseptual untuk menggambarkan mekanika perubahan *Severity Level* INA-CBG dan *Complexity Level (PCCL)* iDRG; angka resmi tetap merujuk pada software E-Klaim Kemenkes & PMK 3/2023.

### Kasus 1 — Pneumonia Berat + Gagal Napas Akut + Sepsis + Ventilator Invasif ≥ 96 Jam (ICU)
- **Skenario Klinis**: Pasien dirawat di Ruang ICU selama 6 hari dengan Pneumonia berat, kondisi memburuk mengalami sepsis (skor SOFA meningkat, kultur darah *Klebsiella pneumoniae*, mendapat Meropenem 7 hari), gagal napas (AGD PaO2 49 mmHg, PaCO2 54 mmHg), serta terpasang ventilator invasif kontinu selama **104 jam**.
- **BEFORE (*Undercoding / Kesalahan Pencatatan*)**:
  - Resume Medis hanya menulis `Pneumonia (J18.9)`; DPJP lupa menuliskan *Sepsis* & *Gagal Napas* secara eksplisit; perawat/koder menginput kode ventilator `< 96 jam` (`96.71`) karena tidak menghitung total jam kontinu ICU.
  - *Dampak INA-CBG*: Masuk kelompok medis/prosedur ringan dengan **Severity Level I** (*[Ilustrasi Simulasi]*: estimasi klaim dasar rendah, jauh di bawah biaya riil ICU 6 hari).
  - *Dampak iDRG*: Kode `J18.9` tanpa CC/MCC valid -> **CL 0 (*No CC*)** pada MDC 04.
- **AFTER (*Ethical Optimization Berbasis Bukti Sah*)**:
  - *Eliminator Unspecified* + *LIS Link*: `J18.9` diperbaiki DPJP menjadi Pneumonia spesifik bakteri (`J15.0`).
  - *Live CDI Radar* + *BA Kesepakatan Sepsis & Gagal Napas*: Bukti kultur darah + Meropenem + qSOFA/SOFA mengukuhkan **Sepsis (`A41.5`)**; bukti AGD + ventilator mengukuhkan **Gagal Napas Akut (`J96.0`)**.
  - *Ventilator Hours Calculator*: Otomatis menghitung `104 jam ≥ 96 jam` -> memilih kode ICD-9-CM **`96.72`** (dan memicu grup *Pre-MDC / Ventilasi Jangka Panjang* pada iDRG/INA-CBG!).
  - *Dampak*: **INA-CBG naik ke Severity Level III** dan **iDRG naik ke CL 3/4 (*Severe/Catastrophic CC*)** atau klaster *Ventilation ≥ 96h* (*[Ilustrasi Simulasi]*: potensi pemulihan gap klaim menutupi penuh biaya riil ICU tanpa pelanggaran hukum!).

### Kasus 2 — TB/TB-MDR Klinik Pagoda + Efusi Pleura Masif + WSD (`34.04`) + Malnutrisi + Anemia Transfusi
- **Skenario Klinis**: Pasien TB-RO dirawat di Ruang Isolasi Tekanan Negatif; TCM GeneXpert Rifampisin Resisten terverifikasi di LIS; mengalami efusi pleura masif sehingga dipasang **WSD (`34.04`)**; skrining gizi + ADIME mencatat malnutrisi berat; Hb `6,7 g/dL` dan mendapat **transfusi PRC 3 kolf (`99.04`)**; menerima obat program **OAT BPaLM** *dropping* Kemenkes.
- **BEFORE (*Undercoding & Risiko Pending*)**:
  - Resume hanya menulis `TB Paru (A16.9)`, lupa mencantumkan status resistensi/konfirmasi, lupa menuliskan malnutrisi & anemia pasca-transfusi, serta kode `WSD` tidak disertai laporan tindakan; obat OAT sempat masuk harga normal di billing.
  - *Risiko*: Klaim **PENDING** (tidak ada ID SITB / laporan WSD) dan berisiko temuan audit *double counting* OAT; hanya terhitung **Severity I / CL 0**.
- **AFTER (*Ethical Optimization*)**:
  - Wajib input **ID Register SITB** + konfirmasi bakteriologis (`A15.x` + kode resistensi obat TB-RO).
  - Bukti sitologi pleura negatif ganas -> dikode sah sebagai **Pleuritis TB (`A15.6`)** atau **`J90`** + tindakan **`34.04`** (dengan Laporan Pemasangan WSD ber-TTE DPJP).
  - Bukti **Asuhan Gizi ADIME** mengukuhkan diagnosis sekunder **Malnutrisi** (`E41`/`E43`, bukan `R64` sembarangan) + bukti **transfusi PRC BDRS (`99.04`)** dan profil lab mengukuhkan kode anemia spesifik — yaitu **`D63.8*`** (*Anemia in other chronic diseases classified elsewhere*, berpasangan *dagger-asterisk* dengan `A15.x†` TB), **`D50.x`** (defisiensi besi), atau **`D62`** (pasca-perdarahan akut bila disertai hemoptisis masif) — menghindari `D64.9` (*unspecified*) sesuai Pilar 1 dan lulus BA Kesepakatan!
  - Harga OAT dropping otomatis diset **Rp 0** di `tarif_rs`.
  - *Dampak*: Klaim **lulus Clean Claim 100%**, naik ke **INA-CBG Severity II–III** & **iDRG MDC 04 Surgical/Procedure Cluster CL 2–3** (*[Ilustrasi Simulasi]*: menutup biaya ruang isolasi tekanan negatif & BHP WSD).

### Kasus 3 — PPOK Eksaserbasi Akut + Infeksi Saluran Napas Bawah + Hiperkapnia / HFNC (`93.96`) vs NIV (`93.90`)
- **Skenario Klinis**: Pasien PPOK datang dengan sesak berat dan batuk purulen (infiltrat paru pada foto toraks); hasil AGD menunjukkan asidosis respiratorik hiperkapnia (`PaCO2 62 mmHg`, `pH 7,28`); dirawat di HCU dengan dukungan **HFNC (`93.96`)** atau bila gagal napas berlanjut memerlukan **NIV/BiPAP (`93.90`)** (tanpa intubasi ventilator).
- **BEFORE (*Dispute Risiko & Undercoding*)**:
  - Koder menginput dua kode terpisah (`J44.1` PPOK eksaserbasi dan `J18.9` Pneumonia) yang memicu koreksi/dispute BA Kesepakatan, serta tidak memasukkan diagnosis gagal napas karena mengira "tidak pakai ventilator tidak boleh dikoding".
- **AFTER (*Ethical Optimization*)**:
  - *ICS Combination Rule*: Sistem otomatis mengarahkan kode kombinasi **`J44.0`** (*COPD with acute lower respiratory infection*) sesuai BA Kesepakatan Kemenkes–BPJS (mencegah *pending dispute*).
  - *BA Kesepakatan Gagal Napas Tanpa Ventilator*: Bukti AGD hiperkapnia + *flowsheet* observasi HCU + pembedaan akurat prosedur **HFNC (`93.96` — *Other oxygen enrichment*)** vs **NIV/CPAP/BiPAP (`93.90` — *Non-invasive mechanical ventilation*)** memvalidasi sahnya **Gagal Napas (`J96.0`/`J96.1`)** sebagai diagnosis sekunder.
  - *Dampak*: Lolos VEDIKA tanpa *dispute* kode ganda dan naik dari **Severity I -> Severity II/III** (INA-CBG) / **CL 2–3** (iDRG).

### Kasus 4 — Kanker Paru + Bronkoskopi Biopsi (`33.24`) + Efusi Pleura Ganas (`C78.2`) + Kemoterapi / *Special Drugs*
- **Skenario Klinis**: Pasien suspek massa paru menjalani **Bronkoskopi Fleksibel + Biopsi Endoskopik (`33.24`)** dan torakosentesis (`34.91`); hasil **Patologi Anatomi (PA)** membuktikan adenokarsinoma paru (`C34.x`) dan **sitologi cairan pleura positif sel ganas (`C78.2`)**; pasien mendapat terapi target/kemoterapi yang termasuk dalam daftar *Special Drugs*.
- **BEFORE**:
  - Kode masih berupa suspek/massa paru (`R91`) tanpa menunggu/menautkan hasil PA saat klaim diajukan; hanya dikode bronkoskopi diagnostik (`33.22`), efusi pleura dikode `J90`, dan obat khusus tidak diajukan di Stage 2.
- **AFTER**:
  - *Pre-Claim PA Gate* memastikan bukti PA positif ganas tertaut sehingga **`C78.2`** sah lolos BA Kesepakatan (dan beralih ke **MDC 34 Neoplasma** pada iDRG serta grup keganasan paru pada INA-CBG!).
  - Prosedur tercatat akurat **`33.24`** (*Closed endoscopic biopsy of bronchus*) + **`34.91`**.
  - Stage 2 Engine mendeteksi obat Fornas masuk daftar **Special CMG (`Special Drugs`) / `topup_codes` iDRG** -> menghasilkan *top-up payment* sah (*[Ilustrasi Simulasi]*: mencegah kerugian puluhan juta Rupiah atas obat kanker/biologis).

### Kasus 5 — Rawat Jalan Paru / Kontrol Kronis (`Z09`/`Z51`) + Bronkoskopi Day-Care / CT-Thorax
- **Skenario Klinis**: Pasien PPOK/Pasca-TB/Kanker paru datang kontrol rawat jalan terjadwal dengan tindakan penunjang **Spirometri**, **CT-Scan Thorax kontras**, atau **Bronkoskopi Day-Care (`33.22`)**.
- **BEFORE**:
  - Dokter/Koder RJ menulis penyakit kronis sebagai Diagnosis Utama pada kunjungan kontrol rutin atau lupa menginput kode prosedur penunjang signifikan di blok ICD-9-CM.
- **AFTER**:
  - *Sequencing Optimizer* menegakkan aturan BA Kesepakatan Kontrol: **`Z09`** (*Follow-up*) atau **`Z51`** sebagai Diagnosis Utama dan diagnosis dasar sebagai Sekunder; tindakan bronkoskopi/CT kontras memicu grup **Rawat Jalan Signifikan (Tipe `3` pada INA-CBG)** dan pada **iDRG Digit-6 `2` (Rawat Jalan)** terpetakan presisi ke klaster prosedur/penunjang signifikan (**MDC 04 RJ / MDC 90**).

### Kasus 6 — Kasus Non-Paru RSD Sidawangi: Fraktur Terbuka Femur + Implan Orthopedi (*Special Prosthesis*) / Apendisitis Perforasi + Sepsis
- **Skenario Klinis**: Pasien IGD kecelakaan lalu lintas (jaminan **First Payer Jasa Raharja** lalu *spillover* ke **BPJS Kesehatan**) mengalami fraktur femur terbuka yang membutuhkan operasi ORIF + pemasangan implan plate/screw/nail konsinyasi; atau kasus bedah Apendisitis Perforasi dengan komplikasi Sepsis pasca-bedah.
- **BEFORE**:
  - Lupa menginput kode **Special Prosthesis** di Stage 2, lupa melampirkan barcode UDI implan, atau pada kasus Apendisitis hanya mengode `K35.8` tanpa komplikasi perforasi/peritonitis (`K35.2`/`K35.3`) dan sepsis (`A41.x`).
- **AFTER**:
  - *Spillover Engine* menyinkronkan klaim **JR-Care -> SEP Suplesi BPJS**.
  - Scan barcode UDI di Laporan Operasi OK otomatis mengaitkan tagihan implan sekaligus memicu **Stage 2 *Special Prosthesis* / iDRG `topup_codes`**.
  - Kode perforasi + bukti kultur/antibiotik sepsis menggeser kasus bedah ke **Severity III (CMG bedah)** dan **iDRG Surgical CL 3–4**, menjaga keseimbangan biaya kamar operasi dan implan BLUD.

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Dokumen `10` menyatukan orkestrasi teknis, klinis, regulasi, dan finansial lintas seluruh dokumen penelitian `01`–`09`:

1. **Ke `01` (`01-regulasi-hukum-rme-pdp-akreditasi.md`)**: Seluruh aturan *Ethical Revenue Integrity* dan 4 syarat kumulatif bukti klinis wajib disinkronkan secara berkala oleh Komite Medik/Tim Pencegahan Fraud terhadap pembaruan **PMK 16/2019**, **PMK 26/2021**, **PMK 3/2023**, hasil uji coba **KMK 177/2026**, adendum terbaru **BA Kesepakatan Kemenkes–BPJS**, dan aturan **SEB 5 Lembaga 30 Juli 2026 ("No RME, No Claim")**.
2. **Ke `02` & `09` (`02-modul-klinis-rme` & `09-benchmark-ekspansi`)**: RME wajib menangkap data primer penentu grouper secara otomatis di *Point-of-Care* (kalkulator jam ventilator `96.71` vs `96.72`, flowsheet NIV `93.90` vs HFNC `93.96`, qSOFA/SOFA + antibiotik e-MAR, ADIME, sitologi PA `C78.2` vs `J90`, laterality, UDI implan/prosthesis di IBS/Cath Lab, dan Smart Resume bebas `J18.9`/`A16.9`/`D64.9`/`R57.9`), termasuk mendukung modul ekspansi seperti Kemoterapi (*Special Drugs*) dan Hemodialisa (`multiplicity`).
3. **Ke `03` & `08` (`03-modul-backoffice-blud-erp-casemix` & `08-smart-eclaim-kmkb-casemix-clinical-pathway`)**: Dokumen `10` memperdalam mesin grouper Stage 1–6 pada dokumen `08` dan memastikan pemetaan **16 komponen `tarif_rs`**, pengenolan obat dropping OAT TB-MDR (`Rp 0`), penguncian naik kelas VIP maks 75% Kls 1 & blokir PBI/Kls 3 (`03`), serta pemanfaatan dasbor *Winner/Loser DRG* dan *CMI Recovery* untuk proyeksi RBA dan penyusunan tarif BLUD.
4. **Ke `04` & `07` (`04-interoperabilitas-bridging` & `07-bridging-asuransi-jr-bpjstk-dinkes-payment`)**: `interop-hub` (`04`) menyediakan endpoint full-lifecycle E-Klaim v5.10+/v6.x (`idrg_diagnosa_set`, `idrg_grouper`, `idrg_to_inacbg_import`, `inacbg_grouper_stage1/2`, `claim_final`, *Shadow Preview*) serta status **100% SATUSEHAT parity**, sementara `07` menangani *auto-spillover* kasus kecelakaan Jasa Raharja (`JR-Care`) -> BPJSTK (`e-PLKK`) -> BPJS Kesehatan.
5. **Ke `05` (`05-arsitektur-teknis-tech-stack-detail.md`)**: Implementasi teknis mengacu pada skema PostgreSQL 18 `casemix.*` (`dual_grouping_snapshots`, `icd_im_catalog` dengan kolom `validcode`/`accpdx`/`multiplicity_rule`), pipeline event-driven `NATS JetStream 2.15.3` + `cel-go v0.31.0` + `OPA v1.23.1`, UI `React 19.3` *Dual-Pane Claim Optimization Workbench*, serta analitik leakage di `ClickHouse 26.8 LTS`.
6. **Ke `06` (`06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`)**: Seluruh eksekusi *Local Grouper Container* NCC E-Klaim wajib terisolasi di zona server internal (`VLAN-10` / `ns-eklaim-grouper`, mTLS + Cilium network policy, encryption key di `OpenBao v2.7.3`), AI Coding Assistant berjalan *on-premise* patuh DPIA **PP 33/2026** tanpa optimasi nilai klaim tanpa bukti (*anti-upcoding bias*), dan setiap aksi simulasi, query DPJP, serta perubahan kode ICD direkam dalam **Hash-Chained Immutable Audit Log (`audit.claim_optimization_ledger` + WORM S3)**.

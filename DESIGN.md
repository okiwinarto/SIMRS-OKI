# Clinical UI/UX Design System & Interface Specification (`DESIGN.md`) — SIMRS UOBK RSD Sidawangi Provinsi Jawa Barat

**Versi Dokumen:** `1.0.0-blueprint` *(Mengikat ADR-011 — Disetujui 12 Desember 2026)*  
**Target Aplikasi:** RME Desktop/Web SPA (`React 19.3` + `Tailwind CSS 4.3.5`), Portal Pasien & APM Kiosk (`Next.js 16.5 LTS`), serta Aplikasi Bedside Perawat/Visite (`Flutter 3.50.x`)  
**Basis Standar:** WCAG 2.2 Level AA, HIMSS EMRAM Stage 7 Usability, STARKES SKP 1–6, dan Aturan Anti-AI-Slop & Anti-Alert-Fatigue (`docs/research/02`, `05`, `10`, `PRD.md`, `FRD.md`)

---

## 1. Filosofi Desain: *Clinical Precision Editorial + Night-Shift Adaptive*

Antarmuka SIMRS UOBK RSD Sidawangi bukan portal pemasaran, melainkan **instrumen kerja misi-kritis 24/7** (*Operate-Mode Clinical Craft*) di ruang IGD, ICU, Klinik Pagoda TB-RO, Depo Farmasi, Ruang Operasi, dan Ruang Casemix. Kesalahan visual—seperti kontras rendah, pergeseran tata letak saat notifikasi muncul, tombol terlalu kecil untuk jari bersarung tangan, atau warna alarm yang tidak konsisten—berpotensi membahayakan nyawa pasien.

### 1.1 Empat Prinsip Tata Letak & Anti-AI-Slop Mutlak
1. **Nol Estetika Klise AI (*Zero AI-Slop*):**
   * **DILARANG keras** menggunakan gradien neon ungu–cyan, kartu berkilau (*heavy glow/drop-shadow* dekoratif), efek kaca buram berlebihan (*glassmorphism* yang menurunkan keterbacaan teks medis), atau ikon/emoji hiasan (seperti sparkle) di antarmuka klinis.
   * Estetika dibangun dari **hierarki tipografi tajam, garis pembatas tipis 1px terstruktur (*hairline grid*), ruang bernapas yang presisi, dan kontras warna semantik yang jujur**.
2. **Kepadatan Terkendali & *Zero Layout Shift*:**
   * Dokter dan perawat membutuhkan kepadatan informasi tinggi di *ICU Flowsheet* dan *Dual-Pane Casemix Workbench*, namun tetap lapang di formulir SOAP dan APM Kiosk.
   * Elemen dinamis (*Clinical Evidence Chips*, banner status *Offline*) menempati slot tetap atau *drawer* terdedikasi sehingga **tidak pernah menggeser tombol tanda tangan atau input dosis secara tiba-tiba** saat pengguna hendak mengklik.
3. **Konsistensi Semantik Lintas Modul (1 Warna = 1 Makna Keselamatan):**
   * Merah semantik selalu bermakna *Bahaya Kritis / Alergi / Hard-Stop / Breach*; Kuning selalu bermakna *Risiko Jatuh / Peringatan Soft-Stop / Caution*; Deep Pulmonary Teal selalu menjadi identitas primer aksi utama RSD Sidawangi. Warna tidak pernah dipakai sekadar hiasan.
4. ***Night-Shift Native* Sejak Hari ke-1 (ADR-011):**
   * Ruang jaga IGD, ICU, VK, dan Depo 24 jam pada malam hari memiliki pencahayaan redup. Mode **Night-Shift Adaptive (`#0F172A`)** bukan sekadar inversi warna otomatis, melainkan palet dark-dim terkalibrasi yang menghilangkan silau putih (*halation*) sambil menjaga keterbacaan penuh **WCAG 2.2 AA**.

---

## 2. Sistem Warna Semantik Terverifikasi (WCAG 2.2 AA)

### 2.1 Palet Permukaan, Teks & Aksen Identitas Sidawangi

| Token Peran | *Daylight Mode* (Poliklinik/Pagi-Sore) | *Night-Shift Adaptive* (IGD/ICU/Jaga Malam) | Rasio Kontras & Penggunaan |
| :--- | :--- | :--- | :--- |
| **Canvas Latar Utama** | `#F8FAFC` *(Cool Slate Ivory)* | `#0F172A` *(Deep Clinical Slate)* | Latar belakang utama ruang kerja bebas silau murni `#FFFFFF`/`#000000`. |
| **Permukaan Kartu / Panel** | `#FFFFFF` *(Pure Clinical Paper)* | `#1E293B` *(Elevated Slate)* | Area penulisan SOAP, tabel CPPT, panel workbench. |
| **Permukaan Sekunder / Rail** | `#F1F5F9` *(Soft Slate)* | `#162032` *(Subtle Rail)* | Sidebar navigasi, header tabel, panel riwayat longitudinal. |
| **Garis Pembatas (*Hairline*)** | `#CBD5E1` / `#E2E8F0` | `#334155` / `#1E293B` | Pemisah sel flowsheet ICU, kolom 3-panel, & batas input. |
| **Teks Primer (*Primary Ink*)** | `#0F172A` *(Slate 900)* | `#F1F5F9` *(Slate 100)* | Kontras $> 13:1$ — isi SOAP, angka lab, nama pasien, dosis. |
| **Teks Sekunder / Label** | `#475569` *(Slate 600)* | `#94A3B8` *(Slate 400)* | Kontras $> 5,5:1$ — label field, timestamp, metadata non-kritis. |
| **Aksen Primer Sidawangi** | **`#0F766E`** *(Deep Pulmonary Teal)* | **`#14B8A6`** / **`#2DD4BF`** *(Teal Adaptive)* | Tombol aksi utama (*Simpan, Sign TTE, Kirim Order*), fokus keyboard, tab aktif. |
| **Hover / Active Teal** | `#115E59` *(Dark Teal 800)* | `#5EEAD4` *(Light Teal 300)* | Interaksi hover/tekan tombol utama. |
| **Tint / Highlight Halus** | `#F0FDFA` *(Teal 50)* | `#134E4A` *(Teal 900 / 35%)* | Sorotan baris aktif pada tabel antrean & evidence chips terpilih. |

### 2.2 Palet Semantik Keselamatan Pasien, Triase, EWS & KMKB

| Domain Semantik | Status / Level | Hex *Daylight* (Teks / Latar Tint) | Hex *Night-Shift* (Teks / Border) | Penggunaan Ketat |
| :--- | :--- | :--- | :--- | :--- |
| **Triase ESI & EWS (NEWS2/PEWS/MEOWS)** | **ESI 1 / Skor $\ge 7$ / Kritis** | `#991B1B` di `#FEE2E2` (Aksen `#DC2626`) | `#FCA5A5` di `#450A0A` (Border `#EF4444`) | Resusitasi, Code Blue, Critical Value Lab, QTcF $> 500\text{ ms}$, Alergi Anafilaksis, Hard-Stop BCMA. |
| | **ESI 2 / Kuning Tinggi (`5–6` / `3` tunggal)** | `#9A3412` di `#FFEDD5` (Aksen `#EA580C`) | `#FDBA74` di `#431407` (Border `#F97316`) | Gawat risiko tinggi, Soft-Stop CDSS mayor, Alert LTFU TB-RO H+7, Tekanan negatif gagal. |
| | **ESI 3 / Kuning Rendah (`1–4`)** | `#854D0E` di `#FEF9C3` (Aksen `#CA8A04`) | `#FDE047` di `#422006` (Border `#EAB308`) | Urgent, Risiko Jatuh Tinggi (Gelang Kuning SKP 6), Varian CP, Tunda verifikasi. |
| | **ESI 4 / Normal Stabil (`0`)** | `#166534` di `#DCFCE7` (Aksen `#16A34A`) | `#86EFAC` di `#052E16` (Border `#22C55E`) | Stabil, Kepatuhan penuh, Clean Claim Ready, Kamar Isolasi Aman ($-5$ s.d. $-15\text{ Pa}$). |
| | **ESI 5 / Informasi Pasif** | `#1E40AF` di `#DBEAFE` (Aksen `#2563EB`) | `#93C5FD` di `#172554` (Border `#3B82F6`) | *Tier 3 Informational*, *Evidence Chips* non-blocking, reservasi bed. |
| **Gelang Risiko Khusus (SKP)** | **DNR (*Do Not Resuscitate*)** | `#5B21B6` di `#EDE9FE` (Aksen `#6D28D9`) | `#C4B5FD` di `#2E1065` (Border `#8B5CF6`) | Hanya dipakai sebagai penanda semantik status DNR sah di banner/gelang (bukan warna hiasan!). |
| | **Airborne Precaution (TB/TB-RO)** | Pola strip miring Kuning–Merah (`#B45309` / `#DC2626`) | Strip `#F59E0B` / `#EF4444` | Penanda wajib pasien suspek/konfirmasi TB aktif & TB-RO di seluruh modul. |
| **Traffic Light KMKB (*Cost-vs-Tariff*)** | **Aman ($< 75\%$)** | `#15803D` *(Emerald)* | `#4ADE80` | Biaya riil di bawah 75% estimasi plafon DRG. |
| | **Waspada ($75\text{--}89\%$)** | `#A16207` *(Amber)* | `#FACC15` | Mendekati batas tarif; tinjau efisiensi penunjang. |
| | **Kritis ($90\text{--}100\%$)** | `#C2410C` *(Orange)* | `#FB923C` | Mencapai ambang plafon; butuh evaluasi Utilization Review. |
| | **Defisit ($> 100\%$)** | `#B91C1C` *(Crimson)* | `#F87171` | Melampaui estimasi plafon; audit kendali biaya & kelayakan Special CMG. |

---

## 3. Sistem Tipografi Klinis & Aturan *Tall Man Lettering*

### 3.1 Pasangan Huruf (*Font Stack*)
* **UI & Narasi Klinis (`--font-sans`):** `'Plus Jakarta Sans', 'Inter', system-ui, -apple-system, sans-serif` — dipilih karena keterbacaan prima pada huruf Bahasa Indonesia, bukaan karakter jelas (*open apertures*), serta pembedaan tegas antara `I` (kapital i), `l` (L kecil), dan `1` (angka satu) maupun `O` dan `0`.
* **Angka Klinis, Kode & Keuangan (`--font-mono`):** `'JetBrains Mono', ui-monospace, SFMono-Regular, monospace` dengan **`font-variant-numeric: tabular-nums lining-nums`** wajib aktif untuk:
  * Nilai TTV, AGD (`PaO2 54.2`, `pH 7.28`), EKG `QTcF (488 ms)`, eGFR, Z-Score.
  * Dosis obat (`mg`, `mcg/kgBB/mnt`, `mEq`) agar koma desimal tidak tersamar!
  * Nomor identitas (`NoRM`, `NIK`, `IHS`, `No. SEP`), kode (`ICD-10-IM`, `ICD-9-CM-IM`, `iDRG 7-digit`), dan nominal Rupiah (`Rp 14.250.000`).

### 3.2 Skala Tipografi & *Tall Man Lettering* LASA
* **Skala Ukuran Minimum (Menjaga Keterbacaan di Monitor RS & Tablet):**
  * `Patient Name Banner`: `18px` (`1.125rem`), Weight `700`.
  * `Section Heading`: `15px–16px` (`0.9375rem–1rem`), Weight `700`.
  * `Clinical Body / SOAP / Tabel`: `14px` (`0.875rem`), Line-height `1.5` (**batas minimum mutlak untuk teks klinis** — dilarang memakai `< 12px` pada data vital/obat!).
  * `Metadata / Timestamp / Evidence Chip`: `12px` (`0.75rem`), Weight `600` (minimum absolut untuk teks UI).
  * `APM Kiosk Lanjut Usia`: Minimal `18px` body, `24px–32px` nomor antrean/tombol utama.
* **Aturan Render Obat LASA (*Tall Man Lettering* Wajib):**
  * Semua komponen CPOE, Telaah Apoteker, Etiket ZPL, dan BCMA wajib merender bagian huruf kapital penanda perbedaan pada daftar obat LASA dengan `font-weight: 700` dan latar sorot kuning lembut:
    * `DOPamine` vs `DOBUTamine`
    * `epINEPHrine` vs `ePHEDrine`
    * `ceFAZolin` vs `cefTAZidime` vs `cefTRIAXone`
    * `hydrOXYzine` vs `hydrALAzine`
    * `vinBLAStine` vs `vinCRIStine`

---

## 4. Arsitektur Tata Letak & Navigasi *Keyboard-First*

### 4.1 Kerangka Utama Aplikasi RME Desktop (`1280px` s.d. `1920px+`)
```text
+---------------------------------------------------------------------------------------------------+
| [LOGO SIDAWANGI] [Pencarian Ctrl+K]              [Unit: Poli Paru / IGD]  [Mode: Daylight/Night] [NFC]|
+---------------------------------------------------------------------------------------------------+
| PATIENT CONTEXT BANNER LOCK (Sticky 64px — Konteks Terkunci pada 1 Pasien per Tab)                |
| Ny. SITI AMINAH (P) | 48 Thn 3 Bln (14-08-1978) | RM: 00-45-19-82 | JKN Kls 1 | Ruang: Isolasi-02 |
| [MERAH: ALERGI PENISILIN (Anafilaksis)] [STRIP: TB-RO BPaLM] [KUNING: JATUH (Morse 50)] [i-Care]  |
+----+-------------------------------------------+-------------------------------+------------------+
|    | PANEL KIRI (25% — min 280px)              | PANEL TENGAH (50% — Kerja)    | PANEL KANAN (25%)|
| N  | - Problem List & Alergi                   | [Tab: SOAP | CPPT | Lab | PACS| [Order Cart]     |
| A  | - Obat Aktif (OAT/BPaLM/Kardio)           |  | Spirometri | Askep | Resume]| + CPOE / Lab /Rad|
| V  | - Timeline Kunjungan (Klik = Preview)     |  Asesmen Perawat (Auto-Show)  | + 3-Tier CDSS    |
|    | - Grafik Tren TTV/NEWS2/QTcF/Hb           |  Form Spesialisasi Dinamis    | + Evidence Chips |
| R  | - Akses Cepat Orthanc DICOM / SITB        |  (Keyboard Tab / Auto-Save)   |   (Non-Leading!) |
| A  |                                           |                               |                  |
| I  |                                           |  [Simpan Draf] [Sign TTE/NFC] | [Kirim Order]    |
| L  |                                           |                               |                  |
+----+-------------------------------------------+-------------------------------+------------------+
```

### 4.2 Pintasan Keyboard Klinis (*Keyboard-First Navigation*)
* `Ctrl + K` / `Cmd + K`: Membuka *Command Palette* cepat (cari pasien via NoRM/NIK, lompat ke modul, cari kode SNOMED/ICD/KFA).
* `Alt + 1..6`: Berpindah tab internal pasien (`SOAP/CPPT`, `e-Resep`, `Lab & Mikro`, `PACS Viewer`, `Pulmonologi/Pagoda`, `Smart Resume`).
* `Alt + S`: Simpan draf lokal + sinkron server.
* `Ctrl + Enter`: Fokus ke gerbang verifikasi & tanda tangan TTE / NFC Tap.
* `Alt + N`: Toggle instan antara **Daylight Mode** $\leftrightarrow$ **Night-Shift Mode (`#0F172A`)**.
* Seluruh elemen interaktif wajib memiliki ring fokus terlihat jelas (`outline: 2px solid var(--color-focus-ring); outline-offset: 2px;`) sesuai **WCAG 2.2 AA (Focus Appearance)**.

---

## 5. Spesifikasi Wireframe & Interaksi 7 Komponen Kunci

### 5.1 *Patient Context Banner Lock* & Penjaga Silang Tab (`HTTP 409`)
* **Tujuan:** Menghilangkan 100% insiden dokter/perawat menulis catatan atau e-Resep pada pasien yang salah akibat membuka beberapa tab peramban sekaligus.
* **Mekanisme UI & Teknis:**
  * Setiap tab browser mengikat `tab_patient_uuid` ke `sessionStorage` dan menyertakannya pada setiap request API sebagai header **`X-Context-Patient-Id`**.
  * Jika terjadi ketidakcocokan antara sesi tab dengan payload mutasi atau sesi auth di *shared workstation*, server menolak dengan **`HTTP 409 Conflict`**, dan UI menampilkan modal peringatan netral:
    *"Konteks pasien pada tab ini berbeda dengan sesi aktif terbaru (Ny. Siti Aminah vs Tn. Ahmad). Muat ulang konteks tab sebelum menandatangani order."*
  * Banner tetap menempel (`position: sticky; top: 0; z-index: 40;`) dengan kontras tinggi pada badge **Alergi (Merah)**, **Airborne TB-RO (Strip Kuning-Merah)**, **Risiko Jatuh (Kuning)**, dan **DNR (Ungu)**.

### 5.2 Panel *Clinical Evidence Chips* (Tier-3 Non-Blocking) & *Zero Financial Prompting*
```text
+---------------------------------------------------------------+
| FAKTA KLINIS TERTAUT (Sumber Primer RME — Verifikasi Klinis)  |
|---------------------------------------------------------------|
| [i] AGD (12/12 08:15) + O2 HFNC                               |
|     PaO2: 54 mmHg | PaCO2: 52 mmHg | pH: 7.29                 |
|     Belum terangkum di Problem List / Diagnosis Kerja.        |
|     [+ Tambah ke Diagnosis]  [Bukan Diag. Klinis]  [Nanti]    |
|---------------------------------------------------------------|
| [i] Ventilator Invasif ICU Flowsheet                          |
|     Durasi Kontinu Berjalan: 98 jam 15 mnt (Mulai 08/12 06:00)|
|     Memenuhi kriteria durasi >= 96 jam (log terlampir).       |
|     [+ Verifikasi Log Prosedur]                               |
+---------------------------------------------------------------+
```
* **Aturan Ketat UI:**
  1. Panel ini **tidak pernah memunculkan pop-up modal** di tengah ketikan dokter saat visite (*Tier 3 Informational*).
  2. **DILARANG keras** menampilkan kalimat seperti *"Potensi naik klaim +Rp X"* atau *"Ubah ke kode J96.0 agar Severity naik"* (**Red Line #15**).
  3. Mengklik `[Bukan Diag. Klinis]` membuka kolom 1-klik alasan singkat (misal *"Hipoksemia transien pasca-suction"*) dan menyembunyikan chip tersebut untuk episode aktif.

### 5.3 *Dual-Pane Claim Optimization Workbench* (Koder & TKMKB — `READ_ONLY_CLAIM_EVIDENCE`)
```text
+---------------------------------------------------------------------------------------------------+
| WORKBENCH OPTIMALISASI KLAIM (Pasien: Tn. Budi Santoso | Rawat Inap Hari ke-5 | DPJP: dr. Rina, Sp.P)|
| Gate: [✔ SLA RME] [✔ TTE DPJP] [✔ 100% SATUSEHAT] [✔ ID SITB] [✔ BA Kesepakatan] [✔ 4-Pillar Check] |
+-------------------------------+-----------------------------------+-------------------------------+
| PANEL 1: INSPEKTOR BUKTI RME  | PANEL 2: MATRIKS DUAL-GROUPER     | PANEL 3: GAP & PRE-CLAIM GATE |
| (Read-Only Evidence Anchor)   | INA-CBG (PMK 3/23) vs iDRG (177/26| What-If Simulator (Non-Final) |
|-------------------------------|-----------------------------------|-------------------------------|
| [✔] Indikator Klinis:         | == INA-CBG (Regional 1 Kls B) ==  | Status: PREVIEW H+5           |
|  CPPT 08/12: Sesak berat, RR32| Kode: J-4-10-III (Severity III)   | [ Simulasi What-If ] (Sandbox)|
| [✔] Penunjang Objektif:       | Special CMG: DD (Special Drugs)   |                               |
|  • AGD 08/12: pH 7.26 PaO2 52 |                                   | Radar Gap & Cek Aturan BA:    |
|  • Kultur: K. pneumoniae      | == iDRG (7-Digit + PCCL) ==       | [!] PDx masih J18.9 pdhl ada  |
|  • PA Pleura: Negatif ganas   | Kode: 04-12-1-1-3 (CL 3 Severe)   |     kultur K. pneumoniae!     |
| [✔] Konsumsi Sumber Daya:     |  MDC 04 | DC 12 | Split 1 | RI 1  |     -> [Kirim Kueri Netral]   |
|  • ICU Vent: 102 jam (96.72)  | Validasi: [validcode=1][accpdx=Y] | [✔] Vent >=96j (96.72) terikat|
|  • Antibiotik e-MAR: Meropenem| PCCL Score: 3 (2 MCC aktif)       | [✔] WSD 34.04 + foto kontrol  |
| [✔] Attestation DPJP:         | Multiplicity: 33.24 (+1)          | [✔] OAT Dropping = Rp 0       |
|  • Smart Resume TTE BSrE      | Top-Up (#): #DRUG04               |-------------------------------|
| SHA-256: 8f3a...91c4 [Audit]  | [Import iDRG -> INA-CBG]          | [Bundel PDF/A-3] [Claim Final]|
+-------------------------------+-----------------------------------+-------------------------------+
```
* **Aturan Interaksi Workbench:**
  * Koder/TKMKB memiliki role **`READ_ONLY_CLAIM_EVIDENCE`**: mengklik item di Panel 1 membuka pratinjau dokumen asli tanpa tombol edit CPPT.
  * Mode *"Simulasi What-If"* di Panel 3 diberi bingkai garis putus-putus berlabel `SIMULASI — BUKAN PAYLOAD RESMI` agar koder tidak pernah tertukar antara simulasi dan data yang telah terverifikasi 4 bukti kumulatif.
  * Tombol `[Claim Final]` terkunci (*disabled*) sampai seluruh 5 lapis pada *Gate Header* berstatus centang hijau (`✔`).

### 5.4 *Smart Resume Medis < 2 Menit* (*Causal Linkage* + *Unspecified-Code Guard*)
```text
+---------------------------------------------------------------------------------------------------+
| SMART RESUME MEDIS PULANG (Estimasi Waktu Selesai: ~90 dtk | Pra-terisi: 88% dari RME)            |
+---------------------------------------------------------------------------------------------------+
| 1. RINGKASAN KLINIS OTOMATIS (Dapat diedit ringan; teks asli penunjang terkunci chip bukti)       |
|    Masuk 07/12 dg sesak berat [IGD Triase ESI-1]. AGD [pH 7.26/PaO2 52], Kultur [K. pneumoniae],   |
|    mendapat Ventilator Invasif [102 jam -> 96.72] & Terapi [Meropenem, Diet TKTP ADIME].          |
|---------------------------------------------------------------------------------------------------+
| 2. STRUCTURED CAUSAL LINKAGE (Klik/Seret Tautan Sebab-Akibat -> Otomatis Susun Urutan MB1–MB5)    |
|    [PDx] Pneumonia K. pneumoniae (J15.0) ──(menyebabkan)──> [SDx1] Gagal Napas Akut (J96.0)       |
|                                                         └──> [Proc] Vent Invasif >=96j (96.72)    |
|    [Komorbid Independen] DM Tipe 2 (E11.9)   [Laterality Prosedur WSD: Kanan]                     |
|---------------------------------------------------------------------------------------------------+
| 3. UNSPECIFIED-CODE GUARD (Penjaga Spesifisitas Sebelum TTE)                                      |
|    [!] Terdeteksi kode A16.9 pada riwayat lain — namun TCM GeneXpert (10/12) POSITIF MTB.         |
|        Ganti cepat: (•) A15.0 TB Paru Konfirmasi Bakteriologis   ( ) Pertahankan + Alasan Klinis  |
|---------------------------------------------------------------------------------------------------+
| 4. REKONSILIASI OBAT PULANG (3 item Lanjut, 1 item Ubah Dosis, 2 item Stop) [Tinjau Lengkap]      |
|                                              [Simpan Draf]   [Tap NFC / TTE BSrE & Terbitkan PDF] |
+---------------------------------------------------------------------------------------------------+
```

### 5.5 *Order Set Executable Clinical Pathway* (H1–HN)
* Tampilan papan langkah berorientasi hari perawatan (`Hari 1 | Hari 2 | Hari 3 ... Hari Target LOS`) di sisi kiri atau tab khusus Rawat Inap:
  * Item wajib CP tampil dengan kotak centang pra-pilih (`[✔] Order TCM / Foto Toraks / Skrining Gizi ADIME / Askep I.01011`) dan tombol **`[Eksekusi Paket Hari Ini]`** untuk mengirim serentak ke CPOE, LIS, RIS, dan e-Askep dalam 1 tanda tangan.
  * Bila dokter membatalkan item wajib atau menambah item di luar CP, muncul modal ringkas 1-klik **Catat Varian CP** (*Kondisi Klinis Pasien / Keputusan Medis / Keterlambatan Penunjang*) tanpa menghalangi penyimpanan order.

### 5.6 Aplikasi Tablet Flutter *Bedside BCMA* (`>= 44px` Touch Targets)
```text
+-----------------------------------------------+
| [Offline Sync: OK]  BCMA BEDSIDE  [Night-Mode]|
| Ruang: Melati-04 Bed 2 | Perawat: Ns. Dewi    |
+-----------------------------------------------+
| LANGKAH 1: PINDAI GELANG PASIEN (SKP 1)       |
| [Kamera/Scanner Aktif] -> Terkunci:           |
| Ny. Siti Aminah (48th) | RM 00451982          |
| [ALERGI: PENISILIN] [RISIKO JATUH TINGGI]     |
+-----------------------------------------------+
| JADWAL OBAT JAM 12:00 (2 Item Menunggu)       |
|                                               |
| 1. Bedaquiline 100 mg (2 tab PO)              |
|    Batch: BDQ-2611 | ED: 10-2028              |
|    [   PINDAI BARCODE OBAT (48px+)   ]        |
|                                               |
| 2. [HIGH-ALERT] Insulin Regular 6 Unit SC     |
|    LASA: HumuLIN R  | GDS 11:30 = 245 mg/dL   |
|    [ PINDAI OBAT + DOUBLE CHECK (52px) ]      |
+-----------------------------------------------+
| [ Catat TTV / EWS ]       [ Obat Batal/Retur ]|
+-----------------------------------------------+
```
* **Ergonomi Sarung Tangan Medis (*Glove-Friendly UX*):** Seluruh tombol interaktif di tablet Flutter minimal berukuran **`48px × 48px`** (batas minimum absolut **`44px × 44px`** dengan jarak antar-tombol $\ge 8\text{px}$ untuk mencegah salah tekan).
* **Validasi Visual & Auditorik Instan:** Scan cocok memunculkan banner hijau solid + bunyi beep pendek halus; salah pasien/obat/waktu menampilkan layar penuh merah kontras tinggi (`#991B1B`) + getar + suara peringatan yang hanya tertutup saat tombol *"Batalkan & Scan Ulang"* ditekan.

### 5.7 APM Kiosk (FRISTA), Klinik Pagoda VOT Gallery & Portal Pasien
* **APM Kiosk (`Next.js 16.5 LTS`):** Tata letak resolusi tinggi kontras maksimal untuk pasien umum & lansia; tombol sentuh minimal `64px × 120px`; bingkai kamera **FRISTA** berbentuk oval terpandu panduan suara Bahasa Indonesia/Sunda ringan (*"Tatap kamera, lepaskan masker sejenak di bilik steril"*); setelah wajah terverifikasi, cetak otomatis SEP & tiket antrean + pertanyaan cepat 3 poin skrining batuk (*Triage-at-Front-Door*).
* **Klinik Pagoda *VOT Batch Video Gallery*:** Tampilan grid 3×3 kartu video pasien TB-RO harian berdurasi 15–30 detik; setiap kartu menampilkan nama pasien, regimen (`BPaLM Hari ke-42`), timestamp unggah, pemutar cepat `1.5x`, serta tombol besar `✔ Valid Ditelan` / `↺ Minta Ulang` / `☎ Panggil PMO`.
* **Portal Pasien Web/PWA:** Halaman bersih dengan ringkasan *"Perlu Perhatian Anda"* (jadwal kontrol, pengingat minum OAT hari ini, status hasil lab rilis, unggah PGHD pra-kontrol, dan unduh Resume Medis ber-QR).

---

## 6. Pola Autentikasi Lapangan & Sesi Klinis Aman (`ADR-011`)

1. ***Tap-and-Go* Smartcard NFC / FIDO2 Passkey:** Di stasiun kerja perawat bersama (*shared nurse station*) IGD, Bangsal, dan Depo Farmasi, petugas menempelkan kartu identitas **Smartcard NFC** atau kunci **FIDO2** ke pembaca lokal (`simrs-device-agent`) + PIN 6 digit / sidik jari untuk masuk ke sesi pribadi dalam $< 1,5$ detik.
2. **Kunci Layar Otomatis (*Idle Lock* 120–180 Detik):** Demi kepatuhan UU PDP & PP 33/2026, terminal klinis bersama otomatis mengaburkan layar RME menjadi *Lock Screen* setelah tidak ada aktivitas selama 120–180 detik; tap ulang kartu NFC mengembalikan tepat ke halaman kerja terakhir tanpa kehilangan draf input yang tersimpan di cache lokal.
3. **Alur *Step-Up Authentication*:** Aksi berisiko tinggi (tanda tangan TTE BSrE Resume/e-Resep Narkotika, aktivasi **Break-the-Glass**, atau koreksi Void kasir) meminta otentikasi ulang FIDO2/Passphrase BSrE langsung di modal tanpa mengeluarkan pengguna dari halaman kerja.

---

## 7. Design Tokens Siap Pakai (CSS Custom Properties & Tailwind CSS `v4.3.5`)

### 7.1 CSS Variables (`tokens.css` — *Daylight* & *Night-Shift Adaptive*)
```css
:root {
  /* Typography */
  --font-sans: 'Plus Jakarta Sans', 'Inter', system-ui, -apple-system, sans-serif;
  --font-mono: 'JetBrains Mono', ui-monospace, SFMono-Regular, monospace;

  /* Surfaces & Borders (Daylight Mode) */
  --bg-canvas: #F8FAFC;
  --bg-surface: #FFFFFF;
  --bg-rail: #F1F5F9;
  --bg-hover: #E2E8F0;
  --border-hairline: #CBD5E1;
  --border-subtle: #E2E8F0;

  /* Ink */
  --text-primary: #0F172A;
  --text-secondary: #475569;
  --text-muted: #64748B;
  --text-on-accent: #FFFFFF;

  /* Sidawangi Brand Accent: Deep Pulmonary Teal */
  --accent-primary: #0F766E;
  --accent-hover: #115E59;
  --accent-soft: #F0FDFA;
  --accent-border: #99F6E4;
  --focus-ring: #0F766E;

  /* Clinical Safety & Triage Semantic */
  --sev-critical-fg: #991B1B;
  --sev-critical-bg: #FEE2E2;
  --sev-critical-border: #DC2626;
  --sev-urgent-fg: #9A3412;
  --sev-urgent-bg: #FFEDD5;
  --sev-urgent-border: #EA580C;
  --sev-warning-fg: #854D0E;
  --sev-warning-bg: #FEF9C3;
  --sev-warning-border: #CA8A04;
  --sev-safe-fg: #166534;
  --sev-safe-bg: #DCFCE7;
  --sev-safe-border: #16A34A;
  --sev-info-fg: #1E40AF;
  --sev-info-bg: #DBEAFE;
  --sev-info-border: #2563EB;
  --dnr-fg: #5B21B6;
  --dnr-bg: #EDE9FE;
  --dnr-border: #6D28D9;

  /* Radii & Spacing */
  --radius-sm: 4px;
  --radius-md: 6px;
  --radius-lg: 8px;
  --touch-target-min: 44px;
}

[data-theme="night-shift"] {
  /* Surfaces & Borders (Night-Shift Dark-Dim #0F172A) */
  --bg-canvas: #0F172A;
  --bg-surface: #1E293B;
  --bg-rail: #162032;
  --bg-hover: #334155;
  --border-hairline: #334155;
  --border-subtle: #1E293B;

  /* Ink */
  --text-primary: #F1F5F9;
  --text-secondary: #CBD5E1;
  --text-muted: #94A3B8;
  --text-on-accent: #042F2E;

  /* Deep Pulmonary Teal (High-Contrast Dark Mode) */
  --accent-primary: #2DD4BF;
  --accent-hover: #5EEAD4;
  --accent-soft: rgba(19, 78, 74, 0.35);
  --accent-border: #115E59;
  --focus-ring: #2DD4BF;

  /* Clinical Safety Semantic (Night-Shift Calibrated) */
  --sev-critical-fg: #FCA5A5;
  --sev-critical-bg: #450A0A;
  --sev-critical-border: #EF4444;
  --sev-urgent-fg: #FDBA74;
  --sev-urgent-bg: #431407;
  --sev-urgent-border: #F97316;
  --sev-warning-fg: #FDE047;
  --sev-warning-bg: #422006;
  --sev-warning-border: #EAB308;
  --sev-safe-fg: #86EFAC;
  --sev-safe-bg: #052E16;
  --sev-safe-border: #22C55E;
  --sev-info-fg: #93C5FD;
  --sev-info-bg: #172554;
  --sev-info-border: #3B82F6;
  --dnr-fg: #C4B5FD;
  --dnr-bg: #2E1065;
  --dnr-border: #8B5CF6;
}
```

### 7.2 Konfigurasi Tailwind CSS `v4.3.5` (`@theme` CSS-First Block)
```css
@import "tailwindcss";

@theme {
  --font-sans: "Plus Jakarta Sans", "Inter", system-ui, sans-serif;
  --font-mono: "JetBrains Mono", ui-monospace, monospace;

  --color-canvas: var(--bg-canvas);
  --color-surface: var(--bg-surface);
  --color-rail: var(--bg-rail);
  --color-hairline: var(--border-hairline);

  --color-ink: var(--text-primary);
  --color-ink-muted: var(--text-secondary);

  --color-pulmonary: var(--accent-primary);
  --color-pulmonary-hover: var(--accent-hover);
  --color-pulmonary-soft: var(--accent-soft);

  --color-esi-1: var(--sev-critical-border);
  --color-esi-2: var(--sev-urgent-border);
  --color-esi-3: var(--sev-warning-border);
  --color-esi-4: var(--sev-safe-border);
  --color-esi-5: var(--sev-info-border);
  --color-dnr: var(--dnr-border);

  --spacing-touch: 2.75rem; /* 44px minimum clinical touch target */
}

@layer utilities {
  .clinical-num {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums lining-nums;
  }
  .lasa-tallman {
    font-weight: 700;
    letter-spacing: 0.02em;
    background-color: var(--sev-warning-bg);
    color: var(--sev-warning-fg);
    padding: 0 2px;
    border-radius: 2px;
  }
}
```

# Master Strategi Pengujian, Akurasi Klaim, Keselamatan Klinis & Keamanan (`TEST-STRATEGY.md`)
## SIMRS Generasi Baru UOBK RSD Sidawangi Provinsi Jawa Barat

> **Versi Dokumen:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026  
> **Domain:** Quality Assurance, Deterministic Claim Accuracy (INA-CBG & iDRG), Clinical Safety, ETL Integrity & Security VAPT (`ADR-001` s.d. `ADR-012`)  
> **Basis Riset & Tata Kelola:** [05-arsitektur-teknis-tech-stack-detail.md](../research/05-arsitektur-teknis-tech-stack-detail.md), [06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md](../research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md), [10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](../research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md), [ADR-001-to-012-DECISION-LOG.md](../adr/ADR-001-to-012-DECISION-LOG.md)

---

## 1. Filosofi & Piramida Pengujian Multi-Stack (Desember 2026)

Pengujian SIMRS UOBK RSD Sidawangi memperlakukan dua kegagalan sebagai **cacat P0 (*release blocker mutlak*)**: (1) **kegagalan keselamatan pasien** (salah pasien, salah dosis/obat BCMA, kegagalan pencatatan IGD/ICU saat gangguan jaringan), dan (2) **ketidakpatuhan hukum / *fraud*** (kebocoran Data Pribadi Spesifik UU PDP, mutasi ilegal RME PMK 24/2022, maupun *upcoding bias* PMK 16/2019).

### Matriks Tooling & Gerbang CI/CD per Stack (`ADR-002`)

| Lapisan Pengujian | Teknologi & Versi Resmi (Des 2026) | Cakupan Pengujian Wajib | Kriteria Lulus Gerbang CI/Merge |
| :--- | :--- | :--- | :--- |
| **Backend Core & Interop (`Go 1.27.5`)** | `go test -race -cover`, **Testcontainers** (`PG 18 + TimescaleDB + Valkey 9.2 + NATS 2.15`), **`opa test` / `cel-go v0.31.0`** | Logika tarif/FEFO/EWS/QTcF, Optimistic/Pessimistic locking, trigger *append-only* RME, Transactional Outbox, **Golden Claims Suite** BA Kesepakatan & iDRG/INA-CBG. | 100% pass tanpa race condition; coverage ≥85% pada domain kritis (`clinical`, `pharmacy`, `billing`, `casemix`). |
| **Contract & API Governance** | **`buf breaking` (`buf CLI v1.75+`)**, OpenAPI `3.1` validator, FHIR R4 validator, korpus ASTM/HL7 v2 | Paritas skema gRPC internal, validasi skema FHIR R4 SATUSEHAT, korpus pesan alat GeneXpert/AGD/Hematologi & DICOM metadata. | 0 *breaking change*; 100% lulus validasi skema SATUSEHAT & E-Klaim JSON. |
| **Frontend Web (`React 19.3` & `Next.js 16.5`)** | **Vitest `v5.1.1`** + Testing Library, **Playwright `v1.66.0`**, `axe-core` WCAG 2.2 AA | Dynamic JSON Schema Form, *Patient Context Banner Lock* (`409 Conflict`), Night-Shift `#0F172A`, **Dual-Pane Claim Optimization Workbench**, Offline-First OPFS (`SQLite Wasm 3.55.0`). | 100% pass; 0 pelanggaran kritis WCAG 2.2 AA; 0 error E2E skenario IGD/Kasir/Casemix. |
| **Mobile Bedside (`Flutter 3.50.x` / `Dart 3.14.2`)** | `flutter test`, `flutter integration_test` | Target sentuh tombol **≥44×44 px** (BCMA), alur pindai gelang pasien + DataMatrix obat FEFO, *Double-Check High-Alert*, dan antrean offline Home Care/TTV. | 100% pass pada tablet uji fisik & emulator; 0 *overflow/clipped text* skala font besar. |
| **AI / Analytics (`Python 3.15` + `FastAPI 0.167` — Wave 2)** | **Pytest `v9.2.0`** | Ekstraksi NLP `evidence_anchor` SHA-256, uji anti-*upcoding bias*, **DICOM pixel-text masking**, dan uji ketersediaan *pseudonymization/anonymization* (`k-anonymity ≥5`). | 100% pass; 0 rekomendasi klaim tanpa tautan bukti klinis valid. |
| **Load, Soak & Chaos** | **Grafana k6 `v2.4.0`**, Chaos Mesh / LitmusChaos | Beban puncak poliklinik pagi, streaming ICU IoMT, badai *shadow simulation* E-Klaim, serta uji *kill* node/DB/ISP. | Latensi RME IGD p95 **<100 ms**, p99 **<250 ms**; failover lokal <30 dtk, DR <15 mnt. |
| **Keamanan & Supply Chain** | **Trivy `v0.76.2`**, `govulncheck`, `npm audit --omit=dev`, `pip-audit`, Semgrep, Gitleaks, OWASP ZAP, Cosign/SBOM | Deteksi CVE image/dependensi, secret scan, DAST, OWASP ASVS Level 2/3, uji segmentasi `VLAN-30`/`VLAN-55`. | **0 CVE Critical/High**; 0 kebocoran secret; 0 temuan High/Critical VAPT terbuka saat rilis. |

---

## 2. *Golden Test Suite* Optimalisasi Klaim INA-CBG & iDRG (`10`)

Seluruh aturan koding dan validasi klaim pada **Wave 1 (Deterministic Layer: `cel-go v0.31.0` + `OPA v1.23.1`)** dan **Wave 2 (Advisory AI Layer)** wajib lolos **Golden Test Suite** di direktori `tests/golden-claims/` pada setiap build CI:

### 2.1 Verifikasi Aturan Deterministik & Validasi Kamus
1. **Validasi Kamus `icd_im_catalog` & Reseleksi:**
   - Menguji penolakan kode tidak valid (`validcode = 0`), diagnosis tidak layak sebagai PDx (`accpdx = N`), pelanggaran batas usia/jenis kelamin, perhitungan **`multiplicity` (`+n`)** prosedur berulang di iDRG, aturan **MB1–MB5**, serta pasangan **Dagger-Asterisk (`†/*`)** termasuk penghapusan simbol `†`/`*` saat serialisasi payload JSON E-Klaim.
2. **Validasi BA Kesepakatan Kemenkes–BPJS & "No RME, No Claim":**
   - Menguji *hard-stop* gerbang klaim bila SLA pengisian RME DPJP terlampaui (>1×24j RJ/IGD, >2×24j RI), TTE BSrE invalid, Encounter ID tidak paritas 100% dengan SATUSEHAT, komponen `tarif_rs` tidak lengkap (16+2 komponen), OAT program TB-MDR tidak bernilai `Rp 0`, atau ada upaya meloloskan naik kelas VIP bagi pasien PBI/Kelas 3 maupun selisih >75% tarif Kelas 1 (**PMK 3/2023**).

### 2.2 Matriks 6 Skenario *Golden Claims* Khas RSD Sidawangi

| ID Skenario | Kondisi Klinis & Bukti Primer RME | Verifikasi Aturan & Hasil Grouping yang Diharapkan (INA-CBG & iDRG) |
| :--- | :--- | :--- |
| **`GC-01` (Pneumonia Berat + Ventilator 96 Jam)** | Pneumonia kultur *Klebsiella* (`J15.0`) + AGD PaO2 49/PaCO2 54 (`J96.0`) + SOFA naik + kultur darah + Meropenem (`A41.5`) + log ICU ventilator invasif. | • **Boundary Test Jam Ventilator (`FR-066`):** `95 jam (atau 95 jam 50 mnt)` → sistem **wajib** memilih `96.71` (`<96j`); `96 jam (atau 104 jam)` → sistem **wajib** memilih **`96.72`** (`≥96j`) + memicu klaster Ventilasi Jangka Panjang.<br>• Memblokir `J18.9` (*unspecified*) saat kultur tersedia.<br>• INA-CBG naik ke **Severity III**; iDRG naik ke **CL 3/4** atau *Pre-MDC*. |
| **`GC-02` (TB-RO Pagoda + WSD + Malnutrisi + Anemia)** | TCM Rifampisin Resisten + ID Register **SITB** + sitologi pleura negatif ganas (`A15.6`/`J90`) + Laporan WSD TTE (`34.04`) + ADIME malnutrisi (`E41/E43`) + Transfusi PRC 3 kolf (`99.04`) + OAT BPaLM *dropping*. | • Menolak `A16.9` & `D64.9` (*Unspecified-Code Guard*).<br>• Mengunci kode anemia spesifik (**`D63.8*` + `A15.x†` / `D50.x` / `D62`**) + tagihan OAT otomatis **`Rp 0`**.<br>• Lolos BA Kesepakatan ke **INA-CBG Severity II–III** & **iDRG MDC 04 CL 2–3**. |
| **`GC-03` (PPOK + Infeksi Bawah + HFNC vs NIV)** | PPOK + infiltrat toraks + AGD asidosis respiratorik hiperkapnia (`PaCO2 62, pH 7,28`) di HCU. | • Menggabungkan `J44.1 + J18.9` menjadi kode tunggal **`J44.0`** (mencegah *dispute*).<br>• Membedakan presisi prosedur **HFNC (`93.96`)** vs **NIV/CPAP/BiPAP (`93.90`)** dan memvalidasi sahnya `J96.0`/`J96.1` tanpa ventilator invasif. |
| **`GC-04` (Kanker Paru + Bronkoskopi Biopsi + PA Ganas)** | Massa paru (`C34.x`) + Bronkoskopi Biopsi (`33.24`) + Torakosentesis (`34.91`) + hasil PA pleura positif ganas + obat Fornas kemoterapi. | • Menolak `C78.2` jika hasil PA belum final; meloloskan **`C78.2`** & beralih ke **MDC 34 Neoplasma** setelah PA terverifikasi.<br>• Menangkap **`33.24`** + memicu Stage 2 **`Special Drugs` / `topup_codes` `#`**. |
| **`GC-05` (Rawat Jalan Kontrol + Day-Care)** | Kunjungan kontrol rutin PPOK/Pasca-TB/Ca Paru + tindakan Spirometri / CT-Thorax kontras / Bronkoskopi Day-Care (`33.22`). | • Menegakkan PDx **`Z09`** / **`Z51`** sesuai BA Kesepakatan kontrol.<br>• Memetakan tindakan signifikan ke **INA-CBG RJ Tipe `3`** dan **iDRG Digit-6 `2` (Rawat Jalan)**. |
| **`GC-06` (Trauma Kecelakaan / Kasus Bedah Non-Paru)** | Fraktur femur terbuka laka lantas (First Payer `JR-Care` plafon Rp20 jt → *spillover* BPJS) + ORIF + barcode UDI implan; atau Apendisitis Perforasi (`K35.2`) + Sepsis. | • Verifikasi *auto-spillover* JR → SEP Suplesi BPJS.<br>• Scan UDI memicu **Stage 2 `Special Prosthesis`**.<br>• Penambahan perforasi + sepsis menaikkan ke **Severity III / iDRG Surgical CL 3–4**. |

### 2.3 Pengujian Regresi Anti-*Upcoding Bias* & Anti-*Leading Query* (`PMK 16/2019`)
Setiap rilis wajib lolos *Negative Golden Tests* berikut:
1. **Penolakan Tanpa 4 Syarat Bukti Kumulatif:** Kasus Hb `8,0 g/dL` tanpa transaksi transfusi/besi IV/EPO wajib gagal lolos usulan kode anemia penambah severity; pasien demam + leukositosis tanpa skor SOFA ≥2 / kultur / terapi sepsis wajib diblokir dari usulan `A41.x`.
2. **Validasi Konten *Non-Leading Query* & *Evidence Anchor*:** Uji teks query CDI memastikan **0 kemunculan kata ajakan finansial/tarif** ("naikkan ke severity III", "tambah rupiah klaim"), dan setiap rekomendasi Wave 2 AI wajib membawa `document_id` + **`evidence_sha256`** yang cocok dengan isi aktual RME di database.
3. **Verifikasi Rantai Hash `audit.claim_optimization_ledger`:** Simulasi beruntun `preview_grouping` → `cdi_query` → `dpjp_query_response` → `reedit_claim` → `idrg_grouper_reedit` → perubahan ICD wajib menghasilkan entri berantai SHA-256 yang lolos verifikasi integrator tanpa celah.

---

## 3. Pengujian Kontrak & Sandbox Bridging Eksternal (Wave 1 vs Wave 2)

| Gelombang | Target Mitra / Alat Medis | Metode Pengujian & Skenario Uji Kunci |
| :--- | :--- | :--- |
| **Wave 1** | **SATUSEHAT Staging** | Uji OAuth2 token cache, KYC/IHS lookup, validasi 22 FHIR R4 resource (termasuk `EpisodeOfCare` TB & LOINC GeneXpert), serta pengecekan **100% Encounter ID parity** dengan E-Klaim. |
| **Wave 1** | **BPJS Sandbox (`VClaim`, `Antrol`, `Aplicares`, `FRISTA`)** | Dekripsi `AES-256-CBC` + `LZ-String`, sekuens ketat Antrol Task ID 1–7 & 99 NTP-synced, pemetaan KRIS 12 kriteria + Isolasi, & simulasi fallback FRISTA IGD/TB-RO. |
| **Wave 1** | **E-Klaim v5.10+/v6.x Test Harness** | Enkripsi `AES-256-CBC` + 10B `HMAC-SHA256`, siklus penuh `new_claim` → `idrg_grouper` → `idrg_to_inacbg_import` → `inacbg_grouper_stage1/2`, dan uji isolasi **Shadow Preview Bridge** (memastikan panggilan concurrent *tidak pernah* mengeksekusi `claim_final`). |
| **Wave 1** | **SITB, BSrE Staging & Dukcapil** | Single-input TB-06/TCM tanpa entri ganda; TTE `PAdES-LTV` BSrE + simulasi server BSrE mati (*Outbox queue retry* tanpa memblokir IGD). |
| **Wave 1** | **Bank BJB H2H & QRIS `SNAP BI`** | Uji *asymmetric* `SHA256withRSA`, *symmetric* `HMAC-SHA512`, penolakan replay `X-EXTERNAL-ID` (wajib balas HTTP `409`), `X-TIMESTAMP` >300 dtk, & auto-settlement ke RKUD Bank BJB. |
| **Wave 1** | **LIS, Orthanc PACS & `simrs-device-agent`** | Korpus pesan ASTM/HL7 **Cepheid GeneXpert**, Hematologi, AGD (Critical Value Read-Back); Orthanc DICOMweb + transcoding **Video Bronkoskopi H.265** & **PDF Spirometri**; uji `simrs-device-agent` cetak ZPL gelang/etiket/tabung + NFC tap. |
| **Wave 2** | **`JR-Care`, `e-PLKK`, TPA & `ECR-to-EDC`** | Simulasi plafon JR Rp20 jt → *auto-spillover* BPJSTK/BPJS; alur PAK Paru 7 langkah KK1–KK3; canonical test AdMedika/Inhealth/Owlexa/Taspen/Asabri; uji `ECR-to-EDC` di `VLAN-55` (**audit 0 byte PAN/CVV di DB/log**); streaming **`IEEE 11073 SDC`** ventilator ICU; serta uji **Portal MCU HRD** (memastikan 0 field diagnosis sensitif bocor di payload JSON HRD). |

---

## 4. Uji Integritas *Full Historical ETL* & *Parallel Run 14–30 Hari* (`ADR-009`)

1. **Verifikasi Otomatis *Full Historical ETL Migration*:**
   - **Checksum Kriptografis & Row Parity:** Skrip rekonsiliasi menghitung jumlah baris dan **SHA-256 row digest** antara sistem lama dan `PostgreSQL 18` untuk seluruh entitas inti (Pasien, Kunjungan RME, Batch Stok Obat FEFO, Saldo Kas & Piutang JKN/BLUD, BMD).
   - **Audit Deduplikasi EMPI:** Mengukur *precision* dan *recall* (target **≥99,9%**) atas penggabungan NIK/NoRM ganda dari data historis tanpa menyatukan dua individu berbeda (*zero false-merge*).
   - **Toleransi Nol Selisih Finansial & Persediaan:** Selisih total piutang JKN/non-JKN, saldo kas awal kasir, dan nilai stok batch FEFO wajib **0,00%**.
2. **Verifikasi *Parallel Run* (14–30 Hari Berjalan):**
   - Menjalankan *Automated Daily Diff Engine* setiap pukul 22:00 WIB untuk membandingkan output sistem lama vs SIMRS baru pada metrik: jumlah kunjungan/SEP/Antrol, mutasi pemotongan batch FEFO, total penerimaan kasir & settlement Bank BJB, serta simulasi klaim INA-CBG. Lulus bila varian operasional <0,1% dan **selisih keuangan/kas 0,00% selama 7 hari beruntun**.

---

## 5. UAT Klinis, UX/Aksesibilitas, Performance (`k6`), Chaos & Security VAPT

1. **UAT Klinis & Kepatuhan Standar (`EMRAM 7` & `STARKES 2024`):**
   - Validasi skenario lapangan oleh DPJP, perawat IGD/Ranap/Pagoda, apoteker, analis, dan radiografer: Triase → NEWS2 → Asuhan 3S/ADIME → CPOE → Telaah Resep → **BCMA Scan Gelang+Obat ≥95%** → Critical Value Read-Back → **WHO Surgical Safety Checklist 3-Gate** → **Point-of-Care CDI Evidence Chips** → **Smart Resume Medis <2 menit** → **Klinik Pagoda TB-RO (BPaLM, QTcF >500ms alert, VOT)**.
2. **UAT UX, Night-Shift & Offline-First (`ADR-011`):**
   - **WCAG 2.2 AA & Night-Shift (`#0F172A`):** Uji kontras teks klinis, kejelasan *Tall Man Lettering* LASA, dan dimensi target sentuh **≥44×44 px** pada Tablet **Flutter `3.50`** BCMA.
   - **Patient Context Banner Lock:** Membuka 2 tab pasien berbeda di satu browser dan memicu mutasi dari tab lama → server **wajib menolak dengan HTTP `409 Conflict` (`Context Mismatch`)**.
   - **Offline-First OPFS IGD:** Memutus koneksi jaringan lokal saat perawat menginput TTV/BCMA di ruang perawatan → memverifikasi data tersimpan aman di **SQLite Wasm `3.55.0` OPFS terenkripsi sesi**, lalu menyambungkan jaringan kembali untuk menguji rekonsiliasi *Optimistic Locking* dan *auto-wipe* cache lokal saat logout.
3. **Load, Stress & Chaos Testing (`Grafana k6 v2.4.0`):**
   - **Peak Morning Load:** Simulasi 500–1.000 pengguna konkuren jam sibuk poli (06:30–09:00 WIB), pencarian EMPI/Typesense **<15 ms**, transaksi RME/IGD **p95 <100 ms & p99 <250 ms**.
   - **Noisy-Neighbor Isolation Test:** Menjalankan **500 simulasi *Shadow Preview* E-Klaim simultan** sembari mengukur latensi pengisian RME IGD & BCMA secara bersamaan; sistem lolos hanya jika latensi klinis IGD tetap **<100 ms** (membuktikan efektivitas `PriorityClass: low-batch-casemix` & debounce `30–60 dtk`).
   - **Chaos & Failover Drill:** Mematikan paksa pod PostgreSQL Primary (<30 dtk pulih, RPO 0), memutus link ISP (layanan lokal 100% hidup, Outbox zero loss), uji restore mingguan S3 WORM & LTO-9 (`0` error), dan simulasi cutover Warm Sovereign DR Site (<15 menit).
4. **DevSecOps, OWASP ASVS & Security VAPT (Pra-Go-Live & Tahunan):**
   - **Uji Kontrol Otorisasi & Privasi (UU PDP):** Menguji skenario *BOLA/IDOR* (akun pasien A mencoba mengakses resume/DICOM pasien B), akun kasir/koder mencoba membaca status HIV/psikiatri (`DS4P Very Restricted`) atau mengubah CPPT (`READ_ONLY_CLAIM_EVIDENCE` enforcement), dan memverifikasi **Break-the-Glass** menghasilkan alert real-time ke DPO/Wazuh dalam <5 detik.
   - **Uji Segmentasi Jaringan & PCI-DSS v4.0.1:** Pemindaian dari `VLAN-70` (Tamu), `VLAN-30` (IoMT), dan `VLAN-50` (Back-Office) memastikan nol jalur ke `VLAN-10` DB, nol akses langsung ke `ns-eklaim-grouper`, isolasi penuh **`VLAN-55`**, uji integritas skrip halaman pembayaran (**PCI-DSS v4.0.1 Req. 6.4.3 & 11.6.1**), serta simulasi **Tabletop Exercise TTIS/CSIRT** untuk membuktikan kesiapan notifikasi kebocoran data **≤72 jam** (PP 33/2026).
   - **Uji Edge Bus Keliling (`mod_mobile_clinic.*`):** Verifikasi fisik pencabutan SSD node bus gagal terbaca tanpa **TPM 2.0 PCR state** (`LUKS2`), serta sinkronisasi **`mTLS` hardware-backed** berjalan bersih dengan auto-purge cache pasca-ACK.

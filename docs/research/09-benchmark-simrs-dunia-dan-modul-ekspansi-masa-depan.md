# Benchmark SIMRS Kelas Dunia, Praktik Terbaik Nasional & Blueprint Modul Ekspansi Masa Depan (2026–2036+) — UOBK RSD Sidawangi Provinsi Jawa Barat

**Dokumen Riset Domain 09 (Gelombang 2) — Proyek Strategis Desain Sistem Informasi Manajemen Rumah Sakit (SIMRS)**  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Alamat:** Jl. Pangeran Kejaksan, Desa Sidawangi, Kec. Sumber, Kab. Cirebon, Jawa Barat 45558  
**Tanggal Penyusunan:** Desember 2026  
**Horizon Desain:** > 10 Tahun (2026–2036+)  
**Fungsi Dokumen:** Menetapkan *North Star Benchmark* internasional & nasional serta katalog *Plug-and-Play Future Modules* yang siap diaktifkan bertahap tanpa membangun ulang arsitektur inti SIMRS.

---

## Ringkasan Eksekutif & Prinsip Desain Ekspansi 10+ Tahun

Menjelang tahun 2027–2036+, UOBK RSD Sidawangi tidak hanya bertransformasi secara regulatif dari RSUD Khusus Paru Kelas B menuju **klasifikasi berbasis tingkat kemampuan layanan** (*Dasar, Madya, Utama, Paripurna* per kelompok layanan sesuai **Permenkes No. 6 Tahun 2026** dengan batas penyesuaian 12 Juni 2028), tetapi juga berada di pusat pertumbuhan **Kawasan Metropolitan Industri Rebana Jawa Barat** (Cirebon–Patimban–Kertajati). Posisi ini membuka peluang ekspansi klinis dan bisnis BLUD secara organik: mulai dari pengembangan pusat kanker paru & bedah toraks, layanan jantung intervensi (Cath Lab), stroke & dialisis, hingga layanan kesehatan kerja/okupasi industri, vaksinasi internasional, dan klinik bergerak skrining TB berbasis bus.

Agar SIMRS RSD Sidawangi tidak menjadi sistem warisan (*legacy*) yang usang dalam 3–5 tahun, desain arsitekturnya harus memadukan dua hal:
1. **Benchmarking Selektif Kelas Dunia & Nasional (2025–2026):** Mengadopsi pola kerja klinis terbukti dari platform terdepan (*Epic, Oracle Health, MEDITECH, InterSystems, Dedalus, Singapore Synapxe/HealthHub, Johns Hopkins Command Center*, dan *HIMSS Quadruple Stage 7*) serta rumah sakit unggulan Indonesia (*RSUP Persahabatan, RSCM, RSJP Harapan Kita, RSUD Dr. Soetomo, RSUD Al Ihsan/Welas Asih Jabar, Siloam/Hermina/Mayapada/RSPI*) yang disesuaikan secara pragmatis dengan anggaran BLUD, UU PDP 27/2022 + PP 33/2026, serta ekosistem SATUSEHAT–BPJS/iDRG.
2. **Arsitektur Modul Ekspansi *Plug-and-Play* (20+ Modul dalam 7 Klaster):** Seluruh layanan yang saat ini belum beroperasi di RSD Sidawangi dipetakan sejak awal kontrak skema datanya (`mod_*.*`), standar interfacing alat medis (DICOM/DICOM-RT, HL7 v2, IEEE 11073 SDC, UDI), integrasi casemix/billing, serta prasyarat perizinan (BAPETEN, Kemnaker/Hiperkes, Kemenkes/Sinkarkes, PP 28/2024 & PMK 6/2026) agar saat layanan dibuka di Tahun ke-2 hingga Tahun ke-10, modul tinggal diaktifkan (*feature-flagged*) di atas *core platform* yang sama.

---

## 1. Benchmarking Fitur Unggulan SIMRS Kelas Dunia (Internasional 2025–2026)

### 1.1 Pembedahan Platform EHR/EMR Global Terdepan

#### A. Epic Systems (AS & Global — Standar Emas Enterprise EHR)
Epic menjadi rujukan tertinggi integrasi klinis dan efisiensi alur dokter/perawat, dengan pembaruan masif pada periode 2025–2026:
* **Hyperdrive & Mobilitas Klinis (*Haiku, Canto, Rover*):** *Hyperdrive* menghadirkan antarmuka web modern berlatensi rendah; **Haiku** (smartphone) dan **Canto** (tablet) memungkinkan dokter meninjau hasil lab/radiologi, menyetujui order, dan mendiktekan catatan di sela visite; **Rover** memfasilitasi perawat melakukan *barcode scanning* BCMA, pengambilan spesimen, dan pencatatan TTV langsung di samping tempat tidur (*bedside*).
* **SmartSet, SmartPhrase & *SmartLinks*:** Paket order berbasis bukti untuk kondisi spesifik (misal satu klik memesan seluruh paket asesmen, kultur, EKG baseline, dan edukasi pasien TB-RO) serta makro teks pintar yang menarik data lab/TTV terkini langsung ke dalam catatan SOAP tanpa salin-tempel manual.
* **Deterioration Index Version 2 (FDA 510(k) Cleared):** Model *machine learning* tertanam di RME yang memprediksi risiko perburukan klinis pasien rawat inap (kebutuhan transfer ICU atau ancaman henti jantung dalam 24 jam ke depan) — melampaui EWS statis biasa dengan mendeteksi pola tren multi-parameter secara kontinu.
* **MyChart (Patient Engagement 2-Way):** Portal pasien kelas dunia untuk penjadwalan mandiri, pengisian kuesioner pra-kunjungan (*PROs*), manajemen penyakit kronis, *telehealth*, pemantauan oleh pengasuh/keluarga (*proxy caregiver*), dan penagihan transparan.
* **Care Everywhere & Cosmos:** *Care Everywhere* menukar ringkasan medis lintas sistem rumah sakit berbeda (melalui Carequality/TEFCA), sementara **Cosmos** menghimpun ratusan juta rekam medis ter-de-identifikasi lintas RS untuk riset epidemiologi, penentuan terapi terbaik (*best-practice lookup* di *point of care*), dan kesehatan populasi.
* **Chart with Art & Ergo (2025–2026 Shift):** Epic meluncurkan **ambient AI native** (*Chart with Art*) untuk dokter rawat jalan maupun perawat rawat inap (*bedside ambient charting* yang langsung menyusun draf SOAP/flowsheet), serta kerangka **Ergo** sebagai asisten agen kecerdasan klinis yang mengorkestrasi tugas administratif dan klinis otomatis.

#### B. Oracle Health / Cerner (Foundation EHR & Clinical AI Agent)
* **Next-Gen Foundation EHR (OCI Cloud-Native):** Transformasi dari arsitektur *Millennium* lama menuju platform modern berbasis API terbuka dan antarmuka responsif.
* **Oracle Health Clinical AI Agent (Ekspansi 2025–2026):** Tidak berhenti pada *ambient scribing* dokter rawat jalan dan gawat darurat, pada 2025–2026 agen AI ini diperluas secara masif ke **alur kerja perawat rawat inap** — mendukung *voice-enabled discrete charting* (perawat cukup berbicara di samping pasien untuk memperbarui tanda vital, balans cairan, dan flowsheet tanpa mengetik), pencarian riwayat rekam medis secara percakapan (*conversational chart search*), ringkasan klinis akut otomatis, serta otomatisasi pengodean klaim (*coding automation*).

#### C. MEDITECH Expanse
* **Mobilitas Berbasis Peran (*Expanse Now* & *Expanse Point of Care*):** Antarmuka khusus dokter di ponsel (*Expanse Now*) dan aplikasi perawat (*Point of Care*) untuk pemberian obat aman dan grafik bedside.
* **Expanse Navigator:** Sintesis cepat data terstruktur dan tidak terstruktur agar dokter segera memahami riwayat kronis pasien dalam hitungan detik sebelum masuk ruang periksa.
* **AI Operasional & Klinis Terpadu (Google Cloud FHIR Harmonization):** Menggabungkan *ambient listening* bagi dokter dan perawat, **Expanse Chatbot** untuk menanyakan isi rekam medis, **MyHealth Assistant** di portal pasien, ringkasan pulang berbasis AI, model **prediksi pasien tidak hadir (*no-show prediction*)**, serta agen AI penolakan klaim (*claim denial agents*).

#### D. InterSystems TrakCare & IntelliCare
* **Single Unified Data Model (*IRIS for Health*):** TrakCare dikenal secara global (Asia-Pasifik, Eropa, Timur Tengah) karena menggabungkan modul rawat inap, rawat jalan, IGD, penunjang, dan administrasi dalam satu basis data relasional-objek berkecepatan tinggi dengan interoperabilitas **HL7 FHIR** bawaan serta **HealthShare** untuk pertukaran data regional.
* **InterSystems IntelliCare (Sertifikasi EU MDR Class IIa):** Generasi terbaru yang menanamkan AI langsung di lapisan data (*AI at the core*), bukan tempelan pihak ketiga. Fitur *IntelliCare Actions* menyediakan orkestrasi klinis berbasis suara, ringkasan instan, dan koneksi aman ke model seperti Gemini melalui **FHIR Model Context Protocol (MCP)** dengan tata kelola perangkat lunak medis teregulasi (EU MDR Class IIa).

#### E. Dedalus ORBIS (Standar Enterprise Eropa)
* **Desain Anti-Click-Fatigue (*"Most Used, First Used"*):** ORBIS EPR/PAS mengatur antarmuka berdasarkan frekuensi tindakan klinis paling sering per spesialisasi dan menjaga kohesi data antara layanan akut, kesehatan jiwa, dan perawatan komunitas.
* **ORBIS Buddy & AI Referral Management:** Asisten AI tertanam untuk pencarian data cepat dan ekstraksi rujukan masuk (dokumen/email rujukan eksternal otomatis direkonstruksi menjadi data terstruktur alih-alih sekadar PDF lampiran!), dikombinasikan dengan **SNOMED-CT** mendalam dan *Enterprise Content Management* (ECM) untuk arsip dokumen lintas institusi.

#### F. Singapore Synapxe (NGEMR & Enhanced HealthHub)
Model paling relevan bagi RSUD Pemprov Jawa Barat karena berasal dari sistem kesehatan publik Asia Tenggara yang sangat terintegrasi:
* **NGEMR (Next Generation EMR):** Satu rekam medis nasional lintas klaster RS publik Singapura (berbasis Epic) disertai **EMR Integration Sandbox (*HealthX*)** untuk menguji inovasi pihak ketiga secara aman.
* **Enhanced HealthHub App (Pembaruan Akhir 2026):** Mengonsolidasikan seluruh aplikasi RS klaster publik menjadi satu pintu terpadu dengan fitur kunci: daftar tugas *"Needing Your Attention"* (janji temu, pemeriksaan tertunda, tagihan jatuh tempo), **mode pengasuh/keluarga (*caregiver proxy*)** untuk memantau orang tua/anak, **pembayaran gabungan lintas fasilitas dalam 1 transaksi**, dan **pengiriman obat isi ulang langsung ke rumah** (*doorstep medication refill* untuk obat non-narkotika/non-rantai dingin).
* **HealthHub AI & GenAI Staff Tools (*Tandem*):** Asisten virtual pasien multi-bahasa (suara & teks) yang memberikan panduan terkurasi berbasis usia/gender/kondisi medis pengguna, plus alat ringkasan catatan klinis bagi dokter/nakes.

#### G. Smart Hospital Command Center (Johns Hopkins, Mayo Clinic, Cleveland Clinic)
* **Judy Reitz Capacity Command Center (Johns Hopkins):** Ruang kendali kolokasi tim lintas disiplin (manajemen bed, transport pasien, *housekeeping*/sanitasi, admisi, pimpinan keperawatan) dengan dinding layar telemetri *real-time* yang terhubung langsung ke EHR.
* **Dampak Operasional Terukur:** Prediksi pasien siap pulang berjam-jam lebih awal, **pemicu tugas otomatis** ke petugas kebersihan dan transporter tepat saat pasien *discharge* (memangkas *bed turnaround time*), pencegahan penumpukan IGD (*ED boarding*), pemanfaatan **Discharge Lounge** agar bed rawat inap cepat kosong sebelum sore, serta **penyeimbangan beban kapasitas regional** antar-RS dalam satu jaringan (seperti pola Mayo & Cleveland Clinic — sangat relevan untuk jaringan RSUD Pemprov Jawa Barat!).

#### H. HIMSS Quadruple Stage 7 Maturity Stack (2024–2026)
Rumah sakit kelas dunia (seperti *MNGHA Riyadh, Samsung Medical Center, Cambridge University Hospitals, Mount Sinai, Fakeeh University Hospital*) kini mengejar maturitas empat pilar sekaligus:
1. **EMRAM Stage 7:** *Paperless* klinis, $\ge 95\%$ BCMA, $\ge 90\%$ CPOE, CDR terstruktur, *patient engagement + PGHD*, BC/DR teruji.
2. **INFRAM Stage 7:** Infrastruktur tangguh pada 5 domain (*Mobility/Wireless, Communications, Collaboration, Data Center, Cybersecurity*) — nol gangguan layanan misi-kritis.
3. **DIAM Stage 7:** *Enterprise Imaging* (Radiologi + non-radiologi seperti Bronkoskopi/Endoskopi/Kardiologi) terintegrasi mulus di RME, *radiation dose monitoring*, tata kelola citra, dan jalur diagnostik AI.
4. **AMAM Stage 7 (Modernized):** Tata kelola data & *data lakehouse* untuk analitik prediktif/preskriptif, pipeline ML/AI operasional, dan *real-time command center* yang mengarahkan keputusan klinis serta efisiensi keuangan.

---

### 1.2 Matriks Adopsi Benchmark Dunia untuk UOBK RSD Sidawangi (2026–2036+)

| Fitur Benchmark Dunia | Asal Referensi | Fase Adopsi Sidawangi | Penyesuaian Konteks Regulasi RI, BLUD & Sidawangi |
| :--- | :--- | :--- | :--- |
| **SmartSet / Order Set Terstandar + Clinical Pathway Eksekusi** | Epic, TrakCare | **Wajib Fase 1–2 (2026–2030)** | Paket order spesifik TB-RO (BPaLM/BPaL + jadwal QTcF/lab), PPOK, Asma, PONEK & iDRG *pre-checker* agar memenuhi SLA SE Dirjen Keslan 2026. |
| **Mobile Clinician & Bedside BCMA (*Rover / Expanse PoC*)** | Epic, MEDITECH | **Wajib Fase 1–2 (2026–2030)** | Implementasi tablet/handheld Flutter untuk BCMA ($\ge 95\%$ EMRAM 7) & visite dokter berjalan di jaringan on-prem Wi-Fi 6E/7 klinis. |
| **Enhanced Patient Portal + Caregiver Proxy + Telefarmasi Antar Obat** | Epic MyChart, Synapxe HealthHub | **Wajib Fase 1–2 (2026–2030)** | Diwujudkan lewat Portal Pasien + WhatsApp resmi + integrasi **VOT (Video Observed Therapy) TB-RO**, fitur *PMO/Keluarga* (pengganti *caregiver proxy*), dan pengiriman obat kronis/OAT aman. |
| **Patient Flow & Bed Turnaround Command Center (+ Discharge Lounge)** | Johns Hopkins, Mayo Clinic | **Wajib Fase 2 (2028–2030)** | Dashboard terpadu real-time memantau antrean IGD, kesiapan 12 kriteria **KRIS**, status **Isolasi Tekanan Negatif**, pemicu otomatis petugas sanitasi/UV-C HEPA, dan integrasi Aplicares/SISRUTE. |
| **AI Chest X-Ray Screening & Predictive Deterioration/LTFU** | Epic DI v2, DIAM/AMAM 7 | **Bertahap Fase 2–3 (2028–2033)** | Wajib **On-Premise Inference** (kepatuhan PP 71/2019 & UU PDP), lulus verifikasi Izin Edar **SaMD Kemenkes (KMK 951/2026)**, dan wajib *Human-in-the-Loop Sign-Off*. |
| **Ambient Clinical AI (*Voice-to-SOAP & Nursing Flowsheet*)** | Epic Chart with Art, Oracle Clinical AI Agent, IntelliCare | **Bertahap Fase 3 (2030–2033)** | Model ASR/LLM medis **Bahasa Indonesia + istilah klinis** dijalankan di GPU lokal RS; draf wajib ditinjau & di-TTE BSrE oleh dokter/perawat sebelum terkunci *append-only*. |
| **AI Referral Reconstruction & Document Extraction** | Dedalus ORBIS | **Bertahap Fase 2–3 (2028–2033)** | Membaca surat rujukan FKTP/kertas/hasil lab luar menjadi data terstruktur pra-triase/poli + ekstraksi fakta klinis iDRG tanpa *leading query*. |
| **Multi-Hospital HIE & De-Identified Research Network (*Cosmos / HealthShare*)** | Epic Care Everywhere & Cosmos, Synapxe NGEMR | **Bertahap Fase 3–4 (2030–2036+)** | Terhubung ke **SATUSEHAT RME**, **Regional HIE Pemprov Jabar** (RSUD Welas Asih/Al Ihsan, RSUD se-Jabar), dan **BGSi Kemenkes** dengan pseudonimisasi ketat PP 33/2026. |

---

## 2. Benchmarking Fitur Unggulan SIMRS Terbaik Nasional (Indonesia)

Selain melihat standar global, SIMRS UOBK RSD Sidawangi harus mengadopsi inovasi lapangan yang telah terbukti sukses beroperasi dalam ekosistem BPJS Kesehatan, SATUSEHAT, dan budaya pasien Indonesia:

| Rumah Sakit / Jaringan Referensi | Fitur Unggulan Digital Terverifikasi | Nilai Adopsi Konkret untuk UOBK RSD Sidawangi |
| :--- | :--- | :--- |
| **RSUP Persahabatan (Jakarta)** *(RS Rujukan Respirasi & Pengampu TB Nasional)* | Pelopor implementasi **AI Chest X-Ray Screening TB** (mendeteksi kecurigaan TB/nodul/efusi dalam hitungan detik di IGD/radiologi luar jam kerja), program telementoring klinis **i-ECHO Tuberkulosis**, serta integrasi penuh RME–SATUSEHAT–SITB. | Model langsung bagi Sidawangi: menghubungkan **AI CAD Chest X-Ray on-prem** dengan **Klinik Pagoda TB-RO**, *zero-footprint viewer* IGD, serta menjadi simpul telementoring TB-RO wilayah Ciayumajakuning. |
| **RSCM (Jakarta) & RSUD Dr. Soetomo (Surabaya)** *(RS Rujukan Vertikal & Provinsi Terbesar)* | **Smart Hospital Command Center** memantau ketersediaan bed IGD/ICU/OK, pergerakan ambulans, waktu tunggu layanan secara langsung, serta otomatisasi pengawasan mutu klinis dan *casemix*. | Mengadopsi *Command Center Dashboard* skala RS Khusus Kelas B (~138+ TT) yang fokus pada *IGD crowding prevention*, *turnaround* kamar isolasi TB-RO, dan pemantauan klaim iDRG harian. |
| **RSJPD Harapan Kita (Jakarta)** *(RS Rujukan Jantung Nasional)* | Alur klinis kardiovaskular terintegrasi (pelacakan waktu kegawatan koroner, diagnostik jantung non-invasif & invasif terstruktur, integrasi perangkat monitor/Cath Lab ke RME). | Menjadi rujukan desain modul **Klaster Kardiovaskular & Intervensi** pada Bab 3 (Cath Lab, ICCU, Ekokardiografi) serta pemantauan QTc pasien TB-RO. |
| **RSUD Al Ihsan / RSUD Welas Asih (Pemprov Jawa Barat)** | Sesama RSUD rujukan & pendidikan milik Pemprov Jabar dengan aplikasi pasien mobile terintegrasi (*RSUD Al Ihsan Mobile*), sistem pendaftaran online & SIMRS terhubung layanan Pemprov Jabar. | Penyelarasan standar antar-RSUD Pemprov Jabar: siap berbagi rujukan regional (**Regional HIE Jabar**), standar pelaporan **SIPD-RI / Bank BJB / SIAP Jabar / Sapawarga**, dan pola RS Pendidikan. |
| **Siloam Hospitals (`MySiloam`), Hermina (`Halo Hermina`), Mayapada & RSPI** *(Jaringan RS Swasta Modern)* | 1. **Omnichannel Pasien Mulus:** Booking dokter, cek jadwal live, unduh hasil lab/radiologi, dan pembayaran digital terintegrasi di satu app + WhatsApp.<br>2. **Integrated Tele-Pharmacy & Home Delivery:** Tebus resep tanpa antre + kurir antar obat ke rumah.<br>3. **Bedside Interactive Tablet/IPTV & Nurse Call Integration:** Pasien melihat jadwal obat/makan, edukasi video, memesan layanan kamar, dan panggil perawat terhubung ke tablet perawat.<br>4. **Patient-Friendly Billing Transparency:** Estimasi/rincian biaya berjalan jelas & ringkas di aplikasi.<br>5. **Smart Claim & Pre-Authorization Automation.** | Adopsi penuh untuk meningkatkan kepuasan pasien non-JKN/paviliun maupun JKN: *WhatsApp + Kiosk FRISTA + Live Queue*, **Telefarmasi antar obat kronis/TB stabil**, *Nurse Call* terintegrasi e-MAR perawat, estimasi selisih naik kelas VIP yang transparan sejak hari ke-1, serta mesin validasi klaim otomatis. |

---

## 3. Katalog Lengkap Blueprint Modul Ekspansi Masa Depan (*Future-Ready Plug-and-Play Modules* 2026–2036+)

Seluruh modul ekspansi di bawah ini dirancang mengikuti kontrak *Plug-and-Play Extension Architecture* (`simrs-core`):
* **Skema Database Terisolasi:** Setiap modul memiliki namespace skema PostgreSQL sendiri (misal `mod_cathlab.*`, `mod_oncology.*`, `mod_hd.*`, `mod_sleep.*`, `mod_mcu.*`) yang merujuk secara aman ke `core.patients(patient_uuid)` dan `core.encounters(encounter_id)` tanpa mengubah tabel inti.
* **Aktivasi Bertahap (*Feature Flag*):** Dikendalikan secara dinamis via **OpenFeature + Flipt** serta dikontrol oleh **Master Kemampuan Layanan Permenkes No. 6 Tahun 2026** dan **RKK/SPK HRIS**.
* **Kepatuhan Terbawa (*Built-in Compliance*):** Setiap modul otomatis memancarkan event ke *Billing Auto-Charge*, *Outbox FHIR SATUSEHAT*, *PACS/VNA*, dan *Pre-Claim iDRG Rules Engine*.

---

### Klaster 1 — Kardiovaskular & Intervensi

#### 1.1 Cath Lab (Laboratorium Kateterisasi Jantung & Pembuluh Darah) — Skema `mod_cathlab.*`
* **(a) Alur Kerja Klinis / Operasional:**
  * *Jalur Cito (STEMI / Kode Jantung):* Pasien IGD terdiagnosis STEMI memicu tombol **"Aktivasi Kode STEMI / Cath Lab"** $\rightarrow$ memulai **Door-to-Balloon Timer (Target Emas $\le 90$ menit)** sejak tiba di IGD (*door*) hingga inflasi balon/wire pertama di koroner $\rightarrow$ notifikasi simultan ke DPJP Sp.JP(K) Intervensi, perawat Cath Lab, anestesi, dan radiografer.
  * *Jalur Elektif:* Booking dari Poli Jantung $\rightarrow$ cek lab pra-tindakan (fungsi ginjal eGFR, faal hemostasis, HBsAg/HIV/HCV) + *Informed Consent* TTE $\rightarrow$ *WHO Surgical/Cath Checklist* (Sign-In, Time-Out, Sign-Out) $\rightarrow$ tindakan (Angiografi Koroner / CAG, PCI, pemasangan *Temporary/Permanent Pacemaker*, atau embolisasi arteri bronkialis untuk **hemoptisis masif pasien paru/TB!**) $\rightarrow$ pemantauan lokasi tusukan (radial/femoral *sheath removal* & kompresi TR-Band) $\rightarrow$ transfer ke ICCU.
* **(b) Elemen Data Inti:**
  * Stempel waktu presisi: `door_time`, `ecg_time`, `cath_activation_time`, `puncture_time`, `first_device_balloon_time` (kalkulasi otomatis `door_to_balloon_minutes`).
  * Peta anatomi arteri koroner interaktif (*Syntax Score*, % stenosis tiap segmen LM/LAD/LCx/RCA, aliran *TIMI Flow* pra & pasca-PCI).
  * Log perangkat implan ber-**UDI (*Unique Device Identifier*)**: pemindaian barcode stent (*DES/BMS*), balon, *guiding catheter*, nomor lot, ukuran (mm), tanggal kedaluwarsa, dan status konsinyasi.
  * Parameter radiasi fluoroskopi (DAP, *Air Kerma*, *Fluoro Time* menit) dan volume zat kontras (ml).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:**
  * **DICOM XA (*X-Ray Angiographic*) & *Cine-Angiography***: Pengiriman otomatis video X-Ray angiografi (C-STORE / STOW-RS) dan **DICOM RDSR** (*Radiation Dose Structured Report*) ke PACS/VNA serta pelaporan dosis ke sistem BAPETEN (*Si-INTAN*).
  * **Hemodynamic Monitoring System:** Bridging *real-time* (HL7 v2 / IEEE 11073) untuk tekanan aorta/koroner invasif, EKG 12-lead intra-prosedur, dan SpO2 langsung ke flowsheet tindakan Cath Lab.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:**
  * Pemindaian barcode **UDI Stent/Kateter** otomatis memotong stok **konsinyasi vendor** dan membuat *charge capture* ke tagihan pasien serta menautkan kode **Special CMG / Top-Up Prosthesis & Stent** pada mesin grouper INA-CBG / **iDRG**.
  * Laporan tindakan terstruktur otomatis masuk sebagai lampiran PDF/A-3 klaim E-Klaim / VEDIKA BPJS.
* **(e) Prasyarat Aktivasi (SDM / Perizinan / Infra):**
  * **Izin BAPETEN (BALIS Online)** untuk pemanfaatan pesawat Sinar-X Fluoroskopi/Intervensional, dokumen desain perisai ruangan, **Petugas Proteksi Radiasi (PPR)** bersertifikat, badge TLD pekerja, Dokter **Sp.JP Subspesialis Kardiologi Intervensi**, perawat tersertifikasi Cath Lab, serta kapasitas **VLAN-30 IoMT & tambahan storage PACS cine-angiography** (~500 MB–1,5 GB per prosedur).

#### 1.2 ICCU / CVCU (*Intensive Cardiovascular Care Unit*) — Skema `mod_iccu.*`
* **(a) Alur Kerja Klinis / Operasional:** Penerimaan pasien pasca-PCI, sindrom koroner akut (ACS), syok kardiogenik, aritmia maligna, dan **cor pulmonale / hipertensi pulmonal dekompensata** (irisan kuat dengan pasien paru berat Sidawangi) dengan pemantauan telemetri kontinyu 24/7, protokol titrasi *inotropik/vasopresor/antiaritmia/fibrinolitik*, dan asesmen kelayakan turun ke bangsal biasa.
* **(b) Elemen Data Inti:** Flowsheet telemetri aritmia real-time, tren Troponin I/T & NT-proBNP serial, kurva *QTc* berkelanjutan, status pompa IABP/*temporary pacemaker*, skala Killip/GRACE/TIMI risk score, balans cairan ketat, serta protokol sedasi & DVT.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **IEEE 11073 SDC / HL7 v2** dari *Central Telemetry Station*, *Bedside Monitor*, *Syringe/Infusion Pump*, dan mesin EKG ke flowsheet.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Tarif ruang intensif `is_kris_exempt = true` (pengecualian KRIS), pelaporan ketersediaan bed khusus ICCU ke **Aplicares BPJS** & **SISRUTE**, dan penandaan *Severity Level 3–4* iDRG (syok kardiogenik/gagal jantung akut).
* **(e) Prasyarat Aktivasi:** Ruang ICU/ICCU terpisah standar PMK 6/2026 (kompetensi Kardiologi), Sp.JP Intensif / KIC, rasio perawat 1:1–1:2 bersertifikat kardiologi intensif.

#### 1.3 Diagnostik Jantung Non-Invasif (Ekokardiografi, Treadmill, Holter, ABPM) — Skema `mod_cardio_diag.*`
* **(a) Alur Kerja Klinis / Operasional:** Order CPOE dari poli/bangsal $\rightarrow$ penjadwalan alat $\rightarrow$ pelaksanaan TTE/TEE (*Ekokardiografi*), *Treadmill Stress Test* (protokol Bruce), pemasangan *Holter Monitor* 24–72 jam, atau *ABPM* (tekanan darah ambulatori 24 jam) $\rightarrow$ pembacaan terstruktur oleh Sp.JP + TTE BSrE.
* **(b) Elemen Data Inti:** *LVEF (%)*, dimensi ruang jantung, fungsi katup, **TAPSE & estimasi mPAP/RVSP** (krusial untuk skrining hipertensi pulmonal pasien PPOK/TB!), *Duke Treadmill Score*, beban aritmia/PVC/AF Holter & QTc min/maks 24 jam, rata-rata TD siang/malam ABPM.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **DICOM MWL** & **DICOM US/SR** (klip video ekokardiografi ke PACS/VNA), serta impor **HL7/PDF/XML** dari konsol Treadmill/Holter/ABPM.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Auto-charge per modalitas, kode ICD-9-CM prosedur diagnostik non-invasif, dan lampiran hasil klaim JKN/asuransi/MCU korporasi.
* **(e) Prasyarat Aktivasi:** Dokter Sp.JP berkewenangan RKK diagnostik non-invasif, ruang kedap/treadmill beroksigen & troli emergensi, kalibrasi alat berkala di CMMS/ASPAK.

---

### Klaster 2 — Onkologi & Kanker Paru Terpadu *(Ekstensi Strategis RS Paru!)*

Sebagai RS Khusus Paru yang menangani banyak kasus massa paru, efusi pleura ganas, dan nodul paru, pengembangan Onkologi Paru Terpadu merupakan jalur ekspansi paling strategis bagi UOBK RSD Sidawangi:

#### 2.1 Kemoterapi & Day-Care Sitostatika — Skema `mod_chemo.*`
* **(a) Alur Kerja Klinis / Operasional:** Penegakan diagnosis histopatologi PA & *staging* TNM $\rightarrow$ pemilihan protokol regimen standar (misal Cisplatin/Carboplatin + Pemetrexed/Paclitaxel/Etoposide atau Imunoterapi/Targeted Therapy EGFR/ALK untuk Kanker Paru) $\rightarrow$ perhitungan dosis otomatis $\rightarrow$ verifikasi ganda oleh Dokter Onkologi + Apoteker Onkologi $\rightarrow$ peracikan aseptis di **Cleanroom / BSC (*Biological Safety Cabinet*)** dengan cetak label barcode sitostatika $\rightarrow$ admisi ruang *Day-Care* $\rightarrow$ premedikasi antiemetik/hidrasi $\rightarrow$ **BCMA 2-petugas** saat infus sitostatika + pengawasan ketat tanda **Ekstravasasi / Reaksi Infus** $\rightarrow$ jadwal otomatis siklus berikutnya (misal tiap 21 hari).
* **(b) Elemen Data Inti:** *Staging* TNM & status biomarker (EGFR, ALK, ROS1, PD-L1), **Luas Permukaan Tubuh (BSA Mosteller)**, kalkulator dosis **AUC Calvert** untuk Carboplatin:
  $$\text{Dosis Carboplatin (mg)} = \text{Target AUC} \times (\text{GFR} + 25)$$
  Nomor siklus & hari terapi (`Cycle X of Y, Day Z`), cek prasyarat lab pra-siklus (*ANC/Neutrofil, Trombosit, Hb, eGFR, SGOT/SGPT* — hard/soft-stop bila neutropenia berat!), log pencampuran BSC, dan protokol penawar ekstravasasi.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Integrasi sensor tekanan negatif & *HEPA* ruang pencampuran BSC (cleanroom), printer label ZPL tahan bahan kimia sitotoksik, *Smart Infusion Pump* (DERS/*Dose Error Reduction System*), serta kode **KFA** sitostatika.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Pengajuan **Special CMG / Top-Up Obat Kemoterapi & Obat Kronis** JKN (termasuk verifikasi restriksi Fornas & hasil PA/biomarker di E-Klaim/Apotek Online BPJS!) serta tagihan *day-care*/rawat inap.
* **(e) Prasyarat Aktivasi:** Konsulen Onkologi Paru / Sp.PD-KHOM, Apoteker terlatih *handling cytotoxic*, ruang pencampuran sitostatika bersertifikat & fasilitas limbah B3 sitotoksik (*manifest* Festronik/SIRAJA).

#### 2.2 Radioterapi / OIS (*Oncology Information System*) — Skema `mod_radiotherapy.*`
* **(a) Alur Kerja Klinis / Operasional:** Konsultasi Dokter Spesialis Onkologi Radiasi (Sp.Onk.Rad) $\rightarrow$ **CT Simulator** (pembuatan masker/imobilisasi & penandaan kontur) $\rightarrow$ *Treatment Planning System* (TPS) oleh Fisikawan Medis (*contouring* GTV/CTV/PTV & organ berisiko/OAR seperti jantung, medula spinalis, paru sehat) $\rightarrow$ persetujuan rencana penyinaran $\rightarrow$ eksekusi penyinaran fraksi harian di mesin **LINAC (*Linear Accelerator*)** atau Brakiterapi $\rightarrow$ evaluasi toksisitas kulit/esofagitis/pneumonitis radiasi mingguan $\rightarrow$ ringkasan akhir total dosis (*Completion Summary*).
* **(b) Elemen Data Inti:** Target dosis total (Gray/Gy), jumlah fraksi (misal $30 \times 2\text{ Gy}$), teknik penyinaran (3D-CRT, IMRT, VMAT, SBRT/SRS untuk nodul paru), akumulasi dosis kumulatif per fraksi, verifikasi citra *cone-beam CT* (CBCT/IGRT) harian, serta skor toksisitas radiasi (RTOG/CTCAE).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Standar penuh **DICOM-RT** (`RT Image`, `RT Dose`, `RT Structure Set`, `RT Plan`, `RT Treatment Record`) dan **HL7/IHE-RO** menghubungkan CT Simulator, TPS, OIS, dan mesin LINAC ke PACS/VNA.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Penagihan berbasis teknik penyinaran & jumlah fraksi aktual (klaim radioterapi rawat jalan serial JKN memerlukan validasi kehadiran biometrik FRISTA/sidik jari tiap fraksi + bukti verifikasi fraksi dari OIS!).
* **(e) Prasyarat Aktivasi:** Pembangunan bunker beton perisai radiasi, **Izin Konstruksi & Izin Operasi BAPETEN (BALIS Online)**, Dokter **Sp.Onk.Rad**, **Fisikawan Medis**, **Radioterapis (RTT)**, **PPR Medik**, serta tambahan storage DICOM-RT.

#### 2.3 *Multidisciplinary Tumor Board* (MDT) — Skema `mod_mdt.*`
* **(a) Alur Kerja Klinis / Operasional:** Pengajuan kasus kanker paru/toraks kompleks oleh DPJP ke jadwal rapat MDT mingguan $\rightarrow$ RME otomatis menyusun *MDT Case Packet* (ringkasan klinis, DICOM CT-Thorax/PET, slide foto PA/sitologi, hasil mutasi molekuler, hasil spirometri/fungsi jantung pra-op) $\rightarrow$ diskusi panel multidisiplin (Sp.P, Sp.Onk.Rad, Sp.BTKV/Bedah, Sp.PA, Sp.Rad, Sp.PD-KHOM, Gizi, Paliatif) $\rightarrow$ pencatatan **Konsensus Keputusan MDT** (*Reseksi Bedah vs Kemoradioterapi vs Target/Imunoterapi vs Paliatif*) beserta TTE pimpinan rapat yang langsung mengikat ke CPPT pasien.
* **(b) Elemen Data Inti:** Daftar hadir panelis MDT, *staging* TNM pra- & pasca-MDT, skor performa **ECOG / Karnofsky**, rekomendasi konsensus terstruktur, dan tanggal target eksekusi rencana.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** *Zero-Footprint DICOM Viewer* + viewer *Whole Slide Imaging* (WSI) Patologi Anatomi + video conference internal/tele-MDT (bila melibatkan pengampu RSUP Persahabatan / RSHS).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Menjadi bukti kelayakan klinis tingkat tinggi (*clinical justification*) untuk persetujuan obat kemoterapi mahal / radioterapi / operasi besar di hadapan verifikator BPJS & asuransi.
* **(e) Prasyarat Aktivasi:** Pembentukan Tim MDT Onkologi RS oleh Direktur & SK komite medik.

#### 2.4 *Palliative Care & Pain Clinic* — Skema `mod_palliative.*`
* **(a) Alur Kerja Klinis / Operasional:** Rujukan pasien penyakit lanjut/terminal (kanker paru stadium IV, PPOK sangat berat, gagal napas kronis, TB-RO destruktif tak responsif) $\rightarrow$ asesmen holistik fisik, nyeri, psikososial, dan spiritual $\rightarrow$ penyusunan *Advance Care Planning* (termasuk status **DNR / Gelang Ungu** yang sah secara hukum), manajemen nyeri bertahap WHO (titrasi opioid oral/transdermal/pompa PCA), manajemen sesak refrakter, hingga transisi perawatan paliatif rumah (*home hospice*).
* **(b) Elemen Data Inti:** *Edmonton Symptom Assessment System* (**ESAS**), skor fungsional *Palliative Performance Scale* (**PPS**), log dosis ekuivalen morfin harian (MME), dokumen *Advance Directives* ber-TTE saksi/keluarga, catatan dukungan keluarga/berduka.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Pompa infus *PCA (Patient-Controlled Analgesia)* dan modul *tele-monitoring* gejala di rumah.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket layanan klinik nyeri/intervensi blok saraf, kontrol ketat resep narkotika/opioid kronis, serta dukungan kode diagnosis paliatif `Z51.5` sebagai komorbid iDRG.
* **(e) Prasyarat Aktivasi:** Tim Paliatif Multidisiplin (Dokter tersertifikasi paliatif/anestesi pain, perawat paliatif, psikolog/rohaniwan).

#### 2.5 Kedokteran Nuklir (PET-CT / SPECT / Radiofarmaka) — Skema `mod_nucmed.*`
* **(a) Alur Kerja Klinis / Operasional:** Order *staging* kanker paru/evaluasi nodul paru (*FDG PET-CT*) atau *bone scan* / perfusi paru (*SPECT*) $\rightarrow$ verifikasi prasyarat puasa & kadar GDS pasien ($\le 150\text{--}200\text{ mg/dL}$ sebelum injeksi FDG!) $\rightarrow$ penyiapan & pengukuran aktivitas radiofarmaka ($^{18}\text{F-FDG}$, $^{99\text{m}}\text{Tc}$) di *hot lab* $\rightarrow$ pencatatan jam kalibrasi & injeksi tepat menit $\rightarrow$ waktu tunggu *uptake* di ruang isolasi radiasi pasien $\rightarrow$ akuisisi kamera PET-CT/SPECT $\rightarrow$ pelaporan nilai **SUVmax** (*Standardized Uptake Value*) & fusi anatomi-metabolik.
* **(b) Elemen Data Inti:** Jenis & lot radiofarmaka, aktivitas dosis terinjeksi (MBq/mCi) dan waktu peluruhan, nilai GDS pra-injeksi, metrik SUVmax per lesi, pelacakan limbah radioaktif peluruhan (*decay-in-storage*), serta instruksi proteksi radiasi pasien pulang.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **DICOM NM & PT** (fusi PET-CT di PACS/VNA), integrasi alat *dose calibrator* di *hot lab*, dan sistem pelaporan BAPETEN.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket tarif berbiaya tinggi (pemisahan komponen radiofarmaka dan jasa scan), dukungan top-up/klaim rujukan khusus onkologi JKN/asuransi eksekutif.
* **(e) Prasyarat Aktivasi:** **Izin BAPETEN Kedokteran Nuklir** (fasilitas *hot lab*, tangki limbah radioaktif cair/padat, bunker), **Dokter Sp.KN** (*Kedokteran Nuklir*), Fisikawan Medis, PPR, serta rantai pasok siklotron radiofarmaka.

---

### Klaster 3 — Bedah Subspesialis & Neuro

#### 3.1 Bedah Toraks Kardiovaskular (BTKV) — Skema `mod_btkv.*`
* **(a) Alur Kerja Klinis / Operasional:** Pengembangan lanjutan layanan bedah paru (lobektomi/pneumonektomi VATS/torakotomi, dekortikasi empiema TB, reseksi tumor mediastinum, koreksi trauma dada, akses vaskular AV-shunt kompleks hingga bedah jantung terbuka di masa depan). Mencakup pra-op (uji fungsi paru PFT/DLCO/VO2max, CT angiografi), intra-op IBS (catatan **Mesin Jantung-Paru / *Cardiopulmonary Bypass* (CPB)** bila operasi jantung, teknik VATS/robotik), dan pasca-op di ICU BTKV (pengawasan ketat **Drain Mediastinum / WSD ganda**, *air leak* kuantitatif, perdarahan jam per jam).
* **(b) Elemen Data Inti:** Catatan perfusi CPB (waktu *cross-clamp*, waktu perfusi, suhu hipotermia, ACT, kardioplegia), peta anatomi reseksi segmen paru, ukuran & posisi selang dada, tren output darah WSD per jam (alert merah perdarahan pasca-op masif $> 200\text{ ml/jam}$), dan UDI katup/graft vaskular.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** *Heart-Lung Machine* / monitor perfusi (HL7/serial), *digital chest drainage system* (mengukur aliran kebocoran udara $\text{ml/mnt}$ dan tekanan pleura secara digital), dan kamera VATS HD (DICOM Video).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Pemetaan kode tindakan spesifik bedah toraks/vaskular ICD-9-CM-IM & laterality, konsumsi graft/stapler endoskopi UDI, dan penentuan *Complexity Level* iDRG tinggi.
* **(e) Prasyarat Aktivasi:** Dokter **Sp.BTKV**, perawat instrumen & perfussionis tersertifikasi, ruang OK khusus bertekanan positif/HEPA (dan protokol khusus bila kasus destruksi paru TB aktif), serta ICU khusus pasca-bedah toraks.

#### 3.2 Stroke Center & Bedah Saraf (*Code Stroke*) — Skema `mod_stroke.*`
* **(a) Alur Kerja Klinis / Operasional:** Aktivasi **"Code Stroke"** saat pasien tiba di IGD (atau pre-notifikasi PSC 119) dengan defisit neurologis akut $< 4,5\text{--}24$ jam $\rightarrow$ memicu dua *countdown timer* krusial secara bersamaan:
  1. **Door-to-CT Timer (Target $\le 20\text{--}25$ menit):** Bypass antrean IGD langsung ke CT-Scan Kepala non-kontras (+ CT Angiografi bila curiga oklusi pembuluh besar/LVO) untuk membedakan stroke iskemik vs hemoragik.
  2. **Door-to-Needle Timer (Target $\le 60$ menit):** Evaluasi checklist kriteria inklusi/eksklusi trombolisis intravena (**rt-PA / Alteplase**) $\rightarrow$ pemberian rt-PA bila memenuhi syarat $\rightarrow$ pemantauan neurologis ketat di Stroke Unit / ICU; atau aktivasi *Door-to-Groin* untuk **Trombektomi Mekanik** / operasi kraniotomi evakuasi perdarahan oleh Dokter Bedah Saraf.
* **(b) Elemen Data Inti:** *Last Known Well* (waktu onset presisi!), stempel waktu *door*, *CT start*, *CT read*, *needle/rt-PA*, *groin puncture*; **Skor NIHSS** serial (masuk, 2 jam, 24 jam, pulang); skrining disfagia wajib sebelum makan/minum perawat; skor *modified Rankin Scale* (**mRS**) & Indeks Barthel saat keluar.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Prioritas antrean **DICOM MWL "STAT CODE STROKE"** ke CT-Scan + integrasi **AI Stroke Triage** (deteksi otomatis perdarahan/ASPECTS pada CT kepala on-prem) langsung mengirim notifikasi push ke HP dokter Saraf/Bedah Saraf.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Justifikasi klaim trombolisis rt-PA/trombektomi berbiaya tinggi dan indikator kualitas Stroke Unit nasional/SISRUTE rujukan balik.
* **(e) Prasyarat Aktivasi:** Tim *Code Stroke* 24 jam (Dokter Sp.N/Sp.S, Sp.BS, Sp.Rad), ketersediaan CT-Scan 24 jam siap pakai, stok *emergency* rt-PA di IGD, dan Stroke Unit ber-telemetri.

#### 3.3 Endoskopi GI & Intervensi — Skema `mod_endoscopy.*`
* **(a) Alur Kerja Klinis / Operasional:** Mengakomodasi tindakan saluran cerna (Gastroskopi/EGD, Kolonoskopi, ERCP, ligasi varises, polipektomi) yang melengkapi unit Bronkoskopi menjadi **Pusat Endoskopi Terpadu** dengan efisiensi ruang pulih dan pencucian endoskop (*Automated Endoscope Reprocessor* / AER) bersama.
* **(b) Elemen Data Inti:** Checklist persiapan kolon (skor kebersihan usus *Boston Bowel Preparation Scale*), catatan sedasi, temuan per segmen anatomi GI (esofagus–rektum) menggunakan terminologi terstandar (MST GI), ukuran & lokasi polip/biopsi ke PA, skor *Aldrete* pasca-sedasi.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Enkapsulasi foto/video HD menara endoskopi ke **DICOM VL Photographic/Video** di PACS/VNA, serta pelacakan barcode proses desinfeksi tingkat tinggi (DTT) di mesin AER per scope.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Auto-charge prosedur endoskopi diagnostik vs terapeutik (polipektomi/ERCP/klip hemostasis), bahan habis pakai khusus, dan order PA terintegrasi.
* **(e) Prasyarat Aktivasi:** Dokter Sp.PD-KGEH / Sp.B-KBD, perawat endoskopi tersertifikasi, ruang tindakan & ruang dekontaminasi AER berventilasi standar PPI.

#### 3.4 Urologi & ESWL (*Extracorporeal Shock Wave Lithotripsy*) — Skema `mod_urology.*`
* **(a) Alur Kerja Klinis / Operasional:** Layanan poli urologi, sistoskopi, TURP, URS/PCNL, serta tindakan rawat jalan pemecahan batu ginjal non-invasif (**ESWL**) menggunakan panduan USG/C-Arm fluoroskopi.
* **(b) Elemen Data Inti:** Lokasi & ukuran batu (mm, *Hounsfield Unit* dari CT), **wajib Laterality (Kiri/Kanan/Bilateral)**, parameter mesin ESWL (jumlah gelombang kejut/*shocks*, level energi kV, frekuensi), log pemasangan/jadwal pelepasan **DJ Stent** (*Stent Tracking Alert* agar tidak terlupa di tubuh pasien melebihi batas bulan!), dan hasil *Uroflowmetry*.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** DICOM C-Arm/USG ESWL, integrasi *Uroflowmeter* (kurva Qmax/volume ke PDF/XML), serta modul pengingat otomatis SMS/WhatsApp untuk jadwal cabut DJ Stent.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Validasi kode prosedur ESWL/URS/TURP + *laterality* iDRG dan kontrol frekuensi klaim berulang ESWL sesuai aturan JKN.
* **(e) Prasyarat Aktivasi:** Dokter Sp.U, izin fluoroskopi BAPETEN (jika ESWL memakai panduan C-Arm sinar-X), ruang tindakan ESWL.

---

### Klaster 4 — Ginjal & Pengganti Organ

#### 4.1 Hemodialisa (HD) & CAPD — Skema `mod_dialysis.*`
* **(a) Alur Kerja Klinis / Operasional:**
  * *Hemodialisa:* Pasien GGK rutin tiba $\rightarrow$ **Wajib Verifikasi Biometrik (FRISTA atau Sidik Jari BPJS)** sebelum cetak SEP & mulai tindakan $\rightarrow$ timbang berat badan pra-HD & asesmen akses vaskular (**AV-Shunt / Cimino, CDL, AVG**) $\rightarrow$ inisiasi sesi di jadwal shift mesin HD (Shift 1/2/3 — termasuk pemisahan mesin khusus pasien infeksius **HBsAg+, HCV+, HIV+, atau isolasi TB-RO!**) $\rightarrow$ pemantauan intra-dialitik tiap 30–60 menit (TD, UF rate, komplikasi kram/hipotensi) $\rightarrow$ terminasi, timbang BB pasca-HD, kalkulasi adekuasi **Kt/V**, dan order eritropoietin/besi IV bila sesuai indikasi Hb/feritin.
  * *CAPD:* Pencatatan pelatihan mandiri pasien, pemantauan *exit-site* kateter Tenckhoff, log penggantian cairan per hari (termasuk *PGHD* dari Portal Pasien), serta deteksi dini peritonitis.
* **(b) Elemen Data Inti:** **Dry Weight (Berat Kering target)**, BB pra & pasca-HD, *Ultrafiltration (UF) Goal* & *UF Achieved*, *Blood Flow* ($Q_b$), *Dialysate Flow* ($Q_d$), durasi sesi, heparinisasi (standar/minimal/free), nilai **Kt/V & URR** (*Urea Reduction Ratio*), jenis & status *reuse* dialiser (jika diterapkan sesuai kebijakan RS), status serologi HBsAg/Anti-HCV/HIV berkala, serta resep cairan CAPD bulanan.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **Bidirectional/Unidirectional Mesin HD Interface** (HL7 v2 / protokol serial-TCP mesin Fresenius/Nipro/B.Braun) untuk menarik otomatis $Q_b, Q_d$, tekanan vena/arteri, *UF volume*, dan suhu dialisat langsung ke *HD Flowsheet* tanpa ketik manual perawat; plus pemindai **FRISTA / Fingerprint BPJS**.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Auto-charge sesi HD + BMHP dialiser/bloodline/eritroprotein, validasi biometrik FRISTA/Fingerprint terikat langsung pada klaim rawat jalan HD atau klaim komorbid HD rawat inap, serta pengiriman ke **Indonesian Renal Registry (IRR)** & SATUSEHAT.
* **(e) Prasyarat Aktivasi:** Sertifikasi unit dialisis sesuai standar Kemenkes & Pernefri, **Dokter Penanggung Jawab Konsultan Ginjal Hipertensi (Sp.PD-KGH)** atau dokter umum/Sp.PD bersertifikat pelatihan HD, perawat bersertifikat Mahir Dialisis, sistem pengolahan air **Reverse Osmosis (RO)** termonitor kualitas endotoksin/mikrobiologi berkala di MFK.

---

### Klaster 5 — Respirasi & Diagnostik Lanjutan *(Penguatan Posisi Pusat Rujukan Paru Jabar)*

#### 5.1 *Sleep Lab* / Polisomnografi (PSG) — Skema `mod_sleeplab.*`
* **(a) Alur Kerja Klinis / Operasional:** Skrining awal risiko tidur di Poli Paru/Jantung/THT menggunakan **Epworth Sleepiness Scale (ESS)** & **STOP-Bang** $\rightarrow$ penjadwalan menginap semalam di kamar *Sleep Lab* kedap suara $\rightarrow$ pemasangan sensor *Polysomnography* (EEG, EOG, EMG, aliran napas hidung/mulut, sabuk gerak dada/perut, SpO2, mikrofon dengkuran, posisi tubuh, kamera video malam) $\rightarrow$ skoring rekaman tidur oleh teknisi/dokter Sp.P konsultan tidur $\rightarrow$ sesi **Titrasi CPAP / BiPAP** (untuk menentukan tekanan $\text{cmH}_2\text{O}$ optimal menghilangkan apneu dan mendengkur) $\rightarrow$ pemantauan jarak jauh kepatuhan CPAP di rumah (*tele-monitoring* kartu SD/modem CPAP).
* **(b) Elemen Data Inti:** Total Sleep Time (TST), *Sleep Efficiency*, **AHI (*Apnea-Hypopnea Index*)** dengan klasifikasi keparahan **OSA (*Obstructive Sleep Apnea*)**: Normal ($< 5$), Ringan ($5\text{--}14$), Sedang ($15\text{--}29$), Berat ($\ge 30$/jam); *Oxygen Desaturation Index* (ODI), nadir SpO2, posisi dominan apneu, serta resep tekanan titrasi CPAP/AutoPAP/BiPAP.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Impor laporan terstruktur & ringkasan grafik *hypnogram* (**EDF+ / HL7 / PDF**) dari konsol PSG + arsip video tidur terkompresi H.265 ke VNA/PACS + API perangkat CPAP pasien (*tele-adherence*).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket kamar diagnostik *Sleep Study* semalam (terpisah dari rawat inap akut biasa atau sebagai prosedur diagnostik spesialistik), sewa/paket alat CPAP uji coba, dan pelaporan kode diagnosis `G47.33`.
* **(e) Prasyarat Aktivasi:** Dokter Sp.P / Sp.N / Sp.THT-KL dengan pelatihan kedokteran tidur (*Sleep Medicine*), teknisi PSG malam, kamar kedap suara ber-AC tenang & kamera IR aman privasi, serta tambahan kapasitas storage PACS untuk video semalam.

#### 5.2 *Pulmonary Function Testing* (PFT) Lengkap (*Body Plethysmography, DLCO, CPET*) — Skema `mod_pft_adv.*`
* **(a) Alur Kerja Klinis / Operasional:** Ekspansi jauh melampaui spirometri dasar untuk evaluasi **penyakit paru interstisial (ILD)**, fibrosis pasca-TB berat, emfisema, hipertensi pulmonal, dan penilaian kelaikan operasi reseksi paru (*pre-resection pneumonectomy*):
  1. **Body Plethysmography (Bilik Kedap Udara):** Mengukur volume paru absolut (**TLC, RV, FRC**) & resistensi saluran napas ($R_{\text{aw}}$, $sG_{\text{aw}}$) untuk membedakan restriksi sejati vs hiperinflasi (*air trapping*).
  2. **DLCO (*Diffusing Capacity of the Lungs for Carbon Monoxide*):** Mengukur kapasitas transfer gas membran alveolar-kapiler (penting mendeteksi dini toksisitas paru obat, fibrosis, atau kelainan vaskular paru).
  3. **CPET (*Cardiopulmonary Exercise Testing*):** Uji latih sepeda statis/treadmill berbeban bertahap dengan masker metabolik & EKG 12-lead untuk menentukan $\text{VO}_2\text{ max}$, *anaerobic threshold* (AT), serta penyebab sesak napas yang tak terjelaskan (paru vs jantung vs dekondisi).
* **(b) Elemen Data Inti:** Nilai aktual, prediksi **GLI**, **Z-Score**, dan **LLN** untuk `TLC, RV, RV/TLC, FRC, DLCO_adj` (dikoreksi terhadap **kadar Hemoglobin** terkini dari LIS!), `KCO (DLCO/VA)`, $\text{VO}_2\text{ peak}$ ($\text{ml/kg/mnt}$ & $\%$ prediksi), $\text{VE/VCO}_2\text{ slope}$, serta kurva 9-panel Wasserman CPET.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **HL7 v2 / XML / DICOM Structured Report & Waveform** dari perangkat *MasterScreen Body/Diffusion/CPET* terintegrasi otomatis ke RME tanpa salah ketik angka prediksi.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Penagihan terpisah per modalitas diagnostik lanjutan + integrasi kode tindakan ICD-9-CM untuk evaluasi pra-bedah BTKV/Onkologi Paru.
* **(e) Prasyarat Aktivasi:** Dokter Sp.P konsultan fisiologi respirasi, teknisi PFT terlatih, kalibrasi harian *3-Liter Syringe* & kalibrasi gas CO/He/O2 tercatat di log QC sistem, serta suplai gas medis uji khusus.

#### 5.3 Lab Biomolekuler, PCR / NGS / *Whole Genome Sequencing* (WGS) & Biobank — Skema `mod_genomics.*`
* **(a) Alur Kerja Klinis / Operasional:** Penerimaan sampel dahak/isolat *M. tuberculosis*, biopsi tumor paru, atau darah EDTA $\rightarrow$ alur pelacakan ekstraksi DNA/RNA $\rightarrow$ amplifikasi PCR / sekuensing **NGS / WGS** (baik untuk **WGS resistensi obat TB-XDR** dalam hitungan hari maupun panel mutasi **EGFR/ALK/KRAS/ROS1/BRAF** kanker paru serta panel farmakogenomik **NAT2/G6PD**) $\rightarrow$ bioinformatika pelaporan varian klinis (*Variant Call Format* / VCF ringkas) $\rightarrow$ pengiriman sampel sisa ter-pseudonimisasi ke **Biobank / Biorepositori** RS dengan *Broad/Specific Informed Consent* pasien.
* **(b) Elemen Data Inti:** ID sampel Biobank ter-barcode (lokasi rak/box/freezer $-80^\circ\text{C}$ atau tangki nitrogen cair), skor kualitas DNA/RNA (RIN, konsentrasi), tabel mutasi genetik gen target (*rpoB, katG, inhA, gyrA, rrs, atpE, Rv0678* untuk Bedaquiline; atau *EGFR exon 19/21/T790M* untuk kanker paru), serta penanda *Consent* riset & **Material Transfer Agreement (MTA)**.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Interfacing **LIS Molekuler** (mesin PCR real-time, sequencer Illumina/Oxford Nanopore) + **FHIR `MolecularSequence` / `DiagnosticReport` Genomics** + sinkronisasi **BGSi (*Biomedical & Genome Science Initiative*) Kemenkes**.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Pemisahan tegas antara tes diagnostik klinis berbayar/terklaim (misal pemeriksaan EGFR/PCR) vs spesimen hibah riset/program BGSi (Rp0 ke pasien); integrasi peringatan farmakogenomik langsung ke **CDSS CPOE**.
* **(e) Prasyarat Aktivasi (Kepatuhan Regulasi Ketat):** Laboratorium BSL-2+/BSL-3 untuk ekstraksi kultur TB, Dokter **Sp.MK / Sp.PA / Konsultan Genetik**, persetujuan **Komite Etik Penelitian**, serta kepatuhan mutlak **UU No. 17 Tahun 2023 Pasal 339 & PP No. 28 Tahun 2024 Pasal 529, 1021–1022** bahwa **data genomik & spesimen biobank wajib disimpan di wilayah Indonesia** dan dilarang dikirim ke luar negeri tanpa MTA dan izin Menteri Kesehatan!

#### 5.4 *Hyperbaric Oxygen Therapy* (HBOT) — Skema `mod_hbot.*`
* **(a) Alur Kerja Klinis / Operasional:** Rujukan pasien indikasi medis (luka kaki diabetik kronis, radionekrosis pasca-radioterapi, keracunan CO, emboli gas, tuli mendadak, *crush injury*, atau rehabilitasi kebugaran penyelam/pekerja) $\rightarrow$ **Skrining Kontraindikasi Mutlak Pra-Kompresi** oleh dokter hiperbarik (wajib foto toraks untuk menyingkirkan **Pneumotoraks Tak Tertangani**, cek status obat **Bleomycin/Doxorubicin**, cek GDS pasien DM, dan pemeriksaan membran timpani/ekualisasi telinga) $\rightarrow$ sesi ruang terapi bertekanan **2,0 s.d. 2,4 ATA** (durasi 90–120 menit dengan jeda *air-break* untuk cegah toksisitas oksigen) $\rightarrow$ pemantauan kontinyu tanda toksisitas oksigen SSP (kedutan wajah, tinnitus, gangguan visual, kejang) dan barotrauma telinga/sinus $\rightarrow$ dekompresi aman & evaluasi pasca-sesi.
* **(b) Elemen Data Inti:** Checklist keras **Hard-Stop Kontraindikasi Pneumotoraks** (mengacu *Boyle's Law* — gas terperangkap mengembang saat dekompresi menjadi *tension pneumothorax* fatal!), tekanan target (**ATA**), grafik waktu kompresi–isobarik–dekompresi, jadwal *air-break*, kadar O2 ruang chamber (pencegahan bahaya kebakaran), suhu/kelembaban chamber, dan jumlah sesi paket terapi.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Logger PLC/sensor tekanan ATA & kadar O2 ruang hiperbarik + monitor TTV khusus hiperbarik (*hyperbaric-rated ECG/SpO2/NIBP*) + CCTV pemantau pasien.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket sesi HBOT per kali/seri (indikasi medis ditanggung JKN/BPJSTK JKK vs paket kebugaran/estetika berbayar umum non-JKN).
* **(e) Prasyarat Aktivasi:** Dokter bersertifikat **Kesehatan Penyelaman & Hiperbarik**, operator chamber berlisensi, perawat hiperbarik, sertifikasi bejana tekan K3 Disnaker, dan protokol keselamatan kebakaran O2 ketat.

---

### Klaster 6 — Ibu-Anak & Layanan Khusus

#### 6.1 NICU Level III & PICU (*Ekspansi Intensif Neonatus & Pediatrik Lanjutan*) — Skema `mod_nicu_picu.*`
* **(a) Alur Kerja Klinis / Operasional:** Peningkatan kapasitas dari Perinatologi/NICU dasar menuju **NICU Level III** (bayi prematur ekstrem $< 1.000\text{ gram}$ / usia gestasi $< 28$ minggu yang membutuhkan ventilasi mekanis konvensional/HFO, surfaktan, nutrisi parenteral total/TPN, dan skrining ROP) dan **PICU** komprehensif (pasca-bedah anak kompleks, gagal napas pediatrik berat, sepsis syok anak).
* **(b) Elemen Data Inti:** Perhitungan otomatis dosis berat badan harian/koreksi (*dosing weight*), kalkulator **TPN (*Total Parenteral Nutrition*)** presisi miligram/elektrolit/osmolaritas per ml, grafik kurva pertumbuhan prematur **Fenton**, manajemen akses **Umbilical Catheter (UVC/UAC)** & PICC, jadwal skrining **ROP (Retinopathy of Prematurity)** & **OAE/BERA pendengaran**, serta skor **PEWS/SNAPPE-II**.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Integrasi **IEEE 11073 SDC / HL7** untuk Inkubator intensif (suhu udara/kulit, kelembaban RH%), Ventilator neonatal/HFO, *Syringe Pump* mikro-laju ($\ge 0,1\text{ ml/jam}$), dan monitor SpO2 *dual-site* (pre- & post-duktal).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Ruang intensif `is_kris_exempt = true`, pelaporan Aplicares NICU/PICU, serta klaim klaim bertingkat iDRG/top-up alat bantu napas & surfaktan bayi baru lahir.
* **(e) Prasyarat Aktivasi:** Dokter **Sp.A(K) Neonatologi** & **Sp.A(K) ERIA (Pediatri Gawat Darurat)**, rasio perawat 1:1 terlatih NICU/PICU, ruang ber-HEPA, dan ketersediaan fasilitas TPN steril di farmasi.

#### 6.2 Klinik Tumbuh Kembang Anak Terpadu — Skema `mod_child_dev.*`
* **(a) Alur Kerja Klinis / Operasional:** Layanan multidisiplin satu atap (Sp.A Tumbuh Kembang, Sp.KFR, Terapis Wicara, Okupasi Terapi, Fisioterapis Pediatrik, Psikolog Anak) untuk deteksi dan intervensi dini *stunting*, gangguan spektrum autisme (ASD), ADHD, keterlambatan bicara, dan *cerebral palsy*.
* **(b) Elemen Data Inti:** Instrumen skrining **KPSP**, **Denver II**, **M-CHAT-R/F** (autisme), grafik Z-score WHO longitudinal, program terapi individual (*Individualized Family Service Plan*), log sesi terapi seri dan catatan perkembangan kemajuan motorik/bahasa.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Terhubung dengan modul Rehabilitasi Medik, Portal Orang Tua (unggah video perkembangan anak di rumah sebagai *PGHD*), dan SATUSEHAT Kesehatan Anak.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket sesi terapi multidisiplin reguler vs kontrol batasan frekuensi rehabilitasi medik JKN.
* **(e) Prasyarat Aktivasi:** Tim terpadu Tumbuh Kembang Anak dan ruang terapi ramah anak berstandar ergonomi pediatrik.

#### 6.3 Klinik Fertilitas / IVF *(Opsional Ekspansi Layanan Khusus)* — Skema `mod_ivf.*`
* **(a) Alur Kerja Klinis / Operasional:** Registrasi **Pasangan Suami-Istri Terikat** (*Couple Record Linkage* wajib sah secara hukum/akta nikah sesuai regulasi RI — larangan donor pihak ketiga), siklus stimulasi ovarium & pemantauan folikel USG serial, analisis sperma, pencatatan laboratorium embriologi (OPU/oocyte pick-up, ICSI/IVF, *embryo grading*, kriopreservasi dalam tangki LN2), hingga *embryo transfer* & tes kehamilan.
* **(b) Elemen Data Inti:** *Electronic Witnessing* (pelacakan barcode/RFID cawan petri & straw gamet untuk menjamin **0% kesalahan tertukar embrio/sperma**!), jadwal protokol hormon harian, foto perkembangan embrio hari ke-1 s.d. ke-5, log lokasi tangki kriopreservasi & masa perpanjangan kontrak penyimpanan tahunan.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** USG ginekologi 3D/4D (DICOM), sistem RFID/Barcode *Witnessing* lab embriologi, serta sensor suhu tangki nitrogen cair.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Sepenuhnya layanan non-JKN/eksekutif dengan paket siklus bertahap (pra-stimulasi, OPU, lab embriologi, transfer, sewa penyimpanan tahunan embrio).
* **(e) Prasyarat Aktivasi:** **PP No. 28 Tahun 2024** ketentuan pelayanan reproduksi berbantu (khusus pasangan suami istri sah), Dokter Sp.OG(K) FER, Embriolog klinis, ruang lab bersih bertekanan positif bebas VOC.

#### 6.4 Klinik Geriatri Terpadu — Skema `mod_geriatric.*`
* **(a) Alur Kerja Klinis / Operasional:** Pelayanan khusus warga lanjut usia (termasuk banyak pasien PPOK/TB kronis usia lanjut di wilayah Cirebon) dengan konsep *One-Stop Multidisciplinary Comprehensive Geriatric Assessment (CGA)* sehingga lansia tidak perlu mengantre berpindah ke 4 poliklinik berbeda.
* **(b) Elemen Data Inti:** Form **P3G (*Pengkajian Paripurna Pasien Geriatri*)** terstruktur: status fungsional (**Indeks Barthel & IADL Lawton**), skrining kognitif (**MMSE / MoCA-Ina**), status psikis (**GDS-15**), status nutrisi (**MNA — Mini Nutritional Assessment**), skrining sarkopenia/frailty, serta **Review Polifarmasi (Beers Criteria / STOPP-START)** di CDSS farmasi untuk memangkas beban obat berlebih.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Terhubung ke CDSS polifarmasi CPOE, modul Rehabilitasi Medik/Respirasi, dan **mode *Caregiver Proxy*** di Portal Pasien (memudahkan anak/keluarga memantau jadwal obat & kontrol lansia).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Dukungan klaim layanan geriatri terpadu & pelaporan status fungsional/frailty untuk stratifikasi risiko rawat inap iDRG.
* **(e) Prasyarat Aktivasi:** Tim Terpadu Geriatri (Sp.PD-KGer / Sp.PD terlatih geriatri, Sp.KFR, Apoteker, Gizi, Perawat Geriatri) sesuai standar PMK penyelenggaraan geriatri RS & aksesibilitas lansia.

#### 6.5 Klinik Luka Kronis (*Wound Care*) & Estetika Medis — Skema `mod_wound_aesthetic.*`
* **(a) Alur Kerja Klinis / Operasional:** Penanganan terstruktur luka kronis (ulkus kaki diabetik, dekubitus, luka pasca-operasi toraks/WSD kompleks, **luka skrofuloderma/TB kutis**), disertai layanan komersial *Estetika Medis/Dermatologi* untuk menguatkan pendapatan BLUD non-JKN.
* **(b) Elemen Data Inti:** Pengukuran serial panjang $\times$ lebar $\times$ kedalaman luka (cm), tipe jaringan dasar (nekrotik, slough, granulasi, epitelisasi), skala **TIME** & **Bates-Jensen Wound Assessment**, foto serial dengan penggaris kalibrasi skala warna (*wound photography* berenkripsi akses terbatas), serta pencatatan jenis balutan modern (*hydrocolloid, alginate, silver dressing, NPWT/VAC*).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Kamera klinis/tablet dengan konversi **DICOM Visible Light Photography**, mesin **NPWT (*Negative Pressure Wound Therapy*)**, atau laser dermatologi/estetika (log parameter energi Joule/panjang gelombang).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Pemisahan tegas *billing* medis JKN (perawatan luka kronis sesuai paket/komorbid) vs layanan *Estetika Non-JKN* (terkena pemetaan PPN sesuai ketentuan perpajakan berlaku bila non-pelayanan kesehatan esensial!).
* **(e) Prasyarat Aktivasi:** Dokter Sp.DVE / Sp.B / perawat tersertifikasi perawatan luka (*WOCN / Certified Wound Care Nurse*), persetujuan foto klinis khusus dalam *Informed Consent* (UU PDP).

#### 6.6 Bank Jaringan & Kesiapan Transplantasi Organ/Paru — Skema `mod_transplant.*`
* **(a) Alur Kerja Klinis / Operasional:** Kesiapan jangka panjang (horizon 2032–2036+) sebagai bagian jejaring pengampuan nasional atau penyimpanan jaringan (kornea, tulang, membran amnion untuk luka, hingga kesiapan koordinasi pra/pasca-transplantasi paru/ginjal). Mencakup evaluasi kecocokan **HLA typing & crossmatch**, daftar tunggu terhubung sistem nasional, manajemen tim donor-resipien terpisah, dan pemantauan imunosupresi pasca-transplantasi jangka panjang (termasuk kewaspadaan reaktivasi TB laten pada pasien imunosupresi!).
* **(b) Elemen Data Inti:** Profil imunologi **HLA (A, B, DR, DQ)**, skor prioritas penerima (*LAS / Lung Allocation Score* atau skor alokasi ginjal), log *cold ischemia time* (jam:menit), pelacakan barcode jaringan/graft (*ISBT 128*), dan kadar obat imunosupresan serial (*Tacrolimus/Cyclosporine TDM*).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Integrasi LIS Imunologi/HLA + TDM Farmakokinetik + pelaporan registrasi transplantasi Kemenkes.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Manajemen episode kompleks berbiaya tinggi dan klaim imunosupresan kronis jangka panjang.
* **(e) Prasyarat Aktivasi:** Kepatuhan ketat **UU No. 17 Tahun 2023 & PP No. 28 Tahun 2024** (larangan komersialisasi organ/jaringan, persetujuan etik & komite transplantasi RS/nasional), fasilitas penyimpanan bank jaringan tervalidasi suhu.

---

### Klaster 7 — Ekspansi Bisnis BLUD, Okupasi & Pendidikan *(Strategis di Koridor Industri Rebana Jabar!)*

#### 7.1 *Medical Check-Up* (MCU) Korporasi & Kesehatan Kerja / Okupasi — Skema `mod_mcu.*`
* **(a) Alur Kerja Klinis / Operasional:** Memanfaatkan lokasi strategis RSD Sidawangi di **Kawasan Metropolitan Industri Rebana** (Cirebon–Indramayu–Majalengka–Kuningan–Subang–Sumedang) yang dipenuhi pabrik semen, tekstil, pelabuhan, energi, dan manufaktur:
  * **Alur Massal Korporasi:** Pembuatan Kontrak/PKS Perusahaan & Paket MCU (Pra-Kerja, Berkala Tahunan, Khusus Paparan Debu/Bising/Kimia) $\rightarrow$ impor daftar karyawan via template aman $\rightarrow$ *batch registration* dengan penjadwalan slot harian agar tidak menumpuk di loket pasien sakit $\rightarrow$ sirkuit pemeriksaan terpadu (Lab darah/urine, Foto Toraks/AI CAD TB, **Spirometri Okupasi**, **Audiometri Nada Murni**, EKG, Visus/Buta Warna, Fisik Dokter **Hiperkes / Sp.Ok**) $\rightarrow$ penerbitan **Sertifikat Kelaikan Kerja (*Fit to Work / Fit with Note / Temporary Unfit / Unfit*)** dan laporan rekap agregat ke perusahaan.
  * **Alur Penyakit Akibat Kerja (PAK) Paru (Keunggulan Khas Sidawangi!):** Penemuan kecurigaan **Silikosis, Asbestosis, Pneumokoniosis, Asma Akibat Kerja, Bisinosis, atau TB Akibat Kerja pada Nakes/Pekerja** $\rightarrow$ asesmen 7 langkah diagnosis PAK oleh Sp.Ok/Sp.P $\rightarrow$ penerbitan formulir penjaminan PAK ke **BPJS Ketenagakerjaan**.
* **(b) Elemen Data Inti:** ID Perusahaan & Kode Departemen/Area Pajanan (debu silika, asbes, kapas, kebisingan dB, pelarut organik), paket pemeriksaan, status kesimpulan kelaikan kerja, nilai tren **Spirometri & Audiometri tahunan pekerja** (*baseline vs tahun N* untuk deteksi dini *Standard Threshold Shift* pendengaran atau penurunan $\text{FEV}_1$ tahunan berlebih!), serta flag **Dugaan PAK**.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Impor otomatis hasil **Spirometri** (ATS/ERS & GLI), **Audiometri** (250–8000 Hz kanan/kiri), **EKG**, Lab/LIS, dan PACS/AI CAD Toraks; plus **Portal HRD Perusahaan Terproteksi UU PDP** (HRD **HANYA** dapat melihat status *Fit/Unfit* + rekomendasi penyesuaian kerja serta laporan statistik agregat teranonimisasi — **dilarang keras** membuka diagnosis rinci individu tanpa persetujuan eksplisit karyawan!).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** *Batch Corporate Invoicing* (penagihan tagihan gabungan per PKS perusahaan + faktur pajak/termin piutang korporasi) + bridging **e-PLKK BPJS Ketenagakerjaan** untuk kasus PAK / JKK!
* **(e) Prasyarat Aktivasi:** Dokter bersertifikat **Hiperkes Kemnaker** dan/atau **Dokter Spesialis Kedokteran Okupasi (Sp.Ok)**, ruang MCU terpisah dari area tunggu pasien infeksius/TB aktif (menjamin keamanan pekerja sehat yang ikut MCU!), alat spirometer & audiometer terkalibrasi, serta Perjanjian Kerja Sama (PKS) BLUD.

#### 7.2 Klinik Eksekutif / Paviliun Non-JKN & *Medical Wellness* — Skema `mod_executive.*`
* **(a) Alur Kerja Klinis / Operasional:** Mengoptimalkan pendapatan mandiri BLUD melalui layanan jalur cepat (*zero-queue VIP*), pemilihan dokter langsung oleh pasien, ruang tunggu eksklusif, *concierge* pendamping dari registrasi hingga farmasi/pembayaran *cashless* di tempat (EDC/QRIS/asuransi swasta/TPA), serta program *Wellness* (berhenti merokok eksekutif, kebugaran kardiorespirasi, skrining kanker paru dini LDCT/*Low-Dose CT*).
* **(b) Elemen Data Inti:** Pemisahan *encounter class* (`EXECUTIVE / NON_JKN`), janji temu slot khusus, preferensi fasilitas kamar VIP/VVIP, serta pelacakan paket *wellness* & *loyalty/membership* tanpa melanggar etika medis.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Terhubung dengan **Portal Pasien**, bridging TPA asuransi swasta (**AdMedika, Mandiri Inhealth, Owlexa**), serta integrasi **ECR-EDC / SNAP BI** untuk pembayaran instan.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Tarif layanan khusus BLUD (Perda/Pergub/SK Direktur) di luar plafon JKN, tanpa subsidi silang negatif ke layanan KRIS, dengan *patient-friendly invoice* transparan.
* **(e) Prasyarat Aktivasi:** Penetapan tarif layanan eksekutif dalam regulasi BLUD Pemprov Jabar, pemisahan jalur antrean fisik yang jelas agar tidak mengganggu hak pelayanan pasien JKN.

#### 7.3 *Home Care* & *Hospital-at-Home* (H@H) — Skema `mod_homecare.*`
* **(a) Alur Kerja Klinis / Operasional:** Perpanjangan asuhan dari bangsal RS ke rumah pasien untuk kasus: pasien pasca-perawatan paru/PPOK dengan ketergantungan oksigen rumah, rehabilitasi pasca-stroke/orthopedi, perawatan luka kronis/trakeostomi, paliatif, serta pasien **TB-RO** yang membutuhkan observasi efek samping atau injeksi/kunjungan rumah. Tim bergerak (perawat/fisioterapis/dokter) membawa tablet *mobile offline-capable* untuk mencatat TTV, tindakan, dan memberikan obat/alkes di rumah, terhubung ke *Virtual Ward* di RS.
* **(b) Elemen Data Inti:** Koordinat GPS kunjungan (*geotagging* verifikasi kunjungan), rencana kunjungan berkala, pemantauan perangkat rumah (konsentrator O2, *pulse oximeter*, *smart inhaler* — PGHD/RPM), skor risiko jatuh lingkungan rumah, dan tanda tangan digital keluarga pada tiap sesi kunjungan.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Aplikasi mobile **Offline-First** (sinkronisasi TLS ke server RS), perangkat *Bluetooth Pulse Oximeter / Portable ECG / Smart Inhaler* via **FHIR `Observation`**, serta printer mini portabel/kwitansi digital QRIS.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Paket kunjungan *Home Care* + biaya transportasi/jarak zona (non-JKN/asuransi/dana program Pemprov/hibah TB-RO).
* **(e) Prasyarat Aktivasi:** SK Tim *Home Care* RS, kendaraan operasional medis, protokol keselamatan petugas di lapangan (*panic button* lokasi), dan *Informed Consent* perawatan di rumah.

#### 7.4 *Travel Medicine* & Vaksinasi Internasional (**e-ICV** / Haji & Umrah) — Skema `mod_travel_vac.*`
* **(a) Alur Kerja Klinis / Operasional:** Pelayanan vaksinasi Meningitis (wajib Umrah/Haji), Influenza, Pneumokokus (sangat dianjurkan untuk pasien PPOK/Asma/Lansia!), Yellow Fever, serta konsultasi kesehatan perjalanan. Meliputi skrining kelayakan vaksin (riwayat alergi/kehamilan/kontraindikasi), verifikasi data paspor (nama persis paspor!), pemberian vaksin dengan pemindaian **Nomor Batch & Kedaluwarsa Cold-Chain**, observasi KIPI 15–30 menit, dan penerbitan sertifikat digital **e-ICV (*Electronic International Certificate of Vaccination*)**.
* **(b) Elemen Data Inti:** Nomor Paspor aktif & masa berlaku, jenis vaksin & kode **KFA**, nomor batch/lot pabrik, suhu kulkas vaksin (*cold-chain IoT log*), tanggal berlaku sertifikat, nomor registrasi **e-ICV**, dan catatan kejadian ikutan pasca-imunisasi (**KIPI**).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Sensor suhu kulkas vaksin *real-time* (alert SMS/WA bila suhu keluar $2\text{--}8^\circ\text{C}$!), pemindai barcode 2D paspor/vial vaksin, dan integrasi API ke **Sinkarkes Kemenkes** serta **SATUSEHAT Mobile** (agar sertifikat e-ICV langsung muncul di HP jemaah!).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Pembayaran langsung pasien umum / biro perjalanan travel umrah (pembayaran QRIS/VA Bank BJB) + pelaporan stok vial vaksin ke farmasi.
* **(e) Prasyarat Aktivasi:** Izin penyelenggaraan vaksinasi internasional & penerbitan ICV dari **Balai Kekarantinaan Kesehatan / Direktorat Surveilans & Karantina Kesehatan Kemenkes (Sinkarkes)**, dokter pelaksana terlatih *travel medicine*, dan rantai dingin vaksin tervalidasi.

#### 7.5 RS Pendidikan / *Academic Medical Center* — Skema `mod_academic.*`
* **(a) Alur Kerja Klinis / Operasional:** Jika UOBK RSD Sidawangi berkembang menjadi RS Pendidikan Utama/Satelit (bekerja sama dengan FK di Jawa Barat seperti Unpad/UGJ Cirebon/Unisba untuk stase Pulmonologi, Bedah, Penyakit Dalam, Anak, dll.), SIMRS wajib memisahkan hak klinis **Peserta Didik (Co-Ass / Dokter Muda & PPDS / Residen)** dari Dokter Penanggung Jawab Pelayanan (**DPJP**).
  * Peserta didik dapat menyusun draf Asesmen Awal, CPPT, dan rencana order/e-Resep, namun **status dokumen tetap `Draft / Pending Supervisor Co-Sign`** — tidak dapat dieksekusi oleh farmasi/penunjang maupun dikunci sebagai catatan legal sebelum **DPJP pembimbing melakukan peninjauan dan membubuhkan *Co-Sign* TTE** (sesuai ketentuan keselamatan pasien RS Pendidikan!).
* **(b) Elemen Data Inti:** Atribut peran akademik (`student_level`: Co-Ass / Residen Yunior / Residen Senior / Fellow), `supervisor_dpjp_id`, status `cosign_required / cosigned_at`, waktu respons supervisi DPJP, **Logbook Kasus & Prosedur Klinis Digital** peserta didik (otomatis terisi dari kasus yang mereka tangani setelah di-*cosign* DPJP, teranonimisasi saat diekspor ke fakultas!), serta modul **eCRF (*Electronic Case Report Form*)** uji klinis.
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** Kebijakan **Cerbos/OPA RBAC+ABAC** di Keycloak (hak baca dibatasi hanya pada pasien stase terkait dan dilarang mengekspor PII), serta integrasi *pseudonymized export* untuk *Clinical Trial / Disease Registry*.
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Catatan klinis dan klaim iDRG tetap menempel pada **DPJP penanggung jawab hukum**; *co-sign* DPJP menjadi syarat validitas klaim "No RME, No Claim".
* **(e) Prasyarat Aktivasi:** Penetapan sebagai **RS Pendidikan** (sesuai UU 17/2023, PP 28/2024, dan PMK 6/2026), Perjanjian Kerja Sama (PKS) dengan Fakultas Kedokteran, Komite Koordinasi Pendidikan (Komkordik), dan Komite Etik Penelitian.

#### 7.6 *Mobile Respiratory Clinic* / Bus Rontgen & TCM Keliling TB — Skema `mod_mobile_clinic.*`
* **(a) Alur Kerja Klinis / Operasional:** Unit layanan bergerak (*Bus/Van X-Ray Digital + Unit TCM GeneXpert portabel/pengumpulan dahak + pemeriksaan fisik & spirometri lapangan*) untuk penemuan kasus aktif (**Active Case Finding / ACF**) TB & penyakit paru kerja di pabrik **Kawasan Industri Rebana**, pesantren, lapas, dan desa terpencil di Ciayumajakuning — berfungsi di lapangan bahkan **saat sinyal seluler lemah atau putus (*Disconnected Edge Operation*)**.
  * Tim melakukan pendaftaran cepat di lapangan (scan e-KTP / input NIK) $\rightarrow$ foto toraks di dalam bus $\rightarrow$ **AI CAD Chest X-Ray lokal di edge server bus** langsung memberi skor kecurigaan TB dalam $< 30$ detik $\rightarrow$ peserta dengan skor curiga TB langsung diambil dahak pot berbarcode untuk pemeriksaan **TCM GeneXpert** di tempat atau di RS $\rightarrow$ saat bus mendapat sinyal 4G/5G/Starlink atau tiba kembali di garasi RS, seluruh data pasien, citra DICOM, dan hasil TCM melakukan **Sinkronisasi Batch Terenkripsi** ke *Primary Server* RSD Sidawangi dan **SITB/SATUSEHAT**.
* **(b) Elemen Data Inti:** ID Kegiatan Lapangan / Kode Lokasi Acara (Pabrik/Kecamatan/Desa), antrean lokal sementara (`edge_local_id`), hasil skrining gejala TB, citra & tag DICOM X-Ray portabel, skor AI CAD CXR lokal, barcode sampel sputum, dan status rekonsiliasi EMPI saat sinkronisasi ke server pusat (mencegah duplikasi NoRM bila peserta ternyata pernah berobat ke RSD Sidawangi!).
* **(c) Kebutuhan Interfacing Alat Medis / Standar:** **Edge Node Lokal di Bus** (server mini tangguh dengan enkripsi disk penuh **LUKS2 + TPM 2.0**, SQLite/PostgreSQL lokal + Orthanc mini + kontainer AI CAD CXR + **mTLS** saat sinkronisasi balik ke server pusat RS via 4G/5G/Starlink), terhubung dengan X-Ray portabel DR (DICOM) dan mesin GeneXpert portabel (ASTM/HL7).
* **(d) Integrasi Billing / Casemix iDRG / Bridging:** Dukungan pendanaan program hibah Kemenkes / Dinkes Prov Jabar / CSR / kontrak skrining perusahaan (non-klaim JKN per kunjungan biasa) + otomatisasi pelaporan **SITB Terduga TB-06** & **Dinkes Kab/Kota**.
* **(e) Prasyarat Aktivasi:** Izin operasional pesawat sinar-X bergerak (*mobile X-Ray*) dari **BAPETEN**, perisai timbal bodi kendaraan, PPR lapangan, perizinan kegiatan ACF bersama Dinkes Kab. Cirebon/Wilayah III, serta SOP keamanan fisik & siber perangkat *edge* (kunci enkripsi & pengawasan akses UU PDP).

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Sebagai blueprint referensi lintas dekade (*North Star & Plug-and-Play Catalog*), seluruh fitur benchmark dan 20+ modul ekspansi masa depan dalam dokumen ini hanya dapat terwujud mulus apabila disinkronkan secara disiplin dengan seluruh 8 dokumen domain lainnya (`01` s.d. `08`):

### 1. Sinkronisasi dengan Domain Regulasi, Hukum & Akreditasi (`01-regulasi-hukum-rme-pdp-akreditasi.md`)
* **Kepatuhan Perizinan Spesifik Sebelum Aktivasi Modul:** Fitur *flag* aktivasi pada SIMRS wajib mengunci pengaktifan modul berisiko tinggi sampai nomor izin resmi diunggah dan masih berlaku: **BAPETEN BALIS Online** (Cath Lab, Radioterapi, Kedokteran Nuklir, ESWL C-Arm, Bus Mobile X-Ray), **Kemenkes/Sinkarkes** (e-ICV Travel Medicine), **Kemnaker Hiperkes** (MCU Okupasi/PAK), **Komite Etik & MTA** (Biobank/WGS — larangan transfer sampel/genomik keluar RI sesuai UU 17/2023 Ps. 339 & PP 28/2024), **Larangan Donor Pihak Ketiga IVF**, serta penetapan **RS Pendidikan** (*co-sign* DPJP).
* **Klasifikasi Kemampuan Layanan (PMK 6/2026) & SaMD (KMK 951/2026):** Setiap modul baru yang dibuka (misal Cath Lab, Onkologi, HD, Stroke) otomatis memperbarui tingkat kemampuan layanan kelompok spesialisasi terkait menjelang/pasca batas **12 Juni 2028**, dan setiap komponen AI klinis dari benchmark global (*Deterioration Index*, *AI CAD CXR*, *AI Stroke Triage*, *Ambient AI*) harus memenuhi izin edar SaMD bila berfungsi diagnostik/prediktif serta patuh DPIA **PP 33/2026** dan **UU PDP** (termasuk pembatasan akses data HRD MCU Korporasi).

### 2. Sinkronisasi dengan Domain Klinis Inti RME (`02-modul-klinis-rme-dan-spesialisasi-sidawangi.md`)
* **Kontrak Inti Tanpa Replikasi Identitas:** Seluruh modul Klaster 1–7 menggunakan satu `patient_uuid` EMPI, satu daftar Alergi & Problem List terpadu, satu mesin **CPOE + CDSS + BCMA** (termasuk ekstensi protokol sitostatika/AUC Calvert, titrasi ICCU, TPN NICU, dan heparinisasi HD), satu **WHO Surgical/Cath Checklist**, dan satu **Timeline CPPT + Resume Medis** (dengan dukungan mekanisme **`Co-Sign DPJP`** bila mode RS Pendidikan aktif).
* **Prioritas Adopsi Benchmark ke RME Inti:** Fitur *SmartSet*, *Bedside Rover/Tablet*, *Command Center Patient Flow*, *Bedside Nurse Call Integration*, dan *PGHD Portal Pasien* ditarik menjadi standar pengalaman pengguna (UX) modul klinis inti sejak Fase 1–2.

### 3. Sinkronisasi dengan Domain Back-Office, BLUD & Casemix (`03` & `08-smart-eclaim-kmkb-casemix-clinical-pathway.md`)
* **Auto-Charge, Konsinyasi UDI & Top-Up iDRG:** Modul Cath Lab (stent/kateter UDI), Kemoterapi (sitostatika bersih BSC), Radioterapi (per fraksi + validasi FRISTA), Hemodialisa (per sesi + dialiser + validasi FRISTA), dan HBOT wajib terhubung ke *Master Tarif BLUD Multi-Dimensi*, manajemen utang konsinyasi vendor, serta *Special CMG / Top-Up Engine* pada **Smart e-Claim & iDRG** (`08`).
* **Pemisahan Aliran Bisnis BLUD & Non-JKN:** Layanan **MCU Korporasi** (penagihan batch perusahaan + pajak), **Klinik Eksekutif / Estetika** (ketentuan PPN non-medis esensial bila berlaku), **Travel Medicine/e-ICV**, serta **PAK BPJS Ketenagakerjaan** terhubung langsung ke akun piutang dan pelaporan dual-ledger SAP Akrual/SAK BLUD serta `Executable Clinical Pathway` baru (misal CP STEMI, CP Code Stroke, CP Kemoterapi Paru).

### 4. Sinkronisasi dengan Domain Interoperabilitas, Bridging Nasional & Multi-Payer (`04` & `07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`)
* **Standar Perangkat Medis Lanjutan:** Mengamankan dukungan **DICOM XA (Cine-Angiography), DICOM RDSR (`Si-INTAN`), DICOM-RT (`Plan/Dose/Structure Set`), DICOM NM/PT, DICOM VL Video (Endoskopi GI/VATS), EDF+ (Sleep Lab PSG), Body Plethysmography/DLCO/CPET HL7, Mesin HD Interface, serta RFID/Barcode Embryo Witnessing** pada arsitektur *IoMT Gateway & Orthanc/dcm4chee VNA*.
* **Bridging Eksternal Khusus Modul Ekspansi:**
  * **BPJS Kesehatan:** Biometrik **FRISTA/Fingerprint wajib** untuk layanan serial Hemodialisa & Radioterapi (`04`).
  * **BPJS Ketenagakerjaan (`e-PLKK`):** Alur penjaminan **Penyakit Akibat Kerja (PAK) Paru** (Silikosis, Asbestosis, Asma Kerja, TB Kerja) yang ditemukan di Poli Paru dan Klinik MCU Kawasan Industri Rebana (`07`).
  * **Kemenkes & Lembaga Lain:** **Sinkarkes / e-ICV** (Vaksinasi Internasional), **BGSi Kemenkes** (Genomik/WGS), **Indonesian Renal Registry (IRR)**, **BAPETEN BALIS & Si-INTAN**, **SATUSEHAT RME** (termasuk *MolecularSequence* & Imunisasi), serta **Regional HIE Pemprov Jabar** (`Sapawarga`, `RSUD Welas Asih/Al Ihsan`, dan RSUD se-Jabar).
  * **Payment Multi-Kanal (`SNAP BI` & `ECR-EDC`):** Pembayaran cepat layanan Eksekutif, MCU, Travel Vaccine, Estetika, dan *Home Care* dengan *auto-settlement* ke Rekening Kas BLUD Bank BJB (`07`).

### 5. Sinkronisasi dengan Domain Arsitektur Teknis & Tech Stack (`05-arsitektur-teknis-tech-stack-detail.md`)
* **Extension SPI & Isolasi Skema (`mod_*.*`):** `simrs-core` (Go `1.27.5`) wajib menjaga kontrak modular monolith dengan skema PostgreSQL terpisah per modul ekspansi, migrasi independen, kendali aktivasi lewat **OpenFeature + Flipt `1.62.1`**, dan pola **Disconnected Edge Sync** (SQLite/PostgreSQL lokal + mTLS batch reconciliation ke EMPI pusat) untuk **Mobile Respiratory Bus**.
* **Hybrid Rules Engine & AI Advisory:** *Executable Clinical Pathway* baru (Code Stroke timer 25/60 mnt, Door-to-Balloon 90 mnt, pra-syarat ANC/GFR kemoterapi, skrining pneumotoraks HBOT) serta rekonstruksi rujukan (*Dedalus ORBIS pattern*) berjalan pada mesin aturan deterministik (`cel-go`/OPA) sementara AI ekstraksi hanya bertindak sebagai asisten penasihat berbukti.

### 6. Sinkronisasi dengan Domain Keamanan Siber, Infrastruktur HA & Visi 10 Tahun (`06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`)
* **Proyeksi Storage & Compute Tambahan (2026–2036+):** Kapasitas Ceph/VNA dan tape LTO-9 harus memperhitungkan lonjakan data apabila Cath Lab (*cine-angiography* $0,5\text{--}1,5\text{ GB}$/kasus), Radioterapi (*DICOM-RT*), Sleep Lab PSG (video & sinyal semalam), dan Endoskopi GI diaktifkan dalam 10 tahun ke depan, serta tambahan klaster GPU on-prem untuk *Ambient Clinical AI Bahasa Indonesia* dan *Deterioration Index*.
* **Keamanan Khusus Edge, MCU HRD & Biobank:** Bus Mobile X-Ray/TCM wajib memakai **LUKS2 + TPM 2.0 + mTLS**, Portal HRD MCU Korporasi wajib menerapkan pemisahan akses ketat **RBAC+ABAC UU PDP** (hanya status *Fit/Unfit*), data Biobank/Genomik dienkripsi level kolom + *blind index*, dan jalur *payment* Eksekutif/Home Care terisolasi di **`VLAN-55`** sesuai PCI-DSS v4.0.1.

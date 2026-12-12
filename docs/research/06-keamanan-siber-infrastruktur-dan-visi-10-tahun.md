# Riset Arsitektur Keamanan Siber, Infrastruktur High-Availability & Peta Jalan Inovasi >10 Tahun (2026–2036+)
## SIMRS Generasi Baru UOBK RSD Sidawangi Provinsi Jawa Barat

> **Dokumen:** `06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`  
> **Domain:** Cybersecurity (Zero Trust & Kontrol Teknis UU PDP), High-Availability Infrastructure (On-Premise + Sovereign DR), dan Visi Teknologi Masa Depan & Medical AI  
> **Konteks Waktu:** Desember 2026 — Horizon Desain >10 Tahun (2026–2036+) & Kewajiban Retensi RME ≥25 Tahun (2026–2051+)  
> **Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (RSUD Khusus Paru Kelas B / BLUD Pemprov Jabar, Kab. Cirebon)

---

## Ringkasan Eksekutif & Daftar Sumber Standar Terverifikasi

UOBK RSD Sidawangi Provinsi Jawa Barat beroperasi **24/7/365** sebagai rumah sakit rujukan khusus paru dan respirasi (dengan unggulan Klinik Pagoda TB-MDR/TB-RO, TCM/GeneXpert, Bronkoskopi, Spirometri, Isolasi Tekanan Negatif) sekaligus layanan rumah sakit komprehensif (IGD 24 jam, ICU, Kamar Operasi/IBS, Rawat Inap menuju standar KRIS 12 kriteria, Lab lengkap, Radiologi, Farmasi 24 jam). Karakteristik data klinis yang dikelola memiliki tingkat sensitivitas dan volume sangat tinggi—mencakup **Data Pribadi Spesifik** (status HIV/AIDS ko-infeksi TB, TB-MDR, gangguan kejiwaan, data genomik di masa depan), **citra DICOM paru & video bronkoskopi berkapasitas besar**, serta kewajiban hukum **retensi Rekam Medis Elektronik (RME) minimal 25 tahun**.

Pada **Desember 2026**, desain keamanan siber dan infrastruktur tidak lagi dapat menggunakan paradigma *perimeter-only* atau *cloud-dependent*. Tiga realitas hukum dan teknologi mutakhir mendikte rancangan ini:
1. **Tekanan Tenggat Regulasi Nasional (2026–2028):** **PP No. 33 Tahun 2026** (aturan pelaksana UU PDP 27/2022) telah diundangkan pada **16 Juli 2026** dan **berlaku efektif penuh pada 16 Januari 2027**—mewajibkan penunjukan DPO/PPDP, pelaksanaan *Data Protection Impact Assessment* (DPIA) sebelum menjalankan AI/IoT/pemrosesan risiko tinggi, serta SLA ketat notifikasi insiden **3 × 24 jam**. Di sisi perumahsakitan, **Permenkes No. 6 Tahun 2026** (berlaku 12 Juni 2026) mewajibkan integrasi ke SIKNas/SATUSEHAT (Pasal 74) dengan batas akhir masa transisi **12 Juni 2028** (Pasal 83), sementara **Permenkes No. 24 Tahun 2022** tetap berlaku penuh untuk RME dan retensi 25 tahun.
2. **Ancaman Ransomware & Ketergantungan Klinis 24/7:** Rumah sakit di Indonesia menghadapi ancaman serangan siber langsung ke layanan IGD dan PACS. Oleh karena itu, UOBK RSD Sidawangi wajib menerapkan arsitektur **Zero Trust Defense-in-Depth**, cadangan **3-2-1-1-0 dengan WORM Object Lock & Air-Gap**, pembentukan **TTIS/CSIRT RS** terhubung **Health-CSIRT Kemenkes–BSSN** sesuai **SEB Menkes–BSSN 2026**, serta **Hybrid Sovereign Deployment**: klaster **On-Premise High-Availability** di Sidawangi sebagai pusat operasi primer (IGD, Rawat Inap, Farmasi, PACS berjalan **100% tanpa bergantung koneksi internet ISP**) dipadukan dengan **Warm Sovereign DR Site** di **Pusat Data Nasional (PDN) / Data Center Diskominfo Pemprov Jawa Barat** (patuh **PP 71/2019**).
3. **Kesiapan 10+ Tahun (2026–2036+) & Kedaulatan AI:** Seluruh pemrosesan **Medical AI** (AI CAD Chest X-Ray/CT-Thorax TB, Ambient Clinical AI *Voice-to-SOAP* Bahasa Indonesia, Prediktif Sepsis/LTFU TB-MDR, AI Casemix iDRG) dirancang berbasis **On-Premise Sovereign Inference** agar data pasien tidak keluar ke cloud publik luar negeri. Pondasi kriptografi disiapkan dengan **Crypto-Agility menuju Post-Quantum Cryptography (NIST FIPS 203/204/205)** untuk melindungi RME berumur ≥25 tahun terhadap serangan *Harvest Now, Decrypt Later*.

### Daftar Sumber Regulasi & Standar Terverifikasi (Desember 2026)

| Kategori | Regulasi / Standar Resmi | Status & Tanggal Verifikasi | Implikasi Teknis Kunci pada SIMRS & Infrastruktur |
| :--- | :--- | :--- | :--- |
| **Pelindungan Data Pribadi** | **UU No. 27 Tahun 2022** jo. **PP No. 33 Tahun 2026** (12 Bab, 225 Pasal) | Diundangkan 16 Juli 2026; berlaku efektif penuh **16 Januari 2027** (Pasal 225) | Wajib DPO/PPDP; DPIA wajib sebelum AI/ML/IoT/*data matching* (Pasal 120–121); notifikasi kebocoran data **≤3×24 jam** ke Subjek Data & Lembaga Pengawas PDP serta pengumuman publik jika berdampak luas (Pasal 114–115); denda maks. **2%** penerimaan tahunan. |
| **Kedaulatan Data & PSE Publik** | **PP No. 71 Tahun 2019** (PSTE) & Ekosistem **PDN / SPBE** | Berlaku penuh (2019–2026) | Sistem elektronik dan data PSE Lingkup Publik (BLUD RSUD Pemprov Jabar) wajib ditempatkan, diproses, dan dikelola di wilayah Indonesia; wajib memiliki *audit trail* yang sah secara forensik. |
| **Regulasi Rumah Sakit & RME** | **Permenkes No. 6 Tahun 2026** & **Permenkes No. 24 Tahun 2022**; **UU No. 17/2023** & **PP No. 28/2024** | PMK 6/2026 berlaku 12 Juni 2026; masa transisi berakhir **12 Juni 2028** (Pasal 83) | PMK 6/2026 mencabut PMK 82/2013 & PMK 1171/2011; Pasal 74 mewajibkan integrasi SIKNas/SATUSEHAT; PMK 24/2022 tetap berlaku untuk struktur RME, larangan hapus (append-only), & retensi **≥25 tahun**. |
| **Keamanan Siber & TTIS Nasional** | **Indeks KAMI v5.0 BSSN**, **Perban BSSN 8/2021 jo. 9/2021**, **4/2021**, **10/2020**, **1/2024**, **5/2025**, **8/2025**, **Perpres 82/2022 (IIV)**, **SEB Menkes–BSSN 2026** | Aktif & ditegakkan hingga 2026 | Wajib evaluasi kematangan **Indeks KAMI v5.0** (selaras ISO/IEC 27001:2022); wajib membentuk & meregistrasi **TTIS/CSIRT RS** terhubung **Health-CSIRT Kemenkes & BSSN**; integrasi **TTE tersertifikasi BSrE BSSN**. |
| **Standar Keamanan & Privasi Medis** | **ISO/IEC 27001:2022**, **ISO/IEC 27701**, **ISO 27799 (Ed. ke-3 2025/2026)** | Edisi ke-3 ISO 27799 selaras ISO/IEC 27002:2022 (2025–2026) | Tata kelola ISMS + PIMS + kontrol spesifik informatika kesehatan (keseimbangan kerahasiaan dengan ketersediaan klinis/*Break-the-Glass*, keamanan IoMT, *cloud/hybrid* RME). |
| **Tata Kelola AI & Risiko Siber** | **ISO/IEC 42001 (AIMS)**, **NIST CSF 2.0** (Feb 2024), **NIST PQC FIPS 203, 204, 205** (Ags 2024) | Final & fase implementasi/adopsi 2025–2026 | Pengelolaan siklus hidup AI medis & SaMD (*human oversight*, *drift monitoring*); fungsi *Govern (GV)* pada CSF 2.0; migrasi *crypto-agility* menuju ML-KEM, ML-DSA, & SLH-DSA. |
| **Spektrum Nirkabel Klinis RI** | **Permen Komdigi No. 2 Tahun 2025** & **Kepmen Komdigi No. 12 Tahun 2025** | Diterbitkan awal 2025 (berlaku 2025–2026+) | Membuka pita **6 GHz (5925–6425 MHz, 500 MHz)** untuk **Wi-Fi 6E & Wi-Fi 7** berstatus *Class Permit* dengan sertifikasi SDPPI & *Indonesia region lock*. |
| **Kematangan RS Digital** | **HIMSS EMRAM, INFRAM, & DIAM** (Stage 0–7) | Pembaruan kriteria *outcome-centric* 2024–2026 | Penekanan pada data terstruktur (FHIR), *closed-loop medication*, ketahanan infrastruktur/keamanan siber sebagai syarat naik ke Stage 6–7, dan pencitraan medis terintegrasi AI. |
| **Standar Pembayaran & Kartu** | **PCI-DSS v4.0.1** & **SNAP BI (Bank Indonesia / ASPI)** | Berlaku penuh 2025–2026 (Req. 6.4.3/11.6.1 *client-side script* aktif) | Reduksi cakupan CDE via P2PE/HPP/Tokenization; wajib `SHA256withRSA`, `HMAC-SHA512`, `X-TIMESTAMP`, `X-EXTERNAL-ID` idempoten, & auto-settlement ke RKUD BLUD Bank BJB (Permendagri 79/2018). |

---

## PILAR 1 — Keamanan Siber Medis & Implementasi Teknis UU PDP (Zero Trust & Defense-in-Depth)

Dalam lingkungan RS Paru Kelas B yang melayani pasien TB-MDR, HIV/AIDS, kejiwaan, serta IGD 24 jam, keamanan siber harus menganut prinsip **Zero Trust Architecture (ZTA)**: tidak ada pengguna, perangkat, atau layanan mikro yang otomatis dipercaya hanya karena berada di dalam jaringan LAN rumah sakit. Seluruh lapisan menerapkan *Defense-in-Depth* (pertahanan berlapis) dari identitas hingga penyimpanan fisik.

### 1.1 Arsitektur IAM Modern (OIDC, RBAC + ABAC, FIDO2, dan Sinkronisasi Izin Klinis)

```mermaid
flowchart LR
    U["Klinisi / Staf / Pasien"] -->|"FIDO2 Passkey / Smartcard NFC + TOTP"| KC["Keycloak 26.8.2 (OIDC / SMART on FHIR v2)"]
    SDMK["SatuSehat SDMK API & HRIS BLUD (STR/SIP/RKK/SPK)"] -->|"Sync Otomatis Atribut Izin Klinis"| KC
    KC -->|"JWT (Role, Unit, STR Status, Scopes)"| GW["API Gateway + Coraza WAF + CrowdSec"]
    GW -->|"Evaluasi Policy"| PDP["Policy Engine (Cerbos / OPA): RBAC + ABAC + DS4P"]
    PDP -->|"Allow Normal"| SIMRS["SIMRS Core / FHIR Server"]
    PDP -->|"Deny - Kasus Darurat IGD"| BTG["Break-the-Glass Service (Step-Up MFA + Alasan Wajib)"]
    BTG -->|"Token Darurat 30-60 Menit"| SIMRS
    BTG -->|"Alert Instan Real-Time"| DPO["DPO/PPDP, Kepala RM & SIEM Wazuh"]
    SIMRS -->|"Penegakan Ganda (Row-Level Security)"| PG["PostgreSQL HA + WORM AuditEvent"]
```

1. **Identity Provider Terpusat — Keycloak `v26.8.2`:**
   - Mengelola seluruh identitas melalui **OpenID Connect (OIDC)** & **OAuth 2.0**, mendukung standar **SMART on FHIR v2** (mengeluarkan *scope* granular seperti `user/Observation.rs`, `user/MedicationRequest.cu`) serta sinkronisasi direktori pegawai via **SCIM 2.0** dan kesiapan kredensial dompet digital **OID4VCI/OID4VP**.
   - **Federasi Identitas Pegawai & Pasien:** Pegawai ASN/BLUD menggunakan SSO internal (terhubung HRIS & portal ASN Pemprov Jabar bila diperlukan secara terpisah domainnya), sedangkan portal pasien menggunakan autentikasi terpisah (*realm* terisolasi) dengan verifikasi KYC berbasis NIK/IHS SATUSEHAT.

2. **Model Otorisasi Hibrida RBAC + ABAC + DS4P (*Data Segmentation for Privacy*):**
   - **RBAC (Role-Based Access Control):** Menentukan kapabilitas dasar profesi (Dokter Spesialis Paru, Dokter Umum IGD, Perawat Bangsal, Apoteker Klinis, Analis Lab, Radiografer, Koder Casemix, Petugas Kasir, Admin IT). **Admin IT/DBA dilarang keras memiliki hak baca plaintext rekam medis pasien** (*separation of duties*).
   - **ABAC (Attribute-Based Access Control) via Policy Decision Point (`Cerbos` / `OPA`) + PostgreSQL RLS:** Membatasi akses RME secara kontekstual berdasarkan 4 atribut wajib:
     1. **Hubungan Perawatan Aktif (*Care Relationship*):** Dokter/perawat hanya dapat membuka RME pasien yang sedang ditangani di poli/bangsal/IGD aktif, atau memiliki surat konsul/rujukan internal aktif, selama jendela waktu perawatan (+ masa tenggang dokumentasi mis. 48 jam pasca-pulang untuk penyelesaian resume).
     2. **Lokasi & Zona Perangkat:** Terminal di Loket Pendaftaran/Kasir **tidak dapat** membuka catatan CPPT klinis atau hasil laboratorium HIV/TB-MDR; hanya dapat melihat data demografi dan status administrasi/tagihan.
     3. **Segmentasi Data Sangat Sensitif (DS4P):** Rekaman bertag sensitif—seperti **status HIV/AIDS (SIHA)**, **gangguan kejiwaan/psikiatri**, **kekerasan dalam rumah tangga**, dan **profil genomik BGSi**—memiliki atribut *confidentiality code* (`V` = *Very Restricted*). Data tersebut disamarkan/dikunci secara *default* dan hanya dapat dibuka oleh DPJP penanggung jawab, konselor VCT/TB-HIV, atau melalui mekanisme *Break-the-Glass*.
     4. **Kapasitas Perekam vs Pembaca:** Petugas Casemix/Koder hanya mendapat akses *read-only* terhadap dokumen klinis yang relevan dengan klaim (Resume, Laporan Operasi, Penunjang), tanpa hak mengubah CPPT.

3. **Mekanisme Darurat *Break-the-Glass* (BTG) untuk IGD & Kondisi Kritis:**
   - Standar **ISO 27799 (2025/2026)** menekankan bahwa keamanan tidak boleh menghambat keselamatan jiwa (*patient safety*) saat kegawatdaruratan (mis. pasien TB-MDR datang tidak sadar di IGD tengah malam, sementara DPJP paru tidak berada di tempat atau pasien lintas unit).
   - **Alur Teknis BTG (Zero-Friction namun Akuntabel Penuh):**
     1. Ketika aturan ABAC menolak akses RME karena dokter/perawat tidak memiliki hubungan perawatan aktif pada pasien tersebut, UI menampilkan tombol **"Akses Darurat (Break-the-Glass)"**.
     2. Pengguna wajib melakukan **Step-Up Authentication** (verifikasi ulang FIDO2/Passkey/TOTP atau tap Smartcard NFC) dan memilih **Kode Alasan Terstruktur** (*Code Blue / Resusitasi IGD / Konsul Cito / Bencana Massal*) + narasi klinis singkat (min. 20 karakter).
     3. Sistem menerbitkan *short-lived emergency access token* berdurasi otomatis terbatas (default **30–60 menit**, tidak dapat diperpanjang otomatis; bila habis wajib verifikasi ulang atau *assign* resmi DPJP jaga di ADT).
     4. Setiap kueri selama sesi BTG ditandai pada *immutable audit log* (`btg_session_id`, IP, terminal, waktu UTC, daftar resource yang dibuka).
     5. **Alert Instan Real-Time (<5 detik):** Webhook mengirim notifikasi prioritas tinggi ke **DPO/PPDP RS, Kepala Instalasi Rekam Medis, Ketua Komite Medik, dan Dashboard SIEM Wazuh**.
     6. **Audit Forensik Wajib (<24 jam):** Kepala RM & DPO wajib melakukan *sign-off* review atas validitas klinis setiap peristiwa BTG pada hari kerja berikutnya (tercatat sebagai bukti audit STARKES bab MRMIK & UU PDP).

4. **MFA Modern, FIDO2 Passkeys, Smartcard NFC & Keamanan Terminal Bersama:**
   - **Phishing-Resistant MFA:** Staf dengan hak akses tinggi (Dokter penulis resep Narkotika/Psikotropika, Apoteker, Koder, Bendahara BLUD, SysAdmin/DevOps) wajib menggunakan **FIDO2 Passkeys (WebAuthn)** atau **Hardware Token / Smartcard NFC** (dapat sekaligus berfungsi sebagai kartu pegawai dan token TTE BSrE).
   - **Terminal Klinis Bersama (*Shared Workstations* di Nurse Station/IGD):** Penerapan *Tap-and-Go* via NFC Badge + PIN pendek untuk *fast user switching* (<2 detik) dan *auto-lock screen* ketat (idle **120–180 detik**) agar klinisi berikutnya tidak salah menulis CPPT/resep di atas sesi klinisi sebelumnya.

5. **Sinkronisasi Otomatis Status Izin Praktik (STR/SIP/RKK/SPK) ke Otorisasi Akses:**
   - SIMRS menghubungkan modul **HRIS/Kredensialing** dan integrasi **SatuSehat SDMK API** dengan layanan atribut **Keycloak / Policy Engine** (sinkronisasi harian + *webhook/event* perubahan status).
   - Atribut yang dipantau: nomor & masa berlaku **STR**, **SIP/SIPA/SIK**, serta **Surat Penugasan Klinis (SPK) & Rincian Kewenangan Klinis (RKK)**.
   - **Aturan Penegakan Otomatis:**
     - `H-90`, `H-60`, `H-30`: Peringatan berjenjang ke pegawai, Komite Medik/Keperawatan, dan SDM.
     - `H+0` (SIP/STR kedaluwarsa atau status dicabut): Sistem otomatis menurunkan hak pengguna dari `CLINICAL_WRITE` ke `RESTRICTED_READ_ONLY` (blokir mutlak penulisan e-Resep, CPOE, verifikasi hasil lab/radiologi, dan pemanggilan API **TTE BSrE**), dengan pengecualian *grace override* darurat oleh Direktur Pelayanan Medik yang tercatat di audit log.

---

### 1.2 Kriptografi & Proteksi Data Kesehatan (Data Pribadi Spesifik UU PDP)

Sesuai Pasal 4 ayat (2) **UU No. 27 Tahun 2022** dan **PP No. 33 Tahun 2026**, data kesehatan dan data genetika dikategorikan sebagai **Data Pribadi yang Bersifat Spesifik**, sehingga menuntut kontrol kriptografi berlapis berikut:

1. **Enkripsi Data-in-Transit (TLS 1.3 + eBPF mTLS Internal):**
   - Seluruh trafik eksternal dan klien wajib memakai **TLS 1.3** (cipher suite AEAD seperti `TLS_AES_256_GCM_SHA384` dan `TLS_CHACHA20_POLY1305_SHA256`; protokol TLS ≤1.2 dan cipher lemah dimatikan total).
   - Untuk komunikasi *east-west* antar-layanan mikro di dalam klaster Kubernetes, digunakan **Cilium `v1.20.5` Service Mesh** berbasis eBPF dengan **Mutual TLS (mTLS)** + enkripsi WireGuard/IPsec antar-node. Pendekatan *sidecar-less* eBPF menghemat RAM/CPU hingga puluhan persen dibanding service mesh klasik (seperti Istio/Envoy per-pod) sekaligus memberi identitas kriptografis berbasis SPIFFE/workload ID.

2. **Enkripsi Data-at-Rest & Envelope Encryption (OpenBao `v2.7.3` + Opsi HSM):**
   - Seluruh volume blok (Ceph RBD / Longhorn), database PostgreSQL, S3 object storage, dan media backup dienkripsi pada lapisan penyimpanan dengan **AES-256-GCM / XTS-AES-256**.
   - **Pemilihan KMS Open Source Berkelanjutan:** Alih-alih memakai HashiCorp Vault (yang beralih ke lisensi *source-available* BSL 1.1 sejak akuisisi IBM dan membatasi fitur enterprise), desain ini menggunakan **OpenBao `v2.7.3`** (fork resmi berlisensi **MPL 2.0** di bawah naungan **Linux Foundation / OpenSSF**, kompatibel penuh dengan API Vault & External Secrets Operator).
   - **Pola Envelope Encryption:**
     - **Root Key / Master Key (MK):** Disimpan di dalam modul kriptografi keras (**HSM PKCS#11** bersertifikat FIPS 140-3 Level 3 atau perangkat sandi tersertifikasi BSSN; pada Fase 1 sebelum pengadaan HSM fisik dapat diawali *Auto-Unseal* multi-node Shamir/Transit terisolasi, lalu ditingkatkan ke HSM pada Fase 2).
     - **Key Encryption Key (KEK):** Dikelola oleh **OpenBao Transit Secrets Engine**, dirotasi otomatis setiap 90–180 hari.
     - **Data Encryption Key (DEK):** Dihasilkan unik per *tenant/tabel sensitif/objek DICOM*, dienkripsi (*wrapped*) oleh KEK dan disimpan berdampingan dengan ciphertext. Rotasi KEK tidak menuntut dekripsi-enkripsi ulang ratusan terabita citra PACS/RME.

3. **Field-Level Encryption (FLE) & Blind Indexing untuk Data Sangat Sensitif:**
   - Enkripsi disk (`at-rest`) tidak melindungi dari serangan SQL Injection, kebocoran file backup tidak terenkripsi, atau admin DB yang nakal. Oleh karena itu, atribut sangat sensitif (**NIK, No. Kartu JKN, alamat lengkap, nomor telepon, flag/diagnosis HIV/AIDS, status TB-MDR, catatan psikiatri, varian genetik BGSi**) dienkripsi di lapisan aplikasi (**AEAD AES-256-GCM**) sebelum ditulis ke PostgreSQL (*Envelope Encryption* via OpenBao).
   - **Blind Indexing (Pencarian Terenkripsi):** Untuk memungkinkan pencarian cepat pasien berdasarkan NIK atau No. BPJS tanpa mendekripsi seluruh tabel, aplikasi menyimpan kolom indeks terpisah (`nik_blind_idx`) berisi nilai **HMAC-SHA256(normalized_NIK, blind_index_pepper_key)** (dengan *key* khusus dari OpenBao, berbeda dari kunci enkripsi data, dan bila perlu dipangkas bitnya untuk mencegah korelasi statistik mutlak). Dengan demikian, `SELECT ... WHERE nik_blind_idx = $1` tetap memanfaatkan B-Tree index PostgreSQL dalam <1 ms sementara kolom `nik_encrypted` tetap buram bagi DBA.

4. **Mekanisme Anonimisasi & Pseudonimisasi Otomatis (Riset, BI & Pelatihan AI):**
   - **PP 33/2026** mewajibkan minimasi data dan membatasi pemrosesan sekunder tanpa dasar hukum/persetujuan yang sah. SIMRS memisahkan secara tegas **Zona Produksi Klinis (OLTP)** dari **Zona Analitik/Riset/Pelatihan AI (OLAP & AI Sandbox)** melalui *Privacy-Enhancing Pipeline*:
     - **Pseudonimisasi Terkendali (untuk Surveilans Kohort TB-MDR, Riset Klinis Beretik, & Audit Mutu):** Pengenal langsung (Nama, NIK, NoRM, Alamat rinci) diganti menjadi *Research Subject Token* via *keyed hashing / format-preserving tokenization* yang tabel pemetaannya hanya tersimpan di *Identity Vault* terpisah di bawah kendali DPO & Komite Etik Penelitian RS.
     - **Anonimisasi Ireversibel (untuk Dashboard Manajemen BI / ClickHouse–DuckDB OLAP, Open Data Jabar, & Pelatihan Model AI):** Menghilangkan seluruh 18+ pengenal langsung maupun kuasi-pengenal (*Safe Harbor* + uji *k-anonymity ≥ 5* dan *l-diversity*): menggeneralisasi tanggal lahir menjadi kelompok usia/tahun, kode wilayah menjadi tingkat kecamatan/kabupaten, mengacak pergeseran tanggal kunjungan (*date-shifting* konsisten per pasien), serta menjalankan **DICOM De-identification Pipeline** (menghapus tag metadata `0010,*` dan menjalankan OCR/masking otomatis *burned-in pixel text* pada citra X-Ray/USG/video bronkoskopi) sebelum data masuk ke zona OLAP atau pelatihan model AI lokal.

5. **Penyimpanan WORM (*Write Once, Read Many*) / S3 Object Lock untuk Log Audit & Arsip 25 Tahun:**
   - **Catatan Penting Stack 2026:** Mengingat **MinIO Community Edition (CE)** telah diarsipkan dan tidak lagi dikelola aktif (*archived/unmaintained*) pada periode 2025–2026, arsitektur ini **menghindari MinIO CE** untuk horizon 10 tahun dan mengadopsi **Ceph RGW (RADOS Gateway)** (atau **SeaweedFS** sebagai opsi ringan S3 berkinerja tinggi) dengan fitur **S3 Object Lock (`COMPLIANCE Mode`)**.
   - **Fungsi Kritis WORM:**
     1. Menyimpan seluruh **Log Audit Keamanan & Klinis (`AuditEvent` *hash-chained* / Merkle tree)** sehingga insiden manipulasi atau penghapusan jejak (baik oleh peretas dengan akses `root` maupun oknum internal) mustahil dilakukan sebelum masa retensi berakhir.
     2. Menyimpan dokumen **PDF/A-3 RME ber-TTE BSrE**, **Berita Acara Pemusnahan Arsip**, dan **Snapshot Arsip RME Statis** dengan masa retensi terkunci hingga **≥25 tahun** (sesuai **Permenkes 24/2022**; bahkan hingga usia dewasa + retensi untuk pasien pediatri).

---

### 1.3 Ketahanan Anti-Ransomware, SecOps 24/7 & Kesiapan Audit BSSN/ISO

1. **Arsitektur Backup 3-2-1-1-0 dengan Immutable Air-Gapped Backup:**
   - **3 Salinan Data:** (1) Data produksi di klaster HA lokal, (2) Backup lokal cepat di appliance terpisah, (3) Backup offsite di Sovereign DR Site + vaulting luring.
   - **2 Media Penyimpanan Berbeda:** Flash/NVMe & HDD Ceph lokal + **Magnetic Tape Library LTO-9** (atau Dedicated Immutable Backup Appliance dengan OS terpisah).
   - **1 Salinan Offsite:** Replikasi terenkripsi ke Sovereign DR Site (PDN / Data Center Diskominfo Pemprov Jabar).
   - **1 Salinan Immutable & Air-Gapped:**
     - **Immutability Logis:** Bucket S3 Backup di **Ceph RGW / SeaweedFS** dikunci menggunakan **Object Lock `COMPLIANCE Mode`** dengan *Hardened Backup Repository* yang kredensial manajemennya terpisah total dari Kubernetes/Active Directory produksi.
     - **Air-Gap Fisik/Protokol:** Proses *pull-based backup* (server backup yang terisolasi menarik data dari produksi via akun baca-saja sementara, bukan produksi yang menulis/menghapus ke server backup) ditambah **rotasi pita LTO-9 *offline*** yang disimpan di lemari tahan api terpisah dari jaringan. Jika seluruh jaringan RS terenkripsi ransomware, salinan *air-gapped* tetap 100% selamat.
   - **0 Error Pemulihan:** Penjadwalan **Automated Restore Verification Drill** mingguan ke *isolated sandbox namespace* (memverifikasi `pg_restore` DB PostgreSQL, integritas objek DICOM, dan kecocokan *checksum* SHA-256) dengan laporan otomatis ke tim IT & DPO.

2. **Micro-Segmentasi Jaringan Rumah Sakit (Strict VLAN & Firewall East-West):**

| ID VLAN / Zona | Nama Zona | Aset / Perangkat Di Dalamnya | Kebijakan Firewall & Kontrol Zero Trust |
| :--- | :--- | :--- | :--- |
| **`VLAN-10`** | **Core Compute & Data Tier** | Klaster Proxmox/K8s SIMRS Core, PostgreSQL HA, OpenBao KMS, Keycloak | **Zero Direct Internet.** Hanya menerima trafik terotentikasi dari API Gateway (`VLAN-20`) & jalur replikasi terenkripsi ke DR. |
| **`VLAN-20`** | **Interop DMZ & Gateway** | API Gateway, WAF, Integration Hub (Outbox Worker), BSrE Connector | Outbound **strict IP/domain allowlist** hanya ke endpoint resmi SATUSEHAT, BPJS VClaim/Antrol/iDRG, SITB, BSrE, SIPD-RI, Bank BJB. |
| **`VLAN-30`** | **IoMT, PACS & Alat Medis** | X-Ray DR/CR, CT-Scan, Bronkoskopi, Spirometri, GeneXpert, Lab Analyzer, Ventilator/Monitor ICU | **Diisolasi total dari internet publik.** Tidak ada akses browsing/DNS umum. Berkomunikasi *strict* port/protokol (DICOM/HL7/ASTM/SDC) hanya ke IoMT/PACS Gateway proxy; dipantau terus-menerus oleh NIDS Suricata. |
| **`VLAN-40`** | **Terminal Klinis & Wi-Fi Medis** | PC IGD/Poli/Nurse Station/OK/Farmasi, Tablet BCMA, Mobile Cart | Wajib autentikasi **802.1X (WPA3-Enterprise)** + sertifikat perangkat. Port USB media penyimpanan massal diblokir via endpoint policy (hanya allowlist scanner/printer/signature pad medis). |
| **`VLAN-50`** | **Back-Office & Administrasi** | Workstation Keuangan BLUD, Casemix, HRIS, Manajemen, Gudang | Terpisah dari VLAN Klinis & IoMT; akses ke modul klinis diblokir di layer jaringan & ABAC (kecuali Koder terotorisasi ke viewer klaim read-only). |
| **`VLAN-55`** | **Payment, Kiosk & Terminal ECR-EDC** | Terminal EDC P2PE kasir, Anjungan Pembayaran Mandiri, PC Kasir (`simrs-device-agent`) | **Segmentasi PCI-DSS v4.0.1:** Terisolasi ketat dari `VLAN-30` (IoMT), `VLAN-40` (Klinis), & `VLAN-70` (Tamu); hanya berkomunikasi via jalur mTLS/proxy ke Payment Orchestrator (`VLAN-20`) & PSP/Bank BJB. |
| **`VLAN-60`** | **Out-of-Band (OOB) Mgmt** | iDRAC/iLO/IPMI server, Switch Mgmt, Firewall Mgmt, Proxmox/Talos API | Terisolasi total; hanya dapat diakses melalui **Bastion/Jump Host** dengan MFA FIDO2 + pencatatan sesi (*session recording*). |
| **`VLAN-70`** | **Tamu & Publik** | Wi-Fi Pasien/Pengunjung, Kios Informasi Publik | *Client Isolation* (peer-to-peer Wi-Fi diblokir), *captive portal*, DNS filtering, zero routing ke `VLAN-10` s.d. `VLAN-60`. |

3. **Lapisan Pertahanan Aplikasi (API Gateway + Coraza WAF + Rate Limiting):**
   - Seluruh API eksternal dan portal pasien/mobile melewati **API Gateway** (seperti Envoy Gateway / Apache APISIX) terpasang **WAF (Coraza / ModSecurity OWASP CRS v4)**, validasi skema JSON/FHIR ketat, perlindungan terhadap **OWASP API Security Top 10** (khususnya BOLA/IDOR agar pasien A tidak bisa memanipulasi ID untuk mengunduh PDF resume pasien B), dan *adaptive rate limiting* per-token/per-IP.

4. **SIEM / XDR / SOC Berbasis Open Source 24/7 (`Wazuh` + `Suricata` + `CrowdSec`):**
   - **Wazuh `v4.14.11`** (siap jalur migrasi ke arsitektur **Wazuh `5.0`** pasca-GA 2027): Agen dipasang di seluruh server Linux/Talos/Proxmox dan workstation klinis/back-office Windows/Linux untuk *File Integrity Monitoring (FIM)*, deteksi anomali proses/enkripsi massal, *Vulnerability Detection* CVE, kepatuhan CIS Benchmark, serta **Active Response** yang secara otomatis memutus antarmuka jaringan host yang terindikasi melakukan *ransomware behavior*.
   - **Suricata `v8.0.8` (NIDS/IPS):** Dipasang pada *SPAN/Mirror port* Core Switch dan batas `VLAN-30` (IoMT/Alkes/PACS) untuk menginspeksi paket jaringan alat medis (yang umumnya berbasis OS embedded/legacy dan **tidak dapat dipasangi agen antivirus/EDR**), mendeteksi *lateral movement*, *port scanning*, atau komunikasi C2 anomali.
   - **CrowdSec `v1.8.3`:** Berfungsi sebagai lapisan pertahanan perilaku kolaboratif di gerbang perimeter (Portal Pasien, Antrol/Mobile JKN webhook, VPN) yang secara otomatis memblokir IP *brute-force* dan eksploitasi publik melalui *firewall/ingress bouncer*.
   - **Operasional SOC:** Korelasi log keamanan dan jejak SIEM dikirim ke **OpenSearch / Grafana Loki** (terhubung dengan stack observabilitas *PII-scrubbed* VictoriaMetrics & Tempo) dengan *alerting* 24/7 ke Tim Piket IT/SOC RS (dan opsi eskalasi ke **Jabar Cyber Defense / Gov-CSIRT Pemprov Jabar** di luar jam kerja).

5. **DevSecOps Pipeline & Supply-Chain Security:**
   - Setiap perubahan kode SIMRS wajib melewati gerbang keamanan otomatis di CI/CD sebelum deploy via **Argo CD `v3.6.6` (GitOps)**:
     - **Secret Scanning:** Gitleaks / TruffleHog pada *pre-commit* dan CI (mencegah kebocoran API key SATUSEHAT/BPJS/DB di repositori).
     - **SAST & SCA:** Semgrep + SonarQube + Dependency Audit (`npm audit` / `govulncheck` / `pip-audit`).
     - **Container & IaC Scanning:** **Trivy `v0.76.2`** memblokir build jika ditemukan CVE *Critical/High* pada image OS/aplikasi atau misconfiguration Terraform/Helm/K8s manifest.
     - **SBOM & Image Signing:** Pembuatan **SBOM** format CycloneDX/SPDX dan penandatanganan kriptografis image menggunakan **Sigstore Cosign** (hanya image bertanda tangan valid yang diizinkan berjalan di klaster produksi lewat Admission Controller Kyverno).
     - **DAST:** Pengujian penetrasi otomatis berkala dengan OWASP ZAP pada lingkungan *staging* sebelum rilis mayor.

6. **Pembentukan TTIS/CSIRT RS & Playbook Tanggap Insiden (Wajib Notifikasi 3 × 24 Jam UU PDP):**
   - Menindaklanjuti **Peraturan BSSN No. 10/2020, Perban BSSN No. 1/2024, Perpres 82/2022, PP 28/2024, dan SEB Menkes–BSSN 2026**, UOBK RSD Sidawangi wajib menetapkan SK Direktur untuk pembentukan **Tim Tanggap Insiden Siber (TTIS / Sidawangi-CSIRT)** (lintas unsur: IT/SIMRS, Rekam Medis, Yanmed/IGD, Hukum, Humas, DPO/PPDP) dan mendaftarkannya ke **Health-CSIRT Kemenkes** serta **BSSN**.
   - **Playbook Notifikasi Kegagalan Pelindungan Data Pribadi (Pasal 46 UU PDP & Pasal 114–115 PP 33/2026):**

```mermaid
flowchart TD
    T0["T+0 Jam: Deteksi Anomali (Wazuh/Suricata/Laporan Unit)"] --> T2["T+2 Jam: Aktivasi TTIS RS & Kontainmen (Isolasi VLAN/Host terdampak, Jaga IGD Offline Mode)"]
    T2 --> T6["T+6 Jam: Eskalasi ke DPO/PPDP & Direktur RS; Preservasi Bukti Forensik (RAM/Log WORM)"]
    T6 --> T24["T+24 Jam: Triase Cakupan Insiden (Identifikasi jenis Data Spesifik, jumlah pasien terdampak, akar masalah)"]
    T24 --> T48["T+48 Jam: Penyusunan Draf Notifikasi Hukum & Koordinasi Teknis Health-CSIRT Kemenkes / Diskominfo Jabar"]
    T48 --> T72["T <= 72 Jam (3x24 Jam Wajib Hukum): Kirim Notifikasi Tertulis ke Lembaga Pengawas PDP & Subjek Data Terdampak (+ Pengumuman Publik jika berdampak luas)"]
    T72 --> POST["Pasca-Insiden: Pemulihan dari Backup Immutable 3-2-1-1-0, Audit Integritas, & Laporan Pasca-Insiden (AAR)"]
```

   - **Isi Minimum Pemberitahuan Tertulis ≤72 Jam:** (a) Data Pribadi yang terungkap (mis. nama, NIK, atau catatan medis apa yang terdampak), (b) waktu dan cara terungkapnya Data Pribadi, serta (c) upaya penanganan dan pemulihan kebocoran Data Pribadi yang telah/sedang dilakukan oleh UOBK RSD Sidawangi.

7. **Kesiapan Asesmen Indeks KAMI v5.0 BSSN, ISO/IEC 27001:2022, ISO 27799 & ISO/IEC 27701:**
   - Menyelaraskan dokumentasi tata kelola keamanan informasi dengan **Indeks KAMI versi 5.0** (yang mengadopsi struktur **ISO/IEC 27001:2022** pada 6 area evaluasi: Tata Kelola, Pengelolaan Risiko, Kerangka Kerja, Pengelolaan Aset, Teknologi & Keamanan Siber, serta Pelindungan Data Pribadi/Suplemen).
   - Menyiapkan **DPIA (*Data Protection Impact Assessment*)** wajib sesuai **Pasal 120–121 PP 33/2026** sebelum fase go-live modul berbasis AI, IoMT terhubung, dan pertukaran data regional, serta **RoPA (*Record of Processing Activities*)** yang dipelihara oleh DPO/PPDP RS.

---

### 1.4 Keamanan Ekosistem Pembayaran Multi-Kanal (SNAP BI, ECR-EDC, TPA) & Kepatuhan PCI-DSS v4.0.1

Seiring integrasi *Payment Gateway* multi-kanal (Bank BJB RKUD, VA Himbara, BI-FAST, QRIS Dinamis & QRIS Tap, terminal ECR-to-EDC di kasir) serta jembatan penjaminan non-BPJS (JR-Care, e-PLKK BPJSTK, AdMedika, Mandiri Inhealth, Owlexa, Taspen, Asabri, dan portal MCU Korporasi), permukaan serangan finansial dan privasi ikut meluas. Kontrol keamanan berikut bersifat mutlak:

1. **Strategi Reduksi Cakupan PCI-DSS v4.0.1 (*Scope Reduction*):**
   - **Larangan Keras Penyimpanan Data Kartu:** SIMRS, basis data PostgreSQL, log Loki/OpenSearch, maupun media backup **dilarang keras menyimpan Primary Account Number (PAN) penuh, CVV/CVC, atau data track magnetik** kartu debit/kredit pasien.
   - **Pembayaran Online Portal/Mobile (*SAQ A Target*):** Seluruh input kartu pembayaran pada Portal Pasien/Mobile dialihkan sepenuhnya ke **Hosted Payment Page (HPP) / Hosted Fields (iFrame)** yang dikelola langsung oleh Payment Service Provider (PSP) tersertifikasi PCI-DSS; SIMRS hanya menerima dan menyimpan **Token transaksi (*Tokenization*)**, 4-digit akhir (*masked PAN*), dan kode persetujuan. Untuk memenuhi **PCI-DSS v4.0.1 Requirement 6.4.3 & 11.6.1** (perlindungan terhadap serangan *web skimming / Magecart*), halaman portal yang memuat iFrame pembayaran menerapkan *Content Security Policy (CSP)* ketat, *Subresource Integrity (SRI)*, inventarisasi skrip terotorisasi, serta pemantauan integritas DOM/HTTP header otomatis mingguan.
   - **Pembayaran Fisik Kasir via P2PE & ECR-to-EDC (*SAQ P2PE-HW / B-IP*):** Terminal EDC di loket kasir (`VLAN-55`) wajib mendukung **Point-to-Point Encryption (P2PE)** perangkat keras sehingga data kartu terenkripsi sejak titik *dip/tap/swipe* hingga ke mesin dekripsi bank/acquirer. Perangkat `simrs-device-agent` pada PC kasir hanya mengirimkan **nominal tagihan + ID invoice** dan menerima **Approval Code, RRN (*Retrieval Reference Number*), Trace No, serta status sukses/gagal** via USB Serial / TCP terotentikasi lokal—menghilangkan human error pengetikan manual sekaligus menjaga server SIMRS di luar lingkungan *Cardholder Data Environment (CDE)*.
   - **Isolasi Segmentasi "Connected-To" (`VLAN-55`):** Sesuai aturan PCI-DSS v4.0.1 terhadap sistem yang terhubung atau berdampak ke CDE, terminal kasir dan kiosk pembayaran ditempatkan pada **`VLAN-55`** yang diuji *penetration/segmentation test* tahunan guna memastikan tidak ada jalur lateral dari `VLAN-40` (Klinis), `VLAN-30` (IoMT), atau `VLAN-70` (Wi-Fi Tamu).

2. **Manajemen Kunci Kriptografi SNAP BI, TPA & Keamanan Webhook:**
   - **Penyimpanan Kunci di OpenBao `v2.7.3`:** Seluruh *private key* asimetris **SNAP BI (`SHA256withRSA` 2048/4096-bit)** untuk permintaan `/access-token/b2b`, `client_secret` & kunci **HMAC-SHA512** untuk tanda tangan simetris transaksi QRIS/VA/BI-FAST, serta seluruh kredensial OAuth2/API **Bank BJB RKUD, AdMedika, Mandiri Inhealth, Owlexa, JR-Care (IRSMS), dan e-PLKK BPJSTK** disimpan secara terisolasi di **OpenBao** (dilarang keras di file `.env` tidak terenkripsi atau ConfigMap Kubernetes).
   - **Perlindungan Webhook & Anti-Replay:** Setiap callback/webhook status pelunasan dari Bank BJB, aggregator SNAP BI, maupun persetujuan *e-GL* TPA wajib lolos 4 lapis validasi di API Gateway (`VLAN-20`): (1) **IP Allowlist & mTLS** bila didukung mitra, (2) **Verifikasi Tanda Tangan Kriptografis** (`SHA256withRSA` / `HMAC-SHA512`), (3) **Anti-Replay Window** pada header **`X-TIMESTAMP`** (menolak permintaan dengan selisih >300 detik terhadap NTP Stratum lokal), dan (4) **Idempotency Ledger** berbasis **`X-EXTERNAL-ID`** agar pengiriman ulang (*retry*) tidak pernah menggandakan jurnal pelunasan kas BLUD.

3. **Proteksi Privasi UU PDP pada Portal HRD MCU Korporasi & Pengiriman Klaim TPA:**
   - **Pemisahan Data Kelaikan Kerja vs Rahasia Medis (MCU Korporasi):** Pada layanan MCU pabrik/korporasi di koridor industri Rebana Jabar, HRD Perusahaan pengirim **hanya** berhak melihat **Ringkasan Status Kelaikan Kerja** (*Fit, Fit with Note, Unfit* sesuai tujuan pemeriksaan okupasi + sertifikat agregat tanpa diagnosis rahasia) setelah ada persetujuan karyawan. Detail klinis, hasil laboratorium, status HIV/TB, atau temuan radiologi rinci tetap dikunci di RME dan hanya dapat diakses oleh peserta MCU bersangkutan (via Portal Pasien ber-MFA) serta dokter hiperkes RS.
   - **Minimasi & Consent Klaim Asuransi Swasta/TPA:** Pengiriman resume medis, rincian billing, atau penunjang ke TPA/Asuransi (AdMedika, Inhealth, Owlexa, dll.) wajib dilampiri tanda bukti **Consent Eksplisit Tertulis Pasien** (Pasal 20 UU PDP & Pasal 32 PMK 24/2022), menerapkan *data minimization* (hanya dokumen episode klaim terkait, bukan riwayat HIV/psikiatri masa lalu yang tidak relevan), serta dikirim lewat API TLS 1.3 atau PDF terenkripsi dengan *watermark* penerima.

---

### 1.5 Security Hardening E-Klaim Local Grouper & Immutable Claim Optimization Audit Trail

Untuk menopang operasi *Dual-Running* INA-CBG dan iDRG (`E-Klaim v5.10+ / v6.x`) beserta fitur *Live Concurrent Coding* dan simulasi *what-if* di workbench Casemix tanpa menciptakan celah kebocoran data, gangguan performa IGD, atau risiko tuduhan *fraud* (**PMK No. 16 Tahun 2019**), diterapkan 3 lapis pengerasan (*hardening*) berikut:

1. **Isolasi Jaringan Container/Server E-Klaim NCC di Zona Server Internal:**
   - **Zero Direct Workstation/Internet Exposure:** Container atau VM **E-Klaim Local Grouper (NCC Kemenkes)** dilarang keras ditempatkan di segmen PC pengguna (`VLAN-50`) maupun diekspos langsung ke internet publik. E-Klaim wajib diisolasi di segmen internal (`VLAN-10` / namespace Kubernetes terdedikasi `ns-eklaim-grouper`) sebagai komponen *untrusted/legacy-hardened*.
   - **Cilium eBPF NetworkPolicy & mTLS Gateway:** Seluruh lalu lintas menuju dan dari E-Klaim wajib melewati **`interop-hub`** (`VLAN-20` / service account terautentikasi **SPIFFE mTLS** via **Cilium `v1.20.5`**). Kebijakan *Zero Trust Egress* memblokir seluruh koneksi keluar dari container E-Klaim ke DB PostgreSQL inti (`simrs-core`), server PACS (`Orthanc`), atau internet bebas—hanya mengizinkan jalur terowongan terkontrol ke server pusat BPJS/NCC Kemenkes saat pengiriman resmi (`send_claim_individual`).
   - **Hardening Host & Container:** Container E-Klaim dijalankan dengan *read-only root filesystem* (kecuali direktori kerja sementara terpisah), *dropped Linux capabilities*, dan diawasi oleh **Wazuh FIM** serta **Suricata NIDS** untuk mencegah eksploitasi stack PHP/web legacy pada mesin grouper.

2. **Manajemen Kunci Kriptografi E-Klaim di OpenBao `v2.7.3` & Isolasi Resource *Live Shadow Simulation*:**
   - **Secret Management di OpenBao `v2.7.3`:** Seluruh *encryption key* web service E-Klaim NCC (**kunci `AES-256-CBC` + 10-byte `HMAC-SHA256`** untuk dekripsi/enkripsi payload JSON), `kode_rs`, kunci signing klaim, serta kredensial API Casemix/VEDIKA disimpan di **OpenBao `v2.7.3`** dan disuntikkan ke memori `interop-hub` saat runtime via Kubernetes Auth/ESO—dilarang keras disimpan dalam file konfigurasi plaintext, Git, atau log aplikasi.
   - **Isolasi Resource & Rate-Limiting (*Noisy-Neighbor Protection* untuk IGD/ICU):** Karena *Shadow/Preview Simulation* pada *Concurrent Coding* (H+1, H+3, H+5, plus simulasi *what-if* koder) berjalan paralel untuk ratusan pasien rawat inap aktif, beban komputasi dikendalikan secara ketat:
     - **Kubernetes `ResourceQuota`, `LimitRange`, & `PriorityClass`:** Pod E-Klaim grouper dan *Async Preview Worker* berjalan pada CPU/RAM quota terbatas dengan **`PriorityClass: low-batch-casemix`** (ditempatkan pada node terpisah atau di bawah ambang prioritas **`critical-clinical-igdicu`** milik RME IGD, ICU, CPOE, dan BCMA) sehingga lonjakan simulasi klaim **tidak pernah mengganggu latensi <100 ms layanan klinis 24/7**.
     - **Rate-Limiting & Debouncing Event:** Antrean *NATS JetStream* + *Token Bucket Limiter* membatasi konkurensi pemanggilan grouper lokal dan menerapkan *debouncing window* **`30–60 detik` (configurable per beban IGD/ICU, per `encounter_id`)** agar rangkaian pembaruan TTV/lab beruntun tidak membanjiri container E-Klaim.

3. **Desain *Hash-Chained Immutable Audit Log* Seluruh Event Optimalisasi Klaim:**
   - Untuk pembuktian forensik kepatuhan **PMK No. 16 Tahun 2019** dan kesiapan audit eksternal (**BPK, KPK, Inspektorat Pemprov Jabar, TKMKB, dan VEDIKA BPJS Kesehatan**), seluruh siklus optimalisasi klaim dicatat wajib dalam tabel *append-only* (`audit.claim_optimization_ledger`, dilarang `UPDATE`/`DELETE` via trigger DB) yang disinkronkan secara periodik ke bucket **Ceph RGW / SeaweedFS S3 WORM (`COMPLIANCE Mode`)**:
     - **Cakupan Event Wajib:** `preview_grouping` (INA-CBG & iDRG), `cdi_query` (pemicu rule deterministik BA / rekomendasi *advisory* AI), `dpjp_query_response` (beserta verifikasi TTE/PIN DPJP), `idrg_to_inacbg_import`, `claim_final`, `reedit_claim`, `idrg_grouper_reedit`, serta **setiap penambahan, pengubahan urutan (*sequencing*), atau penghapusan kode diagnosis `ICD-10-IM` dan prosedur `ICD-9-CM-IM`**.
     - **Struktur Rantai Hash Kriptografis:** Setiap entri menyimpan `before_state`, `after_state`, `evidence_ref` + `evidence_sha256`, `rule_pack_version`, `actor_id`, `keycloak_role`, `terminal_ip`, dan **timestamp UTC tersinkronisasi NTP Stratum lokal**, kemudian dihitung:
       `entry_hash[n] = SHA256(entry_hash[n-1] || event_id[n] || utc_timestamp[n] || actor_id[n] || event_type[n] || canonical_payload_json[n])`
     - **Verifikasi Integritas & Merkle Seal:** Setiap akhir hari (00:00 UTC), *Merkle Root* dari seluruh event hari tersebut ditandatangani oleh **OpenBao Transit Signing Key** (siap migrasi ML-DSA FIPS 204) dan ditulis ke S3 WORM. Job verifier otomatis di SIEM **Wazuh** memvalidasi kesinambungan rantai hash; pemutusan rantai atau upaya *backdating* memicu alarm kritikal seketika ke DPO, Direktur RS, dan TTIS.

---

## PILAR 2 — Infrastruktur High Availability (24/7/365), Sizing & Disaster Recovery

### 2.1 Topologi *Hybrid Sovereign Deployment* (Kepatuhan PP 71/2019 & Kemandirian IGD)

Rumah sakit di daerah seperti Cirebon tidak boleh bergantung pada *pure public cloud* untuk operasi klinis harian: gangguan kabel optik ISP di luar RS, latensi WAN saat membuka ratusan irisan CT-Thorax/video bronkoskopi, maupun biaya *egress* PACS 25 tahun akan melumpuhkan layanan IGD/OK dan membengkakkan belanja operasional BLUD. Sebaliknya, menempatkan seluruh cadangan hanya di satu gedung ruang server RS mengandung risiko tunggal terhadap kebakaran, banjir, gempa, atau pemadaman masif.

Solusi optimal yang patuh **PP No. 71 Tahun 2019** dan **SPBE** adalah **Topologi Hybrid Sovereign Deployment**:
1. **Primary Site (On-Premise HA Cluster — Ruang Server Utama UOBK RSD Sidawangi):**
   - Menjalankan 100% beban kerja transaksional klinis (*SIMRS Core, RME, CPOE, e-MAR/BCMA, IGD, OK, Billing, PostgreSQL HA, PACS/VNA DICOM, OpenBao KMS, Keycloak, SIEM*).
   - **Prinsip Kemandirian Total (*Zero-ISP Dependency*):** Jika seluruh koneksi internet publik/ISP terputus total, seluruh layanan klinis internal RS tetap berjalan normal 100% di LAN/WLAN RS; hanya transaksi bridging eksternal (SATUSEHAT/BPJS/BSrE/SITB) yang ditahan sementara secara aman oleh *Transactional Outbox Queue* hingga internet pulih.
2. **Sovereign Disaster Recovery (DR) Site (Warm Standby — PDN / Data Center Diskominfo Pemprov Jabar):**
   - Ditempatkan di wilayah hukum Indonesia (**Pusat Data Nasional [PDN] Cikarang/Bekasi** atau **Data Center Diskominfo Pemprov Jawa Barat / Sovereign Cloud Indonesia tersertifikasi BSSN & ISO 27001**).
   - Berfungsi sebagai *Warm Standby DR Site* yang menerima replikasi kontinu (*WAL shipping* PostgreSQL <60 detik + replikasi asinkron S3 Object Storage Ceph RGW/SeaweedFS & konfigurasi GitOps Argo CD). Dapat pula menjadi host *mirror* Portal Pasien/Mobile JKN eksternal agar beban serangan publik tidak langsung menyentuh jalur internet utama RS.

```mermaid
flowchart TB
    subgraph RS["PRIMARY SITE: Ruang Server UOBK RSD Sidawangi (On-Premise HA - Zero ISP Dependency)"]
        direction TB
        KLINIS["Terminal Klinis, IGD, ICU, OK, Farmasi & Wi-Fi 6E/7 (6 GHz)"] -->|"802.1X + TLS 1.3"| CORE["Core Switch Stack HA (Dual 25GbE/10GbE)"]
        IOMT["VLAN-30 IoMT/PACS: DR/CR, CT Thorax, Bronkoskopi, GeneXpert"] -->|"Isolasi Total Tanpa Internet"| CORE
        CORE --> CLUS["Klaster HA 4+ Node (Proxmox VE 9.3 + Ceph + Talos/RKE2 K8s)"]
        CLUS --> PG["PostgreSQL HA (CloudNativePG 1.31 + PgBouncer)"]
        CLUS --> PACS["Orthanc/VNA PACS + Ceph RGW S3 (WORM Object Lock)"]
        CLUS --> SEC["OpenBao KMS + Keycloak + Wazuh/Suricata/CrowdSec"]
        PACS -->|"Air-Gapped Pull Backup"| BKP["Immutable Backup Appliance + LTO-9 Offline Vault"]
        UPS["UPS Online N+1 + ATS Genset 72 Jam + PAC N+1 + Clean Agent Fire Suppression"] -.->|"Daya & Pendinginan Kritis"| CLUS
    end

    subgraph WAN["Jalur Redundan: Dual-ISP BGP / SD-WAN + Terowongan IPsec/WireGuard PQC-Ready"]
        ISP1["ISP-1 Fiber Jalur A"]
        ISP2["ISP-2 Fiber Jalur B"]
    end

    subgraph DR["WARM SOVEREIGN DR SITE: PDN / Data Center Diskominfo Pemprov Jabar (RI - Patuh PP 71/2019)"]
        DR_PG["PostgreSQL Warm Standby (WAL Streaming < 60 detik)"]
        DR_S3["Sovereign S3 WORM Mirror (Arsip RME, PDF TTE & DICOM Prioritas)"]
        DR_K8S["Standby K8s Control Plane (GitOps Argo CD Ready < 15 Menit Cutover)"]
    end

    CORE -->|"Outbound Whitelist + Outbox Queue"| WAN
    PG -->|"WAL Shipping Terenkripsi"| WAN
    PACS -->|"Replikasi Asinkron Terjadwal"| WAN
    WAN --> DR_PG
    WAN --> DR_S3
    WAN -->|"Bridging Resmi"| EXT["SATUSEHAT, BPJS (VClaim/iDRG/Antrol), SITB, BSrE, SIPD-RI, Bank BJB"]
```

---

### 2.2 Evaluasi Teknologi Orkestrasi Kubernetes & Storage On-Prem HA (2026)

| Lapisan | Kandidat Teknologi (Versi Stabil Des 2026) | Kelebihan Utama | Kekurangan / Risiko Operasional | Keputusan & Rekomendasi untuk UOBK RSD Sidawangi |
| :--- | :--- | :--- | :--- | :--- |
| **Platform Virtualisasi / Host OS** | **Proxmox VE `9.3` (`9.3-1`)** (Debian 13 Trixie, Ceph Tentacle `20.2`, OpenZFS `2.4`) | GUI manajemen terpadu; mudah menjalankan VM non-container (*legacy* Windows middleware alat lab/radiologi, AD/NPS, PACS vendor) berdampingan dengan node Kubernetes; fitur HA fencing matang. | Menambah 1 lapisan hypervisor tipis dibanding bare-metal murni; butuh disiplin resource reservation. | **DIREKOMENDASIKAN (Lapisan Host Fondasi)** karena RS Daerah hampir pasti memiliki beban kerja campuran (SIMRS modern di K8s + middleware alat medis Windows/appliances). |
| **Distribusi Kubernetes** | **Talos Linux `v1.14.8`** vs **RKE2 `v1.37.3+rke2r1`** vs **K3s** | **Talos:** Imutabel, zero SSH, zero configuration drift, footprint minimal (~50 biner), dikelola deklaratif via API.<br>**RKE2:** K8s enterprise standar dengan profil CIS Hardening & FIPS bawaan di atas Linux standar (Rocky/Ubuntu/RHEL).<br>**K3s:** Sangat ringan untuk edge. | **Talos:** Kurva belajar tinggi jika tim IT terbiasa SSH troubleshooting; tidak cocok jika harus menempelkan agen/tools host konvensional.<br>**K3s:** Kurang optimal tanpa hardening ekstra untuk beban data berat. | **Rekomendasi Utama:** **Talos Linux `v1.14.8`** di atas VM Proxmox HA (menghilangkan *drift* OS K8s) **ATAU RKE2 `v1.37.3+rke2r1`** bila tim IT RS/Pemprov Jabar mewajibkan OS Linux standar dengan dukungan agen monitoring host konvensional & profil CIS/FIPS satu-baris. K3s dicadangkan hanya untuk *edge gateway* poli/gedung terpisah bila diperlukan. |
| **Storage Terdistribusi** | **Proxmox Native Ceph (Tentacle `20.2`)** vs **Rook-Ceph** vs **Longhorn `v1.11.0`** | **Proxmox Ceph:** Unified storage (Block RBD, File CephFS, Object S3 RGW dengan WORM Object Lock) dikelola lewat GUI Proxmox yang jauh lebih bersahabat untuk day-2 ops RS.<br>**Rook-Ceph:** Native K8s namun debugging OSD/PG via Talos sangat kompleks.<br>**Longhorn:** Ringan & mudah untuk volume blok `RWO` K8s (<50 node). | **Ceph:** Butuh minimal 3–4 node, jaringan storage khusus ≥25GbE (min. 10GbE), RAM OSD cukup besar.<br>**Longhorn:** Terutama blok `RWO` (lemah untuk multi-protocol object/shared file masif seperti arsip PACS). | **Rekomendasi Hibrida Bersih:** **Proxmox Native Ceph** mengelola pool NVMe/HDD + **Ceph RGW (S3 WORM Object Lock)** di tingkat hypervisor/storage, lalu K8s (Talos/RKE2) mengaksesnya lewat `ceph-csi` untuk PVC umum & S3 bucket PACS/TTE. Hindari *double-replication penalty* pada PostgreSQL (lihat sub-bab 2.3). |
| **PostgreSQL High Availability** | **CloudNativePG (CNPG) `1.31.0`** vs **Patroni + etcd** | **CNPG:** CNCF Incubating; mengelola full-lifecycle PostgreSQL (mendukung PG 15–19; direkomendasikan **PostgreSQL 18** demi kompatibilitas stabil **TimescaleDB & pgvector**, sementara PG 19 opsional untuk klaster non-Timescale), tanpa ketergantungan external `etcd` (menghindari *anti-pattern etcd-on-etcd*), native `Pooler` (**PgBouncer**), native **Barman Cloud** ke S3 WORM, dan native OpenTelemetry logging.<br>**Patroni:** Teruji lama untuk VM non-K8s. | **CNPG:** Terikat pada klaster Kubernetes (jika K8s total down, DB ikut terdampak kecuali K8s HA solid).<br>**Patroni:** Membutuhkan DCS eksternal (`etcd`/Consul) terpisah yang menambah kompleksitas operasi. | **Rekomendasi Utama:** **CloudNativePG `1.31.0`** di klaster K8s untuk seluruh database modular SIMRS + ekstensi **TimescaleDB & pgvector**; gunakan *local/dedicated high-IOPS volume* (bukan Ceph replica-3 berlapis untuk menghindari *write amplification*, karena CNPG sudah melakukan replikasi streaming 3x di level PostgreSQL!). **Patroni** dipakai hanya jika DB diputuskan di-host di VM terpisah di luar K8s. |

---

### 2.3 Target SLA, RPO, RTO & Mekanisme Failover PostgreSQL HA

| Parameter Target | Nilai Target Arsitektur | Mekanisme Pencapaian Teknis |
| :--- | :--- | :--- |
| **Ketersediaan Layanan (SLA)** | **99,95% – 99,99%** (Maks. *unplanned downtime* ~52,6 menit s.d. 4,38 jam/tahun) | Klaster multi-node aktif lokal (zero SPOF pada server, switch, PDU, UPS), rolling upgrade tanpa downtime, serta ketiadaan ketergantungan pada ISP luar untuk operasional klinis internal. |
| **RPO (*Recovery Point Objective*)** | **0 detik** (kegagalan 1 node lokal) / **< 5 menit** (target praktis **≤ 60 detik** untuk bencana total gedung/DR) | Replikasi streaming sinkron/semi-sinkron antar 3 instance CNPG (1 Primary + 2 Standby lintas node fisik berbeda) + *Barman Cloud continuous WAL archiving* setiap ≤60 detik atau per 16MB segmen ke S3 lokal dan direplikasi real-time ke Sovereign DR Site. |
| **RTO (*Recovery Time Objective*)** | **< 30 detik** (failover HA lokal) / **< 15 menit** (cutover ke Warm Sovereign DR Site) | Deteksi *quorum* otomatis oleh CloudNativePG/K8s API server + promosi standby otomatis; untuk DR Site, aktivasi DNS/routing VPN + promosi PostgreSQL Warm Standby + sinkronisasi Argo CD terotomasi dalam skrip *runbook* <15 menit. |

---

### 2.4 Kalkulasi Sizing Realistis 10 Tahun (2026–2036+) & Retensi 25 Tahun

Model kapasitas disusun realistis untuk profil **UOBK RSD Sidawangi Provinsi Jawa Barat**: kapasitas awal ~138–150 TT (termasuk 8 TT Isolasi Tekanan Negatif TB-MDR) dengan proyeksi ekspansi menuju **200–250 TT** dalam 10 tahun ke depan, serta profil utilisasi tinggi pada pencitraan paru (X-Ray Thorax masif, CT-Thorax irisan tipis, dan Video Bronkoskopi).

#### A. Proyeksi Pertumbuhan Data 10 Tahun (2026–2036) & Proyeksi Kumulatif Retensi 25 Tahun (2026–2051)

Asumsi beban dasar **Tahun ke-1 (2026–2027)** dengan tingkat pertumbuhan tahunan gabungan (*CAGR*) moderat **8% per tahun** (memperhitungkan kenaikan kunjungan spesialis paru, layanan KRIS, dan peningkatan resolusi citra/video medis serta log IoMT):

| Jenis Beban Data | Estimasi Ukuran per Unit / Studi | Volume Rata-Rata Harian (Tahun 1) | Pertumbuhan Tahun 1 (2026) | Proyeksi Harian Tahun 10 (2036, ~2x Tahun 1) | Kumulatif Raw Data 10 Tahun (2026–2036) | Proyeksi Kumulatif Raw Data 25 Tahun (2026–2051) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **1. OLTP RME, Billing, ERP, Audit Log Hash-Chained** | ~500 KB/kunjungan lengkap + audit | ~450 kunjungan/hari + transaksi | **~0,15 TB/thn** | ~900 kunjungan/hari | **~2,2 TB** | **~11 TB** |
| **2. TimescaleDB Telemetry IoMT (ICU/Isolasi/RPM)** | ~5 MB/pasien monitor/hari | ~30 bed aktif monitor/RPM | **~0,08 TB/thn** | ~120 bed/pasien RPM aktif | **~1,5 TB** | **~8 TB** |
| **3. Dokumen PDF/A-3 Ber-TTE BSrE & Consent** | ~1,5 MB/episode berkas klaim/resume | ~400 berkas/hari | **~0,22 TB/thn** | ~800 berkas/hari | **~3,2 TB** | **~16 TB** |
| **4. DICOM Chest X-Ray (DR/CR)** | ~20 MB/studi (PA + Lateral) | ~90 studi/hari | **~0,66 TB/thn** | ~180 studi/hari | **~9,5 TB** | **~48 TB** |
| **5. DICOM CT-Thorax (High-Res Thin Slice)** | ~450 MB/studi (rata-rata dgn MPR) | ~18 studi/hari | **~2,96 TB/thn** | ~40 studi/hari | **~43 TB** | **~216 TB** |
| **6. Video Bronkoskopi (DICOM H.265/MP4 terenkapsulasi)** | ~1,5 GB/prosedur (5–10 menit HD)* | ~3 prosedur/hari | **~1,64 TB/thn** | ~8 prosedur/hari | **~24 TB** | **~120 TB** |
| **7. Spirometri, USG, EKG, Foto Klinis & Log SOC (Wazuh/Suricata)** | Gabungan waveform/PDF & log 24/7 | ~100 studi + log | **~0,80 TB/thn** | ~250 studi + log | **~12 TB** | **~58 TB** |
| **TOTAL DATA MENTAH (RAW)** | — | **~17,8 GB/hari** | **~6,51 TB/thn** | **~38–42 GB/hari** | **~95,4 TB** | **~477 TB** |

> **Catatan Krusial Video Bronkoskopi (*):** Jika perangkat endoskopi/bronkoskopi mengekspor format mentah/AVI tak terkompresi (~4–6 GB/prosedur), konsumsi storage melonjak 3–4× lipat! Gateway IoMT/DICOM wajib mengonversi otomatis saat *ingest* ke **DICOM Encapsulated H.264/H.265** (menghemat hingga 75–80% ruang tanpa menurunkan kualitas klinis). Selain itu, arsitektur wajib memakai **3-Tier Storage Lifecycle**:
> - **Tier 1 (Hot NVMe):** OLTP PostgreSQL + citra/dokumen aktif 0–6 bulan (~15–20 TB usable).
> - **Tier 2 (Warm Enterprise HDD/SSD Cache):** Arsip PACS & RME 6 bulan – 5 tahun (~60–80 TB usable).
> - **Tier 3 (Cold S3 WORM / Sovereign DR & LTO-9 Immutable Vault):** Arsip >5 s.d. 25 tahun (memanfaatkan *Erasure Coding* `EC 4+2` atau `6+2` alih-alih replikasi penuh 3× untuk menekan biaya fisik secara drastis).

#### B. Spesifikasi Pengadaan Infrastruktur Bertahap (CapEx Realistis BLUD)

Agar sesuai kemampuan anggaran BLUD Pemprov Jawa Barat sekaligus tidak kekurangan kapasitas saat memasuki fase AI, pengadaan dibagi menjadi dua gelombang:

| Komponen Infrastruktur | Gelombang 1: Fondasi HA & Kepatuhan (Tahun 1–3 / 2026–2029) | Gelombang 2: Ekspansi Storage & Sovereign AI (Tahun 4–10 / 2030–2036) |
| :--- | :--- | :--- |
| **Compute & Hyperconverged Cluster (On-Prem)** | **4 Unit Server Enterprise 2U** (masing-masing: Dual AMD EPYC / Intel Xeon 2×32 Core, **384–512 GB DDR5 ECC RAM**, 2× Dual-Port 25GbE SFP28 NIC [Storage/Cluster] + 2× 10GbE NIC [Client/Mgm], Dual Redundant PSU 1600W). Total awal: **256 Cores, 1,5–2 TB RAM**. | Penambahan **+2 s.d. 4 Node Compute/Storage** secara horizontal (*zero downtime*) menyesuaikan pertumbuhan pasien & layanan spesialisasi baru. |
| **Storage On-Prem (Ceph 3-Tier)** | **NVMe Pool (Tier 1):** 4× 3,84 TB Enterprise NVMe U.3 per node (~60 TB Raw -> ~20 TB Usable Replica-3).<br>**Capacity Pool (Tier 2/WORM):** 6× 16 TB Enterprise SAS/SATA HDD + NVMe WAL/DB per node (~384 TB Raw -> ~120 TB Usable Replica-3 atau ~240 TB via EC). | Tambah *disk shelf* / node kapasitas 200–300 TB Raw untuk menampung pertumbuhan PACS CT-Thorax & Bronkoskopi menuju >10 tahun. |
| **Dedicated GPU Sovereign AI Node** | **1 Node AI Pilot (Tahun 2–3):** 1× GPU Enterprise **48–80 GB VRAM** (mis. NVIDIA L40S 48GB atau H100/H200 NVL 80–141GB), 256 GB RAM, NVMe lokal 4 TB — cukup untuk **CAD Chest X-Ray TB + Whisper ASR + LLM MedGemma/Qwen terkuantisasi**. | Upgrade ke **2–4× GPU 80+ GB VRAM** (*Tensor Parallelism* di vLLM) untuk *Ambient Voice-to-SOAP* simultan di puluhan poli + analitik prediktif real-time & Digital Twin. |
| **Immutable Air-Gapped Backup** | **1 Dedicated Backup Server (Hardened Linux)** + **Tape Library LTO-9** (kapasitas 18 TB native / hingga 45 TB terkompresi per kartrid; rotasi vault offline mingguan/bulanan). | Penambahan kartrid pita LTO-9 / migrasi generasi LTO-10 untuk arsip dingin jangka panjang 25 tahun. |
| **Sovereign DR Site (PDN / Diskominfo Jabar)** | Alokasi awal **32–64 vCPU, 128–256 GB RAM, 30 TB S3 WORM + Block Storage** (Warm Standby untuk DB PostgreSQL & layanan kritikal IGD/RME + arsip PDF TTE). | Skalabilitas elastis mengikuti pertumbuhan data aktif RME & indeks DICOM prioritas (50–100+ TB S3 Sovereign). |

#### C. Proyeksi Tambahan Sizing & Keamanan Modul Ekspansi Masa Depan (2026–2036+)

Apabila UOBK RSD Sidawangi mengaktifkan modul-modul ekspansi strategis pada Fase 2–4 (2028–2036+), kapasitas storage dan keamanan *edge* perlu ditambah di luar baseline dasar (Tabel 2.4.A) sebagai berikut:

| Modul Ekspansi Masa Depan | Karakteristik Beban & Ukuran Per Studi/Sesi | Asumsi Utilisasi Aktif Tahunan | Tambahan Kapasitas/Tahun | Proyeksi Tambahan 10 Tahun | Kebijakan Retensi & Optimasi Storage |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1. Cath Lab (*Cine-Angiography* / XA)** | **0,5 – 3,0 GB/studi** (rata-rata ~1,4 GB; hingga 5 GB utk PCI kompleks 15–30 fps) | 3–5 tindakan/hari (~1.200 studi/thn) | **~1,7 TB/thn** | **~17 – 25 TB** | Kompresi *lossless/visually lossless* DICOM XA di VNA; migrasi ke Tier 2/3 pasca 90 hari. |
| **2. Radioterapi (*DICOM-RT* & CBCT Harian)** | **0,1 – 0,5 GB/paket terapi** (CT simulasi + RTSTRUCT/RTPLAN/RTDOSE) + CBCT harian ~150 MB/fraksi | 400 paket/thn (~20 fraksi CBCT/pasien) | **~1,4 TB/thn** | **~14 – 20 TB** | Paket CT Simulasi + RTPLAN/DOSE/STRUCT wajib disimpan **≥25 tahun**; verifikasi CBCT lama dipindahkan ke Tier 3 *Erasure Coding*. |
| **3. Sleep Lab / Polisomnografi (PSG + Video Malam)** | **2,0 – 10,0+ GB/studi** (waveform EDF 50–200 MB + rekaman video inframerah 8–10 jam)* | 2 studi/malam (~600 studi/thn, rata-rata 4 GB/studi H.265) | **~2,4 TB/thn** | **~24 – 32 TB** | **Kebijakan Retensi Berjenjang:** Waveform EDF + laporan skor AHI + klip video peristiwa apnea wajib simpan **25 tahun**; video mentah kontinu 8 jam dapat dipangkas/diarsipkan setelah 3–5 tahun sesuai kebijakan Komite Medik/RM. |
| **4. Endoskopi GI (Gastro/Kolono/ERCP)** | **0,8 – 2,0 GB/prosedur** (rata-rata ~1,2 GB DICOM H.265) | 5 tindakan/hari (~1.500 prosedur/thn) | **~1,8 TB/thn** | **~18 – 24 TB** | Transcoding wajib H.264/H.265 saat *ingest* di IoMT Gateway (selaras Bronkoskopi). |
| **5. MCU Korporasi, HD, RS Pendidikan & Ringkasan Genomik** | X-Ray MCU ~20 MB, PDF/Spirometri ~2 MB, telemetri HD & VCF/tNGS | ~20.000 peserta MCU/thn + 30 mesin HD + 500 tNGS TB-RO | **~1,2 TB/thn** | **~12 – 18 TB** | File mentah FASTQ/BAM WGS/tNGS ratusan GB tetap disimpan di repositori Labkesmas/BGSi atau bucket arsip terpisah, hanya ringkasan varian klinis VCF/FHIR yang masuk DB RME. |
| **TOTAL TAMBAHAN EKSPANSI** | — | — | **~8,5 TB/thn** | **~85 – 119 TB** | **Gabungan Total 10 Tahun (Core 95,4 TB + Ekspansi ~100 TB):** **~180 – 215 TB Raw** -> terakomodasi mudah via ekspansi node kapasitas Ceph Gelombang 2 (`EC 4+2` / `6+2`) + Tier 3 LTO-9/Sovereign DR. |

##### Arsitektur Keamanan *Mobile Respiratory Clinic* (Bus Rontgen & TCM Keliling — *Disconnected Edge Node*)

Untuk layanan jemput bola skrining TB/paru di wilayah Ciayumajakuning dan kawasan industri Rebana Jabar, unit server/laptop akuisisi di atas bus keliling beroperasi sebagai **Disconnected Edge Node** dengan ancaman unik (risiko pencurian fisik kendaraan/perangkat di lapangan, manipulasi port USB, dan sinyal seluler/satelit putus-nyambung). Arsitektur keamanannya mewajibkan 4 kontrol keras:
1. **Full Disk Encryption `LUKS2` + Hardware-Bound `TPM 2.0`:** Seluruh partisi sistem dan penyimpanan lokal DICOM/SQLite dienkripsi menggunakan **LUKS2 (AES-256-XTS)** dengan kunci dekripsi yang di-seal ke chip **TPM 2.0** (*PCR Sealing* pada bootloader, kernel, dan initramfs via `systemd-cryptenroll` / Clevis). Apabila hardisk dicabut dari bus atau *bootloader* dimodifikasi untuk membobol data pasien, TPM otomatis menolak melepaskan kunci dan data tetap tidak terbaca.
2. **Akses Lokal Zero-Trust & Auto-Purge Terkendali:** Radiografer dan analis TCM wajib login menggunakan MFA lokal (Smartcard NFC / FIDO2 offline-cached credential) dengan *screen auto-lock* 120 detik dan blokir total port USB eksternal. Segera setelah data citra/TCM selesai disinkronkan ke RS dan menerima tanda terima integritas kriptografis (**Cryptographic ACK + SHA-256 Match**), cache PHI pasien di node bus otomatis dibersihkan (*auto-purge* terjadwal, mis. TTL maksimal 72 jam pasca-sync) sehingga bus tidak menimbun puluhan ribu data historis.
3. **Sinkronisasi Terowongan `mTLS` Hardware-Backed:** Sertifikat klien X.509 node bus ditanam secara non-ekspor di dalam **TPM 2.0**. Ketika bus memperoleh koneksi 4G/5G/Starlink atau melakukan *docking* di jaringan karantina khusus (`VLAN-30 Edge Sync`) saat kembali ke garasi RS, sinkronisasi batch delta SQLite + citra DICOM H.265/DX dilakukan melalui terowongan **mTLS dua arah** menuju Gateway Sidawangi.
4. **Remote Wipe & Geofencing Alert:** Agen manajemen perangkat (MDM/Wazuh Edge) mendukung perintah *remote lock/cryptographic wipe* otomatis jika perangkat dilaporkan hilang atau gagal melakukan *heartbeat check-in* melampaui batas waktu SOP operasional.

---

### 2.5 Redundansi Fisik, Jaringan Klinis Wi-Fi 6E/7 & Fasilitas Ruang Server

1. **Redundansi WAN (Dual-ISP BGP / SD-WAN):**
   - Minimal **2 ISP berbeda infrastruktur fisik dan jalur *last-mile*** (mis. Telkom Astinet jalur jalan raya utama + Biznet/ICON+ jalur alternatif) yang diterminasi pada *Active-Passive / Active-Active HA Next-Gen Firewall (NGFW) Pair*.
   - Konfigurasi **SD-WAN + BGP / SLA Probe** untuk *failover* otomatis <3 detik dan *dedicated VPN tunnel* ke PDN / Diskominfo Pemprov Jabar.
2. **Jaringan Inti & Wi-Fi 6E / Wi-Fi 7 Klinis (Pita 6 GHz Resmi Indonesia):**
   - **Core Switch HA:** Sepasang switch L3 25GbE/100GbE dalam konfigurasi MLAG/Stacking dengan dua jalur fiber (*dual-homed*) menuju setiap rak server dan switch akses PoE++ di tiap gedung (IGD, Poliklinik, Pagoda TB-MDR, Ruang Isolasi, IBS/OK, Rawat Inap).
   - **Wi-Fi 6E / Wi-Fi 7 Klinis:** Memanfaatkan regulasi terbaru **Permen Komdigi No. 2 Tahun 2025** dan **Kepmen Komdigi No. 12 Tahun 2025** yang resmi membuka spektrum **6 GHz (5925–6425 MHz, lebar pita 500 MHz)** di Indonesia (*Class Permit*, perangkat bersertifikat SDPPI dengan *Indonesia region lock*).
   - Penggunaan pita 6 GHz khusus untuk perangkat klinis modern (**tablet visite dokter, cart BCMA perawat, mobile X-ray, RTLS, dan komunikasi alarm medis**) menghilangkan interferensi dari spektrum padat 2,4/5 GHz, mendukung latensi rendah dan *fast roaming* (`802.11r/k/v`) saat perawat mendorong troli BCMA melintasi koridor bangsal.
3. **Kelistrikan, Pendinginan & Proteksi Fisik Ruang Server (Menuju TIA-942 Rated-2/3):**
   - **Daya Kritis:** **UPS Online Double-Conversion konfigurasi N+1** dengan otonomi baterai minimal 45–60 menit pada beban puncak, terhubung **ATS (Automatic Transfer Switch)** ke **Genset Rumah Sakit** dengan cadangan bahan bakar operasional ≥72 jam. Setiap rak dilengkapi **Dual-PDU (Jalur A dari UPS-1, Jalur B dari UPS-2/Bypass)**.
   - **Pendinginan & Lingkungan:** **Precision Air Conditioning (PAC) N+1** menjaga suhu 18–24°C dan kelembaban relatif 45–55%, dilengkapi sensor kebocoran air (*water leak rope*) di bawah lantai panggung (*raised floor*) yang terhubung ke sistem monitoring Prometheus/Alertmanager.
   - **Pemadam Kebakaran & Akses Fisik:** Sistem pemadaman otomatis **Clean Agent (FK-5-1-12 / Novec 1230 atau FM-200)** yang aman bagi perangkat elektronik (dilarang menggunakan *sprinkler air* di ruang server!), pintu tahan api dengan akses ganda (biometrik + kartu RFID + pencatatan log), serta CCTV 24/7.

---

### 2.6 Business Continuity Plan (BCP) & Prosedur Downtime Terkendali

Ketahanan operasional 24/7/365 menuntut skenario transisi mulus ketika terjadi gangguan parsial hingga bencana total:

| Level Gangguan | Skenario Kejadian | Mekanisme Transisi Teknis Otomatis | SOP Klinis & Rekonsiliasi Pasca-Pemulihan |
| :--- | :--- | :--- | :--- |
| **Level 1 — Gangguan Eksternal / ISP** | Putus koneksi internet (BPJS/SATUSEHAT/BSrE tidak terjangkau) | Layanan lokal RS **berjalan normal 100%**. *Integration Hub* otomatis menampung antrean bridging ke **Transactional Outbox / DLQ**. | Surat rujukan/SEP dibuat manual darurat jika sistem BPJS nasional down; otomatis disinkronkan saat koneksi pulih. |
| **Level 2 — Gangguan Jaringan Lokal / Wi-Fi Unit** | Putus kabel fiber ke gedung rawat inap / IGD | **Offline-First PWA** di tablet/PC unit tetap menampilkan data pasien aktif dari **IndexedDB / SQLite-WASM terenkripsi** (TTL 12 jam) dan menyimpan antrean pencatatan TTV/BCMA lokal. | Saat LAN/Wi-Fi kembali aktif, klien sinkron otomatis memakai **Idempotency Key + Optimistic Locking (`version`)** untuk mendeteksi konflik CPPT/stok. |
| **Level 3 — Kegagalan 1–2 Node Server Lokal** | Kerusakan hardware/PSU/disk node | Proxmox HA & CloudNativePG otomatis melakukan *failover* <30 detik ke node sehat; pasien & klinisi hanya mengalami *reconnect* sesaat. | Tidak perlu formulir kertas; verifikasi status antrean & integrasi outbox oleh piket IT. |
| **Level 4 — Gangguan Total Ruang Server / Insiden Siber (Ransomware)** | Kebakaran, listrik+genset padam total, atau isolasi jaringan darurat akibat serangan | 1. Aktivasi **Downtime Continuity Mode**: Tiap pos IGD/ICU/Bangsal/Farmasi membuka **Downtime Read-Only Snapshot** (ringkasan pasien aktif, alergi, jadwal obat e-MAR 24 jam ke depan) yang dicetak/disinkronkan berkala tiap 60 menit ke PC Downtime khusus ber-UPS lokal.<br>2. TTIS mengisolasi segmen terinfeksi dan memicu cutover **Warm Sovereign DR Site (<15 menit)** via jalur seluler/Starlink darurat atau ISP cadangan jika klaster lokal dimatikan untuk forensik. | Penggunaan **Formulir Kertas Downtime Bernomor Seri** (Triase IGD, Resep Darurat, CPPT, Berita Acara Tindakan OK).<br>**Rekonsiliasi Wajib (<24 jam pasca-pulih):** Petugas RM & perawat menginput ulang seluruh transaksi kertas berdasarkan **stempel waktu kejadian asli (*clinical event timestamp*)** dan menandai `entry_source=DOWNTIME_RECOVERY`, diikuti audit KLPCM dan pengecekan duplikasi tagihan. |

---

## PILAR 3 — Visi, Arsitektur Inovasi & Peta Jalan >10 Tahun (2026–2036+)

### 3.1 Prinsip Arsitektur Medical AI Berdaulat (*Sovereign On-Premise AI Inference*)

Mengirimkan citra rontgen paru, rekam suara konsultasi dokter–pasien, atau catatan klinis pasien ke API AI publik lintas negara melanggar beberapa garis merah sekaligus:
1. **Kepatuhan PP 71/2019 & UU PDP / PP 33/2026:** Data kesehatan adalah **Data Pribadi Spesifik** milik PSE Lingkup Publik yang wajib berada di wilayah Indonesia; transfer lintas batas tanpa mekanisme hukum memadai dan persetujuan eksplisit berisiko sanksi administratif hingga 2% penerimaan. Terlebih **Pasal 120–121 PP 33/2026** mewajibkan **DPIA** sebelum pemrosesan berbasis AI.
2. **Tata Kelola ISO/IEC 42001 (AIMS) & Regulasi SaMD:** Setiap modul AI klinis dikategorikan sebagai perangkat bantu keputusan (*Decision Support*) atau berpotensi masuk ranah **SaMD (*Software as a Medical Device*)**. Seluruh inferensi wajib tunduk pada: (a) **Human-in-the-Loop (HITL)** mutlak, (b) pencatatan versi model & *confidence score* di audit log, (c) pemantauan *model drift* & bias demografis populasi Jawa Barat, serta (d) *kill-switch* klinis instan.
3. **Pola Integrasi Standar:** Mesin **Sovereign AI Inference** (berbasis **vLLM / NVIDIA Triton / MONAI Deploy** di node GPU lokal *air-gapped*) tidak menembak database SIMRS secara langsung, melainkan terhubung lewat **CDS Hooks**, **SMART on FHIR v2**, dan **DICOMweb (STOW-RS / WADO-RS)**.

---

### 3.2 Lima Klaster Medical AI Prioritas UOBK RSD Sidawangi

#### 1. AI CAD (*Computer-Aided Detection*) Chest X-Ray & CT-Thorax (Unggulan RS Paru)
* **Konteks Lokal:** Kemenkes RI pada 2025–2026 telah mendorong akselerasi skrining TB menggunakan AI (termasuk kerja sama Kemenkes–Qure.ai **qXR**, adopsi **CAD4TB** oleh Delft Imaging, evaluasi **Lunit INSIGHT CXR**, serta inovasi lokal UGM **TBScreen.AI** di bawah Perpres 67/2021). Sebagai RS Paru rujukan, Sidawangi menangani volume besar rontgen toraks dan CT-Thorax.
* **Alur Teknis End-to-End (Latensi <15 detik):**
  1. Modalitas DR/CT mengirim studi ke **Orthanc `1.13.1`** / VNA PACS (`C-STORE`).
  2. PACS memicu webhook DICOMweb ke layanan **AI Inference CAD On-Prem** (menggunakan model CAD komersial *on-prem appliance* teregistrasi Kemenkes atau model riset internal tervalidasi di atas MONAI).
  3. Mesin AI memproduksi **DICOM Structured Report (SR)** (skor probabilitas TB, nodul paru, efusi pleura, kavitas, pneumotoraks) + **Secondary Capture Heatmap Overlay** (menandai area lesi pada paru).
  4. Jika skor pneumotoraks/efusi masif/TB-aktif melebihi ambang kritis, **PACS Worklist otomatis menaikkan prioritas kasus** di layar Dokter Spesialis Radiologi & IGD (*critical triage flag*).
  5. **Penegasan Medis:** Output AI **bukan diagnosis final**; dokter radiologi/paru meninjau gambar asli berdampingan dengan *overlay* AI dan mengonfirmasi secara mikrobiologis (TCM/GeneXpert, BTA, kultur) sebelum dilaporkan ke SITB/SATUSEHAT.

#### 2. *Ambient Clinical AI / Voice-to-SOAP* Bahasa Indonesia & Istilah Medis
* **Masalah yang Diselesaikan:** Beban ketik dokumentasi CPPT/SOAP menyita hingga 40–50% waktu tatap muka dokter/perawat di poli paru dan IGD.
* **Arsitektur Lokal Bebas Kebocoran:**
  1. **Capture & Diarization:** Mikrofon ruang konsultasi poli menangkap percakapan alami Dokter–Pasien (dengan penanda persetujuan awal pasien sesuai UU PDP) dan memisahkan pembicara (*Speaker Diarization*).
  2. **ASR Medis Bahasa Indonesia (*Fine-Tuned*):** Menggunakan model **OpenAI Whisper** lokal yang di-*fine-tune* untuk mengatasi *code-switching* (Bahasa Indonesia + Bahasa Sunda/Cirebonan lokal pasien + istilah medis Latin/Inggris + nama obat KFA/formularium RS seperti *bedaquiline, linezolid, pretomanid*).
  3. **Clinical Structuring LLM (vLLM On-Prem):** Model open-weight terverifikasi (**MedGemma 2 [4B/26B MoE]** atau **Qwen 2.5/3/3.5** berlisensi Apache 2.0 yang diadaptasi klinis) menyaring percakapan non-medis (*small talk*) dan menyusun draf terstruktur **SOAP (Subjective, Objective, Assessment, Plan)** + usulan *order* lab/radiologi/resep.
  4. **Human-in-the-Loop Sign-Off:** Draf tampil di layar SIMRS dengan penanda warna (*AI-Drafted*). Dokter mengedit/memverifikasi lalu menandatangani secara digital (TTE/PIN) sebelum masuk ke *immutable RME ledger*. **Kebijakan Privasi Ketat:** Audio mentah otomatis dihapus permanen (*ephemeral memory / auto-purge*) segera setelah teks SOAP disetujui dokter.

#### 3. *Predictive Clinical Analytics* (Sepsis, Gagal Napas ICU, dan LTFU TB-MDR)
* **Deteksi Dini Sepsis & Dekompensasi Gagal Napas ICU:** Model *time-series* (mengonsumsi aliran TTV kontinu dari TimescaleDB + hasil AGD/lab) memprediksi risiko sepsis atau perburukan gagal napas akut **4–6 jam sebelum ambang NEWS2 kritis tercapai**, memicu peringatan *anti-alert-fatigue* berbasis tingkat kepastian tinggi ke perawat ICU & DPJP.
* **Prediksi Risiko Putus Berobat (*Loss to Follow-Up* / LTFU) Pasien TB-MDR (Klinik Pagoda):** Menggabungkan faktor jarak tempuh dari kecamatan di wilayah Ciayumajakuning, riwayat keterlambatan ambil obat, tren kepatuhan **VOT**, dan catatan efek samping obat (pemanjangan QTc EKG, gangguan pendengaran/audiometri, mual berat) untuk menandai pasien berisiko tinggi mangkir sehingga *case manager* TB-RO dapat melakukan intervensi kunjungan rumah/telekonseling lebih awal.
* **Prediksi Readmisi 30 Hari & Kejadian Efek Samping Obat (MESO):** Mengidentifikasi pasien PPOK/Asma berat yang rentan masuk IGD ulang dalam 30 hari pasca-pulang untuk diprioritaskan masuk program *Remote Patient Monitoring*.

#### 4. *AI Casemix & Coding Assistant* (Siap Transisi INA-CBG ke iDRG)
* **Konteks Transisi iDRG:** Berbeda dengan INA-CBG lama (3 tingkat keparahan), **iDRG** menerapkan **5 *Complexity Level* (Skala 0–4: No CC, Mild, Moderate, Severe, Catastrophic)** di mana pencatatan eksplisit diagnosis sekunder **CC (*Complication & Comorbidity*)** dan **MCC (*Major CC*)** oleh DPJP di RME sangat menentukan kecukupan tarif klaim.
* **Cara Kerja Aman & Anti-Fraud:**
  - Model NLP lokal memindai catatan CPPT, hasil lab/AGD (mis. hipokalemia, gagal ginjal akut, sepsis, gagal napas kronik), laporan bronkoskopi, dan resume medis secara *real-time* selama pasien masih dirawat.
  - Memberikan rekomendasi kode **ICD-10 / ICD-9-CM (serta pemetaan silang ke ICD-11)** dan menyoroti **kondisi klinis yang didukung bukti lab/radiologi namun belum ditulis eksplisit oleh DPJP sebagai diagnosis sekunder**.
  - **Guardrail Anti-Fraud (Permenkes 16/2019):** AI dilarang menghasilkan kode otomatis tanpa bukti klinis eksplisit (*no phantom/upcoding suggestion*); setiap usulan wajib melewati konfirmasi klinis DPJP dan verifikasi akhir Koder Casemix manusia.

#### 4A. Tata Kelola Keamanan, DPIA & Anti-Fraud AI *Smart e-Claim* / *Concurrent CDI*
Agar fitur "Jantung Rumah Sakit" (*Live Concurrent Coding, KMKB Cost-vs-Tariff Telemetry, & Smart Pre-Claim Validator*) tidak menjadi bumerang hukum maupun celah *fraud*:
1. **DPIA Wajib PP 33/2026 (Pasal 120–121):** Karena modul *AI Concurrent CDI* dan *Utilization Review* melakukan pemrosesan skala besar Data Pribadi Spesifik secara otomatis (*automated profiling & financial-clinical decision support*), DPO/PPDP wajib menyusun dan menandatangani **DPIA khusus AI Casemix & KMKB** sebelum diaktifkan di lingkungan produksi (wajib setelah **16 Januari 2027**).
2. **Pencegahan *Upcoding Bias* melalui *Explainability & Traceable Evidence Hash*:**
   - Mengacu pola **Hybrid Dual-Layer Engine**, model NLP/LLM lokal dilarang dilatih atau diberi *reward function* yang mengoptimalkan besaran rupiah tarif klaim (mencegah kecenderungan statistik *upcoding*). Evaluasi model hanya mengoptimalkan **akurasi klinis & kepatuhan Berita Acara (BA) Kesepakatan Kemenkes–BPJS Kesehatan**.
   - Setiap kandidat diagnosis CC/MCC atau *CDI nudge* wajib menyertakan **Evidence Anchor** (`document_id`, `observation_id` lab/radiologi, kutipan sumber, serta **SHA-256 snapshot hash bukti klinis**) yang dievaluasi ulang oleh **Deterministic Rules Engine** sebelum tampil di layar Koder/DPJP. Seluruh keputusan (diterima/ditolak + alasannya) dicatat permanen pada **Hash-Chained Immutable Audit Log** (lihat Sub-bab 1.5).
3. **Isolasi RBAC Ketat Tim Casemix / TKMKB vs Akun Klinis DPJP:**
   - **Separation of Duties Mutlak:** Akun Koder Casemix dan Auditor TKMKB hanya memperoleh akses **`READ_ONLY_CLAIM_EVIDENCE`** terhadap dokumen klinis RME serta hak tulis terbatas pada *worksheet* klaim dan pengiriman *CDI query* netral (*anti-leading query*). Koder/TKMKB **dilarang keras** memiliki izin mengubah CPPT, menambah diagnosis medis di RME, atau menandatangani dokumen atas nama DPJP. Sebaliknya, DPJP tidak berwenang memanipulasi *grouper override* maupun status pengiriman final E-Klaim/VEDIKA.

#### 5. *AI Operational & Supply Chain Forecasting*
* **Forecasting Kunjungan IGD & BOR Isolasi:** Memprediksi lonjakan kasus infeksi saluran napas musiman, kabut asap/polusi, atau KLB agar manajer ruangan dapat menyiapkan kapasitas TT isolasi tekanan negatif dan jadwal perawat jaga.
* **Optimasi Stok OAT TB-MDR & BHP Paru:** Memperhitungkan pola regimen pasien aktif di Klinik Pagoda + *lead time* pengadaan **E-Katalog LKPP** + aturan **FEFO**, sehingga mencegah kekosongan (*stockout*) obat lini kedua yang mahal maupun kedaluwarsa di gudang farmasi.
* **Dynamic Staff Rostering:** Membantu Kepala Bidang Keperawatan menyusun jadwal shift 24/7 yang adil dan memenuhi rasio beban kerja perawat ICU/Isolasi/IGD tanpa melanggar jam lembur ASN/BLUD.

---

### 3.3 *Smart Hospital*, IoMT & *Care Beyond Walls*

1. **Remote Patient Monitoring (RPM) & *Hospital-at-Home* (TB-MDR, PPOK, Asma):**
   - **Video Observed Therapy (VOT) Asinkron Terenkripsi:** Pasien Klinik Pagoda merekam video singkat menelan OAT harian via aplikasi pasien terenkripsi (*end-to-end encrypted* ke server RS lokal/sovereign, otomatis terhapus atau dipindah ke arsip terproteksi pasca-verifikasi perawat). Uji klinis terbaru (2024–2026) membuktikan VOT asinkron jauh lebih hemat biaya, menekan stigma, dan meningkatkan konsistensi kepatuhan minum obat TB-MDR dibanding kunjungan DOT konvensional.
   - **Smart Inhaler & Sensor Respirasi Rumah:** Pasien Asma/PPOK berisiko tinggi menggunakan *smart inhaler* (mencatat frekuensi penggunaan *reliever* SABA & teknik inhalasi), *Bluetooth Pulse Oximeter*, dan *Home Spirometer* yang menyalurkan metrik `FHIR Observation` ke dashboard pemantauan tim paru RS untuk mendeteksi eksaserbasi dini sebelum pasien jatuh ke gagal napas di IGD.
2. **Real-Time Locating System (RTLS — BLE / RFID / UWB di atas Wi-Fi 6E/7):**
   - **Pelacakan Aset Medis Kritis:** Penempelan tag BLE/RFID pada ventilator portabel, *infusion/syringe pump*, defibrillator, dan *mobile X-ray* guna memotong waktu pencarian perawat di saat gawat darurat serta memantau siklus kalibrasi/sterilisasi.
   - **Infant Security (Ruang Perinatologi & VK):** Gelang RFID/BLE *tamper-evident* pada bayi baru lahir yang terintegrasi ke kunci pintu akses perinatologi dan CCTV (memicu alarm instan jika gelang dilepas paksa atau bayi dibawa keluar zona tanpa otorisasi pencocokan gelang ibu-bayi).
   - **Alur Pasien & Kepatuhan Zona Infeksius:** Pelacakan waktu tunggu pasien IGD/OK tanpa nama publik, serta peringatan otomatis apabila peralatan portabel dari zona isolasi infeksius TB-MDR berpindah ke zona umum sebelum melalui proses dekontaminasi/CSSD.
3. **Kesiapan *Pharmacy Automation* / *Automated Dispensing Cabinets* (ADC):**
   - Antarmuka HL7/FHIR disiapkan sejak arsitektur inti untuk menyambungkan lemari obat otomatis **ADC (*single-access locked-lidded pockets*)** di IGD, ICU, Kamar Operasi, dan Ruang Rawat Inap utama.
   - Akses laci fisik terbuka hanya berdasarkan instruksi CPOE yang telah ditelaah Apoteker, menggunakan autentikasi biometrik/smartcard perawat, dan wajib saksi ganda digital untuk obat **High-Alert & Narkotika/Psikotropika**—menutup celah *medication error* (LASA/salah dosis) dan menyempurnakan siklus *closed-loop* BCMA/e-MAR.

---

### 3.4 *Precision Medicine*, Genomik, Regional HIE & *Post-Quantum Cryptography*

1. **Kesiapan Integrasi BGSi Kemenkes (Hub TB) & Farmakogenomik (*SatuDNA*):**
   - Kemenkes melalui **BGSi (*Biomedical and Genome Science Initiative*)** dan BB Binomika pada 2024–2026 memprioritaskan **surveilans genomik *Mycobacterium tuberculosis*** menggunakan **Whole Genome Sequencing (WGS) / targeted NGS (tNGS)** untuk mendeteksi mutasi resistensi OAT secara presisi (mempercepat penentuan regimen BPaL/BPaLM) serta layanan farmakogenomik melalui **SatuDNA (SATUSEHAT)**.
   - **Desain SIMRS Sidawangi:** Menyiapkan skema data berbasis **FHIR Genomics (`MolecularSequence`, `DiagnosticReport`, `Task`)** di CDR untuk menerima ringkasan laporan varian klinis patogen (profil resistensi gen *rpoB, katG, inhA, pncA, gyrA*) dan penanda farmakogenomik pasien (mis. status asetilator *NAT2* terkait risiko hepatotoksisitas Isoniazid), sementara **file mentah BAM/FASTQ berukuran puluhan GB** tetap disimpan di repositori Labkesmas/BGSi atau bucket arsip terpisah (tidak dimasukkan ke DB OLTP RME!).
   - Seluruh profil genetik pasien diperlakukan sebagai **Data Pribadi Spesifik tingkat tertinggi** (enkripsi kolom terpisah + *consent* eksplisit tergranular sesuai UU PDP).

2. **Arsitektur *Regional HIE* (Health Information Exchange) Pemprov Jawa Barat:**
   - Menyiapkan cetak biru pertukaran data klinis terfederasi antar-RSUD/RSD milik Pemprov Jawa Barat (berbasis **FHIR R4/R5, IHE XDS.b/MHD, Master Patient Index terfederasi / IHS SATUSEHAT, dan konektor Ekosistem Data Jabar / X-Road**).
   - Dampaknya di wilayah **Ciayumajakuning (Cirebon, Indramayu, Majalengka, Kuningan)**: pasien TB-RO atau kasus rujukan paru yang berpindah fasyankes ke/dari RSD Sidawangi tidak perlu mengulang pemeriksaan rontgen/TCM mahal karena ringkasan klinis & citra DICOM dapat diakses secara legal-aman melalui *Consent Gateway* Regional HIE dan i-Care.

3. ***Hospital Digital Twin* untuk Kapasitas & Simulasi Wabah:**
   - Menggabungkan aliran data real-time ADT (*Bed Management* KRIS & Isolasi), waktu tunggu IGD/Poli, pelacakan RTLS, dan telemetri sistem **HVAC Tekanan Negatif Ruang Isolasi TB-MDR** (sensor perbedaan tekanan Pa, pergantian udara ACH, suhu/kelembaban).
   - Memungkinkan direksi melakukan simulasi *what-if* di lingkungan virtual sebelum kejadian nyata: mis. *"Jika terjadi lonjakan 40 kasus infeksi pernapasan akut/KLB baru, berapa lama kamar isolasi tekanan negatif penuh, ruang rawat mana yang harus dikonversi menjadi zona kohor, dan bagaimana dampaknya terhadap suplai Oksigen sentral serta jadwal OK?"*

4. ***Post-Quantum Cryptography* (PQC — NIST FIPS 203, 204, 205) *Crypto-Agility*:**
   - **Ancaman *"Harvest Now, Decrypt Later"* (HNDL):** Dengan kewajiban retensi RME minimal **25 tahun (2026–2051+)**, pelaku ancaman siber dapat menyadap dan menyimpan lalu lintas terenkripsi atau salinan arsip hari ini untuk didekripsi di masa depan ketika komputer kuantum (*Cryptanalytically Relevant Quantum Computer*) mampu memecahkan RSA-2048 dan ECC P-256.
   - **Strategi Migrasi PQC Bertahap (Mengacu Standar Final NIST Agustus 2024 & CSF 2.0):**
     1. **Inventarisasi Kriptografi (*Cryptographic Bill of Materials* / CBOM):** Memetakan seluruh titik pemakaian algoritma RSA/ECC di TLS, VPN DR, sertifikat Keycloak, enkripsi DB, dan kunci TTE BSrE.
     2. **Lapisan Abstraksi Kriptografi (*Crypto-Agility*):** Aplikasi SIMRS tidak melakukan pemanggilan library kriptografi secara *hardcoded*; seluruh enkripsi dan *key-wrapping* dipanggil melalui API **OpenBao** / pustaka kriptografi modular (`OpenSSL 3.5+ / BoringSSL / liboqs`) sehingga algoritma dapat diganti lewat konfigurasi tanpa menulis ulang kode bisnis.
     3. **Hybrid PQC Transport (Fase 2–3):** Mengaktifkan pertukaran kunci **Hybrid TLS 1.3 (`X25519MLKEM768` — kombinasi ECDH klasik + NIST FIPS 203 ML-KEM)** terlebih dahulu pada terowongan VPN ke Sovereign DR Site dan koneksi layanan internal kritikal.
     4. **Tanda Tangan Digital & Arsip Jangka Panjang (Fase 3–4):** Siap mengadopsi **NIST FIPS 204 (ML-DSA)** dan **NIST FIPS 205 (SLH-DSA)** untuk sertifikat internal dan *re-timestamping* arsip dokumen RME WORM 25 tahun selaras dengan pembaruan standar infrastruktur kunci publik **BSrE BSSN**.

---

### 3.5 Peta Jalan Bertahap 10+ Tahun (2026–2036+) & Metrik Kematangan

```mermaid
flowchart LR
    F1["FASE 1: 2026 - Jun 2028<br/>Fondasi HA, Zero Trust & Compliance<br/>(PP 33/2026 Jan 2027 & PMK 6/2026 Jun 2028)"] --> F2["FASE 2: Jul 2028 - 2030<br/>EMRAM Stage 7, Closed-Loop & AI Pilot<br/>(iDRG Penuh, VNA PACS, AI CAD TB Pilot)"]
    F2 --> F3["FASE 3: 2030 - 2033<br/>Sovereign Medical AI & Smart Hospital<br/>(Voice-to-SOAP, RTLS, ADC, RPM, Hybrid PQC)"]
    F3 --> F4["FASE 4: 2033 - 2036+<br/>Precision Medicine & Regional HIE Jabar<br/>(BGSi WGS/Farmakogenomik, Digital Twin, Full PQC)"]
```

| Fase & Rentang Waktu | Sasaran Strategis & Tonggak Regulasi | Implementasi Keamanan, Infrastruktur & Inovasi | Target KPI & Maturitas Terukur |
| :--- | :--- | :--- | :--- |
| **Fase 1: Fondasi & Compliance Wajib**<br>*(Des 2026 – 12 Jun 2028)* | Kepatuhan penuh **PP 33/2026** (efektif 16 Jan 2027) & batas transisi **PMK 6/2026** (12 Jun 2028); RME terintegrasi SATUSEHAT/BPJS/SITB/BSrE. | • Klaster On-Prem HA 4-node (Proxmox 9.3 + Ceph + Talos/RKE2 + CloudNativePG) + Warm DR di PDN/Diskominfo Jabar.<br>• Keycloak OIDC + RBAC/ABAC + BTG + MFA FIDO2 + Sync STR/SIP.<br>• Enkripsi TLS 1.3/Cilium mTLS, OpenBao KMS, FLE+Blind Index NIK/HIV/TB-MDR, Ceph RGW WORM & 3-2-1-1-0 Air-Gapped.<br>• Micro-segmentasi VLAN, Wazuh+Suricata+CrowdSec, DevSecOps Trivy/Argo CD, Registrasi **TTIS RS ke Health-CSIRT**, DPO & DPIA awal. | • **SLA ≥ 99,95%**, RPO <5 mnt (WAL <60 dtk), RTO <15 mnt.<br>• **Indeks KAMI v5.0:** Skor ≥600 (Kategori "Cukup Baik/Baik").<br>• **HIMSS:** EMRAM Stage 5–6, INFRAM Stage 4–5.<br>• Simulasi *tabletop* CSIRT & uji *restore* backup: **0 error**, MTTD <15 mnt. |
| **Fase 2: EMRAM 7 & Closed-Loop Automation**<br>*(Jul 2028 – 2030)* | Pencapaian RS Digital Tanpa Kertas Penuh, kesiapan penuh iDRG, & pilot AI Klinis Lokal. | • Penambahan Node GPU AI Pilot + integrasi **AI CAD Chest X-Ray TB** (DICOM SR/Heatmap) & **AI Casemix iDRG Assistant** (HITL).<br>• Peluncuran **VOT Asinkron TB-MDR** Klinik Pagoda & *Wi-Fi 6E/7 (6 GHz)* di seluruh ruang perawatan untuk BCMA/e-MAR.<br>• Integrasi HSM fisik FIPS 140-3 untuk OpenBao, Audit Sertifikasi **ISO/IEC 27001:2022 & ISO 27799**, serta *Autonomous Privacy Pipeline* (Anonimisasi BI/Riset). | • **HIMSS:** **EMRAM Stage 7**, INFRAM Stage 6, DIAM Stage 5–6.<br>• **Indeks KAMI v5.0:** Kategori **"Baik" (>80% kepatuhan kontrol)**.<br>• Adopsi AI CAD untuk >85% X-Ray Thorax IGD/Poli Paru; waktu triase kasus kritis TB/pneumotoraks <1 menit. |
| **Fase 3: Sovereign AI & Smart Hospital IoMT**<br>*(2030 – 2033)* | Ekspansi klaster GPU berdaulat, otomasi farmasi fisik & monitoring pasien jarak jauh skala penuh. | • Ekspansi Node GPU vLLM: **Ambient Voice-to-SOAP Bahasa Indonesia** di seluruh poli, **Predictive Sepsis/Gagal Napas ICU**, & **Prediksi LTFU TB-MDR**.<br>• Implementasi **RTLS (BLE/RFID)** alkes kritis & *Infant Security* Perinatologi; integrasi **ADC Farmasi** di IGD/ICU/OK.<br>• **RPM & Hospital-at-Home** PPOK/Asma (*Smart Inhaler/Oximeter*); migrasi **Hybrid PQC (ML-KEM)** di VPN DR & link internal.<br>• Sertifikasi **ISO/IEC 27701 (PIMS)** & **ISO/IEC 42001 (AIMS)**. | • **SLA ≥ 99,99%** (INFRAM **Stage 7** & DIAM **Stage 7**).<br>• Penurunan beban ketik klinisi **≥50%** via Ambient AI (dengan 100% DPJP sign-off).<br>• Penurunan *medication discrepancy* di unit ADC ≥80%; angka LTFU TB-MDR turun signifikan; **0 insiden kebocoran data**. |
| **Fase 4: Precision Medicine & Regional HIE**<br>*(2033 – 2036+)* | Pengobatan presisi paru berbasis genomik & orkestrasi kesehatan lintas RS Pemprov Jawa Barat. | • Integrasi klinis penuh **BGSi Hub TB (WGS/tNGS M. tuberculosis)** & **Farmakogenomik SatuDNA** ke dalam CDS order OAT/obat.<br>• Operasional **Regional HIE Pemprov Jabar** (pertukaran data RME/DICOM terfederasi lintas RSUD se-Jawa Barat).<br>• **Hospital Digital Twin** aktif (integrasi HVAC tekanan negatif isolasi, ADT, RTLS & simulasi wabah).<br>• Migrasi penuh **PQC (FIPS 203/204/205)** & *re-sealing* arsip WORM RME 25 tahun. | • **100% arsip RME 25 tahun** terlindungi skema kriptografi tahan-kuantum (*crypto-agile*).<br>• *Turnaround time* penyesuaian regimen TB-RO berbasis data genomik & CDS real-time.<br>• Kematangan penuh seluruh domain HIMSS & ketahanan siber berkelanjutan tingkat regional. |

---

## Dependensi & Catatan Sinkronisasi Lintas Domain

Agar seluruh rancangan SIMRS dan infrastruktur UOBK RSD Sidawangi saling mengunci tanpa celah integrasi, poin-poin berikut menjadi **kontrak antarmuka wajib** bagi seluruh domain sejawat:

1. **Sinkronisasi ke Domain Regulasi, Hukum, RME & Akreditasi (`01-regulasi-hukum-rme-pdp-akreditasi.md`):**
   - Penyelarasan SOP **Break-the-Glass (BTG)** ke dalam kebijakan internal DPO/PPDP & bab MRMIK STARKES (batas waktu ulasan forensik <24 jam oleh Kepala RM & DPO).
   - Penyelarasan klausul **DPIA (Pasal 120–121 PP 33/2026)** sebagai prasyarat *go-live* sebelum mengaktifkan fitur AI CAD/Voice-to-SOAP, VOT, atau analitik prediktif.
   - Penyelarasan **Playbook Notifikasi Insiden 3×24 jam** (Pasal 114–115 PP 33/2026) dan **Berita Acara Pemusnahan Arsip ≥25 tahun** dengan kunci retensi `COMPLIANCE Mode` di WORM Object Storage (Ceph RGW/SeaweedFS).
   - Verifikasi aspek hukum penghapusan *raw audio* Ambient Clinical AI pasca-verifikasi DPJP serta pembatasan *cross-border transfer* data kesehatan/genomik.

2. **Sinkronisasi ke Domain Modul Klinis, RME & Spesialisasi Sidawangi (`02-modul-klinis-rme-dan-spesialisasi-sidawangi.md`):**
   - Implementasi **Patient Context Banner** & UI *warning* eksplisit pada sesi **Break-the-Glass (BTG)** (menampilkan hitung mundur durasi token darurat dan catatan wajib alasan medis) serta dukungan tombol *Tap-and-Go NFC Badge + auto-lock 120–180 detik* di terminal bersama IGD/Poli/Bangsal.
   - Penyediaan penanda **DS4P (*Very Restricted*)** pada layar RME untuk data sensitif (HIV/AIDS, kejiwaan, genomik BGSi) dan tombol/panel **Human-in-the-Loop** pada hasil *AI CAD Chest X-Ray* & draf *Ambient Voice-to-SOAP* (dilarang auto-commit ke ledger RME tanpa tanda tangan DPJP!).
   - Desain alur klinis **Downtime Continuity Mode** (verifikasi paket cetak otomatis 60-menit MAR/alergi di tiap nurse station + mekanisme input formulir kertas pasca-downtime dengan timestamp klinis asli).
   - Integrasi hasil **VOT asinkron Klinik Pagoda** & skor **risiko LTFU TB-MDR** langsung ke dashboard pemantauan perawat/case manager TB-RO.

3. **Sinkronisasi ke Domain Back-Office, Keuangan BLUD, Casemix iDRG & ERP (`03-modul-backoffice-blud-erp-casemix.md`):**
   - **Sinkronisasi HRIS/Kredensialing ke IAM:** Data status aktif **STR, SIP/SIPA/SIK, SPK, dan RKK** dari modul HRIS wajib menerbitkan event real-time ke **Keycloak/Policy Engine** agar akses tulis klinis dan otorisasi **TTE BSrE** otomatis tersuspensi saat izin kedaluwarsa.
   - **Pengaman Anti-Fraud AI Casemix:** Rekomendasi CC/MCC **iDRG** dari AI Assistant hanya boleh tampil di layar verifikasi Koder/DPJP apabila memiliki bukti dokumen klinis/lab/penunjang yang tertaut (*traceable evidence link*) agar patuh **Permenkes 16/2019**.
   - **Pemisahan Akses & Audit Keuangan BLUD:** Pegawai keuangan/kasir/gudang menerapkan MFA FIDO2 untuk otorisasi void billing, pengesahan SPP/SPM/SP3B ke Bank BJB/SIPD-RI, serta tidak diberi akses membaca rincian diagnosis sensitif (HIV/TB-MDR/psikiatri) pada layar kasir/tagihan.
   - **Perencanaan Anggaran RBA/BLUD:** Mengakomodasi skema CapEx & OpEx bertahap (Gelombang 1 vs 2) pada RBA BLUD Pemprov Jabar, termasuk kontrak pemeliharaan UPS/Genset/PAC/Clean Agent, langganan Dual-ISP, serta *replacement cycle* kartrid pita LTO-9 & sertifikasi ISO/Indeks KAMI.

4. **Sinkronisasi ke Domain Interoperabilitas, Bridging Nasional & IoMT (`04-interoperabilitas-bridging-satusehat-bpjs-iomt.md`):**
   - **Isolasi VLAN-30 (IoMT/PACS):** Seluruh perangkat medis (GeneXpert, Lab Analyzer, X-Ray DR/CT-Scan, Bronkoskopi, Spirometri, Ventilator ICU) **tidak diberi gateway internet** dan hanya berkomunikasi ke proxy Integration Hub/PACS melalui *port allowlist* yang diawasi **Suricata NIDS**.
   - **Normalisasi & Kompresi Ingest Video Bronkoskopi:** Integration Hub/DICOM Gateway wajib melakukan transcoding/enkapsulasi video bronkoskopi menjadi **DICOM H.264/H.265** saat *ingest* agar proyeksi kapasitas 25 tahun tetap terkendali.
   - **Keamanan Kredensial Outbound & Webhook:** Seluruh kunci API eksternal (SATUSEHAT OAuth2, BPJS `cons_id`/`user_key`/`secret`, BSrE passphrase/seal, Bank BJB H2H) disimpan di **OpenBao** (dilarang keras hardcoded atau di ConfigMap biasa!), dengan trafik melewati **VLAN-20 DMZ** (*outbound allowlist*) dan **Transactional Outbox + Idempotency Key** agar tahan pemutusan koneksi ISP/gangguan server pusat.
   - **Skema Standar AI & Genomik Masa Depan:** Hub wajib mendukung **DICOMweb (STOW-RS/WADO-RS)** untuk pipeline AI CAD Radiologi, **CDS Hooks / SMART on FHIR v2** untuk integrasi mesin AI & RPM, serta resource **FHIR Genomics** untuk integrasi hasil WGS TB-RO BGSi Kemenkes.

5. **Sinkronisasi ke Domain Arsitektur Teknis & Detail Rekayasa (`05-arsitektur-teknis-tech-stack-detail.md`):**
   - **Keselarasan Tech Stack DB & Object Store 2026:** Wajib mengacu pada **PostgreSQL 18 di atas CloudNativePG `1.31.0` + PgBouncer + Barman Cloud**, dengan *dedicated high-IOPS local/block pool* (menghindari *write amplification* replikasi ganda di atas Ceph), serta menggunakan **Ceph RGW `20.2.x` / SeaweedFS** (bukan MinIO CE yang sudah *archived*) sebagai penyedia S3 **WORM Object Lock (`COMPLIANCE Mode`)**.
   - **Implementasi Field-Level Encryption & Blind Indexing di Lapisan Data/API:** Kolom sensitif (`nik_encrypted`, `no_bpjs_encrypted`, flag/catatan `HIV/TB-MDR/psikiatri/genomik`) wajib menggunakan enkripsi AEAD via **OpenBao Transit** + kolom **HMAC-SHA256 Blind Index** (`nik_blind_idx`) yang diindeks B-Tree, ditambah **PostgreSQL Row-Level Security (RLS)** selaras klaim JWT Keycloak (`unit_id`, `btg_active`).
   - **Audit Log & Time Sync:** Seluruh event mutasi RME, *Break-the-Glass*, dan akses data sensitif wajib memakai timestamp **UTC tersinkronisasi NTP/PTP lokal** dan menulis ke tabel *append-only* berantai hash (*hash-chained*) yang rutin di-*flush* ke bucket S3 WORM.
   - **Crypto-Agility & Offline-First Security:** Pustaka enkripsi aplikasi dipisahkan lewat antarmuka abstraksi siap-PQC (**FIPS 203/204/205**), dan penyimpanan offline lokal di browser (**IndexedDB / SQLite-WASM** pada mode *degraded* IGD/Bangsal) **wajib dienkripsi menggunakan kunci sesi sementara yang terikat perangkat/pengguna** serta otomatis dibersihkan (*auto-wipe*) saat *logout* atau sesi kedaluwarsa.
   - **Keamanan Ekstensi Gelombang 2:** `simrs-device-agent` (ECR-to-EDC) diisolasi di `VLAN-55` dan hanya mengirim nominal/invoice (tanpa PAN/CVV); skema terisolasi modul masa depan (`mod_*`) mewarisi kontrol RBAC/ABAC/RLS yang sama; serta node edge SQLite pada Mobile Respiratory Bus mengikuti standar enkripsi `LUKS2 + TPM 2.0 + mTLS`.

6. **Sinkronisasi ke Domain Bridging Multi-Payer Non-BPJS, Dinkes & Payment Gateway (`07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`):**
   - **Reduksi Cakupan PCI-DSS v4.0.1:** Seluruh alur pembayaran kartu via web/kiosk wajib memakai HPP/Hosted Fields + Tokenization (dengan CSP/SRI Req. 6.4.3 & 11.6.1) dan terminal fisik kasir memakai **P2PE Hardware + `VLAN-55`** agar server SIMRS bebas dari penyimpanan PAN/CVV.
   - **Keamanan Kriptografi SNAP BI & Bridging Mitra:** *Private key* `SHA256withRSA`, kunci `HMAC-SHA512` SNAP BI, serta kredensial API **Bank BJB RKUD, JR-Care, e-PLKK BPJSTK, AdMedika, Mandiri Inhealth, Owlexa, Taspen, dan Asabri** wajib dikelola di **OpenBao `v2.7.3`** dengan validasi webhook ketat (*IP allowlist + anti-replay `X-TIMESTAMP` + verifikasi signature + idempotensi `X-EXTERNAL-ID`*).
   - **Privasi Data Kesehatan di Ekosistem Mitra:** Pengiriman data klaim ke TPA dan pelaporan ke Dinkes Jabar/Kab. Cirebon (termasuk skema layanan gratis non-BPJS) wajib menerapkan *consent* eksplisit UU PDP & *data minimization*.

7. **Sinkronisasi ke Domain Smart e-Claim, KMKB, Casemix & Clinical Pathway (`08-smart-eclaim-kmkb-casemix-clinical-pathway.md`):**
   - **DPIA & Tata Kelola AI Casemix:** Aktivasi modul *Concurrent Coding / AI CDI / KMKB Telemetry* wajib didahului pengesahan **DPIA PP 33/2026 (Pasal 120–121)** dan mematuhi tata kelola **ISO/IEC 42001**.
   - **Kontrol Anti-Upcoding & Audit Bukti:** Setiap rekomendasi iDRG (CC/MCC) atau validasi aturan BA Kesepakatan wajib menyertakan **Evidence Anchor + SHA-256 snapshot hash** tanpa optimasi berbasis nilai klaim (patuh PMK 16/2019).
   - **Isolasi RBAC Casemix/TKMKB vs DPJP:** Penegakan *Separation of Duties* mutlak di Policy Engine (`Cerbos/OPA`) sehingga Koder/TKMKB hanya memiliki akses `READ_ONLY` ke RME dan dilarang mengubah catatan klinis atau menandatangani CPPT atas nama DPJP.

8. **Sinkronisasi ke Domain Benchmark SIMRS Dunia & Modul Ekspansi Masa Depan (`09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`):**
   - **Alokasi Sizing & Retensi Modul Ekspansi (2026–2036+):** Rencana aktivasi modul **Cath Lab (cine-angiography), Radioterapi (DICOM-RT/CBCT), Sleep Lab PSG (video inframerah), Endoskopi GI, dan MCU Korporasi** wajib mengikuti proyeksi tambahan **~85–119 TB/10 tahun**, kebijakan kompresi DICOM H.264/H.265, serta aturan retensi terpisah untuk video mentah PSG vs data waveform EDF 25 tahun.
   - **Kontrol Privasi Portal HRD MCU Korporasi & RS Pendidikan:** Portal HRD korporasi hanya menampilkan *status fit/unfit okupasi* tanpa diagnosis medis sensitif (UU PDP), dan peserta didik (Co-Ass/PPDS) pada modul RS Pendidikan dibatasi dengan *role* bersupervisi yang mewajibkan *co-sign TTE DPJP* sebelum data final.
   - **Standar Keamanan Mobile Respiratory Bus:** Perangkat x-ray & TCM keliling wajib menerapkan enkripsi disk **`LUKS2 + TPM 2.0 (PCR Sealing)`**, *auto-purge* cache lokal pasca-ACK, dan sinkronisasi **`mTLS` hardware-backed** ke pusat data RSD Sidawangi.

9. **Sinkronisasi ke Domain Optimalisasi Klaim INA-CBG & iDRG Mastery (`10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md`):**
   - **Pengerasan Infrastruktur E-Klaim Dual-Running:** Seluruh pemanggilan `idrg_grouper`, `idrg_to_inacbg_import`, maupun *Shadow Preview Simulation* dari 7 pilar fitur optimalisasi klaim wajib melewati isolasi `interop-hub` + Cilium mTLS (Sub-bab 1.5), dengan kunci `AES-256-CBC`/`HMAC-SHA256` NCC disimpan di **OpenBao `v2.7.3`** serta dibatasi *rate-limiting* dan `PriorityClass: low-batch-casemix` agar tidak mengganggu latensi klinis IGD/ICU.
   - **Pembuktian Forensik Anti-Fraud 4 Syarat Kumulatif:** Setiap eksekusi simulasi *What-If*, *Live CC/MCC Radar*, dan *reedit_claim* wajib terekam dalam **Hash-Chained Immutable Audit Log (`audit.claim_optimization_ledger`)** yang disegel *Merkle Root* ke S3 WORM (`COMPLIANCE Mode`) guna menjamin akuntabilitas penuh terhadap **PMK No. 16 Tahun 2019**, **BPK**, **KPK**, dan **VEDIKA BPJS Kesehatan**.

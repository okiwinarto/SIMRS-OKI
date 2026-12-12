# Runbook Operasional Infrastruktur, High-Availability/DR & Cutover (`INFRA-DEPLOYMENT-RUNBOOK.md`)
## SIMRS Generasi Baru UOBK RSD Sidawangi Provinsi Jawa Barat

> **Versi Dokumen:** `v1.0.0-blueprint` | **Tanggal:** 12 Desember 2026  
> **Domain:** Infrastruktur On-Premise HA, Keamanan Jaringan & E-Klaim, Sovereign DR, & Operasional Cutover (`ADR-001` s.d. `ADR-012`)  
> **Basis Riset & Tata Kelola:** [05-arsitektur-teknis-tech-stack-detail.md](../research/05-arsitektur-teknis-tech-stack-detail.md), [06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md](../research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md), [SECURITY-COMPLIANCE.md](../governance/SECURITY-COMPLIANCE.md), [ADR-001-to-012-DECISION-LOG.md](../adr/ADR-001-to-012-DECISION-LOG.md)

---

## 1. Ringkasan Kontrak Operasional & Keputusan Terkunci

Runbook ini menjadi panduan operasional baku tim Infrastruktur, DevSecOps, dan TTIS UOBK RSD Sidawangi Provinsi Jawa Barat dalam membangun, mengoperasikan, memulihkan, dan melakukan *cutover* SIMRS 24/7/365 sepanjang horizon 2026–2036+ dengan mengunci keputusan berikut:

- **ADR-008 (Topologi Hybrid Sovereign HA + Warm DR + LTO-9):** klaster primer on-premise 4-node **Proxmox VE `9.3`** + **Native Ceph `20.2`** + **Talos Linux `v1.14.8` / RKE2 `v1.37.3+rke2r1`** + **CloudNativePG `1.31.0` (`PostgreSQL 18`)** berjalan mandiri **100% tanpa bergantung koneksi internet ISP** untuk operasional klinis IGD/Ranap/OK/Farmasi; dipadukan dengan **Warm Sovereign DR Site** di **PDN (Cikarang/Bekasi) / Data Center Diskominfo Pemprov Jawa Barat** (patuh PP 71/2019) serta *air-gapped* **Tape Library LTO-9** (`3-2-1-1-0`).
- **ADR-002 & ADR-003 (Stack & Isolasi E-Klaim):** Stack inti `Go 1.27.5`, `React 19.3`, `Next.js 16.5`, `Flutter 3.50`, `Valkey 9.2.2`, `NATS JetStream 2.15.3`, `Orthanc 1.13.1`, `ClickHouse 26.8 LTS`, `OpenBao v2.7.3`, `Harbor v2.16.0` (air-gapped), `Argo CD v3.6.6`. Container **E-Klaim Local Grouper (NCC)** dikunci di zona internal (`VLAN-10` / namespace `ns-eklaim-grouper`) dengan `Cilium v1.20.5` mTLS dan `PriorityClass: low-batch-casemix`.
- **ADR-004, ADR-005 & ADR-010 (Segmentasi 8 VLAN & Phasing):** Isolasi ketat **`VLAN-30`** (IoMT/PACS tanpa internet) serta **`VLAN-55`** (Payment Kiosk & `ECR-to-EDC` sesuai PCI-DSS v4.0.1 Wave 2); aktivasi bertahap modul ekspansi (`mod_mcu.*`, `mod_executive.*`, `mod_travel_vac.*` di Wave 2; 26 modul `mod_*.*` lainnya *dormant* hingga Phase 3–4).
- **ADR-007 & ADR-009 (Multi-Facility Ready & Cutover Aman):** Pemisahan `facility_id` + RLS sejak hari pertama serta transisi produksi via **Full Historical ETL Migration + Parallel Run 14–30 Hari**.

### Target SLA, RPO & RTO Terikat

| Parameter | Target Produksi Resmi | Mekanisme Pengendali |
| :--- | :--- | :--- |
| **Ketersediaan Layanan (SLA)** | **99,95% – 99,99%** | Klaster HA 4-node lokal (zero SPOF), Dual-Core Switch, Dual-PDU, UPS N+1 + Genset 72 jam, nol ketergantungan ISP untuk layanan klinis internal. |
| **RPO (*Recovery Point Objective*)** | **0 detik** (kegagalan 1 node lokal) / **< 5 menit** (target **≤ 60 detik** untuk bencana gedung ke DR) | Replikasi streaming sinkron/semi-sinkron 3-instance CNPG + *Barman Cloud continuous WAL shipping* setiap ≤60 detik ke Ceph RGW S3 WORM & DR Site. |
| **RTO (*Recovery Time Objective*)** | **< 30 detik** (failover HA lokal) / **< 15 menit** (cutover ke Warm Sovereign DR Site) | Quorum failover otomatis CNPG/K8s lokal; aktivasi terotomasi Warm Standby PostgreSQL + GitOps Argo CD + DNS/VPN di DR Site. |

---

## 2. Arsitektur Topologi Produksi Hybrid Sovereign HA & Warm DR

```mermaid
flowchart TB
    subgraph ONPREM["PRIMARY SITE: Ruang Server UOBK RSD Sidawangi (100% Independen dari ISP)"]
        direction TB
        USER["Terminal Klinis, IGD, ICU, OK, Farmasi & Wi-Fi 6E/7 (6 GHz)"] -->|"802.1X WPA3-Ent + TLS 1.3"| CORE["Core Switch HA Pair (25GbE/100GbE MLAG)"]
        MED["VLAN-30 IoMT/PACS: DR/CR, CT Thorax, Bronkoskopi, GeneXpert, SDC"] -->|"Strict Gateway Proxy (Nol Internet)"| CORE
        PAY["VLAN-55 Payment/Kasir: EDC P2PE & Kiosk"] -->|"mTLS ke Payment Orchestrator"| CORE
        CORE --> PVE["4-Node Proxmox VE 9.3 HA + Native Ceph 20.2 (NVMe Tier 1 + SAS Tier 2 + RGW S3 WORM)"]
        PVE --> K8S["Kubernetes HA (Talos v1.14.8 / RKE2 v1.37.3 + Cilium v1.20.5 eBPF mTLS)"]
        K8S --> PG["CloudNativePG 1.31.0 (PostgreSQL 18: 1 Primary + 2 Standby + PgBouncer)"]
        K8S --> EKLAIM["ns-eklaim-grouper (PriorityClass: low-batch-casemix, akses hanya via interop-hub)"]
        K8S --> OPS["OpenBao v2.7.3 + Keycloak 26.8.2 + Harbor v2.16.0 + Argo CD v3.6.6 + Wazuh/Suricata/CrowdSec"]
        PVE -->|"Air-Gapped Pull Backup"| VAULT["Hardened Backup Server + Tape Library LTO-9 (Vault Offline)"]
        PWR["UPS Online N+1 + ATS Genset >=72 Jam + PAC N+1 + Clean Agent Fire Suppression"] -.-> PVE
    end

    subgraph WAN["Redundant WAN: Dual-ISP BGP/SD-WAN + WireGuard/IPsec PQC-Ready"]
        ISP1["ISP-1 Fiber Jalur Utama"]
        ISP2["ISP-2 Fiber Jalur Alternatif"]
    end

    subgraph DR["WARM SOVEREIGN DR SITE: PDN / Data Center Diskominfo Pemprov Jabar (RI)"]
        DRPG["PostgreSQL 18 Warm Standby (WAL Streaming <=60 dtk)"]
        DRS3["S3 WORM Mirror (RME PDF/A-3 TTE, Audit Ledger & DICOM Prioritas)"]
        DRK8S["Standby K8s + Argo CD v3.6.6 (Siap Promosi < 15 Menit)"]
    end

    CORE -->|"Outbound Allowlist VLAN-20"| WAN
    PG -->|"WAL Shipping Terenkripsi"| WAN
    PVE -->|"S3 Async Replication"| WAN
    WAN --> DRPG
    WAN --> DRS3
    WAN -->|"Bridging Resmi"| EXT["SATUSEHAT, BPJS, SITB, BSrE, Bank BJB RKUD/SNAP BI, JR-Care, e-PLKK, TPA"]
```

### Keputusan Layer Platform & Storage (Tanpa Konflik *Write Amplification*)
1. **Hypervisor & Virtualisasi:** **Proxmox VE `9.3` (`9.3-1`)** di atas Debian 13 "Trixie" dengan **Ceph Tentacle `20.2`** dan **OpenZFS `2.4`**, memungkinkan koeksistensi mulus antara VM node Kubernetes dengan VM legacy middleware alat lab/radiologi serta appliance E-Klaim jika dipisahkan per VM/container.
2. **Klaster Kubernetes:** **Talos Linux `v1.14.8`** (immutabel, deklaratif via `talosctl`, zero SSH/drift) sebagai standar utama klaster aplikasi, atau **RKE2 `v1.37.3+rke2r1`** (Kubernetes `v1.37.3`) bila kebijakan Pemprov Jabar mensyaratkan OS Linux standar dengan profil CIS/FIPS bawaan.
3. **Aturan Krusial Storage Database vs Object Store:**
   - **Object & Archive (`Ceph RGW 20.2.x` / `SeaweedFS`):** Menyediakan S3 dengan **Object Lock (`COMPLIANCE Mode`)** untuk retensi 25 tahun PDF/A-3 TTE, `audit.claim_optimization_ledger`, dan backup WAL Barman. *(MinIO CE dilarang dipakai karena berstatus archived/unmaintained).*
   - **OLTP PostgreSQL `18` (`CloudNativePG 1.31.0`):** Volume data PG ditempatkan pada **dedicated high-IOPS local NVMe pool** (atau Ceph pool khusus tanpa replikasi berlapis ganda), karena CloudNativePG sudah melakukan replikasi streaming 3× di level PostgreSQL. Hal ini mencegah *write amplification* yang dapat memperlambat transaksi IGD/BCMA.

---

## 3. Peta Segmentasi 8 VLAN & Isolasi E-Klaim Local Grouper

### 3.1 Matriks Segmentasi Jaringan Zero Trust (8 Zona)

| VLAN ID | Nama Zona | Aset Utama di Dalam Segmen | Aturan Routing, Firewall & Kontrol Akses Wajib |
| :--- | :--- | :--- | :--- |
| **`VLAN-10`** | **Core Compute & Data Tier** | Node Proxmox/K8s (`simrs-core`, `PG 18 CNPG`, `OpenBao v2.7.3`, `Keycloak 26.8.2`, `Harbor v2.16.0`, `ns-eklaim-grouper`) | **Zero Direct Internet.** Ingress hanya dari `VLAN-20` (API Gateway / `interop-hub`) melalui Cilium eBPF mTLS. |
| **`VLAN-20`** | **Interop DMZ & Edge Gateway** | Envoy/APISIX Gateway, **Coraza WAF**, **CrowdSec v1.8.3**, `interop-hub` (Outbox Worker), BSrE Connector | Outbound **strict IP/domain allowlist** hanya ke SATUSEHAT, BPJS, SITB, BSrE, Dukcapil, Bank BJB/SNAP BI, SIPD-RI, JR-Care, e-PLKK, TPA, serta endpoint webhook masuk ber-IP allowlist. |
| **`VLAN-30`** | **IoMT, PACS & Alat Medis** | X-Ray DR/CR, CT-Scan, Bronkoskopi, Spirometri, GeneXpert, Lab Analyzer, Ventilator/Monitor ICU (`SDC`), sub-zona *Edge Sync Bus* | **Diisolasi total dari internet publik.** Tidak ada DNS publik/browsing. Hanya boleh menghubungi proxy `iomt-device-gateway` / `Orthanc` pada port DICOM/HL7/ASTM/SDC; seluruh trafik *east-west* diawasi **Suricata `v8.0.8`** pada SPAN port. |
| **`VLAN-40`** | **Terminal Klinis & Wi-Fi 6E/7** | PC IGD/Poli/Nurse Station/OK/Farmasi, Tablet **Flutter `3.50` BCMA**, Mobile Cart | Wajib **802.1X WPA3-Enterprise** + sertifikat perangkat. Menggunakan spektrum **6 GHz (5925–6425 MHz)** resmi Indonesia (**Permen Komdigi 2/2025 & Kepmen 12/2025**, *Indonesia region lock*) + fast roaming `802.11r/k/v`. Port USB mass storage diblokir. |
| **`VLAN-50`** | **Back-Office & Administrasi** | Workstation Keuangan BLUD, Casemix/TKMKB, HRIS, Gudang, Manajemen | Diblokir dari akses langsung ke `VLAN-30` IoMT dan kontainer E-Klaim; akses RME koder hanya lewat aplikasi web ber-RBAC `READ_ONLY_CLAIM_EVIDENCE`. |
| **`VLAN-55`** | **Payment, Kiosk & Terminal ECR-EDC** *(Wave 2)* | Terminal EDC **P2PE**, Anjungan Pembayaran Mandiri, PC Kasir (`simrs-device-agent` ECR-EDC) | **Segmentasi PCI-DSS v4.0.1 ("Connected-To").** Terisolasi ketat dari `VLAN-30`, `VLAN-40`, dan `VLAN-70`; hanya berkomunikasi terenkripsi ke Payment Orchestrator (`VLAN-20`) & acquirer Bank BJB/SNAP BI. Uji segmentasi wajib tahunan. |
| **`VLAN-60`** | **Out-of-Band (OOB) Mgmt, SIEM/CD & Vault Backup** | iDRAC/iLO/IPMI server, Switch Mgmt, Firewall Mgmt, `talosctl`/Proxmox API, **SIEM (`Wazuh 4.14.11`, `Suricata 8.0.8`)**, **`Argo CD 3.6.6`**, Bastion FIDO2, & **Vault *Pull-Based Air-Gap Backup `LTO-9`*** | Terisolasi total dari trafik klinis/data; akses manajemen hanya via **Bastion/Jump Host** dengan MFA FIDO2 + *session recording*; sensor **Suricata** menerima salinan trafik pasif via SPAN port dan backup server hanya menarik snapshot (*pull-only*) dengan kredensial terpisah dari AD/K8s. |
| **`VLAN-70`** | **Tamu & Publik** | Wi-Fi Pasien/Pengunjung, Kios Antrean Publik Non-Payment | *Client Isolation* L2 penuh, *captive portal*, DNS filtering, **zero routing** ke `VLAN-10` s.d. `VLAN-60`. |

### 3.2 Runbook Hardening E-Klaim Local Grouper (NCC) & *Noisy-Neighbor Protection*
1. **Isolasi Jaringan Namespace `ns-eklaim-grouper`:**
   - Dilarang mengakses URL web E-Klaim NCC secara langsung dari PC koder di `VLAN-50` atau dari internet. Semua panggilan (`new_claim`, `set_claim_data`, `idrg_grouper`, `idrg_to_inacbg_import`, `inacbg_grouper_stage1/2`, `claim_final`) wajib melewati service **`interop-hub`**.
   - Terapkan `CiliumNetworkPolicy` yang hanya mengizinkan *ingress* TCP dari identitas SPIFFE `spiffe://sidawangi.local/ns/simrs/sa/interop-hub` dan memblokir *egress* dari pod E-Klaim ke database PostgreSQL inti (`PG 18`) maupun `Orthanc` PACS.
   - Jalankan container E-Klaim dengan `readOnlyRootFilesystem: true` (hanya `/tmp` sebagai `emptyDir`), `allowPrivilegeEscalation: false`, serta *File Integrity Monitoring* **Wazuh `v4.14.11`**.
2. **Injeksi Kunci Kriptografi via OpenBao `v2.7.3`:**
   - Kunci **`AES-256-CBC` + 10-byte `HMAC-SHA256`**, `kode_rs`, dan kredensial Casemix disimpan di `secret/simrs/eklaim/*` pada **OpenBao `v2.7.3`**, disuntikkan ke pod `interop-hub` via External Secrets Operator / Kubernetes Auth (rotasi berkala tanpa menyimpan plaintext di ConfigMap/Git/log).
3. **Isolasi Resource & Debouncing untuk *Shadow Preview Simulation*:**
   - Tetapkan `PriorityClass` Kubernetes: `critical-clinical-igdicu` (nilai `1000000`) untuk RME IGD/ICU/CPOE/BCMA, dan **`low-batch-casemix`** (nilai `1000`) untuk pod E-Klaim grouper serta *Async Preview Worker*.
   - Batasi kuota `ResourceQuota` pada `ns-eklaim-grouper` serta aktifkan **Token Bucket Rate-Limiting** dan **NATS JetStream Debounce Window `30–60 detik` (configurable per beban IGD/ICU, per `encounter_id`)** sehingga ribuan update TTV/lab tidak membanjiri E-Klaim maupun mengorbankan latensi <100 ms ruang perawatan kritis.

---

## 4. Bill of Materials (BoM) & Pengadaan Bertahap (Gelombang 1 vs Gelombang 2)

Seluruh pengadaan menyesuaikan skema BLUD Pemprov Jawa Barat agar efisien di Gelombang 1 namun siap tumbuh hingga ~180–215 TB data mentah selama 10 tahun (Baseline Core ~95,4 TB + 29 Modul Ekspansi ~85–119 TB):

| Komponen | Gelombang 1: Fondasi HA & Kepatuhan (2026–2029) | Gelombang 2: Ekspansi Storage & Sovereign AI (2030–2036) |
| :--- | :--- | :--- |
| **Server Compute & HCI (`VLAN-10`)** | **4 Unit Server Enterprise 2U:** masing-masing Dual CPU 32-Core (total 256 Cores), **384–512 GB DDR5 ECC RAM** (total 1,5–2 TB RAM), 2× Dual-Port 25GbE SFP28 (Storage/Cluster) + 2× 10GbE (Client/Mgm), Dual PSU 1600W Redundan. | Penambahan **+2 s.d. 4 Node** secara horizontal (*zero downtime*) seiring kenaikan tempat tidur (200–250 TT KRIS) & aktivasi modul ekspansi. |
| **Storage 3-Tier (Ceph `20.2` + NVMe DB)** | **Tier 1 NVMe:** 4× 3,84 TB Enterprise NVMe U.3/node (~60 TB raw → ~20 TB usable Replica-3 + pool lokal berdedikasi IOPS PostgreSQL).<br>**Tier 2 Capacity/WORM:** 6× 16 TB SAS HDD + NVMe WAL/DB per node (~384 TB raw → ~120 TB Replica-3 / ~240 TB via `EC 4+2`). | Tambah *disk shelf* / kapasitas 200–300 TB raw untuk menampung Cath Lab (`cine-angiography`), `DICOM-RT`, Sleep Lab PSG, & Endoskopi GI. |
| **GPU Sovereign AI Node (`VLAN-10`)** | **1 Node AI Pilot (Tahun 2–3 pasca-DPIA):** 1× GPU Enterprise **48–80 GB VRAM** (mis. L40S/H100 NVL), 256 GB RAM, 4 TB NVMe lokal untuk CAD CXR TB + *Whisper/MedGemma/Qwen* pilot + *Layer 2 Advisory AI Casemix*. | Ekspansi **2–4× GPU 80+ GB VRAM** (*Tensor Parallelism* vLLM) untuk *Ambient Voice-to-SOAP* simultan di seluruh poli, prediktif sepsis/LTFU, & *Digital Twin*. |
| **Backup & Air-Gap (`3-2-1-1-0`)** | **1 Hardened Backup Server** (pull-only, kredensial terpisah dari AD/K8s) + **Tape Library LTO-9** (18 TB native / 45 TB terkompresi per kartrid) + lemari vault tahan api. | Penambahan kartrid pita LTO-9 / migrasi LTO-10 untuk arsip dingin retensi **25 tahun**. |
| **Jaringan, Wi-Fi & Keamanan Perimeter** | **2× Core Switch L3 HA** (25GbE/100GbE MLAG), Switch Akses PoE++ per gedung, **AP Wi-Fi 6E/7 Klinis (6 GHz SDPPI)**, **2× NGFW HA Pair**, Dual-ISP BGP/SD-WAN berbeda jalur optik. | Perluasan AP Wi-Fi 6E/7 untuk gedung baru / modul ekspansi & perangkat **RTLS BLE/RFID** + gate **Infant Security**. |
| **Fasilitas Ruang Server & Kripto Fisik** | **UPS Online Double-Conversion N+1** (otonomi ≥45–60 mnt), **ATS ke Genset RS ≥72 jam**, Dual-PDU/rak, **PAC N+1** (18–24°C, 45–55% RH), sensor kebocoran air, **Clean Agent Fire Suppression (Novec 1230/FM-200)**, biometrik+CCTV. | Pengadaan **HSM PKCS#11 (FIPS 140-3 Level 3)** untuk *Auto-Unseal* **OpenBao** + kit edge **`LUKS2 + TPM 2.0`** untuk *Mobile Respiratory Bus*. |
| **Warm Sovereign DR Site** | Alokasi **PDN / Data Center Diskominfo Pemprov Jabar:** 32–64 vCPU, 128–256 GB RAM, 30 TB Block + S3 WORM Mirror. | Skalabilitas elastis hingga 50–100+ TB Sovereign S3 Mirror + jalur VPN PQC *Hybrid ML-KEM*. |

---

## 5. Urutan Deployment & Pemeliharaan Produksi (GitOps & Zero-Downtime)

### 5.1 Urutan *Bootstrap* Lingkungan Produksi & DR
1. **Lapisan Fisik & Jaringan:** Konfigurasi MLAG Core Switch, pembagian 8 VLAN (`VLAN-10..70`), NGFW HA + Dual-ISP SD-WAN, serta verifikasi SPAN port menuju sensor **Suricata `v8.0.8`**.
2. **Hypervisor & Storage:** Instalasi 4 node **Proxmox VE `9.3`**, konfigurasi network *bonding* 25GbE terpisah untuk Ceph Public & Ceph Cluster, inisialisasi **Ceph `20.2`** (NVMe Tier 1, SAS Tier 2 `EC 4+2`, dan **Ceph RGW S3** dengan flag bucket `--object-lock-enabled` `COMPLIANCE Mode`).
3. **Kubernetes & Service Mesh:** Deploy node **Talos `v1.14.8` / RKE2 `v1.37.3+rke2r1`** di atas VM Proxmox HA, pasang **Cilium `v1.20.5`** dengan enkripsi WireGuard + SPIFFE mTLS aktif, dan terapkan `CiliumNetworkPolicy` *default-deny* per namespace.
4. **KMS, Registry & GitOps:** Deploy **OpenBao `v2.7.3`** (inisialisasi 5 Shamir key share disimpan terpisah oleh Direktur/DPO/Ka.IT/Inspektorat; aktivasi Transit Engine untuk DEK/KEK & Blind Index HMAC), deploy **Harbor `v2.16.0`** lokal *air-gapped* (sinkronkan image tertanda tangan **Cosign** & lolos **Trivy `v0.76.2`**), lalu deploy **Argo CD `v3.6.6`** untuk mengelola manifes aplikasi secara deklaratif.
5. **Data Tier & Platform Services:** Deploy operator **CloudNativePG `1.31.0`** → cluster `PostgreSQL 18` (1 Primary + 2 Standby + `Pooler` PgBouncer + `Barman Cloud` S3 WORM WAL archival setiap ≤60 dtk), **Valkey `9.2.2`**, **NATS JetStream `2.15.3`**, **Keycloak `26.8.2`**, **Flipt `v1.62.1`** (kunci 29 modul `mod_*.*` ke `OFF` untuk Wave 1), **Orthanc `1.13.1`**, dan stack **Wazuh/OTel/VictoriaMetrics/Grafana/Loki/Tempo**.
6. **Aplikasi & Bridging:** Deploy `simrs-core`, `interop-hub`, `iomt-device-gateway`, `doc-signer-service`, `ns-eklaim-grouper`, frontend SPA/Next.js, serta instalasi `simrs-device-agent` pada PC unit.

### 5.2 Kebijakan *Zero-Downtime Maintenance* & Rotasi Kunci
- **Migrasi Skema Database:** Wajib mengikuti protokol **Expand-and-Contract** (menyetel `SET lock_timeout = '2s'`, indeks menggunakan `CREATE INDEX CONCURRENTLY`, FK menggunakan `NOT VALID` + `VALIDATE CONSTRAINT`). *Dilarang melakukan DDL pengunci tabel saat jam kerja poliklinik (06:30–16:00 WIB).*
- **Rotasi Kunci OpenBao:** KEK di **OpenBao Transit** dirotasi otomatis tiap 90–180 hari (tanpa re-enkripsi massal citra PACS); kunci *envelope* SNAP BI (`SHA256withRSA`), API Mitra, dan kunci `AES-256-CBC` E-Klaim dirotasi terjadwal sesuai siklus pergantian sertifikat mitra tanpa mematikan worker (mendukung *dual-key grace window*).

---

## 6. SOP Disaster Recovery, Failover / Failback & Uji Restore Mingguan

### 6.1 Matriks Prosedur Pemulihan Bencana (BCP / DR Runbook)

| Skenario Gangguan | Deteksi & Otoritas Aktivasi | Langkah Operasional Baku | Target Pemulihan |
| :--- | :--- | :--- | :--- |
| **A. Kegagalan 1 Node Server Lokal** | Alert Prometheus/CNPG & Proxmox HA (*Quorum OK ≥3/4 node*). Otomatis tanpa intervensi manual. | 1. CloudNativePG mempromosikan salah satu Standby Sinkron menjadi Primary baru.<br>2. Proxmox HA memindahkan VM non-K8s ke node sehat; Argo CD menjadwalkan ulang pod.<br>3. Piket IT memverifikasi status sinkronisasi PG dan mengganti komponen disk/PSU rusak. | **RTO < 30 detik**, **RPO = 0 detik** |
| **B. Putus Koneksi Internet / Dual-ISP Down** | Alert probe BGP/SD-WAN & Circuit Breaker `interop-hub` terbuka. Otomatis. | 1. **Seluruh layanan klinis lokal berjalan 100% normal.**<br>2. `interop-hub` menahan pesan SATUSEHAT/BPJS/BSrE/SITB di `interop_outbox.outbox_events` + NATS JetStream.<br>3. Saat ISP pulih, worker me-replay antrean secara terurut dengan `Idempotency-Key` tanpa input ulang perawat. | **0 detik downtime klinis lokal** |
| **C. Serangan Ransomware / Sabotase Internal** | Alert **Wazuh `4.14.11` FIM / Active Response** atau **Suricata `8.0.8`**. Aktivasi oleh Ketua **TTIS Sidawangi**. | 1. Isolasi segera VLAN terdampak via NGFW & aktifkan **Downtime Continuity Mode** (cetak/snapshot PC Downtime ber-UPS di IGD/Ranap/Farmasi).<br>2. Amankan log WORM & RAM dump forensik; **mulai jam hitung kewajiban notifikasi UU PDP ≤ 72 jam**.<br>3. Bangun ulang node bersih dari Talos/RKE2 & Argo CD, lalu pulihkan DB & PACS dari **S3 WORM `COMPLIANCE Mode` / Pita LTO-9 Air-Gapped** bersih pra-insiden. | Pemulihan inti IGD/RME dari backup bersih terverifikasi; **0 tebusan** |
| **D. Bencana Total Ruang Server (Cutover ke Sovereign DR Site)** | Ruang server tidak dapat beroperasi (kebakaran/gempa/listrik+genset mati total). Otorisasi oleh **Direktur RS + Ka. IT / Komandan TTIS**. | 1. Cek posisi WAL terakhir di DR Site (`PDN / Diskominfo Jabar`).<br>2. Promosikan **PostgreSQL 18 Warm Standby DR** menjadi Primary (`pg_ctl promote` / CNPG DR cluster failover).<br>3. Naikkan skala pod `simrs-core`, `interop-hub`, & `Keycloak` di K8s DR lewat Argo CD.<br>4. Arahkan DNS internal/VPN jalur cadangan (ISP/seluler/Starlink darurat) ke endpoint DR.<br>5. **Failback Pasca-Pulih:** Setelah ruang server Sidawangi siap, lakukan *reverse basebackup / WAL sync* dari DR kembali ke Primary Sidawangi pada jendela *cutback* terencana sebelum mengalihkan trafik balik. | **RTO < 15 menit**, **RPO < 5 menit** (WAL ≤60 detik) |

### 6.2 Protokol Uji Restore Mingguan Terotomasi (Syarat `0` Error Backup `3-2-1-1-0`)
1. **Jadwal:** Setiap **Minggu pukul 02:00 WIB** secara otomatis via *CronJob / Argo Workflow*.
2. **Eksekusi Sandbox:** Mengambil base backup & WAL terbaru dari S3 WORM **Ceph RGW** (dan uji bulanan membaca kartrid **LTO-9**) ke namespace terisolasi `ns-restore-drill` (tidak terhubung ke jaringan produksi).
3. **Verifikasi Otomatis:** Menjalankan `pg_restore` / `barman-cloud-restore`, memverifikasi query integritas jumlah baris tabel `clinical.*`, `billing.*`, serta memvalidasi kelangsungan rantai SHA-256 `audit.claim_optimization_ledger` dan sampel hash DICOM Orthanc. Hasil wajib **PASS (`0` errors)** dan dikirim otomatis ke dashboard Grafana serta email DPO/Ka. IT; kegagalan memicu tiket insiden prioritas P1 Senin pagi.

---

## 7. Runbook Operasional *Cutover* & *Parallel Run* 14–30 Hari (`ADR-009`)

Mengacu keputusan terkunci **ADR-009 (*Full Historical ETL Migration + Parallel Run 14–30 Hari*)**, perpindahan dari sistem SIMRS lama ke sistem baru tidak dilakukan secara "big-bang buta", melainkan melalui 4 gerbang terkendali:

### Fase A — Eksekusi *Full Historical ETL* (`H-30` s.d. `H-15` Pra-Parallel)
1. **Bekukan Perubahan Skema Legacy & Buat Snapshot Sumber:** Ekstraksi data historis dari sistem lama (Master Pasien/EMPI, riwayat RME aktif & dokumen, saldo akhir batch stok obat FEFO, saldo piutang JKN/non-JKN & neraca BLUD, serta daftar BMD/alat medis).
2. **Staging, Cleansing & Deduplikasi EMPI:** Jalankan pipeline pembersihan format tanggal/NIK/kode wilayah dan algoritma *deterministic + probabilistic EMPI matching* untuk menggabungkan NoRM ganda (seluruh daftar kasus *ambiguous merge* wajib diverifikasi manual oleh Petugas RM sebelum migrasi final).
3. **Validasi Kriptografis & Neraca Keuangan (`0% Tolerance`):** Bandingkan total jumlah baris, **SHA-256 checksum**, nilai total piutang/persediaan/kas, serta keterbacaan berkas RME historis di `PostgreSQL 18` & `Ceph RGW`.
4. **Delta Sync Akhir (`T-12 Jam` sebelum hari-1 Parallel):** Tangkap selisih perubahan data terakhir pada sistem lama agar titik awal *Parallel Run* sinkron penuh.

### Fase B — Operasional *Parallel Run* (`14–30 Hari` Terkendali)
1. **Mekanisme Operasional Lapangan:** Selama 14 hari minimal (dapat diperpanjang hingga 30 hari untuk modul krusial keuangan/klaim), pencatatan berjalan paralel di sistem baru sementara sistem lama dipertahankan dalam mode pembanding aktif/mirroring pada titik layanan prioritas (Pendaftaran/Antrol, IGD, Klinik Pagoda TB-RO, Farmasi Depo, Kasir Bank BJB, dan Casemix E-Klaim — **tanpa mengirim klaim/SATUSEHAT ganda ke produksi eksternal**; pengiriman resmi eksternal hanya keluar dari satu *designated source-of-truth* yang disepakati per fase agar tidak memicu duplikasi SEP/transaksi).
2. **Automated Daily Reconciliation (Setiap Pukul 22:00 WIB):** Tim Data & QA menjalankan komparasi harian meliputi:
   - Paritas jumlah pasien terdaftar, SEP, dan Task ID Antrol.
   - Paritas mutasi pemotongan stok batch FEFO dan resep keluar.
   - Paritas total penerimaan kasir, settlement QRIS/VA Bank BJB, dan jurnal pendapatan akrual.
   - Paritas hasil simulasi grouping INA-CBG / iDRG pada pasien yang sama.

### Fase C — Gerbang *Go / No-Go Full Cutover* (Wajib Lulus 100%)

| Kriteria Gerbang *Go/No-Go* | Ambang Lulus Mutlak | Penanggung Jawab Tanda Tangan |
| :--- | :--- | :--- |
| **1. Paritas Saldo Keuangan & Stok FEFO** | **0,00% selisih** kasir, settlement Bank BJB, piutang JKN, dan stok batch farmasi selama **7 hari berturut-turut** di akhir *Parallel Run*. | Kabag Keuangan BLUD & Ka. Instalasi Farmasi |
| **2. Akurasi EMPI & Kelengkapan RME/TB-RO** | **0 kasus salah-pasien**, 100% konflik EMPI selesai, 100% pasien aktif Klinik Pagoda & Ranap terbawa utuh. | Kepala Instalasi Rekam Medis & Komite Medik |
| **3. Stabilitas Bridging & Device Agent** | Tingkat keberhasilan bridging SATUSEHAT, VClaim, Antrol, E-Klaim, SITB, BSrE, dan cetak ZPL/FRISTA **≥ 99,9%** dalam 7 hari terakhir. | Tim Integrasi & Kepala Unit IT |
| **4. Kesiapan Keamanan, Infrastruktur & SDM** | Uji *failover* lokal (<30 dtk) lulus, **0 temuan Critical/High** VAPT/Trivy, **100% staf shift aktif** telah memiliki FIDO2/NFC badge & lulus pelatihan BCMA/RME. | DPO/PPDP, Ketua TTIS, & Direktur UOBK RSD Sidawangi |

### Fase D — Eksekusi *Full Cutover* & SOP *Rollback* Aman (0 Data Loss IGD/TB-RO)
- **Jendela Cutover:** Dilaksanakan pada akhir pekan malam (**Sabtu pukul 23:00 WIB – Minggu 02:00 WIB**) dengan *Command Center* aktif di RS (dihadiri tim IT, Yanmed IGD, Farmasi, Rekam Medis, Kasir) selama **72 jam penuh pasca-cutover**.
- **Prosedur *Rollback* Darurat (Bila Ditemukan Bug P0 Klinis/Billing dalam 0–48 Jam Pertama):**
  1. Keputusan *rollback* diketok bersama oleh Direktur RS + Ka. Instalasi IGD/Yanmed + Ka. Unit IT (tidak boleh dilakukan sepihak oleh satu unit).
  2. Sebelum mengalihkan pengguna kembali ke sistem lama atau *Downtime Mode*, **kunci mode baca-saja** pada SIMRS baru dan jalankan skrip **`export-delta-post-cutover`** untuk mengekspor seluruh transaksi baru (`created_at >= cutover_ts`: pendaftaran IGD baru, CPPT, e-Resep, mutasi stok, dan kuitansi kasir) agar **tidak ada satu pun data pasien IGD/Ranap/TB-RO yang hilang**, lalu sinkronkan delta tersebut ke sistem fallback/formulir rekonsiliasi sebelum sistem baru diperbaiki di lingkungan staging.


---

## 8. Profil Pragmatis Server Eksisting (1–2 Node), Evolusi Jaringan Bertahap & Isolasi Dev / Staging / Prod

Bagian ini menegaskan jalur realistis bagi UOBK RSD Sidawangi apabila pengadaan **4-Node Proxmox HA + Ceph (`ADR-008`)** maupun penataan **8 VLAN penuh** dilakukan secara bertahap mengikuti kondisi server eksisting dan ketersediaan anggaran BLUD/APBD. Seluruh profil memakai **image kontainer OCI, biner `Go 1.27.5`, dan skema PostgreSQL 18 yang 100% identik** sehingga peningkatan skala ke klaster HA penuh tidak memerlukan penulisan ulang kode aplikasi.

### 8.1 Profil Perangkat Keras Bertahap (1 Server & 2 Server vs 4-Node Ideal)

| Profil Deployment | Spesifikasi Minimum Praktis | Topologi Runtime & Penyimpanan | Kompromi Jujur & Kontrol Mitigasi Wajib |
| :--- | :--- | :--- | :--- |
| **Profil A — 1 Server Eksisting** *(Starter Wave 1 MVP)* | **1 Server:** `8–16` vCPU/Core, **`32–64 GB` RAM ECC**, SSD/NVMe RAID-1/10 (atau ZFS Mirror) min. `2–4 TB` + HDD/NAS cadangan | **Docker Compose Produksi** (atau **K3s *Single-Node***), **TANPA Ceph**! DB PostgreSQL 18 berjalan di ZFS/RAID lokal; S3 objek PDF/PACS memakai **SeaweedFS *single-node*** + retensi *append-only*. Layanan Wave 2–4 berat (`ClickHouse`, node GPU AI) **dinonaktifkan**; RAM Wave 1 inti terpakai **`~16–24 GB`**. | **Kompromi:** Belum *zero-downtime hardware failover* (bila 1 motherboard/PSU rusak, layanan berhenti sampai pulih).<br>**Mitigasi Wajib:** UPS online + genset RS, RAID-1/10 untuk disk, **`pgBackRest` / `Barman` WAL kontinu** (`<= 60` dtk) ke NAS terpisah / HDD eksternal terenkripsi / *Warm DR* Diskominfo Jabar. |
| **Profil B — 2 Server Eksisting** *(Pola B1: HA + QDevice vs Pola B2: Split Prod/Non-Prod)* | **2 Server:** masing-masing `16+` Core, **`64+ GB` RAM ECC**, NVMe + HDD lokal (`ZFS`), koneksi `10GbE` antarnode | • **Pola B1 (*Prioritas Ketersediaan Layanan*):** Server 1 = Primary Prod; Server 2 = Standby Prod (**PostgreSQL Streaming Replication** sinkron/asinkron + Proxmox HA memakai 1 ***QDevice* ringan** di mini-PC/VM Diskominfo sebagai pemecah kuorum, **tanpa Ceph** — pakai ZFS replication). `Dev/Staging` di VM/PC dev terpisah.<br>• **Pola B2 (*Isolasi Fisik Total Prod vs Non-Prod*):** Server 1 = **100% Production**; Server 2 = **Staging/UAT + Development** + Target *Pull-Backup* & Standby cadangan darurat. | **Pola B1:** Mampu *auto-failover* 1 server mati berkat *QDevice* (tanpa *split-brain*), namun *dev/staging* harus ditaruh di luar 2 node prod.<br>**Pola B2:** Nol gangguan *development* terhadap produksi (`blast radius = 0`), namun failover ke Server 2 bersifat semi-manual apabila Server 1 bermasalah. |
| **Profil C — Target Ideal 4-Node (`ADR-008` Penuh)** | **4 Server Enterprise 2U** (BoM Bab 4: 256 Cores, 1,5–2 TB RAM total, 25GbE) | **Proxmox VE `9.3` + Native Ceph `20.2` + Talos/RKE2 + CloudNativePG `1.31.0`** + *Warm DR* + `LTO-9` *Air-Gapped*. | Target akhir jangka panjang (*RTO `< 30` dtk, `RPO = 0`*). Migrasi dari Profil A/B cukup mengganti direktori manifes di `deploy/environments/` tanpa mengubah kode aplikasi. |

> **Catatan Konsumsi Memori Wave 1 pada Server Terbatas:** Pada Profil A (`32–64 GB` RAM), konfigurasi awal menampung `PostgreSQL 18` (~`4–8 GB`), `simrs-core` + `interop-hub` + `doc-signer-service` (~`1–2 GB`), `Orthanc PACS` + `SeaweedFS` (~`2–4 GB`), `Valkey + NATS + Typesense` (~`2–3 GB`), `Keycloak + OpenBao + Flipt` (~`2–3 GB`), `ns-eklaim-grouper` (~`1–2 GB`), serta observability ringan (`~2 GB`) = total **`~14–22 GB`**, menyisakan ruang aman OS/ZFS ARC.

---

### 8.2 Evolusi Segmentasi Jaringan Bertahap (3 Level — Mulai dari LAN Eksisting)

Jika infrastruktur *managed switch* / NGFW di RS belum siap membentuk **8 VLAN sekaligus**, pengamanan jaringan ditahapkan melalui 3 level tanpa mengorbankan privasi pasien:

| Level Evolusi | Kondisi Jaringan RS | Kontrol Pengamanan Wajib agar Tetap Aman & Patuh UU PDP |
| :--- | :--- | :--- |
| **Level 1 — LAN Datar (*Flat LAN* Eksisting)** | Belum ada *VLAN tagging* penuh pada switch eksisting RS. | 1. **Host-Based Firewall (`ufw` / `nftables` / Proxmox FW) di Server:** Hanya membuka port **`443/TCP` (HTTPS via Reverse Proxy)** ke LAN rumah sakit.<br>2. **Ikat Internal (*Loopback / Private Bridge*):** Port `PostgreSQL (5432)`, `Valkey (6379)`, `NATS (4222)`, `OpenBao (8200)`, dan `ns-eklaim-grouper` **dikunci ketat pada `127.0.0.1` atau jaringan bridge Docker internal** (mustahil diakses dari PC poli/kasir).<br>3. **Allowlist IP IoMT:** Port `DICOM/ASTM/HL7` (`Orthanc`/`iomt-device-gateway`) hanya dibuka untuk daftar **IP statis spesifik** mesin Lab/Radiologi.<br>4. **Wi-Fi Tamu Terpisah Fisik:** Pakai SSID/router terpisah berfitur ***AP Client Isolation*** tanpa rute ke IP server SIMRS. |
| **Level 2 — Segmentasi Awal (`3–4 VLAN` Transisi)** | Switch L2/L3 mulai dikonfigurasi parsial per gedung/fungsi. | Pisahkan minimal 4 zona: **(1) Server Core**, **(2) Workstation Klinis & Back-Office**, **(3) IoMT & Alat Medis** (*blokir total akses internet keluar*), dan **(4) Tamu/Publik**. |
| **Level 3 — Segmentasi Target (`8 VLAN`: `VLAN-10` s.d. `VLAN-70` & `VLAN-55`)** | Pengadaan switch core & NGFW Wave 1/2 selesai. | Menerapkan matriks lengkap 8 VLAN Bab 3.1. **Wajib tuntas** khususnya untuk mengaktifkan **`VLAN-55` (`ECR-to-EDC`)** sebelum memasuki kepatuhan **PCI-DSS v4.0.1** di Wave 2 (`ADR-004`). |

---

### 8.3 Isolasi Mutlak 3 Lingkungan: `Development` vs `Staging / UAT` vs `Production`

Untuk menjamin penambahan fitur atau eksperimen baru tidak pernah merusak data pasien nyata maupun mengganggu pelayanan IGD/Kasir, kode, basis data, rahasia, dan kredensial bridging **wajib terpisah total** lintas tiga lingkungan (`deploy/environments/`):

| Dimensi Pemisahan | `development` (Pengembangan Harian) | `staging` (Pra-Rilis, UAT & Uji Regresi) | `production` (Pelayanan RS 24/7) |
| :--- | :--- | :--- | :--- |
| **Direktori Konfigurasi** | `deploy/environments/dev/` (workstation developer / VM dev) | `deploy/environments/staging/` (VM terpisah atau Server 2 pada Pola B2) | `deploy/environments/{prod-single,prod-2node,prod-ha-k8s}/` |
| **Nilai `SIMRS_ENV`** | `development` | `staging` | `production` |
| **Database & Storage** | DB `simrs_dev` lokal + bucket lokal + **100% data pasien sintetis/dummy** | DB `simrs_staging` terisolasi + data anonim/sintetis uji UAT (*zero* PHI riil kecuali skema ter-pseudonimisasi terkontrol) | DB `simrs_prod` (**WORM S3 + Backup `3-2-1-1-0`**) berisi RME sah |
| **Kredensial & OpenBao** | Token dev lokal; dilarang menyimpan kunci produksi di workstation | OpenBao staging terpisah + sertifikat uji | OpenBao produksi terpisah + kunci Shamir/HSM; hak akses administrator ketat (*FIDO2*) |
| **Bridging Eksternal** | *Mock HTTP Servers* lokal (`SATUSEHAT`, `BPJS`, `E-Klaim`, `BSrE`, `BJB`) | Endpoint resmi ***Sandbox* / Development** milik Kemenkes, BPJS, BSrE, & Bank BJB | Endpoint resmi **Production** — dilindungi *Interlock Kode `SIMRS_ENV`* |
| **Penanda Visual UI (`simrs-desk`)** | Pita atas ramping **`[DEV — DATA DUMMY]`** (kuning/amber) | Pita atas ramping **`[STAGING / UAT — BUKAN PRODUKSI]`** (biru-indigo) | Tanpa pita peringatan (bersih sesuai *Clinical Precision Editorial*) |
| **Alur Rilis & Rollback** | Bebas *hot-reload* & `migrate` dari cabang `feat/*` / `develop` | Auto-deploy dari cabang `release/*` setelah seluruh CI Gate & *Golden Claims* lulus | **Dilarang *build/coding* di server produksi.** Hanya menjalankan *immutable container image digest* bertag SemVer Git `vX.Y.Z` setelah UAT staging lulus; *rollback* instan ke tag/digest sebelumnya + snapshot DB pra-upgrade. |

- **Interlock Anti-Kecelakaan di Kode (`env_guard.go`):** Layanan `simrs-core` dan `interop-hub` wajib menolak *startup* apabila `SIMRS_ENV != "production"` tetapi terkonfigurasi URL endpoint produksi resmi (BPJS, SATUSEHAT, E-Klaim, BSrE, atau Bank BJB), sehingga pengujian dev/staging mustahil tidak sengaja mengirim klaim uji ke produksi nasional.

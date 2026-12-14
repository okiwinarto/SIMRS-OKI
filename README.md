# Mega Project SIMRS — UOBK RSD Sidawangi Provinsi Jawa Barat

**Versi Proyek:** `v1.5.0-p04` *(Fondasi PG 18 RLS + RME Shell + Zero Trust IAM + Front-Office EMPI Damm/Typesense, Antrol Task 1–7, Bed KRIS 12-Kriteria & General Consent)*  
**Target Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (Kabupaten Cirebon)  
**Horizon Arsitektur:** 2026–2036+ (>10 Tahun) & Retensi Arsip RME ≥25 Tahun (2026–2051+)  
**Kepemilikan Kode Sumber:** 100% Milik UOBK RSD Sidawangi / Pemerintah Provinsi Jawa Barat (**ADR-006**)

---

## Ringkasan Proyek

Repositori ini merupakan **cetak biru resmi (*Single Source of Truth*)** untuk membangun **SIMRS berdaulat generasi baru milik UOBK RSD Sidawangi Provinsi Jawa Barat** — RS rujukan paru/TB-MDR (*Klinik Pagoda*) dan RS daerah komprehensif berstatus PPK-BLUD di koridor industri Rebana.

Versi **`v1.0.0-blueprint`** mengunci hasil riset mendalam 3 gelombang (`docs/research/00`–`10`) dan seluruh **12 Keputusan Arsitektur Resmi (`ADR-001` s.d. `ADR-012`)** ke dalam paket dokumentasi SDLC lengkap sebelum penulisan kode produksi **Wave 1 MVP** (mengejar tenggat hukum **1 Januari 2027** SE Dirjen Keslan 8399/2026, **16 Januari 2027** PP 33/2026 UU PDP, dan **Juni/Juli 2027** *"No RME, No Claim"* SEB 5 Lembaga).

### Pilar Utama Desain Terkunci (`ADR-001`–`ADR-012`)
1. **Rilis Bertahap Berbasis Tenggat (`ADR-001`):** Wave 1 MVP (RME inti EMRAM, Pagoda TB-RO, Bridging Wajib, BLUD Billing + *Flagship* Optimalisasi Klaim Deterministik INA-CBG/iDRG); Wave 2 (ERP penuh, KMKB/VBHC, Multi-Payer/Payment `VLAN-55`, `IEEE 11073 SDC`, Quick-Win `mod_mcu`/`mod_executive`/`mod_travel_vac`, & Layer 2 Advisory AI pasca-DPIA); Wave 3–4 (26 modul *dormant*, Quadruple Stage 7, BGSi, HIE Jabar, PQC).
2. **Tech Stack Mutakhir & Sustainable OSS (`ADR-002`):** `Go 1.27.5` Modular Monolith + specialized services, `Python 3.15` + `FastAPI 0.167`, `React 19.3` + TypeScript strict + `Vite 8.4` + `TanStack` + `Tailwind CSS 4.3.5`, `Next.js 16.5 LTS`, `Flutter 3.50`, `PostgreSQL 18 HA` (`CNPG 1.31.0` + `TimescaleDB 2.32.2` + `pgvector 1.0.0+` + RLS), `Valkey 9.2.2`, `NATS JetStream 2.15.3`, `Typesense 30.2`, `Ceph RGW 20.2.x` / `SeaweedFS`, `Orthanc 1.13.1`, `ClickHouse 26.8 LTS` + `DuckDB 2.0.1 LTS`, `Keycloak 26.8.2`, `Cerbos/OPA`, `OpenBao v2.7.3`, `Flipt 1.62.1`, dan `Typst 0.15.1` + `Gotenberg 9.x`.
3. **Optimalisasi Klaim Sah & Anti-Fraud (`ADR-003` & *Red Line #15*):** Dual-engine deterministik (`cel-go v0.31.0` + `OPA v1.23.1` + `Temporal Go SDK v1.52.0`), *Shadow Preview Bridge* INA-CBG + iDRG 7-digit pada kontainer terisolasi `ns-eklaim-grouper` (`VLAN-10`), *Dual-Pane Workbench*, *Point-of-Care CDI Chips*, 4 syarat bukti kumulatif, nol bias upcoding/rupiah di layar DPJP, dan jejak `audit.claim_optimization_ledger`.
4. **Kedaulatan Data, Keamanan & Ketahanan Operasional (`ADR-007`–`ADR-011`):** Klaster *on-premise HA* 4-Node Proxmox `9.3` + Ceph `20.2` + Warm DR (PDN/Diskominfo Jabar) + *Air-Gapped Pull Backup* `LTO-9` (`3-2-1-1-0`), segmentasi 8 VLAN Zero Trust, `facility_id` + RLS Day-1, migrasi historis **Full ETL + Parallel Run 14–30 Hari**, serta desain **Clinical Precision Editorial + Night-Shift Adaptive (`#0F172A`, *Deep Pulmonary Teal*)** dengan `FIDO2/NFC` dan `Offline-First OPFS` IGD.

---

## Peta Lengkap Dokumentasi SDLC (`v1.0.0-blueprint`)

### 1. Konstitusi Proyek, Keputusan Arsitektur & Tata Kelola Repo
| Berkas | Fungsi Utama |
| :--- | :--- |
| [`AGENTS.md`](AGENTS.md) | Konstitusi rekayasa wajib bagi engineer & multi-agent (`ADR-001`–`012`, struktur monorepo, **15 Garis Merah Mutlak**, & gerbang verifikasi CI). |
| [`docs/adr/ADR-001-to-012-DECISION-LOG.md`](docs/adr/ADR-001-to-012-DECISION-LOG.md) | Catatan keputusan arsitektur resmi terkunci (**`ADR-001` s.d. `ADR-012`**) lengkap dengan konteks, opsi, konsekuensi, & referensi regulasi. |
| [`CHANGELOG.md`](CHANGELOG.md) | Riwayat rilis berstandar Semantic Versioning (`v0.1.0-research` $\rightarrow$ `v1.0.0-blueprint` $\rightarrow$ `v1.2.0-p01` $\rightarrow$ `v1.3.0-p02` $\rightarrow$ `v1.4.0-p03` $\rightarrow$ **`v1.5.0-p04`**). |
| [`.gitignore`](.gitignore) & [`.env.example`](.env.example) | Proteksi kebocoran kredensial/PHI/DICOM/kunci privat dan templat variabel lingkungan non-rahasia (injeksi runtime via **OpenBao `v2.7.3`**). |

### 2. Spesifikasi Bisnis, Produk & Peta Jalan Implementasi
| Berkas | Fungsi Utama |
| :--- | :--- |
| [`docs/business/MRD.md`](docs/business/MRD.md) | *Market Requirements Document* — profil RS, penggerak regulasi 2026–2028, posisi koridor Rebana, & segmentasi layanan paru/BLUD. |
| [`docs/business/BRD.md`](docs/business/BRD.md) | *Business Requirements Document* — sasaran bisnis, pemetaan **12 ADR**, tata kelola BLUD, Quick-Win Wave 2, & KPI pendapatan sah. |
| [`docs/product/PRD.md`](docs/product/PRD.md) | *Product Requirements Document* — visi, 5 prinsip produk, **12 persona operasional**, cakupan fitur Wave 1–4, UX *Parallel Run*, & anti-goals. |
| [`docs/product/FRD.md`](docs/product/FRD.md) | *Functional Requirements Document* — **126 spesifikasi fungsional teruji (`FR-001`–`FR-126`)** lintas Modul A–L lengkap dengan *Acceptance Criteria*. |
| [`DESIGN.md`](DESIGN.md) | Sistem desain **Clinical Precision Editorial + Night-Shift Adaptive**, token warna/tipografi WCAG 2.2 AA, *Tall Man Lettering*, wireframe, & Tailwind `v4.3.5`. |
| [`docs/IMPLEMENTATION-ROADMAP.md`](docs/IMPLEMENTATION-ROADMAP.md) | WBS bertahap **Fase 0 s.d. Wave 4 (2026–2036+)**, gerbang Go/No-Go `Gate 0–3`, skenario paralel, & register mitigasi risiko. |

### 3. Spesifikasi Arsitektur, Basis Data & Kontrak API
| Berkas | Fungsi Utama |
| :--- | :--- |
| [`ARCHITECTURE.md`](ARCHITECTURE.md) | Arsitektur C4 Enterprise & Container, *Bounded Contexts*, *Extension SPI* (`29 mod_*`), mesin aturan hibrida, RLS multi-fasilitas, & topologi 8 VLAN. |
| [`docs/architecture/TDD.md`](docs/architecture/TDD.md) | *Technical Design Document* — cetak biru monorepo, pola backend `Go 1.27.5` (`sqlc`/`pgx`/RFC 9457/`WithTenantTx`), frontend, Outbox NATS, OPFS, & OTel. |
| [`docs/architecture/DATA-MODEL.md`](docs/architecture/DATA-MODEL.md) | Skema PostgreSQL 18 (9 skema inti + RLS), trigger imutabilitas RME, 6 tabel `casemix.*`, ledger hash anti-fraud, retensi 25 tahun, & 6 tahap ETL migrasi. |
| [`docs/architecture/API-SPEC.md`](docs/architecture/API-SPEC.md) | Kontrak REST/ConnectRPC, guard `X-Context-Patient-Id` (`409`), idempotensi, NATS topics, & katalog **42 titik bridging** (Wave 1 `#1–#26`, Wave 2–4 `#27–#42`). |

### 4. Tata Kelola Keamanan, Strategi Pengujian & Operasi Infrastruktur
| Berkas | Fungsi Utama |
| :--- | :--- |
| [`docs/governance/SECURITY-COMPLIANCE.md`](docs/governance/SECURITY-COMPLIANCE.md) | Matriks regulasi 2026–2051+, **15 Hard Red Lines (`RL-01`–`RL-15`)**, `ROPA-01`–`11`, gerbang wajib DPIA (`DPIA-GATE-01`–`04`), IAM/BTG, 8 VLAN, & playbook insiden $\le 72$ jam. |
| [`docs/qa/TEST-STRATEGY.md`](docs/qa/TEST-STRATEGY.md) | Strategi QA lintas stack, **Golden Test Suite Klaim (`GC-01`–`GC-06`)**, uji negatif anti-upcoding, tes kontrak sandbox, uji ETL/Parallel Run, k6, Chaos, & VAPT. |
| [`docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md`](docs/ops/INFRA-DEPLOYMENT-RUNBOOK.md) | Runbook infrastruktur HA Proxmox/Ceph/Talos/CNPG, 8 VLAN, profil pragmatis **1–2 server eksisting**, evolusi jaringan 3 level, isolasi **Dev/Staging/Prod**, & *cutover Parallel Run*. |

### 5. Landasan Dossier Riset Gelombang 1–3 (`docs/research/`)
| Kode | Dokumen | Fokus Domain |
| :---: | :--- | :--- |
| **00** | [`docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md`](docs/research/00-MASTER-RISET-SIMRS-RSD-SIDAWANGI.md) | Sintesis eksekutif lintas 10 dokumen domain, matriks kepatuhan, peta 42 titik bridging, arsitektur Jantung RS, & 12 Agenda Brainstorming. |
| **01** | [`docs/research/01-regulasi-hukum-rme-pdp-akreditasi.md`](docs/research/01-regulasi-hukum-rme-pdp-akreditasi.md) | Regulasi nasional & daerah, UU PDP & PP 33/2026, STARKES 2024, Anti-Fraud `PMK 16/2019`, `PMK 26/2021`, `PMK 3/2023`, & Red Line #15. |
| **02** | [`docs/research/02-modul-klinis-rme-dan-spesialisasi-sidawangi.md`](docs/research/02-modul-klinis-rme-dan-spesialisasi-sidawangi.md) | Modul klinis RME EMRAM 7, Klinik Pagoda TB-RO (BPaLM/VOT), Pulmonologi, *Point-of-Care CDI UX*, & *Smart Resume Medis < 2 menit*. |
| **03** | [`docs/research/03-modul-backoffice-blud-erp-casemix.md`](docs/research/03-modul-backoffice-blud-erp-casemix.md) | Back-Office BLUD Pemprov Jabar (`PSAP 13`, `SIPD-RI`, Bank BJB), Casemix *Dual-Running*, Remunerasi Pergub 33/2023, E-Katalog V6, & BMD/HRIS. |
| **04** | [`docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md`](docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md) | Integration Hub Outbox, SATUSEHAT FHIR R4/R5, BPJS lengkap, SITB, BSrE, IoMT, & Full Web Service E-Klaim v5.10+/v6.x (`Shadow Preview`). |
| **05** | [`docs/research/05-arsitektur-teknis-tech-stack-detail.md`](docs/research/05-arsitektur-teknis-tech-stack-detail.md) | Stack 2026, Extension SPI 29 `mod_*`, Hybrid Rules (`cel-go`/`OPA`/`Temporal`), DDL `casemix.*`, pipeline NATS, & *Dual-Pane Workbench*. |
| **06** | [`docs/research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md`](docs/research/06-keamanan-siber-infrastruktur-dan-visi-10-tahun.md) | Zero Trust IAM, OpenBao, 8 VLAN, `3-2-1-1-0` LTO-9, `VLAN-55` PCI-DSS, On-Prem HA + Warm DR, E-Klaim NCC `VLAN-10`, & audit ledger WORM. |
| **07** | [`docs/research/07-bridging-asuransi-jr-bpjstk-dinkes-payment.md`](docs/research/07-bridging-asuransi-jr-bpjstk-dinkes-payment.md) | Bridging Dinkes/Non-BPJS Jabar, `JR-Care`/IRSMS, `e-PLKK`, TPA/Swasta, `SNAP BI`, Bank BJB RKUD, `ECR-to-EDC`, & daftar 42 bridging. |
| **08** | [`docs/research/08-smart-eclaim-kmkb-casemix-clinical-pathway.md`](docs/research/08-smart-eclaim-kmkb-casemix-clinical-pathway.md) | Jantung RS: *Smart e-Claim* 6 Tahap, *Live Concurrent Coding*, BA Kesepakatan, Telemetri KMKB/VBHC, *Executable CP*, & *Command Center*. |
| **09** | [`docs/research/09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md`](docs/research/09-benchmark-simrs-dunia-dan-modul-ekspansi-masa-depan.md) | Benchmark SIMRS global–nasional (*EMRAM/INFRAM/DIAM/AMAM Stage 7*) & Katalog 29 modul ekspansi *plug-and-play* (`mod_*.*`). |
| **10** | [`docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md`](docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md) | Flagship Optimalisasi Klaim: mekanika INA-CBG vs iDRG 7-digit, PCCL, 4 bukti kumulatif Anti-Fraud, 7 Pilar Optimalisasi, & 6 studi kasus Sidawangi. |

### 6. Rencana Implementasi Terstruktur & *Spec-Driven Playbook* (`docs/plans/`)
| Berkas | Cakupan & Fungsi Eksekusi |
| :--- | :--- |
| [`docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md`](docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md) | Pemecahan pembangunan SIMRS menjadi **18 Bagian Terisolasi (`P01`–`P18`)**, grafik dependensi & jalur paralel, playbook eksekusi 100% Antigravity (*Just-in-Time Micro-Plans* + TDD + CI Gates), cek *toolchain* Windows, & matriks gerbang non-kode RS. |
| [`docs/plans/P01-monorepo-core-foundation.md`](docs/plans/P01-monorepo-core-foundation.md) | Rencana TDD 5 Task siap eksekusi untuk `P01`: workspace Go/pnpm/`sqlc`/`golangci-lint`, pemisahan topologi `deploy/environments/{dev,staging,prod-single}/`, migrasi PG 18 `FORCE RLS` + trigger `42501`, `WithTenantTx` + `EnvGuard` + `409` + Idempotency, & Extension SPI. |
| [`docs/plans/P02-design-system-and-rme-shell.md`](docs/plans/P02-design-system-and-rme-shell.md) | Rencana TDD 5 Task siap eksekusi untuk `P02`: `@simrs/design-tokens` (Daylight + Night-Shift `#0F172A`, *Deep Pulmonary Teal*, WCAG 2.2 AA, *Tall Man* LASA), `apps/simrs-desk` (`React 19.3`, `Tailwind 4.3.5`, `Alt+N`, `EnvironmentRibbon`), `PatientContextBannerLock` `64px` (`HTTP 409`), `Offline-First OPFS` WebCrypto (`120–180s` *idle lock*), & 3-column shell + *Evidence Chips* bebas rupiah. |
| [`docs/plans/P03-zero-trust-iam-btg.md`](docs/plans/P03-zero-trust-iam-btg.md) | Rencana implementasi & verifikasi `P03`: migrasi PG 18 `000002`, OIDC Keycloak `JWKS` + FIDO2/NFC *step-up*, Cerbos 4D + DS4P `N/R/V` + `READ_ONLY_CLAIM_EVIDENCE`, Co-Sign DPJP, *Break-the-Glass* (30–60 menit + outbox DPO), & Credential Gate STR/SIP/RKK/PPR (`Asia/Jakarta` WIB). |
| [`docs/plans/P04-empi-antrol-beds-kris.md`](docs/plans/P04-empi-antrol-beds-kris.md) | Rencana implementasi & verifikasi `P04`: migrasi PG 18 `000003`, EMPI Check-Digit Damm + AES-256-GCM/HMAC & Typesense `30.2`, Valkey atomic slot lock & Antrol Task 1–7, Bed KRIS 12-kriteria + kohort TB-RO + *Dual-Approval Surge Override*, General Consent PDF/A-3, serta UI Front-Office di `simrs-desk`. |

---

## Tata Kelola Git & Langkah Awal Menuju Wave 1 MVP

- **Inisialisasi Git & Tag Versi:** Repositori ini dikelola dengan kontrol versi Git (`v1.0.0-blueprint` $\rightarrow$ `v1.1.0-plans` $\rightarrow$ `v1.1.1-plans` $\rightarrow$ `v1.2.0-p01` $\rightarrow$ `v1.3.0-p02` $\rightarrow$ `v1.4.0-p03` $\rightarrow$ **`v1.5.0-p04`**). Sebelum menghubungkan dan melakukan `git push` ke *remote repository* internal institusi (GitLab/Gitea Pemprov Jabar atau organisasi privat resmi), pastikan remote berasal dari jaringan privat terotorisasi dan jalankan pemeriksaan `.gitignore` (`git status`) agar nol berkas `.env` maupun kunci rahasia ikut terkirim.
- **Konfigurasi Lingkungan:** Salin `.env.example` menjadi `.env` hanya untuk lingkungan pengembangan lokal (*sandbox* tanpa data pasien nyata/PHI) dan gunakan **OpenBao `v2.7.3`** untuk seluruh rahasia lingkungan uji terintegrasi dan produksi.
- **Tahap Berikutnya:** Menyusun rencana & mengeksekusi **`P05`** (*IGD 24 Jam, Dynamic JSON Form 13+ Poli, Telemedisin & Smart Resume Medis <2 Menit*, termasuk integrasi login OIDC Keycloak PKCE & Vite `/api` proxy di `simrs-desk` untuk checkpoint demo *live* pertama) sesuai [`docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md`](docs/plans/00-MASTER-IMPLEMENTATION-PLAN.md#L65).

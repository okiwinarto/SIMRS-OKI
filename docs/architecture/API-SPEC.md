# Spesifikasi API & Kontrak Interoperabilitas (API-SPEC) — SIMRS UOBK RSD Sidawangi

**Versi Dokumen:** `1.0.0-blueprint` (Berdasarkan ADR-001 s.d. ADR-012)  
**Institusi:** UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat (Kab. Cirebon)  
**Cakupan Teknis:** Kontrak API Internal (`REST/JSON` + `ConnectRPC`), Skema Event Bus (`NATS JetStream 2.15.3`), serta Katalog Kontrak **42 External Bridging** (terpisah tegas **Wave 1 Mandatory** vs **Wave 2 Expansion**)  
**Dokumen Terkait:** [04-interoperabilitas-bridging-satusehat-bpjs-iomt.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/research/04-interoperabilitas-bridging-satusehat-bpjs-iomt.md), [07-bridging-asuransi-jr-bpjstk-dinkes-payment.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/research/07-bridging-asuransi-jr-bpjstk-dinkes-payment.md), [10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/research/10-optimalisasi-klaim-inacbg-dan-idrg-mastery.md)

---

## Ringkasan Arsitektur Kontrak API

Seluruh antarmuka pemrograman pada ekosistem SIMRS UOBK RSD Sidawangi beroperasi di atas tiga lapisan protokol yang terstandar dan terdokumentasi penuh:
1. **External-Facing / Client Gateway (`REST/JSON OpenAPI 3.1` di `/api/v1`):** Melayani `React 19.3` RME SPA, `Next.js 16.5 LTS` Portal Pasien, dan `Flutter 3.50` Tablet Bedside BCMA melalui API Gateway + Coraza WAF dengan validasi OIDC (`Keycloak 26.8.2`), header isolasi tenant (`X-Facility-Id`), pengaman konteks pasien (`X-Context-Patient-Id`), serta format kesalahan baku **RFC 9457 (`application/problem+json`)**.
2. **Inter-Service RPC (`ConnectRPC` Protobuf / gRPC):** Menghubungkan `simrs-core` (`Go 1.27.5`), `interop-hub`, `iomt-device-gateway`, `doc-signer-service`, dan `ai-analytics-service` (`Python 3.15` di Wave 2) di atas **mTLS Cilium eBPF**.
3. **Asynchronous Event Backbone (`NATS JetStream 2.15.3`) & Outbox (`PostgreSQL 18 pgoutput CDC`):** Menyalurkan mutasi klinis, *evidence triggers* casemix (*debounced 30–60 detik*), antrean bridging eksternal *zero-data-loss*, dan sinyal modul ekspansi `mod_*.*`.

---

## BAGIAN A — KONTRAK LAYANAN INTERNAL, HEADER KEAMANAN & SKEMA EVENT BUS

### A.1 Konvensi Protokol, Autentikasi & Header Keamanan Wajib

#### 1. Konvensi Transport & Versioning
- **REST API (Browser/Mobile/Kiosk):** Base path `/api/v1/...`, `Content-Type: application/json; charset=utf-8`, format waktu wajib **ISO 8601 UTC** (`2026-12-12T07:30:00Z`) di payload dan header, serta ID primer menggunakan **UUIDv7**.
- **ConnectRPC (Internal Service-to-Service & BFF):** Mendukung *wire format* biner `application/connect+proto` maupun JSON `application/connect+json` (HTTP/2 internal via mTLS) menggunakan definisi skema `.proto` terpusat (`Buf`). Pemetaan status error baku ConnectRPC: `invalid_argument` (`400`), `unauthenticated` (`401`), `permission_denied` (`403`), `not_found` (`404`), `already_exists`/`aborted` (`409`), `resource_exhausted` (`429`), `internal` (`500`), `unavailable` (`503`), dan `deadline_exceeded` (`504`).

#### 2. Autentikasi OIDC (`Keycloak 26.8.2`) + Sesi `FIDO2 / Smartcard NFC` (ADR-011)
- Seluruh akses user menggunakan **OAuth 2.0 Authorization Code + PKCE (`S256`)** pada `Keycloak 26.8.2`.
- **Tap-and-Go & Idle Lock:** Stasiun kerja klinis dan tablet perawat mendukung autentikasi **FIDO2 Passkey / Smartcard NFC** (klaim JWT `amr: ["hwk", "pin"]`) dengan *idle timeout* 120–180 detik.
- **Step-Up Authentication:** Aksi kritis (*Break-the-Glass* IGD, akses segmen sensitif HIV/TB-RO/Jiwa, dan penandatanganan dokumen BSrE) mensyaratkan token *step-up* (`acr: "urn:simrs:acr:fido2-stepup"`, masa berlaku maks. 5–60 menit tergantung aksi) yang diaudit oleh policy engine (`Cerbos / OPA v1.23.1`).

#### 3. Header HTTP Wajib pada `/api/v1`

| Nama Header | Sifat | Sumber / Nilai | Fungsi & Penegakan Server |
| :--- | :--- | :--- | :--- |
| `Authorization` | **Wajib** | `Bearer <OIDC_Access_Token>` | Diverifikasi via JWKS lokal + validasi klaim `sub`, `roles`, `str_sip_active`, & `facility_ids`. |
| `X-Facility-Id` | **Wajib (ADR-007)** | UUIDv7 ID Faskes (default RSD Sidawangi) | Diikat ke `SET LOCAL app.current_facility_id` di **PostgreSQL 18 RLS** untuk isolasi data multi-fasilitas sejak Hari ke-1. |
| `X-Context-Patient-Id` | **Wajib (Konteks Pasien)** | UUIDv7 `patient_id` pada *Patient Context Banner* UI | Dicek silang oleh middleware terhadap `patient_id` di path/body/database. Jika berbeda, API langsung memblokir dengan **HTTP `409 Conflict`** (`urn:simrs:err:patient-context-mismatch`) untuk mencegah salah pasien lintas tab browser! |
| `Idempotency-Key` | **Wajib (Mutasi)** | UUIDv7 dibangkitkan client per aksi | Wajib pada seluruh `POST`/`PUT`/`PATCH`. Disimpan di Valkey + PostgreSQL selama 24 jam; replay dengan body sama mengembalikan respons tersimpan, body berbeda mengembalikan `422`. |
| `If-Match` | **Wajib (Update RME)** | ETag / integer `version` dokumen | Menegakkan *Optimistic Locking* pada pengeditan CPPT/Asesmen pra-finalisasi (`412 Precondition Failed` bila bentrok). |
| `X-Correlation-Id` & `traceparent` | **Wajib (Observability)** | UUIDv7 & W3C Trace Context | Diteruskan ke PostgreSQL `integration_outbox`, NATS JetStream, OpenTelemetry Tempo/Loki, dan adapter bridging eksternal. |

### A.2 Format Error Standar (`RFC 9457 Problem Details`)

Seluruh respons galat HTTP `4xx`/`5xx` menggunakan `Content-Type: application/problem+json` sesuai **RFC 9457**:

```http
HTTP/1.1 409 Conflict
Content-Type: application/problem+json
X-Correlation-Id: 0193c1f2-8a40-7b11-9c22-4f9e1a0b3301

{
  "type": "https://api.rsdsidawangi.jabarprov.go.id/problems/patient-context-mismatch",
  "title": "Patient Context Mismatch",
  "status": 409,
  "detail": "Header X-Context-Patient-Id (0193c1a0-...) tidak cocok dengan pemilik episode SEP 1011R0011226V000412.",
  "instance": "/api/v1/casemix/episodes/1011R0011226V000412/submit",
  "error_code": "PATIENT_CONTEXT_MISMATCH",
  "correlation_id": "0193c1f2-8a40-7b11-9c22-4f9e1a0b3301",
  "facility_id": "0193b000-0001-7000-8000-000000000001",
  "violations": [
    {
      "field": "X-Context-Patient-Id",
      "rule": "CONTEXT_BANNER_LOCK",
      "message": "Silakan muat ulang konteks pasien aktif sebelum mengirim data."
    }
  ]
}
```

### A.3 Katalog Endpoint Inti Internal & Contoh Payload JSON

#### 1. Domain EMPI & Registrasi Omnichannel
| Method & Endpoint | Deskripsi & Aturan Bisnis |
| :--- | :--- |
| `POST /api/v1/patients/empi-match` | Pencocokan EMPI deterministik (NIK HMAC Blind Index, NoRM 8 digit Damm/Luhn, IHS SATUSEHAT) + probabilistik (Nama, Tgl Lahir, Nama Ibu, NIK Ibu untuk neonatus) guna mencegah rekam medis ganda. |
| `POST /api/v1/encounters/checkin` | Pembentukan `Encounter`, verifikasi sinkron **Dukcapil + BPJS VClaim SEP / Non-BPJS Jabar**, pencatatan **Antrol Task ID 1–3**, dan alokasi bed selaras **12 Kriteria KRIS** / **Isolasi Tekanan Negatif**. |
| `POST /api/v1/patients/merge` | Penggabungan rekam medis Mr.X/bayi ke identitas definitif (*audit-logged*, mempertahankan jejak riwayat lama tanpa penghapusan). |

```json
// POST /api/v1/encounters/checkin (Request Ringkas)
{
  "patient_id": "0193c100-2210-7a11-8b22-001122334455",
  "visit_type": "INPATIENT_ISOLATION",
  "admission_source": "SISRUTE",
  "payer": {
    "primary_type": "BPJS_JKN",
    "no_kartu": "0001234567890",
    "biometric_method": "FRISTA_EXEMPT_TB_RO_MASK",
    "biometric_exception_reason": "Pasien TB-RO memakai respirator N95 dari ruang isolasi"
  },
  "bed_allocation": {
    "ward_code": "PAGODA-ISO-01",
    "kris_exempt_reason": "AIRBORNE_NEGATIVE_PRESSURE",
    "negative_pressure_verified": true
  },
  "antrol": {
    "kode_booking": "202612120045",
    "task1_at": "2026-12-12T01:05:00Z",
    "task2_at": "2026-12-12T01:12:00Z"
  }
}
```

#### 2. Domain RME, CPPT Addendum, *CDI Evidence Chips* & *Smart Resume Medis*
| Method & Endpoint | Deskripsi & Aturan Bisnis |
| :--- | :--- |
| `POST /api/v1/clinical/notes` | Menulis catatan SOAP/CPPT baru (**append-only**). Perubahan pasca-batas `2x24 jam` atau pasca-finalisasi dilarang menggunakan `PUT/DELETE`; wajib memanggil `POST /api/v1/clinical/notes/{id}/addendum`. |
| `GET /api/v1/clinical/encounters/{id}/cdi-evidence-chips` | Mengembalikan **Clinical Evidence Chips** *Tier-3 Informational* (AGD gagal napas, durasi ventilator $\ge 96$ jam, qSOFA/SOFA + kultur + antibiotik, ADIME malnutrisi, PA sitologi pleura `C78.2`, BDRS transfusi PRC). **Aturan Keras:** Dilarang keras menampilkan nominal Rupiah atau ajakan menaikkan tarif (*Zero Financial Prompting* & *No Leading Query*). |
| `POST /api/v1/clinical/encounters/{id}/smart-resume/finalize` | Auto-draft Smart Resume (< 2 menit), menegakkan ***Unspecified-Code Guard*** (blokir `J18.9`/`A16.9`/`D64.9`/`R57.9` bila data lab/TCM/PA spesifik tersedia), mengikat kausalitas primer->sekunder, lalu memicu penandatanganan PDF/A-3 **BSrE PAdES-LTV**. |

```json
// GET /api/v1/clinical/encounters/0193c1b0-.../cdi-evidence-chips (Response Ringkas)
{
  "encounter_id": "0193c1b0-4410-7c00-9a11-778899001122",
  "financial_prompting": false,
  "chips": [
    {
      "chip_id": "0193c1b5-0001-7000-8000-000000000101",
      "clinical_fact": "Ventilasi Mekanik Invasif Kumulatif: 102,5 Jam",
      "source_module": "ICU_FLOWSHEET",
      "evidence_ref": "icu_vent_session:0193c1b4-9900-7111-8800-aa11bb22cc33",
      "evidence_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "suggested_clinical_documentation": "Pertimbangkan konfirmasi durasi dukungan ventilator >= 96 jam pada ringkasan tindakan (ICD-9-CM 96.72) bila sesuai kondisi klinis."
    },
    {
      "chip_id": "0193c1b5-0002-7000-8000-000000000102",
      "clinical_fact": "Sitologi Cairan Pleura PA: Adenocarcinoma Metastasis",
      "source_module": "LIS_PA",
      "evidence_ref": "lab_report:PA-2026-08812",
      "evidence_sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
      "suggested_clinical_documentation": "Hasil PA menunjukkan keganasan pleura; harap pastikan spesifisitas etiologi efusi pleura pada asesmen akhir."
    }
  ]
}
```

#### 3. Domain CPOE & e-MAR BCMA (`EMRAM Stage 7`)
| Method & Endpoint | Deskripsi & Aturan Bisnis |
| :--- | :--- |
| `POST /api/v1/pharmacy/orders` | Pembuatan e-Resep CPOE terintegrasi master **KFA**, `MedicationType` (`NC`/`EP`/`SD`), CDSS 3-Tier (interaksi OAT TB-RO–ARV, QTcF $\ge 500$ ms, fungsi ginjal/hati, LASA *Tall Man Lettering*), dan *Advisory Lock* alokasi stok FEFO. |
| `POST /api/v1/pharmacy/bcma/administer` | Pencatatan pemberian obat/OAT bedside wajib memuat hasil scan barcode gelang pasien + barcode DataMatrix obat + verifikasi *Double-Check* untuk *High-Alert*. Membangkitkan outbox `MedicationAdministration` SATUSEHAT & log **DOT/VOT TB-RO** SITB. |

#### 4. Domain *Claim Optimization Engine* (INA-CBG + iDRG Dual-Grouping, `Dual-Pane Workbench`, `Shadow Preview`, `Non-Leading Coding Queries` & `Pre-Claim Gate`)
| Method & Endpoint | Deskripsi & Aturan Bisnis |
| :--- | :--- |
| `GET /api/v1/casemix/episodes/{sep_no}/workbench` | Memuat 3 panel *Dual-Pane Workbench* (`READ_ONLY_CLAIM_EVIDENCE` bagi Koder/TKMKB): **Panel Bukti RME** (klik-langsung `evidence_ref`), **Panel INA-CBG** (Stage 1 & Special CMG Stage 2), dan **Panel iDRG** (7 digit `MDC-DC-Split-PTD-CL 0–4/9`, `validcode`, `accpdx`, `multiplicity`, `topup_options`). |
| `POST /api/v1/casemix/episodes/{sep_no}/shadow-preview` | Memicu simulasi asinkron **Dual-Running Grouper** (`set_claim_data -> idrg_grouper -> idrg_to_inacbg_import -> inacbg_grouper_stage1/2`) pada pasien rawat inap aktif (`H+1/H+3/H+5`) **tanpa memanggil `claim_final`**; menyimpan snapshot imutabel ke `casemix.dual_grouping_snapshots`. |
| `POST /api/v1/casemix/episodes/{sep_no}/what-if` | Simulasi skenario *What-If* non-persisten di memori/sandbox untuk menguji kepatuhan `validcode`/`accpdx`/`multiplicity` & membandingkan hasil INA-CBG vs iDRG tanpa mengubah status klaim resmi. |
| `POST /api/v1/casemix/episodes/{sep_no}/coding-queries` | Koder mengirim **Non-Leading Coding Query** ke DPJP untuk klarifikasi fakta klinis (misal spesifisitas `J18.9` atau etiologi anemia). Wajib melampirkan `evidence_ref` + `evidence_sha256`; dicatat ke `audit.claim_optimization_ledger`. |
| `POST /api/v1/casemix/episodes/{sep_no}/pre-claim-gate/evaluate` | Menjalankan mesin aturan deterministik (`cel-go v0.31.0` + `OPA v1.23.1`) atas: (1) **4 Syarat Bukti Kumulatif**, (2) Katalog **BA Kesepakatan Kemenkes–BPJS**, (3) Gerbang **"No RME, No Claim"** (100% parity E-Klaim <-> SATUSEHAT + SLA 1x24j/2x24j + BSrE TTE), (4) 18 field `tarif_rs` + anti-phantom billing, dan (5) aturan naik kelas PMK 3/2023. |
| `POST /api/v1/casemix/episodes/{sep_no}/submit` | Hanya dapat dieksekusi bila `pre-claim-gate` berstatus `PASS`; mengorkestrasi `idrg_grouper_final`, `inacbg_grouper_final`, `claim_final`, pembundelan PDF/A-3 TTE, serta pengiriman klaim sesuai jadwal. |

```json
// POST /api/v1/casemix/episodes/1011R0011226V000412/pre-claim-gate/evaluate (Response)
{
  "sep_no": "1011R0011226V000412",
  "gate_status": "PASS",
  "evaluated_at": "2026-12-12T08:15:00Z",
  "rule_pack_version": "bak-2026.12.1",
  "checks": {
    "no_rme_no_claim_satusehat_parity_pct": 100.0,
    "dpjp_rme_sla_met": true,
    "bsre_tte_resume_valid": true,
    "cumulative_4_evidences_verified": true,
    "ba_kesepakatan_passed": true,
    "tarif_rs_reconciled": true,
    "idrg_preview_code": "0410114",
    "idrg_complexity_level": 4,
    "inacbg_code": "J-4-10-III",
    "special_cmg_applied": ["YY-01"]
  },
  "blocking_errors": [],
  "audit_ledger_hash": "7d91f2a0c8b4..."
}
```

#### 5. Domain Billing BLUD, Kasir & SAP Akrual
| Method & Endpoint | Deskripsi & Aturan Bisnis |
| :--- | :--- |
| `POST /api/v1/billing/invoices/{id}/payment-intents` | Membentuk *Payment Intent State Machine* (`CREATED -> PENDING -> PAID / EXPIRED / REFUNDED`) dengan *split-payer ledger* (BPJS/COB/JR/Pasien) dan memicu tokenisasi SNAP BI / QRIS / ECR-EDC. |
| `GET /api/v1/accounting/reconciliations/three-way` | Laporan rekonsiliasi 3 arah otomatis (Kasir Billing SIMRS <-> Settlement SNAP BI/EDC <-> Mutasi Rekening Bank BJB RKUD) sebelum posting jurnal SAP Akrual PSAP 13 & SP3B/SP2B SIPD-RI. |

### A.4 Katalog Topik & Skema Event `NATS JetStream 2.15.3`

Seluruh event diterbitkan secara atomik melalui tabel `interop_outbox.integration_outbox` menggunakan `pgoutput` CDC dan menggunakan struktur amplop seragam:

```json
{
  "event_id": "0193c1f9-1122-7000-8000-aabbccddeeff",
  "event_type": "casemix.evidence.ventilator_milestone.v1",
  "schema_version": "1.0.0",
  "occurred_at": "2026-12-12T08:20:00Z",
  "facility_id": "0193b000-0001-7000-8000-000000000001",
  "correlation_id": "0193c1f2-8a40-7b11-9c22-4f9e1a0b3301",
  "idempotency_key": "vent-milestone-0193c1b0-96h",
  "payload": {
    "encounter_id": "0193c1b0-4410-7c00-9a11-778899001122",
    "sep_no": "1011R0011226V000412",
    "ventilator_hours": 96.5,
    "threshold_crossed": "96H_INVASIVE",
    "evidence_sha256": "e3b0c44298fc1c14..."
  }
}
```

| JetStream Stream | Subjek / Topik | Retensi & Kebijakan Delivery | Produsen -> Konsumen & Fungsi |
| :--- | :--- | :--- | :--- |
| **`CASEMIX_EVIDENCE`** | `casemix.evidence.lab_critical.v1`<br>`casemix.evidence.ventilator_milestone.v1`<br>`casemix.evidence.pa_confirmed.v1`<br>`casemix.evidence.adime_malnutrition.v1` | *WorkQueue / Limits*, **Debounce Window `30–60 detik` (configurable)** per `encounter_id` | Modul Klinis/LIS/ICU -> `cel-go v0.31.0` Evidence Engine & **Shadow Preview Worker** (`H+1/H+3/H+5`) tanpa mengganggu latensi RME `<100ms`. |
| **`INTEROP_OUTBOX`** | `interop.outbox.satusehat.v1`<br>`interop.outbox.bpjs_antrol.v1` *(ordered per `kodebooking`)*<br>`interop.outbox.bpjs_aplicares.v1` *(coalesced 30s)*<br>`interop.outbox.sitb.v1`<br>`interop.outbox.bsre_deferred.v1`<br>`interop.outbox.eklaim_shadow.v1`<br>`interop.dlq.<target>.v1` | *WorkQueue*, *At-least-once*, ACK Explicit, Retry Exponential Backoff + Full Jitter -> DLQ | `PostgreSQL CDC` -> `interop-hub` Worker Terpartisi (*Bulkhead*) untuk eksekusi bridging eksternal zero-data-loss. |
| **`PAYMENT_EVENTS`** | `payment.intent.created.v1`<br>`payment.webhook.settled.v1`<br>`payment.ecr.approved.v1` | *Limits* (Audit 30 hari di stream + arsip permanen DB), Deduplikasi `partnerReferenceNo` | Billing/Webhook/ECR-EDC -> Kasir, Farmasi Release, & SAP Akrual Auto-Journal. |
| **`EXPANSION_MODULES`** | `mod.mcu.completed.v1` *(Wave 2)*<br>`mod.executive.billed.v1` *(Wave 2)*<br>`mod.travel_vac.icv_issued.v1` *(Wave 2)*<br>`mod.dialysis.session_completed.v1` *(Wave 3–4)*<br>`mod.mobile_clinic.sync.v1` *(Wave 3–4)* | *Interest*, aktivasi dikendalikan **OpenFeature + Flipt `1.62.1`** | Modul Ekspansi `mod_*.*` -> Billing Auto-Charge, e-PLKK PAK, SATUSEHAT, & OLAP ClickHouse. |

---

## BAGIAN B — KATALOG KONTRAK 42 EXTERNAL BRIDGING (WAVE 1 VS WAVE 2)

Seluruh komunikasi eksternal dijalankan terpusat oleh `interop-hub`, `iomt-device-gateway`, dan `simrs-device-agent` sesuai pentahapan **ADR-004**, **ADR-005**, dan **ADR-010**.

### B.1 Wave 1 Mandatory Bridging (Kontrak 1 s.d. 26 — Kejar Deadline 2027–2028)

#### Klaster 1: Ekosistem Kemenkes & SATUSEHAT (`Kontrak 1–12`)

| # | Mitra / Sistem | Protokol & Endpoint Utama | Autentikasi & Enkripsi | Strategi Ketahanan (Retry / Breaker / DLQ) | SLA & Aturan Kritis |
| :-: | :--- | :--- | :--- | :--- | :--- |
| **1** | **SATUSEHAT Auth & KYC** | REST HTTPS: `/oauth2/v1/accesstoken?grant_type=client_credentials`, `/kyc/v1/generate-url` | OAuth2 `client_credentials` + TLS 1.3; `client_secret` di **OpenBao `v2.7.3`** | Token cache di **Valkey `9.2.2`** (TTL `3300s`), **Single-Flight Lock** anti-429 | Token refresh `< 1s`; HTTP 401 trigger *atomic refresh* & retry 1x. |
| **2** | **SATUSEHAT FHIR R4 (22 Resource)** | REST JSON `https://api-satusehat.kemkes.go.id/fhir-r4/v1` (`Patient`, `Practitioner`, `Organization`, `Location`, `EpisodeOfCare`, `Encounter`, `Condition`, `Observation`, `Procedure`, `ServiceRequest`, `Specimen`, `DiagnosticReport`, `ImagingStudy`, `Medication*`, `AllergyIntolerance`, `CarePlan`, `QuestionnaireResponse`, `Consent`, `Composition`) | Bearer Token OAuth2 + TLS 1.3; *Adapter Facade* siap migrasi **FHIR R5** (`SubscriptionTopic`, `Encounter`) | Transactional Outbox + **Graph Dependency Ordering** + *Conditional Create* (`If-None-Exist`) + Backoff+Jitter + **DLQ** utk 400/422 (misal KFA/LOINC kosong) | **100% Encounter ID Parity** & 6 modul/10 resource wajib (SE Keslan RS.01.04/D/8399/2026); rekonsiliasi malam pkl 23:00 WIB. |
| **3** | **WHO ICD-11 Local Container API** | REST/FHIR API Lokal (`http://icd11-api.internal:8080/icd/...`) on-prem | Internal mTLS Cilium (nol akses keluar internet) | High-Availability 2 pod + cache Redis/Valkey istilah medis | Latensi pencarian **< 10 ms**; mendukung *Dual-Coding* (`icd10_code` + `icd11_uri`). |
| **4** | **SITB Kemenkes (`sitb.id`)** | REST JSON Web Service (`sirs.yankes.kemkes.go.id/sirsservice/sitb/sitb`): modul `tb_terduga`, `hasil_tcm`, `tb_konfirmasi`, regimen OAT/BPaLM, follow-up kultur & outcome | ID Kode RS + API Key di OpenBao + TLS | Outbox Async *Single-Input* paralel SATUSEHAT; simpan balik `id_tb_06` & `no_register_tb_03` sebagai kunci lintas referensi | Sinkron hasil TCM GeneXpert `< 5 menit` pasca-validasi Sp.PK; zero input ganda Klinik Pagoda. |
| **5** | **SIHA 2.1 (HIV/AIDS)** | REST API / Integrasi Terstruktur Kemenkes (Ko-infeksi TB-HIV & PDP/ART) | TLS 1.3 + Kredensial SSO + RBAC/ABAC **DS4P** | Outbox terenkripsi; mask PII pada log/DLQ (`READ` hanya DPO/PJ HIV) | Pengiriman tervalidasi H+1 layanan PDP. |
| **6** | **SIRS v6 Online (RL 1–6)** | REST JSON via SSO Yankes (Agregasi RL 1 s.d. RL 6) | Kredensial SSO Yankes + TLS 1.3 | Query agregat dari **ClickHouse `26.8 LTS`** (nol beban DB OLTP); retry eksponensial | Otomatis bulanan (tgl 1–5) & tahunan sebelum batas pelaporan Kemenkes. |
| **7** | **SISRUTE** | REST API Rujukan Terintegrasi Nasional (`rujukan` masuk/keluar, respon) | HMAC/Token Kemenkes + TLS 1.3 | Polling + Webhook alert audio-visual di layar IGD & Ruang Isolasi TB-RO | SLA respons rujukan masuk **< 10 menit**. |
| **8** | **ASPAK Kemenkes** | REST API / Sinkronisasi terstruktur inventaris Sarpras & Kalibrasi Alkes dari CMMS | SSO Kemenkes + TLS 1.3 | Event-driven saat aset baru/kalibrasi/status rusak; fallback batch harian | Sinkronisasi status laik alat ke interlock RME/LIS `< 1 jam`. |
| **9** | **SPGDT / PSC 119** | REST API / Webhook Dispatch Ambulans & status bed IGD | API Token + mTLS/TLS 1.3 | Circuit Breaker + fallback komunikasi telepon radio/WhatsApp IGD | Notifikasi dispatch ambulans **< 3 detik**. |
| **10** | **SKDR (Surveilans Wabah)** | Agregasi sindromik & ICD-10 mingguan ke API/Portal SKDR | Kredensial Dinkes/Kemenkes + TLS 1.3 | Batch job Minggu malam dari ClickHouse OLAP + alert dini internal Komite PPI | Laporan mingguan tepat waktu setiap Senin pagi. |
| **11** | **MPDN** | API / Payload terstruktur kematian maternal & perinatal | Kredensial Kemenkes + TLS 1.3 | Trigger otomatis saat finalisasi Surat Kematian maternal/perinatal di VK/Obgyn | Notifikasi & pengiriman **< 24 jam** pasca-kematian. |
| **12** | **e-MESO BPOM** | Payload terstruktur E2B/e-MESO dari form Farmakovigilans/MESO Aktif TB-RO | Kredensial BPOM + TLS 1.3 | Outbox + tautan otomatis nomor batch obat dari modul Gudang Farmasi | KTD serius/fatal terkirim **< 24 jam**. |

#### Klaster 2: Ekosistem BPJS Kesehatan & Full E-Klaim Dual-Running (`Kontrak 13–19`)

| # | Mitra / Sistem | Protokol & Endpoint Utama | Autentikasi & Enkripsi | Strategi Ketahanan (Retry / Breaker / DLQ) | SLA & Aturan Kritis |
| :-: | :--- | :--- | :--- | :--- | :--- |
| **13** | **BPJS VClaim v2.0** | REST JSON (`/Peserta/*`, `/SEP/2.0/insert`, `/RencanaKontrol/*`, `/SPRI/*`, `/monitoring/*`) | Header `X-cons-id`, `X-timestamp` (UTC), `X-signature` (`Base64(HMAC-SHA256(cons_id+"&"+ts, secret))`), `user_key`; Dekripsi `AES-256-CBC` (`SHA256(cons_id+secret+ts)` -> key 32B, IV 16B) + `LZ-String` | **Sinkron** utk Cek Peserta/SEP (Timeout 5s, Circuit Breaker + antrean *SEP Tunda IGD* maks. 3x24 jam); **Asinkron** utk LPK/Monitoring | Cek peserta/SEP **< 3 detik**; clock NTP Stratum lokal wajib presisi. |
| **14** | **BPJS Antrean Online (Antrol v2) & HFIS** | REST JSON terenkripsi (`/jadwaldokter/*`, `/antrean/add`, `/antrean/updatewaktu`, `/antrean/batal`, `/antrean/operasi/*`) | Sama dengan #13 (User Key Antrol terpisah di OpenBao) | **Ordered FIFO Queue per `kodebooking`** + *Timestamp Monotonicity Guard* NTP Server (`Task 1..7` berurut & `99` batal) | Task ID terkirim `< 30 detik` pasca-event UI; kepatuhan **> 95%**. |
| **15** | **BPJS Aplicares (KRIS & Isolasi)** | REST JSON (`/rest/bed/create`, `/rest/bed/update`, `/rest/bed/delete`, `/rest/bed/read`) | Sama dengan #13 | Event-driven ADT/Bed Management dengan **Coalescing Debounce 30 detik** | Update sisa bed KRIS 12 kriteria & **Isolasi Tekanan Negatif** `< 1 menit`. |
| **16** | **BPJS i-Care JKN** | REST JSON (`/api/rs/validate`) -> mengembalikan URL *Authenticated Web-View* riwayat 1 tahun terakhir | Sama dengan #13 + Izin akses hanya untuk DPJP aktif di RME | On-Demand Sinkron (Timeout 5s); setiap akses dicatat ke **ATNA Audit Trail** | Tampil **< 3 detik** di layar RME dokter. |
| **17** | **BPJS Apotek Online** | REST JSON terenkripsi (SEP Apotek, `/obat/nonracikan/v3/insert`, `/obat/racikan/v3/insert`, `/pelayanan/obat/hapus`) | Sama dengan #13 (User Key Apotek Online) | Outbox Asinkron pasca-telaah & penyerahan obat kronis/PRB | Sinkron resep kronis `< 5 menit`. |
| **18** | **BPJS Frista & Fingerprint Biometrik** | SDK / Local Bridge **Frista** (Face Recognition terkoneksi BPJS & Dukcapil) + USB Fingerprint | OAuth/Token BPJS via `simrs-device-agent` (`ws://127.0.0.1`) | Sinkron di Loket/APM; wajib memiliki **Exception Workflow** resmi utk pasien IGD tak sadar, balita, & **TB-RO bermasker respirator** | Validasi biometrik `< 4 detik`. |
| **19** | **Kemenkes E-Klaim v5.10+/v6.x (Full Dual-Running `iDRG` & `INA-CBG`)** | JSON RPC Server E-Klaim NCC Lokal (`VLAN-10` terisolasi):<br>1. `new_claim`, `set_claim_data` (16 komponen inti `tarif_rs` + `obat_kronis` + `obat_kemoterapi` = 18 field JSON, `icu_indikator`, `icu_los`, `ventilator_hour`, `sistole`/`diastole`, `birth_weight`, `discharge_status` 1–5, `upgrade_class_ind`/`class`/`los`, `add_payment_pct`), `search_diagnosis_inagrouper`, `search_procedures_inagrouper`<br>2. **iDRG:** `idrg_diagnosa_set`/`get` (`#`), `idrg_procedure_set`/`get` (`#` & `+N` *multiplicity*), `idrg_grouper` (Stage 1 & 2 `topup_codes` `#`), `idrg_grouper_final`, `idrg_grouper_reedit`<br>3. **Bridge:** **`idrg_to_inacbg_import`**<br>4. **INA-CBG:** `inacbg_diagnosa_set`/`get`, `inacbg_procedure_set`/`get`, `inacbg_grouper_stage1`, `inacbg_grouper_stage2` (Special CMG), `inacbg_grouper_final`, `inacbg_grouper_reedit`<br>5. **Finalisasi:** `claim_final`, `reedit_claim`, `send_claim_individual`/`send_claim`, `get_claim_status`, `claim_print` (PDF Base64), `delete_claim` (wajib `coder_nik`) | Payload request/response dienkripsi **AES-256-CBC** (key 64-char hex dari Kemenkes di OpenBao) + **10-byte pertama HMAC-SHA256** (`signature_10B \|\| iv_16B \|\| ciphertext` Base64); akses hanya via `interop-hub` mTLS | 1. Validasi ketat atribut respons `validcode`, `accpdx`, `multiplicity`, `topup_options`<br>2. **Shadow Preview Simulation Bridge:** Async background worker + *Distributed Lock* Valkey per `nomor_sep` + state guard `ACTIVE_INPATIENT_PREVIEW` (dilarang memanggil `claim_final` dini!)<br>3. **Pre-Claim Gate:** Blokir `claim_final` bila gagal *"No RME, No Claim"* (100% SATUSEHAT parity + SLA RME + TTE BSrE) | Simulasi *Concurrent Coding* (`H+1/H+3/H+5`) selesai `< 5 detik`; isolasi `PriorityClass: low-batch-casemix` nol dampak ke IGD/ICU. |

#### Klaster 3: Kependudukan, Keabsahan Hukum, Pemda Jabar & Keuangan Wave 1 (`Kontrak 20–26`)

| # | Mitra / Sistem | Protokol & Endpoint Utama | Autentikasi & Enkripsi | Strategi Ketahanan (Retry / Breaker / DLQ) | SLA & Aturan Kritis |
| :-: | :--- | :--- | :--- | :--- | :--- |
| **20** | **Dukcapil Kemendagri** | REST API Verifikasi NIK & Profil KTP-el (PKS resmi) | **VPN Terowongan Khusus + IP Whitelist** + TLS 1.3 | Sinkron saat admisi (Timeout 4s); Circuit Breaker fallback input manual sementara + tanda `PENDING_DUKCAPIL` | Lookup `< 2 detik`; dilarang dump massal database penduduk (UU PDP). |
| **21** | **BSrE BSSN API v2 (TTE & Segel)** | REST `/api/v2/sign/pdf` ke **Esign Client Service On-Prem** (dokumen **PDF/A-3** siap **PAdES-LTV** OCSP/CRL + TSA) | TTE Personal (NIK DPJP + Passphrase/TOTP/Passkey sekali pakai) & Segel Elektronik Institusi | **Larangan keras simpan passphrase!** Circuit Breaker `OPEN` -> dokumen disahkan internal (`SIGNED_INTERNAL_PENDING_BSRE`), Segel otomatis replay, TTE Personal masuk antrean **"Pending Batch TTE"** DPJP | Signing `< 3 detik`; verifikasi QR valid selama retensi **25 tahun**. |
| **22** | **Bank BJB H2H RKUD + QRIS SNAP BI (Wave 1)** | Bank BJB H2H (VA, QRIS Dinamis, Mutasi Rekening **ISO 20022 / MT940**) + Endpoint **SNAP BI** (`/snap/oauth/v1.0/access-token/b2b`) | SNAP BI: `SHA256withRSA` (`ClientID\|X-TIMESTAMP`) utk token, `HMAC-SHA512` utk transaksi, `X-EXTERNAL-ID` unik harian (**HTTP `409`** anti-replay), `X-TIMESTAMP` ($\le 300$s), mTLS/VPN Bank BJB | **Mandatory Auto-Settlement langsung ke Rekening Kas BLUD Bank BJB** (Permendagri 79/2018); webhook idempoten (`partnerReferenceNo`) + *Active Inquiry Fallback* tiap 60 dtk | Webhook pelunasan `< 2 detik`; rekonsiliasi 3 arah otomatis pkl 01:00 WIB. |
| **23** | **Skema Gratis Non-BPJS Pemprov Jabar–Cirebon & Dinkes Daerah** | Gate verifikasi NIK domisili (`32` Jabar / `3209` Kab. Cirebon) + VClaim + e-Claim daerah; Pelaporan SPM/e-Monev/P2P Jabar–Cirebon & **Jabar Digital Service** (Sapawarga, Open Data Jabar anonim, SP4N-LAPOR!) | OAuth2 + mTLS Gateway JDS / TLS 1.3 | Single-Capture OLAP Fan-Out dari ClickHouse (pelaporan) + Anti-Double-Funding Gate saat admisi | Pelaporan cepat P2P `< 24 jam`; ekspor Open Data Jabar **100% teranonimisasi** (UU PDP). |
| **24** | **SIPD-RI & E-Katalog LKPP v6 (INAPROC)** | Adapter Bridge BAS SAP Akrual (RBA/DPA/SP3B/SP2B ke SIPD-RI) & Sinkronisasi Katalog Obat/Alkes `inaproc.id` (KFA/BMD/Kontrak) | Kredensial institusi Pemprov Jabar + TLS 1.3 | Batch sinkronisasi terjadwal + validasi pre-submit bendahara/PPK | Sinkron harian/periodik akuntabel. |
| **25** | **LIS Bidirectional & Orthanc PACS (Wave 1)** | - **LIS (`iomt-device-gateway` di `VLAN-30`):** **ASTM E1381/E1394**, **HL7 v2.x** (`ORM^O01`/`ORU^R01` MLLP TCP/IP & RS-232 converter), **POCT1-A** untuk **Cepheid GeneXpert TCM**, Hematology, Chemistry, AGD, BACTEC/MGIT.<br>- **PACS (`Orthanc 1.13.1`):** **DICOM DIMSE** (`MWL`, `C-STORE`, `MPPS`, `C-FIND`) & **DICOMweb** (`QIDO/WADO/STOW-RS`) untuk DR/CT/USG, **Video Bronkoskopi** (`1.2.840.10008.5.1.4.1.1.77.1.1.1` H.264/H.265), **Spirometri** (`...104.1` PDF & `...9.6.1` Waveform), **EKG 12-Lead** (`...9.1.1`). | Isolasi total **VLAN-30** tanpa akses internet; akses ke DB hanya via `iomt-device-gateway` / `interop-hub` mTLS | Local store-and-forward disk buffer pada `iomt-device-gateway` jika `simrs-core` restart; Delta Check & Critical Value Read-Back timer | Akuisisi hasil GeneXpert `< 10 detik` pasca-alat selesai; MWL mencegah 100% salah nama pasien. |
| **26** | **`simrs-device-agent` Periferal Klinis (Wave 1)** | WebSocket terautentikasi lokal (`wss://127.0.0.1:9443`) + Local Device Pairing Token | Pairing token per workstation + TLS lokal; tanpa simpan PII di disk PC klien | Auto-reconnect + local print spooler ringan utk label ZPL/ESC-POS | Cetak gelang/etiket/tabung ZPL **< 1 detik**; dukung e-KTP reader, NFC Tap-and-Go, Barcode 2D, FRISTA. |

### B.2 Wave 2 Expansion Bridging (Kontrak 27 s.d. 42 — ADR-004, ADR-005, ADR-010)

| # | Mitra / Sistem | Protokol & Endpoint Utama | Autentikasi & Enkripsi | Strategi Ketahanan (Retry / Breaker / DLQ) | SLA & Aturan Kritis |
| :-: | :--- | :--- | :--- | :--- | :--- |
| **27** | **Jasa Raharja (`JR-Care` & `IRSMS Polri`)** | REST API **`jrcare.id`** (cek LP via **IRSMS Korlantas Polri**, cetak **e-GL**, sinkron katalog **`DC-FKMN-JR`**, e-Billing & e-Claim) | OAuth2 / API Key di OpenBao + TLS 1.3 | Sinkron cek LP saat triase IGD (fallback `PENDING_LP_IRSMS` maks. 3x24 jam); pemantauan live plafon **PMK 16/2017** (Rawatan maks. Rp20 Jt, P3K Rp1 Jt, Ambulans Rp500 rb) | Penerbitan e-GL `< 10 detik` bila LP valid di IRSMS. |
| **28** | **Aplikasi Penjaminan Kecelakaan Kerja & Lalu Lintas Terpadu** | Orchestrator bridging `Jasa Raharja <-> BPJSTK <-> BPJS Kesehatan` | Memakai kredensial terverifikasi JR, BPJS VClaim, & e-PLKK | **Auto-Spillover Trigger** otomatis pada ambang 80%–100% plafon Rp20 Jt (terbit **SEP Suplesi BPJS Kesehatan** atau routing JKK BPJSTK tanpa antrean ulang) | Split-ledger billing otomatis zero double-billing. |
| **29** | **BPJS Ketenagakerjaan (`e-PLKK 2.0`)** | API/Portal **e-PLKK**: cek KPJ/NIK JKK, alur digital **KK1** ($\le 2\times 24$ jam), **KK3** (Dokter TTE BSrE), **KK2** (e-Claim *at-cost* Kelas I), & **Formulir PAK** | API Credentials di OpenBao + TLS 1.3 | Outbox Asinkron + timer SLA KK1; bundel **7 Langkah PAK Paru Rebana** (**Silikosis, Asbestosis, Pneumokoniosis, Asma Kerja, TB Akibat Kerja Nakes**) dari RME/Spirometri/DICOM/TCM | Notifikasi KK1 terkirim **< 48 jam**; klaim e-PLKK tanpa batas plafon sesuai indikasi medis. |
| **30** | **TPA AdMedika** *(eks-Telkom Group; diakuisisi Fullerton Health Group Juni 2026)* | **Host-to-Host REST API AdMedika** *(eks-infrastruktur Telkom Group)* + opsi legacy **ISO 8583** & Provider Portal (Eligibility, **e-GL**, Benefit Inquiry, Final GL, e-Claim) | Client Credentials / Mutual TLS / Key di OpenBao + TLS 1.3 | Sinkron utk Eligibility & e-GL (Timeout 6s + Circuit Breaker fallback konfirmasi telepon PIC asuransi); Asinkron utk upload Resume Medis TTE + e-Claim | Verifikasi kartu & e-GL `< 5 detik`; wajib *Explicit Consent* UU PDP sebelum kirim resume. |
| **31** | **Mandiri Inhealth** | REST/SOAP API (`CekEligibilitas`, `SimpanSJP`, `SimpanTindakan`, `SimpanObat`, sinkronisasi **COB** VClaim) | API Token/Key di OpenBao + TLS 1.3 | Sinkron utk SJP & cek formularium **FOI**; Split Billing COB (BPJS Primer + Selisih Inhealth + Excess Pasien) | Penerbitan SJP `< 4 detik`. |
| **32** | **Owlexa Healthcare** | Owlexa Host-to-Host Provider API & Portal (Eligibility, GL, Sub-limit, e-Claim) | API Key/Token di OpenBao + TLS 1.3 | Sama dengan siklus kanonik #30 (`Pre-Auth -> Sub-limit -> Final GL -> e-Claim`) | Eligibility `< 5 detik`. |
| **33** | **Fullerton Health, Medika Plaza, Meditap, Good Doctor** | H2H REST API / Webhook (`Meditap` *cashless e-Card*, `Good Doctor` *telemedicine-to-hospital referral*, `Fullerton`/`Medika Plaza` korporat/MCU) | OAuth2/HMAC Webhook Secret di OpenBao + TLS 1.3 | Canonical TPA Adapter + verifikasi signature webhook | Rujukan & verifikasi `< 5 detik`. |
| **34** | **PT Taspen (Persero)** | Bridging Portal Mitra / API Terstruktur JKK & JKM ASN Pemprov Jabar/Cirebon (**PP 70/2015 jo. PP 66/2017**) | Kredensial mitra di OpenBao + TLS 1.3 | Outbox dengan SLA pelaporan awal **Form TASPEN-1 $\le 3\times 24$ jam** + lampiran surat tugas & LP | Penjaminan *at-cost* tanpa batas plafon hingga sembuh total. |
| **35** | **PT Asabri (Persero)** | Portal Mitra / Bridging Terstruktur JKK TNI/Polri/ASN Kemhan (**PP 102/2015 jo. PP 54/2020**) | Kredensial mitra di OpenBao + TLS 1.3 | Integrasi koordinasi *spillover* pasca-plafon Rp20 Jt Jasa Raharja | SLA verifikasi kasus gawat darurat/operasi tugas. |
| **36** | **Payment Gateway Multi-Kanal `SNAP BI` (Wave 2)** | API **SNAP BI** (`/access-token/b2b` & `/b2b2c`, VA Himbara BRI/BNI/Mandiri/BSI, **BI-FAST**, **QRIS Tap NFC** 0,3 detik, e-Wallet, Hosted Checkout Kartu/Cicilan) | `SHA256withRSA` + `HMAC-SHA512` + `X-EXTERNAL-ID` (`HTTP 409`) + `X-TIMESTAMP` ($\le 300$s) + **PCI-DSS v4.0.1 SAQ A** (`CSP/SRI Req. 6.4.3 & 11.6.1`) | **Mandatory Auto-Settlement T+0/T+1 ke Rekening Kas BLUD Bank BJB**; webhook idempoten + *Active Inquiry Fallback* 60s + Rekonsiliasi 3 Arah | QRIS Tap NFC **< 1 detik**; nol penyimpanan PAN/CVV/track di SIMRS. |
| **37** | **Hardware Kasir `ECR-to-EDC` Bridge** | Perluasan `simrs-device-agent` (`USB Serial RS-232`, `TCP LAN Socket`, atau `Cloud Push ECR`) pada **`VLAN-55`** | Terminal **P2PE** (**SAQ P2PE-HW**) + isolasi ketat `VLAN-55`; auth pairing device | Auto-push nominal exact & invoice -> menerima *Approval Code, RRN, Trace No, Masked PAN* tanpa ketik manual | Round-trip nominal ke layar EDC `< 2 detik`. |
| **38** | **Bedside ICU/Isolasi Streaming (`IEEE 11073 SDC`)** | **`IEEE 11073-10207` (BICEPS MDIB)** + **`IEEE 11073-20702` (MDPWS)** via `iomt-device-gateway` (`VLAN-30`) -> `TimescaleDB` | **mTLS Sertifikat X.509** per perangkat medis (dikelola OpenBao PKI) | Edge buffering + *Smart Downsampling* (1Hz raw -> interval 5–15 mnt flowsheet + **alarm instan** ke RME ICU) | Propagasi alarm/desaturasi kritis `< 2 detik`. |
| **39** | **Kemenkes SINKARKES `e-ICV` (Wave 2 `mod_travel_vac.*`)** | REST API / Integrasi sertifikat vaksinasi internasional (Meningitis, Yellow Fever, Haji/Umrah) | SSO/Kredensial SINKARKES di OpenBao + TLS 1.3 | Outbox pasca-pemberian vaksin + sinkronisasi otomatis ke SATUSEHAT Immunization & Mobile | Penerbitan e-ICV sinkron `< 10 detik`. |
| **40** | **Portal MCU Korporasi Pabrik Rebana (Wave 2 `mod_mcu.*`)** | Enterprise B2B Portal REST API + Batch Importer CSV/Excel untuk ribuan pekerja pabrik koridor Rebana | OAuth2 + mTLS + Role `HRD_CORPORATE_PORTAL` | **Kontrol Keras UU PDP:** API portal HRD **hanya mengekspos status kelaikan kerja** (`FIT`, `FIT_WITH_NOTE`, `UNFIT_TEMPORARY`) — dilarang keras mengekspos diagnosis ICD-10, hasil lab/HIV/TB individu tanpa *Explicit Consent* tertulis karyawan! | Ekspor hasil batch `< 1 menit` pasca-verifikasi Dokter Hiperkes. |
| **41** | **Regional HIE Pemprov Jabar (`IHE` + `SMART on FHIR` + `CDS Hooks`)** | - **Federated HIE (Wave 3–4):** `IHE PIXm`, `PDQm`, `MHD`, `XDS.b`, `ATNA` (Syslog RFC 3881 WORM), `CT` (NTP/PTP) + **DICOMweb** lintas RSUD Pemprov Jabar.<br>- **Ekstensibilitas App & AI:** `SMART on FHIR v2.2` (OAuth2/OIDC + PKCE `S256`) & `CDS Hooks v2.0` (`patient-view`, `order-select`, `order-sign`) ke `ai-analytics-service` on-prem. | mTLS antar-RSUD Pemprov Jabar + Patient `Consent` UU PDP + DPIA PP 33/2026 | Federated pull-on-demand (data mentah tetap on-premise di masing-masing RSUD sesuai PP 71/2019); Circuit Breaker melindungi RME dari latensi AI/CDS | Evaluasi `CDS Hooks` `< 500 ms`; gagal AI tidak pernah memblokir CPOE dokter. |
| **42** | **Mobile Respiratory Bus (*Disconnected Edge Sync*, Wave 3–4)** | Sinkronisasi batch mTLS (`SQLite SQLCipher` + `mini-Orthanc` lokal di bus Rontgen & TCM keliling -> `simrs-core` + `Orthanc` pusat) | **Full Disk Encryption `LUKS2 + TPM 2.0`**, sertifikat **mTLS** *hardware-backed* di TPM | *Store-and-Forward* lokal di daerah blank-spot; auto-purge cache lokal hanya setelah menerima **Cryptographic ACK** dari server pusat Sidawangi | Zero data leakage saat perangkat offline/berpindah lokasi. |

---

## Catatan Penyelarasan & Tata Kelola Kontrak

1. **Zero Placeholder & Versioning:** Seluruh kontrak `.proto` (`ConnectRPC`), skema `OpenAPI 3.1`, dan `AsyncAPI 3.0` (`NATS JetStream`) disimpan di repositori terpadu (`packages/contracts/`) dan divalidasi otomatis dalam pipeline CI/CD menggunakan *breaking-change detector* (`buf breaking` & `oasdiff`) sebelum rilis ke produksi.
2. **Pemetaan Ketat ke Wave 1 vs Wave 2–4 (ADR-001, ADR-003, ADR-004, ADR-005, ADR-010):** Modul endpoint Wave 2–4 (`ai-analytics-service`, `JR-Care`, `e-PLKK`, `TPA`, `ECR-to-EDC`, `IEEE 11073 SDC`, `mod_mcu.*`, `mod_executive.*`, `mod_travel_vac.*`, dan 26 modul `mod_*.*` *dormant*) dikendalikan oleh feature flag terpusat **OpenFeature + Flipt `1.62.1`** dan **dilarang aktif** sebelum lolos *Go/No-Go Gate* (termasuk penyelesaian **DPIA PP 33/2026** untuk AI dan audit **PCI-DSS v4.0.1** untuk `VLAN-55`).
3. **Kepatuhan Lintas Dokumen SDLC:** Seluruh spesifikasi pada dokumen ini terikat satu-ke-satu dengan [ARCHITECTURE.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/ARCHITECTURE.md), [TDD.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/architecture/TDD.md), [DATA-MODEL.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/architecture/DATA-MODEL.md), [SECURITY-COMPLIANCE.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/governance/SECURITY-COMPLIANCE.md), dan [TEST-STRATEGY.md](file:///e:/Antigravity%20Project/SIMRS%20OKI/docs/qa/TEST-STRATEGY.md).

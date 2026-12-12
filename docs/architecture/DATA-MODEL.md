# DATA-MODEL.md — Enterprise Data Model, Retensi 25 Tahun & Spesifikasi Migrasi ETL

**Proyek:** Mega Project SIMRS — UOBK Rumah Sakit Daerah (RSD) Sidawangi Provinsi Jawa Barat  
**Versi Dokumen:** `v1.0.0-blueprint` | **Engine Target:** **PostgreSQL `18` HA (`CloudNativePG 1.31.0`)** + **TimescaleDB `2.32.2`** + **pgvector `1.0.0+`** + **Ceph RGW `20.2.x` S3 WORM**  
**Keputusan Terkunci:** `ADR-002`, `ADR-003`, `ADR-005`, `ADR-007`, `ADR-009` | **Tanggal:** 12 Desember 2026

---

## 1. Peta Relasi Entitas Lintas 9 Skema (ERD Enterprise)

Database PostgreSQL 18 diorganisasikan ke dalam **9 skema modular** (`core`, `clinical`, `pharmacy`, `billing`, `accounting`, `casemix`, `interop_outbox`, `audit`, dan `mod_*`) dengan batas *Bounded Context* ketat: foreign key langsung hanya mengarah ke identitas inti (`core_facilities`, `core_patients`, `clinical_encounters`), sedangkan mutasi lintas domain bisnis dihubungkan melalui `UUIDv7` + event `interop_outbox`.

```mermaid
erDiagram
    core_facilities ||--o{ core_patients : "facility_id (RLS)"
    core_facilities ||--o{ core_practitioners : "facility_id (RLS)"
    core_patients ||--o{ clinical_encounters : "patient_id"
    core_practitioners ||--o{ clinical_encounters : "dpjp_id (STR/SIP aktif)"
    clinical_encounters ||--o{ clinical_document_versions : "encounter_id (Append-Only)"
    clinical_encounters ||--o{ clinical_observations : "encounter_id"
    clinical_encounters ||--o{ clinical_iot_vital_streams : "TimescaleDB Hypertable"
    clinical_encounters ||--o{ pharmacy_prescriptions : "encounter_id"
    pharmacy_stock_batches ||--o{ pharmacy_stock_ledger : "batch_id (FEFO Lock)"
    pharmacy_prescriptions ||--o{ pharmacy_bcma_administrations : "prescription_id"
    clinical_encounters ||--o{ billing_invoices : "encounter_id"
    billing_invoices ||--o{ billing_payment_intents : "SNAP BI / ECR-EDC"
    billing_invoices ||--o{ accounting_sap_journals : "Via Outbox Saga"
    clinical_encounters ||--|| casemix_claim_episodes : "encounter_id (1:1)"
    casemix_claim_episodes ||--o{ casemix_dual_grouping_snapshots : "INA-CBG + iDRG"
    casemix_claim_episodes ||--o{ casemix_cdi_evidence_triggers : "cel-go Evidence"
    casemix_cdi_evidence_triggers ||--o{ casemix_coding_queries : "Non-Leading Query"
    casemix_claim_episodes ||--o{ casemix_tariff_gap_analytics : "Cost vs Tariff"
    casemix_icd_im_catalog ||--o{ casemix_cdi_evidence_triggers : "candidate_icd_code"
    clinical_encounters ||--o{ mod_extension_records : "Extension SPI mod_*"
    clinical_encounters ||--o{ interop_outbox_events : "pgoutput CDC"
    clinical_encounters ||--o{ audit_access_logs : "Hash-Chained"
    casemix_claim_episodes ||--o{ audit_claim_optimization_ledger : "Anti-Fraud WORM"
```

---

## 2. Konvensi Fundamental, Identifier, Kriptografi & RLS (`ADR-007`)

| Pilar Desain Data | Standar Wajib Produksi | Rasional Teknis & Kepatuhan |
| :--- | :--- | :--- |
| **Primary Key** | **`UUIDv7`** (`DEFAULT uuidv7()` native PostgreSQL 18) | Monotonik terurut waktu (*time-ordered* RFC 9562); menghilangkan fragmentasi halaman B-tree & *write amplification* dibanding UUIDv4, serta bebas enumerasi integer. |
| **Nomor Rekam Medis (`NoRM`)** | `CHAR(8)` / `VARCHAR(12)` + **1 digit Check-Digit Damm/Luhn** | Menangkap 100% salah ketik 1 digit atau transposisi bersebelahan di IGD/loket secara instan sebelum menyentuh disk DB. |
| **NIK & Data PII Spesifik** | **Dual-Column:** `nik_ciphertext BYTEA` + `nik_blind_idx BYTEA` | Enkripsi AEAD **AES-256-GCM** (*Envelope Encryption* OpenBao KMS `v2.7.3`) + `HMAC-SHA256(pepper_kms, normalize(nik))` untuk lookup B-tree $O(1)$ tanpa pernah mendekripsi tabel atau membocorkan NIK di indeks/WAL/log. |
| **Multi-Facility (`ADR-007`)** | `facility_id UUID NOT NULL` + **PostgreSQL RLS** aktif Hari ke-1 | Mengisolasi baris berdasarkan `SET LOCAL app.facility_id`, `app.actor_id`, `app.unit_ids`, dan `app.btg_grant_id`; mendukung deployment tunggal Sidawangi sekaligus siap ekspansi RSUD Pemprov Jabar. |
| **Waktu Medis Forensik** | `TIMESTAMPTZ` tersimpan dalam **UTC** | Seluruh server, PG, dan workstation tersinkronisasi **2 NTP Stratum-2 lokal** (drift $<10\text{ ms}$); konversi `Asia/Jakarta` (`WIB`) hanya di lapisan presentasi. |

### Template Kebijakan PostgreSQL Row-Level Security (RLS)

```sql
ALTER TABLE clinical.clinical_document_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical.clinical_document_versions FORCE ROW LEVEL SECURITY;

CREATE POLICY rls_facility_and_care_relation ON clinical.clinical_document_versions
    USING (
        facility_id = NULLIF(current_setting('app.facility_id', true), '')::UUID
        AND (
            unit_id = ANY(string_to_array(NULLIF(current_setting('app.unit_ids', true), ''), ',')::UUID[])
            OR NULLIF(current_setting('app.btg_grant_id', true), '') IS NOT NULL
            OR current_setting('app.role_scope', true) = 'READ_ONLY_CLAIM_EVIDENCE'
        )
    );
```

---

## 3. Skema & DDL Inti Produksi (PostgreSQL 18 + TimescaleDB + pgvector)

### 3.1 Skema `core` (Fasilitas, EMPI, Kredensial & Bed KRIS)

```sql
CREATE SCHEMA IF NOT EXISTS core;

CREATE TABLE core.facilities (
    facility_id      UUID PRIMARY KEY DEFAULT uuidv7(),
    code_kemenkes    VARCHAR(16) NOT NULL UNIQUE,
    code_bpjs_ppk    VARCHAR(16) NOT NULL UNIQUE,
    name             TEXT NOT NULL,
    config_jsonb     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE core.patients (
    patient_id        UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id       UUID NOT NULL REFERENCES core.facilities(facility_id),
    no_rm             VARCHAR(16) NOT NULL,
    nik_ciphertext    BYTEA,                      -- AES-256-GCM (OpenBao v2.7.3)
    nik_blind_idx     BYTEA,                      -- HMAC-SHA256 untuk lookup O(1)
    ihs_number        VARCHAR(32),
    bpjs_card_no      VARCHAR(32),
    full_name         TEXT NOT NULL,
    birth_date        DATE NOT NULL,
    sex               CHAR(1) NOT NULL CHECK (sex IN ('L','P','U')),
    merged_into_id    UUID REFERENCES core.patients(patient_id),
    is_mr_x           BOOLEAN NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (facility_id, no_rm)
);
CREATE INDEX idx_patients_nik_blind ON core.patients (facility_id, nik_blind_idx) WHERE nik_blind_idx IS NOT NULL;
CREATE UNIQUE INDEX idx_patients_ihs ON core.patients (ihs_number) WHERE ihs_number IS NOT NULL;

CREATE TABLE core.practitioner_credentials (
    credential_id    UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id      UUID NOT NULL REFERENCES core.facilities(facility_id),
    practitioner_id  UUID NOT NULL,
    str_number       VARCHAR(64) NOT NULL,
    str_valid_until  DATE,                        -- Seumur hidup atau tanggal batas sesuai SDMK
    sip_number       VARCHAR(64) NOT NULL,
    sip_valid_until  DATE NOT NULL,               -- Red Line #9: Blokir CPOE/resep/TTE jika kedaluwarsa
    rkk_spk_doc_id   UUID,
    is_radiator_ppr  BOOLEAN NOT NULL DEFAULT FALSE, -- Red Line #14: BALIS BAPETEN / SIB PPR
    is_active        BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE core.locations_beds (
    bed_id              UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id         UUID NOT NULL REFERENCES core.facilities(facility_id),
    ward_code           VARCHAR(32) NOT NULL,
    bed_code            VARCHAR(32) NOT NULL,
    kris_12_compliant   BOOLEAN NOT NULL DEFAULT TRUE,
    is_kris_exempt      BOOLEAN NOT NULL DEFAULT FALSE, -- ICU, ICCU, NICU, PICU, Isolasi, Jiwa
    is_neg_pressure_iso BOOLEAN NOT NULL DEFAULT FALSE, -- Ruang Isolasi Tekanan Negatif TB-RO (-2.5 s.d. -15 Pa)
    status              TEXT NOT NULL CHECK (status IN ('AVAILABLE','OCCUPIED','CLEANING','MAINTENANCE')),
    UNIQUE (facility_id, ward_code, bed_code)
);
```

### 3.2 Skema `clinical` (*Append-Only* RME, Trigger Imutabilitas & TimescaleDB IoMT)

```sql
CREATE SCHEMA IF NOT EXISTS clinical;

CREATE TABLE clinical.encounters (
    encounter_id      UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id       UUID NOT NULL,
    patient_id        UUID NOT NULL REFERENCES core.patients(patient_id),
    unit_id           UUID NOT NULL,
    dpjp_id           UUID NOT NULL,
    encounter_class   TEXT NOT NULL CHECK (encounter_class IN ('IGD','RJ','RI','ICU','IBS','VK','HOME_CARE')),
    satusehat_enc_id  VARCHAR(64),
    is_restricted_seg BOOLEAN NOT NULL DEFAULT FALSE, -- Segmen DS4P HIV/TB-RO/Psikiatri
    admitted_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    discharged_at     TIMESTAMPTZ
) PARTITION BY RANGE (admitted_at);

CREATE TABLE clinical.clinical_document_versions (
    version_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id           UUID NOT NULL,
    unit_id               UUID NOT NULL,
    document_group_id     UUID NOT NULL,
    version_number        INT NOT NULL,
    supersedes_version_id UUID REFERENCES clinical.clinical_document_versions(version_id),
    patient_id            UUID NOT NULL,
    encounter_id          UUID NOT NULL,
    doc_type              TEXT NOT NULL,          -- 'CPPT','ASESMEN_AWAL','RESUME_MEDIS','INFORMED_CONSENT'
    schema_ref            TEXT NOT NULL,          -- Versi JSON Schema form spesialisasi (retensi 25+ thn)
    content_jsonb         JSONB NOT NULL,
    status                TEXT NOT NULL CHECK (status IN ('DRAFT','SIGNED_FINAL','AMENDED','ENTERED_IN_ERROR','LEGACY_IMPORTED_FINAL')),
    amendment_reason      TEXT,
    author_id             UUID NOT NULL,
    co_signed_by_dpjp_id  UUID,                   -- Red Line #14: Wajib jika author peserta didik
    signed_by_id          UUID,
    signed_at             TIMESTAMPTZ,
    tte_bsre_ref          TEXT,
    archive_s3_uri        TEXT,                   -- Ceph RGW 20.2.x S3 WORM PDF/A-3 PAdES-LTV
    content_sha256        BYTEA NOT NULL,
    version               BIGINT NOT NULL DEFAULT 1, -- Optimistic Locking saat masih DRAFT
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (document_group_id, version_number, created_at)
) PARTITION BY RANGE (created_at);

-- RED LINE #1: Trigger DB Anti-Mutasi / Anti-Hapus RME Final (Permenkes 24/2022)
CREATE OR REPLACE FUNCTION clinical.prevent_final_rme_mutation()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.status IN ('SIGNED_FINAL', 'AMENDED', 'ENTERED_IN_ERROR', 'LEGACY_IMPORTED_FINAL') THEN
        RAISE EXCEPTION 'Pelanggaran Red Line #1 (PMK 24/2022): Catatan RME final imutabel; wajib buat versi Addendum baru.'
            USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_immutable_clinical_docs
    BEFORE UPDATE OR DELETE ON clinical.clinical_document_versions
    FOR EACH ROW EXECUTE FUNCTION clinical.prevent_final_rme_mutation();

-- TimescaleDB v2.32.2 Hypertable untuk Aliran IoMT Bedside ICU/Ventilator/Isolasi
CREATE TABLE clinical.iot_vital_streams (
    facility_id   UUID NOT NULL,
    encounter_id  UUID NOT NULL,
    device_id     TEXT NOT NULL,
    metric_loinc  VARCHAR(32) NOT NULL,           -- SpO2, PaO2, FiO2, RR, HR, NegPressure_Pa
    value_num     DOUBLE PRECISION NOT NULL,
    unit_ucum     VARCHAR(16) NOT NULL,
    recorded_at   TIMESTAMPTZ NOT NULL
);
SELECT create_hypertable('clinical.iot_vital_streams', 'recorded_at', chunk_time_interval => INTERVAL '7 days');
```

### 3.3 Skema `pharmacy`, `billing` & `accounting` (FEFO, SNAP BI Zero-PAN, SAP Akrual)

```sql
CREATE SCHEMA IF NOT EXISTS pharmacy;
CREATE SCHEMA IF NOT EXISTS billing;
CREATE SCHEMA IF NOT EXISTS accounting;

CREATE TABLE pharmacy.stock_batches (
    batch_id         UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id      UUID NOT NULL,
    warehouse_id     UUID NOT NULL,
    kfa_code         VARCHAR(32) NOT NULL,
    batch_no         VARCHAR(64) NOT NULL,
    expired_date     DATE NOT NULL,               -- Urutan FEFO
    qty_available    NUMERIC(14,3) NOT NULL CHECK (qty_available >= 0),
    is_oat_dropping  BOOLEAN NOT NULL DEFAULT FALSE -- Harga Rp 0 di billing JKN, tetap tercatat di neraca hibah LO
);

CREATE TABLE pharmacy.stock_ledger (
    ledger_id        UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id      UUID NOT NULL,
    batch_id         UUID NOT NULL REFERENCES pharmacy.stock_batches(batch_id),
    delta_qty        NUMERIC(14,3) NOT NULL,
    reference_type   TEXT NOT NULL,               -- 'DISPENSE','RETURN','OPNAME','CONSIGNMENT_USE'
    reference_id     UUID NOT NULL,
    idempotency_key  TEXT NOT NULL UNIQUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (created_at);

CREATE TABLE billing.payment_intents (
    intent_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id          UUID NOT NULL,
    invoice_id           UUID NOT NULL,
    channel              TEXT NOT NULL,           -- 'BJB_H2H_VA','SNAP_QRIS','SNAP_QRIS_TAP','ECR_EDC','CASH'
    amount_idr           NUMERIC(14,2) NOT NULL CHECK (amount_idr >= 0),
    status               TEXT NOT NULL CHECK (status IN ('CREATED','PENDING_CHANNEL','AUTHORIZED','SETTLED','RECONCILED','EXPIRED','FAILED','VOID_REQUESTED','REFUNDED')),
    partner_reference_no VARCHAR(64) NOT NULL UNIQUE,
    x_external_id        VARCHAR(64) NOT NULL,    -- Replay guard harian SNAP BI
    masked_pan           VARCHAR(24),             -- Red Line #12 / PCI-DSS v4.0.1: Nol PAN penuh, CVV, atau PIN
    approval_code        VARCHAR(32),
    rrn                  VARCHAR(32),
    settlement_rkud_ref  TEXT,                    -- Wajib auto-settlement ke RKUD Bank BJB (Permendagri 79/2018)
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### 3.4 Skema `casemix` — 6 Tabel Flagship Optimalisasi Klaim (`ADR-003`)

```sql
CREATE SCHEMA IF NOT EXISTS casemix;

-- 1) Katalog Standar Nasional ICD-10-IM & ICD-9-CM-IM + ICS + Vector Pencarian Semantik
CREATE TABLE casemix.icd_im_catalog (
    code               VARCHAR(16) NOT NULL,
    code_system        TEXT NOT NULL CHECK (code_system IN ('ICD10_IM','ICD9CM_IM','ICD10_WHO','ICD11')),
    description_id     TEXT NOT NULL,
    description_en     TEXT NOT NULL,
    validcode          BOOLEAN NOT NULL DEFAULT TRUE,
    accpdx             BOOLEAN NOT NULL DEFAULT FALSE,
    im_flag            BOOLEAN NOT NULL DEFAULT FALSE,
    dagger_asterisk    TEXT NOT NULL DEFAULT 'NONE' CHECK (dagger_asterisk IN ('NONE','DAGGER','ASTERISK')),
    cc_mcc_class       TEXT NOT NULL DEFAULT 'NONE' CHECK (cc_mcc_class IN ('NONE','CC','MCC','UNSPECIFIED_GUARD')),
    multiplicity_rule  JSONB NOT NULL DEFAULT '{}'::jsonb,
    age_sex_edit       JSONB NOT NULL DEFAULT '{}'::jsonb,
    excludes_codes     TEXT[] NOT NULL DEFAULT '{}',
    effective_from     DATE NOT NULL,
    effective_to       DATE,
    search_tsv         TSVECTOR GENERATED ALWAYS AS (to_tsvector('indonesian', description_id || ' ' || code)) STORED,
    embedding_halfvec  halfvec(1024),
    PRIMARY KEY (code_system, code, effective_from)
);
CREATE INDEX idx_icd_im_tsv ON casemix.icd_im_catalog USING GIN (search_tsv);
CREATE INDEX idx_icd_im_hnsw ON casemix.icd_im_catalog USING hnsw (embedding_halfvec halfvec_cosine_ops);

-- 2) Episode Klaim Terpadu
CREATE TABLE casemix.claim_episodes (
    episode_id            UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id           UUID NOT NULL,
    encounter_id          UUID NOT NULL UNIQUE,
    patient_id            UUID NOT NULL,
    payer_type            TEXT NOT NULL,          -- 'BPJS_JKN','JR_CARE','BPJSTK_PLKK','TPA_COB','NON_BPJS_JABAR'
    sep_number            VARCHAR(32),
    care_type             TEXT NOT NULL CHECK (care_type IN ('RI','RJ','IGD')),
    admission_at          TIMESTAMPTZ NOT NULL,
    discharge_at          TIMESTAMPTZ,
    coding_stage          TEXT NOT NULL DEFAULT 'CONCURRENT_H1',
    readmission_30d_flag  BOOLEAN NOT NULL DEFAULT FALSE,
    no_rme_no_claim_ok    BOOLEAN NOT NULL DEFAULT FALSE,
    version               BIGINT NOT NULL DEFAULT 1,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3) Snapshot Simulasi Ganda INA-CBG & iDRG (H+1, H+3, H+5, Pra-Pulang, What-If, Final)
CREATE TABLE casemix.dual_grouping_snapshots (
    snapshot_id               UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id               UUID NOT NULL,
    claim_episode_id          UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    snapshot_stage            TEXT NOT NULL,
    is_simulation             BOOLEAN NOT NULL DEFAULT TRUE,
    inacbg_code               VARCHAR(16),
    inacbg_severity_level     SMALLINT CHECK (inacbg_severity_level BETWEEN 0 AND 3),
    inacbg_special_cmg_codes  JSONB NOT NULL DEFAULT '[]'::jsonb,
    inacbg_estimated_tariff   NUMERIC(14,2) NOT NULL DEFAULT 0,
    idrg_code_7digit          CHAR(7),            -- Digit 1-2 MDC, 3-4 DC/Treatment Partition, 5 Split, 6 PTD [1=RI/2=RJ], 7 CL
    idrg_mdc                  CHAR(2),
    idrg_complexity_level_cl  SMALLINT CHECK (idrg_complexity_level_cl IN (0,1,2,3,4,9)),
    idrg_topup_codes          JSONB NOT NULL DEFAULT '[]'::jsonb,
    idrg_estimated_tariff     NUMERIC(14,2) NOT NULL DEFAULT 0,
    tariff_delta_idr          NUMERIC(14,2) GENERATED ALWAYS AS (idrg_estimated_tariff - inacbg_estimated_tariff) STORED,
    winner_framework          TEXT CHECK (winner_framework IN ('INACBG','IDRG','EQUAL')),
    rule_pack_version         TEXT NOT NULL,
    evidence_snapshot_hash    BYTEA NOT NULL,
    raw_eklaim_cipher         BYTEA,
    computed_at               TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (computed_at);

-- 4) Pemicu Bukti Klinis Objektif CDI
CREATE TABLE casemix.cdi_evidence_triggers (
    trigger_id             UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id            UUID NOT NULL,
    claim_episode_id       UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    source_domain          TEXT NOT NULL,
    source_record_id       UUID NOT NULL,
    source_table           TEXT NOT NULL,
    clinical_fact_jsonb    JSONB NOT NULL,
    candidate_icd_code     VARCHAR(16) NOT NULL,
    candidate_system       TEXT NOT NULL,
    potential_impact       TEXT NOT NULL,
    ba_kesepakatan_rule_id TEXT NOT NULL,
    evidence_sha256        BYTEA NOT NULL,
    status                 TEXT NOT NULL DEFAULT 'DETECTED',
    detected_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 5) Query Koding Non-Leading ke DPJP (Red Line #15)
CREATE TABLE casemix.coding_queries (
    query_id                  UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id               UUID NOT NULL,
    claim_episode_id          UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    trigger_id                UUID REFERENCES casemix.cdi_evidence_triggers(trigger_id),
    target_dpjp_id            UUID NOT NULL,
    coder_id                  UUID NOT NULL,
    query_type                TEXT NOT NULL,
    template_code             TEXT NOT NULL,
    objective_facts_summary   TEXT NOT NULL,
    dpjp_response_status      TEXT NOT NULL DEFAULT 'PENDING',
    linked_addendum_version   UUID,
    sla_deadline_at           TIMESTAMPTZ NOT NULL,
    responded_at              TIMESTAMPTZ,
    audit_chain_hash          BYTEA NOT NULL
);

-- 6) Analitik Selisih Tarif & Kebocoran Pendapatan
CREATE TABLE casemix.tariff_gap_analytics (
    gap_id                 UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id            UUID NOT NULL,
    claim_episode_id       UUID NOT NULL REFERENCES casemix.claim_episodes(episode_id),
    ksm_id                 UUID NOT NULL,
    dpjp_id                UUID NOT NULL,
    real_hospital_billing  NUMERIC(14,2) NOT NULL,
    abc_estimated_cost     NUMERIC(14,2) NOT NULL,
    inacbg_tariff          NUMERIC(14,2) NOT NULL,
    idrg_tariff            NUMERIC(14,2) NOT NULL,
    leakage_category       TEXT NOT NULL,
    captured_potential_idr NUMERIC(14,2) NOT NULL DEFAULT 0,
    calculated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### 3.5 Skema `interop_outbox`, `audit` (*Immutable Hash-Chained Ledger*) & `mod_*`

```sql
CREATE SCHEMA IF NOT EXISTS interop_outbox;
CREATE SCHEMA IF NOT EXISTS audit;

CREATE TABLE interop_outbox.outbox_events (
    id              UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id     UUID NOT NULL,
    aggregate_type  TEXT NOT NULL,
    aggregate_id    UUID NOT NULL,
    event_type      TEXT NOT NULL,
    payload         JSONB NOT NULL,
    trace_context   JSONB NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL DEFAULT 'PENDING',
    retry_count     INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at    TIMESTAMPTZ
) PARTITION BY RANGE (created_at);

CREATE TABLE audit.claim_optimization_ledger (
    ledger_id          UUID PRIMARY KEY DEFAULT uuidv7(),
    facility_id        UUID NOT NULL,
    claim_episode_id   UUID NOT NULL,
    event_action       TEXT NOT NULL CHECK (event_action IN (
        'preview_grouping','cdi_query','dpjp_query_response','idrg_to_inacbg_import',
        'icd_mutation','claim_final','reedit_claim','idrg_grouper_reedit'
    )),
    actor_id           UUID NOT NULL,
    actor_role         TEXT NOT NULL,
    rule_pack_version  TEXT NOT NULL,
    evidence_sha256    BYTEA NOT NULL,
    payload_diff_jsonb JSONB NOT NULL,
    prev_chain_hash    BYTEA NOT NULL,
    row_chain_hash     BYTEA NOT NULL,            -- SHA256(prev_chain_hash || payload || evidence_sha256 || recorded_at)
    recorded_at        TIMESTAMPTZ NOT NULL DEFAULT now()
) PARTITION BY RANGE (recorded_at);
```
- **Perlindungan WORM:** Trigger `BEFORE UPDATE OR DELETE` pada `audit.claim_optimization_ledger` dan `audit.access_logs` menolak seluruh modifikasi, sementara Merkle Root harian ditandatangani **OpenBao `v2.7.3`** dan ditulis ke **Ceph RGW `20.2.x` S3 Object Lock (`COMPLIANCE Mode`)**.
- **Skema Terisolasi 29 Modul (`mod_*`):** Wave 2 mengaktifkan **`mod_mcu.*`**, **`mod_executive.*`**, dan **`mod_travel_vac.*`**. Sebanyak **26 skema lain** (`mod_cathlab`, `mod_iccu`, `mod_cardio_diag`, `mod_chemo`, `mod_radiotherapy`, `mod_mdt`, `mod_palliative`, `mod_nucmed`, `mod_btkv`, `mod_stroke`, `mod_endoscopy`, `mod_urology`, `mod_dialysis`, `mod_sleeplab`, `mod_pft_adv`, `mod_genomics`, `mod_hbot`, `mod_nicu_picu`, `mod_child_dev`, `mod_ivf`, `mod_geriatric`, `mod_wound_aesthetic`, `mod_transplant`, `mod_homecare`, `mod_academic`, `mod_mobile_clinic`) dikunci *dormant* sesuai **ADR-005**.

---

## 4. Arsitektur Retensi 25+ Tahun (2026–2051+) & 3-Tier Storage Lifecycle

1. **Tier 1 — Hot Operational NVMe (`0–3 Tahun`):** Partisi aktif PostgreSQL 18 + TimescaleDB hypertable terbaru di atas NVMe Ceph RBD; *shared_buffers* optimal untuk p95 query IGD/ICU $<15\text{ ms}$.
2. **Tier 2 — Warm & Cold WORM Archive (`4–25 Tahun`):**
   - Partisi PostgreSQL berumur $>3\text{ tahun}$ dipindahkan via `ALTER TABLE ... SET TABLESPACE cold_archive_ts` ke tier Ceph HDD *Erasure Coding*, sementara PDF/A-3 bertanda tangan BSrE PAdES-LTV dan citra DICOM Orthanc tersimpan di bucket Ceph RGW `20.2.x` dengan **`COMPLIANCE Mode` Object Lock 25 tahun** + salinan offline **LTO-9 Tape Library (`3-2-1-1-0`)**.
   - Data *IoMT Vital Streams* TimescaleDB dikompresi otomatis setelah 7 hari (reduksi ruang $>85\%$) dan diagregasi di *Continuous Aggregates*.
3. **Tier 3 — Pasca Retensi 25 Tahun & Harmonisasi UU PDP:**
   - Rekam medis wajib (Permenkes 24/2022 Ps. 39) berumur $\ge 25\text{ tahun}$ dari kunjungan terakhir masuk alur review Komite Rekam Medis untuk **Berita Acara Pemusnahan Legal** atau pengarsipan bernilai guna khusus (*research*).
   - Data sekunder/riset/marketing non-wajib yang melewati masa retensi atau dimohon penghapusan sah UU PDP dieksekusi melalui **Crypto-Shredding** (menghapus kunci DEK khusus subyek di OpenBao KMS) dan anonimisasi irreversible pada salinan analitik DuckDB/ClickHouse.

---

## 5. Spesifikasi Pipeline Migrasi Data *Full Historical ETL + Parallel Run 14–30 Hari* (`ADR-009`)

Perpindahan dari SIMRS lama RSD Sidawangi ke SIMRS baru dilarang menggunakan metode *blank-slate cutover*. Sesuai **ADR-009**, migrasi wajib memindahkan seluruh riwayat RME, keuangan, piutang, stok, dan aset melalui **Pipeline ETL 6 Tahap** dan **Uji Jalan Paralel 14–30 Hari**:

```mermaid
flowchart LR
    Legacy["SIMRS Lama\n(Pasien, RME, Stok, Billing, Piutang, BMD, DICOM)"]
    E["1. Extract Snapshot\n(Read-Only Dump + Manifest SHA-256)"]
    C["2. Staging & Cleansing\n(UTF-8, UTC, NIK 16d, NoRM Check-Digit)"]
    D["3. EMPI Deduplikasi\n(Deterministik NIK/BPJS -> Fuzzy Jaro-Winkler -> Steward Queue)"]
    M["4. Mapping Terminologi & Akuntansi\n(KFA, ICD-10-IM, Tarif 5D, Permendagri 108/7/2024)"]
    L["5. Load & Reconciliation\n(LEGACY_IMPORTED_FINAL + Checksum Rp 0)"]
    P["6. Parallel Run 14-30 Hari\n(Automated Diff Checker -> Cutover Gate)"]

    Legacy --> E --> C --> D --> M --> L --> P
```

### 5.1 Rincian 6 Tahap ETL Deterministik

1. **Tahap 1 — Extract & Immutable Snapshot:** Pengambilan snapshot *read-only* dari database SIMRS eksisting, berkas PDF/scan lama, dan PACS lama ke zona staging terenkripsi, disertai pembuatan berkas `extract_manifest.json` berisi `row_count` dan `SHA-256` agregat per tabel sumber.
2. **Tahap 2 — Staging & Cleansing:** Normalisasi encoding UTF-8, konversi seluruh stempel waktu lokal `WIB` menjadi `TIMESTAMPTZ (UTC)`, pembersihan format NIK 16-digit, serta pembentukan `NoRM` 8-digit ber-**Check-Digit Damm/Luhn** (sambil menyimpan `legacy_no_rm` di tabel jembatan `core.patient_legacy_mappings` agar pencarian NoRM lama tetap langsung menemukan pasien!).
3. **Tahap 3 — EMPI Deduplikasi Deterministik–Probabilistik:**
   - *Tier 1 (Auto-Link Deterministik):* Cocok persis pada NIK tervalidasi atau Nomor Kartu BPJS aktif + Tanggal Lahir.
   - *Tier 2 (Probabilistik Jaro-Winkler):* Skor kesamaan Nama + Tanggal Lahir + Nama Ibu Kandung + Alamat. Skor $\ge 0.92$ digabung otomatis dengan jejak `merged_into_id`; skor ambang tengah `0.75–0.91` masuk **Data Steward Review Queue** untuk verifikasi manusia oleh Petugas Rekam Medis sebelum migrasi final (mencegah penggabungan 2 pasien berbeda!).
4. **Tahap 4 — Pemetaan Terminologi, Finansial & Imutabilitas RME:**
   - Pemetaan katalog obat lama ke **KFA** dengan mempertahankan saldo fisik **per nomor batch & tanggal kedaluwarsa (FEFO)** serta pemisahan status *OAT Dropping Rp 0*.
   - Pemetaan riwayat diagnosis/prosedur ke `ICD-10-IM` / `ICD-9-CM-IM`, piutang JKN/non-JKN terbuka per nomor SEP/faktur, saldo awal neraca **SAP Akrual (PSAP 13)**, serta register **BMD (`Permendagri 108/2016 & 7/2024`)**.
   - Seluruh catatan klinis historis dimuat ke `clinical.clinical_document_versions` dengan status **`LEGACY_IMPORTED_FINAL`** (dilindungi trigger *append-only* Red Line #1) dan lampiran PDF/citra lama dipindahkan ke Ceph S3 WORM / Orthanc PACS `1.13.1`.
5. **Tahap 5 — Load & Rekonsiliasi Checksum (`Toleransi Selisih = Rp 0 / 0,00%`):**
   - Skrip verifikasi otomatis membandingkan sumber vs target pada: (a) jumlah unik pasien pasca-deduplikasi, (b) total episode kunjungan per tahun, (c) kuantitas & nilai rupiah stok per gudang/batch, (d) total saldo piutang klaim pending/dispute per penjamin, dan (e) keseimbangan debit–kredit neraca awal SAP Akrual. Seluruh baris yang lolos diberi stempel `migration_batch_hash` (`SHA-256`).
6. **Tahap 6 — Mekanisme *Parallel Run 14–30 Hari* Pra-Cutover (`ADR-009`):**
   - **Operasional Paralel Terkendali:** Selama 14–30 hari sebelum sistem lama dimatikan (*cutover*), *delta sync* berjalan harian/berkala sementara unit percontohan (Loket, Poli Paru/Pagoda, Farmasi, Kasir, Casemix) memverifikasi transaksi harian di SIMRS baru secara paralel.
   - **Automated Diff Checker Engine:** Setiap pukul 22:00 WIB, engine rekonsiliasi otomatis membandingkan 4 metrik kritis antara SIMRS lama vs SIMRS baru:
     1. Jumlah registrasi pasien & penerbitan SEP (`selisih = 0`).
     2. Posisi stok akhir hari per item & batch FEFO (`selisih = 0`).
     3. Total penerimaan kasir & jurnal pendapatan harian BLUD (`selisih = Rp 0`).
     4. Hasil grouping & JSON payload E-Klaim / SATUSEHAT (`parity = 100%`).
   - **Kriteria *Go/No-Go Cutover*:** Sistem lama hanya boleh diturunkan menjadi *read-only legacy archive* apabila **7 hari berturut-turut** selama masa *Parallel Run* mencatat **nol diskrepansi kritis** pada kas, stok, maupun antrean klinis IGD/TB-RO, serta seluruh pengujian pada `tests/golden-claims/` lulus 100%.

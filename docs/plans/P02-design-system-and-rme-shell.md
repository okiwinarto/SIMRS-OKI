# P02 — Clinical Design System (`tokens`), `Night-Shift` UI, `PatientContextBannerLock` & `OPFS Offline-First` RME Shell Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun paket token desain klinis (`packages/design-tokens`) dan rangka aplikasi Web RME `apps/simrs-desk` (`React 19.3` + `Vite 8.4` + `Tailwind CSS v4.3.5`) lengkap dengan mode *Daylight* & *Night-Shift Adaptive (`#0F172A`)*, *Tall Man Lettering* LASA, *Patient Context Banner Lock* (`X-Context-Patient-Id` -> `409`), navigasi *Keyboard-First*, penyimpanan *Offline-First OPFS* terenkripsi WebCrypto `AES-256-GCM` (*idle lock* `120–180` detik), serta ruang kerja 3 kolom berpanel *Clinical Evidence Chips* bebas nominal rupiah.

**Architecture:** *Monorepo pnpm package* berbagi token CSS (`@simrs/design-tokens`) dengan aplikasi SPA `apps/simrs-desk` berbasis `TanStack Router` + `TanStack Query`. Isolasi tab memakai `sessionStorage` per tab + parameter URL (bukan `localStorage` global), sedangkan lapisan *offline* IGD memisahkan abstraksi VFS OPFS + WebCrypto dari UI agar deterministik diuji dengan Vitest.

**Tech Stack:** `React 19.3`, `TypeScript` (strict), `Vite 8.4`, `Tailwind CSS v4.3.5`, `TanStack Router v1.170.x`, `TanStack Query v5.108.x`, `React Hook Form v7.93.x`, `Zod v4.6.x`, `Serwist v9.x`, `@sqlite.org/sqlite-wasm 3.55.0`, `Vitest v5.1.x`, Testing Library.

**Spec:** [`DESIGN.md`](../../DESIGN.md), [`docs/architecture/TDD.md`](../architecture/TDD.md) §3 & §5.2, [`docs/product/FRD.md`](../product/FRD.md) `FR-021`/`FR-024`/`FR-065`/`FR-074`, [`AGENTS.md`](../../AGENTS.md).

## Global Constraints

- **Palet & Kontras (`ADR-011` / `DESIGN.md` §2):** *Daylight* (`#F8FAFC` kanvas, `#FFFFFF` kartu, `#0F766E` *Deep Pulmonary Teal*) dan *Night-Shift* (`#0F172A` kanvas, `#1E293B` kartu, `#2DD4BF` *Teal Adaptive*); seluruh teks klinis memenuhi kontras **WCAG 2.2 AA** ($\ge 4,5:1$), body klinis minimum `14px`, metadata minimum `12px`, angka memakai `JetBrains Mono` `tabular-nums`.
- **Anti-AI-Slop Mutlak (`DESIGN.md` §1.1):** Dilarang keras memakai gradien neon ungu–cyan, kartu *glow/heavy shadow* dekoratif, `backdrop-blur` berat pada teks klinis, atau emoji hiasan (*sparkle*).
- **Anti-Salah-Pasien Multi-Tab (`TDD.md` §3.1):** Konteks `(patientId, encounterId, contextNonce)` wajib terikat di URL + `sessionStorage` tab aktif; dilarang menyimpan konteks pasien aktif di `localStorage` lintas-tab. Setiap request mutasi mengirim header `X-Context-Patient-Id` & `X-Context-Encounter-Id` dan memblokir UI dengan modal netral saat menerima `HTTP 409 Conflict`.
- **Ketahanan & Privasi OPFS (`TDD.md` §5.2):** Baris data pasien IGD di OPFS wajib dienkripsi di memori memakai **WebCrypto `AES-256-GCM`** ber-DEK sesi *ephemeral* yang langsung di-*zeroize* saat *logout* atau *idle timeout* `120–180 detik`; tindakan ilegal secara *offline* (`SIGN_TTE`, `FINALIZE_FEFO`, `ISSUE_SEP`, `VOID_PAYMENT`) wajib ditolak.
- **Anti-*Upcoding Bias* (`Red Line #15` / `FR-065`):** Panel *Clinical Evidence Chips* bersifat *Tier-3 pasif non-blocking* tanpa dialog *pop-up*, wajib netral 3 tombol (`[+ Tambah ke Diagnosis]`, `[Bukan Diag. Klinis]`, `[Nanti]`), dan **dilarang menampilkan nilai Rupiah klaim atau kata arah tarif** di layar klinis DPJP.

## Review Focus

1. **Pergeseran Tata Letak (*Layout Shift*) saat Chip/Banner Muncul:** Bila banner *Offline* atau panel *Clinical Evidence Chips* menggeser tombol *Sign TTE* atau order obat, dokter bisa salah klik -> **dipaku oleh `WorkspaceLayout.test.tsx` (slot grid terdedikasi tetap 25%/50%/25%) di Task 5**.
2. **Kebocoran Prompting Rupiah/Tarif di Layar DPJP (`Red Line #15`):** Komponen `ClinicalEvidenceChips` tidak boleh merender teks nominal `Rp`, estimasi tarif INA-CBG/iDRG, atau ajakan naik kelas klaim -> **dipaku oleh uji negatif regex di `ClinicalEvidenceChips.test.tsx` pada Task 5**.
3. **Kontaminasi Konteks Pasien Antar-Tab (`HTTP 409`):** Membuka Pasien B di tab kedua tidak boleh menimpa `patientId` pada payload mutasi tab Pasien A -> **dipaku oleh `patientContextStore.test.ts` & `apiClient409.test.ts` di Task 3**.
4. **Teks Terang (*Plaintext*) PHI Bertahan di OPFS Sesudah *Idle Lock* `120–180` Detik:** Bila DEK sesi tidak di-*zeroize* saat kunci layar aktif, skrip/tab berikutnya masih bisa membaca data pasien -> **dipaku oleh `opfsCryptoAndLock.test.ts` di Task 4**.
5. **Tombol Finalisasi Terlarang Tetap Aktif Saat *Offline*:** Saat status jaringan `offline`, pengguna tidak boleh bisa mengeksekusi `SIGN_TTE`, `FINALIZE_FEFO`, `ISSUE_SEP`, atau `VOID_PAYMENT` -> **dipaku oleh `offlineLegalGuard.test.ts` di Task 4**.

---

### Task 1: Shared Clinical Design Tokens Package (`@simrs/design-tokens`) & Tall Man LASA

**Files:**
- Create: `packages/design-tokens/package.json`
- Create: `packages/design-tokens/tsconfig.json`
- Create: `packages/design-tokens/tokens.css`
- Create: `packages/design-tokens/tailwind-theme.css`
- Create: `packages/design-tokens/src/contrast.ts`
- Create: `packages/design-tokens/src/lasa.ts`
- Test: `packages/design-tokens/src/tokens.test.ts`

**Interfaces:**
- Produces:
  - CSS variables `:root` (*Daylight*) & `[data-theme="night-shift"]` (`tokens.css`) serta `@theme` Tailwind `v4.3.5` (`tailwind-theme.css`) persis `DESIGN.md` §7
  - `export function wcagContrastRatio(fgHex: string, bgHex: string): number`
  - `export interface LasaSegment { text: string; emphasize: boolean }`
  - `export function formatTallManSegments(drugName: string): LasaSegment[]`

- [ ] **Step 1: Tulis unit test yang gagal (`packages/design-tokens/src/tokens.test.ts`)**

Test wajib memverifikasi:
1. Seluruh pasangan token *Daylight* (`#0F172A` pada `#F8FAFC`/`#FFFFFF`, `#475569` pada `#FFFFFF`, `#FFFFFF` pada `#0F766E`) dan *Night-Shift* (`#F1F5F9` pada `#0F172A`/`#1E293B`, `#CBD5E1` pada `#1E293B`, `#042F2E` pada `#2DD4BF`) memiliki `wcagContrastRatio >= 4.5` (AA normal text).
2. `formatTallManSegments` memecah benar daftar wajib LASA `DESIGN.md` §3.2 (`DOPamine`, `DOBUTamine`, `epINEPHrine`, `ePHEDrine`, `ceFAZolin`, `cefTAZidime`, `cefTRIAXone`, `hydrOXYzine`, `hydrALAzine`, `vinBLAStine`, `vinCRIStine`) dengan segmen huruf kapital penanda bertanda `emphasize: true`.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `pnpm --filter @simrs/design-tokens test`
Expected: FAIL (paket & file sumber belum ada).

- [ ] **Step 3: Buat `tokens.css`, `tailwind-theme.css`, `contrast.ts`, dan `lasa.ts`**

- Salin definisi variabel CSS dari `DESIGN.md` §7.1–7.2 termasuk kelas `.clinical-num` (`font-variant-numeric: tabular-nums lining-nums`) dan `.lasa-tallman`.
- Implementasikan `wcagContrastRatio` (standar luminansi relatif WCAG 2.2) dan `formatTallManSegments` berbasis kamus LASA resmi + fallback pemecah fragmen huruf kapital untuk daftar obat LASA tambahan.

- [ ] **Step 4: Pasang dependensi dev terbaru & jalankan test**

Run: `pnpm --filter @simrs/design-tokens test`
Expected: PASS (seluruh rasio kontras $\ge 4,5:1$ dan 100% pasangan LASA lolos).

- [ ] **Step 5: Commit**

```powershell
git add packages/design-tokens/
git commit -m "feat(design-tokens): add Daylight and Night-Shift #0F172A tokens, WCAG checks, and Tall Man LASA helper"
```

---

### Task 2: `apps/simrs-desk` Scaffold, Instant `Alt+N` Theme & Anti-AI-Slop Guard

**Files:**
- Create: `apps/simrs-desk/package.json`
- Create: `apps/simrs-desk/tsconfig.json`
- Create: `apps/simrs-desk/vite.config.ts`
- Create: `apps/simrs-desk/eslint.config.js`
- Create: `apps/simrs-desk/index.html`
- Create: `apps/simrs-desk/src/styles/app.css`
- Create: `apps/simrs-desk/src/theme/ThemeProvider.tsx`
- Create: `apps/simrs-desk/src/components/EnvironmentRibbon.tsx`
- Create: `apps/simrs-desk/src/App.tsx`
- Test: `apps/simrs-desk/src/theme/ThemeProvider.test.tsx`

**Interfaces:**
- Consumes: `@simrs/design-tokens/tokens.css`, `@simrs/design-tokens/tailwind-theme.css`.
- Produces:
  - `export type ClinicalThemeMode = 'daylight' | 'night-shift'`
  - `export function useClinicalTheme(): { mode: ClinicalThemeMode; toggleTheme: () => void }`
  - `<EnvironmentRibbon env={...} />` *(merender banner tipis tetap `DEV — DATA DUMMY` atau `STAGING / UAT — BUKAN PRODUKSI`; merender `null` saat `production`)*

- [ ] **Step 1: Tulis failing test `ThemeProvider.test.tsx`**

Verifikasi:
1. Nilai awal `document.documentElement.getAttribute('data-theme')` adalah `'daylight'` (atau mengikuti preferensi unit IGD `'night-shift'`).
2. Menekan pintasan `Alt + n` mengubah `data-theme` instan antara `'daylight'` $\leftrightarrow$ `'night-shift'` tanpa reload halaman.
3. `<EnvironmentRibbon env="development" />` menampilkan `DEV — DATA DUMMY`, `env="staging"` menampilkan `STAGING / UAT — BUKAN PRODUKSI`, dan `env="production"` merender kosong (`null`).
4. Skrip uji statis (memindai seluruh `.tsx`/`.css` di `apps/simrs-desk/src`) memverifikasi **nol pemakaian** kelas AI-slop terlarang (`bg-gradient-`, `from-purple-`, `to-cyan-`, `backdrop-blur`, `shadow-[0_0_`) dan emoji dekoratif.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `pnpm --filter simrs-desk test`
Expected: FAIL (`simrs-desk` belum terpasang).

- [ ] **Step 3: Buat scaffold `apps/simrs-desk` (`React 19.3`, `Vite 8.4`, `Tailwind CSS 4.3.5`, TypeScript strict), `ThemeProvider.tsx`, dan `EnvironmentRibbon.tsx`**

Cek kompatibilitas versi stabil terbaru `@tailwindcss/vite`, `@tanstack/react-router`, `@tanstack/react-query`, `react-hook-form`, `zod`, dan `vitest` saat instalasi (gunakan `pnpm install` dengan izin jaringan yang sesuai di Windows). Konfigurasikan `tsconfig.json` dengan `"strict": true, "noUncheckedIndexedAccess": true`, dan pasang `EnvironmentRibbon` membaca `import.meta.env.VITE_SIMRS_ENV`.

- [ ] **Step 4: Jalankan test, typecheck, & lint**

Run: `pnpm --filter simrs-desk test; pnpm --filter simrs-desk typecheck`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add apps/simrs-desk/
git commit -m "feat(ui): scaffold simrs-desk React 19.3 + Tailwind 4.3.5 app with Alt+N Night-Shift theme"
```

---

### Task 3: `PatientContextBannerLock` (`64px`), Isolasi Tab `sessionStorage`, `HTTP 409` Guard & `Ctrl+K`

**Files:**
- Create: `apps/simrs-desk/src/context/patientContextStore.ts`
- Create: `apps/simrs-desk/src/api/httpClient.ts`
- Create: `apps/simrs-desk/src/components/PatientContextBannerLock.tsx`
- Create: `apps/simrs-desk/src/components/CommandPalette.tsx`
- Test: `apps/simrs-desk/src/context/patientContext.test.tsx`

**Interfaces:**
- Produces:
  - `export interface ActivePatientContext { patientId: string; encounterId: string; noRm: string; fullName: string; birthDate: string; ageLabel: string; payerLabel: string; roomLabel: string; allergies: string[]; isTbRoAirborne: boolean; fallRiskHigh: boolean; isDnr: boolean; contextNonce: string }`
  - `export function bindTabPatientContext(ctx: ActivePatientContext): void`
  - `export function createClinicalHttpClient(fetcher?: typeof fetch): { postJson<T>(url: string, body: unknown, idempotencyKey?: string): Promise<T> }`
  - `<PatientContextBannerLock />` (sticky `64px`, badge Alergi Merah, Strip TB-RO Kuning-Merah, Jatuh Kuning, DNR Ungu, & modal `409 Conflict`)
  - `<CommandPalette />` (`Ctrl+K` / `Cmd+K`, lompat tab `Alt+1..6`)

- [ ] **Step 1: Tulis failing tests (`patientContext.test.tsx`)**

Verifikasi:
1. `bindTabPatientContext` menyimpan konteks ke `window.sessionStorage` (bertolak dengan `window.localStorage`, yang harus tetap bersih agar Tab 1 dan Tab 2 terisolasi).
2. `createClinicalHttpClient().postJson(...)` otomatis menyuntikkan header `X-Context-Patient-Id`, `X-Context-Encounter-Id`, dan `Idempotency-Key` pada setiap request mutasi.
3. Ketika `fetcher` membalas `HTTP 409` RFC 9457 (`Context Mismatch`), klien melempar `PatientContextConflictError` dan komponen UI memunculkan dialog pengunci tab tanpa kehilangan teks draf input pengguna.
4. `PatientContextBannerLock` selalu menampilkan minimal 2 pengenal SKP 1 (`fullName` + `birthDate`/`noRm`) serta badge alergi/airborne/jatuh/DNR sesuai properti.
5. Menekan `Ctrl+K` membuka modal `CommandPalette`, dan menekan `Alt+2` berpindah ke tab `e-Resep`.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `pnpm --filter simrs-desk test -- patientContext`
Expected: FAIL.

- [ ] **Step 3: Implementasikan `patientContextStore.ts`, `httpClient.ts`, `PatientContextBannerLock.tsx`, dan `CommandPalette.tsx`**

Pastikan semua elemen tombol dan input memiliki ring fokus visible sesuai **WCAG 2.2 AA Focus Appearance** (`focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]`).

- [ ] **Step 4: Jalankan test & pastikan PASS**

Run: `pnpm --filter simrs-desk test -- patientContext`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add apps/simrs-desk/src/context/ apps/simrs-desk/src/api/ apps/simrs-desk/src/components/
git commit -m "feat(ui): add 64px PatientContextBannerLock, sessionStorage HTTP 409 guard, and Ctrl+K palette"
```

---

### Task 4: IGD `Offline-First OPFS` Core (WebCrypto `AES-256-GCM`, Idle Lock `120–180s` & Legal Guard)

**Files:**
- Create: `apps/simrs-desk/src/offline/crypto.ts`
- Create: `apps/simrs-desk/src/offline/queue.ts`
- Create: `apps/simrs-desk/src/offline/idleLock.ts`
- Create: `apps/simrs-desk/src/offline/legalGuard.ts`
- Create: `apps/simrs-desk/src/offline/sw.ts` *(konfigurasi App Shell caching `Serwist v9.x`)*
- Test: `apps/simrs-desk/src/offline/offlineResilience.test.ts`

**Interfaces:**
- Produces:
  - `export interface EphemeralCryptoSession { encryptJson(data: unknown): Promise<ArrayBuffer>; decryptJson<T>(cipher: ArrayBuffer): Promise<T>; zeroize(): void; isLocked(): boolean }`
  - `export function createEphemeralCryptoSession(): Promise<EphemeralCryptoSession>`
  - `export type OfflineMutationKind = 'DRAFT_TRIAGE' | 'DRAFT_TTV' | 'SIGN_TTE' | 'FINALIZE_FEFO' | 'ISSUE_SEP' | 'VOID_PAYMENT'`
  - `export function assertAllowedOfflineAction(kind: OfflineMutationKind, isOnline: boolean): void`
  - `export class OfflineWriteQueue { constructor(storage: KVAdapter, crypto: EphemeralCryptoSession); enqueueDraft(...): Promise<string>; flushInOrder(syncFn: ...): Promise<number> }`
  - `export function createIdleLockController(timeoutMs: number, onLock: () => void): { touch(): void; dispose(): void }` *(validasi konstanta `timeoutMs` di rentang `120_000..180_000`)*

- [ ] **Step 1: Tulis failing tests (`offlineResilience.test.ts`)**

Verifikasi:
1. `createEphemeralCryptoSession()` mengenkripsi payload pasien sintetis ke `AES-256-GCM`: data mentah di adapter penyimpanan (`bytes`) **tidak boleh** mengandung substring nama/NoRM plaintext, namun bisa didekripsi saat sesi terbuka.
2. Setelah `idleLock` memicu `onLock` di angka `150_000 ms` (dalam rentang `120–180` detik) dan memanggil `crypto.zeroize()`, upaya `decryptJson` melempar `SessionLockedError` (*zero plaintext access*).
3. Saat `isOnline === false`, `assertAllowedOfflineAction('DRAFT_TRIAGE', false)` & `'DRAFT_TTV'` **lolos**, sedangkan `'SIGN_TTE'`, `'FINALIZE_FEFO'`, `'ISSUE_SEP'`, dan `'VOID_PAYMENT'` **wajib melempar `OfflineProhibitedActionError`** sesuai `TDD.md` §5.2.
4. `OfflineWriteQueue` menyimpan antrean dengan `client_seq` & `idempotencyKey` (`UUIDv7` format) dan men-*flush* berurutan saat jaringan pulih.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `pnpm --filter simrs-desk test -- offlineResilience`
Expected: FAIL.

- [ ] **Step 3: Implementasikan modul `offline/{crypto,queue,idleLock,legalGuard,sw}.ts` + konfigurasi SQLite Wasm `3.55.0` OPFS adapter**

- Pastikan *constructor* / factory `createIdleLockController` menolak nilai di luar `120_000..180_000 ms` di mode produksi agar konfigurasi tidak pernah melonggarkan timeout UU PDP menjadi 5+ menit.
- Daftarkan *Service Worker* `Serwist v9.x` **hanya** men-*cache* App Shell & kamus publik kode (ICD/KFA), **dilarang** men-*cache* respons JSON pasien pada HTTP Cache publik!

- [ ] **Step 4: Jalankan test & pastikan PASS**

Run: `pnpm --filter simrs-desk test -- offlineResilience`
Expected: PASS.

- [ ] **Step 5: Commit**

```powershell
git add apps/simrs-desk/src/offline/
git commit -m "feat(offline): add WebCrypto AES-256-GCM OPFS queue, 120-180s idle lock, and offline legal guard"
```

---

### Task 5: 3-Column Clinical Workspace Shell & Neutral `ClinicalEvidenceChips` + Frontend CI Gate

**Files:**
- Create: `apps/simrs-desk/src/components/ClinicalWorkspaceShell.tsx`
- Create: `apps/simrs-desk/src/components/ClinicalEvidenceChips.tsx`
- Modify: `apps/simrs-desk/src/App.tsx`
- Test: `apps/simrs-desk/src/components/ClinicalWorkspace.test.tsx`

**Interfaces:**
- Consumes: `PatientContextBannerLock` (Task 3), `useClinicalTheme` (Task 2), `assertAllowedOfflineAction` (Task 4).
- Produces:
  - `export interface EvidenceChipItem { id: string; sourceTitle: string; metricSummary: string; status: 'PENDING' | 'ACCEPTED' | 'DISMISSED' | 'DEFERRED' }`
  - `<ClinicalEvidenceChips chips={...} onAccept={...} onDismissNotClinical={...} onDefer={...} />`
  - `<ClinicalWorkspaceShell leftRail={...} centerWork={...} rightOrderCart={...} isOffline={...} />` (`25% / 50% / 25%` fixed grid, slot banner & evidence chips berukuran terdedikasi)

- [ ] **Step 1: Tulis failing tests (`ClinicalWorkspace.test.tsx`)**

Verifikasi:
1. `<ClinicalWorkspaceShell />` merender struktur 3 kolom (`leftRail`, `centerWork`, `rightOrderCart`) dengan slot *fixed* untuk `ClinicalEvidenceChips` & status *Offline* (penambahan chip baru tidak mengubah tinggi/posisi kontainer tombol aksi utama di kolom tengah).
2. `<ClinicalEvidenceChips />` merender tombol netral **`+ Tambah ke Diagnosis`**, **`Bukan Diag. Klinis`**, dan **`Nanti`**; mengklik `[Bukan Diag. Klinis]` meminta alasan singkat dan menyembunyikan chip dari daftar aktif.
3. **Uji Negatif `Red Line #15`:** Pastikan teks yang dirender `<ClinicalEvidenceChips />` dan `<ClinicalWorkspaceShell />` **TIDAK** mengandung pola `/(\bRp\b|tarif|ina-?cbg|idrg|naik\s*kelas|klaim)/i` (*zero financial prompting* di layar klinis DPJP).
4. Saat `isOffline={true}`, tombol aksi yang dilindungi `SIGN_TTE` dalam kolom kerja otomatis disabled dengan penanda aksesibilitas jelas.

- [ ] **Step 2: Jalankan test & pastikan gagal**

Run: `pnpm --filter simrs-desk test -- ClinicalWorkspace`
Expected: FAIL.

- [ ] **Step 3: Implementasikan `ClinicalWorkspaceShell.tsx`, `ClinicalEvidenceChips.tsx`, dan rangkai di `App.tsx`**

Pastikan semua teks klinis berukuran minimum `14px`, angka AGD/vital memakai kelas `.clinical-num`, dan pemisah kolom memakai garis tipis `1px` `border-[var(--border-hairline)]` (*zero drop-shadow glow*).

- [ ] **Step 4: Jalankan seluruh Frontend CI Gate (`lint`, `typecheck`, `test`, `build`, `audit`)**

Run:
```powershell
pnpm -r lint
pnpm -r typecheck
pnpm -r test
pnpm --filter simrs-desk build
pnpm audit --prod
```
Expected: Seluruh lint, typecheck, test Vitest, & production build Vite `PASS`; `pnpm audit --prod` nol kerentanan *High/Critical*.

- [ ] **Step 5: Commit milestone P02**

```powershell
git add apps/simrs-desk/ packages/design-tokens/
git commit -m "feat(rme-shell): add 3-column clinical workspace, neutral Evidence Chips, and verify P02 CI gates"
```

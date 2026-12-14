import { useMemo, useState } from 'react';
import { formatDisplayNoRM, normalizeNoRM, validateNoRM } from './damm';
import type { FrontOfficeApi } from './frontOfficeApi';
import type {
  CandidateProfile,
  CoughScreeningInput,
  CoughScreeningResult,
  MatchResponse,
  PatientRecord,
  WristbandOutput,
} from './types';

export function evaluateFrontDoorScreening(
  inData: CoughScreeningInput
): CoughScreeningResult {
  if (
    inData.cough_ge_2weeks_or_hemoptysis ||
    inData.fever_night_sweats_weight_loss ||
    inData.tb_contact_or_oat_or_tbro_history
  ) {
    return {
      airborne_precaution: true,
      waiting_zone: 'PAGODA_AIRBORNE_ZONE',
      print_mask_notice: true,
      show_warning_badge: true,
      instruction:
        'Suspek Airborne/TB: Wajib kenakan masker bedah & arahkan ke Zona Tunggu Berventilasi Khusus / Loket Klinik Pagoda.',
    };
  }
  if (inData.is_pediatric_or_immunocompromised_non_tb || inData.is_elderly_non_tb) {
    return {
      airborne_precaution: false,
      waiting_zone: 'PEDIATRIC_ELDERLY_SAFE',
      print_mask_notice: false,
      show_warning_badge: false,
      instruction:
        'Zona Tunggu Terlindungi Anak/Lansia/Imunokompromais (terpisah mutlak dari jalur airborne).',
    };
  }
  return {
    airborne_precaution: false,
    waiting_zone: 'GENERAL',
    print_mask_notice: false,
    show_warning_badge: false,
    instruction: 'Zona Tunggu Poliklinik Umum.',
  };
}

function buildLocalWristbandPreview(patient: PatientRecord): WristbandOutput {
  const displayRM = formatDisplayNoRM(patient.no_rm);
  const riskColors: string[] = [];
  if (patient.confirmed_allergies.length > 0) {
    riskColors.push('MERAH:ALERGIC_CONFIRMED');
  }
  if (patient.fall_risk_high) {
    riskColors.push('KUNING:FALL_RISK');
  }
  if (patient.is_dnr) {
    riskColors.push('UNGU:DNR');
  }
  if (patient.tb_ro_active || patient.airborne_precaution) {
    riskColors.push('AIRBORNE:TB_RO');
  }
  const sanitize = (v: string) => v.replace(/[\^~\r\n]/g, ' ').trim();
  const zpl = [
    '^XA',
    `^FO36,24^ADN,28,14^FD${sanitize(patient.full_name)}^FS`,
    `^FO36,60^ADN,24,12^FDRN: ${sanitize(displayRM)} | LHR: ${sanitize(patient.birth_date)}^FS`,
    `^FO36,96^BCN,48,Y,N,N^FD${normalizeNoRM(patient.no_rm)}^FS`,
    `^FO36,162^ADN,20,10^FDRISIKO: ${riskColors.length ? riskColors.join(', ') : 'STANDAR'}^FS`,
    '^XZ',
  ].join('\n');

  return {
    zpl,
    display_rm: displayRM,
    risk_colors: riskColors,
  };
}

export interface EmpiSearchAndRegistrationProps {
  api: FrontOfficeApi;
  activePatient: PatientRecord | null;
  coughScreening: CoughScreeningInput;
  onCoughScreeningChange: (next: CoughScreeningInput) => void;
  onSelectPatient: (patient: PatientRecord) => void;
}

type RegistrationMode = 'SEARCH_OR_STANDARD' | 'QUICK_MR_X';

export function EmpiSearchAndRegistration({
  api,
  activePatient,
  coughScreening,
  onCoughScreeningChange,
  onSelectPatient,
}: EmpiSearchAndRegistrationProps) {
  const [regMode, setRegMode] = useState<RegistrationMode>('SEARCH_OR_STANDARD');
  const [noRmInput, setNoRmInput] = useState('');
  const [nikInput, setNikInput] = useState('');
  const [fullName, setFullName] = useState('');
  const [birthDate, setBirthDate] = useState('1980-05-12');
  const [sex, setSex] = useState<'L' | 'P' | 'U'>('L');
  const [motherName, setMotherName] = useState('');
  const [phoneLast4, setPhoneLast4] = useState('');
  const [allergyText, setAllergyText] = useState('');
  const [tbRoActive, setTbRoActive] = useState(false);
  const [fallRiskHigh, setFallRiskHigh] = useState(false);
  const [isDnr, setIsDnr] = useState(false);
  const [confirmDistinctOverride, setConfirmDistinctOverride] = useState(false);

  // Express IGD Mr. X fields (<= 3 required: estimated_sex & distinguishing_marks)
  const [mrxSex, setMrxSex] = useState<'L' | 'P' | 'U'>('L');
  const [mrxMarks, setMrxMarks] = useState('');
  const [mrxApproxYear, setMrxApproxYear] = useState('');

  const [matchResult, setMatchResult] = useState<MatchResponse | null>(null);
  const [wristband, setWristband] = useState<WristbandOutput | null>(null);
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);

  const normalizedNoRM = normalizeNoRM(noRmInput);
  const noRMStatus = useMemo(() => {
    if (!normalizedNoRM) {
      return { state: 'empty' as const, message: '' };
    }
    if (validateNoRM(normalizedNoRM)) {
      return {
        state: 'valid' as const,
        message: `Check-digit Damm No. RM valid: ${formatDisplayNoRM(normalizedNoRM)}`,
      };
    }
    return {
      state: 'invalid' as const,
      message:
        'Check-digit Damm No. RM tidak valid — periksa kesalahan ketik 1 digit atau penukaran 2 angka berurutan.',
    };
  }, [normalizedNoRM]);

  const screeningResult = useMemo(
    () => evaluateFrontDoorScreening(coughScreening),
    [coughScreening]
  );

  async function handleMatchSubmit(event: React.FormEvent) {
    event.preventDefault();
    setErrorMsg(null);
    setStatusMsg(null);

    if (noRMStatus.state === 'invalid') {
      setErrorMsg(noRMStatus.message);
      return;
    }

    setBusy(true);
    try {
      const response = await api.matchPatient({
        no_rm: normalizedNoRM || undefined,
        nik: nikInput.trim() || undefined,
        full_name: fullName.trim() || undefined,
        birth_date: birthDate.trim() || undefined,
        sex,
        mother_name: motherName.trim() || undefined,
        phone_last4: phoneLast4.trim() || undefined,
        search_text: fullName.trim() || undefined,
      });
      setMatchResult(response);
      if (response.outcome === 'NO_MATCH') {
        setStatusMsg('Tidak ada profil duplikat ditemukan. Pasien dapat didaftarkan baru.');
      }
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal mencari data EMPI.');
    } finally {
      setBusy(false);
    }
  }

  async function handleRegisterStandard() {
    setErrorMsg(null);
    setStatusMsg(null);

    if (!fullName.trim() || !birthDate.trim()) {
      setErrorMsg('Nama lengkap dan tanggal lahir wajib diisi untuk registrasi pasien.');
      return;
    }

    setBusy(true);
    try {
      const record = await api.registerPatient({
        nik: nikInput.trim() || undefined,
        full_name: fullName.trim(),
        birth_date: birthDate.trim(),
        sex,
        mother_name: motherName.trim() || undefined,
        phone_last4: phoneLast4.trim() || undefined,
        airborne_precaution: screeningResult.airborne_precaution,
        tb_ro_active: tbRoActive,
        confirmed_allergies: allergyText
          .split(',')
          .map((item) => item.trim())
          .filter(Boolean),
        fall_risk_high: fallRiskHigh,
        is_dnr: isDnr,
        cough_screening: coughScreening,
        confirm_distinct_override: confirmDistinctOverride,
      });
      onSelectPatient(record);
      setWristband(buildLocalWristbandPreview(record));
      setStatusMsg(
        `Pasien terdaftar dengan No. RM ${record.display_no_rm} (${screeningResult.waiting_zone}).`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal mendaftarkan pasien baru.');
    } finally {
      setBusy(false);
    }
  }

  async function handleQuickMrXSubmit(event: React.FormEvent) {
    event.preventDefault();
    setErrorMsg(null);
    setStatusMsg(null);

    if (!mrxMarks.trim()) {
      setErrorMsg('Ciri khusus fisik atau pakaian wajib diisi untuk registrasi cepat Mr. X.');
      return;
    }

    const parsedYear = mrxApproxYear.trim() ? Number.parseInt(mrxApproxYear.trim(), 10) : undefined;
    setBusy(true);
    try {
      const record = await api.quickRegisterMrX({
        estimated_sex: mrxSex,
        distinguishing_marks: mrxMarks.trim(),
        approximate_birth_year:
          parsedYear !== undefined && !Number.isNaN(parsedYear) ? parsedYear : undefined,
      });
      onSelectPatient(record);
      setWristband(buildLocalWristbandPreview(record));
      setStatusMsg(
        `Pasien darurat tanpa identitas terdaftar sebagai ${record.full_name} (${record.display_no_rm}).`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal mendaftarkan Mr. X.');
    } finally {
      setBusy(false);
    }
  }

  async function handlePrintWristband() {
    if (!activePatient) {
      return;
    }
    setErrorMsg(null);
    setBusy(true);
    try {
      const zplOut = await api.buildWristbandZpl(activePatient.patient_id);
      setWristband(zplOut);
      setStatusMsg(`Perintah cetak gelang ZPL II siap untuk No. RM ${zplOut.display_rm}.`);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal membuat payload gelang ZPL.');
    } finally {
      setBusy(false);
    }
  }

  function handleSelectCandidate(candidate: CandidateProfile) {
    const selected: PatientRecord = {
      patient_id: candidate.patient_id,
      facility_id: activePatient?.facility_id ?? '',
      no_rm: candidate.no_rm,
      display_no_rm: formatDisplayNoRM(candidate.no_rm),
      full_name: candidate.full_name,
      birth_date: candidate.birth_date,
      sex: candidate.sex,
      is_mr_x: false,
      is_unknown_identity: false,
      mother_name: candidate.mother_name,
      airborne_precaution: screeningResult.airborne_precaution,
      tb_ro_active: tbRoActive,
      tb_bta_positif: false,
      confirmed_allergies: [],
      fall_risk_high: fallRiskHigh,
      is_dnr: isDnr,
      screening: screeningResult,
    };
    onSelectPatient(selected);
    setWristband(buildLocalWristbandPreview(selected));
    setStatusMsg(`Profil kandidat ${selected.full_name} (${selected.display_no_rm}) dipilih aktif.`);
  }

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
      <section
        aria-labelledby="empi-section-heading"
        className="space-y-4 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 lg:col-span-7"
      >
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-3">
          <h2 id="empi-section-heading" className="text-base font-bold text-[var(--text-primary)]">
            EMPI Check-Digit Damm &amp; Registrasi IGD/Poli
          </h2>
          <div className="flex gap-1.5" role="group" aria-label="Mode Pendaftaran EMPI">
            <button
              type="button"
              onClick={() => setRegMode('SEARCH_OR_STANDARD')}
              className={`rounded border px-2.5 py-1 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                regMode === 'SEARCH_OR_STANDARD'
                  ? 'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]'
              }`}
            >
              Pencarian &amp; Registrasi
            </button>
            <button
              type="button"
              onClick={() => setRegMode('QUICK_MR_X')}
              className={`rounded border px-2.5 py-1 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                regMode === 'QUICK_MR_X'
                  ? 'border-[var(--sev-urgent-border)] bg-[var(--sev-urgent-bg)] text-[var(--sev-urgent-fg)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]'
              }`}
            >
              Registrasi Cepat Mr. X (IGD)
            </button>
          </div>
        </div>

        {regMode === 'SEARCH_OR_STANDARD' ? (
          <form onSubmit={handleMatchSubmit} className="space-y-3">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label htmlFor="empi-norm-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  No. Rekam Medis (8 Digit Check-Digit Damm)
                </label>
                <input
                  id="empi-norm-input"
                  type="text"
                  value={noRmInput}
                  onChange={(e) => setNoRmInput(e.target.value)}
                  placeholder="Contoh: 00-45-19-82"
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
                {noRMStatus.state === 'valid' ? (
                  <p className="clinical-num mt-1 text-xs font-semibold text-[var(--sev-safe-fg)]">
                    {noRMStatus.message}
                  </p>
                ) : null}
                {noRMStatus.state === 'invalid' ? (
                  <p role="alert" className="mt-1 text-xs font-semibold text-[var(--sev-critical-fg)]">
                    {noRMStatus.message}
                  </p>
                ) : null}
              </div>

              <div>
                <label htmlFor="empi-nik-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  NIK (Terenkripsi Server &amp; Blind-Index HMAC)
                </label>
                <input
                  id="empi-nik-input"
                  type="password"
                  autoComplete="off"
                  value={nikInput}
                  onChange={(e) => setNikInput(e.target.value)}
                  placeholder="16 digit NIK"
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>

              <div>
                <label htmlFor="empi-fullname-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Nama Lengkap Sesuai KTP/KK
                </label>
                <input
                  id="empi-fullname-input"
                  type="text"
                  value={fullName}
                  onChange={(e) => setFullName(e.target.value)}
                  placeholder="Nama lengkap pasien"
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>

              <div className="grid grid-cols-2 gap-2">
                <div>
                  <label htmlFor="empi-birthdate-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                    Tanggal Lahir
                  </label>
                  <input
                    id="empi-birthdate-input"
                    type="date"
                    value={birthDate}
                    onChange={(e) => setBirthDate(e.target.value)}
                    className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                  />
                </div>
                <div>
                  <label htmlFor="empi-sex-select" className="block text-xs font-semibold text-[var(--text-secondary)]">
                    Jenis Kelamin
                  </label>
                  <select
                    id="empi-sex-select"
                    value={sex}
                    onChange={(e) => setSex(e.target.value as 'L' | 'P' | 'U')}
                    className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                  >
                    <option value="L">Laki-laki (L)</option>
                    <option value="P">Perempuan (P)</option>
                    <option value="U">Tidak Diketahui (U)</option>
                  </select>
                </div>
              </div>

              <div>
                <label htmlFor="empi-mother-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Nama Ibu Kandung
                </label>
                <input
                  id="empi-mother-input"
                  type="text"
                  value={motherName}
                  onChange={(e) => setMotherName(e.target.value)}
                  placeholder="Nama ibu kandung"
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>

              <div>
                <label htmlFor="empi-phone4-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  4 Digit Terakhir No. HP
                </label>
                <input
                  id="empi-phone4-input"
                  type="text"
                  maxLength={4}
                  value={phoneLast4}
                  onChange={(e) => setPhoneLast4(e.target.value)}
                  placeholder="8891"
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 gap-2 border-t border-[var(--border-hairline)] pt-3 sm:grid-cols-4">
              <div className="sm:col-span-2">
                <label htmlFor="empi-allergy-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Alergi Terkonfirmasi (pisahkan koma)
                </label>
                <input
                  id="empi-allergy-input"
                  type="text"
                  value={allergyText}
                  onChange={(e) => setAllergyText(e.target.value)}
                  placeholder="PENISILIN, SULFA"
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
              <label className="flex items-center gap-2 pt-4 text-xs font-semibold text-[var(--text-primary)]">
                <input
                  type="checkbox"
                  checked={fallRiskHigh}
                  onChange={(e) => setFallRiskHigh(e.target.checked)}
                />
                Risiko Jatuh Tinggi
              </label>
              <div className="flex items-center gap-3 pt-4">
                <label className="flex items-center gap-1.5 text-xs font-semibold text-[var(--text-primary)]">
                  <input
                    type="checkbox"
                    checked={tbRoActive}
                    onChange={(e) => setTbRoActive(e.target.checked)}
                  />
                  TB-RO
                </label>
                <label className="flex items-center gap-1.5 text-xs font-semibold text-[var(--text-primary)]">
                  <input
                    type="checkbox"
                    checked={isDnr}
                    onChange={(e) => setIsDnr(e.target.checked)}
                  />
                  DNR
                </label>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2 pt-1">
              <button
                type="submit"
                disabled={busy || noRMStatus.state === 'invalid'}
                className="rounded border border-[var(--accent-primary)] bg-[var(--accent-primary)] px-3 py-2 text-xs font-bold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] disabled:opacity-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
              >
                Cari &amp; Cocokkan EMPI
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => void handleRegisterStandard()}
                className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-2 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] disabled:opacity-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
              >
                Simpan Registrasi Pasien Baru
              </button>
            </div>
          </form>
        ) : (
          <form onSubmit={handleQuickMrXSubmit} className="space-y-3">
            <p className="rounded border border-[var(--sev-urgent-border)] bg-[var(--sev-urgent-bg)] px-3 py-2 text-xs font-semibold text-[var(--sev-urgent-fg)]">
              Jalur gawat darurat pasien tanpa identitas: cukup isi Jenis Kelamin Perkiraan dan Ciri Khusus Fisik/Pakaian.
            </p>
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label htmlFor="mrx-sex-select" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Jenis Kelamin Perkiraan (Wajib)
                </label>
                <select
                  id="mrx-sex-select"
                  value={mrxSex}
                  onChange={(e) => setMrxSex(e.target.value as 'L' | 'P' | 'U')}
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                >
                  <option value="L">Laki-laki (L)</option>
                  <option value="P">Perempuan (P)</option>
                  <option value="U">Tidak Diketahui (U)</option>
                </select>
              </div>
              <div>
                <label htmlFor="mrx-year-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Perkiraan Tahun Lahir (Opsional)
                </label>
                <input
                  id="mrx-year-input"
                  type="number"
                  min={1900}
                  max={2027}
                  value={mrxApproxYear}
                  onChange={(e) => setMrxApproxYear(e.target.value)}
                  placeholder="Contoh: 1975"
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
              <div className="sm:col-span-2">
                <label htmlFor="mrx-marks-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Ciri Khusus Fisik / Pakaian / Lokasi Temuan (Wajib)
                </label>
                <input
                  id="mrx-marks-input"
                  type="text"
                  required
                  value={mrxMarks}
                  onChange={(e) => setMrxMarks(e.target.value)}
                  placeholder="Contoh: Tato jangkar lengan kanan, kemeja biru tua"
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
            </div>
            <button
              type="submit"
              disabled={busy}
              className="rounded border border-[var(--sev-urgent-border)] bg-[var(--sev-urgent-bg)] px-3 py-2 text-xs font-bold text-[var(--sev-urgent-fg)] hover:opacity-90 disabled:opacity-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
            >
              Terbitkan No. RM Darurat (Mr. X)
            </button>
          </form>
        )}

        {matchResult && matchResult.candidates.length > 0 ? (
          <div
            data-testid="empi-side-by-side"
            className="space-y-2 border-t border-[var(--border-hairline)] pt-3"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-sm font-bold text-[var(--text-primary)]">
                Perbandingan Side-by-Side Kandidat Duplikat EMPI ({matchResult.outcome})
              </h3>
              {matchResult.outcome === 'HIGH_MATCH_SIDE_BY_SIDE' ? (
                <label className="flex items-center gap-1.5 text-xs font-semibold text-[var(--sev-warning-fg)]">
                  <input
                    type="checkbox"
                    checked={confirmDistinctOverride}
                    onChange={(e) => setConfirmDistinctOverride(e.target.checked)}
                    className="focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                  />
                  Konfirmasi Pasien Berbeda (Override Skor Tinggi)
                </label>
              ) : null}
            </div>
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-left text-sm">
                <thead>
                  <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]">
                    <th className="px-2 py-1.5 font-semibold">No. RM</th>
                    <th className="px-2 py-1.5 font-semibold">Nama Lengkap</th>
                    <th className="px-2 py-1.5 font-semibold">Tgl Lahir / JK</th>
                    <th className="px-2 py-1.5 font-semibold">Ibu Kandung / HP</th>
                    <th className="px-2 py-1.5 font-semibold">Skor</th>
                    <th className="px-2 py-1.5 font-semibold">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {matchResult.candidates.map((cand) => (
                    <tr
                      key={cand.patient_id}
                      className="border-b border-[var(--border-subtle)] text-[var(--text-primary)]"
                    >
                      <td className="clinical-num px-2 py-1.5 font-semibold">
                        {formatDisplayNoRM(cand.no_rm)}
                      </td>
                      <td className="px-2 py-1.5 font-semibold">{cand.full_name}</td>
                      <td className="clinical-num px-2 py-1.5">
                        {cand.birth_date.slice(0, 10)} ({cand.sex})
                      </td>
                      <td className="px-2 py-1.5">
                        {cand.mother_name || '-'} / *{cand.phone_last4 || '----'}
                      </td>
                      <td className="clinical-num px-2 py-1.5 font-bold">
                        {cand.score.toFixed(1)}
                      </td>
                      <td className="px-2 py-1.5">
                        <button
                          type="button"
                          onClick={() => handleSelectCandidate(cand)}
                          className="rounded border border-[var(--accent-border)] bg-[var(--accent-soft)] px-2 py-1 text-xs font-semibold text-[var(--accent-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                        >
                          Gunakan Profil Ini
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        ) : null}

        {errorMsg ? (
          <p role="alert" className="rounded border border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] px-3 py-2 text-xs font-semibold text-[var(--sev-critical-fg)]">
            {errorMsg}
          </p>
        ) : null}
        {statusMsg ? (
          <p role="status" className="rounded border border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] px-3 py-2 text-xs font-semibold text-[var(--sev-safe-fg)]">
            {statusMsg}
          </p>
        ) : null}
      </section>

      <aside className="space-y-4 lg:col-span-5">
        <section
          aria-labelledby="cough-screening-heading"
          className="space-y-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4"
        >
          <h2 id="cough-screening-heading" className="text-base font-bold text-[var(--text-primary)]">
            Skrining Batuk Pintu Depan (Triage-at-Front-Door)
          </h2>

          <div className="space-y-2 text-xs text-[var(--text-primary)]">
            <label className="flex items-start gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-rail)] p-2">
              <input
                type="checkbox"
                checked={coughScreening.cough_ge_2weeks_or_hemoptysis}
                onChange={(e) =>
                  onCoughScreeningChange({
                    ...coughScreening,
                    cough_ge_2weeks_or_hemoptysis: e.target.checked,
                  })
                }
              />
              <span>Batuk &ge; 2 minggu atau batuk darah (hemoptisis)</span>
            </label>
            <label className="flex items-start gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-rail)] p-2">
              <input
                type="checkbox"
                checked={coughScreening.fever_night_sweats_weight_loss}
                onChange={(e) =>
                  onCoughScreeningChange({
                    ...coughScreening,
                    fever_night_sweats_weight_loss: e.target.checked,
                  })
                }
              />
              <span>Demam lama, keringat malam, atau berat badan turun tanpa sebab</span>
            </label>
            <label className="flex items-start gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-rail)] p-2">
              <input
                type="checkbox"
                checked={coughScreening.tb_contact_or_oat_or_tbro_history}
                onChange={(e) =>
                  onCoughScreeningChange({
                    ...coughScreening,
                    tb_contact_or_oat_or_tbro_history: e.target.checked,
                  })
                }
              />
              <span>Kontak erat pasien TB, riwayat OAT putus obat, atau TB-RO aktif</span>
            </label>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <label className="flex items-center gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-canvas)] p-2">
                <input
                  type="checkbox"
                  checked={coughScreening.is_pediatric_or_immunocompromised_non_tb}
                  onChange={(e) =>
                    onCoughScreeningChange({
                      ...coughScreening,
                      is_pediatric_or_immunocompromised_non_tb: e.target.checked,
                    })
                  }
                />
                <span>Anak / Imunokompromais Non-TB</span>
              </label>
              <label className="flex items-center gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-canvas)] p-2">
                <input
                  type="checkbox"
                  checked={coughScreening.is_elderly_non_tb}
                  onChange={(e) =>
                    onCoughScreeningChange({
                      ...coughScreening,
                      is_elderly_non_tb: e.target.checked,
                    })
                  }
                />
                <span>Lansia Non-TB (&ge; 60 Thn)</span>
              </label>
            </div>
          </div>

          {screeningResult.waiting_zone === 'PAGODA_AIRBORNE_ZONE' ? (
            <div
              data-testid="airborne-pagoda-alert"
              className="space-y-2 rounded border border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] p-3"
            >
              <div className="flex flex-wrap items-center gap-2">
                <span className="airborne-stripe rounded px-2 py-0.5 text-xs font-bold tracking-wide">
                  PREKAUTION AIRBORNE
                </span>
                <span className="text-xs font-bold text-[var(--sev-critical-fg)]">
                  Zona Tunggu Klinik Pagoda (Airborne)
                </span>
              </div>
              <p className="text-xs font-semibold text-[var(--sev-critical-fg)]">
                {screeningResult.instruction}
              </p>
            </div>
          ) : (
            <div className="rounded border border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] p-3">
              <p className="text-xs font-bold text-[var(--sev-safe-fg)]">
                Zona Tunggu: {screeningResult.waiting_zone}
              </p>
              <p className="mt-1 text-xs text-[var(--sev-safe-fg)]">
                {screeningResult.instruction}
              </p>
            </div>
          )}
        </section>

        <section
          aria-labelledby="wristband-skp-heading"
          className="space-y-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4"
        >
          <div className="flex items-center justify-between gap-2">
            <h2 id="wristband-skp-heading" className="text-base font-bold text-[var(--text-primary)]">
              Gelang Identitas SKP 1 &amp; SKP 6
            </h2>
            <button
              type="button"
              disabled={!activePatient || busy}
              onClick={() => void handlePrintWristband()}
              className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2.5 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] disabled:opacity-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
            >
              Cetak ZPL Server
            </button>
          </div>

          {activePatient ? (
            <div className="space-y-2">
              <div className="flex flex-wrap items-center justify-between gap-2 rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-2">
                <span className="text-xs font-bold text-[var(--text-primary)]">
                  {activePatient.full_name}
                </span>
                <span className="clinical-num text-xs font-bold text-[var(--accent-primary)]">
                  {activePatient.display_no_rm}
                </span>
              </div>

              {wristband ? (
                <>
                  <div className="flex flex-wrap gap-1.5">
                    {wristband.risk_colors.map((badge) => (
                      <span
                        key={badge}
                        className="rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2 py-0.5 text-xs font-bold text-[var(--text-primary)]"
                      >
                        {badge}
                      </span>
                    ))}
                  </div>
                  <pre className="clinical-num overflow-x-auto rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-2 text-xs text-[var(--text-secondary)]">
                    {wristband.zpl}
                  </pre>
                </>
              ) : null}
            </div>
          ) : (
            <p className="text-xs text-[var(--text-secondary)]">
              Pilih atau daftarkan pasien untuk meninjau gelang identitas SKP 1 &amp; SKP 6.
            </p>
          )}
        </section>
      </aside>
    </div>
  );
}

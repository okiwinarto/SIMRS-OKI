import { useMemo, useState } from 'react';
import { FrontOfficeConflictError, type FrontOfficeApi } from './frontOfficeApi';
import type {
  BedInventoryItem,
  ConsentMode,
  ConsentRecord,
  KRISDashboard,
  PatientRecord,
  ProblemViolation,
} from './types';

function formatRemainingUvcMinutes(untilIso?: string, nowMs: number = Date.now()): number | null {
  if (!untilIso) {
    return null;
  }
  const target = Date.parse(untilIso);
  if (Number.isNaN(target)) {
    return null;
  }
  const diffMin = Math.ceil((target - nowMs) / 60_000);
  return diffMin > 0 ? diffMin : 0;
}

const BED_STATUS_STYLE: Record<
  BedInventoryItem['status'],
  { label: string; badgeClass: string }
> = {
  AVAILABLE: {
    label: 'Tersedia',
    badgeClass:
      'border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] text-[var(--sev-safe-fg)]',
  },
  OCCUPIED: {
    label: 'Terisi',
    badgeClass:
      'border-[var(--sev-info-border)] bg-[var(--sev-info-bg)] text-[var(--sev-info-fg)]',
  },
  DISCHARGE_LOUNGE: {
    label: 'Discharge Lounge',
    badgeClass:
      'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]',
  },
  CLEANING: {
    label: 'Pembersihan',
    badgeClass:
      'border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] text-[var(--sev-warning-fg)]',
  },
  DECONTAMINATING_UVC: {
    label: 'Dekontaminasi UV-C (45 Mnt)',
    badgeClass:
      'border-[var(--sev-urgent-border)] bg-[var(--sev-urgent-bg)] text-[var(--sev-urgent-fg)]',
  },
  OUT_OF_SERVICE_HVAC: {
    label: 'Out of Service (HVAC)',
    badgeClass:
      'border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] text-[var(--sev-critical-fg)]',
  },
};

export interface BedKrisAllocationBoardProps {
  api: FrontOfficeApi;
  activePatient: PatientRecord | null;
  initialDashboard: KRISDashboard;
  initialBeds: BedInventoryItem[];
}

export function BedKrisAllocationBoard({
  api,
  activePatient,
  initialDashboard,
  initialBeds,
}: BedKrisAllocationBoardProps) {
  const [dashboard, setDashboard] = useState<KRISDashboard>(initialDashboard);
  const [beds, setBeds] = useState<BedInventoryItem[]>(initialBeds);
  const [selectedBedId, setSelectedBedId] = useState(
    initialBeds.find((b) => b.status === 'AVAILABLE')?.bed_id ?? initialBeds[0]?.bed_id ?? ''
  );
  const [encounterId, setEncounterId] = useState('01950000-0000-7000-8000-000000000201');
  const [activeTransferEncounterId, setActiveTransferEncounterId] = useState(
    '01950000-0000-7000-8000-000000000201'
  );

  // Surge override optional fields
  const [useSurgeOverride, setUseSurgeOverride] = useState(false);
  const [surgeDiagnosis, setSurgeDiagnosis] = useState('');
  const [ppiApproverId, setPpiApproverId] = useState('');
  const [yanmedApproverId, setYanmedApproverId] = useState('');
  const [surgeReason, setSurgeReason] = useState('');

  // General Consent PDF/A-3 (FR-012) state
  const [consentMode, setConsentMode] = useState<ConsentMode>('SIGNED_DIGITAL');
  const [admissionOrigin, setAdmissionOrigin] = useState<'RAWAT_INAP' | 'IGD'>('RAWAT_INAP');
  const [esiLevel, setEsiLevel] = useState<number>(3);
  const [signerName, setSignerName] = useState('');
  const [signerRelation, setSignerRelation] = useState('SELF');
  const [signaturePadPayload, setSignaturePadPayload] = useState('TTD-ELEKTRONIK-PAD-VERIFIED');
  const [pdpAccepted, setPdpAccepted] = useState(false);
  const [satusehatAccepted, setSatusehatAccepted] = useState(false);
  const [consentRecord, setConsentRecord] = useState<ConsentRecord | null>(null);

  const [cohortAlternatives, setCohortAlternatives] = useState<ProblemViolation[]>([]);
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);

  const selectedBed = useMemo(
    () => beds.find((b) => b.bed_id === selectedBedId) ?? null,
    [beds, selectedBedId]
  );

  async function handleRefreshDashboard() {
    setErrorMsg(null);
    setBusy(true);
    try {
      const fresh = await api.getKrisDashboard();
      setDashboard(fresh);
      setStatusMsg(
        `Dashboard KRIS diperbarui: ${fresh.compliant_standard_rooms}/${fresh.total_standard_rooms} kamar standar siap (${fresh.overall_standard_readiness_pct.toFixed(1)}%).`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal memuat dashboard KRIS.');
    } finally {
      setBusy(false);
    }
  }

  async function handleConsentSubmit(event: React.FormEvent) {
    event.preventDefault();
    setErrorMsg(null);
    setStatusMsg(null);

    if (!activePatient) {
      setErrorMsg('Pilih pasien aktif terlebih dahulu sebelum mencatat General Consent.');
      return;
    }

    if (consentMode === 'DELAYED_EMERGENCY') {
      if (admissionOrigin !== 'IGD' || (esiLevel !== 1 && esiLevel !== 2)) {
        setErrorMsg(
          'Delayed Consent 24 Jam ditolak: hanya diizinkan untuk pasien gawat darurat IGD ESI 1 atau ESI 2.'
        );
        return;
      }
    } else if (!signerName.trim() || !pdpAccepted || !satusehatAccepted) {
      setErrorMsg(
        'Nama penandatangan serta persetujuan klausul UU PDP 27/2022 & SATUSEHAT wajib dicentang.'
      );
      return;
    }

    setBusy(true);
    try {
      const saved = await api.recordGeneralConsent(activePatient.patient_id, {
        consent_mode: consentMode,
        encounter_id: encounterId,
        esi_level: admissionOrigin === 'IGD' ? esiLevel : undefined,
        signer_name: consentMode === 'SIGNED_DIGITAL' ? signerName.trim() : undefined,
        signer_relation: consentMode === 'SIGNED_DIGITAL' ? signerRelation.trim() : undefined,
        signature_payload:
          consentMode === 'SIGNED_DIGITAL' ? signaturePadPayload.trim() : undefined,
        pdp_clause_accepted: consentMode === 'SIGNED_DIGITAL' ? pdpAccepted : undefined,
        satusehat_clause_accepted:
          consentMode === 'SIGNED_DIGITAL' ? satusehatAccepted : undefined,
      });
      setConsentRecord(saved);
      setStatusMsg(
        saved.consent_mode === 'DELAYED_EMERGENCY'
          ? `Delayed Consent IGD ESI ${esiLevel} aktif (Batas pelengkapan: ${saved.delayed_deadline_at ?? '24 jam'}).`
          : `General Consent PDF/A-3 sah tersimpan (SHA-256: ${saved.pdf_sha256_hex?.slice(0, 12) ?? '-'}).`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal menyimpan General Consent.');
    } finally {
      setBusy(false);
    }
  }

  async function handleAllocateBed() {
    setErrorMsg(null);
    setStatusMsg(null);
    setCohortAlternatives([]);

    if (!activePatient || !selectedBed) {
      setErrorMsg('Pilih pasien aktif dan tempat tidur target terlebih dahulu.');
      return;
    }

    setBusy(true);
    try {
      const allocated = await api.allocateBed({
        patient_id: activePatient.patient_id,
        encounter_id: encounterId,
        bed_id: selectedBed.bed_id,
        consent_id: consentRecord?.consent_id,
        surge_override: useSurgeOverride
          ? {
              diagnosis_cohort: surgeDiagnosis.trim(),
              requested_by: activePatient.patient_id,
              ppi_approver_id: ppiApproverId.trim(),
              kabid_yanmed_approver_id: yanmedApproverId.trim(),
              reason: surgeReason.trim(),
            }
          : undefined,
      });
      setBeds((prev) =>
        prev.map((b) => (b.bed_id === allocated.bed_id ? { ...b, status: 'OCCUPIED' } : b))
      );
      setStatusMsg(
        `Bed ${allocated.ward_code}/${allocated.bed_code} berhasil dialokasikan (Aplicares Outbox aktif).`
      );
    } catch (err) {
      if (err instanceof FrontOfficeConflictError) {
        setErrorMsg(err.message);
        setCohortAlternatives(
          (err.problem.violations ?? []).filter((v) => v.code === 'SAFE_ALTERNATIVE')
        );
      } else {
        setErrorMsg(err instanceof Error ? err.message : 'Alokasi bed ditolak.');
      }
    } finally {
      setBusy(false);
    }
  }

  async function handleTransferBed() {
    if (!selectedBed) {
      return;
    }
    setErrorMsg(null);
    setCohortAlternatives([]);
    setBusy(true);
    try {
      const moved = await api.transferBed({
        encounter_id: activeTransferEncounterId,
        target_bed_id: selectedBed.bed_id,
      });
      setBeds((prev) =>
        prev.map((b) => (b.bed_id === moved.bed_id ? { ...b, status: 'OCCUPIED' } : b))
      );
      setStatusMsg(`Transfer ke bed ${moved.ward_code}/${moved.bed_code} berhasil.`);
    } catch (err) {
      if (err instanceof FrontOfficeConflictError) {
        setErrorMsg(err.message);
        setCohortAlternatives(
          (err.problem.violations ?? []).filter((v) => v.code === 'SAFE_ALTERNATIVE')
        );
      } else {
        setErrorMsg(err instanceof Error ? err.message : 'Transfer bed gagal.');
      }
    } finally {
      setBusy(false);
    }
  }

  async function handleMoveDischargeLounge(bedId: string) {
    setErrorMsg(null);
    setBusy(true);
    try {
      const res = await api.moveToDischargeLounge(bedId);
      setBeds((prev) =>
        prev.map((b) =>
          b.bed_id === bedId
            ? { ...b, status: res.status, decontamination_until: res.decontamination_until }
            : b
        )
      );
      setStatusMsg(`Pasien dipindahkan ke Discharge Lounge; status bed menjadi ${res.status}.`);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal melepaskan bed.');
    } finally {
      setBusy(false);
    }
  }

  async function handleMarkReady(bed: BedInventoryItem) {
    setErrorMsg(null);
    const uvcRemaining = formatRemainingUvcMinutes(bed.decontamination_until);
    if (bed.status === 'DECONTAMINATING_UVC' && uvcRemaining !== null && uvcRemaining > 0) {
      setErrorMsg(
        `Timer dekontaminasi UV-C/HEPA masih berjalan (${uvcRemaining} menit tersisa); bed terkunci hingga selesai.`
      );
      return;
    }
    setBusy(true);
    try {
      const res = await api.markBedReady(bed.bed_id);
      setBeds((prev) =>
        prev.map((b) =>
          b.bed_id === bed.bed_id ? { ...b, status: res.status, decontamination_until: undefined } : b
        )
      );
      setStatusMsg(`Bed ${bed.ward_code}/${bed.bed_code} kembali AVAILABLE.`);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal menandai bed siap.');
    } finally {
      setBusy(false);
    }
  }

  async function handleSimulateHvacBreach(roomId: string) {
    setErrorMsg(null);
    setBusy(true);
    try {
      const res = await api.reportHvacTelemetry(roomId, -1.2, 75);
      setBeds((prev) =>
        prev.map((b) =>
          res.out_of_service_beds.includes(b.bed_id)
            ? {
                ...b,
                status: 'OUT_OF_SERVICE_HVAC',
                neg_pressure_pa: res.pressure_pa,
                ipsrs_ticket_outbox_id: res.ipsrs_ticket_outbox_id,
              }
            : b
        )
      );
      setStatusMsg(
        `Peringatan HVAC (${res.pressure_pa} Pa > -2.5 Pa > 60 dtk): ${res.out_of_service_beds.length} bed OUT_OF_SERVICE_HVAC & tiket IPSRS otomatis dibuat.`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal mengirim telemetri HVAC.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-4">
      <section
        aria-labelledby="kris-dashboard-heading"
        className="space-y-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4"
      >
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-3">
          <h2 id="kris-dashboard-heading" className="text-base font-bold text-[var(--text-primary)]">
            Kesiapan KRIS 12 Kriteria (Perpres 59/2024 Ps. 46A) &amp; Pemisahan Unit Khusus
          </h2>
          <button
            type="button"
            disabled={busy}
            onClick={() => void handleRefreshDashboard()}
            className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)]"
          >
            Muat Ulang Dashboard KRIS
          </button>
        </div>

        <div
          data-testid="kris-summary-strip"
          className="grid grid-cols-1 gap-2 rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] p-3 text-xs sm:grid-cols-3"
        >
          <div>
            <span className="text-[var(--text-secondary)]">Kamar KRIS Standar (&le; 4 Bed): </span>
            <strong className="clinical-num text-[var(--text-primary)]">
              {dashboard.compliant_standard_rooms} / {dashboard.total_standard_rooms} Siap (
              {dashboard.overall_standard_readiness_pct.toFixed(1)}%)
            </strong>
          </div>
          <div>
            <span className="text-[var(--text-secondary)]">Unit Dikecualikan (ICU / Isolasi TB-RO): </span>
            <strong className="clinical-num text-[var(--text-primary)]">
              {dashboard.total_exempt_rooms} Kamar Terpisah
            </strong>
          </div>
          <div>
            <span className="text-[var(--text-secondary)]">Kepatuhan Pelaporan Aplicares: </span>
            <strong className="text-[var(--sev-safe-fg)]">Terpisah dari Skor KRIS Standar</strong>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]">
                <th className="px-2.5 py-2 font-semibold">Bangsal / Kamar</th>
                <th className="px-2.5 py-2 font-semibold">Klasifikasi KRIS</th>
                <th className="px-2.5 py-2 font-semibold">Skor 12 Kriteria</th>
                <th className="px-2.5 py-2 font-semibold">Kebijakan Kohort &amp; Tekanan</th>
                <th className="px-2.5 py-2 font-semibold">Kriteria Belum Terpenuhi</th>
              </tr>
            </thead>
            <tbody>
              {dashboard.rooms.map((room) => (
                <tr
                  key={room.room_id}
                  className="border-b border-[var(--border-subtle)] text-[var(--text-primary)]"
                >
                  <td className="clinical-num px-2.5 py-2 font-bold">
                    {room.ward_code} / {room.room_code} ({room.max_beds} bed)
                  </td>
                  <td className="px-2.5 py-2">
                    {room.is_kris_exempt ? (
                      <span className="rounded border border-[var(--sev-info-border)] bg-[var(--sev-info-bg)] px-2 py-0.5 font-semibold text-[var(--sev-info-fg)]">
                        Dikecualikan ({room.kris_exempt_reason || 'Unit Khusus'})
                      </span>
                    ) : (
                      <span className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2 py-0.5 font-semibold text-[var(--text-primary)]">
                        KRIS Standar (&le; 4 bed)
                      </span>
                    )}
                  </td>
                  <td className="clinical-num px-2.5 py-2 font-bold">
                    {room.compliant_count}/{room.total_criteria}
                  </td>
                  <td className="clinical-num px-2.5 py-2">
                    {room.cohort_policy}
                    {room.is_neg_pressure_iso && room.neg_pressure_pa !== undefined
                      ? ` | Tekanan: ${room.neg_pressure_pa.toFixed(1)} Pa`
                      : ''}
                  </td>
                  <td className="px-2.5 py-2 text-[var(--text-secondary)]">
                    {room.non_compliant_criteria.length > 0
                      ? room.non_compliant_criteria.join(', ')
                      : 'Memenuhi 12 Kriteria'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
        <section
          aria-labelledby="bed-map-heading"
          className="space-y-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 lg:col-span-7"
        >
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-3">
            <h2 id="bed-map-heading" className="text-base font-bold text-[var(--text-primary)]">
              Peta Status Tempat Tidur, Kohort TB-RO &amp; Kunci UV-C / HVAC
            </h2>
            <div className="flex flex-wrap gap-1.5">
              <button
                type="button"
                disabled={busy || !selectedBed || !activePatient}
                onClick={() => void handleAllocateBed()}
                className="rounded border border-[var(--accent-primary)] bg-[var(--accent-primary)] px-3 py-1 text-xs font-bold text-[var(--text-on-accent)] disabled:opacity-50"
              >
                Alokasikan Bed Terpilih
              </button>
              <button
                type="button"
                disabled={busy || !selectedBed}
                onClick={() => void handleTransferBed()}
                className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2.5 py-1 text-xs font-semibold text-[var(--text-primary)] disabled:opacity-50"
              >
                Transfer Bed
              </button>
            </div>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]">
                  <th className="px-2 py-1.5 font-semibold">Pilih</th>
                  <th className="px-2 py-1.5 font-semibold">Bed</th>
                  <th className="px-2 py-1.5 font-semibold">Status &amp; Timer</th>
                  <th className="px-2 py-1.5 font-semibold">Kohort</th>
                  <th className="px-2 py-1.5 font-semibold">Aksi Siklus Bed</th>
                </tr>
              </thead>
              <tbody>
                {beds.map((bed) => {
                  const statusMeta = BED_STATUS_STYLE[bed.status];
                  const uvcMin = formatRemainingUvcMinutes(bed.decontamination_until);
                  return (
                    <tr
                      key={bed.bed_id}
                      className={`border-b border-[var(--border-subtle)] ${
                        selectedBedId === bed.bed_id ? 'bg-[var(--accent-soft)]' : ''
                      }`}
                    >
                      <td className="px-2 py-2">
                        <input
                          type="radio"
                          name="selected-bed-radio"
                          aria-label={`Pilih Bed ${bed.ward_code} ${bed.bed_code}`}
                          checked={selectedBedId === bed.bed_id}
                          onChange={() => setSelectedBedId(bed.bed_id)}
                        />
                      </td>
                      <td className="clinical-num px-2 py-2 font-bold text-[var(--text-primary)]">
                        {bed.ward_code} / {bed.bed_code}
                      </td>
                      <td className="px-2 py-2">
                        <span
                          className={`inline-block rounded border px-2 py-0.5 font-bold ${statusMeta.badgeClass}`}
                        >
                          {statusMeta.label}
                        </span>
                        {bed.status === 'DECONTAMINATING_UVC' && uvcMin !== null ? (
                          <span className="clinical-num ml-1.5 font-semibold text-[var(--sev-urgent-fg)]">
                            ({uvcMin} mnt)
                          </span>
                        ) : null}
                        {bed.status === 'OUT_OF_SERVICE_HVAC' && bed.ipsrs_ticket_outbox_id ? (
                          <span className="clinical-num ml-1.5 text-[var(--sev-critical-fg)]">
                            [IPSRS]
                          </span>
                        ) : null}
                      </td>
                      <td className="px-2 py-2 text-[var(--text-secondary)]">
                        {bed.cohort_policy}
                        {bed.active_sex_lock ? ` | ${bed.active_sex_lock}` : ''}
                        {bed.active_age_group_lock ? ` | ${bed.active_age_group_lock}` : ''}
                      </td>
                      <td className="flex flex-wrap gap-1 px-2 py-2">
                        {bed.status === 'OCCUPIED' ? (
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => void handleMoveDischargeLounge(bed.bed_id)}
                            className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2 py-0.5 font-semibold text-[var(--text-primary)]"
                          >
                            Discharge Lounge
                          </button>
                        ) : null}
                        {bed.status === 'CLEANING' || bed.status === 'DECONTAMINATING_UVC' ? (
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => void handleMarkReady(bed)}
                            className="rounded border border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] px-2 py-0.5 font-semibold text-[var(--sev-safe-fg)]"
                          >
                            Tandai Siap
                          </button>
                        ) : null}
                        {bed.is_neg_pressure_iso ? (
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => void handleSimulateHvacBreach(bed.room_id)}
                            className="rounded border border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] px-2 py-0.5 font-semibold text-[var(--sev-critical-fg)]"
                          >
                            Simulasi Alarm HVAC
                          </button>
                        ) : null}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          <div className="space-y-2 border-t border-[var(--border-hairline)] pt-2">
            <label className="flex items-center gap-2 text-xs font-semibold text-[var(--text-primary)]">
              <input
                type="checkbox"
                checked={useSurgeOverride}
                onChange={(e) => setUseSurgeOverride(e.target.checked)}
              />
              Aktifkan Surge Override Kohort Sejenis (Wajib Persetujuan Ganda Komite PPI &amp; Kabid Yanmed)
            </label>
            {useSurgeOverride ? (
              <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                <input
                  type="text"
                  aria-label="Diagnosis Kohort Sejenis"
                  value={surgeDiagnosis}
                  onChange={(e) => setSurgeDiagnosis(e.target.value)}
                  placeholder="Diagnosis kohort (mis. TB_RO_BPaLM)"
                  className="rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs"
                />
                <input
                  type="text"
                  aria-label="Alasan Medis Surge Override"
                  value={surgeReason}
                  onChange={(e) => setSurgeReason(e.target.value)}
                  placeholder="Alasan klinis lonjakan IGD"
                  className="rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs"
                />
                <input
                  type="text"
                  aria-label="ID Approver Komite PPI"
                  value={ppiApproverId}
                  onChange={(e) => setPpiApproverId(e.target.value)}
                  placeholder="UUID Approver Komite PPI"
                  className="clinical-num rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs"
                />
                <input
                  type="text"
                  aria-label="ID Approver Kabid Yanmed"
                  value={yanmedApproverId}
                  onChange={(e) => setYanmedApproverId(e.target.value)}
                  placeholder="UUID Approver Kabid Yanmed"
                  className="clinical-num rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs"
                />
              </div>
            ) : null}
          </div>

          <div className="grid grid-cols-1 gap-2 border-t border-[var(--border-hairline)] pt-2 sm:grid-cols-2">
            <div>
              <label htmlFor="bed-encounter-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                Encounter ID Admisi / Transfer
              </label>
              <input
                id="bed-encounter-input"
                type="text"
                value={encounterId}
                onChange={(e) => {
                  setEncounterId(e.target.value);
                  setActiveTransferEncounterId(e.target.value);
                }}
                className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1 text-xs"
              />
            </div>
          </div>

          {cohortAlternatives.length > 0 ? (
            <div
              data-testid="cohort-safe-alternatives"
              className="space-y-2 rounded border border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] p-3 text-xs"
            >
              <p className="font-bold text-[var(--sev-warning-fg)]">
                Alternatif Tempat Tidur Aman Sesuai Kohort PPI/KRIS:
              </p>
              <ul className="space-y-1">
                {cohortAlternatives.map((alt) => (
                  <li key={alt.message} className="clinical-num font-semibold text-[var(--sev-warning-fg)]">
                    {alt.message}
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
        </section>

        <section
          aria-labelledby="general-consent-heading"
          className="space-y-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 lg:col-span-5"
        >
          <div className="border-b border-[var(--border-hairline)] pb-3">
            <h2 id="general-consent-heading" className="text-base font-bold text-[var(--text-primary)]">
              General Consent Digital PDF/A-3 &amp; Gate Emergensi ESI 1–2
            </h2>
          </div>

          <form onSubmit={handleConsentSubmit} className="space-y-3 text-xs">
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label htmlFor="consent-mode-select" className="block font-semibold text-[var(--text-secondary)]">
                  Mode Persetujuan Umum
                </label>
                <select
                  id="consent-mode-select"
                  value={consentMode}
                  onChange={(e) => setConsentMode(e.target.value as ConsentMode)}
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                >
                  <option value="SIGNED_DIGITAL">Tanda Tangan Digital (PDF/A-3)</option>
                  <option value="DELAYED_EMERGENCY">Delayed Consent IGD (24 Jam)</option>
                </select>
              </div>
              <div>
                <label htmlFor="consent-origin-select" className="block font-semibold text-[var(--text-secondary)]">
                  Asal / Jalur Admisi
                </label>
                <select
                  id="consent-origin-select"
                  value={admissionOrigin}
                  onChange={(e) => setAdmissionOrigin(e.target.value as 'RAWAT_INAP' | 'IGD')}
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                >
                  <option value="RAWAT_INAP">Admisi Non-Emergensi / Rawat Inap</option>
                  <option value="IGD">Gawat Darurat (IGD)</option>
                </select>
              </div>
            </div>

            {admissionOrigin === 'IGD' ? (
              <div>
                <label htmlFor="consent-esi-select" className="block font-semibold text-[var(--text-secondary)]">
                  Tingkat Triase IGD (ESI)
                </label>
                <select
                  id="consent-esi-select"
                  value={esiLevel}
                  onChange={(e) => setEsiLevel(Number.parseInt(e.target.value, 10))}
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                >
                  <option value={1}>ESI 1 — Resusitasi Segera</option>
                  <option value={2}>ESI 2 — Emergensi Risiko Tinggi</option>
                  <option value={3}>ESI 3 — Mendesak (Tidak Memenuhi Delayed Consent)</option>
                  <option value={4}>ESI 4 — Semi-Mendesak</option>
                  <option value={5}>ESI 5 — Non-Urgent</option>
                </select>
              </div>
            ) : null}

            {consentMode === 'SIGNED_DIGITAL' ? (
              <div className="space-y-2">
                <div className="grid grid-cols-2 gap-2">
                  <div>
                    <label htmlFor="consent-signer-input" className="block font-semibold text-[var(--text-secondary)]">
                      Nama Penandatangan
                    </label>
                    <input
                      id="consent-signer-input"
                      type="text"
                      value={signerName}
                      onChange={(e) => setSignerName(e.target.value)}
                      placeholder="Pasien / Keluarga Wali"
                      className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                    />
                  </div>
                  <div>
                    <label htmlFor="consent-relation-input" className="block font-semibold text-[var(--text-secondary)]">
                      Hubungan
                    </label>
                    <input
                      id="consent-relation-input"
                      type="text"
                      value={signerRelation}
                      onChange={(e) => setSignerRelation(e.target.value)}
                      placeholder="SELF / KELUARGA"
                      className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                    />
                  </div>
                </div>
                <div>
                  <label htmlFor="consent-pad-input" className="block font-semibold text-[var(--text-secondary)]">
                    Payload Signature Pad Digital
                  </label>
                  <input
                    id="consent-pad-input"
                    type="text"
                    value={signaturePadPayload}
                    onChange={(e) => setSignaturePadPayload(e.target.value)}
                    className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)]"
                  />
                </div>
                <label className="flex items-start gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-rail)] p-2">
                  <input
                    type="checkbox"
                    checked={pdpAccepted}
                    onChange={(e) => setPdpAccepted(e.target.checked)}
                  />
                  <span>Menyetujui hak akses &amp; pemrosesan RME sesuai UU PDP 27/2022 &amp; PMK 24/2022</span>
                </label>
                <label className="flex items-start gap-2 rounded border border-[var(--border-subtle)] bg-[var(--bg-rail)] p-2">
                  <input
                    type="checkbox"
                    checked={satusehatAccepted}
                    onChange={(e) => setSatusehatAccepted(e.target.checked)}
                  />
                  <span>Menyetujui pertukaran data interoperabilitas SATUSEHAT Kemenkes RI</span>
                </label>
              </div>
            ) : (
              <p className="rounded border border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] p-2.5 font-semibold text-[var(--sev-warning-fg)]">
                Delayed Consent hanya berlaku untuk IGD ESI 1 atau ESI 2 dan wajib dilengkapi maksimal 24 jam.
              </p>
            )}

            <button
              type="submit"
              disabled={busy || !activePatient}
              className="rounded border border-[var(--accent-primary)] bg-[var(--accent-primary)] px-3 py-2 text-xs font-bold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] disabled:opacity-50"
            >
              Simpan General Consent PDF/A-3
            </button>
          </form>

          {consentRecord ? (
            <div className="rounded border border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] p-3 text-xs text-[var(--sev-safe-fg)]">
              <p className="font-bold">Consent Aktif: {consentRecord.consent_mode}</p>
              {consentRecord.pdf_sha256_hex ? (
                <p className="clinical-num mt-1">
                  SHA-256: {consentRecord.pdf_sha256_hex}
                </p>
              ) : null}
              {consentRecord.delayed_deadline_at ? (
                <p className="clinical-num mt-1">
                  Batas Waktu 24 Jam: {consentRecord.delayed_deadline_at}
                </p>
              ) : null}
            </div>
          ) : null}
        </section>
      </div>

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
    </div>
  );
}

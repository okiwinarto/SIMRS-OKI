import { useMemo, useState } from 'react';
import { evaluateFrontDoorScreening } from './EmpiSearchAndRegistration';
import type { FrontOfficeApi } from './frontOfficeApi';
import type {
  AntrolChannel,
  BiometricMethod,
  BookingResult,
  CoughScreeningInput,
  PatientRecord,
} from './types';

interface SlotOption {
  slot_id: string;
  poly_label: string;
  unit_id: string;
  dpjp_id: string;
  dpjp_label: string;
  quota_remaining: number;
}

const DEFAULT_SLOTS: readonly SlotOption[] = [
  {
    slot_id: '01950000-0000-7000-8000-000000001001',
    poly_label: 'Klinik Pagoda TB-RO & Infeksi Paru',
    unit_id: '01950000-0000-7000-8000-000000002001',
    dpjp_id: '01950000-0000-7000-8000-000000003001',
    dpjp_label: 'dr. Ahmad Fauzi, Sp.P(K)',
    quota_remaining: 18,
  },
  {
    slot_id: '01950000-0000-7000-8000-000000001002',
    poly_label: 'Poliklinik Penyakit Dalam',
    unit_id: '01950000-0000-7000-8000-000000002002',
    dpjp_id: '01950000-0000-7000-8000-000000003002',
    dpjp_label: 'dr. Rina Hartati, Sp.PD',
    quota_remaining: 24,
  },
];

const CHANNELS: readonly { id: AntrolChannel; label: string }[] = [
  { id: 'LOKET', label: 'Loket RS' },
  { id: 'APM_KIOSK', label: 'Anjungan APM' },
  { id: 'MOBILE_JKN', label: 'Mobile JKN' },
  { id: 'PORTAL_WEB', label: 'Portal Web' },
  { id: 'WHATSAPP', label: 'WhatsApp' },
  { id: 'SAPAWARGA', label: 'Sapawarga Jabar' },
];

interface TaskDefinition {
  task_id: number;
  label: string;
}

const ANTROL_TASKS: readonly TaskDefinition[] = [
  { task_id: 1, label: 'Task 1 — Mulai Tunggu Admisi' },
  { task_id: 2, label: 'Task 2 — Akhir Admisi / Mulai Tunggu Poli' },
  { task_id: 3, label: 'Task 3 — Akhir Tunggu Poli / Tiba di Poli' },
  { task_id: 4, label: 'Task 4 — Mulai Pelayanan Dokter' },
  { task_id: 5, label: 'Task 5 — Akhir Pelayanan Poli' },
  { task_id: 6, label: 'Task 6 — Mulai Pelayanan Farmasi' },
  { task_id: 7, label: 'Task 7 — Akhir Farmasi & Penyerahan Obat' },
];

export interface AntrolQueueBoardProps {
  api: FrontOfficeApi;
  activePatient: PatientRecord | null;
  coughScreening: CoughScreeningInput;
}

export function AntrolQueueBoard({
  api,
  activePatient,
  coughScreening,
}: AntrolQueueBoardProps) {
  const [selectedSlotId, setSelectedSlotId] = useState(DEFAULT_SLOTS[0]?.slot_id ?? '');
  const [channel, setChannel] = useState<AntrolChannel>('MOBILE_JKN');
  const [biometricMethod, setBiometricMethod] = useState<BiometricMethod>('FRISTA');
  const [exceptionReason, setExceptionReason] = useState('');
  const [supervisorId, setSupervisorId] = useState('');
  const [hasPrescription, setHasPrescription] = useState(true);
  const [taskTimestampIso, setTaskTimestampIso] = useState('2027-02-15T08:15:00+07:00');

  const [booking, setBooking] = useState<BookingResult | null>(null);
  const [recordedTasks, setRecordedTasks] = useState<Record<number, string>>({});
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [statusMsg, setStatusMsg] = useState<string | null>(null);

  const selectedSlot = useMemo(
    () => DEFAULT_SLOTS.find((s) => s.slot_id === selectedSlotId) ?? DEFAULT_SLOTS[0],
    [selectedSlotId]
  );

  const previewScreening = useMemo(
    () => evaluateFrontDoorScreening(coughScreening),
    [coughScreening]
  );

  async function handleCheckinSubmit(event: React.FormEvent) {
    event.preventDefault();
    setErrorMsg(null);
    setStatusMsg(null);

    if (!activePatient || !selectedSlot) {
      setErrorMsg('Pilih atau daftarkan pasien EMPI terlebih dahulu sebelum check-in Antrol.');
      return;
    }
    if (
      biometricMethod === 'BIOMETRIC_EXCEPTION' &&
      (!exceptionReason.trim() || !supervisorId.trim())
    ) {
      setErrorMsg(
        'Alasan pengecualian biometrik dan ID pengawas wajib diisi bila tidak menggunakan FRISTA/Sidik Jari/e-KTP.'
      );
      return;
    }

    setBusy(true);
    try {
      const result = await api.checkinAntrol({
        slot_id: selectedSlot.slot_id,
        patient_id: activePatient.patient_id,
        encounter_class: 'RJ',
        unit_id: selectedSlot.unit_id,
        dpjp_id: selectedSlot.dpjp_id,
        channel,
        has_prescription: hasPrescription,
        biometric_method: biometricMethod,
        biometric_exception_reason:
          biometricMethod === 'BIOMETRIC_EXCEPTION' ? exceptionReason.trim() : undefined,
        biometric_supervisor_id:
          biometricMethod === 'BIOMETRIC_EXCEPTION' ? supervisorId.trim() : undefined,
        cough_screening: coughScreening,
      });
      setBooking(result);
      setRecordedTasks({ [result.last_task_id]: result.last_task_at });
      setStatusMsg(
        `Check-in Antrol berhasil: Kode ${result.kode_booking} | Antrean #${result.queue_number} | Zona ${result.waiting_zone}.`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Check-in Antrol gagal.');
    } finally {
      setBusy(false);
    }
  }

  async function handleRecordTask(targetTaskId: number) {
    if (!booking) {
      return;
    }
    setErrorMsg(null);
    setStatusMsg(null);

    const parsedTs = Date.parse(taskTimestampIso);
    const lastTs = Date.parse(booking.last_task_at);
    if (Number.isNaN(parsedTs)) {
      setErrorMsg('Format stempel waktu ISO Task Antrol tidak valid.');
      return;
    }
    if (!Number.isNaN(lastTs) && parsedTs < lastTs) {
      setErrorMsg(
        'Stempel waktu Task Antrol tidak boleh mundur sebelum Task sebelumnya.'
      );
      return;
    }
    if (targetTaskId !== 99 && targetTaskId !== booking.last_task_id + 1) {
      setErrorMsg(
        `Transisi Task Antrol harus berurutan dari Task ${booking.last_task_id} ke Task ${booking.last_task_id + 1}.`
      );
      return;
    }
    if (!booking.has_prescription && targetTaskId > 5 && targetTaskId !== 99) {
      setErrorMsg(
        'Kunjungan tanpa resep selesai otomatis di Task 5 dan tidak melanjutkan ke Task 6–7 farmasi.'
      );
      return;
    }

    setBusy(true);
    try {
      const progressed = await api.recordAntrolTask(
        booking.kode_booking,
        targetTaskId,
        taskTimestampIso
      );
      setBooking((prev) =>
        prev
          ? {
              ...prev,
              last_task_id: progressed.task_id,
              last_task_at: progressed.occurred_at,
              status: progressed.status,
            }
          : prev
      );
      setRecordedTasks((prev) => ({
        ...prev,
        [progressed.task_id]: progressed.occurred_at,
      }));
      setStatusMsg(
        progressed.task_id === 5 && !booking.has_prescription
          ? `Task 5 dicatat — Kunjungan selesai di Task 5 tanpa resep (${progressed.status}).`
          : `Task ${progressed.task_id} Antrol berhasil dicatat (${progressed.status}).`
      );
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Gagal memperbarui Task Antrol.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
      <section
        aria-labelledby="antrol-checkin-heading"
        className="space-y-4 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 lg:col-span-6"
      >
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-3">
          <h2 id="antrol-checkin-heading" className="text-base font-bold text-[var(--text-primary)]">
            Antrean Omnichannel &amp; Check-In Biometrik Antrol
          </h2>
          {previewScreening.airborne_precaution ? (
            <span className="airborne-stripe rounded px-2 py-0.5 text-xs font-bold">
              JALUR KHUSUS PAGODA
            </span>
          ) : null}
        </div>

        <form onSubmit={handleCheckinSubmit} className="space-y-3">
          <div>
            <span className="block text-xs font-semibold text-[var(--text-secondary)]">
              Kanal Pendaftaran Omnichannel
            </span>
            <div className="mt-1.5 grid grid-cols-2 gap-1.5 sm:grid-cols-3">
              {CHANNELS.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setChannel(item.id)}
                  className={`rounded border px-2.5 py-1.5 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                    channel === item.id
                      ? 'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]'
                      : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)]'
                  }`}
                >
                  {item.label}
                </button>
              ))}
            </div>
          </div>

          <div>
            <label htmlFor="antrol-slot-select" className="block text-xs font-semibold text-[var(--text-secondary)]">
              Poliklinik &amp; Dokter DPJP
            </label>
            <select
              id="antrol-slot-select"
              value={selectedSlotId}
              onChange={(e) => setSelectedSlotId(e.target.value)}
              className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)]"
            >
              {DEFAULT_SLOTS.map((slot) => (
                <option key={slot.slot_id} value={slot.slot_id}>
                  {slot.poly_label} — {slot.dpjp_label} (Sisa {slot.quota_remaining})
                </option>
              ))}
            </select>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label htmlFor="antrol-biometric-select" className="block text-xs font-semibold text-[var(--text-secondary)]">
                Gerbang Verifikasi Biometrik
              </label>
              <select
                id="antrol-biometric-select"
                value={biometricMethod}
                onChange={(e) => setBiometricMethod(e.target.value as BiometricMethod)}
                className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)]"
              >
                <option value="FRISTA">FRISTA BPJS Kesehatan</option>
                <option value="FINGERPRINT">Sidik Jari BPJS</option>
                <option value="EKTP">Pembaca e-KTP NFC</option>
                <option value="BIOMETRIC_EXCEPTION">Pengecualian Berizin Pengawas</option>
              </select>
            </div>

            <label className="flex items-center gap-2 pt-5 text-xs font-semibold text-[var(--text-primary)]">
              <input
                type="checkbox"
                checked={hasPrescription}
                onChange={(e) => setHasPrescription(e.target.checked)}
              />
              Ada Resep Obat (Aktifkan Task 6–7 Farmasi)
            </label>
          </div>

          {biometricMethod === 'BIOMETRIC_EXCEPTION' ? (
            <div className="grid grid-cols-1 gap-2 rounded border border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] p-3 sm:grid-cols-2">
              <div>
                <label htmlFor="bio-reason-input" className="block text-xs font-semibold text-[var(--sev-warning-fg)]">
                  Alasan Pengecualian Biometrik
                </label>
                <input
                  id="bio-reason-input"
                  type="text"
                  value={exceptionReason}
                  onChange={(e) => setExceptionReason(e.target.value)}
                  placeholder="Pasien gawat / kondisi jari tidak terbaca"
                  className="mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
              <div>
                <label htmlFor="bio-supervisor-input" className="block text-xs font-semibold text-[var(--sev-warning-fg)]">
                  ID Pengawas Penyetuju (UUID)
                </label>
                <input
                  id="bio-supervisor-input"
                  type="text"
                  value={supervisorId}
                  onChange={(e) => setSupervisorId(e.target.value)}
                  placeholder="UUID pengawas loket"
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
            </div>
          ) : null}

          <button
            type="submit"
            disabled={busy || !activePatient}
            className="rounded border border-[var(--accent-primary)] bg-[var(--accent-primary)] px-3 py-2 text-xs font-bold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] disabled:opacity-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
          >
            Terbitkan Kode Booking &amp; Antrean Atomic
          </button>
        </form>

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

      <section
        aria-labelledby="antrol-timeline-heading"
        className="space-y-4 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 lg:col-span-6"
      >
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-3">
          <h2 id="antrol-timeline-heading" className="text-base font-bold text-[var(--text-primary)]">
            Linimasa Monotonik BPJS Antrol Task 1–7 / 99
          </h2>
          {booking ? (
            <span className="clinical-num rounded border border-[var(--accent-border)] bg-[var(--accent-soft)] px-2.5 py-1 text-xs font-bold text-[var(--accent-primary)]">
              {booking.kode_booking} (#{booking.queue_number})
            </span>
          ) : null}
        </div>

        {booking ? (
          <>
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <div>
                <label htmlFor="antrol-ts-input" className="block text-xs font-semibold text-[var(--text-secondary)]">
                  Stempel Waktu Task Berikutnya (ISO-8601)
                </label>
                <input
                  id="antrol-ts-input"
                  type="text"
                  value={taskTimestampIso}
                  onChange={(e) => setTaskTimestampIso(e.target.value)}
                  className="clinical-num mt-1 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-2.5 py-1.5 text-xs text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                />
              </div>
              <div className="flex items-end justify-between gap-2 rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-1.5 text-xs">
                <span className="font-semibold text-[var(--text-secondary)]">Status Saat Ini:</span>
                <span className="clinical-num font-bold text-[var(--text-primary)]">{booking.status}</span>
              </div>
            </div>

            <ol className="space-y-1.5" aria-label="Urutan Task Antrol 1 sampai 7">
              {ANTROL_TASKS.map((step) => {
                const recordedAt = recordedTasks[step.task_id];
                const isSkippedNoRx = !booking.has_prescription && step.task_id >= 6;
                const isBookingActive =
                  booking.status === 'BOOKED' || booking.status === 'IN_SERVICE';
                const isNextStep =
                  isBookingActive &&
                  step.task_id === booking.last_task_id + 1 &&
                  !isSkippedNoRx;

                return (
                  <li
                    key={step.task_id}
                    className={`flex flex-wrap items-center justify-between gap-2 rounded border px-3 py-2 text-xs ${
                      recordedAt
                        ? 'border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] text-[var(--sev-safe-fg)]'
                        : isSkippedNoRx
                          ? 'border-[var(--border-subtle)] bg-[var(--bg-rail)] text-[var(--text-muted)]'
                          : 'border-[var(--border-hairline)] bg-[var(--bg-canvas)] text-[var(--text-primary)]'
                    }`}
                  >
                    <div>
                      <span className="font-bold">{step.label}</span>
                      {recordedAt ? (
                        <span className="clinical-num ml-2 font-semibold">{recordedAt}</span>
                      ) : null}
                      {isSkippedNoRx ? (
                        <span className="ml-2 italic">Dilewati otomatis (tanpa resep)</span>
                      ) : null}
                    </div>
                    {isNextStep ? (
                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => void handleRecordTask(step.task_id)}
                        className="rounded border border-[var(--accent-primary)] bg-[var(--accent-primary)] px-2.5 py-1 text-xs font-bold text-[var(--text-on-accent)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                      >
                        Catat Task {step.task_id}
                      </button>
                    ) : null}
                  </li>
                );
              })}
            </ol>

            {booking.status === 'BOOKED' || booking.status === 'IN_SERVICE' ? (
              <button
                type="button"
                disabled={busy}
                onClick={() => void handleRecordTask(99)}
                className="rounded border border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] px-3 py-1.5 text-xs font-bold text-[var(--sev-critical-fg)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
              >
                Batalkan Antrean (Task 99)
              </button>
            ) : null}
          </>
        ) : (
          <p className="text-xs text-[var(--text-secondary)]">
            Lakukan check-in omnichannel terlebih dahulu untuk memulai linimasa Task 1–7.
          </p>
        )}
      </section>
    </div>
  );
}

import type { ActivePatientContext } from '../context/patientContextStore';

export interface PatientContextBannerLockProps {
  context: ActivePatientContext | null;
  conflictMessage?: string | null;
  onDismissConflict?: () => void;
  onReloadContext?: () => void;
}

export function PatientContextBannerLock({
  context,
  conflictMessage,
  onDismissConflict,
  onReloadContext,
}: PatientContextBannerLockProps) {
  return (
    <>
      <section
        aria-label="Banner Konteks Pasien Terkunci"
        className="sticky top-0 z-40 flex min-h-16 items-center justify-between gap-4 border-b border-[var(--border-hairline)] bg-[var(--bg-surface)] px-4 py-2"
      >
        {context ? (
          <div className="flex flex-wrap items-center justify-between gap-3 w-full">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <span className="text-[18px] font-bold leading-tight text-[var(--text-primary)]">
                {context.fullName}
              </span>
              <span className="clinical-num rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2 py-0.5 text-xs font-semibold text-[var(--text-primary)]">
                RM: {context.noRm}
              </span>
              <span className="clinical-num text-xs font-semibold text-[var(--text-secondary)]">
                Tgl Lahir: {context.birthDate} ({context.ageLabel})
              </span>
              <span className="text-xs font-semibold text-[var(--text-secondary)]">
                {context.payerLabel} | Ruang: {context.roomLabel}
              </span>
            </div>

            <div className="flex flex-wrap items-center gap-2">
              {context.allergies.map((allergy) => (
                <span
                  key={allergy}
                  className="rounded border border-[var(--sev-critical-border)] bg-[var(--sev-critical-bg)] px-2 py-0.5 text-xs font-bold text-[var(--sev-critical-fg)]"
                >
                  ALERGI: {allergy}
                </span>
              ))}
              {context.isTbRoAirborne && (
                <span className="airborne-stripe rounded px-2 py-0.5 text-xs font-bold tracking-wide">
                  AIRBORNE TB-RO
                </span>
              )}
              {context.fallRiskHigh && (
                <span className="rounded border border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] px-2 py-0.5 text-xs font-bold text-[var(--sev-warning-fg)]">
                  RISIKO JATUH TINGGI
                </span>
              )}
              {context.isDnr && (
                <span className="rounded border border-[var(--dnr-border)] bg-[var(--dnr-bg)] px-2 py-0.5 text-xs font-bold text-[var(--dnr-fg)]">
                  DNR
                </span>
              )}
            </div>
          </div>
        ) : (
          <div className="text-sm font-semibold text-[var(--text-secondary)]">
            Belum ada pasien terkunci pada tab ini. Tekan Ctrl+K untuk memilih pasien.
          </div>
        )}
      </section>

      {conflictMessage ? (
        <div
          role="alertdialog"
          aria-modal="true"
          aria-labelledby="context-conflict-title"
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
        >
          <div className="w-full max-w-lg rounded border border-[var(--sev-critical-border)] bg-[var(--bg-surface)] p-5 text-[var(--text-primary)]">
            <h2
              id="context-conflict-title"
              className="text-base font-bold text-[var(--sev-critical-fg)]"
            >
              Konteks Pasien Tidak Cocok (HTTP 409)
            </h2>
            <p className="mt-2 text-sm text-[var(--text-primary)]">{conflictMessage}</p>
            <p className="mt-2 text-xs text-[var(--text-secondary)]">
              Catatan draf Anda di layar tetap dipertahankan untuk disalin atau ditinjau ulang setelah sinkronisasi tab.
            </p>
            <div className="mt-4 flex justify-end gap-2">
              {onDismissConflict && (
                <button
                  type="button"
                  onClick={onDismissConflict}
                  className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-1.5 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                >
                  Tinjau Draf
                </button>
              )}
              {onReloadContext && (
                <button
                  type="button"
                  onClick={onReloadContext}
                  className="rounded bg-[var(--accent-primary)] px-3 py-1.5 text-xs font-semibold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                >
                  Muat Ulang Konteks Tab
                </button>
              )}
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

import type { ReactNode } from 'react';
import { assertAllowedOfflineAction } from '../offline/legalGuard';

export interface ClinicalWorkspaceShellProps {
  leftRail: ReactNode;
  centerWork: ReactNode;
  rightOrderCart: ReactNode;
  evidencePanel?: ReactNode;
  isOffline: boolean;
  onSaveDraft?: () => void;
  onSignTte?: () => void;
}

/**
 * Fixed 3-column clinical workspace (25% / 50% / 25%) with dedicated slots
 * for offline status and Tier-3 evidence chips to eliminate layout shifts.
 */
export function ClinicalWorkspaceShell({
  leftRail,
  centerWork,
  rightOrderCart,
  evidencePanel,
  isOffline,
  onSaveDraft,
  onSignTte,
}: ClinicalWorkspaceShellProps) {
  const handleSignClick = () => {
    assertAllowedOfflineAction('SIGN_TTE', !isOffline);
    onSignTte?.();
  };

  return (
    <div className="flex flex-col bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      {/* Dedicated fixed-height slot prevents vertical jump when network state flips */}
      <div
        data-slot="offline-banner"
        className={`flex min-h-8 items-center justify-between border-b border-[var(--border-hairline)] px-4 text-xs font-semibold ${
          isOffline
            ? 'bg-[var(--sev-urgent-bg)] text-[var(--sev-urgent-fg)]'
            : 'bg-[var(--bg-rail)] text-[var(--text-secondary)]'
        }`}
      >
        <span>
          {isOffline
            ? 'Mode Offline IGD Aktif — Hanya draf triase/TTV terenkripsi OPFS yang diizinkan; finalisasi hukum dinonaktifkan.'
            : 'Sinkronisasi Server Aktif — Koneksi RME Terenkripsi'}
        </span>
        <span className="clinical-num">
          {isOffline ? 'OFFLINE' : 'ONLINE'}
        </span>
      </div>

      <div
        data-testid="clinical-three-column-grid"
        className="grid grid-cols-1 divide-y divide-[var(--border-hairline)] lg:grid-cols-[25%_50%_25%] lg:divide-x lg:divide-y-0"
      >
        <aside
          aria-label="Ringkasan Pasien dan Tren Klinis"
          className="min-w-0 bg-[var(--bg-rail)] p-4 text-sm"
        >
          {leftRail}
        </aside>

        <section
          aria-label="Ruang Kerja Dokumentasi Klinis"
          className="flex min-w-0 flex-col justify-between bg-[var(--bg-surface)] p-4 text-sm"
        >
          <div className="min-h-[320px]">{centerWork}</div>

          <div
            data-slot="center-action-bar"
            className="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-[var(--border-hairline)] pt-3"
          >
            <span className="text-xs text-[var(--text-secondary)]">
              Pintasan: Alt+S simpan draf | Ctrl+Enter fokus tanda tangan
            </span>
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={onSaveDraft}
                className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-2 text-sm font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
              >
                Simpan Draf (Alt+S)
              </button>
              <button
                type="button"
                disabled={isOffline}
                aria-disabled={isOffline}
                onClick={handleSignClick}
                className={`rounded px-4 py-2 text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                  isOffline
                    ? 'cursor-not-allowed border border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-muted)]'
                    : 'bg-[var(--accent-primary)] text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)]'
                }`}
              >
                Sign TTE / Tap NFC
              </button>
            </div>
          </div>
        </section>

        <aside
          aria-label="Order Cart dan Fakta Klinis"
          className="flex min-w-0 flex-col gap-3 bg-[var(--bg-rail)] p-4 text-sm"
        >
          <div className="min-h-[160px] rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-3">
            {rightOrderCart}
          </div>

          {/* Dedicated reserved slot guarantees evidence updates never shift action buttons */}
          <div data-slot="evidence-chips-slot" className="min-h-[220px]">
            {evidencePanel ?? null}
          </div>
        </aside>
      </div>
    </div>
  );
}

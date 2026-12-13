import { useState } from 'react';

export interface EvidenceChipItem {
  id: string;
  sourceTitle: string;
  metricSummary: string;
  status: 'PENDING' | 'ACCEPTED' | 'DISMISSED' | 'DEFERRED';
}

export interface ClinicalEvidenceChipsProps {
  chips: EvidenceChipItem[];
  onAccept: (id: string) => void;
  onDismissNotClinical: (id: string, reason: string) => void;
  onDefer: (id: string) => void;
}

/**
 * Tier-3 passive non-blocking clinical evidence prompts anchored to primary RME facts.
 * Strictly neutral clinical workflow without financial prompts or leading directives.
 */
export function ClinicalEvidenceChips({
  chips,
  onAccept,
  onDismissNotClinical,
  onDefer,
}: ClinicalEvidenceChipsProps) {
  const [dismissTargetId, setDismissTargetId] = useState<string | null>(null);
  const [reasonText, setReasonText] = useState('');

  const pendingChips = chips.filter((chip) => chip.status === 'PENDING');

  const handleConfirmDismiss = (id: string) => {
    const cleanReason = reasonText.trim() || 'Pertimbangan klinis DPJP';
    onDismissNotClinical(id, cleanReason);
    setDismissTargetId(null);
    setReasonText('');
  };

  return (
    <section
      aria-label="Fakta Klinis Tertaut"
      className="flex h-[220px] flex-col rounded border border-[var(--sev-info-border)] bg-[var(--bg-surface)] p-3"
    >
      <div className="flex items-center justify-between border-b border-[var(--border-hairline)] pb-1.5">
        <h3 className="text-xs font-bold uppercase tracking-wide text-[var(--sev-info-fg)]">
          Fakta Klinis Tertaut (Sumber Primer RME)
        </h3>
        <span className="clinical-num rounded bg-[var(--sev-info-bg)] px-1.5 py-0.5 text-xs font-semibold text-[var(--sev-info-fg)]">
          {pendingChips.length} aktif
        </span>
      </div>

      <div className="mt-2 flex-1 space-y-2 overflow-y-auto pr-1">
        {pendingChips.length === 0 ? (
          <p className="text-sm text-[var(--text-secondary)]">
            Tidak ada temuan objektif baru yang menunggu peninjauan klinis.
          </p>
        ) : (
          pendingChips.map((chip) => {
            const isConfirmingDismiss = dismissTargetId === chip.id;
            return (
              <article
                key={chip.id}
                className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] p-2.5"
              >
                <div className="text-sm font-semibold text-[var(--text-primary)]">
                  {chip.sourceTitle}
                </div>
                <div className="clinical-num mt-0.5 text-xs text-[var(--text-secondary)]">
                  {chip.metricSummary}
                </div>

                {isConfirmingDismiss ? (
                  <div className="mt-2 space-y-1.5 border-t border-[var(--border-hairline)] pt-2">
                    <label
                      htmlFor={`dismiss-reason-${chip.id}`}
                      className="block text-xs font-semibold text-[var(--text-primary)]"
                    >
                      Alasan klinis singkat
                    </label>
                    <input
                      id={`dismiss-reason-${chip.id}`}
                      type="text"
                      value={reasonText}
                      onChange={(e) => setReasonText(e.target.value)}
                      placeholder="Contoh: Hipoksemia transien pasca-suction"
                      className="w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2 py-1 text-xs text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                    />
                    <div className="flex gap-1.5">
                      <button
                        type="button"
                        onClick={() => handleConfirmDismiss(chip.id)}
                        className="rounded bg-[var(--accent-primary)] px-2.5 py-1 text-xs font-semibold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                      >
                        Konfirmasi Abaikan
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setDismissTargetId(null);
                          setReasonText('');
                        }}
                        className="rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2.5 py-1 text-xs font-semibold text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                      >
                        Batal
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="mt-2 flex flex-wrap gap-1.5">
                    <button
                      type="button"
                      onClick={() => onAccept(chip.id)}
                      className="rounded bg-[var(--accent-primary)] px-2 py-1 text-xs font-semibold text-[var(--text-on-accent)] hover:bg-[var(--accent-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                    >
                      + Tambah ke Diagnosis
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setDismissTargetId(chip.id);
                        setReasonText('');
                      }}
                      className="rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                    >
                      Bukan Diag. Klinis
                    </button>
                    <button
                      type="button"
                      onClick={() => onDefer(chip.id)}
                      className="rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-2 py-1 text-xs font-semibold text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
                    >
                      Nanti
                    </button>
                  </div>
                )}
              </article>
            );
          })
        )}
      </div>
    </section>
  );
}

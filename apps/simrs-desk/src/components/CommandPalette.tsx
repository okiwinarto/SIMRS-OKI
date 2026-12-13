import { useCallback, useEffect, useMemo, useState } from 'react';

export type ClinicalTabId = 'soap' | 'eresep' | 'lab' | 'pacs' | 'pulmo' | 'resume';

export interface ClinicalTabDef {
  id: ClinicalTabId;
  shortcutDigit: '1' | '2' | '3' | '4' | '5' | '6';
  label: string;
}

export const CLINICAL_TABS: ReadonlyArray<ClinicalTabDef> = [
  { id: 'soap', shortcutDigit: '1', label: 'SOAP / CPPT' },
  { id: 'eresep', shortcutDigit: '2', label: 'e-Resep' },
  { id: 'lab', shortcutDigit: '3', label: 'Lab & Mikro' },
  { id: 'pacs', shortcutDigit: '4', label: 'PACS Viewer' },
  { id: 'pulmo', shortcutDigit: '5', label: 'Pulmonologi / Pagoda' },
  { id: 'resume', shortcutDigit: '6', label: 'Smart Resume' },
];

export interface CommandPaletteProps {
  activeTab: ClinicalTabId;
  onSelectTab: (tab: ClinicalTabId) => void;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
}

export function CommandPalette({
  activeTab,
  onSelectTab,
  open,
  onOpenChange,
}: CommandPaletteProps) {
  const [internalOpen, setInternalOpen] = useState(false);
  const [query, setQuery] = useState('');

  const isOpen = open ?? internalOpen;

  const setOpenState = useCallback(
    (next: boolean) => {
      if (onOpenChange) {
        onOpenChange(next);
      } else {
        setInternalOpen(next);
      }
    },
    [onOpenChange]
  );

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        setOpenState(!isOpen);
        return;
      }

      if (event.key === 'Escape' && isOpen) {
        event.preventDefault();
        setOpenState(false);
        return;
      }

      if (event.altKey && !event.ctrlKey && !event.metaKey) {
        const matched = CLINICAL_TABS.find((tab) => tab.shortcutDigit === event.key);
        if (matched) {
          event.preventDefault();
          onSelectTab(matched.id);
        }
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [isOpen, onSelectTab, setOpenState]);

  const filteredTabs = useMemo(() => {
    const needle = query.trim().toLowerCase();
    if (!needle) {
      return CLINICAL_TABS;
    }
    return CLINICAL_TABS.filter((tab) => tab.label.toLowerCase().includes(needle));
  }, [query]);

  if (!isOpen) {
    return null;
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Command Palette Klinis"
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/50 pt-20 p-4"
    >
      <div className="w-full max-w-xl rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-4 text-[var(--text-primary)]">
        <div className="flex items-center justify-between gap-2 border-b border-[var(--border-hairline)] pb-2">
          <span className="text-sm font-bold text-[var(--text-primary)]">
            Pencarian Cepat & Navigasi Klinis (Ctrl+K)
          </span>
          <button
            type="button"
            onClick={() => setOpenState(false)}
            className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2 py-0.5 text-xs font-semibold text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
          >
            Esc
          </button>
        </div>

        <input
          type="search"
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Cari pasien (NoRM / NIK), tab RME, atau kode SNOMED/ICD/KFA..."
          className="mt-3 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] px-3 py-2 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
        />

        <ul className="mt-3 space-y-1">
          {filteredTabs.map((tab) => {
            const selected = tab.id === activeTab;
            return (
              <li key={tab.id}>
                <button
                  type="button"
                  onClick={() => {
                    onSelectTab(tab.id);
                    setOpenState(false);
                  }}
                  className={`flex w-full items-center justify-between rounded px-3 py-2 text-left text-sm font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                    selected
                      ? 'bg-[var(--accent-soft)] text-[var(--accent-primary)] border border-[var(--accent-border)]'
                      : 'hover:bg-[var(--bg-hover)] text-[var(--text-primary)]'
                  }`}
                >
                  <span>{tab.label}</span>
                  <span className="clinical-num text-xs text-[var(--text-secondary)]">
                    Alt+{tab.shortcutDigit}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      </div>
    </div>
  );
}

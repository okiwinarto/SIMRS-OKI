import { fireEvent, render, screen } from '@testing-library/react';
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import {
  ClinicalEvidenceChips,
  type EvidenceChipItem,
} from './ClinicalEvidenceChips';
import { ClinicalWorkspaceShell } from './ClinicalWorkspaceShell';

const FORBIDDEN_FINANCIAL_REGEX = /(\bRp\b|tarif|ina-?cbg|idrg|naik\s*kelas|klaim)/i;

const INITIAL_CHIPS: EvidenceChipItem[] = [
  {
    id: 'chip-agd-1',
    sourceTitle: 'AGD (12/12 08:15) + O2 HFNC',
    metricSummary: 'PaO2 54.2 mmHg | PaCO2 52.0 mmHg | pH 7.29',
    status: 'PENDING',
  },
  {
    id: 'chip-vent-2',
    sourceTitle: 'Ventilator Invasif ICU Flowsheet',
    metricSummary: 'Durasi kontinu berjalan: 98 jam 15 mnt (log prosedur terlampir)',
    status: 'PENDING',
  },
];

describe('ClinicalWorkspaceShell 3-column fixed-slot layout & Offline guard', () => {
  it('renders dedicated 3 columns (25%/50%/25%) with isolated fixed slots and zero layout shift', () => {
    const { container } = render(
      <ClinicalWorkspaceShell
        leftRail={<div>Problem List &amp; Tren TTV</div>}
        centerWork={<div>Catatan SOAP &amp; CPPT</div>}
        rightOrderCart={<div>Keranjang Order Obat LASA</div>}
        evidencePanel={
          <ClinicalEvidenceChips
            chips={INITIAL_CHIPS}
            onAccept={vi.fn()}
            onDismissNotClinical={vi.fn()}
            onDefer={vi.fn()}
          />
        }
        isOffline={false}
        onSaveDraft={vi.fn()}
        onSignTte={vi.fn()}
      />
    );

    const grid = container.querySelector('[data-testid="clinical-three-column-grid"]');
    expect(grid?.className).toContain('lg:grid-cols-[25%_50%_25%]');

    expect(container.querySelector('[data-slot="offline-banner"]')).toBeInTheDocument();
    expect(container.querySelector('[data-slot="evidence-chips-slot"]')).toBeInTheDocument();
    expect(container.querySelector('[data-slot="center-action-bar"]')).toBeInTheDocument();

    expect(container.textContent ?? '').not.toMatch(FORBIDDEN_FINANCIAL_REGEX);
  });

  it('disables SIGN_TTE action button when workstation is offline', () => {
    const { rerender } = render(
      <ClinicalWorkspaceShell
        leftRail={<div>Left</div>}
        centerWork={<div>Center</div>}
        rightOrderCart={<div>Right</div>}
        isOffline={false}
        onSaveDraft={vi.fn()}
        onSignTte={vi.fn()}
      />
    );

    const signBtn = screen.getByRole('button', { name: /Sign TTE/i });
    expect(signBtn).toBeEnabled();

    rerender(
      <ClinicalWorkspaceShell
        leftRail={<div>Left</div>}
        centerWork={<div>Center</div>}
        rightOrderCart={<div>Right</div>}
        isOffline={true}
        onSaveDraft={vi.fn()}
        onSignTte={vi.fn()}
      />
    );

    expect(screen.getByRole('button', { name: /Sign TTE/i })).toBeDisabled();
    expect(screen.getByText(/Mode Offline IGD/i)).toBeInTheDocument();
  });
});

describe('ClinicalEvidenceChips neutral actions & Red Line #15 compliance', () => {
  it('renders 3 neutral buttons, supports short clinical dismissal reason, and contains zero financial terms', () => {
    function ChipsHarness() {
      const [chips, setChips] = useState<EvidenceChipItem[]>(INITIAL_CHIPS);
      return (
        <ClinicalEvidenceChips
          chips={chips}
          onAccept={(id) =>
            setChips((prev) =>
              prev.map((c) => (c.id === id ? { ...c, status: 'ACCEPTED' } : c))
            )
          }
          onDismissNotClinical={(id) =>
            setChips((prev) =>
              prev.map((c) => (c.id === id ? { ...c, status: 'DISMISSED' } : c))
            )
          }
          onDefer={(id) =>
            setChips((prev) =>
              prev.map((c) => (c.id === id ? { ...c, status: 'DEFERRED' } : c))
            )
          }
        />
      );
    }

    const { container } = render(<ChipsHarness />);

    expect(screen.getAllByRole('button', { name: '+ Tambah ke Diagnosis' })).toHaveLength(2);
    expect(screen.getAllByRole('button', { name: 'Bukan Diag. Klinis' })).toHaveLength(2);
    expect(screen.getAllByRole('button', { name: 'Nanti' })).toHaveLength(2);
    expect(container.textContent ?? '').not.toMatch(FORBIDDEN_FINANCIAL_REGEX);

    const dismissButtons = screen.getAllByRole('button', { name: 'Bukan Diag. Klinis' });
    fireEvent.click(dismissButtons[0]!);

    const reasonInput = screen.getByLabelText(/Alasan klinis singkat/i);
    fireEvent.change(reasonInput, { target: { value: 'Hipoksemia transien pasca-suction' } });
    fireEvent.click(screen.getByRole('button', { name: 'Konfirmasi Abaikan' }));

    expect(screen.queryByText(/AGD \(12\/12 08:15\)/)).not.toBeInTheDocument();
    expect(screen.getByText(/Ventilator Invasif ICU Flowsheet/)).toBeInTheDocument();
    expect(container.textContent ?? '').not.toMatch(FORBIDDEN_FINANCIAL_REGEX);
  });
});

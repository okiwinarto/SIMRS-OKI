import { fireEvent, render, screen } from '@testing-library/react';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import {
  bindTabPatientContext,
  clearTabPatientContext,
  readTabPatientContext,
  type ActivePatientContext,
} from './patientContextStore';
import {
  createClinicalHttpClient,
  PatientContextConflictError,
} from '../api/httpClient';
import { PatientContextBannerLock } from '../components/PatientContextBannerLock';
import { CommandPalette, type ClinicalTabId } from '../components/CommandPalette';

const SAMPLE_PATIENT: ActivePatientContext = {
  patientId: '01950000-0000-7000-8000-000000000101',
  encounterId: '01950000-0000-7000-8000-000000000201',
  noRm: '00-45-19-82',
  fullName: 'Ny. Siti Aminah',
  birthDate: '1978-08-14',
  ageLabel: '48 Thn 3 Bln',
  payerLabel: 'JKN Kls 1',
  roomLabel: 'Isolasi-02',
  allergies: ['PENISILIN (Anafilaksis)'],
  isTbRoAirborne: true,
  fallRiskHigh: true,
  isDnr: true,
  contextNonce: 'nonce-tab-1',
};

beforeEach(() => {
  window.sessionStorage.clear();
  window.localStorage.clear();
});

describe('sessionStorage tab patient isolation & HTTP 409 guard', () => {
  it('stores context strictly in sessionStorage and leaves localStorage clean', () => {
    bindTabPatientContext(SAMPLE_PATIENT);

    expect(window.sessionStorage.length).toBe(1);
    expect(window.localStorage.length).toBe(0);
    expect(readTabPatientContext()?.patientId).toBe(SAMPLE_PATIENT.patientId);

    clearTabPatientContext();
    expect(readTabPatientContext()).toBeNull();
  });

  it('injects X-Context-Patient-Id, X-Context-Encounter-Id, and Idempotency-Key headers', async () => {
    bindTabPatientContext(SAMPLE_PATIENT);

    const mockFetch = vi.fn<typeof fetch>(async () => {
      return new Response(JSON.stringify({ ok: true }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      });
    });

    const client = createClinicalHttpClient(mockFetch);
    await client.postJson('/api/v1/clinical/cppt', { subjective: 'Sesak berkurang' }, 'idem-key-123');

    expect(mockFetch).toHaveBeenCalledTimes(1);
    const [, init] = mockFetch.mock.calls[0]!;
    const headers = new Headers(init?.headers);
    expect(headers.get('X-Context-Patient-Id')).toBe(SAMPLE_PATIENT.patientId);
    expect(headers.get('X-Context-Encounter-Id')).toBe(SAMPLE_PATIENT.encounterId);
    expect(headers.get('Idempotency-Key')).toBe('idem-key-123');
  });

  it('throws PatientContextConflictError on HTTP 409 without losing draft text in UI', async () => {
    bindTabPatientContext(SAMPLE_PATIENT);

    const mockFetch409 = vi.fn<typeof fetch>(async () => {
      return new Response(
        JSON.stringify({
          title: 'Context Mismatch',
          status: 409,
          detail: 'Konteks pasien pada tab ini berbeda dengan sesi aktif terbaru.',
        }),
        { status: 409, headers: { 'Content-Type': 'application/problem+json' } }
      );
    });

    function DraftHarness() {
      const [draft, setDraft] = useState('Pasien masih takipnea RR 28x/mnt');
      const [conflict, setConflict] = useState<string | null>(null);
      const client = createClinicalHttpClient(mockFetch409);

      const handleSubmit = async () => {
        try {
          await client.postJson('/api/v1/clinical/cppt', { text: draft });
        } catch (err) {
          if (err instanceof PatientContextConflictError) {
            setConflict(err.message);
          }
        }
      };

      return (
        <div>
          <PatientContextBannerLock
            context={SAMPLE_PATIENT}
            conflictMessage={conflict}
            onDismissConflict={() => setConflict(null)}
          />
          <textarea
            aria-label="Catatan SOAP"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
          />
          <button type="button" onClick={handleSubmit}>
            Simpan CPPT
          </button>
        </div>
      );
    }

    render(<DraftHarness />);
    fireEvent.click(screen.getByRole('button', { name: 'Simpan CPPT' }));

    const dialog = await screen.findByRole('alertdialog');
    expect(dialog).toHaveTextContent('Konteks pasien pada tab ini berbeda');
    expect(screen.getByLabelText('Catatan SOAP')).toHaveValue('Pasien masih takipnea RR 28x/mnt');
  });
});

describe('PatientContextBannerLock & CommandPalette shortcuts', () => {
  it('renders >= 2 SKP 1 identifiers and safety badges (allergy, TB-RO airborne, fall risk, DNR)', () => {
    render(<PatientContextBannerLock context={SAMPLE_PATIENT} />);

    expect(screen.getByText(/Ny\. Siti Aminah/)).toBeInTheDocument();
    expect(screen.getByText(/00-45-19-82/)).toBeInTheDocument();
    expect(screen.getByText(/1978-08-14/)).toBeInTheDocument();
    expect(screen.getByText(/ALERGI: PENISILIN/i)).toBeInTheDocument();
    expect(screen.getByText(/AIRBORNE TB-RO/i)).toBeInTheDocument();
    expect(screen.getByText(/RISIKO JATUH/i)).toBeInTheDocument();
    expect(screen.getByText(/DNR/i)).toBeInTheDocument();
  });

  it('opens CommandPalette on Ctrl+K and switches to e-Resep on Alt+2', () => {
    function NavHarness() {
      const [activeTab, setActiveTab] = useState<ClinicalTabId>('soap');
      return (
        <div>
          <span data-testid="active-tab">{activeTab}</span>
          <CommandPalette activeTab={activeTab} onSelectTab={setActiveTab} />
        </div>
      );
    }

    render(<NavHarness />);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();

    fireEvent.keyDown(window, { key: 'k', ctrlKey: true });
    expect(screen.getByRole('dialog')).toBeInTheDocument();
    expect(screen.getByPlaceholderText(/Cari pasien/i)).toBeInTheDocument();

    fireEvent.keyDown(window, { key: '2', altKey: true });
    expect(screen.getByTestId('active-tab')).toHaveTextContent('eresep');
  });
});

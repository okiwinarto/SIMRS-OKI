import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { formatTallManSegments } from '@simrs/design-tokens';
import { useEffect, useState } from 'react';
import {
  CLINICAL_TABS,
  CommandPalette,
  type ClinicalTabId,
} from './components/CommandPalette';
import {
  ClinicalEvidenceChips,
  type EvidenceChipItem,
} from './components/ClinicalEvidenceChips';
import { ClinicalWorkspaceShell } from './components/ClinicalWorkspaceShell';
import { EnvironmentRibbon } from './components/EnvironmentRibbon';
import { PatientContextBannerLock } from './components/PatientContextBannerLock';
import {
  bindTabPatientContext,
  type ActivePatientContext,
} from './context/patientContextStore';
import { formatDisplayNoRM } from './features/front-office/damm';
import { FrontOfficeWorkspace } from './features/front-office/FrontOfficeWorkspace';
import { ThemeProvider, useClinicalTheme } from './theme/ThemeProvider';

const queryClient = new QueryClient();

const DEMO_SYNTHETIC_PATIENT: ActivePatientContext = {
  patientId: '01950000-0000-7000-8000-000000000101',
  encounterId: '01950000-0000-7000-8000-000000000201',
  noRm: '00-45-19-82',
  fullName: 'Ny. Siti Aminah (Data Sintetis Dev)',
  birthDate: '1978-08-14',
  ageLabel: '48 Thn 3 Bln',
  payerLabel: 'JKN Kls 1',
  roomLabel: 'Isolasi-02',
  allergies: ['PENISILIN (Anafilaksis)'],
  isTbRoAirborne: true,
  fallRiskHigh: true,
  isDnr: false,
  contextNonce: 'dev-tab-session-1',
};

const INITIAL_EVIDENCE_CHIPS: EvidenceChipItem[] = [
  {
    id: 'chip-agd-demo',
    sourceTitle: 'AGD (12/12 08:15) + O2 HFNC',
    metricSummary: 'PaO2: 54.2 mmHg | PaCO2: 52.0 mmHg | pH: 7.29',
    status: 'PENDING',
  },
  {
    id: 'chip-vent-demo',
    sourceTitle: 'Ventilator Invasif ICU Flowsheet',
    metricSummary: 'Durasi Kontinu Berjalan: 98 jam 15 mnt',
    status: 'PENDING',
  },
];

const SAMPLE_LASA_ORDERS = ['DOPamine 5 mcg/kgBB/mnt', 'cefTRIAXone 2 g IV'];

function LasaDrugName({ label }: { label: string }) {
  const [drugWord = label, ...rest] = label.split(' ');
  const segments = formatTallManSegments(drugWord);
  return (
    <span className="text-sm text-[var(--text-primary)]">
      {segments.map((seg, idx) =>
        seg.emphasize ? (
          <span key={`${seg.text}-${idx}`} className="lasa-tallman">
            {seg.text}
          </span>
        ) : (
          <span key={`${seg.text}-${idx}`}>{seg.text}</span>
        )
      )}
      {rest.length > 0 ? (
        <span className="clinical-num ml-1 text-xs text-[var(--text-secondary)]">
          {rest.join(' ')}
        </span>
      ) : null}
    </span>
  );
}

function ClinicalDeskWorkspace() {
  const { mode, toggleTheme } = useClinicalTheme();
  const [workspaceMode, setWorkspaceMode] = useState<'clinical' | 'front-office'>('clinical');
  const [tabPatient, setTabPatient] = useState<ActivePatientContext>(DEMO_SYNTHETIC_PATIENT);
  const [activeTab, setActiveTab] = useState<ClinicalTabId>('soap');
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [isOffline, setIsOffline] = useState(false);
  const [soapDraft, setSoapDraft] = useState(
    'S: Sesak napas berkurang dengan HFNC.\nO: RR 26x/mnt, SpO2 94%.'
  );
  const [chips, setChips] = useState<EvidenceChipItem[]>(INITIAL_EVIDENCE_CHIPS);
  const [statusNotice, setStatusNotice] = useState<string | null>(null);

  useEffect(() => {
    bindTabPatientContext(tabPatient);
  }, [tabPatient]);

  const activeTabLabel =
    CLINICAL_TABS.find((t) => t.id === activeTab)?.label ?? 'SOAP / CPPT';

  return (
    <div className="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      <EnvironmentRibbon />
      <header className="flex h-12 items-center justify-between border-b border-[var(--border-hairline)] bg-[var(--bg-surface)] px-4">
        <div className="flex items-center gap-3">
          <span className="text-sm font-bold tracking-tight text-[var(--text-primary)]">
            SIMRS UOBK RSD Sidawangi
          </span>
          <nav aria-label="Pemilih Workspace Utama" className="flex items-center gap-1">
            <button
              type="button"
              onClick={() => setWorkspaceMode('clinical')}
              className={`rounded border px-2.5 py-1 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                workspaceMode === 'clinical'
                  ? 'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
              }`}
            >
              RME Klinis
            </button>
            <button
              type="button"
              onClick={() => setWorkspaceMode('front-office')}
              className={`rounded border px-2.5 py-1 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                workspaceMode === 'front-office'
                  ? 'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
              }`}
            >
              Front-Office, Antrol &amp; KRIS
            </button>
          </nav>
          {workspaceMode === 'clinical' ? (
            <button
              type="button"
              onClick={() => setPaletteOpen(true)}
              className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2.5 py-1 text-xs font-semibold text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
            >
              Pencarian Cepat (Ctrl+K)
            </button>
          ) : null}
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setIsOffline((prev) => !prev)}
            className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2.5 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
          >
            Simulasi Jaringan: {isOffline ? 'Offline' : 'Online'}
          </button>
          <button
            type="button"
            onClick={toggleTheme}
            className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
          >
            Mode: {mode === 'daylight' ? 'Daylight' : 'Night-Shift'} (Alt+N)
          </button>
        </div>
      </header>

      <PatientContextBannerLock context={tabPatient} />

      {workspaceMode === 'front-office' ? (
        <FrontOfficeWorkspace
          onActivePatientChange={(selected) =>
            setTabPatient({
              patientId: selected.patient_id,
              encounterId: 'front-office-pending',
              noRm: selected.display_no_rm || formatDisplayNoRM(selected.no_rm),
              fullName: selected.full_name,
              birthDate: selected.birth_date.slice(0, 10),
              ageLabel: '',
              payerLabel: selected.is_mr_x ? 'IGD Tanpa Identitas' : 'Registrasi Aktif',
              roomLabel: selected.airborne_precaution ? 'Zona Pagoda (Airborne)' : 'Front-Office',
              allergies: selected.confirmed_allergies,
              isTbRoAirborne: selected.airborne_precaution || selected.tb_ro_active,
              fallRiskHigh: selected.fall_risk_high,
              isDnr: selected.is_dnr,
              contextNonce: globalThis.crypto.randomUUID(),
            })
          }
        />
      ) : (
        <>
          <CommandPalette
            activeTab={activeTab}
            onSelectTab={setActiveTab}
            open={paletteOpen}
            onOpenChange={setPaletteOpen}
          />

          <ClinicalWorkspaceShell
            isOffline={isOffline}
            onSaveDraft={() => setStatusNotice('Draf klinis tersimpan lokal & siap sinkron.')}
            onSignTte={() => setStatusNotice('Siap memverifikasi tanda tangan TTE BSrE / NFC.')}
        leftRail={
          <div className="space-y-3">
            <h2 className="text-sm font-bold text-[var(--text-primary)]">
              Problem List &amp; Tren TTV
            </h2>
            <ul className="space-y-1 text-sm text-[var(--text-primary)]">
              <li>1. TB Paru Resistan Obat (BPaLM Hari ke-42)</li>
              <li>2. Gagal Napas Hipoksemik</li>
            </ul>
            <div className="rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] p-2.5">
              <div className="text-xs font-semibold text-[var(--text-secondary)]">
                Vital &amp; AGD Terbaru
              </div>
              <div className="clinical-num mt-1 text-sm text-[var(--text-primary)]">
                PaO2 54.2 | PaCO2 52.0 | pH 7.29 | QTcF 488 ms
              </div>
            </div>
          </div>
        }
        centerWork={
          <div className="space-y-3">
            <nav aria-label="Tab Modul RME" className="flex flex-wrap gap-1.5 border-b border-[var(--border-hairline)] pb-2">
              {CLINICAL_TABS.map((tab) => (
                <button
                  key={tab.id}
                  type="button"
                  onClick={() => setActiveTab(tab.id)}
                  className={`rounded px-2.5 py-1 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                    tab.id === activeTab
                      ? 'bg-[var(--accent-soft)] text-[var(--accent-primary)] border border-[var(--accent-border)]'
                      : 'border border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </nav>

            <div>
              <label
                htmlFor="soap-editor"
                className="block text-sm font-bold text-[var(--text-primary)]"
              >
                {activeTabLabel}
              </label>
              <textarea
                id="soap-editor"
                rows={8}
                value={soapDraft}
                onChange={(e) => setSoapDraft(e.target.value)}
                className="mt-2 w-full rounded border border-[var(--border-hairline)] bg-[var(--bg-canvas)] p-3 text-sm leading-relaxed text-[var(--text-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
              />
            </div>

            {statusNotice ? (
              <p className="rounded border border-[var(--sev-safe-border)] bg-[var(--sev-safe-bg)] px-3 py-1.5 text-xs font-semibold text-[var(--sev-safe-fg)]">
                {statusNotice}
              </p>
            ) : null}
          </div>
        }
        rightOrderCart={
          <div className="space-y-2">
            <h2 className="text-xs font-bold uppercase tracking-wide text-[var(--text-primary)]">
              Order Cart &amp; Pengaman LASA
            </h2>
            <ul className="space-y-1.5">
              {SAMPLE_LASA_ORDERS.map((order) => (
                <li
                  key={order}
                  className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-2.5 py-1.5"
                >
                  <LasaDrugName label={order} />
                </li>
              ))}
            </ul>
          </div>
        }
        evidencePanel={
          <ClinicalEvidenceChips
            chips={chips}
            onAccept={(id) => {
              const target = chips.find((c) => c.id === id);
              setChips((prev) =>
                prev.map((c) => (c.id === id ? { ...c, status: 'ACCEPTED' } : c))
              );
              if (target) {
                setStatusNotice(`Fakta "${target.sourceTitle}" ditautkan ke daftar kerja.`);
              }
            }}
            onDismissNotClinical={(id, reason) => {
              setChips((prev) =>
                prev.map((c) => (c.id === id ? { ...c, status: 'DISMISSED' } : c))
              );
              setStatusNotice(`Catatan klinis dicatat: ${reason}`);
            }}
            onDefer={(id) =>
              setChips((prev) =>
                prev.map((c) => (c.id === id ? { ...c, status: 'DEFERRED' } : c))
              )
            }
          />
        }
          />
        </>
      )}
    </div>
  );
}

export function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <ClinicalDeskWorkspace />
      </ThemeProvider>
    </QueryClientProvider>
  );
}

export default App;

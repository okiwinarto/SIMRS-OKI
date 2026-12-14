import { useMemo, useState } from 'react';
import { AntrolQueueBoard } from './AntrolQueueBoard';
import { BedKrisAllocationBoard } from './BedKrisAllocationBoard';
import { EmpiSearchAndRegistration } from './EmpiSearchAndRegistration';
import { createFrontOfficeApi, type FrontOfficeApi } from './frontOfficeApi';
import type {
  BedInventoryItem,
  CoughScreeningInput,
  KRISDashboard,
  PatientRecord,
} from './types';

export type FrontOfficeSectionTab = 'empi' | 'antrol' | 'beds';

export const DEFAULT_KRIS_DASHBOARD: KRISDashboard = {
  facility_id: '01950000-0000-7000-8000-000000000001',
  total_standard_rooms: 2,
  compliant_standard_rooms: 1,
  total_exempt_rooms: 2,
  overall_standard_readiness_pct: 50,
  wards: [
    {
      ward_code: 'MELATI-KRIS',
      standard_rooms: 2,
      compliant_rooms: 1,
      exempt_rooms: 0,
      standard_beds_total: 6,
      exempt_beds_total: 0,
      readiness_percentage: 50,
    },
    {
      ward_code: 'PAGODA-TBRO',
      standard_rooms: 0,
      compliant_rooms: 0,
      exempt_rooms: 1,
      standard_beds_total: 0,
      exempt_beds_total: 1,
      readiness_percentage: 0,
    },
    {
      ward_code: 'ICU-PARU',
      standard_rooms: 0,
      compliant_rooms: 0,
      exempt_rooms: 1,
      standard_beds_total: 0,
      exempt_beds_total: 2,
      readiness_percentage: 0,
    },
  ],
  rooms: [
    {
      room_id: '01950000-0000-7000-8000-000000004001',
      ward_code: 'MELATI-KRIS',
      room_code: 'M-101',
      max_beds: 4,
      compliant_count: 12,
      total_criteria: 12,
      fully_compliant: true,
      non_compliant_criteria: [],
      is_kris_exempt: false,
      is_neg_pressure_iso: false,
      cohort_policy: 'GENERAL',
    },
    {
      room_id: '01950000-0000-7000-8000-000000004002',
      ward_code: 'MELATI-KRIS',
      room_code: 'M-102',
      max_beds: 2,
      compliant_count: 11,
      total_criteria: 12,
      fully_compliant: false,
      non_compliant_criteria: ['o2_outlet'],
      is_kris_exempt: false,
      is_neg_pressure_iso: false,
      cohort_policy: 'GENERAL',
    },
    {
      room_id: '01950000-0000-7000-8000-000000004003',
      ward_code: 'PAGODA-TBRO',
      room_code: 'ISO-01',
      max_beds: 1,
      compliant_count: 12,
      total_criteria: 12,
      fully_compliant: false,
      non_compliant_criteria: [],
      is_kris_exempt: true,
      kris_exempt_reason: 'NEG_PRESSURE_ISOLATION',
      is_neg_pressure_iso: true,
      neg_pressure_pa: -8.5,
      cohort_policy: 'TB_RO_COHORT',
    },
    {
      room_id: '01950000-0000-7000-8000-000000004004',
      ward_code: 'ICU-PARU',
      room_code: 'ICU-01',
      max_beds: 2,
      compliant_count: 12,
      total_criteria: 12,
      fully_compliant: false,
      non_compliant_criteria: [],
      is_kris_exempt: true,
      kris_exempt_reason: 'ICU',
      is_neg_pressure_iso: false,
      cohort_policy: 'GENERAL',
    },
  ],
};

export const DEFAULT_BED_INVENTORY: BedInventoryItem[] = [
  {
    bed_id: '01950000-0000-7000-8000-000000005001',
    room_id: '01950000-0000-7000-8000-000000004003',
    ward_code: 'PAGODA-TBRO',
    room_code: 'ISO-01',
    bed_code: 'ISO-01-A',
    status: 'AVAILABLE',
    cohort_policy: 'TB_RO_COHORT',
    is_neg_pressure_iso: true,
    neg_pressure_pa: -8.5,
  },
  {
    bed_id: '01950000-0000-7000-8000-000000005002',
    room_id: '01950000-0000-7000-8000-000000004001',
    ward_code: 'MELATI-KRIS',
    room_code: 'M-101',
    bed_code: 'M-101-A',
    status: 'OCCUPIED',
    cohort_policy: 'GENERAL',
    is_neg_pressure_iso: false,
    active_sex_lock: 'P',
    active_age_group_lock: 'DEWASA',
  },
  {
    bed_id: '01950000-0000-7000-8000-000000005003',
    room_id: '01950000-0000-7000-8000-000000004001',
    ward_code: 'MELATI-KRIS',
    room_code: 'M-101',
    bed_code: 'M-101-B',
    status: 'AVAILABLE',
    cohort_policy: 'GENERAL',
    is_neg_pressure_iso: false,
    active_sex_lock: 'P',
    active_age_group_lock: 'DEWASA',
  },
  {
    bed_id: '01950000-0000-7000-8000-000000005004',
    room_id: '01950000-0000-7000-8000-000000004004',
    ward_code: 'ICU-PARU',
    room_code: 'ICU-01',
    bed_code: 'ICU-01-A',
    status: 'DECONTAMINATING_UVC',
    cohort_policy: 'GENERAL',
    is_neg_pressure_iso: false,
    decontamination_until: '2099-01-01T00:45:00Z',
  },
];

export const INITIAL_COUGH_SCREENING: CoughScreeningInput = {
  cough_ge_2weeks_or_hemoptysis: false,
  fever_night_sweats_weight_loss: false,
  tb_contact_or_oat_or_tbro_history: false,
  is_pediatric_or_immunocompromised_non_tb: false,
  is_elderly_non_tb: false,
};

export interface FrontOfficeWorkspaceProps {
  api?: FrontOfficeApi;
  initialTab?: FrontOfficeSectionTab;
  initialPatient?: PatientRecord | null;
  initialDashboard?: KRISDashboard;
  initialBeds?: BedInventoryItem[];
  onActivePatientChange?: (patient: PatientRecord) => void;
}

export function FrontOfficeWorkspace({
  api: injectedApi,
  initialTab = 'empi',
  initialPatient = null,
  initialDashboard = DEFAULT_KRIS_DASHBOARD,
  initialBeds = DEFAULT_BED_INVENTORY,
  onActivePatientChange,
}: FrontOfficeWorkspaceProps) {
  const api = useMemo(() => injectedApi ?? createFrontOfficeApi(), [injectedApi]);
  const [sectionTab, setSectionTab] = useState<FrontOfficeSectionTab>(initialTab);
  const [activePatient, setActivePatient] = useState<PatientRecord | null>(initialPatient);
  const [coughScreening, setCoughScreening] = useState<CoughScreeningInput>(
    INITIAL_COUGH_SCREENING
  );

  function handleSelectPatient(patient: PatientRecord) {
    setActivePatient(patient);
    onActivePatientChange?.(patient);
  }

  return (
    <main className="mx-auto max-w-[1600px] space-y-4 p-4">
      <div className="flex flex-wrap items-center justify-between gap-3 rounded border border-[var(--border-hairline)] bg-[var(--bg-surface)] px-4 py-3">
        <div>
          <h1 className="text-base font-bold text-[var(--text-primary)]">
            Front-Office, EMPI, Antrol Omnichannel &amp; Manajemen Bed KRIS
          </h1>
          <p className="text-xs text-[var(--text-secondary)]">
            {activePatient ? (
              <>
                Pasien Aktif: <strong>{activePatient.full_name}</strong> (
                <span className="clinical-num font-bold">{activePatient.display_no_rm}</span>)
              </>
            ) : (
              'Pilih atau daftarkan pasien untuk mengunci konteks Front-Office pada tab ini.'
            )}
          </p>
        </div>

        <nav aria-label="Tab Modul Front-Office" className="flex flex-wrap gap-1.5">
          {(
            [
              { id: 'empi', label: 'EMPI & Skrining Pintu Depan' },
              { id: 'antrol', label: 'Antrean Omnichannel & Antrol 1–7' },
              { id: 'beds', label: 'Bed KRIS 12 Kriteria & Consent' },
            ] as const
          ).map((tab) => (
            <button
              key={tab.id}
              type="button"
              onClick={() => setSectionTab(tab.id)}
              className={`rounded border px-3 py-1.5 text-xs font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)] ${
                sectionTab === tab.id
                  ? 'border-[var(--accent-border)] bg-[var(--accent-soft)] text-[var(--accent-primary)]'
                  : 'border-[var(--border-hairline)] bg-[var(--bg-rail)] text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
              }`}
            >
              {tab.label}
            </button>
          ))}
        </nav>
      </div>

      {sectionTab === 'empi' ? (
        <EmpiSearchAndRegistration
          api={api}
          activePatient={activePatient}
          coughScreening={coughScreening}
          onCoughScreeningChange={setCoughScreening}
          onSelectPatient={handleSelectPatient}
        />
      ) : null}

      {sectionTab === 'antrol' ? (
        <AntrolQueueBoard
          api={api}
          activePatient={activePatient}
          coughScreening={coughScreening}
        />
      ) : null}

      {sectionTab === 'beds' ? (
        <BedKrisAllocationBoard
          api={api}
          activePatient={activePatient}
          initialDashboard={initialDashboard}
          initialBeds={initialBeds}
        />
      ) : null}
    </main>
  );
}

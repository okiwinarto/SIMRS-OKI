import fs from 'node:fs';
import path from 'node:path';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { App } from '../../App';
import {
  bindTabPatientContext,
  readTabPatientContext,
} from '../../context/patientContextStore';
import { ThemeProvider } from '../../theme/ThemeProvider';
import {
  formatDisplayNoRM,
  formatNoRMFromSequence,
  normalizeNoRM,
  validateNoRM,
} from './damm';
import {
  createFrontOfficeApi,
  FrontOfficeConflictError,
  type FrontOfficeApi,
} from './frontOfficeApi';
import {
  DEFAULT_BED_INVENTORY,
  DEFAULT_KRIS_DASHBOARD,
  FrontOfficeWorkspace,
} from './FrontOfficeWorkspace';
import type { PatientRecord } from './types';

const FORBIDDEN_FINANCIAL_REGEX = /(\bRp\b|tarif|ina-?cbg|idrg|naik\s*kelas|klaim)/i;
const FORBIDDEN_AI_SLOP_REGEX = /[\u2728\u{1F680}\u{1F4A1}\u{1F389}]/u;

const SAMPLE_PATIENT: PatientRecord = {
  patient_id: '01950000-0000-7000-8000-000000000901',
  facility_id: '01950000-0000-7000-8000-000000000001',
  no_rm: formatNoRMFromSequence(45198) ?? '00451984',
  display_no_rm: formatDisplayNoRM(formatNoRMFromSequence(45198) ?? '00451984'),
  full_name: 'Tn. Bambang Wijaya',
  birth_date: '1976-04-22',
  sex: 'L',
  is_mr_x: false,
  is_unknown_identity: false,
  airborne_precaution: true,
  tb_ro_active: true,
  tb_bta_positif: false,
  confirmed_allergies: ['RIFAMPISIN'],
  fall_risk_high: false,
  is_dnr: false,
};

function createMockApi(overrides: Partial<FrontOfficeApi> = {}): FrontOfficeApi {
  return {
    matchPatient: vi.fn<FrontOfficeApi['matchPatient']>(async () => ({
      outcome: 'NO_MATCH',
      candidates: [],
    })),
    registerPatient: vi.fn<FrontOfficeApi['registerPatient']>(async () => SAMPLE_PATIENT),
    quickRegisterMrX: vi.fn<FrontOfficeApi['quickRegisterMrX']>(async () => ({
      ...SAMPLE_PATIENT,
      patient_id: '01950000-0000-7000-8000-000000000902',
      full_name: 'Mr. X IGD Darurat (00-00-09-99)',
      is_mr_x: true,
      is_unknown_identity: true,
    })),
    buildWristbandZpl: vi.fn<FrontOfficeApi['buildWristbandZpl']>(async () => ({
      zpl: '^XA^FDTest^FS^XZ',
      display_rm: SAMPLE_PATIENT.display_no_rm,
      risk_colors: ['MERAH:ALERGIC_CONFIRMED', 'AIRBORNE:TB_RO'],
    })),
    checkinAntrol: vi.fn<FrontOfficeApi['checkinAntrol']>(async (req) => ({
      booking_id: '01950000-0000-7000-8000-000000007001',
      encounter_id: '01950000-0000-7000-8000-000000007002',
      slot_id: req.slot_id,
      patient_id: req.patient_id,
      kode_booking: 'SDW-20270215-ABCD',
      channel: req.channel,
      queue_number: 3,
      waiting_zone: 'PAGODA_AIRBORNE_ZONE',
      airborne_precaution: true,
      has_prescription: req.has_prescription,
      last_task_id: 1,
      last_task_at: '2027-02-15T08:05:00+07:00',
      status: 'BOOKED',
      outbox_event_id: '01950000-0000-7000-8000-000000007003',
      screening: {
        airborne_precaution: true,
        waiting_zone: 'PAGODA_AIRBORNE_ZONE',
        print_mask_notice: true,
        show_warning_badge: true,
        instruction: 'Suspek Airborne/TB',
      },
    })),
    recordAntrolTask: vi.fn<FrontOfficeApi['recordAntrolTask']>(async (kode, taskId, ts) => ({
      booking_id: '01950000-0000-7000-8000-000000007001',
      kode_booking: kode,
      task_id: taskId,
      occurred_at: ts,
      status: taskId === 5 ? 'COMPLETED' : 'IN_SERVICE',
      outbox_event_id: '01950000-0000-7000-8000-000000007004',
    })),
    getKrisDashboard: vi.fn(async () => DEFAULT_KRIS_DASHBOARD),
    requestSurgeApproval: vi.fn<FrontOfficeApi['requestSurgeApproval']>(async (req) => ({
      approval_id: '01950000-0000-7000-8000-000000009901',
      facility_id: SAMPLE_PATIENT.facility_id,
      room_id: req.room_id,
      patient_id: req.patient_id,
      diagnosis_cohort: req.diagnosis_cohort,
      requested_by: '01950000-0000-7000-8000-000000003001',
      expires_at: '2027-02-15T12:00:00Z',
    })),
    approveSurgeApproval: vi.fn<FrontOfficeApi['approveSurgeApproval']>(async (approvalId) => ({
      approval_id: approvalId,
      facility_id: SAMPLE_PATIENT.facility_id,
      room_id: '01950000-0000-7000-8000-000000004001',
      patient_id: SAMPLE_PATIENT.patient_id,
      diagnosis_cohort: 'PNEUMONIA_PARU',
      requested_by: '01950000-0000-7000-8000-000000003001',
      ppi_approver_id: '01950000-0000-7000-8000-000000003002',
      kabid_yanmed_approver_id: '01950000-0000-7000-8000-000000003003',
      expires_at: '2027-02-15T12:00:00Z',
    })),
    allocateBed: vi.fn(async (req) => ({
      bed_id: req.bed_id,
      room_id: '01950000-0000-7000-8000-000000004003',
      encounter_id: req.encounter_id,
      patient_id: req.patient_id,
      ward_code: 'PAGODA-TBRO',
      bed_code: 'ISO-01-A',
      status: 'OCCUPIED',
      aplicares_outbox_id: '01950000-0000-7000-8000-000000008001',
    })),
    transferBed: vi.fn(async (req) => ({
      bed_id: req.target_bed_id,
      room_id: '01950000-0000-7000-8000-000000004001',
      encounter_id: req.encounter_id,
      patient_id: SAMPLE_PATIENT.patient_id,
      ward_code: 'MELATI-KRIS',
      bed_code: 'M-101-B',
      status: 'OCCUPIED',
      aplicares_outbox_id: '01950000-0000-7000-8000-000000008002',
    })),
    moveToDischargeLounge: vi.fn<FrontOfficeApi['moveToDischargeLounge']>(async (bedId) => ({
      bed_id: bedId,
      status: 'DECONTAMINATING_UVC',
      decontamination_until: '2099-01-01T01:00:00Z',
      aplicares_outbox_id: '01950000-0000-7000-8000-000000008003',
    })),
    markBedReady: vi.fn<FrontOfficeApi['markBedReady']>(async (bedId) => ({
      bed_id: bedId,
      status: 'AVAILABLE',
      aplicares_outbox_id: '01950000-0000-7000-8000-000000008004',
    })),
    reportHvacTelemetry: vi.fn(async (roomId, pressurePa) => ({
      room_id: roomId,
      pressure_pa: pressurePa,
      out_of_service_beds: ['01950000-0000-7000-8000-000000005001'],
      relocation_required_bed_ids: [],
      ipsrs_ticket_outbox_id: '01950000-0000-7000-8000-000000008005',
      aplicares_outbox_ids: ['01950000-0000-7000-8000-000000008006'],
    })),
    recordGeneralConsent: vi.fn(async (patientId, req) => ({
      consent_id: '01950000-0000-7000-8000-000000009001',
      facility_id: '01950000-0000-7000-8000-000000000001',
      patient_id: patientId,
      encounter_id: req.encounter_id,
      consent_mode: req.consent_mode,
      pdf_sha256_hex: 'abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890',
      archive_uri: 's3://sidawangi-rme-worm-25y/consents/test.pdf',
      delayed_deadline_at:
        req.consent_mode === 'DELAYED_EMERGENCY' ? '2027-02-16T08:00:00Z' : undefined,
    })),
    ...overrides,
  };
}

describe('Damm check-digit mathematical guarantees', () => {
  it('catches 100% single-digit mutations and adjacent transpositions', () => {
    const valid = formatNoRMFromSequence(12345);
    expect(valid).not.toBeNull();
    expect(validateNoRM(valid!)).toBe(true);
    expect(validateNoRM(formatDisplayNoRM(valid!))).toBe(true);

    const digits = normalizeNoRM(valid!).split('');
    for (let pos = 0; pos < 8; pos += 1) {
      for (let alt = 0; alt <= 9; alt += 1) {
        if (Number(digits[pos]) === alt) continue;
        const mutated = [...digits];
        mutated[pos] = String(alt);
        expect(validateNoRM(mutated.join(''))).toBe(false);
      }
    }

    for (let pos = 0; pos < 7; pos += 1) {
      if (digits[pos] === digits[pos + 1]) continue;
      const swapped = [...digits];
      const left = swapped[pos]!;
      swapped[pos] = swapped[pos + 1]!;
      swapped[pos + 1] = left;
      expect(validateNoRM(swapped.join(''))).toBe(false);
    }
  });
});

describe('EMPI, Skrining Batuk Pintu Depan & Registrasi Mr. X', () => {
  it('blocks invalid Damm NoRM typo in real-time and renders .airborne-stripe + Pagoda badge on positive cough screen', async () => {
    const user = userEvent.setup();
    const api = createMockApi();
    const { container } = render(
      <ThemeProvider>
        <FrontOfficeWorkspace api={api} initialTab="empi" />
      </ThemeProvider>
    );

    const validNoRM = formatNoRMFromSequence(45198)!;
    const wrongDigit = validNoRM.slice(0, 7) + ((Number(validNoRM[7]) + 1) % 10);
    const normInput = screen.getByLabelText(/No\. Rekam Medis/i);
    await user.type(normInput, wrongDigit);
    expect(screen.getByText(/Check-digit Damm No\. RM tidak valid/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Cari & Cocokkan EMPI/i })).toBeDisabled();

    const coughQuestion = screen.getByLabelText(/Batuk .* 2 minggu atau batuk darah/i);
    await user.click(coughQuestion);

    const alertBox = screen.getByTestId('airborne-pagoda-alert');
    expect(alertBox).toHaveTextContent(/Zona Tunggu Klinik Pagoda \(Airborne\)/i);
    expect(alertBox.querySelector('.airborne-stripe')).not.toBeNull();
    expect(container.textContent ?? '').not.toMatch(FORBIDDEN_FINANCIAL_REGEX);
  });

  it('completes express Mr. X IGD registration with <= 3 required fields and renders HIGH_MATCH side-by-side without raw NIK', async () => {
    const user = userEvent.setup();
    const validNoRM = formatNoRMFromSequence(77001)!;
    const api = createMockApi({
      matchPatient: vi.fn<FrontOfficeApi['matchPatient']>(async () => ({
        outcome: 'HIGH_MATCH_SIDE_BY_SIDE',
        candidates: [
          {
            patient_id: SAMPLE_PATIENT.patient_id,
            no_rm: validNoRM,
            full_name: 'Siti Rahayu',
            birth_date: '1982-09-14',
            sex: 'P',
            mother_name: 'Aminah',
            phone_last4: '4321',
            matched_rule: 'PROBABILISTIC_PHONETIC',
            score: 89.5,
            outcome: 'HIGH_MATCH_SIDE_BY_SIDE',
          },
        ],
      })),
    });

    render(
      <ThemeProvider>
        <FrontOfficeWorkspace api={api} initialTab="empi" />
      </ThemeProvider>
    );

    await user.type(screen.getByLabelText(/NIK \(Terenkripsi/i), '3209123456780001');
    await user.type(screen.getByLabelText(/Nama Lengkap Sesuai KTP/i), 'Siti Rahayu');
    await user.click(screen.getByRole('button', { name: /Cari & Cocokkan EMPI/i }));

    const comparison = await screen.findByTestId('empi-side-by-side');
    expect(comparison).toHaveTextContent('Siti Rahayu');
    expect(comparison).toHaveTextContent('89.5');
    expect(comparison.textContent).not.toContain('3209123456780001');

    await user.click(screen.getByRole('button', { name: /Registrasi Cepat Mr\. X/i }));
    await user.type(
      screen.getByLabelText(/Ciri Khusus Fisik/i),
      'Luka pelipis kiri, celana jeans hitam'
    );
    await user.click(screen.getByRole('button', { name: /Terbitkan No\. RM Darurat/i }));

    expect(api.quickRegisterMrX).toHaveBeenCalledWith({
      estimated_sex: 'L',
      distinguishing_marks: 'Luka pelipis kiri, celana jeans hitam',
      approximate_birth_year: undefined,
    });
    expect(await screen.findByText(/Pasien Aktif:/i)).toBeInTheDocument();
  });
});

describe('Antrol Omnichannel Task 1–7, Bed KRIS, Cohort Lock & Consent Gate', () => {
  it('auto-completes Antrol encounter at Task 5 when no prescription is ordered and blocks backward timestamps', async () => {
    const user = userEvent.setup();
    const api = createMockApi();
    render(
      <ThemeProvider>
        <FrontOfficeWorkspace api={api} initialTab="antrol" initialPatient={SAMPLE_PATIENT} />
      </ThemeProvider>
    );

    await user.click(screen.getByLabelText(/Ada Resep Obat/i));
    await user.click(screen.getByRole('button', { name: /Terbitkan Kode Booking/i }));
    const bookingBadges = await screen.findAllByText(/SDW-20270215-ABCD/i);
    expect(bookingBadges.length).toBeGreaterThan(0);
    expect(api.checkinAntrol).toHaveBeenCalledWith(
      expect.objectContaining({ encounter_class: 'RJ' })
    );

    const tsInput = screen.getByLabelText(/Stempel Waktu Task Berikutnya/i);
    await user.clear(tsInput);
    await user.type(tsInput, '2027-02-15T07:50:00+07:00');
    await user.click(screen.getByRole('button', { name: /Catat Task 2/i }));
    expect(screen.getByRole('alert')).toHaveTextContent(/tidak boleh mundur/i);

    for (const [step, ts] of [
      [2, '2027-02-15T08:10:00+07:00'],
      [3, '2027-02-15T08:15:00+07:00'],
      [4, '2027-02-15T08:20:00+07:00'],
      [5, '2027-02-15T08:30:00+07:00'],
    ] as const) {
      await user.clear(tsInput);
      await user.type(tsInput, ts);
      await user.click(screen.getByRole('button', { name: new RegExp(`Catat Task ${step}`, 'i') }));
    }

    expect(await screen.findByText(/Kunjungan selesai di Task 5 tanpa resep/i)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Catat Task 6/i })).not.toBeInTheDocument();
  });

  it('separates KRIS standard vs exempt rooms, surfaces TB-RO cohort safe alternatives, and gates Delayed Consent to IGD ESI 1-2', async () => {
    const user = userEvent.setup();
    const cohortError = new FrontOfficeConflictError(
      'pelanggaran kunci kohort PPI TB-RO atau pemisahan gender/usia KRIS',
      {
        status: 409,
        type: 'urn:simrs:err:cohort-violation',
        violations: [
          {
            field: 'bed_id',
            code: 'SAFE_ALTERNATIVE',
            message: 'PAGODA-TBRO/ISO-01-A (01950000-0000-7000-8000-000000005001)',
          },
        ],
      }
    );

    const api = createMockApi({
      allocateBed: vi.fn(async () => {
        throw cohortError;
      }),
    });

    const { container } = render(
      <ThemeProvider initialMode="night-shift">
        <FrontOfficeWorkspace
          api={api}
          initialTab="beds"
          initialPatient={SAMPLE_PATIENT}
          initialDashboard={DEFAULT_KRIS_DASHBOARD}
          initialBeds={DEFAULT_BED_INVENTORY}
        />
      </ThemeProvider>
    );

    expect(document.documentElement.getAttribute('data-theme')).toBe('night-shift');
    const summaryStrip = screen.getByTestId('kris-summary-strip');
    expect(summaryStrip).toHaveTextContent(/1 \/ 2 Siap \(50\.0%\)/i);
    expect(summaryStrip).toHaveTextContent(/2 Kamar Terpisah/i);

    await user.click(screen.getByRole('button', { name: /Alokasikan Bed Terpilih/i }));
    const alternatives = await screen.findByTestId('cohort-safe-alternatives');
    expect(alternatives).toHaveTextContent('PAGODA-TBRO/ISO-01-A');

    // Non-emergency admission must reject Delayed Consent.
    fireEvent.change(screen.getByLabelText(/Mode Persetujuan Umum/i), {
      target: { value: 'DELAYED_EMERGENCY' },
    });
    await user.click(screen.getByRole('button', { name: /Simpan General Consent PDF\/A-3/i }));
    expect(screen.getByRole('alert')).toHaveTextContent(/hanya diizinkan.*IGD ESI 1 atau ESI 2/i);

    // Switch to IGD ESI 1 and delayed consent succeeds with 24h deadline.
    fireEvent.change(screen.getByLabelText(/Asal \/ Jalur Admisi/i), {
      target: { value: 'IGD' },
    });
    fireEvent.change(screen.getByLabelText(/Tingkat Triase IGD/i), {
      target: { value: '1' },
    });
    await user.click(screen.getByRole('button', { name: /Simpan General Consent PDF\/A-3/i }));
    await waitFor(() => {
      expect(api.recordGeneralConsent).toHaveBeenCalledWith(
        SAMPLE_PATIENT.patient_id,
        expect.objectContaining({ consent_mode: 'DELAYED_EMERGENCY', esi_level: 1 })
      );
    });
    expect(await screen.findByText(/Batas Waktu 24 Jam/i)).toBeInTheDocument();

    const fullText = container.textContent ?? '';
    expect(fullText).not.toMatch(FORBIDDEN_FINANCIAL_REGEX);
    expect(fullText).not.toMatch(FORBIDDEN_AI_SLOP_REGEX);
  });

  it('forbids spoofing X-Context-Patient-Id in frontOfficeApi and clears synthetic context when App binds Front-Office patient', async () => {
    const patientA = '01950000-0000-7000-8000-000000000aa1';
    const patientB = '01950000-0000-7000-8000-000000000bb2';
    bindTabPatientContext({
      patientId: patientA,
      encounterId: '01950000-0000-7000-8000-000000000ee1',
      noRm: '00-45-19-83',
      fullName: 'Pasien A',
      birthDate: '1980-01-01',
      ageLabel: '46 Thn',
      payerLabel: 'JKN',
      roomLabel: 'Poli Paru',
      allergies: [],
      isTbRoAirborne: false,
      fallRiskHigh: false,
      isDnr: false,
      contextNonce: 'tab-a-nonce',
    });

    let sentContextHeader: string | null = null;
    const mockFetch: typeof fetch = vi.fn(async (_url, init) => {
      sentContextHeader = new Headers(init?.headers).get('X-Context-Patient-Id');
      return new Response(
        JSON.stringify({
          type: 'https://simrs.sidawangi.local/errors/context-mismatch',
          title: 'Patient Context Mismatch',
          status: 409,
          detail: 'Mismatch terdeteksi',
        }),
        { status: 409, headers: { 'Content-Type': 'application/json' } }
      );
    });

    const realApi = createFrontOfficeApi(mockFetch);
    await expect(
      realApi.allocateBed({
        patient_id: patientB,
        encounter_id: '01950000-0000-7000-8000-000000000ee2',
        bed_id: '01950000-0000-7000-8000-000000005001',
      })
    ).rejects.toThrow(/Mismatch/i);
    expect(sentContextHeader).toBe(patientA);
  });

  it('forwards surge_approval_id on allocate and transfer rather than client approver UUIDs', async () => {
    const user = userEvent.setup();
    const api = createMockApi();
    const approvalUUID = '01950000-0000-7000-8000-000000009901';

    render(
      <ThemeProvider>
        <FrontOfficeWorkspace
          api={api}
          initialTab="beds"
          initialPatient={SAMPLE_PATIENT}
          initialDashboard={DEFAULT_KRIS_DASHBOARD}
          initialBeds={DEFAULT_BED_INVENTORY}
        />
      </ThemeProvider>
    );

    await user.click(screen.getByLabelText(/Gunakan ID Persetujuan Ganda Surge Override/i));
    await user.type(screen.getByLabelText(/UUID Persetujuan Surge Terverifikasi/i), approvalUUID);
    await user.click(screen.getByRole('button', { name: /Alokasikan Bed Terpilih/i }));
    await user.click(screen.getByRole('button', { name: /Transfer Bed/i }));

    expect(api.allocateBed).toHaveBeenCalledWith(
      expect.objectContaining({ surge_approval_id: approvalUUID })
    );
    expect(api.transferBed).toHaveBeenCalledWith(
      expect.objectContaining({ surge_approval_id: approvalUUID })
    );
  });

  it('keeps RME Klinis default workspace in App and verifies Night-Shift #0F172A tokens', async () => {
    const user = userEvent.setup();
    const matchFetch: typeof fetch = vi.fn(async (url) => {
      if (String(url).includes('/patients/quick-mr-x')) {
        return new Response(
          JSON.stringify({
            ...SAMPLE_PATIENT,
            patient_id: '01950000-0000-7000-8000-000000000999',
            full_name: 'Mr. X Darurat',
            is_mr_x: true,
            is_unknown_identity: true,
            airborne_precaution: false,
            tb_ro_active: false,
          }),
          { status: 201, headers: { 'Content-Type': 'application/json' } }
        );
      }
      return new Response('{}', { status: 200 });
    });
    const origFetch = globalThis.fetch;
    globalThis.fetch = matchFetch;
    try {
      render(<App />);

      expect(screen.getByRole('button', { name: /Pencarian Cepat/i })).toBeInTheDocument();
      await user.click(screen.getByRole('button', { name: /Front-Office, Antrol & KRIS/i }));
      await user.click(screen.getByRole('button', { name: /Registrasi Cepat Mr\. X/i }));
      await user.type(screen.getByLabelText(/Ciri Khusus Fisik/i), 'Jaket abu');
      await user.click(screen.getByRole('button', { name: /Terbitkan No\. RM Darurat/i }));

      await waitFor(() => {
        const ctx = readTabPatientContext();
        expect(ctx?.patientId).toBe('01950000-0000-7000-8000-000000000999');
        expect(ctx?.encounterId).toBe('front-office-pending');
        expect(ctx?.roomLabel).toBe('Front-Office');
      });
    } finally {
      globalThis.fetch = origFetch;
    }

    const tokensCss = fs.readFileSync(
      path.resolve(process.cwd(), '../../packages/design-tokens/tokens.css'),
      'utf8'
    );
    expect(tokensCss).toContain('[data-theme="night-shift"]');
    expect(tokensCss).toContain('--bg-canvas: #0F172A;');
  });
});

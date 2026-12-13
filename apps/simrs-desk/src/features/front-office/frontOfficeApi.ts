import {
  ClinicalHttpError,
  createClinicalHttpClient,
  PatientContextConflictError,
  type Rfc9457Problem,
} from '../../api/httpClient';
import { readTabPatientContext } from '../../context/patientContextStore';
import type {
  AllocateBedRequest,
  AllocationResult,
  BookingResult,
  BookSlotRequest,
  ConsentRecord,
  HVACFailureResult,
  KRISDashboard,
  MatchRequest,
  MatchResponse,
  PatientRecord,
  ProblemViolation,
  QuickMrXRequest,
  RecordConsentRequest,
  RegisterPatientRequest,
  ReleaseBedResult,
  SurgeOverrideApproval,
  TaskProgressResult,
  WristbandOutput,
} from './types';

export interface FrontOfficeProblem extends Rfc9457Problem {
  violations?: ProblemViolation[];
}

export class FrontOfficeConflictError extends Error {
  readonly problem: FrontOfficeProblem;

  constructor(message: string, problem: FrontOfficeProblem) {
    super(message);
    this.name = 'FrontOfficeConflictError';
    this.problem = problem;
  }
}

export interface FrontOfficeApi {
  matchPatient(req: MatchRequest): Promise<MatchResponse>;
  registerPatient(req: RegisterPatientRequest): Promise<PatientRecord>;
  quickRegisterMrX(req: QuickMrXRequest): Promise<PatientRecord>;
  buildWristbandZpl(patientId: string): Promise<WristbandOutput>;
  checkinAntrol(req: BookSlotRequest): Promise<BookingResult>;
  recordAntrolTask(
    kodeBooking: string,
    taskId: number,
    occurredAtIso: string
  ): Promise<TaskProgressResult>;
  getKrisDashboard(): Promise<KRISDashboard>;
  allocateBed(req: AllocateBedRequest): Promise<AllocationResult>;
  transferBed(req: {
    encounter_id: string;
    target_bed_id: string;
    surge_override?: SurgeOverrideApproval;
  }): Promise<AllocationResult>;
  moveToDischargeLounge(bedId: string): Promise<ReleaseBedResult>;
  markBedReady(bedId: string): Promise<ReleaseBedResult>;
  reportHvacTelemetry(
    roomId: string,
    pressurePa: number,
    breachDurationSec: number
  ): Promise<HVACFailureResult>;
  recordGeneralConsent(
    patientId: string,
    req: RecordConsentRequest
  ): Promise<ConsentRecord>;
}

async function parseProblemSafe(response: Response): Promise<FrontOfficeProblem | undefined> {
  try {
    return (await response.json()) as FrontOfficeProblem;
  } catch {
    return undefined;
  }
}

export function createFrontOfficeApi(
  fetcher: typeof fetch = globalThis.fetch
): FrontOfficeApi {
  const clinicalClient = createClinicalHttpClient(fetcher);

  async function requestJson<T>(
    method: 'GET' | 'POST',
    url: string,
    body?: unknown,
    patientIdOverride?: string,
    idempotencyKey?: string
  ): Promise<T> {
    const tabCtx = readTabPatientContext();
    const effectivePatientId = patientIdOverride ?? tabCtx?.patientId;

    // Delegate POST requests bound to an already-matching tab context directly to createClinicalHttpClient.
    if (
      method === 'POST' &&
      tabCtx &&
      (!patientIdOverride || patientIdOverride.toLowerCase() === tabCtx.patientId.toLowerCase())
    ) {
      try {
        return await clinicalClient.postJson<T>(url, body, idempotencyKey);
      } catch (err) {
        if (err instanceof PatientContextConflictError && err.problem) {
          const problem = err.problem as FrontOfficeProblem;
          if (!problem.type?.includes('context-mismatch')) {
            throw new FrontOfficeConflictError(err.message, problem);
          }
        }
        throw err;
      }
    }

    const headers = new Headers();
    if (method === 'POST') {
      headers.set('Content-Type', 'application/json');
      headers.set('Idempotency-Key', idempotencyKey ?? globalThis.crypto.randomUUID());
    }
    if (effectivePatientId) {
      headers.set('X-Context-Patient-Id', effectivePatientId);
    }
    if (tabCtx?.encounterId) {
      headers.set('X-Context-Encounter-Id', tabCtx.encounterId);
    }

    const response = await fetcher(url, {
      method,
      headers,
      body: method === 'POST' ? JSON.stringify(body) : undefined,
    });

    if (response.status === 409) {
      const problem = (await parseProblemSafe(response)) ?? {};
      const detail =
        problem.detail ?? problem.title ?? 'Konflik status atau kohort Front-Office (HTTP 409).';
      if (problem.type?.includes('context-mismatch')) {
        throw new PatientContextConflictError(detail, problem);
      }
      throw new FrontOfficeConflictError(detail, problem);
    }

    if (!response.ok) {
      const problem = await parseProblemSafe(response);
      throw new ClinicalHttpError(
        response.status,
        problem?.detail ?? problem?.title ?? `Permintaan Front-Office gagal (HTTP ${response.status})`
      );
    }

    if (response.status === 204) {
      return undefined as T;
    }
    return (await response.json()) as T;
  }

  return {
    matchPatient(req) {
      return requestJson<MatchResponse>('POST', '/api/v1/patients/empi-match', req);
    },
    registerPatient(req) {
      return requestJson<PatientRecord>('POST', '/api/v1/patients', req);
    },
    quickRegisterMrX(req) {
      return requestJson<PatientRecord>('POST', '/api/v1/patients/quick-mr-x', req);
    },
    buildWristbandZpl(patientId) {
      return requestJson<WristbandOutput>(
        'POST',
        `/api/v1/patients/${encodeURIComponent(patientId)}/wristband-zpl`,
        {},
        patientId
      );
    },
    checkinAntrol(req) {
      return requestJson<BookingResult>('POST', '/api/v1/encounters/checkin', req, req.patient_id);
    },
    recordAntrolTask(kodeBooking, taskId, occurredAtIso) {
      return requestJson<TaskProgressResult>(
        'POST',
        `/api/v1/front-office/antrol/${encodeURIComponent(kodeBooking)}/tasks`,
        { task_id: taskId, occurred_at: occurredAtIso }
      );
    },
    getKrisDashboard() {
      return requestJson<KRISDashboard>('GET', '/api/v1/beds/kris-dashboard');
    },
    allocateBed(req) {
      return requestJson<AllocationResult>('POST', '/api/v1/beds/allocate', req, req.patient_id);
    },
    transferBed(req) {
      return requestJson<AllocationResult>('POST', '/api/v1/beds/transfer', req);
    },
    moveToDischargeLounge(bedId) {
      return requestJson<ReleaseBedResult>(
        'POST',
        `/api/v1/beds/${encodeURIComponent(bedId)}/discharge-lounge`,
        {}
      );
    },
    markBedReady(bedId) {
      return requestJson<ReleaseBedResult>(
        'POST',
        `/api/v1/beds/${encodeURIComponent(bedId)}/ready`,
        {}
      );
    },
    reportHvacTelemetry(roomId, pressurePa, breachDurationSec) {
      return requestJson<HVACFailureResult>(
        'POST',
        `/api/v1/beds/rooms/${encodeURIComponent(roomId)}/hvac-telemetry`,
        { pressure_pa: pressurePa, breach_duration_sec: breachDurationSec }
      );
    },
    recordGeneralConsent(patientId, req) {
      return requestJson<ConsentRecord>(
        'POST',
        `/api/v1/patients/${encodeURIComponent(patientId)}/general-consent`,
        req,
        patientId
      );
    },
  };
}

import { readTabPatientContext } from '../context/patientContextStore';

export interface Rfc9457Problem {
  type?: string;
  title?: string;
  status?: number;
  detail?: string;
  instance?: string;
}

export class MissingPatientContextError extends Error {
  constructor() {
    super('Konteks pasien aktif pada tab belum dikunci sebelum mutasi klinis.');
    this.name = 'MissingPatientContextError';
  }
}

export class PatientContextConflictError extends Error {
  readonly problem?: Rfc9457Problem;

  constructor(message: string, problem?: Rfc9457Problem) {
    super(message);
    this.name = 'PatientContextConflictError';
    this.problem = problem;
  }
}

export class ClinicalHttpError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = 'ClinicalHttpError';
    this.status = status;
  }
}

async function parseProblemSafe(response: Response): Promise<Rfc9457Problem | undefined> {
  try {
    const data = (await response.json()) as Rfc9457Problem;
    return data;
  } catch {
    return undefined;
  }
}

export interface ClinicalHttpClient {
  postJson<T>(url: string, body: unknown, idempotencyKey?: string): Promise<T>;
}

export function createClinicalHttpClient(
  fetcher: typeof fetch = globalThis.fetch
): ClinicalHttpClient {
  return {
    async postJson<T>(url: string, body: unknown, idempotencyKey?: string): Promise<T> {
      const ctx = readTabPatientContext();
      if (!ctx) {
        throw new MissingPatientContextError();
      }

      const headers = new Headers({
        'Content-Type': 'application/json',
        'X-Context-Patient-Id': ctx.patientId,
        'X-Context-Encounter-Id': ctx.encounterId,
        'Idempotency-Key': idempotencyKey ?? globalThis.crypto.randomUUID(),
      });

      const response = await fetcher(url, {
        method: 'POST',
        headers,
        body: JSON.stringify(body),
      });

      if (response.status === 409) {
        const problem = await parseProblemSafe(response);
        const detail =
          problem?.detail ??
          'Konteks pasien pada tab ini tidak cocok dengan sesi aktif terbaru. Muat ulang konteks tab sebelum menyimpan.';
        throw new PatientContextConflictError(detail, problem);
      }

      if (!response.ok) {
        const problem = await parseProblemSafe(response);
        throw new ClinicalHttpError(
          response.status,
          problem?.detail ?? problem?.title ?? `Permintaan gagal (HTTP ${response.status})`
        );
      }

      if (response.status === 204) {
        return undefined as T;
      }
      return (await response.json()) as T;
    },
  };
}

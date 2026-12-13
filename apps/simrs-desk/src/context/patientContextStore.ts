export interface ActivePatientContext {
  patientId: string;
  encounterId: string;
  noRm: string;
  fullName: string;
  birthDate: string;
  ageLabel: string;
  payerLabel: string;
  roomLabel: string;
  allergies: string[];
  isTbRoAirborne: boolean;
  fallRiskHigh: boolean;
  isDnr: boolean;
  contextNonce: string;
}

const SESSION_CONTEXT_KEY = 'simrs:tab_patient_context:v1';

/**
 * Binds the active patient context strictly to per-tab sessionStorage so opening
 * Patient B in a second browser tab never overwrites Patient A's context.
 */
export function bindTabPatientContext(ctx: ActivePatientContext): void {
  window.sessionStorage.setItem(SESSION_CONTEXT_KEY, JSON.stringify(ctx));
}

export function readTabPatientContext(): ActivePatientContext | null {
  const raw = window.sessionStorage.getItem(SESSION_CONTEXT_KEY);
  if (!raw) {
    return null;
  }
  try {
    const parsed = JSON.parse(raw) as Partial<ActivePatientContext>;
    if (!parsed.patientId || !parsed.encounterId || !parsed.noRm || !parsed.fullName) {
      return null;
    }
    return {
      patientId: parsed.patientId,
      encounterId: parsed.encounterId,
      noRm: parsed.noRm,
      fullName: parsed.fullName,
      birthDate: parsed.birthDate ?? '',
      ageLabel: parsed.ageLabel ?? '',
      payerLabel: parsed.payerLabel ?? '',
      roomLabel: parsed.roomLabel ?? '',
      allergies: Array.isArray(parsed.allergies) ? parsed.allergies : [],
      isTbRoAirborne: Boolean(parsed.isTbRoAirborne),
      fallRiskHigh: Boolean(parsed.fallRiskHigh),
      isDnr: Boolean(parsed.isDnr),
      contextNonce: parsed.contextNonce ?? '',
    };
  } catch {
    return null;
  }
}

export function clearTabPatientContext(): void {
  window.sessionStorage.removeItem(SESSION_CONTEXT_KEY);
}

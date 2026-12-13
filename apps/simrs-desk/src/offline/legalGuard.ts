export type OfflineMutationKind =
  | 'DRAFT_TRIAGE'
  | 'DRAFT_TTV'
  | 'SIGN_TTE'
  | 'FINALIZE_FEFO'
  | 'ISSUE_SEP'
  | 'VOID_PAYMENT';

export class OfflineProhibitedActionError extends Error {
  readonly action: OfflineMutationKind;

  constructor(action: OfflineMutationKind) {
    super(
      `Aksi "${action}" dilarang saat status jaringan offline (hanya DRAFT_TRIAGE dan DRAFT_TTV yang diizinkan di cache IGD).`
    );
    this.name = 'OfflineProhibitedActionError';
    this.action = action;
  }
}

const OFFLINE_ALLOWED_ACTIONS: ReadonlySet<OfflineMutationKind> = new Set([
  'DRAFT_TRIAGE',
  'DRAFT_TTV',
]);

/**
 * Enforces TDD §5.2 legal boundary during offline IGD fallback.
 */
export function assertAllowedOfflineAction(
  kind: OfflineMutationKind,
  isOnline: boolean
): void {
  if (isOnline) {
    return;
  }
  if (!OFFLINE_ALLOWED_ACTIONS.has(kind)) {
    throw new OfflineProhibitedActionError(kind);
  }
}

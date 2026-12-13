export const MIN_IDLE_TIMEOUT_MS = 120_000;
export const MAX_IDLE_TIMEOUT_MS = 180_000;

export interface IdleLockController {
  touch(): void;
  dispose(): void;
}

/**
 * Enforces the UU PDP / PP 33/2026 shared-workstation screen-lock window (120-180s).
 */
export function createIdleLockController(
  timeoutMs: number,
  onLock: () => void
): IdleLockController {
  if (
    !Number.isFinite(timeoutMs) ||
    timeoutMs < MIN_IDLE_TIMEOUT_MS ||
    timeoutMs > MAX_IDLE_TIMEOUT_MS
  ) {
    throw new RangeError(
      `Idle lock timeout harus berada di antara ${MIN_IDLE_TIMEOUT_MS}..${MAX_IDLE_TIMEOUT_MS} ms (diterima ${timeoutMs}).`
    );
  }

  let timerId: ReturnType<typeof setTimeout> | null = null;
  let disposed = false;

  const schedule = () => {
    if (timerId !== null) {
      globalThis.clearTimeout(timerId);
    }
    if (!disposed) {
      timerId = globalThis.setTimeout(() => {
        timerId = null;
        if (!disposed) {
          onLock();
        }
      }, timeoutMs);
    }
  };

  schedule();

  return {
    touch(): void {
      if (!disposed) {
        schedule();
      }
    },
    dispose(): void {
      disposed = true;
      if (timerId !== null) {
        globalThis.clearTimeout(timerId);
        timerId = null;
      }
    },
  };
}

/**
 * Damm (2004) totally anti-symmetric quasigroup matrix for NoRM check-digit verification.
 * Mirrors services/simrs-core/internal/modules/core/empi/damm.go 1:1.
 */
const DAMM_TABLE: readonly (readonly number[])[] = [
  [0, 3, 1, 7, 5, 9, 8, 6, 4, 2],
  [7, 0, 9, 2, 1, 5, 4, 8, 6, 3],
  [4, 2, 0, 6, 8, 7, 1, 3, 5, 9],
  [1, 7, 5, 0, 9, 8, 3, 4, 2, 6],
  [6, 1, 2, 3, 0, 4, 5, 9, 7, 8],
  [3, 6, 7, 4, 2, 0, 9, 5, 8, 1],
  [5, 8, 6, 9, 7, 2, 0, 1, 3, 4],
  [8, 9, 4, 5, 3, 6, 2, 0, 1, 7],
  [9, 4, 3, 8, 6, 1, 7, 2, 0, 5],
  [2, 5, 8, 1, 4, 3, 6, 7, 9, 0],
];

export function normalizeNoRM(raw: string): string {
  return raw.trim().replace(/[-\s\t]+/g, '');
}

/**
 * Computes Damm check digit (0..9) for an ASCII numeric payload.
 */
export function computeDammCheckDigit(digits: string): number | null {
  if (!/^\d+$/.test(digits)) {
    return null;
  }
  let interim = 0;
  for (let i = 0; i < digits.length; i += 1) {
    const d = Number(digits[i]);
    const next = DAMM_TABLE[interim]?.[d];
    if (next === undefined) {
      return null;
    }
    interim = next;
  }
  return interim;
}

/**
 * Validates an 8-digit NoRM (7 base digits + 1 Damm check digit).
 * Detects 100% single-digit substitutions and adjacent transpositions.
 */
export function validateNoRM(raw: string): boolean {
  const norm = normalizeNoRM(raw);
  if (norm.length !== 8 || !/^\d{8}$/.test(norm)) {
    return false;
  }
  return computeDammCheckDigit(norm) === 0;
}

/**
 * Renders 8-digit NoRM as XX-XX-XX-XC for clinical banners and SKP wristbands.
 */
export function formatDisplayNoRM(raw: string): string {
  const norm = normalizeNoRM(raw);
  if (norm.length !== 8) {
    return raw.trim();
  }
  return `${norm.slice(0, 2)}-${norm.slice(2, 4)}-${norm.slice(4, 6)}-${norm.slice(6, 8)}`;
}

/**
 * Formats a sequence (1..9,999,999) into an 8-digit NoRM with trailing Damm check digit.
 */
export function formatNoRMFromSequence(seq: number): string | null {
  if (!Number.isInteger(seq) || seq <= 0 || seq > 9_999_999) {
    return null;
  }
  const base = String(seq).padStart(7, '0');
  const checkDigit = computeDammCheckDigit(base);
  if (checkDigit === null) {
    return null;
  }
  return `${base}${checkDigit}`;
}

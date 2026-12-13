export interface LasaSegment {
  text: string;
  emphasize: boolean;
}

const CANONICAL_LASA_DRUGS: ReadonlyArray<string> = [
  'DOPamine',
  'DOBUTamine',
  'epINEPHrine',
  'ePHEDrine',
  'ceFAZolin',
  'cefTAZidime',
  'cefTRIAXone',
  'hydrOXYzine',
  'hydrALAzine',
  'vinBLAStine',
  'vinCRIStine',
];

const LASA_LOOKUP = new Map<string, string>(
  CANONICAL_LASA_DRUGS.map((entry) => [entry.toLowerCase(), entry])
);

function splitByUppercaseRuns(value: string): LasaSegment[] {
  if (!value) {
    return [];
  }
  const segments: LasaSegment[] = [];
  const tokenRegex = /([A-Z]+|[^A-Z]+)/g;
  let match: RegExpExecArray | null = tokenRegex.exec(value);
  while (match !== null) {
    const chunk = match[0];
    const isUpper = /^[A-Z]+$/.test(chunk);
    segments.push({ text: chunk, emphasize: isUpper });
    match = tokenRegex.exec(value);
  }
  return segments;
}

/** Splits LASA drug names into plain and emphasized Tall Man uppercase segments. */
export function formatTallManSegments(drugName: string): LasaSegment[] {
  const trimmed = drugName.trim();
  if (!trimmed) {
    return [];
  }
  const canonical = LASA_LOOKUP.get(trimmed.toLowerCase());
  return splitByUppercaseRuns(canonical ?? trimmed);
}

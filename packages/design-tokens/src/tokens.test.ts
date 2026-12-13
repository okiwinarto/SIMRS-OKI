import { describe, expect, it } from 'vitest';
import { formatTallManSegments, wcagContrastRatio } from './index.js';

describe('WCAG 2.2 AA contrast ratios for Daylight and Night-Shift tokens', () => {
  const pairs: Array<{ label: string; fg: string; bg: string }> = [
    { label: 'Daylight primary ink on canvas', fg: '#0F172A', bg: '#F8FAFC' },
    { label: 'Daylight primary ink on surface', fg: '#0F172A', bg: '#FFFFFF' },
    { label: 'Daylight secondary ink on surface', fg: '#475569', bg: '#FFFFFF' },
    { label: 'Daylight on-accent on Deep Pulmonary Teal', fg: '#FFFFFF', bg: '#0F766E' },
    { label: 'Night-Shift primary ink on #0F172A canvas', fg: '#F1F5F9', bg: '#0F172A' },
    { label: 'Night-Shift primary ink on #1E293B surface', fg: '#F1F5F9', bg: '#1E293B' },
    { label: 'Night-Shift secondary ink on #1E293B surface', fg: '#CBD5E1', bg: '#1E293B' },
    { label: 'Night-Shift on-accent on #2DD4BF teal', fg: '#042F2E', bg: '#2DD4BF' },
  ];

  it.each(pairs)('meets >= 4.5:1 ratio for $label', ({ fg, bg }) => {
    expect(wcagContrastRatio(fg, bg)).toBeGreaterThanOrEqual(4.5);
  });
});

describe('Tall Man Lettering for mandatory LASA drugs', () => {
  const expectedDrugs: Array<{ input: string; emphasized: string[] }> = [
    { input: 'DOPamine', emphasized: ['DOP'] },
    { input: 'dopamine', emphasized: ['DOP'] },
    { input: 'DOBUTamine', emphasized: ['DOBUT'] },
    { input: 'epINEPHrine', emphasized: ['INEPH'] },
    { input: 'ePHEDrine', emphasized: ['PHED'] },
    { input: 'ceFAZolin', emphasized: ['FAZ'] },
    { input: 'cefTAZidime', emphasized: ['TAZ'] },
    { input: 'cefTRIAXone', emphasized: ['TRIAX'] },
    { input: 'hydrOXYzine', emphasized: ['OXY'] },
    { input: 'hydrALAzine', emphasized: ['ALA'] },
    { input: 'vinBLAStine', emphasized: ['BLAS'] },
    { input: 'vinCRIStine', emphasized: ['CRIS'] },
  ];

  it.each(expectedDrugs)('formats $input with emphasized Tall Man segments', ({ input, emphasized }) => {
    const segments = formatTallManSegments(input);
    const actualEmphasized = segments.filter((s) => s.emphasize).map((s) => s.text);
    const reconstructed = segments.map((s) => s.text).join('');

    expect(actualEmphasized).toEqual(emphasized);
    expect(reconstructed.toLowerCase()).toBe(input.toLowerCase());
  });

  it('handles generic fallback Tall Man drugs outside canonical list', () => {
    const segments = formatTallManSegments('predniSONE');
    expect(segments).toEqual([
      { text: 'predni', emphasize: false },
      { text: 'SONE', emphasize: true },
    ]);
  });
});

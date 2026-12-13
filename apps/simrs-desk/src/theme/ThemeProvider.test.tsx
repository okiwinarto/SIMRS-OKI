import fs from 'node:fs';
import path from 'node:path';
import { fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { ThemeProvider, useClinicalTheme } from './ThemeProvider';
import { EnvironmentRibbon } from '../components/EnvironmentRibbon';

function ThemeProbe() {
  const { mode, toggleTheme } = useClinicalTheme();
  return (
    <button type="button" onClick={toggleTheme}>
      Mode: {mode}
    </button>
  );
}

function collectSourceFiles(dir: string): string[] {
  const results: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      results.push(...collectSourceFiles(fullPath));
    } else if (
      /\.(ts|tsx|css)$/.test(entry.name) &&
      !/\.test\.(ts|tsx)$/.test(entry.name)
    ) {
      results.push(fullPath);
    }
  }
  return results;
}

afterEach(() => {
  document.documentElement.setAttribute('data-theme', 'daylight');
});

describe('ThemeProvider & Alt+N Night-Shift switching', () => {
  it('defaults to daylight data-theme and supports Night-Shift IGD preset', () => {
    render(
      <ThemeProvider>
        <ThemeProbe />
      </ThemeProvider>
    );
    expect(document.documentElement.getAttribute('data-theme')).toBe('daylight');

    render(
      <ThemeProvider initialMode="night-shift">
        <ThemeProbe />
      </ThemeProvider>
    );
    expect(document.documentElement.getAttribute('data-theme')).toBe('night-shift');
  });

  it('toggles instantly between daylight and night-shift when Alt+n is pressed', () => {
    render(
      <ThemeProvider>
        <ThemeProbe />
      </ThemeProvider>
    );
    expect(document.documentElement.getAttribute('data-theme')).toBe('daylight');

    fireEvent.keyDown(window, { key: 'n', altKey: true });
    expect(document.documentElement.getAttribute('data-theme')).toBe('night-shift');
    expect(screen.getByRole('button')).toHaveTextContent('Mode: night-shift');

    fireEvent.keyDown(window, { key: 'N', altKey: true });
    expect(document.documentElement.getAttribute('data-theme')).toBe('daylight');
  });
});

describe('EnvironmentRibbon', () => {
  it('renders clear warning banners in development and staging, and nothing in production', () => {
    const { rerender, container } = render(<EnvironmentRibbon env="development" />);
    expect(screen.getByText('DEV — DATA DUMMY')).toBeInTheDocument();

    rerender(<EnvironmentRibbon env="staging" />);
    expect(screen.getByText('STAGING / UAT — BUKAN PRODUKSI')).toBeInTheDocument();

    rerender(<EnvironmentRibbon env="production" />);
    expect(container).toBeEmptyDOMElement();
  });
});

describe('Anti-AI-Slop static guard', () => {
  it('contains zero forbidden AI-template classes or sparkle emojis in simrs-desk source', () => {
    const srcDir = path.resolve(import.meta.dirname, '..');
    const files = collectSourceFiles(srcDir);
    const forbiddenPatterns = [
      'bg-gradient-',
      'from-purple-',
      'to-cyan-',
      'backdrop-blur',
      'shadow-[0_0_',
      '\u2728',
    ];

    expect(files.length).toBeGreaterThan(0);
    for (const filePath of files) {
      const content = fs.readFileSync(filePath, 'utf8');
      for (const token of forbiddenPatterns) {
        expect(content, `Forbidden token ${token} found in ${filePath}`).not.toContain(token);
      }
    }
  });
});

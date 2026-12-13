import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';

export type ClinicalThemeMode = 'daylight' | 'night-shift';

interface ThemeContextValue {
  mode: ClinicalThemeMode;
  toggleTheme: () => void;
  setMode: (mode: ClinicalThemeMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

export interface ThemeProviderProps {
  initialMode?: ClinicalThemeMode;
  children: ReactNode;
}

export function ThemeProvider({
  initialMode = 'daylight',
  children,
}: ThemeProviderProps) {
  const [mode, setMode] = useState<ClinicalThemeMode>(initialMode);

  const toggleTheme = useCallback(() => {
    setMode((prev) => (prev === 'daylight' ? 'night-shift' : 'daylight'));
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', mode);
  }, [mode]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.altKey && !event.ctrlKey && !event.metaKey && event.key.toLowerCase() === 'n') {
        event.preventDefault();
        toggleTheme();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [toggleTheme]);

  const value = useMemo(
    () => ({ mode, toggleTheme, setMode }),
    [mode, toggleTheme]
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useClinicalTheme(): {
  mode: ClinicalThemeMode;
  toggleTheme: () => void;
} {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    throw new Error('useClinicalTheme must be used inside ThemeProvider');
  }
  return { mode: ctx.mode, toggleTheme: ctx.toggleTheme };
}

import { EnvironmentRibbon } from './components/EnvironmentRibbon';
import { ThemeProvider, useClinicalTheme } from './theme/ThemeProvider';

function ClinicalDeskHeader() {
  const { mode, toggleTheme } = useClinicalTheme();
  return (
    <header className="flex h-12 items-center justify-between border-b border-[var(--border-hairline)] bg-[var(--bg-surface)] px-4">
      <div className="flex items-center gap-3">
        <span className="text-sm font-bold tracking-tight text-[var(--text-primary)]">
          SIMRS UOBK RSD Sidawangi
        </span>
        <span className="text-xs font-semibold text-[var(--text-secondary)]">
          Poli Paru / IGD
        </span>
      </div>
      <button
        type="button"
        onClick={toggleTheme}
        className="rounded border border-[var(--border-hairline)] bg-[var(--bg-rail)] px-3 py-1 text-xs font-semibold text-[var(--text-primary)] hover:bg-[var(--bg-hover)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--focus-ring)]"
      >
        Mode: {mode === 'daylight' ? 'Daylight' : 'Night-Shift'} (Alt+N)
      </button>
    </header>
  );
}

export function App() {
  return (
    <ThemeProvider>
      <div className="min-h-screen bg-[var(--bg-canvas)] text-[var(--text-primary)]">
        <EnvironmentRibbon />
        <ClinicalDeskHeader />
        <main className="p-4 text-sm text-[var(--text-secondary)]">
          Kerangka Meja Kerja Klinis RME siap dikembangkan.
        </main>
      </div>
    </ThemeProvider>
  );
}

export default App;

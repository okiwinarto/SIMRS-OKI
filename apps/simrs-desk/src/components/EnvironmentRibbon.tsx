export interface EnvironmentRibbonProps {
  env?: string;
}

function resolveEnvName(explicit?: string): string {
  if (explicit && explicit.trim().length > 0) {
    return explicit.trim().toLowerCase();
  }
  const viteEnv = import.meta.env.VITE_SIMRS_ENV;
  if (typeof viteEnv === 'string' && viteEnv.trim().length > 0) {
    return viteEnv.trim().toLowerCase();
  }
  return 'development';
}

export function EnvironmentRibbon({ env }: EnvironmentRibbonProps) {
  const activeEnv = resolveEnvName(env);

  if (activeEnv === 'production' || activeEnv === 'prod') {
    return null;
  }

  const isStaging = activeEnv === 'staging' || activeEnv === 'uat';
  const label = isStaging
    ? 'STAGING / UAT — BUKAN PRODUKSI'
    : 'DEV — DATA DUMMY';

  return (
    <div
      role="status"
      aria-label="Lingkungan Sistem"
      className="w-full border-b border-[var(--sev-warning-border)] bg-[var(--sev-warning-bg)] px-4 py-1 text-center text-xs font-semibold tracking-wide text-[var(--sev-warning-fg)]"
    >
      {label}
    </div>
  );
}

import { AuthError, getJSON, refreshSession } from '@/lib/auth';

const HEALTH_URL = '/api/v1/health';

export interface HealthCheckResult {
  status: 'ok' | 'error';
  error?: string;
}

/** The body of GET /api/v1/health (internal/api/health.go HealthReport). */
export interface HealthReport {
  status: 'ready' | 'not_ready';
  version: string;
  commit: string;
  product: string;
  /** Whole seconds since the daemon started. */
  uptime: number;
  startedAt: string;
  platform: { os: string; arch: string; goVersion: string };
  checks: Record<string, HealthCheckResult>;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

function isCheckResult(value: unknown): value is HealthCheckResult {
  return (
    isRecord(value) &&
    (value.status === 'ok' || value.status === 'error') &&
    (value.error === undefined || typeof value.error === 'string')
  );
}

export function isHealthReport(value: unknown): value is HealthReport {
  if (!isRecord(value) || !isRecord(value.platform) || !isRecord(value.checks)) {
    return false;
  }
  const { platform, checks } = value;
  return (
    (value.status === 'ready' || value.status === 'not_ready') &&
    typeof value.version === 'string' &&
    typeof value.commit === 'string' &&
    typeof value.product === 'string' &&
    typeof value.uptime === 'number' &&
    typeof value.startedAt === 'string' &&
    typeof platform.os === 'string' &&
    typeof platform.arch === 'string' &&
    typeof platform.goVersion === 'string' &&
    Object.values(checks).every(isCheckResult)
  );
}

/**
 * fetchHealth reads the daemon's build, uptime and readiness checks. Like the
 * readiness route it takes the session cookie, so a read that outlived the
 * access token renews the session once and reads again.
 */
export async function fetchHealth(signal?: AbortSignal): Promise<HealthReport> {
  try {
    return await getJSON(HEALTH_URL, isHealthReport, signal);
  } catch (error) {
    if (!(error instanceof AuthError && error.status === 401) || !(await refreshSession())) {
      throw error;
    }
    return getJSON(HEALTH_URL, isHealthReport, signal);
  }
}

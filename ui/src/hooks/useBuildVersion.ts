import { useEffect, useState } from 'react';

/**
 * Build metadata served by the daemon's unauthenticated /__version endpoint.
 * The lowercase keys are the Universal Build Contract's; seed, stem and niac
 * serve the same shape.
 */
export interface BuildVersion {
  version: string;
  commit: string;
  buildTime: string;
  uiBuildHash: string;
}

const FALLBACK: BuildVersion = {
  version: 'dev',
  commit: 'unknown',
  buildTime: 'unknown',
  uiBuildHash: '',
};

const UNANSWERED: BuildVersion = { ...FALLBACK, version: 'unknown' };

/** Build metadata from a /__version body, or the dev descriptor for anything else. */
function parseBuildVersion(text: string): BuildVersion {
  let body: unknown;
  try {
    body = JSON.parse(text);
  } catch {
    // The Vite dev server answers with its HTML page.
    return FALLBACK;
  }
  return isBuildVersion(body) ? body : FALLBACK;
}

function isBuildVersion(value: unknown): value is BuildVersion {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.version === 'string' &&
    typeof candidate.commit === 'string' &&
    typeof candidate.buildTime === 'string' &&
    typeof candidate.uiBuildHash === 'string'
  );
}

/**
 * Fetches the running daemon's build metadata once on mount, so the rail shows
 * the version actually serving this page rather than the one this bundle was
 * built beside. Starts from a "dev" descriptor, which is what the Vite dev
 * server leaves in place (its SPA fallback answers /__version with a page, not
 * metadata), so callers render the version without a loading state. A request
 * that gets no answer or a refusal reads "unknown": a daemon that cannot say
 * what it is running must not be mistaken for a development build.
 */
export function useBuildVersion(): BuildVersion {
  const [build, setBuild] = useState<BuildVersion>(FALLBACK);

  useEffect(() => {
    let live = true;
    fetch('/__version', { headers: { Accept: 'application/json' } })
      .then(async (response) =>
        response.ok ? parseBuildVersion(await response.text()) : UNANSWERED,
      )
      .then(
        (version) => {
          if (live) {
            setBuild(version);
          }
        },
        // No response at all: the daemon did not say what it runs.
        () => {
          if (live) {
            setBuild(UNANSWERED);
          }
        },
      );
    return () => {
      live = false;
    };
  }, []);

  return build;
}

import { defineConfig, devices } from '@playwright/test';
import {
  E2E_USERNAME,
  FIRST_RUN_PORTS,
  KEYBOARD_SETUP_PORT,
  LOCKOUT_PORT,
  PASSKEY_PORT,
} from './e2e/daemons';

/**
 * Trellis E2E.
 *
 * The suite drives the UI *as trellisd serves it* — the daemon embeds the built
 * assets from internal/api/ui, so `npm run build` must have run first. Testing
 * against `vite dev` instead would prove the components render but not that the
 * daemon serves them, and the daemon/UI handshake is the thing most worth
 * covering: trellis's known heatmap defects all lived in the read path between
 * the two, and passed unit tests that asserted counts rather than values.
 *
 * Port 18446, not the daemon's default 8446: a developer running trellisd
 * locally must not have their instance silently reused as the test subject,
 * and the #69-class port-fallback walk means an occupied 8446 would otherwise
 * relocate the daemon somewhere the tests are not looking.
 *
 * Every daemon serves HTTPS with a self-signed certificate and asks for a
 * session (ADR-0012). The main daemon is set up before it starts, with
 * `trellisd setup --password-stdin` and the run's generated password, and
 * e2e/fixtures.ts signs each worker in. Two more daemons start unclaimed, one
 * per browser, for the first-run spec: claiming is one-shot, so the two
 * browsers cannot share one. Two more claimed daemons belong to one spec each:
 * the passkey spec's password reset would sign every other test out, and the
 * lockout spec's wrong passwords would stop every other worker signing in.
 */
const PORT = 18446;
const baseURL = `https://127.0.0.1:${PORT}`;

const binary = 'bin/trellisd-e2e';
const build = process.env.E2E_SKIP_BUILD === '1' ? '' : 'make build-e2e && ';

/** A claimed daemon on port: set up with the run's password, then served. */
function claimedDaemon(port: number, buildFirst: string) {
  return (
    `cd .. && ${buildFirst}D="$(mktemp -d)" && ` +
    `printf '%s\n' "$E2E_PASSWORD" | TRELLIS_DATA_DIR="$D" ${binary} setup --username ${E2E_USERNAME} --updates off --password-stdin && ` +
    `TRELLIS_ADDR=127.0.0.1:${port} TRELLIS_DATA_DIR="$D" exec ${binary}`
  );
}

/** An unclaimed daemon on port, waiting for its setup page. */
function unclaimedDaemon(port: number) {
  return {
    command: `cd .. && TRELLIS_ADDR=127.0.0.1:${port} TRELLIS_DATA_DIR="$(mktemp -d)" exec ${binary}`,
    url: `https://127.0.0.1:${port}/__version`,
    ignoreHTTPSErrors: true,
    reuseExistingServer: false,
    timeout: 180_000,
    stdout: 'pipe' as const,
    stderr: 'pipe' as const,
  };
}

/** A claimed daemon that belongs to one spec, reusing the binary already built. */
function ownedDaemon(port: number) {
  return {
    command: claimedDaemon(port, ''),
    url: `https://127.0.0.1:${port}/__version`,
    ignoreHTTPSErrors: true,
    reuseExistingServer: false,
    timeout: 180_000,
    stdout: 'pipe' as const,
    stderr: 'pipe' as const,
  };
}

export default defineConfig({
  testDir: './e2e',
  // One test gets a minute. The slowest assertion in the suite waits 30s on
  // a pin count; 60s covers a cold daemon without letting one case hold the
  // job until GitHub kills it.
  timeout: 60_000,
  // The e2e job is timeout-minutes: 20. This must fire first so Playwright
  // still writes playwright-report/results.json for the flake budget. A
  // job-level kill drops that report and the failure looks like a runner
  // timeout. The whole job, setup included, has been finishing in a few
  // minutes; 15 leaves headroom under the 20.
  globalTimeout: 15 * 60 * 1000,
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  // retries 1, matching seed/stem/niac. One retry absorbs a transient; the
  // flake budget in CI then fails the job for having needed it, so a
  // retry-pass cannot quietly become the normal state.
  retries: process.env.CI ? 1 : 0,
  workers: process.env.CI ? 2 : undefined,
  reporter: [
    ['html', { outputFolder: 'playwright-report' }],
    ['list'],
    // The flake budget reads this. Never pass --reporter on the CLI: it
    // REPLACES this array, which is how seed, stem and niac each ended up
    // producing no JSON report at all.
    ['json', { outputFile: 'playwright-report/results.json' }],
  ],
  use: {
    baseURL,
    ignoreHTTPSErrors: true,
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    { name: 'webkit', use: { ...devices['Desktop Safari'] } },
  ],
  // The main daemon is first: the unclaimed ones reuse the binary it builds.
  // Webservers start in order, each waiting on the one before it.
  webServer: [
    {
      // TRELLIS_DATA_DIR is per-run so a survey written by one run cannot leak
      // into the next and make an assertion pass for the wrong reason. It is
      // mktemp, not $TMPDIR: TMPDIR is a macOS convention and is unset on the
      // Ubuntu runners.
      //
      // Built through the Makefile, not `go run` or a bare `go build`: the
      // contract's ldflags are what stamp version, commit, build time and the
      // UI hash into /__version, and handshake.spec.ts asserts all four.
      //
      // build-e2e swaps the radio for a scripted scanner (cmd/trellisd/
      // scanner_e2e.go) and nothing else: the runners have no Wi-Fi adapter.
      //
      // CI builds that binary on ubuntu-24.04 and runs the suite in a
      // Playwright image that has no Go. E2E_SKIP_BUILD=1 starts the binary
      // the daemon job already wrote; a local run builds through the Makefile.
      command: claimedDaemon(PORT, build),
      url: `${baseURL}/__version`,
      ignoreHTTPSErrors: true,
      reuseExistingServer: false,
      timeout: 180_000,
      stdout: 'pipe',
      stderr: 'pipe',
    },
    unclaimedDaemon(FIRST_RUN_PORTS.chromium),
    unclaimedDaemon(FIRST_RUN_PORTS.webkit),
    // a11y-setup.spec.ts claims this one from the keyboard, in chromium only.
    unclaimedDaemon(KEYBOARD_SETUP_PORT),
    // passkeys.spec.ts resets this one's password, so it is the spec's own.
    ownedDaemon(PASSKEY_PORT),
    // lockout.spec.ts locks password sign-in on this one for a quarter hour.
    ownedDaemon(LOCKOUT_PORT),
  ],
});

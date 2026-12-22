import { mkdirSync } from 'node:fs';
import path from 'node:path';
import { type APIRequestContext, test as base } from '@playwright/test';
import { E2E_PASSWORD, E2E_USERNAME } from './daemons';

export { expect } from '@playwright/test';

/** Logins a caller tries before giving up; at about a second apart, ample. */
const LOGIN_ATTEMPTS = 20;

/**
 * Opens a session of the caller's own on the main daemon.
 *
 * Every worker signs in from 127.0.0.1 at once, and the daemon allows one
 * client two concurrent password hashes and five attempts per window (a
 * success returns the budget). A refusal is 429; the caller waits its turn,
 * honouring Retry-After, as any client must.
 */
export async function signInByApi(request: APIRequestContext): Promise<void> {
  for (let attempt = 1; ; attempt++) {
    const response = await request.post('/api/v1/auth/login', {
      data: { username: E2E_USERNAME, password: E2E_PASSWORD },
    });
    if (response.ok()) {
      return;
    }
    if (response.status() !== 429 || attempt === LOGIN_ATTEMPTS) {
      throw new Error(`e2e login failed: ${response.status()} ${await response.text()}`);
    }
    const retryAfter = Number(response.headers()['retry-after'] ?? '1');
    await new Promise((resolve) => setTimeout(resolve, (retryAfter + Math.random()) * 1000));
  }
}

/**
 * Every daemon asks for a session (ADR-0012), so each spec starts signed in.
 *
 * One login per worker, not one per run: the access token lasts fifteen
 * minutes and the refresh token rotates on use, so a run-wide session shared
 * by parallel workers could have two of them refresh the same token at once,
 * and the daemon treats the second as theft. A worker runs one test at a time,
 * so its refreshes never race.
 */
export const test = base.extend<object, { workerStorageState: string }>({
  storageState: ({ workerStorageState }, use) => use(workerStorageState),
  workerStorageState: [
    async ({ browser }, use, workerInfo) => {
      const dir = path.join(workerInfo.project.outputDir, '.auth');
      mkdirSync(dir, { recursive: true });
      const file = path.join(dir, `worker-${workerInfo.parallelIndex}.json`);

      const context = await browser.newContext({
        baseURL: workerInfo.project.use.baseURL,
        ignoreHTTPSErrors: true,
        storageState: undefined,
      });
      await signInByApi(context.request);
      await context.storageState({ path: file });
      await context.close();
      await use(file);
    },
    { scope: 'worker' },
  ],
});

/**
 * The phone-width gate's setup-command (MustardSeedNetworks/.github
 * phone-width.yml): sign in to the daemon scripts/e2e-daemon.sh started and
 * write BASE_URL's session to STORAGE_STATE, so the gate visits each route
 * signed in rather than judging the sign-in screen.
 *
 *   node ui/e2e/phone-width-sign-in.ts RUN_DIR/password
 *
 * The browser comes from the gate's own Playwright, not ui/'s: the gate
 * installs a build for its pinned driver only and passes that driver's
 * node_modules as NODE_PATH, so require() is anchored there. Run under plain
 * `node`, which strips the types.
 */
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';
import process from 'node:process';

const { BASE_URL: baseURL, STORAGE_STATE: outPath, NODE_PATH: gateModules } = process.env;
const passwordFile = process.argv[2];
if (!baseURL || !outPath || !gateModules || !passwordFile) {
  process.stderr.write('BASE_URL, STORAGE_STATE, NODE_PATH and a password file are required\n');
  process.exit(2);
}
const { chromium } = createRequire(resolve(gateModules, '..', 'package.json'))(
  'playwright',
) as typeof import('playwright');

const browser = await chromium.launch();
try {
  const context = await browser.newContext({ baseURL, ignoreHTTPSErrors: true });
  const response = await context.request.post('/api/v1/auth/login', {
    data: { username: 'phone-width', password: readFileSync(passwordFile, 'utf8').trim() },
  });
  if (!response.ok()) {
    throw new Error(`phone-width sign-in failed: ${response.status()} ${await response.text()}`);
  }
  await context.storageState({ path: outPath });
} finally {
  await browser.close();
}

/**
 * The phone-width gate's setup-command (MustardSeedNetworks/.github
 * phone-width.yml): sign in to the daemon scripts/e2e-daemon.sh started, so
 * the gate visits each route signed in rather than judging the sign-in screen.
 *
 *   node ui/e2e/phone-width-sign-in.ts RUN_DIR/password
 *
 * Run under plain `node`, which strips the types.
 */
import { readFileSync } from 'node:fs';
import process from 'node:process';
import { loginViaApi } from '@mustardseednetworks/ui-shared/e2e/auth';
import { runPhoneWidthSetup } from '@mustardseednetworks/ui-shared/e2e/phoneWidth';

const passwordFile = process.argv[2];
if (!passwordFile) {
  process.stderr.write('a password file is required\n');
  process.exit(2);
}
const password = readFileSync(passwordFile, 'utf8').trim();

await runPhoneWidthSetup((context) =>
  loginViaApi(context.request, { username: 'phone-width', password }),
);

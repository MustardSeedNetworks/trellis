import { createHmac } from 'node:crypto';

/**
 * RFC 6238 codes for the E2E suite, as the operator's authenticator app makes
 * them: HMAC-SHA1 over the 30-second step, six digits.
 *
 * The daemon accepts a code from one step either side of its clock and each
 * step once per secret, so a test that enrols and then signs in must not reuse
 * the step the enrolment spent. nextCode moves past it.
 */
const STEP_SECONDS = 30;
const BASE32 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';

function decodeBase32(secret: string): Buffer {
  let bits = '';
  for (const char of secret.replace(/=+$/, '').toUpperCase()) {
    const value = BASE32.indexOf(char);
    if (value < 0) throw new Error(`not a base32 secret: ${char}`);
    bits += value.toString(2).padStart(5, '0');
  }
  const bytes: number[] = [];
  for (let i = 0; i + 8 <= bits.length; i += 8) {
    bytes.push(Number.parseInt(bits.slice(i, i + 8), 2));
  }
  return Buffer.from(bytes);
}

/** codeAt is secret's code for one time step. */
export function codeAt(secret: string, step: number): string {
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const mac = createHmac('sha1', decodeBase32(secret)).update(counter).digest();
  const offset = (mac.at(-1) ?? 0) & 0x0f;
  const value = mac.readUInt32BE(offset) & 0x7fffffff;
  return String(value % 1_000_000).padStart(6, '0');
}

function currentStep(): number {
  return Math.floor(Date.now() / 1000 / STEP_SECONDS);
}

/**
 * nextCode is a code the daemon will accept now from a step after `after`
 * (none spent yet: -1), and the step it came from. A step one ahead of the
 * clock is inside the daemon's skew, so this waits only when the last code
 * spent was already from the next step.
 */
export async function nextCode(
  secret: string,
  after = -1,
): Promise<{ code: string; step: number }> {
  for (;;) {
    const step = Math.max(after + 1, currentStep());
    if (step <= currentStep() + 1) return { code: codeAt(secret, step), step };
    await new Promise((resolve) => setTimeout(resolve, 1_000));
  }
}

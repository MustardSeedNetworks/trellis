import { randomBytes } from 'node:crypto';

/**
 * The unclaimed daemons first-run.spec.ts sets up, by Playwright project.
 * Claiming is one-shot, so the two browsers cannot share one.
 */
export const FIRST_RUN_PORTS = { chromium: 18447, webkit: 18448 } as const;

/** The claimed daemon passkeys.spec.ts enrols a passkey on and resets. */
export const PASSKEY_PORT = 18449;

/** The claimed daemon lockout.spec.ts locks password sign-in on. */
export const LOCKOUT_PORT = 18450;

/** The unclaimed daemon a11y-setup.spec.ts sets up from the keyboard. */
export const KEYBOARD_SETUP_PORT = 18451;

/**
 * The operator the main E2E daemon is set up with. The password is generated once
 * per run in the Playwright runner and inherited through the environment by
 * its workers and by the webServer command that runs `trellisd setup`, so no
 * credential is written into the repository.
 */
export const E2E_USERNAME = 'e2e-operator';

process.env.E2E_PASSWORD ??= randomBytes(18).toString('base64url');
export const E2E_PASSWORD: string = process.env.E2E_PASSWORD;

// jest-dom matchers (toBeInTheDocument and friends) for the component tests.
import '@testing-library/jest-dom/vitest';
import { installBrowserStubs } from '@mustardseednetworks/ui-shared/test/browserStubs';
import { installMissingKeyGate } from '@mustardseednetworks/ui-shared/test/i18nMissingKeyGate';
import { installProcessGuard } from '@mustardseednetworks/ui-shared/test/processGuard';
import { cleanup, configure } from '@testing-library/react';
import { afterEach } from 'vitest';
// Initialise i18next for the suite. Without it t() returns the bare key, so a
// test asserting on copy would silently assert on its absence — the failure
// mode that left niac's 492 tests unable to notice a wrecked locale file.
import i18n from '@/i18n';

// jsdom has no matchMedia (useTheme asks it for the OS colour scheme), no
// ResizeObserver (the shared tables, the modal body and cmdk construct one) and
// no scrollIntoView (cmdk scrolls the active item).
installBrowserStubs();

// A key that does not resolve renders raw in the UI; fail the test that drew it.
installMissingKeyGate(i18n);

// Files share a worker, so one that changes Node's process fails.
installProcessGuard();

// How long findBy and waitFor keep looking. The default second covers a render,
// not a page whose module is compiled on demand while other work has the
// machine; a wait still ends as soon as it is met.
configure({ asyncUtilTimeout: 10_000 });

// This project runs vitest with globals: false, so testing-library's automatic
// cleanup never registers itself — it hooks a global afterEach that does not
// exist here. Without this, renders accumulate across tests in a file and
// queries fail with "found multiple elements" for markup that is correct.
afterEach(cleanup);

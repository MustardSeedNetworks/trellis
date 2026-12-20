/**
 * localStorage that never throws (ui-shared): a browser with site data blocked
 * throws on every read and write, which would take the shell down from a
 * remembered preference.
 */
import { createSafeStorage } from '@mustardseednetworks/ui-shared/storage';

export const { getItem: safeGetItem, setItem: safeSetItem } = createSafeStorage(
  (access, key, error) => console.warn(`localStorage ${access} refused`, key, error),
);

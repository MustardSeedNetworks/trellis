/**
 * Trellis's theme store over the shared one. One module-level store, so the
 * rail's quick toggle and the Settings control read the same state and cannot
 * fight over the `dark` class (trellis#472). main.tsx paints the stored choice
 * with `themeStore.applyStoredTheme()` before React mounts.
 */
import {
  createThemeStore,
  type ThemeState,
  useTheme as useSharedTheme,
} from '@mustardseednetworks/ui-shared/themeStore';

export const themeStore = createThemeStore({ storageKey: 'trellis-theme' });

export const useTheme = (): ThemeState => useSharedTheme(themeStore);

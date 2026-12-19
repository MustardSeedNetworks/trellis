/**
 * Trellis's wiring of the shared theme store (UI-TRL-1, trellis#472): the dark
 * palette was written and never applied, so these assert that something puts
 * the `dark` class on the document element, under trellis's storage key, and
 * that both readers share one store. The store's own mechanics are tested in
 * roots.
 */
import { setSystemColorScheme } from '@mustardseednetworks/ui-shared/test/browserStubs';
import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { themeStore, useTheme } from './useTheme';

const STORAGE_KEY = 'trellis-theme';

beforeEach(() => {
  window.localStorage.clear();
  document.documentElement.classList.remove('dark');
  setSystemColorScheme('light');
});

afterEach(() => {
  document.documentElement.classList.remove('dark');
});

describe('useTheme', () => {
  it('follows a dark OS with no stored preference', () => {
    setSystemColorScheme('dark');

    const { result } = renderHook(() => useTheme());

    expect(result.current.theme).toBe('system');
    expect(result.current.isDark).toBe(true);
    expect(document.documentElement.classList.contains('dark')).toBe(true);
  });

  it('persists a toggle under the trellis key so the choice survives a reload', () => {
    const { result, unmount } = renderHook(() => useTheme());

    act(() => {
      result.current.toggleTheme();
    });

    expect(window.localStorage.getItem(STORAGE_KEY)).toBe('dark');

    unmount();
    document.documentElement.classList.remove('dark');
    const remounted = renderHook(() => useTheme());

    expect(remounted.result.current.isDark).toBe(true);
    expect(document.documentElement.classList.contains('dark')).toBe(true);
  });

  it('keeps two readers on one store, so the rail toggle and Settings cannot drift', () => {
    const rail = renderHook(() => useTheme());
    const settings = renderHook(() => useTheme());

    act(() => {
      settings.result.current.setTheme('dark');
    });

    expect(rail.result.current.theme).toBe('dark');

    act(() => {
      rail.result.current.toggleTheme();
    });

    expect(settings.result.current.theme).toBe('light');
    expect(document.documentElement.classList.contains('dark')).toBe(false);
  });
});

describe('themeStore.applyStoredTheme', () => {
  it('paints the stored choice before React mounts, so the sign-in screen matches', () => {
    window.localStorage.setItem(STORAGE_KEY, 'dark');

    themeStore.applyStoredTheme();

    expect(document.documentElement.classList.contains('dark')).toBe(true);
  });
});

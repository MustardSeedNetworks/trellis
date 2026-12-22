/**
 * The rail's shape, as the owner approved it on 2026-11-30: Surveys, Coverage,
 * Live scan, Reports, with a group header only over a group of two or more.
 * Health follows in a group of its own: it is about the daemon, not a survey.
 * Import is an action on Surveys, so it has no entry; the Capture, Analysis and
 * Deliver headers each sat over one or two links and named nothing.
 */
import { renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useNavGroups } from '@/navGroups';
import { usePages } from '@/pageRegistry';

describe('useNavGroups', () => {
  it('lists the rail in order, with Live named for what it does', () => {
    const { result } = renderHook(() => useNavGroups());

    expect(
      result.current.flatMap((group) => group.items.map((item) => [item.label, item.path])),
    ).toEqual([
      ['Surveys', '/'],
      ['Coverage', '/coverage'],
      ['Live scan', '/live'],
      ['Reports', '/reports'],
      ['Health', '/health'],
    ]);
  });

  it('has no Import entry and no Capture, Analysis or Deliver header', () => {
    const { result } = renderHook(() => useNavGroups());

    const paths = result.current.flatMap((group) => group.items.map((item) => item.path));
    expect(paths).not.toContain('/import');
    const labels = result.current.map((group) => group.label);
    for (const retired of ['Capture', 'Analysis', 'Deliver']) {
      expect(labels).not.toContain(retired);
    }
  });

  it('puts a header only over a group of two or more items', () => {
    const { result } = renderHook(() => useNavGroups());

    for (const group of result.current) {
      if (group.label !== undefined) {
        expect(group.items.length, `${group.label} header over one item`).toBeGreaterThanOrEqual(2);
      }
    }
  });

  it('gives a page the kicker of its rail group, or none', () => {
    const { result: nav } = renderHook(() => useNavGroups());
    const { result: pages } = renderHook(() => usePages());

    for (const page of pages.current) {
      const group = nav.current.find((g) => g.items.some((item) => item.path === page.path));
      expect(page.kicker, `${page.path} kicker`).toBe(group?.label);
    }
  });
});

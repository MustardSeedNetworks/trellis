import { renderHook } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useTableLabels } from './useTableLabels';

describe('useTableLabels', () => {
  it('reads every DataTable label from the common catalogue', () => {
    const { result } = renderHook(() => useTableLabels<{ id: string }>());
    const labels = result.current;

    expect(labels.selectAll).toBe('Select all rows');
    expect(labels.selectRow?.({ id: 'a' })).toBe('Select row');
    expect(labels.pageStatus?.(2, 5, 48)).toBe('Page 2 of 5 (48 rows)');
    expect(labels.nextPage).toBe('Next page');
  });
});

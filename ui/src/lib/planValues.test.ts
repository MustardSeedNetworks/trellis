import { describe, expect, it } from 'vitest';
import { markAt, placeValues } from './planValues';

const PLAN = { width: 400, height: 300 };
const RADIUS = 9;
const mark = (x: number, y: number) => ({ x, y, text: '-52.0 dBm' });
const placedAt = (marks: ReturnType<typeof mark>[], shown?: number) => [
  ...placeValues(marks, RADIUS, PLAN, shown).keys(),
];

describe('placeValues', () => {
  it('puts a value on the right, and on the left at the right edge', () => {
    const placed = placeValues([mark(100, 100), mark(390, 200)], RADIUS, PLAN);
    expect(placed.get(0)?.dx).toBe(14);
    expect(placed.get(1)?.dx).toBeLessThan(-14);
  });

  it('keeps a value inside the plan at its top and bottom', () => {
    const placed = placeValues([mark(100, 0), mark(200, 300)], RADIUS, PLAN);
    expect(placed.get(0)?.dy).toBe(11);
    expect(placed.get(1)?.dy).toBe(-3);
  });

  it('leaves out a value that would cover a neighbour', () => {
    expect(placedAt([mark(100, 100), mark(130, 100), mark(160, 100)])).toEqual([0, 2]);
  });

  it('places the asked-for value first, and the others around it', () => {
    expect(placedAt([mark(100, 100), mark(130, 100), mark(160, 100)], 1)).toEqual([1, 0]);
  });
});

describe('markAt', () => {
  const marks = [mark(100, 100), mark(110, 100), mark(110, 100)];

  it('finds the nearest mark within a finger, the later of two at one spot', () => {
    expect(markAt(marks, { x: 102, y: 100 })).toBe(0);
    expect(markAt(marks, { x: 109, y: 100 })).toBe(2);
    expect(markAt(marks, { x: 123, y: 100 })).toBeUndefined();
  });
});

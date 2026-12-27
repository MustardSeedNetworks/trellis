import { create } from '@bufbuild/protobuf';
import { timestampFromMs } from '@bufbuild/protobuf/wkt';
import { expect, it } from 'vitest';
import { SurveySampleSchema } from '@/gen/trellis/survey/v1/survey_pb';
import { pinKeysOf } from './pinKeys';

function pin(x: number, atMs?: number) {
  return create(SurveySampleSchema, {
    x,
    y: 80,
    ...(atMs === undefined ? {} : { capturedAt: timestampFromMs(atMs) }),
  });
}

it('tells the points of an imported file apart, also those alike in time and place', () => {
  const pins = [pin(120, 1_000), pin(120, 1_000), pin(120), pin(120), pin(130)];

  expect(new Set(pinKeysOf(pins)).size).toBe(pins.length);
});

it('keeps the key of a point when another is added', () => {
  const before = [pin(120, 1_000), pin(120, 2_000)];

  expect(pinKeysOf([...before, pin(120, 2_000)]).slice(0, 2)).toEqual(pinKeysOf(before));
});

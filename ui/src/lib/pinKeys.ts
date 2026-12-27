import { timestampMs } from '@bufbuild/protobuf/wkt';
import type { SurveySample } from '@/gen/trellis/survey/v1/survey_pb';

/**
 * Capture time plus position identifies a point that was measured here: a scan
 * takes seconds. Points of an imported file can share both, or have no time, so
 * those that are alike are numbered in the order of the file, which is fixed.
 */
export function pinKeysOf(pins: SurveySample[]): string[] {
  const seen = new Map<string, number>();
  return pins.map((pin) => {
    const key = `${pin.capturedAt ? timestampMs(pin.capturedAt) : ''}:${pin.x}:${pin.y}`;
    const alike = seen.get(key) ?? 0;
    seen.set(key, alike + 1);
    return `${key}:${alike}`;
  });
}

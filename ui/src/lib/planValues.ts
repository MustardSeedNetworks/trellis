/** Which of a floor plan's points have room for their value, in the pixels the plan is drawn at. */

export interface PlanMark {
  x: number;
  y: number;
  text: string;
}

export interface PlacedValue {
  /** The text's left edge and baseline, from the mark. */
  dx: number;
  dy: number;
}

interface Box {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

/** The advance of one JetBrains Mono character at the 12px the values are drawn in. */
const CHAR_WIDTH = 7.2;
const LINE_HEIGHT = 14;
const BASELINE = 11;
const GAP = 5;

/** A finger's reach around a point: the 24px target of WCAG 2.5.8. */
const REACH = 12;

function overlap(a: Box, b: Box): boolean {
  return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
}

/**
 * Places each value beside its mark, on the right or else on the left. One that
 * would cover another value or mark, or leave the plan, is left out. The mark at
 * `shown` comes first and always gets its value.
 */
export function placeValues(
  marks: readonly PlanMark[],
  radius: number,
  plan: { width: number; height: number },
  shown?: number,
): Map<number, PlacedValue> {
  const placed = new Map<number, PlacedValue>();
  const boxes: Box[] = [];

  function place(mark: PlanMark, index: number) {
    const width = mark.text.length * CHAR_WIDTH;
    const top = Math.min(Math.max(mark.y - LINE_HEIGHT / 2, 0), plan.height - LINE_HEIGHT);
    for (const dx of [radius + GAP, -radius - GAP - width]) {
      const left = mark.x + dx;
      const box = { left, top, right: left + width, bottom: top + LINE_HEIGHT };
      const free =
        index === shown ||
        (!boxes.some((other) => overlap(box, other)) &&
          !marks.some(
            (other, at) =>
              at !== index &&
              overlap(box, {
                left: other.x - radius,
                top: other.y - radius,
                right: other.x + radius,
                bottom: other.y + radius,
              }),
          ));
      if (box.left >= 0 && box.right <= plan.width && free) {
        boxes.push(box);
        placed.set(index, { dx, dy: top + BASELINE - mark.y });
        return;
      }
    }
  }

  const first = shown === undefined ? undefined : marks[shown];
  if (first && shown !== undefined) {
    place(first, shown);
  }
  marks.forEach((mark, index) => {
    if (index !== shown) {
      place(mark, index);
    }
  });
  return placed;
}

/** The mark a pointer or the cursor is on. Of two at one spot it is the later, which is drawn on top. */
export function markAt(
  marks: readonly { x: number; y: number }[],
  point: { x: number; y: number },
): number | undefined {
  let nearest: number | undefined;
  let least = REACH;
  marks.forEach((mark, index) => {
    const distance = Math.hypot(mark.x - point.x, mark.y - point.y);
    if (distance <= least) {
      nearest = index;
      least = distance;
    }
  });
  return nearest;
}

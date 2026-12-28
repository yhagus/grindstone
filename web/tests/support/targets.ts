import { expect } from "@playwright/test";
import type { Locator } from "@playwright/test";

/**
 * Expects each to be large enough for a finger, and none to share a place with another one. The handles over the
 * ends of a long bar are the only ones that lie on their own bar.
 */
export async function expectTouchTargets(targets: Locator): Promise<void> {
  const boxes = await targets.evaluateAll((elements) =>
    elements.map((element) => {
      const { left, top, right, bottom } = element.getBoundingClientRect();
      const { place } = element.closest<HTMLElement>("[data-place]")?.dataset ?? {};
      return { left, top, right, bottom, place, isHandle: element.matches("[data-end]") };
    }),
  );
  expect(boxes).not.toHaveLength(0);
  expect(
    Math.min(...boxes.map(({ left, right }) => Math.round(right - left))),
  ).toBeGreaterThanOrEqual(44);
  expect(
    Math.min(...boxes.map(({ top, bottom }) => Math.round(bottom - top))),
  ).toBeGreaterThanOrEqual(44);
  const shared = boxes.flatMap((one, index) =>
    boxes.slice(index + 1).filter((other) => {
      const width = Math.min(one.right, other.right) - Math.max(one.left, other.left);
      const height = Math.min(one.bottom, other.bottom) - Math.max(one.top, other.top);
      const isOnOwnBar =
        one.place === other.place && one.isHandle !== other.isHandle && one.place !== undefined;
      // Fractions of a pixel come from rounding.
      return width > 1 && height > 1 && !isOnOwnBar;
    }),
  );
  expect(shared).toEqual([]);
}

import { expect } from "@playwright/test";
import type { CDPSession, Locator, Page } from "@playwright/test";

export function dayCell(page: Page, day: string): Locator {
  return page.locator(`[role=gridcell][data-day="${day}"]`);
}

/** The bar of a work item in a week that it begins or goes on in, by the first of its days there. */
export function barOn(page: Page, day: string, title: string): Locator {
  return dayCell(page, day).getByRole("link", { name: new RegExp(`^ATL-\\d+: ${title}, `) });
}

async function centerOf(target: Locator): Promise<{ x: number; y: number }> {
  const box = await target.boundingBox();
  if (!box) throw new Error("It is not on the page.");
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

export async function drag(page: Page, dragged: Locator, target: Locator): Promise<void> {
  await dragged.scrollIntoViewIfNeeded();
  const from = await centerOf(dragged);
  const to = await centerOf(target);
  await page.mouse.move(from.x, from.y);
  await page.mouse.down();
  await page.mouse.move(to.x, to.y, { steps: 8 });
  await page.mouse.up();
}

/** Holds a finger on `dragged` until it can be dragged, and leads it to `target`. */
export async function dragByTouch(
  client: CDPSession,
  dragged: Locator,
  target: Locator,
): Promise<void> {
  // The notice about the lost live connection can cover what is at the bottom of the screen.
  await dragged.evaluate((element) => element.scrollIntoView({ block: "center" }));
  const from = await centerOf(dragged);
  const to = await centerOf(target);
  const touch = (
    type: "touchStart" | "touchMove" | "touchEnd",
    points: { x: number; y: number }[],
  ) => client.send("Input.dispatchTouchEvent", { type, touchPoints: points });
  await touch("touchStart", [from]);
  await expect(dragged.page().locator("p.fixed")).toBeVisible();
  for (const part of [0.25, 0.5, 0.75, 1]) {
    await touch("touchMove", [
      { x: from.x + (to.x - from.x) * part, y: from.y + (to.y - from.y) * part },
    ]);
  }
  await touch("touchEnd", []);
}

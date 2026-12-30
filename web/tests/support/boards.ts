import { expect } from "@playwright/test";
import type { Browser, Locator, Page } from "@playwright/test";

import type { Account } from "./accounts";
import { expectSubscribed, watchLiveLine } from "./liveUpdates";
import type { LiveLine } from "./liveUpdates";
import { submitSignInForm } from "./signIn";

/** The workflow of a team that tests what it delivers. Work can start only in Pending. */
export const TEST_STATUSES = [
  { name: "Pending", effect: "not_started" },
  { name: "In Progress", effect: "in_progress" },
  { name: "Ready to Test", effect: "in_progress" },
  { name: "Done", effect: "completed" },
] as const;

interface SignInText {
  locale: string;
  password: string;
  signIn: string;
}

/** Signs the user in and opens the page in a browser of their own, once changes arrive there. */
export async function openLive(
  browser: Browser,
  user: Account,
  path: string,
  text: SignInText,
  options: { hasTouch?: boolean; viewport?: { width: number; height: number } } = {},
): Promise<{ page: Page; line: LiveLine }> {
  const context = await browser.newContext({ locale: text.locale, ...options });
  const page = await context.newPage();
  const line = await watchLiveLine(page);
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page).toHaveURL("/");
  await page.goto(path);
  await expectSubscribed(line);
  return { page, line };
}

export function columnOf(page: Page, name: string): Locator {
  return page.getByRole("main").getByRole("region", { name, exact: true });
}

/** The titles of the cards in the column, from top to bottom. */
export function cardsIn(page: Page, name: string): Locator {
  return columnOf(page, name).locator("[data-item-id]");
}

export function cardOf(page: Page, title: string): Locator {
  const link = page.locator("[data-item-id]", { hasText: title });
  return page.getByRole("main").getByRole("listitem").filter({ has: link });
}

/**
 * Presses the card and brings it over the column, without letting it go. `dragged` is its title, or the card
 * itself where the title is in several columns.
 */
export async function dragOver(
  page: Page,
  dragged: string | Locator,
  column: string,
): Promise<void> {
  const card = typeof dragged === "string" ? cardOf(page, dragged) : dragged;
  await card.scrollIntoViewIfNeeded();
  const start = await centerOf(card);
  const end = await centerOf(columnOf(page, column));
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(end.x, end.y, { steps: 5 });
}

export async function dragCard(
  page: Page,
  dragged: string | Locator,
  column: string,
): Promise<void> {
  await dragOver(page, dragged, column);
  await page.mouse.up();
}

function isInMiddle(shown: Element): boolean {
  const { left, right } = shown.getBoundingClientRect();
  return left < window.innerWidth / 2 && right > window.innerWidth / 2;
}

/**
 * The same with a finger, which holds the card, then goes to the right edge of the screen and waits there until
 * the Board has scrolled the column to the middle.
 */
export async function dragByTouch(page: Page, title: string, column: string): Promise<void> {
  // A card takes the finger once it knows where it can go, and then has the button for its moves.
  const move = cardOf(page, title).getByRole("button", { name: /^(Move|Pindahkan) / });
  await expect(move).toBeVisible();
  await cardOf(page, title).scrollIntoViewIfNeeded();
  const start = await centerOf(cardOf(page, title));
  const width = page.viewportSize()?.width ?? 0;
  const [edge, middle] = [width - 24, width / 2].map((x) => ({ x, y: start.y }));
  const devtools = await page.context().newCDPSession(page);
  const touch = (type: "touchStart" | "touchMove" | "touchEnd", points: (Point | undefined)[]) =>
    devtools.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: points.flatMap((at) => at ?? []),
    });
  await touch("touchStart", [start]);
  // The other columns say what they take once the finger has held still long enough.
  await expect(columnOf(page, column)).toHaveAttribute("data-drop", "open");
  await touch("touchMove", [middle]);
  await touch("touchMove", [edge]);
  await expect
    .poll(() => columnOf(page, column).evaluate(isInMiddle), { intervals: [20] })
    .toBe(true);
  await touch("touchMove", [middle]);
  await expect(columnOf(page, column)).toHaveAttribute("data-over", "true");
  await touch("touchEnd", []);
}

interface Point {
  x: number;
  y: number;
}

export async function centerOf(shown: Locator): Promise<Point> {
  const box = await shown.boundingBox();
  if (!box) throw new Error("It is not on the page.");
  return { x: box.x + box.width / 2, y: box.y + Math.min(box.height / 2, 60) };
}

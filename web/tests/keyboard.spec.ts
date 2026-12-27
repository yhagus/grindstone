import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { LANGUAGES, signInWithBothIdentities } from "./support/dashboards";

const MOST_STEPS = 15;
const NARROW_SCREEN = { width: 320, height: 640 };

/** Presses Tab until `target` has the focus, as a user without a mouse does. */
async function tabTo(page: Page, target: Locator): Promise<void> {
  for (let step = 0; step < MOST_STEPS; step++) {
    await page.keyboard.press("Tab");
    if (await target.evaluate((element) => element === document.activeElement)) return;
  }
  throw new Error(`Tab did not reach ${target}.`);
}

/** Expects that nothing sticks out of the screen, where only scrolling sideways would show it. */
async function expectToFit(page: Page): Promise<void> {
  const width = await page.evaluate(() => document.documentElement.scrollWidth);
  expect(width).toBeLessThanOrEqual(NARROW_SCREEN.width);
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale, viewport: NARROW_SCREEN });

    test("resumes a link, chooses, switches and signs out by keyboard on a narrow screen", async ({
      page,
      request,
    }) => {
      const account = await createUser(request, ["user", "admin"]);
      const main = page.getByRole("main");
      await page.goto("/admin?from=bookmark");
      await expect(page.getByRole("heading", { name: text.signIn })).toBeVisible();
      await expectToFit(page);

      await tabTo(page, page.getByLabel("Email"));
      await page.keyboard.type(account.email);
      await page.keyboard.press("Tab");
      await page.keyboard.type(account.password);
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: text.choose })).toBeVisible();
      await expect(main).toBeFocused();
      await expectToFit(page);
      await page.keyboard.press("Tab");
      await expect(page.getByRole("button", { name: text.staff })).toBeFocused();
      await page.keyboard.press("Tab");
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(page).toHaveURL("/admin?from=bookmark");
      await expect(main).toBeFocused();
      await expectToFit(page);
      await page.keyboard.press("Tab");
      await expect(page.getByRole("button", { name: text.signOut })).toBeFocused();

      await tabTo(page, page.getByRole("button", { name: text.switchToStaff }));
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(main).toBeFocused();
      await expectToFit(page);
      await tabTo(page, page.getByRole("button", { name: text.signOut }));
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: text.signIn })).toBeVisible();
      await expect(main.getByRole("status")).toHaveText(text.signedOut);
      await expect(main).toBeFocused();
      await expectToFit(page);
    });

    test("moves the focus into the dashboard that another tab switched to", async ({
      page,
      context,
      request,
    }) => {
      await signInWithBothIdentities(page, request, text);
      const other = await context.newPage();
      await other.goto("/choose");
      await other.getByRole("button", { name: text.staff }).focus();

      await page.getByRole("button", { name: text.administrator }).click();

      await expect(other.getByRole("heading", { name: text.administrator })).toBeVisible();
      await expect(other.getByRole("main")).toBeFocused();
    });
  });
}

test("leaves the focus alone when the application opens", async ({ page }) => {
  await page.goto("/login");
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();

  await page.keyboard.press("Tab");

  await expect(page.getByRole("link", { name: "Skip to content" })).toBeFocused();
});

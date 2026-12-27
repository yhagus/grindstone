import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { LANGUAGES, signInWithBothIdentities } from "./support/dashboards";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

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

      const userMenu = page.getByRole("button", { name: text.account });
      await tabTo(page, userMenu);
      await page.keyboard.press("Enter");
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

    test("switches the workspace by keyboard on a narrow screen", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const atlas = await createWorkspace(request, owner, `Atlas ${"and a long name ".repeat(6)}`);
      const borealis = await createWorkspace(request, owner, "Borealis");
      const main = page.getByRole("main");
      await page.goto(`/${atlas.slug}`);
      await submitSignInForm(page, owner, text);
      await expect(main).toBeFocused();
      const switcher = page.getByRole("navigation", { name: text.workspaceSwitcher });
      const toggle = switcher.getByRole("button", { name: text.workspace });

      await tabTo(page, toggle);
      await page.keyboard.press("Enter");
      await expect(switcher.getByRole("link")).toHaveCount(2);
      await expectToFit(page);
      await page.keyboard.press("Tab");
      await expect(switcher.getByRole("link", { name: "Atlas" })).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(switcher.getByRole("link")).toHaveCount(0);
      await expect(toggle).toBeFocused();

      await page.keyboard.press("Space");
      await expect(switcher.getByRole("link")).toHaveCount(2);
      await tabTo(page, switcher.getByRole("link", { name: "Borealis" }));
      await expect(switcher.getByRole("link", { name: "Borealis" })).toBeInViewport({ ratio: 1 });
      await page.keyboard.press("Enter");

      await expect(page.getByRole("heading", { name: "Borealis" })).toBeVisible();
      await expect(page).toHaveURL(`/${borealis.slug}`);
      await expect(main).toBeFocused();
      await expect(switcher.getByRole("link")).toHaveCount(0);
      await expectToFit(page);

      await tabTo(page, toggle);
      await page.keyboard.press("Enter");
      await expect(switcher.getByRole("link")).toHaveCount(2);
      await tabTo(page, page.getByRole("button", { name: text.account }));
      await expect(switcher.getByRole("link")).toHaveCount(0);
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

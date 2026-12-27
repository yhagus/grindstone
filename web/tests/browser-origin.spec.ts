import { expect, test } from "@playwright/test";
import type { Page, Response } from "@playwright/test";

import { administrator, apiUrl } from "./support/environment";
import { expectSignedOutForGood, REFRESH_URL, expectSignedOut } from "./support/session";
import { signIn } from "./support/signIn";

// The journey through whatever addresses the application and the API have: one shared origin, or a
// host for each. Every request below must reach the address in E2E_API_URL.

test("keeps one session from sign-in to sign-out", async ({ page }) => {
  await signIn(page, administrator);

  // Each reload drops the access token, so the second one also proves that the browser accepted the
  // refresh cookie that the first renewal replaced.
  expect((await reloadAndRenew(page)).status()).toBe(200);
  await expectAdministratorsDashboard(page);
  expect((await reloadAndRenew(page)).status()).toBe(200);
  await expectAdministratorsDashboard(page);

  await page.getByRole("button", { name: "Sign out" }).click();
  await expectSignedOut(page);
  await expect(page.getByRole("main").getByRole("status")).toHaveText("You are signed out.");
  await expectSignedOutForGood(page);
});

test("gets the API's own error for an unknown API path", async ({ request }) => {
  const response = await request.get(`${apiUrl}/api/v1/no-such-operation`);

  expect(response.status()).toBe(404);
  expect(await response.json()).toMatchObject({ errorCode: "NOT_FOUND" });
});

async function reloadAndRenew(page: Page): Promise<Response> {
  const renewal = page.waitForResponse(REFRESH_URL);
  await page.reload();
  return renewal;
}

async function expectAdministratorsDashboard(page: Page): Promise<void> {
  await expect(page).toHaveURL("/admin");
  await expect(page.getByRole("region", { name: "Your profile" })).toContainText(
    administrator.email,
  );
}

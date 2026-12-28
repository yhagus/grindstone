import { expect, test } from "@playwright/test";

import { openUserMenu } from "../support/dashboards";
import { apiUrl } from "../support/environment";
import { submitSignInForm } from "../support/signIn";

// These need a user with both identities who also has a session through a provider that permits Staff
// alone. No external provider exists yet, so the test starts from the refresh cookie of that session.

const {
  E2E_TWO_PROVIDERS_EMAIL: email = "",
  E2E_TWO_PROVIDERS_PASSWORD: password = "",
  E2E_FIXTURE_REFRESH_TOKEN: refreshToken = "",
} = process.env;

test("offers a person only what each sign-in permits", async ({ page, context }) => {
  await context.addCookies([
    {
      name: "refresh_token",
      value: refreshToken,
      domain: new URL(apiUrl).hostname,
      path: "/api/v1/auth",
      httpOnly: true,
      sameSite: "Strict",
    },
  ]);

  const visited: string[] = [];
  page.on("framenavigated", (frame) => visited.push(new URL(frame.url()).pathname));
  for (const link of ["/admin", "/login?redirect=/admin", "/"]) {
    await page.goto(link);
    await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
    await expect(page).toHaveURL("/");
  }
  expect(visited).not.toContain("/choose");
  await expect(page.getByRole("region", { name: "Your profile" })).toContainText(email);
  await openUserMenu(page);
  await expect(page.getByRole("button", { name: "Switch to Administrator" })).toBeHidden();
  await page.keyboard.press("Escape");
  await page.getByRole("combobox", { name: "Language" }).selectOption("Bahasa Indonesia");
  await expect(page.getByRole("heading", { name: "Dasbor Staf" })).toBeVisible();
  await openUserMenu(page);
  await expect(page.getByRole("button", { name: "Beralih ke Administrator" })).toBeHidden();
  await page.keyboard.press("Escape");
  await page.getByRole("combobox", { name: "Bahasa" }).selectOption("English");

  const refusal = await page.evaluate(async () => {
    const { error, response } = await window.useNuxtApp().$api.POST("/api/v1/auth/identity", {
      body: { identityType: "administrator" },
    });
    return { status: response.status, errorCode: error?.errorCode };
  });
  expect(refusal).toEqual({ status: 403, errorCode: "AUTH_IDENTITY_UNAVAILABLE" });

  await page.getByRole("main").getByRole("button", { name: "Sign out" }).click();
  await submitSignInForm(page, { email, password });
  await page.getByRole("button", { name: "Administrator dashboard" }).click();
  await expect(page.getByRole("heading", { name: "Administrator dashboard" })).toBeVisible();
  await openUserMenu(page);
  await expect(page.getByRole("button", { name: "Switch to Staff" })).toBeVisible();
});

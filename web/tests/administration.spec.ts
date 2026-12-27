import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { administrator, webUrl } from "./support/environment";
import { signIn, submitSignInForm } from "./support/signIn";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    navigation: "Administration",
    overview: "Overview",
    authentication: "Authentication",
    administrator: "Administrator dashboard",
    staff: "Staff dashboard",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    navigation: "Administrasi",
    overview: "Ikhtisar",
    authentication: "Autentikasi",
    administrator: "Dasbor Administrator",
    staff: "Dasbor Staf",
  },
];

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("moves between the pages of administration", async ({ page }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      const navigation = page.getByRole("navigation", { name: text.navigation });
      const overview = navigation.getByRole("link", { name: text.overview });
      const authentication = navigation.getByRole("link", { name: text.authentication });
      await expect(overview).toHaveAttribute("aria-current", "page");

      await authentication.click();
      await expect(page).toHaveURL("/admin/authentication");
      await expect(page).toHaveTitle(`${text.authentication} - Web application`);
      await expect(page.getByRole("heading", { name: text.authentication })).toBeVisible();
      await expect(authentication).toHaveAttribute("aria-current", "page");

      await overview.click();
      await expect(page.getByRole("heading", { name: text.administrator })).toBeVisible();
    });

    test("keeps Staff out of the page and the operation", async ({ page, request }) => {
      const staff = await createUser(request, ["user"]);
      await page.goto("/login?redirect=/admin/authentication");
      await submitSignInForm(page, staff, text);

      await expect(page.getByRole("heading", { name: text.staff })).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("link", { name: text.authentication })).toBeHidden();

      const refusals = await page.evaluate(async () => {
        const { $api } = window.useNuxtApp();
        const path = "/api/v1/settings/admission";
        const body = {
          registrationMode: "open" as const,
          approvedDomains: [],
          localSignInEnabled: true,
        };
        const answers = [await $api.GET(path), await $api.PUT(path, { body })];
        return answers.map(({ error, response }) => [response.status, error?.errorCode]);
      });
      expect(refusals).toEqual([
        [403, "AUTH_FORBIDDEN"],
        [403, "AUTH_FORBIDDEN"],
      ]);
    });
  });
}

test("says why the settings did not load and tries again", async ({ page }) => {
  await signIn(page, administrator);
  await page.route("**/api/v1/settings/admission", (route) => route.abort());
  await page.getByRole("link", { name: "Authentication" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toHaveText(
    "The server could not be reached. Check your connection and try again.",
  );

  // A role for administration can come without the permission to read the settings.
  await page.route("**/api/v1/settings/admission", (route) =>
    route.fulfill({
      status: 403,
      headers: {
        "Access-Control-Allow-Origin": webUrl,
        "Access-Control-Allow-Credentials": "true",
      },
      json: { statusCode: 403, errorCode: "AUTH_FORBIDDEN", message: "Forbidden" },
    }),
  );
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("main").getByRole("alert")).toHaveText(
    "You do not have permission for this. Ask an administrator for access.",
  );

  await page.unroute("**/api/v1/settings/admission");
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("radiogroup", { name: "Who can register" })).toBeVisible();
});

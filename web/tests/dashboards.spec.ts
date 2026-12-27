import { expect, test } from "@playwright/test";

import { createUser, createVerifiedAccount, replaceRoles } from "./support/accounts";
import { administrator, webUrl } from "./support/environment";
import { openPublicPage } from "./support/session";
import { signIn, submitSignInForm } from "./support/signIn";

const LANGUAGES = [
  {
    locale: "en-US",
    language: "en",
    password: "Password",
    signIn: "Sign in",
    staff: "Staff dashboard",
    administrator: "Administrator dashboard",
    profile: "Your profile",
    choose: "Choose a dashboard",
    signOut: "Sign out",
    signedOut: "You are signed out.",
    noIdentity: "Your account has no access to a dashboard. Ask an administrator for access.",
  },
  {
    locale: "id-ID",
    language: "id",
    password: "Kata sandi",
    signIn: "Masuk",
    staff: "Dasbor Staf",
    administrator: "Dasbor Administrator",
    profile: "Profil Anda",
    choose: "Pilih dasbor",
    signOut: "Keluar",
    signedOut: "Anda sudah keluar.",
    noIdentity: "Akun Anda tidak memiliki akses ke dasbor. Minta akses kepada administrator.",
  },
];

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("opens the Staff dashboard for a Staff user and keeps it", async ({ page, request }) => {
      const account = await createVerifiedAccount(request);
      const heading = page.getByRole("heading", { name: text.staff });

      await page.goto("/login");
      await submitSignInForm(page, account, text);
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("region", { name: text.profile })).toContainText(account.email);
      await expect(page.locator("html")).toHaveAttribute("lang", text.language);

      await page.reload();
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/");

      await page.goto("/admin");
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/");
    });

    test("opens administration for the seeded Administrator and keeps it", async ({ page }) => {
      const heading = page.getByRole("heading", { name: text.administrator });

      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/admin");
      await expect(page.getByRole("region", { name: text.profile })).toContainText(
        administrator.email,
      );

      await page.reload();
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/admin");

      await page.goto("/");
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/admin");
    });

    test("holds a user with both identities until they choose", async ({ page, request }) => {
      const account = await createUser(request, ["user", "admin"]);
      const heading = page.getByRole("heading", { name: text.choose });

      await page.goto("/login");
      await submitSignInForm(page, account, text);
      await expect(heading).toBeVisible();
      await expect(page).toHaveURL("/choose");

      for (const { address, choice } of [
        { address: "/admin", choice: "/choose?redirect=/admin" },
        { address: "/", choice: "/choose" },
        { address: "/login", choice: "/choose" },
      ]) {
        await page.goto(address);
        await expect(heading).toBeVisible();
        await expect(page).toHaveURL(choice);
      }

      const refusal = await page.evaluate(async () => {
        const { error, response } = await window.useNuxtApp().$api.GET("/api/v1/users");
        return { status: response.status, errorCode: error?.errorCode };
      });
      expect(refusal).toEqual({ status: 403, errorCode: "AUTH_IDENTITY_REQUIRED" });

      await page.getByRole("button", { name: text.signOut }).click();
      await expect(page.getByRole("heading", { name: text.signIn })).toBeVisible();
      await expect(page.getByRole("main").getByRole("status")).toHaveText(text.signedOut);
    });

    // No public operation can take every identity from an account yet, so the answer is made up.
    test("explains that an account has no dashboard", async ({ page }) => {
      await page.route("**/api/v1/auth/login", (route) =>
        route.fulfill({
          status: 403,
          headers: {
            "Access-Control-Allow-Origin": webUrl,
            "Access-Control-Allow-Credentials": "true",
          },
          json: { statusCode: 403, errorCode: "AUTH_NO_IDENTITY", message: "Forbidden" },
        }),
      );

      await page.goto("/login");
      await submitSignInForm(page, administrator, text);

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.noIdentity);
    });
  });
}

test("keeps the former dashboard address working", async ({ page, request }) => {
  await signIn(page, await createVerifiedAccount(request));

  await page.goto("/dashboard");

  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect(page).toHaveURL("/");
});

test("leaves administration once the Administrator identity is gone", async ({ page, request }) => {
  const account = await createUser(request, ["admin"]);
  await signIn(page, account);
  await expect(page).toHaveURL("/admin");
  await openPublicPage(page);

  await replaceRoles(request, account, []);
  await page.getByRole("link", { name: "Dashboard" }).click();

  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect(page).toHaveURL("/");
  await expect(page.getByRole("region", { name: "Your profile" })).toContainText(account.email);
});

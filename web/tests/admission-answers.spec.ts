import { expect, test } from "@playwright/test";
import type { Page } from "@playwright/test";

import { newAccount } from "./support/accounts";
import { ADMISSION_URL } from "./support/admission";
import { webUrl } from "./support/environment";
import { submitRegistrationForm } from "./support/register";

// The API of these specs is seeded, its registration is open and it has no provider besides
// passwords. The answers for other installations are therefore made up. tests/admission changes the
// real policy.

const CORS_HEADERS = {
  "Access-Control-Allow-Origin": webUrl,
  "Access-Control-Allow-Credentials": "true",
};

async function answerAdmission(
  page: Page,
  registrationMode: "closed" | "invitation_only" | "open",
  localSignInEnabled: boolean,
): Promise<void> {
  await page.route(ADMISSION_URL, (route) =>
    route.fulfill({ headers: CORS_HEADERS, json: { registrationMode, localSignInEnabled } }),
  );
}

const LANGUAGES = [
  {
    locale: "en-US",
    closed: "This installation is still being set up. Come back later to create an account.",
    passwordsOff:
      "Signing in with a password is turned off here. Ask an administrator how to sign in.",
    createAccount: "Create an account",
    forgotPassword: "Forgot your password?",
  },
  {
    locale: "id-ID",
    closed: "Instalasi ini masih disiapkan. Kembalilah nanti untuk membuat akun.",
    passwordsOff:
      "Masuk dengan kata sandi dinonaktifkan di sini. Tanyakan kepada administrator cara masuk.",
    createAccount: "Buat akun",
    forgotPassword: "Lupa kata sandi?",
  },
];

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("explains an installation without an administrator", async ({ page }) => {
      await answerAdmission(page, "closed", true);

      await page.goto("/register");

      await expect(page.getByRole("main")).toContainText(text.closed);
      await expect(page.getByLabel("Email")).toBeHidden();
    });

    test("offers no password form when passwords are off", async ({ page }) => {
      await answerAdmission(page, "open", false);

      for (const address of ["/register", "/login"]) {
        await page.goto(address);
        await expect(page.getByRole("main")).toContainText(text.passwordsOff);
        await expect(page.getByLabel("Email")).toBeHidden();
        await expect(page.getByRole("link", { name: text.forgotPassword })).toBeHidden();
      }
    });

    test("offers registration on the sign-in page only while it is possible", async ({ page }) => {
      const createAccount = page.getByRole("link", { name: text.createAccount });
      await page.goto("/login");
      await expect(createAccount).toBeVisible();

      await answerAdmission(page, "invitation_only", true);
      await page.reload();

      await expect(page.getByLabel("Email")).toBeVisible();
      await expect(createAccount).toBeHidden();
    });

    test("explains that passwords went off while the form was open", async ({ page }) => {
      await page.route("**/api/v1/auth/login", (route) =>
        route.fulfill({
          status: 403,
          headers: CORS_HEADERS,
          json: {
            statusCode: 403,
            errorCode: "AUTH_LOCAL_SIGN_IN_DISABLED",
            message: "Forbidden",
          },
        }),
      );
      await page.goto("/login");
      await page.getByLabel("Email").fill("grace@example.test");
      await page.getByLabel("Email").press("Enter");

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.passwordsOff);
      await expect(page.getByLabel("Email")).toHaveValue("grace@example.test");
    });
  });
}

test("lets the API decide when the policy cannot be read", async ({ page }) => {
  await page.route(ADMISSION_URL, (route) => route.abort());

  await page.goto("/register");
  await submitRegistrationForm(page, newAccount());

  await expect(page).toHaveURL("/login");
  await expect(page.getByRole("main").getByRole("status")).toContainText(
    "Your account is created.",
  );
});

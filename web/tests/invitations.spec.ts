import { expect, test } from "@playwright/test";

import { uniqueEmail } from "./support/accounts";
import { administrator } from "./support/environment";
import { submitSignInForm } from "./support/signIn";

// This API sends mail, and private invitations are only for installations without it.

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    issue: "Create invitation",
    link: "Invitation link",
    unavailable:
      "Private invitations are only for installations without a mail server, and this one has one. Under Authentication, choose who can register instead.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    issue: "Buat undangan",
    link: "Tautan undangan",
    unavailable:
      "Undangan pribadi hanya untuk instalasi tanpa server email, sedangkan instalasi ini memilikinya. Sebagai gantinya, tentukan siapa yang dapat mendaftar di halaman Autentikasi.",
  },
];

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("explains why an installation with mail issues no invitation", async ({ page }) => {
      await page.goto("/login?redirect=/admin/invitations");
      await submitSignInForm(page, administrator, text);
      // The sign-in page has a field of the same name.
      await expect(page).toHaveURL("/admin/invitations");
      await page.getByLabel("Email").fill(uniqueEmail());
      await page.getByRole("button", { name: text.issue }).click();

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.unavailable);
      await expect(page.getByRole("textbox", { name: text.link })).toBeHidden();
    });
  });
}

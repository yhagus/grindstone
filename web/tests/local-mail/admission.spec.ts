import { expect, test } from "@playwright/test";

import { OPEN_REGISTRATION, readAdmission } from "../support/admission";
import { administrator } from "../support/environment";
import { submitSignInForm } from "../support/signIn";

// The saved policy is open registration, which this API cannot offer without a mail server.

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    modes: "Who can register",
    approvedDomains: "Approved email domains",
    domains: "Approved domains",
    save: "Save changes",
    unavailable:
      "Approved domains need a mail server and email verification. Turn on both in the deployment settings, or choose another option.",
    byInvitation:
      "You cannot create an account here yourself. Ask an administrator for an account.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    modes: "Siapa yang dapat mendaftar",
    approvedDomains: "Domain email yang disetujui",
    domains: "Domain yang disetujui",
    save: "Simpan perubahan",
    unavailable:
      "Domain yang disetujui memerlukan server email dan verifikasi email. Aktifkan keduanya di pengaturan deployment, atau pilih opsi lain.",
    byInvitation: "Anda tidak dapat membuat akun sendiri di sini. Minta akun kepada administrator.",
  },
];

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("explains a registration mode that needs mail and changes nothing", async ({
      page,
      request,
    }) => {
      await page.goto("/login?redirect=/admin/authentication");
      await submitSignInForm(page, administrator, text);
      await page.getByRole("radio", { name: text.approvedDomains }).check();
      const domains = page.getByRole("textbox", { name: text.domains });
      await domains.fill("acme.test");
      await page.getByRole("button", { name: text.save }).click();

      const modes = page.getByRole("radiogroup", { name: text.modes });
      await expect(modes).toHaveAccessibleDescription(text.unavailable);
      await expect(modes).toBeFocused();
      await expect(page.getByRole("radio", { name: text.approvedDomains })).toBeChecked();
      await expect(domains).toHaveValue("acme.test");
      expect(await readAdmission(request)).toEqual(OPEN_REGISTRATION);
    });

    test("offers no form while registration cannot work", async ({ page }) => {
      await page.goto("/register");

      await expect(page.getByRole("main")).toContainText(text.byInvitation);
      await expect(page.getByLabel("Email")).toBeHidden();
    });
  });
}

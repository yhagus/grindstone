import { expect, test } from "@playwright/test";

import { uniqueEmail } from "./support/accounts";
import { waitForMail } from "./support/mail";

const NAME = "Siti Nur'aini & Søren";

const ENGLISH = {
  code: "en",
  language: "English",
  name: "Name",
  password: "Password",
  register: "Create account",
  registered: "Your account is created.",
  verify: "Verify email address",
  verified: "Your email address is verified.",
  forgotPassword: "Forgot your password?",
  requestReset: "Send reset link",
  resetRequested: "Check your email",
  newPassword: "New password",
  savePassword: "Save new password",
  signIn: "Sign in",
  mailFooter: "You received this email because of activity on your account.",
  verificationMail: {
    subject: "Verify your email address",
    text: `Hello Siti Nur'aini & Søren,

Confirm your email address by opening this link:

<link>

The link works once. If you did not create an account, ignore this email.`,
  },
  resetMail: {
    subject: "Reset your password",
    text: `Hello Siti Nur'aini & Søren,

Choose a new password by opening this link:

<link>

The link works once and signs you out everywhere. If you did not ask to reset your password, ignore this email.`,
  },
};

const INDONESIAN: typeof ENGLISH = {
  code: "id",
  language: "Bahasa Indonesia",
  name: "Nama",
  password: "Kata sandi",
  register: "Buat akun",
  registered: "Akun Anda sudah dibuat.",
  verify: "Verifikasi alamat email",
  verified: "Alamat email Anda sudah diverifikasi.",
  forgotPassword: "Lupa kata sandi?",
  requestReset: "Kirim tautan",
  resetRequested: "Periksa email Anda",
  newPassword: "Kata sandi baru",
  savePassword: "Simpan kata sandi baru",
  signIn: "Masuk",
  mailFooter: "Anda menerima email ini karena ada aktivitas pada akun Anda.",
  verificationMail: {
    subject: "Verifikasi alamat email Anda",
    text: `Halo Siti Nur'aini & Søren,

Konfirmasikan alamat email Anda dengan membuka tautan ini:

<link>

Tautan ini hanya berlaku sekali. Jika Anda tidak membuat akun, abaikan email ini.`,
  },
  resetMail: {
    subject: "Atur ulang kata sandi Anda",
    text: `Halo Siti Nur'aini & Søren,

Pilih kata sandi baru dengan membuka tautan ini:

<link>

Tautan ini hanya berlaku sekali dan akan mengeluarkan Anda dari semua perangkat. Jika Anda tidak meminta pengaturan ulang kata sandi, abaikan email ini.`,
  },
};

for (const text of [ENGLISH, INDONESIAN]) {
  test(`registers and resets a password with every email in ${text.language}`, async ({
    page,
    request,
  }) => {
    const email = uniqueEmail();
    const main = page.getByRole("main");

    /** Expects the newest email to say `expected` in this language, and returns the link in it. */
    async function expectMail(expected: { subject: string; text: string }): Promise<string> {
      const mail = await waitForMail(request, email, expected.subject);
      const link = /http\S+/.exec(mail.Text)?.[0] ?? "no link";
      const body = mail.Text.replaceAll("\r\n", "\n").trim();
      expect(body.replace(link, "<link>")).toBe(expected.text);
      expect(mail.To).toEqual([{ Name: NAME, Address: email }]);
      expect(mail.HTML).toContain(`<html lang="${text.code}">`);
      expect(mail.HTML).toContain(text.mailFooter);
      return link;
    }

    await page.goto("/register");
    await page.getByLabel("Language").selectOption(text.language);
    await page.getByLabel(text.name).fill(NAME);
    await page.getByLabel("Email").fill(email);
    await page.getByLabel(text.password).fill("first-password");
    await page.getByRole("button", { name: text.register }).click();
    await expect(main.getByRole("status")).toContainText(text.registered);

    await page.goto(await expectMail(text.verificationMail));
    await page.getByRole("button", { name: text.verify }).click();
    await expect(main.getByRole("status")).toContainText(text.verified);

    await main.getByRole("link", { name: text.forgotPassword }).click();
    // Both pages have a field for the address, so wait for the second one.
    await expect(page.getByRole("button", { name: text.requestReset })).toBeVisible();
    await page.getByLabel("Email").fill(email);
    await page.getByRole("button", { name: text.requestReset }).click();
    await expect(page.getByRole("heading", { name: text.resetRequested })).toBeVisible();

    await page.goto(await expectMail(text.resetMail));
    await page.getByLabel(text.newPassword).fill("second-password");
    await page.getByRole("button", { name: text.savePassword }).click();
    await expect(page).toHaveURL("/login");

    await page.getByLabel("Email").fill(email);
    await page.getByLabel(text.password).fill("second-password");
    await page.getByRole("button", { name: text.signIn }).click();
    await expect(page.getByRole("definition").getByText(NAME, { exact: true })).toBeVisible();
  });
}

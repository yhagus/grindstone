import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { newAccount } from "../support/accounts";
import type { Account } from "../support/accounts";
import { OPEN_REGISTRATION, readAdmission, replaceAdmission } from "../support/admission";
import { administrator, apiUrl } from "../support/environment";
import { submitSignInForm } from "../support/signIn";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "Authentication",
    modes: "Who can register",
    invitationOnly: "By invitation only",
    open: "Anyone",
    approvedDomains: "Approved email domains",
    domains: "Approved domains",
    localSignIn: "Allow sign-in with a password",
    save: "Save changes",
    saved: "Your changes are saved.",
    noDomain: "Enter at least one domain, such as example.com.",
    invalidDomain:
      "Enter up to 100 domains such as example.com, each on its own line and only once. Leave out @ and https://. Write international domains in their xn-- form.",
    providerRequired:
      "Nobody could manage this installation without passwords. First give an active administrator another way to sign in.",
    createAccount: "Create account",
    name: "Name",
    byInvitation:
      "You cannot create an account here yourself. Ask an administrator for an account.",
    domainHint: "Use an address from a domain that your administrator has approved.",
    domainRefused:
      "Addresses from this domain cannot register. Use another address, or ask an administrator to approve the domain.",
    closedMeanwhile: "Registration is closed. Ask an administrator for an account.",
    accountCreated: "Your account is created.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Autentikasi",
    modes: "Siapa yang dapat mendaftar",
    invitationOnly: "Hanya dengan undangan",
    open: "Siapa saja",
    approvedDomains: "Domain email yang disetujui",
    domains: "Domain yang disetujui",
    localSignIn: "Izinkan masuk dengan kata sandi",
    save: "Simpan perubahan",
    saved: "Perubahan Anda sudah disimpan.",
    noDomain: "Masukkan minimal satu domain, misalnya example.com.",
    invalidDomain:
      "Masukkan paling banyak 100 domain seperti example.com, masing-masing di baris sendiri dan hanya sekali. Jangan sertakan @ dan https://. Tulis domain internasional dalam bentuk xn--.",
    providerRequired:
      "Tanpa kata sandi, tidak ada yang dapat mengelola instalasi ini. Beri dahulu seorang administrator aktif cara masuk yang lain.",
    createAccount: "Buat akun",
    name: "Nama",
    byInvitation: "Anda tidak dapat membuat akun sendiri di sini. Minta akun kepada administrator.",
    domainHint: "Gunakan alamat dari domain yang sudah disetujui administrator.",
    domainRefused:
      "Alamat dari domain ini tidak dapat mendaftar. Gunakan alamat lain, atau minta administrator menyetujui domainnya.",
    closedMeanwhile: "Pendaftaran ditutup. Minta akun kepada administrator.",
    accountCreated: "Akun Anda sudah dibuat.",
  },
];
type Text = (typeof LANGUAGES)[number];

// Every spec of the run shares one policy, so these run in turn. The others need open registration.
test.describe.configure({ mode: "default" });
test.beforeEach(({ request }) => replaceAdmission(request, OPEN_REGISTRATION));
test.afterEach(({ request }) => replaceAdmission(request, OPEN_REGISTRATION));

async function openSettings(page: Page, text: Text): Promise<void> {
  await page.goto("/login?redirect=/admin/authentication");
  await submitSignInForm(page, administrator, text);
  await expect(page.getByRole("heading", { name: text.title })).toBeVisible();
}

async function save(page: Page, text: Text): Promise<void> {
  await page.getByRole("button", { name: text.save }).click();
}

/** Registers through the API alone and returns how it answered. */
async function register(request: APIRequestContext, account: Account) {
  const response = await request.post(`${apiUrl}/api/v1/auth/register`, { data: account });
  const { errorCode } = await response.json();
  return { status: response.status(), errorCode };
}

async function submitRegistration(page: Page, text: Text, account: Account): Promise<void> {
  await page.getByLabel(text.name).fill(account.name);
  await page.getByLabel("Email").fill(account.email);
  await page.getByLabel(text.password).fill(account.password);
  await page.getByRole("button", { name: text.createAccount }).click();
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("closes and opens registration for visitors and the API alike", async ({
      page,
      browser,
      request,
    }) => {
      const visitor = await browser.newPage({ locale: text.locale });
      await openSettings(page, text);
      await expect(page.getByRole("radio", { name: text.open })).toBeChecked();

      await page.getByRole("radio", { name: text.invitationOnly }).check();
      await save(page, text);
      await expect(page.getByRole("main").getByRole("status")).toHaveText(text.saved);
      await visitor.goto("/register");
      await expect(visitor.getByRole("main")).toContainText(text.byInvitation);
      await expect(visitor.getByLabel("Email")).toBeHidden();
      expect(await register(request, newAccount())).toEqual({
        status: 403,
        errorCode: "AUTH_REGISTRATION_CLOSED",
      });

      await page.reload();
      await expect(page.getByRole("radio", { name: text.invitationOnly })).toBeChecked();
      await page.getByRole("radio", { name: text.open }).check();
      await save(page, text);
      await expect(page.getByRole("main").getByRole("status")).toHaveText(text.saved);
      await visitor.reload();
      await submitRegistration(visitor, text, newAccount());
      await expect(visitor.getByRole("main").getByRole("status")).toContainText(
        text.accountCreated,
      );
      expect(await register(request, newAccount())).toEqual({ status: 201 });
      await visitor.close();
    });

    test("admits one approved domain and refuses another", async ({ page, browser, request }) => {
      const visitor = await browser.newPage({ locale: text.locale });
      const outsider = newAccount();
      const member = { ...newAccount(), email: outsider.email.replace("example", "acme") };
      const colleague = { ...newAccount(), email: `colleague-${member.email}` };
      await openSettings(page, text);

      await page.getByRole("radio", { name: text.approvedDomains }).check();
      await page.getByRole("textbox", { name: text.domains }).fill("ACME.test\nacme.example");
      await save(page, text);
      await expect(page.getByRole("main").getByRole("status")).toHaveText(text.saved);

      await visitor.goto("/register");
      const email = visitor.getByLabel("Email");
      await expect(email).toHaveAccessibleDescription(text.domainHint);
      await submitRegistration(visitor, text, outsider);
      await expect(email).toHaveAccessibleDescription(text.domainRefused);
      await expect(email).toBeFocused();
      await expect(email).toHaveValue(outsider.email);
      await email.fill(member.email);
      await visitor.getByRole("button", { name: text.createAccount }).click();
      await expect(visitor.getByRole("main").getByRole("status")).toContainText(
        text.accountCreated,
      );
      await visitor.close();

      expect(await register(request, outsider)).toEqual({
        status: 403,
        errorCode: "AUTH_EMAIL_DOMAIN_NOT_ALLOWED",
      });
      expect(await register(request, colleague)).toEqual({ status: 201 });
      await page.reload();
      await expect(page.getByRole("textbox", { name: text.domains })).toHaveValue(
        "acme.test\nacme.example",
      );
    });

    test("names what is wrong with the domains and keeps them", async ({ page, request }) => {
      await openSettings(page, text);
      const domains = page.getByRole("textbox", { name: text.domains });

      await page.getByRole("radio", { name: text.approvedDomains }).check();
      await save(page, text);
      await expect(domains).toHaveAccessibleDescription(text.noDomain);
      await expect(domains).toBeFocused();

      await domains.fill("acme.test\n@other.test");
      await save(page, text);
      await expect(domains).toHaveAccessibleDescription(text.invalidDomain);
      await expect(domains).toHaveValue("acme.test\n@other.test");
      await expect(page.getByRole("radio", { name: text.approvedDomains })).toBeChecked();
      expect(await readAdmission(request)).toEqual(OPEN_REGISTRATION);
    });

    test("keeps passwords while no other provider lets an administrator in", async ({
      page,
      request,
    }) => {
      await openSettings(page, text);
      const localSignIn = page.getByRole("checkbox", { name: text.localSignIn });

      await localSignIn.uncheck();
      await save(page, text);

      await expect(localSignIn).toHaveAccessibleDescription(text.providerRequired);
      await expect(localSignIn).toBeFocused();
      await expect(localSignIn).not.toBeChecked();
      expect(await readAdmission(request)).toEqual(OPEN_REGISTRATION);
    });

    test("explains a policy that changed while the form was open", async ({ page, request }) => {
      const account = newAccount();
      await page.goto("/register");
      await expect(page.getByLabel("Email")).toBeVisible();

      await replaceAdmission(request, {
        ...OPEN_REGISTRATION,
        registrationMode: "invitation_only",
      });
      await submitRegistration(page, text, account);

      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.closedMeanwhile);
      await expect(page.getByLabel("Email")).toHaveValue(account.email);
    });
  });
}

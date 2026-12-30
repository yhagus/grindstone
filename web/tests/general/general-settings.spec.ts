import { expect, test } from "@playwright/test";

import { asAdministrator, createUser } from "../support/accounts";
import { administrator, apiUrl } from "../support/environment";
import { submitSignInForm } from "../support/signIn";
import { createUserWithPermission } from "../support/workspaces";

test.describe.configure({ mode: "serial" });
for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "General Settings",
    email: "Email notifications",
    push: "Browser notifications",
    trash: "Trash (days)",
    versions: "Page versions (days)",
    save: "Save settings",
    saved: "Settings saved.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Pengaturan Umum",
    email: "Notifikasi email",
    push: "Notifikasi peramban",
    trash: "Sampah (hari)",
    versions: "Versi halaman (hari)",
    save: "Simpan pengaturan",
    saved: "Pengaturan disimpan.",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("changes notification policy and defaults for new workspaces", async ({
      page,
      request,
    }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await page.getByRole("link", { name: text.title, exact: true }).click();
      const url = apiUrl + "/api/v1/settings/general";
      await asAdministrator(request, async (headers) => {
        const old = await (await request.get(url, { headers })).json();
        try {
          expect(old).toEqual({
            emailNotifications: true,
            pushNotifications: true,
            trashDays: 30,
            versionDays: 90,
          });
          await page.getByLabel(text.email, { exact: true }).uncheck();
          await page.getByLabel(text.push, { exact: true }).uncheck();
          await page.getByLabel(text.trash).fill("14");
          await page.getByLabel(text.versions).fill("45");
          await page.getByRole("button", { name: text.save }).click();
          await expect(
            page.getByRole("status").filter({ hasText: text.saved }).locator("svg"),
          ).toBeVisible();
          await page.screenshot({
            path: test.info().outputPath("general-" + text.locale + ".png"),
            fullPage: true,
          });
          await page.reload();
          await expect(page.getByLabel(text.email, { exact: true })).not.toBeChecked();
          await expect(page.getByLabel(text.push, { exact: true })).not.toBeChecked();
          await expect(page.getByLabel(text.trash)).toHaveValue("14");
          await expect(page.getByLabel(text.versions)).toHaveValue("45");
        } finally {
          expect((await request.put(url, { headers, data: old })).ok()).toBeTruthy();
        }
      });
    });
    test("a reader can inspect but cannot change the policy", async ({ page, request }) => {
      await page.goto("/login?redirect=/admin/general");
      await submitSignInForm(page, await createUserWithPermission(request, "settings:read"), text);
      await expect(page.getByLabel(text.email, { exact: true })).toBeDisabled();
      await expect(page.getByLabel(text.versions)).toBeDisabled();
      await expect(page.getByRole("button", { name: text.save })).toHaveCount(0);
    });
    test("Staff cannot reach installation settings", async ({ page, request }) => {
      await page.goto("/login?redirect=/admin/general");
      await submitSignInForm(page, await createUser(request, ["user"]), text);
      await expect(page).toHaveURL("/");
      await expect(page.getByRole("link", { name: text.title })).toHaveCount(0);
    });
  });
}

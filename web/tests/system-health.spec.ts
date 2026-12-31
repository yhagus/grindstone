import { expect, test } from "@playwright/test";

import { administrator } from "./support/environment";
import { submitSignInForm } from "./support/signIn";

for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    title: "System Health",
    active: "Active consumers",
    history: "Recent audit events",
    refresh: "Check again",
    usage: "Stored files",
    ready: "Ready",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    title: "Kesehatan Sistem",
    active: "Konsumen aktif",
    history: "Peristiwa audit terbaru",
    refresh: "Periksa lagi",
    usage: "Berkas tersimpan",
    ready: "Siap",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("inspects installation health and recent audit events", async ({ page }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      const main = page.getByRole("main");
      await expect(main.getByText("dev", { exact: true })).toBeVisible();
      await expect(main.getByText(text.usage)).toBeVisible();
      await page.screenshot({
        path: test.info().outputPath("overview-" + text.locale + ".png"),
        fullPage: true,
      });
      await main.getByRole("link", { name: text.title }).click();
      await expect(main.getByRole("heading", { name: text.title })).toBeVisible();
      await main.getByRole("button", { name: text.refresh }).click();
      await expect(main.getByText(text.active)).toContainText("1");
      for (const name of ["Redis", "PostgreSQL", "RustFS"]) {
        await expect(main.getByText(name, { exact: true }).locator("..")).toContainText(text.ready);
      }
      await expect(main.getByRole("heading", { name: text.history })).toBeVisible();
      await expect(main).toContainText("auth.login");
      await expect(main).not.toContainText(administrator.password);
      await page.screenshot({
        path: test.info().outputPath("health-" + text.locale + ".png"),
        fullPage: true,
      });
    });
  });
}

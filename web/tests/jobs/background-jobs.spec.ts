import { expect, test } from "@playwright/test";

import { asAdministrator } from "../support/accounts";
import { administrator, apiUrl } from "../support/environment";
import { submitSignInForm } from "../support/signIn";

// Each run consumes one of the two failures and one waiting job.
test.describe.configure({ mode: "serial" });
for (const text of [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    jobs: "Background Jobs",
    cancel: "Cancel job",
    confirmation: "Job cancelled.",
    retry: "Retry job",
    failed: "Failed",
    completed: "Completed",
    cancelled: "Cancelled",
    refresh: "Refresh",
    manual: "Manual retry",
    exhausted: "Attempt limit reached",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    jobs: "Tugas Latar Belakang",
    cancel: "Batalkan tugas",
    confirmation: "Tugas dibatalkan.",
    retry: "Coba lagi",
    failed: "Gagal",
    completed: "Selesai",
    cancelled: "Dibatalkan",
    refresh: "Muat ulang",
    manual: "Percobaan manual",
    exhausted: "Batas percobaan tercapai",
  },
]) {
  test.describe(text.locale, () => {
    test.use({ locale: text.locale });
    test("cancels waiting work and retries a failure once", async ({ page, request }) => {
      await page.goto("/login");
      await submitSignInForm(page, administrator, text);
      await page
        .getByRole("navigation")
        .getByRole("link", { name: text.jobs, exact: true })
        .click();
      await expect(page.getByRole("heading", { name: text.jobs })).toBeVisible();
      const waiting = page
        .getByRole("article")
        .filter({ has: page.getByRole("button", { name: text.cancel }) })
        .first();
      const cancelled = await waiting.locator("code").innerText();
      await waiting.getByRole("button", { name: text.cancel }).click();
      await page.getByRole("dialog").getByRole("button", { name: text.cancel }).click();
      await expect(page.getByRole("article").filter({ hasText: cancelled })).toContainText(
        text.cancelled,
      );
      await expect(
        page.getByRole("status").filter({ hasText: text.confirmation }).locator("svg"),
      ).toBeVisible();
      const failed = page
        .getByRole("article")
        .filter({ has: page.getByRole("button", { name: text.retry, exact: true }) })
        .first();
      const id = await failed.locator("code").innerText();
      await failed.locator("summary").click();
      await expect(failed.getByRole("listitem")).toHaveCount(5);
      await expect(failed).toContainText(text.failed);
      await expect(failed).toContainText(text.exhausted);
      await expect(page.locator("main")).not.toContainText("private-");
      await page.screenshot({
        path: test.info().outputPath("jobs-" + text.locale + ".png"),
        fullPage: true,
      });
      await failed.getByRole("button", { name: text.retry, exact: true }).click();
      await asAdministrator(request, async (headers) => {
        await expect
          .poll(
            async () => {
              const response = await request.get(apiUrl + "/api/v1/roles", { headers });
              const roles: { id: string }[] = await response.json();
              return roles.filter((role) => role.id === id).length;
            },
            { timeout: 15000 },
          )
          .toBe(1);
      });
      await page.getByRole("button", { name: text.refresh, exact: true }).click();
      const done = page.getByRole("article").filter({ hasText: id });
      await expect(done).toContainText(text.completed);
      if ((await done.locator("details").getAttribute("open")) === null)
        await done.locator("summary").click();
      await expect(done.getByRole("listitem")).toHaveCount(6);
      await expect(done).toContainText(text.manual);
    });
  });
}

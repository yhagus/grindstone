import { expect, test } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import { apiUrl } from "./support/environment";
import { PHONE } from "./support/navigation";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

const languages = [
  {
    locale: "en-US",
    signIn: "Sign in",
    password: "Password",
    reports: "Saved reports",
    export: "Export report",
    frequency: "Frequency",
    weekday: "Day of the week",
    time: "Time",
    save: "Save schedule",
    pause: "Pause",
    resume: "Resume",
    remove: "Delete schedule",
    next: "Next file",
    paused: "Paused",
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    reports: "Laporan tersimpan",
    export: "Ekspor laporan",
    frequency: "Frekuensi",
    weekday: "Hari",
    time: "Waktu",
    save: "Simpan jadwal",
    pause: "Jeda",
    resume: "Lanjutkan",
    remove: "Hapus jadwal",
    next: "File berikutnya",
    paused: "Dijeda",
  },
] as const;

for (const text of languages) {
  test.describe(`report exports in ${text.locale}`, () => {
    test.use({ locale: text.locale, timezoneId: "Asia/Jakarta", viewport: PHONE, hasTouch: true });
    test("schedules a saved report and manages future runs on a phone", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await asUser(request, owner, async (headers) => {
        const response = await request.post(`${apiUrl}/api/v1/workspaces/${workspace.id}/reports`, {
          headers,
          data: { name: "Kirim 日本語", presentation: "table", query: { measure: "count" } },
        });
        expect(response.status()).toBe(201);
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, owner, text);
      const open = async () => {
        await page
          .getByRole("combobox", { name: text.reports })
          .selectOption({ label: "Kirim 日本語" });
        await page.getByRole("button", { name: text.export }).tap();
      };
      await open();
      const dialog = page.getByRole("dialog", { name: text.export });
      await dialog.getByText("PDF", { exact: true }).tap();
      await dialog.getByRole("combobox", { name: text.frequency }).selectOption("weekly");
      await dialog.getByRole("combobox", { name: text.weekday }).selectOption("friday");
      await dialog.getByLabel(text.time, { exact: true }).fill("13:45");
      await dialog.getByRole("button", { name: text.save }).tap();
      await expect(dialog.getByText(text.next, { exact: false })).toBeVisible();
      await page.reload();
      await open();
      const saved = dialog.getByRole("listitem").filter({ hasText: "PDF" });
      await expect(saved).toContainText("Asia/Jakarta");
      await expect(saved).toContainText("13:45");
      await saved.getByRole("button", { name: new RegExp(text.pause) }).tap();
      await expect(saved.getByText(text.paused, { exact: true })).toBeVisible();
      await saved.getByRole("button", { name: new RegExp(text.resume) }).tap();
      await expect(saved).toContainText(text.next);
      await saved.getByRole("button", { name: new RegExp(text.remove) }).tap();
      await saved.getByRole("button", { name: text.remove, exact: true }).tap();
      await expect(saved).toHaveCount(0);
    });
  });
}

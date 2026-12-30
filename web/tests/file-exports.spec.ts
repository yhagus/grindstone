import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { saveFile } from "./support/attachments";
import { submitSignInForm } from "./support/signIn";
import { createWorkplace } from "./support/workItems";
import { createUserWithPermission, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    exportItems: "Export work items",
    search: "Title or key",
    create: "Create file",
    download: "Download",
    ready: "Ready",
    audit: "Audit exports",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    exportItems: "Ekspor item kerja",
    search: "Judul atau kunci",
    create: "Buat file",
    download: "Unduh",
    ready: "Siap",
    audit: "Ekspor audit",
  },
];

for (const text of LANGUAGES) {
  test.describe(`Private exports in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("downloads audit events as an installation operator", async ({ page, request }) => {
      const operator = await createUserWithPermission(request, "audit:export");
      await page.goto("/admin/audit-exports");
      await submitSignInForm(page, operator, text);
      await expect(page.getByRole("heading", { name: text.audit })).toBeVisible();
      const main = page.getByRole("main");
      await main.getByText("JSON", { exact: true }).click();
      await main.getByRole("button", { name: text.create }).click();
      await expect(main.getByText(text.ready, { exact: true })).toBeVisible({ timeout: 30_000 });
      const file = await saveFile(
        page,
        main.getByRole("button", { name: new RegExp(text.download) }),
      );
      expect(file.name).toMatch(/^audit-.*\.json$/);
      expect(file.bytes.toString()).not.toContain(operator.password);
      expect(file.bytes.toString()).not.toContain("sessionId");
      expect(JSON.parse(file.bytes.toString())).toContainEqual(
        expect.objectContaining({ action: "auth.login", outcome: "success" }),
      );
    });

    test("downloads the filtered work items and reopens personal history", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(request, workspace, owner, [], () => [
        { title: "Kirim 日本語", dueDate: "2026-05-14" },
        { title: "Hidden by the filter" },
      ]);
      await page.goto(`/${workspace.slug}/work-items`);
      await submitSignInForm(page, owner, text);
      await page.getByLabel(text.search).fill("Kirim");
      await page.getByLabel(text.search).press("Enter");
      await expect(page.getByText("Kirim 日本語").first()).toBeVisible();
      await expect(page.getByText("Hidden by the filter")).toHaveCount(0);
      const open = page.getByRole("button", { name: text.exportItems });
      await open.click();
      const dialog = page.getByRole("dialog", { name: text.exportItems });
      await dialog.getByText("JSON", { exact: true }).click();
      await dialog.getByRole("button", { name: text.create }).click();
      await expect(dialog.getByText(text.ready, { exact: true })).toBeVisible({ timeout: 30_000 });
      await page.keyboard.press("Escape");
      await open.click();
      const file = await saveFile(
        page,
        dialog.getByRole("button", { name: new RegExp(text.download) }),
      );
      expect(file.name).toMatch(/^work-items-.*\.json$/);
      expect(JSON.parse(file.bytes.toString())).toEqual([
        expect.objectContaining({ title: "Kirim 日本語", dueDate: "2026-05-14" }),
      ]);
    });
  });
}

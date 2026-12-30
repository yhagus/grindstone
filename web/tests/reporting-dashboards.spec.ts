import { expect, test } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import { saveFile } from "./support/attachments";
import { apiUrl } from "./support/environment";
import { DESKTOP, PHONE } from "./support/navigation";
import { planWork } from "./support/projects";
import { openAs, submitSignInForm } from "./support/signIn";
import { addMemberWith, assignRoles, createRole } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const languages = [
  {
    locale: "en-US",
    signIn: "Sign in",
    password: "Password",
    dashboards: "Reporting dashboards",
    create: "New dashboard",
    name: "Dashboard name",
    audience: "Audience",
    report: "Saved report",
    add: "Add widget",
    grip: "Drag to move",
    earlier: "Move earlier",
    later: "Move later",
    wide: "Full width",
    narrow: "Half width",
    save: "Save dashboard",
    edit: "Edit dashboard",
    details: "Supporting work items",
    ten: "10 work items",
    seven: "7 work items",
    export: "Export report",
    file: "Create file",
    download: "Download",
    ready: "Ready",
    six: "6 work items",
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    dashboards: "Dasbor laporan",
    create: "Dasbor baru",
    name: "Nama dasbor",
    audience: "Audiens",
    report: "Laporan tersimpan",
    add: "Tambah widget",
    grip: "Seret untuk memindahkan",
    earlier: "Pindahkan lebih awal",
    later: "Pindahkan lebih akhir",
    wide: "Lebar penuh",
    narrow: "Setengah lebar",
    save: "Simpan dasbor",
    edit: "Edit dasbor",
    details: "Item kerja pendukung",
    ten: "10 item kerja",
    seven: "7 item kerja",
    export: "Ekspor laporan",
    file: "Buat file",
    download: "Unduh",
    ready: "Siap",
    six: "6 item kerja",
  },
] as const;

for (const text of languages) {
  test.describe(`reporting dashboards in ${text.locale}`, () => {
    test.use({ locale: text.locale, timezoneId: "UTC", hasTouch: true, viewport: DESKTOP });
    test("reopens a shared layout and refreshes totals and details for each reader", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const reader = await createUser(request, ["user"], "Ayu");
      await addMemberWith(request, workspace, owner, reader, [
        "folder.view",
        "work_item.view",
        "work_item.export",
        { permission: "work_item.view_field", condition: "ALL", target: "due_date" },
      ]);
      const hidden = await createRole(request, workspace, owner, "No access");
      const setup = await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Delivery", "DUE");
        const extra = await planner.createFolder(project, "Dispatch");
        const finance = await planner.createFolder(project, "Finance", { isRestricted: true });
        return { project, extra, finance };
      });
      const { project, extra, finance } = setup;
      await asUser(request, owner, async (headers) => {
        const root = `${apiUrl}/api/v1/workspaces/${workspace.id}`;
        const item = async (listId: string, title: string) => {
          const response = await request.post(`${root}/work-items`, {
            headers,
            data: { listId, title, dueDate: "2025-01-01" },
          });
          expect(response.status()).toBe(201);
        };
        for (const title of ["A", "B", "C", "D", "E", "F"]) await item(project.listId, title);
        await item(extra.project.listId, "Kirim 日本語");
        for (const title of ["Private A", "Private B", "Private C"])
          await item(finance.project.listId, title);
        const filter = {
          condition: {
            field: "due_date",
            operator: "before",
            operands: [{ relativeDate: { unit: "day", offset: 0 } }],
          },
        };
        for (const [name, presentation] of [
          ["Overdue", "number"],
          ["Deadlines", "table"],
        ]) {
          const response = await request.post(`${root}/reports`, {
            headers,
            data: {
              name,
              presentation,
              query: { measure: "count", projectId: project.id, filter },
            },
          });
          expect(response.status()).toBe(201);
        }
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, owner, text);
      const button = (name: string) => page.getByRole("button", { name, exact: true });
      const select = (name: string) => page.getByRole("combobox", { name, exact: true });
      await page.getByRole("link", { name: text.dashboards, exact: true }).click();
      await page.getByRole("link", { name: text.create, exact: true }).click();
      await page.getByRole("textbox", { name: text.name }).fill("Delivery review");
      for (const label of ["Deadlines", "Overdue"]) {
        await select(text.report).selectOption({ label });
        await button(text.add).click();
      }
      const overdue = page.getByRole("article", { name: "Overdue", exact: true });
      const order = page.getByRole("article").getByRole("heading", { level: 3 });
      await overdue.getByRole("button", { name: text.earlier }).press("Enter");
      await overdue.getByRole("button", { name: text.wide }).press("Space");
      await expect(order).toHaveText(["Overdue", "Deadlines"]);
      await button(text.save).click();
      await expect(overdue.getByRole("heading", { name: text.ten })).toBeVisible();
      await page.reload();
      await expect(order).toHaveText(["Overdue", "Deadlines"]);
      await button(text.edit).click();
      await page.setViewportSize(PHONE);
      await overdue.getByRole("button", { name: text.narrow }).tap();
      await overdue.getByRole("button", { name: text.later }).tap();
      await expect(order).toHaveText(["Deadlines", "Overdue"]);
      await select(text.audience).selectOption("project");
      await button(text.save).tap();
      await expect(overdue.getByRole("heading", { name: text.ten })).toBeVisible();
      await page.reload();
      await expect(order).toHaveText(["Deadlines", "Overdue"]);
      await page.setViewportSize(DESKTOP);
      await button(text.edit).click();
      const grip = overdue.getByTitle(text.grip);
      await grip.scrollIntoViewIfNeeded();
      const from = await grip.boundingBox();
      const target = await page
        .getByRole("article", { name: "Deadlines", exact: true })
        .boundingBox();
      if (!from || !target) throw new Error("Both widget cards should be visible.");
      await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
      await page.mouse.down();
      await page.mouse.move(target.x + target.width / 2, target.y + target.height / 2, {
        steps: 6,
      });
      await page.mouse.up();
      await expect(order).toHaveText(["Overdue", "Deadlines"]);
      await overdue.getByRole("button", { name: text.wide }).click();
      await select(text.audience).selectOption("workspace");
      await button(text.save).click();
      await expect(overdue.getByRole("heading", { name: text.ten })).toBeVisible();
      const peer = await openAs(
        browser,
        new URL(page.url()).pathname + new URL(page.url()).search,
        text,
        reader,
      );
      try {
        const widget = peer.getByRole("article", { name: "Overdue", exact: true });
        await expect(peer.getByRole("article").getByRole("heading", { level: 3 })).toHaveText([
          "Overdue",
          "Deadlines",
        ]);
        await expect(peer.getByRole("button", { name: text.edit })).toHaveCount(0);
        await expect(widget.getByRole("heading", { name: text.seven })).toBeVisible();
        // There is no breakdown to select on this ungrouped number.
        await expect(widget.getByRole("button", { name: "Total 7", exact: true })).toHaveCount(0);
        const links = widget.getByRole("region", { name: text.details }).getByRole("link");
        await expect(links).toHaveCount(7);
        await expect(links.last()).toHaveText("DUE-7: Kirim 日本語");
        await expect(peer.getByText(/Private [ABC]/)).toHaveCount(0);
        await widget.getByRole("button", { name: text.export }).click();
        const files = peer.getByRole("dialog", { name: text.export });
        await files.getByRole("button", { name: text.file }).click();
        await expect(files.getByText(text.ready, { exact: true })).toBeVisible({ timeout: 30_000 });
        const csv = await saveFile(
          peer,
          files.getByRole("button", { name: new RegExp(text.download) }),
        );
        expect(csv.name).toMatch(/^reports-.*\.csv$/);
        expect(csv.bytes.toString()).toContain("Total,7");
        expect(csv.bytes.toString().match(/DUE-\d+/g)).toEqual([
          "DUE-1",
          "DUE-2",
          "DUE-3",
          "DUE-4",
          "DUE-5",
          "DUE-6",
          "DUE-7",
        ]);
        expect(csv.bytes.toString()).toContain("Kirim 日本語");
        expect(csv.bytes.toString()).not.toContain("Private");
        await peer.keyboard.press("Escape");
        await assignRoles(request, workspace, owner, reader, [hidden], extra.id);
        await expect(widget.getByRole("heading", { name: text.six })).toBeVisible();
        await expect(links).toHaveCount(6);
        await expect(peer.getByText(/Kirim 日本語/)).toHaveCount(0);
      } finally {
        await peer.context().close();
      }
    });
  });
}

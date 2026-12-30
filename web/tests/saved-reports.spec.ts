import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { PHONE } from "./support/navigation";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { addMemberWith, changeRole } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const languages = [
  {
    locale: "en-US",
    signIn: "Sign in",
    password: "Password",
    measure: "Measure",
    count: "Work items created",
    group: "Group by",
    segment: "Segment by",
    format: "Presentation",
    list: "Saved reports",
    name: "Report name",
    save: "Save report",
    filters: "Filter work items",
    add: "Add condition",
    apply: "Apply filter",
    field: "Field",
    value: "Value",
    dates: "Change dates",
    show: "Show period",
    chart: "Report chart",
    details: "Supporting work items",
    items: "2 work items",
    unavailable: "You can no longer use this selection. Check your access or change the report.",
    formats: ["Table", "Bar chart", "Line chart", "Pie chart", "Number"],
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    measure: "Ukuran",
    count: "Item kerja yang dibuat",
    group: "Kelompokkan menurut",
    segment: "Segmen menurut",
    format: "Tampilan",
    list: "Laporan tersimpan",
    name: "Nama laporan",
    save: "Simpan laporan",
    filters: "Filter item kerja",
    add: "Tambah syarat",
    apply: "Terapkan filter",
    field: "Bidang",
    value: "Nilai",
    dates: "Ubah tanggal",
    show: "Tampilkan periode",
    chart: "Grafik laporan",
    details: "Item kerja pendukung",
    items: "2 item kerja",
    unavailable: "Pilihan ini tidak lagi tersedia. Periksa akses Anda atau ubah laporan.",
    formats: ["Tabel", "Diagram batang", "Diagram garis", "Diagram lingkaran", "Angka"],
  },
] as const;

for (const text of languages) {
  test.describe(`saved reports in ${text.locale}`, () => {
    test.use({ locale: text.locale, timezoneId: "UTC" });
    test("reopens a filtered 30-day count and all five presentations", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const analyst = await createUser(request, ["user"], "Ayu");
      const role = await addMemberWith(request, workspace, owner, analyst, [
        "folder.view",
        "work_item.view",
        "work_item.view_field",
      ]);
      await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Website", "WEB");
        await planner.createItem(project, "Guide in English", { assignees: [owner.name] });
        await planner.createItem(project, "Guide in Indonesian");
        await planner.createItem(project, "Unrelated", { assignees: [owner.name] });
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, analyst, text);
      const choice = (name: string) => page.getByRole("combobox", { name, exact: true });
      const button = (name: string) => page.getByRole("button", { name, exact: true });
      const chart = page.getByRole("region", { name: text.chart });
      const details = page.getByRole("region", { name: text.details });
      await choice(text.measure).selectOption({ label: text.count });
      await choice(text.group).selectOption("assignees");
      await choice(text.segment).selectOption("priority");
      await page.getByText(text.dates, { exact: true }).click();
      const first = await page.locator('input[name="from"]').inputValue();
      const last = await page.locator('input[name="to"]').inputValue();
      expect(Date.parse(last) - Date.parse(first)).toBe(2505600000);
      await button(text.show).click();
      await page.getByText(text.filters, { exact: true }).click();
      await button(text.add).click();
      await choice(text.field).selectOption("title");
      await page.getByRole("textbox", { name: text.value, exact: true }).fill("Guide");
      await button(text.apply).click();
      await expect(chart.getByRole("heading")).toHaveText(text.items);
      for (const format of text.formats) {
        await choice(text.format).selectOption({ label: format });
        await page.getByRole("textbox", { name: text.name }).fill(`Guides · ${format}`);
        await button(text.save).click();
        await expect(
          choice(text.list).getByRole("option", { name: `Guides · ${format}`, exact: true }),
        ).toHaveCount(1);
      }
      await page.reload();
      await page.setViewportSize(PHONE);
      for (const format of text.formats) {
        await choice(text.list).selectOption({ label: `Guides · ${format}` });
        await expect(chart.getByRole("heading")).toHaveText(text.items);
        await expect(chart.locator("time").first()).toHaveAttribute("datetime", first);
        await expect(chart.locator("time").last()).toHaveAttribute("datetime", last);
        await expect(
          page.getByText(format, { exact: true }).filter({ visible: true }),
        ).toBeVisible();
        if (format === text.formats[0]) await expect(chart.getByRole("table")).toBeVisible();
        if (format === text.formats[2] || format === text.formats[3])
          await expect(chart.getByRole("img", { name: format })).toBeVisible();
        await chart.getByRole("button", { name: /Grace Hopper · None/ }).click();
        await expect(details.getByRole("link")).toHaveText(["WEB-1: Guide in English"]);
      }
      await changeRole(request, workspace, owner, role.name, {
        permissions: [
          "folder.view",
          "work_item.view",
          { permission: "work_item.view_field", condition: "ALL", target: "priority" },
        ],
      });
      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.unavailable);
      await expect(chart).toHaveCount(0);
      await expect(details).toHaveCount(0);
      await choice(text.list).selectOption({ label: `Guides · ${text.formats[0]}` });
      await expect(page.getByRole("main").getByRole("alert")).toHaveText(text.unavailable);
      await expect(chart).toHaveCount(0);
    });
  });
}

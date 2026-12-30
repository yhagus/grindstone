import { expect, test } from "@playwright/test";

import { createUser } from "./support/accounts";
import { PHONE } from "./support/navigation";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    signIn: "Sign in",
    password: "Password",
    measure: "Measure",
    lead: "Lead time",
    cycle: "Cycle time",
    age: "Aging",
    bottlenecks: "Status bottlenecks",
    details: "Supporting work items",
    chart: "Report chart",
    dates: "Change dates",
    first: "First day",
    last: "Last day",
    show: "Show period",
    empty: "No work items match this selection.",
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    measure: "Ukuran",
    lead: "Waktu sejak pembuatan",
    cycle: "Waktu sejak mulai",
    age: "Usia item terbuka",
    bottlenecks: "Hambatan per status",
    details: "Item kerja pendukung",
    chart: "Grafik laporan",
    dates: "Ubah tanggal",
    first: "Hari pertama",
    last: "Hari terakhir",
    show: "Tampilkan periode",
    empty: "Tidak ada item kerja yang sesuai dengan pilihan ini.",
  },
] as const;

for (const text of LANGUAGES) {
  test.describe(`flow analytics in ${text.locale}`, () => {
    test.use({ locale: text.locale });
    test("compares time to completion and drills into open work without a cycle", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Website", "WEB");
        const guide = await planner.createItem(project, "Publish the guide", { status: "Doing" });
        await planner.finishItem(guide.key);
        await planner.createItem(project, "Quick fix", { status: "Done" });
        await planner.createItem(project, "Draw diagrams");
        await planner.createItem(project, "Take photos", { status: "Doing" });
        await planner.createItem(project, "Old copy", { status: "Dropped" });
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, owner, text);
      const measure = page.getByRole("combobox", { name: text.measure, exact: true });
      const chart = page.getByRole("region", { name: text.chart });
      const details = page.getByRole("region", { name: text.details });
      const links = details.getByRole("link");
      await measure.selectOption({ label: text.lead });
      await expect(links).toHaveText(["WEB-1: Publish the guide", "WEB-2: Quick fix"]);
      await measure.selectOption({ label: text.cycle });
      await expect(links).toHaveText(["WEB-1: Publish the guide"]);
      await page.setViewportSize(PHONE);
      await measure.selectOption({ label: text.age });
      await expect(links).toHaveText(["WEB-3: Draw diagrams", "WEB-4: Take photos"]);
      await measure.selectOption({ label: text.bottlenecks });
      await chart.getByRole("button", { name: /Doing/ }).click();
      await expect(links).toHaveText(["WEB-4: Take photos"]);
      await chart.getByRole("button", { name: /Planned/ }).click();
      await expect(links).toContainText(["WEB-3: Draw diagrams"]);
      await page.getByText(text.dates, { exact: true }).click();
      await page.getByLabel(text.first, { exact: true }).fill("2000-01-01");
      await page.getByLabel(text.last, { exact: true }).fill("2000-01-02");
      await page.getByRole("button", { name: text.show, exact: true }).click();
      await expect(details.getByText(text.empty)).toBeVisible();
      await expect(chart.getByRole("button")).toHaveCount(0);
    });
  });
}

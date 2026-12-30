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
    title: "Analytics",
    measure: "Measure",
    cycle: "Cycle",
    details: "Supporting work items",
    chart: "Report chart",
    added: "Added",
    removed: "Removed",
    carried: "Carried forward",
    empty: "No work items match this selection.",
    names: ["Burndown", "Burnup", "Scope changes", "Velocity", "Throughput"],
  },
  {
    locale: "id-ID",
    signIn: "Masuk",
    password: "Kata sandi",
    title: "Analitik",
    measure: "Ukuran",
    cycle: "Siklus",
    details: "Item kerja pendukung",
    chart: "Grafik laporan",
    added: "Ditambahkan",
    removed: "Dikeluarkan",
    carried: "Dipindahkan ke siklus berikutnya",
    empty: "Tidak ada item kerja yang sesuai dengan pilihan ini.",
    names: [
      "Pekerjaan tersisa",
      "Pekerjaan selesai",
      "Perubahan cakupan",
      "Kecepatan per siklus",
      "Hasil per hari",
    ],
  },
] as const;

for (const text of LANGUAGES) {
  test.describe(`delivery analytics in ${text.locale}`, () => {
    test.use({ locale: text.locale });
    test("drills into a closure after carryover and a change to the completed category", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const january = await planWork(request, workspace, owner, async (planner) => {
        const project = await planner.createProject("Website", "WEB");
        const done = await planner.createItem(project, "Publish the guide");
        const open = await planner.createItem(project, "Take photos");
        const removed = await planner.createItem(project, "Old scope");
        const added = await planner.createItem(project, "New scope", { status: "Dropped" });
        const first = await planner.createCycle(
          project,
          "January",
          ["2027-01-01", "2027-01-31"],
          [done, open, removed],
        );
        const second = await planner.createCycle(project, "February", ["2027-02-01", "2027-02-28"]);
        await planner.startCycle(project, first);
        await planner.finishItem(done.key);
        await planner.addToCycle(project, first, [added]);
        await planner.removeFromCycle(project, first, removed);
        await planner.closeCycle(project, first, second);
        await planner.reopenCompletedCategory();
        await planner.startCycle(project, second);
        return first;
      });
      await page.goto(`/${workspace.slug}/analytics`);
      await submitSignInForm(page, owner, text);
      await expect(page.getByRole("heading", { name: text.title, level: 1 })).toBeVisible();
      const cycle = page.getByRole("combobox", { name: text.cycle, exact: true });
      await cycle.selectOption(january.id);
      const measure = page.getByRole("combobox", { name: text.measure, exact: true });
      for (const name of text.names) {
        await expect(measure.getByRole("option", { name, exact: true })).toHaveCount(1);
      }
      const chart = page.getByRole("region", { name: text.chart });
      const details = page.getByRole("region", { name: text.details });
      await expect(details.getByRole("link")).toHaveText(["WEB-2: Take photos"]);
      await expect(details.getByText(text.carried)).toBeVisible();
      for (const value of ["burnup", "velocity", "throughput"]) {
        await measure.selectOption(value);
        await expect(chart.getByRole("button").last()).toContainText("1");
        await expect(details.getByRole("link")).toHaveText(["WEB-1: Publish the guide"]);
      }
      await page.setViewportSize(PHONE);
      await measure.selectOption("scope_changes");
      await chart.getByRole("button", { name: new RegExp(text.added) }).click();
      await expect(details.getByRole("link")).toHaveText(["WEB-4: New scope"]);
      await chart.getByRole("button", { name: new RegExp(text.removed) }).click();
      await expect(details.getByRole("link")).toHaveText(["WEB-3: Old scope"]);
      await measure.selectOption("velocity");
      await cycle.selectOption({ index: 1 });
      await expect(details.getByText(text.empty)).toBeVisible();
    });
  });
}

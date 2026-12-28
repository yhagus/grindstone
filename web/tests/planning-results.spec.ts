import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const JANUARY: [string, string] = ["2027-01-04", "2027-01-15"];
const FEBRUARY: [string, string] = ["2027-02-01", "2027-02-12"];

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    items: "Work items",
    progress: "Progress",
    filter: "Filter",
    fourConditions: "Filter: 4 conditions",
    addCondition: "Add condition",
    addConditionTo: (group: string) => `Add condition to group ${group}`,
    addGroup: "Add group",
    addGroupTo: (group: string) => `Add group to group ${group}`,
    removeGroup: (position: string) => `Remove group ${position}`,
    match: "Which conditions have to hold",
    all: "All of these",
    condition: (position: string) => `Condition ${position}`,
    group: (position: string) => `Group ${position}`,
    field: "Field",
    apply: "Apply filter",
    noMatch: "No active work items match.",
    estimate: "Estimate",
    cycles: "Cycles",
    modules: "Modules",
    january: "January (Active)",
    closedJanuary: "January (Closed)",
    february: "February (Planned)",
    leadNumbers: [
      "Completed2",
      "In progress0",
      "Not started3",
      "Cancelled0",
      "Points5 of 21 completed",
      "Without an estimate1",
    ],
    guestNumbers: [
      "Completed1",
      "In progress0",
      "Not started2",
      "Cancelled0",
      "Points5 of 16 completed",
      "Without an estimate0",
    ],
    guestNumbersAfterMove: [
      "Completed1",
      "In progress0",
      "Not started1",
      "Cancelled0",
      "Points5 of 8 completed",
      "Without an estimate0",
    ],
    projectUnavailable: "This project is not available",
    fieldUnavailable:
      "This field is no longer available to you. Choose another one, or remove the condition.",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    items: "Item kerja",
    progress: "Kemajuan",
    filter: "Filter",
    fourConditions: "Filter: 4 syarat",
    addCondition: "Tambah syarat",
    addConditionTo: (group: string) => `Tambah syarat ke grup ${group}`,
    addGroup: "Tambah grup",
    addGroupTo: (group: string) => `Tambah grup ke grup ${group}`,
    removeGroup: (position: string) => `Hapus grup ${position}`,
    match: "Syarat yang harus terpenuhi",
    all: "Semua syarat ini",
    condition: (position: string) => `Syarat ${position}`,
    group: (position: string) => `Grup ${position}`,
    field: "Bidang",
    apply: "Terapkan filter",
    noMatch: "Tidak ada item kerja aktif yang cocok.",
    estimate: "Estimasi",
    cycles: "Siklus",
    modules: "Modul",
    january: "January (Aktif)",
    closedJanuary: "January (Ditutup)",
    february: "February (Direncanakan)",
    leadNumbers: [
      "Selesai2",
      "Sedang berjalan0",
      "Belum dimulai3",
      "Dibatalkan0",
      "Poin5 dari 21 selesai",
      "Tanpa estimasi1",
    ],
    guestNumbers: [
      "Selesai1",
      "Sedang berjalan0",
      "Belum dimulai2",
      "Dibatalkan0",
      "Poin5 dari 16 selesai",
      "Tanpa estimasi0",
    ],
    guestNumbersAfterMove: [
      "Selesai1",
      "Sedang berjalan0",
      "Belum dimulai1",
      "Dibatalkan0",
      "Poin5 dari 8 selesai",
      "Tanpa estimasi0",
    ],
    projectUnavailable: "Proyek ini tidak tersedia",
    fieldUnavailable:
      "Bidang ini tidak lagi tersedia untuk Anda. Pilih bidang lain, atau hapus syaratnya.",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

/** The keys of the listed work items, from top to bottom. */
function keysIn(part: Locator): Locator {
  return part.getByText(/^WEB-\d+$/);
}

function conditionAt(part: Locator, position: string, text: Text): Locator {
  return part.getByRole("group", { name: text.condition(position), exact: true });
}

/** Says in the condition at `position`, which is there already, what the field is one of. */
async function fillCondition(
  part: Locator,
  position: string,
  field: string,
  values: string[],
  text: Text,
): Promise<void> {
  const condition = conditionAt(part, position, text);
  await condition.getByLabel(text.field, { exact: true }).selectOption({ label: field });
  for (const value of values) {
    await condition.getByRole("checkbox", { name: value, exact: true }).check();
  }
}

async function filterByEstimate(page: Page, estimate: string, text: Text): Promise<void> {
  const items = page.getByRole("region", { name: text.items, exact: true });
  await items.getByRole("button", { name: text.filter, exact: true }).click();
  await items.getByRole("button", { name: text.addCondition, exact: true }).click();
  await fillCondition(items, "1", text.estimate, [estimate], text);
  await items.getByRole("button", { name: text.apply }).click();
}

function numbersOf(page: Page, text: Text): Locator {
  return page.getByRole("region", { name: text.progress, exact: true }).locator("dl > div");
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("finds the work of a module across two cycles, also after a transfer", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const plan = await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB", "Fibonacci");
        const copy = await planner.createItem(website, "Write the copy", { estimate: "5" });
        const photos = await planner.createItem(website, "Take the photos", {
          estimate: "3",
          status: "Done",
        });
        const logo = await planner.createItem(website, "Draw the logo", { estimate: "5" });
        const typos = await planner.createItem(website, "Fix the typos", { estimate: "3" });
        const domain = await planner.createItem(website, "Buy the domain", { estimate: "5" });
        const cake = await planner.createItem(website, "Order the cake", { estimate: "5" });
        const january = await planner.createCycle(website, "January", JANUARY, [copy, photos]);
        await planner.startCycle(website, january);
        const february = await planner.createCycle(website, "February", FEBRUARY, [
          logo,
          typos,
          domain,
        ]);
        await planner.createModule(website, { name: "Launch" }, [copy, photos, logo, typos, cake]);
        await planner.createModule(website, { name: "Guide" }, [copy, domain]);
        return { website, january, february };
      });
      await page.goto(`/${workspace.slug}/projects/WEB/work-items`);
      await submitSignInForm(page, owner, text);

      // The module, and in it all work of January but only the larger work of February.
      const main = page.getByRole("main");
      const apply = main.getByRole("button", { name: text.apply });
      await main.getByRole("button", { name: text.filter, exact: true }).click();
      await main.getByRole("button", { name: text.addCondition, exact: true }).click();
      await fillCondition(main, "1", text.modules, ["Launch"], text);
      await main.getByRole("button", { name: text.addGroup, exact: true }).click();
      await fillCondition(main, "2.1", text.cycles, [text.january], text);
      await main.getByRole("button", { name: text.addGroupTo("2"), exact: true }).click();
      const larger = main.getByRole("group", { name: text.group("2.2"), exact: true });
      await larger.getByLabel(text.match).selectOption({ label: text.all });
      await fillCondition(main, "2.2.1", text.cycles, [text.february], text);
      await larger.getByRole("button", { name: text.addConditionTo("2.2"), exact: true }).click();
      await fillCondition(main, "2.2.2", text.estimate, ["5"], text);
      await apply.click();
      await expect(keysIn(main)).toHaveText(["WEB-3", "WEB-2", "WEB-1"]);

      // The copy is in both modules, and still there once.
      const inModules = conditionAt(main, "1", text);
      await inModules.getByRole("checkbox", { name: "Guide", exact: true }).check();
      await apply.click();
      await expect(keysIn(main)).toHaveText(["WEB-5", "WEB-3", "WEB-2", "WEB-1"]);
      await expect(main.getByRole("button", { name: text.fourConditions })).toBeVisible();
      const nested = page.url();

      await main.getByRole("button", { name: text.removeGroup("2.2") }).click();
      await apply.click();
      await expect(keysIn(main)).toHaveText(["WEB-2", "WEB-1"]);
      const inJanuary = page.url();
      const inCycle = conditionAt(main, "2.1", text);
      await inCycle.getByRole("checkbox", { name: text.january }).uncheck();
      await inCycle.getByRole("checkbox", { name: text.february }).check();
      await apply.click();
      await expect(keysIn(main)).toHaveText(["WEB-5", "WEB-4", "WEB-3"]);
      const inFebruary = page.url();

      await planWork(request, workspace, owner, (planner) =>
        planner.closeCycle(plan.website, plan.january, plan.february),
      );
      await page.reload();
      await expect(keysIn(main)).toHaveText(["WEB-5", "WEB-4", "WEB-3", "WEB-1"]);
      await page.goto(inJanuary);
      await expect(keysIn(main)).toHaveText(["WEB-2", "WEB-1"]);
      await page.goto(nested);
      await expect(keysIn(main)).toHaveText(["WEB-5", "WEB-3", "WEB-2", "WEB-1"]);
      await main.getByRole("button", { name: text.fourConditions }).click();
      await expect(conditionAt(main, "2.1", text)).toContainText(text.closedJanuary);

      await main.getByRole("link", { name: "Write the copy" }).click();
      const editor = page.getByRole("region", { name: "WEB-1: Write the copy", exact: true });
      const cycles = editor.getByRole("group", { name: text.cycles, exact: true });
      await expect(cycles.getByRole("link")).toHaveText(["February"]);
      await page.goto(inFebruary);
      await expect(keysIn(main)).toHaveText(["WEB-5", "WEB-4", "WEB-3", "WEB-1"]);
    });

    test("shows a lead and a guest each their own part of the same plans", async ({
      page,
      request,
      browser,
    }) => {
      const owner = await createUser(request, ["user"]);
      const lead = await createUser(request, ["user"]);
      const guest = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const plan = await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB", "Fibonacci");
        const copy = await planner.createFolder(website, "Copy");
        const secret = await planner.createFolder(website, "Secret", {
          parentId: copy.id,
          isRestricted: true,
        });
        const items = [
          await planner.createItem(copy.project, "Write", { estimate: "5", status: "Done" }),
          await planner.createItem(copy.project, "Check", { estimate: "3" }),
          await planner.createItem(copy.project, "Translate", { estimate: "8" }),
          await planner.createItem(website, "Take the photos", { estimate: "5" }),
          await planner.createItem(website, "Buy the domain", { status: "Done" }),
        ];
        const january = await planner.createCycle(website, "January", JANUARY, items);
        const launch = await planner.createModule(website, { name: "Launch" }, items);
        return { website, copy, secret, january, launch };
      });
      const role = await createRole(request, workspace, owner, "Reader", [
        "folder.view",
        "work_item.view",
        "work_item.view_field",
      ]);
      await addMember(request, workspace, owner, lead);
      await assignRoles(request, workspace, owner, lead, [role], plan.website.id);
      await addMember(request, workspace, owner, guest);
      await assignRoles(request, workspace, owner, guest, [role], plan.copy.id);
      const project = `/${workspace.slug}/projects/${plan.website.id}`;
      const modulePath = `${project}/modules/${plan.launch.id}`;
      const cyclePath = `${project}/cycles/${plan.january.id}`;

      const context = await browser.newContext({ locale: text.locale });
      const leadPage = await context.newPage();
      const views = [
        {
          viewer: leadPage,
          account: lead,
          numbers: text.leadNumbers,
          all: ["WEB-5", "WEB-4", "WEB-3", "WEB-2", "WEB-1"],
          five: "5",
          estimatedFive: ["WEB-4", "WEB-1"],
        },
        {
          viewer: page,
          account: guest,
          numbers: text.guestNumbers,
          all: ["WEB-3", "WEB-2", "WEB-1"],
          // They cannot find out the scale of the project.
          five: "5 (Fibonacci)",
          estimatedFive: ["WEB-1"],
        },
      ];
      for (const { viewer, account, numbers, all, five, estimatedFive } of views) {
        const main = viewer.getByRole("main");
        await viewer.goto(modulePath);
        await submitSignInForm(viewer, account, text);
        await expect(numbersOf(viewer, text)).toHaveText([...numbers]);
        await expect(keysIn(main)).toHaveText(all);
        await filterByEstimate(viewer, five, text);
        await expect(keysIn(main)).toHaveText(estimatedFive);
        await viewer.goto(cyclePath);
        await expect(numbersOf(viewer, text)).toHaveText([...numbers]);
        await expect(keysIn(main)).toHaveText(all);
        await filterByEstimate(viewer, five, text);
        await expect(keysIn(main)).toHaveText(estimatedFive);
      }

      // The restricted folder is inside the one that the guest reaches, but their role does not count there.
      await planWork(request, workspace, owner, (planner) =>
        planner.moveItem("WEB-3", plan.secret.project),
      );
      const main = page.getByRole("main");
      for (const path of [modulePath, cyclePath]) {
        await page.goto(path);
        await expect(numbersOf(page, text)).toHaveText([...text.guestNumbersAfterMove]);
        await expect(keysIn(main)).toHaveText(["WEB-2", "WEB-1"]);
      }
      await filterByEstimate(page, "8 (Fibonacci)", text);
      await expect(main.getByText(text.noMatch)).toBeVisible();
      const { search: filter } = new URL(page.url());

      await assignRoles(request, workspace, owner, guest, [], plan.copy.id);
      await page.reload();
      const unavailable = page.getByRole("heading", { name: text.projectUnavailable });
      await expect(unavailable).toBeVisible();
      await page.goto(modulePath);
      await expect(unavailable).toBeVisible();
      await page.goto(`/${workspace.slug}/work-items${filter}`);
      await expect(conditionAt(main, "1", text)).toContainText(text.fieldUnavailable);
      await expect(keysIn(main)).toHaveCount(0);
      await expect(main.getByText("Fibonacci")).toHaveCount(0);
      await context.close();
    });
  });
}

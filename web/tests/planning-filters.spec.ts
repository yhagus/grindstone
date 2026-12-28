import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { PHONE, smallTargets } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { planWork } from "./support/projects";
import type { WorkItem } from "./support/projects";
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
    addItems: "Add work items",
    candidates: (plan: string) => `Work items to add to ${plan}`,
    addChosen: "Add chosen work items",
    missing: "Choose at least one work item.",
    twoChosen: "2 work items chosen",
    itemsAdded: "2 work items are added.",
    choosePage: "Choose all that are loaded",
    filter: "Filter",
    oneCondition: "Filter: 1 condition",
    addCondition: "Add condition",
    condition: (position: string) => `Condition ${position}`,
    field: "Field",
    apply: "Apply filter",
    clear: "Clear filter",
    list: "List",
    estimate: "Estimate",
    status: "Status",
    cycles: "Cycles",
    modules: "Modules",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    items: "Item kerja",
    addItems: "Tambahkan item kerja",
    candidates: (plan: string) => `Item kerja untuk ditambahkan ke ${plan}`,
    addChosen: "Tambahkan yang dipilih",
    missing: "Pilih paling sedikit satu item kerja.",
    twoChosen: "2 item kerja dipilih",
    itemsAdded: "2 item kerja sudah ditambahkan.",
    choosePage: "Pilih semua yang sudah dimuat",
    filter: "Filter",
    oneCondition: "Filter: 1 syarat",
    addCondition: "Tambah syarat",
    condition: (position: string) => `Syarat ${position}`,
    field: "Bidang",
    apply: "Terapkan filter",
    clear: "Kosongkan filter",
    list: "Daftar",
    estimate: "Estimasi",
    status: "Status",
    cycles: "Siklus",
    modules: "Modul",
  },
] as const;
type Text = (typeof LANGUAGES)[number];
const [ENGLISH] = LANGUAGES;

function itemsOf(page: Page, text: Text = ENGLISH): Locator {
  return page.getByRole("region", { name: text.items, exact: true });
}

/** The work items that the plan does not have yet. */
function candidatesFor(page: Page, plan: string, text: Text = ENGLISH): Locator {
  return page.getByRole("group", { name: text.candidates(plan), exact: true });
}

/** The keys of the work items in a list, from top to bottom. */
function keysIn(part: Locator): Locator {
  return part.getByText(/^WEB-\d+$/);
}

/** Adds a condition to the open filter in `part` and leaves the choice of its values open. */
async function addCondition(
  part: Locator,
  position: string,
  field: string,
  text: Text = ENGLISH,
): Promise<Locator> {
  await part.getByRole("button", { name: text.addCondition, exact: true }).click();
  const condition = part.getByRole("group", { name: text.condition(position), exact: true });
  await condition.getByLabel(text.field, { exact: true }).selectOption({ label: field });
  return condition;
}

function effect(operator: string, value: string) {
  return { condition: { field: "status.effect", operator, operands: [{ text: value }] } };
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("plans the work of two folders by its estimate and finds it again in the module", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { february, launch } = await planWork(request, workspace, owner, async (planner) => {
        const website = await planner.createProject("Website", "WEB", "Fibonacci");
        const copy = await planner.createFolder(website, "Copy");
        const pictures = await planner.createFolder(website, "Pictures");
        const texts = await planner.createItem(copy.project, "Write the copy", { estimate: "5" });
        const typos = await planner.createItem(copy.project, "Fix the typos", { estimate: "3" });
        await planner.createItem(pictures.project, "Take the photos", { estimate: "5" });
        const crops = await planner.createItem(pictures.project, "Crop the photos");
        await planner.createItem(website, "Buy the domain", { estimate: "5" });
        const logo = await planner.createItem(website, "Draw the logo", {
          estimate: "5",
          status: "Doing",
        });
        return {
          february: await planner.createCycle(website, "February", FEBRUARY),
          launch: await planner.createModule(website, { name: "Launch" }, [
            texts,
            typos,
            crops,
            logo,
          ]),
        };
      });
      await page.goto(`/${workspace.slug}/projects/WEB/cycles/${february.id}`);
      await submitSignInForm(page, owner, text);

      const items = itemsOf(page, text);
      await items.getByRole("button", { name: text.addItems }).click();
      const candidates = candidatesFor(page, "February", text);
      await candidates.getByRole("button", { name: text.addChosen }).click();
      await expect(candidates.getByRole("alert")).toHaveText(text.missing);
      await candidates.getByRole("button", { name: text.filter, exact: true }).click();
      const inLists = await addCondition(candidates, "1", text.list, text);
      await inLists.getByRole("checkbox", { name: "List of Copy" }).check();
      await inLists.getByRole("checkbox", { name: "List of Pictures" }).check();
      const estimated = await addCondition(candidates, "2", text.estimate, text);
      await expect(estimated.getByRole("checkbox")).toHaveCount(7);
      await estimated.getByRole("checkbox", { name: "5", exact: true }).check();
      await candidates.getByRole("button", { name: text.apply }).click();
      await expect(candidates.getByRole("checkbox", { name: /^WEB-/ })).toHaveCount(2);
      await candidates.getByRole("checkbox", { name: "WEB-1: Write the copy" }).check();
      await candidates.getByRole("checkbox", { name: "WEB-3: Take the photos" }).check();
      await expect(candidates.getByText(text.twoChosen)).toBeVisible();
      await candidates.getByRole("button", { name: text.addChosen }).click();
      await expect(items.getByText(text.itemsAdded)).toBeVisible();
      await expect(candidates.getByRole("checkbox", { name: /^WEB-/ })).toHaveCount(0);
      await expect(keysIn(items)).toHaveText(["WEB-3", "WEB-1"]);

      await page.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
      await expect(keysIn(items)).toHaveText(["WEB-6", "WEB-4", "WEB-2", "WEB-1"]);
      await items.getByRole("button", { name: text.filter, exact: true }).click();
      const byEstimate = await addCondition(items, "1", text.estimate, text);
      await byEstimate.getByRole("checkbox", { name: "5", exact: true }).check();
      await items.getByRole("button", { name: text.apply }).click();
      await expect(keysIn(items)).toHaveText(["WEB-6", "WEB-1"]);
      const byStatus = await addCondition(items, "2", text.status, text);
      await byStatus.getByRole("checkbox", { name: "Planned", exact: true }).check();
      await items.getByRole("button", { name: text.apply }).click();
      await expect(keysIn(items)).toHaveText(["WEB-1"]);
      await page.reload();
      await expect(keysIn(items)).toHaveText(["WEB-1"]);

      await items.getByRole("link", { name: "Write the copy" }).click();
      const editor = page.getByRole("region", { name: "WEB-1: Write the copy", exact: true });
      const cyclesOfItem = editor.getByRole("group", { name: text.cycles, exact: true });
      await expect(cyclesOfItem.getByRole("link")).toHaveText(["February"]);
      const modulesOfItem = editor.getByRole("group", { name: text.modules, exact: true });
      await expect(modulesOfItem.getByRole("link")).toHaveText(["Launch"]);
    });
  });
}

test("keeps the condition of the page whatever the user filters by", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const january = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB");
    const copy = await planner.createItem(website, "Write the copy");
    const photos = await planner.createItem(website, "Take the photos", { status: "Doing" });
    await planner.createItem(website, "Fix the typos", { status: "Doing" });
    return planner.createCycle(website, "January", JANUARY, [copy, photos]);
  });
  const path = `/${workspace.slug}/projects/WEB/cycles/${january.id}`;
  const anyEffect = {
    any: [effect("is_any_of", "in_progress"), effect("is_none_of", "in_progress")],
  };
  await page.goto(`${path}?${new URLSearchParams({ filter: JSON.stringify(anyEffect) })}`);
  await submitSignInForm(page, owner);
  const items = itemsOf(page);
  await expect(keysIn(items)).toHaveText(["WEB-2", "WEB-1"]);

  // What the API refuses is marked where the user sees it, not where the page put it.
  const broken = { all: [effect("is_any_of", "asleep"), effect("is_any_of", "in_progress")] };
  await page.goto(`${path}?${new URLSearchParams({ filter: JSON.stringify(broken) })}`);
  const problem = "Enter or choose a value that this field can have.";
  const first = items.getByRole("group", { name: "Condition 1", exact: true });
  await expect(first).toContainText(problem);
  const second = items.getByRole("group", { name: "Condition 2", exact: true });
  await expect(second).not.toContainText(problem);
  await first.getByRole("button", { name: "Remove condition 1" }).click();
  await items.getByRole("button", { name: "Apply filter" }).click();
  await expect(keysIn(items)).toHaveText(["WEB-2"]);
  await items.getByRole("button", { name: "Clear filter" }).click();
  await expect(keysIn(items)).toHaveText(["WEB-2", "WEB-1"]);
});

test("chooses work over several pages in the order of its estimate", async ({ page, request }) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const launch = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "T-shirt sizes");
    await planner.createItem(website, "Plan the launch", { estimate: "L" });
    await planner.createItem(website, "Order the cake", { estimate: "S" });
    for (let number = 3; number <= 52; number += 1) {
      await planner.createItem(website, "Write a page", { estimate: "M" });
    }
    return planner.createModule(website, { name: "Launch" });
  });
  await page.goto(`/${workspace.slug}/projects/WEB/modules/${launch.id}`);
  await submitSignInForm(page, owner);
  const items = itemsOf(page);
  await items.getByRole("button", { name: "Add work items" }).click();
  const candidates = candidatesFor(page, "Launch");
  await candidates.getByRole("button", { name: "Sort", exact: true }).click();
  await candidates.getByRole("button", { name: "Add sort field" }).click();
  await candidates.getByLabel("Field", { exact: true }).selectOption({ label: "Estimate" });
  const first = candidates.getByRole("checkbox", { name: /^WEB-/ }).first();
  await expect(first).toHaveAccessibleName("WEB-2: Order the cake");
  await candidates.getByRole("checkbox", { name: "Choose all that are loaded" }).check();
  await expect(candidates.getByText("50 work items chosen")).toBeVisible();
  await candidates.getByRole("button", { name: "Show more work items" }).click();
  await expect(candidates.getByRole("checkbox", { name: /^WEB-/ })).toHaveCount(52);
  await candidates.getByRole("checkbox", { name: "WEB-1: Plan the launch" }).check();
  await candidates.getByText("Show the chosen ones").click();
  await candidates.getByRole("button", { name: "Do not add: WEB-2: Order the cake" }).click();
  await candidates.getByRole("button", { name: "Add chosen work items" }).click();
  await expect(items.getByText("50 work items are added.")).toBeVisible();
  await expect(candidates.getByRole("checkbox", { name: /^WEB-/ })).toHaveCount(2);
  await expect(candidates.getByRole("checkbox", { name: "WEB-2: Order the cake" })).toBeVisible();
});

test("offers the estimates, cycles and modules of every project across the workspace", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "T-shirt sizes");
    const copy = await planner.createItem(website, "Write the copy", { estimate: "M" });
    const photos = await planner.createItem(website, "Take the photos", { estimate: "S" });
    await planner.createItem(website, "Fix the typos");
    const december = await planner.createCycle(
      website,
      "December",
      ["2026-12-01", "2026-12-11"],
      [copy],
    );
    await planner.closeCycle(website, await planner.startCycle(website, december));
    await planner.createCycle(website, "January", JANUARY, [photos]);
    const guide = await planner.createModule(website, { name: "Guide" }, [copy]);
    await planner.archiveModule(website, guide);
    const shop = await planner.createProject("Shop", "SHOP", "Hours");
    await planner.createCycle(shop, "January", JANUARY);
    await planner.createModule(shop, { name: "Prices" });
  });
  await page.goto(`/${workspace.slug}/work-items`);
  await submitSignInForm(page, owner);
  const main = page.getByRole("main");
  await expect(keysIn(main)).toHaveText(["WEB-3", "WEB-2", "WEB-1"]);
  await main.getByRole("button", { name: "Filter", exact: true }).click();
  const condition = await addCondition(main, "1", "Cycles");
  const choices = condition.getByRole("checkbox");
  await expect(choices).toHaveCount(3);
  await condition.getByRole("checkbox", { name: "January (Planned, Shop)" }).check();
  await condition.getByRole("checkbox", { name: "December (Closed, Website)" }).check();
  await main.getByRole("button", { name: "Apply filter" }).click();
  await expect(keysIn(main)).toHaveText(["WEB-1"]);

  const field = condition.getByLabel("Field", { exact: true });
  await field.selectOption({ label: "Modules" });
  await expect(choices).toHaveCount(2);
  await expect(condition.getByRole("checkbox", { name: "Prices (Shop)" })).toBeVisible();
  await condition.getByRole("checkbox", { name: "Guide (Archived, Website)" }).check();
  await main.getByRole("button", { name: "Apply filter" }).click();
  await expect(keysIn(main)).toHaveText(["WEB-1"]);

  await field.selectOption({ label: "Estimate" });
  await condition.getByLabel("Comparison").selectOption({ label: "is not empty" });
  await main.getByRole("button", { name: "Apply filter" }).click();
  await main.getByRole("button", { name: "Sort", exact: true }).click();
  await main.getByRole("button", { name: "Add sort field" }).click();
  const sort = main.getByRole("group", { name: "Sort field 1" });
  await sort.getByLabel("Field", { exact: true }).selectOption({ label: "Estimate" });
  await expect(keysIn(main)).toHaveText(["WEB-2", "WEB-1"]);
  await sort.getByLabel("Direction").selectOption({ label: "Descending" });
  await expect(keysIn(main)).toHaveText(["WEB-1", "WEB-2"]);
});

test("shows somebody who reaches only a folder their part of a filtered cycle", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const guest = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const folder = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "Fibonacci");
    const branch = await planner.createFolder(website, "Copy");
    const copy = await planner.createItem(branch.project, "Write the copy", { estimate: "5" });
    await planner.createItem(branch.project, "Fix the typos", { estimate: "3" });
    const photos = await planner.createItem(website, "Take the photos", { estimate: "5" });
    await planner.createCycle(website, "Secret", FEBRUARY, [photos]);
    await planner.createCycle(website, "January", JANUARY, [copy, photos]);
    return branch;
  });
  await addMember(request, workspace, owner, guest);
  const permissions = ["folder.view", "work_item.view", "work_item.view_field"] as const;
  const role = await createRole(request, workspace, owner, "Reader", [...permissions]);
  await assignRoles(request, workspace, owner, guest, [role], folder.id);
  await page.goto(`/${workspace.slug}/work-items`);
  await submitSignInForm(page, guest);
  const main = page.getByRole("main");
  await expect(keysIn(main)).toHaveText(["WEB-2", "WEB-1"]);

  await main.getByRole("button", { name: "Filter", exact: true }).click();
  const condition = await addCondition(main, "1", "Cycles");
  await expect(condition.getByRole("checkbox")).toHaveCount(1);
  await condition.getByRole("checkbox", { name: "January (Planned)" }).check();
  await main.getByRole("button", { name: "Apply filter" }).click();
  await expect(keysIn(main)).toHaveText(["WEB-1"]);

  // They cannot find out the scale of the project, so each scale of the workspace is there by its name.
  const estimated = await addCondition(main, "2", "Estimate");
  await estimated.getByRole("checkbox", { name: "3 (Fibonacci)", exact: true }).check();
  await main.getByRole("button", { name: "Apply filter" }).click();
  await expect(main.getByText("No active work items match.")).toBeVisible();
});

for (const theme of ["light", "dark"] as const) {
  test(`fits the choice of work on a phone in the ${theme} theme`, async ({ page, request }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const january = await planWork(request, workspace, owner, async (planner) => {
      const website = await planner.createProject("Website", "WEB", "Hours");
      const added: WorkItem[] = [
        await planner.createItem(website, "Write the copy", { estimate: "0.5" }),
      ];
      await planner.createItem(website, "Take the photos", { status: "Doing", estimate: "1" });
      return planner.createCycle(website, "January", JANUARY, added);
    });
    await savePreferences(request, owner, { theme });
    await page.setViewportSize(PHONE);
    await page.goto(`/${workspace.slug}/projects/WEB/cycles/${january.id}`);
    await submitSignInForm(page, owner);
    await itemsOf(page).getByRole("button", { name: "Add work items" }).click();
    const candidates = candidatesFor(page, "January");
    await candidates.getByRole("checkbox", { name: "WEB-2: Take the photos" }).check();
    await candidates.getByText("Show the chosen ones").click();
    await candidates.getByRole("button", { name: "Filter", exact: true }).click();
    const condition = await addCondition(candidates, "1", "Estimate");
    await expect(condition.getByRole("checkbox").first()).toBeVisible();

    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320);
    expect(await smallTargets(page, "main section [role=group]")).toEqual([]);
    expect(await findFaintParts(page, "main")).toEqual([]);
  });
}

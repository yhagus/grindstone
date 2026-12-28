import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { cardOf, cardsIn, columnOf, dragCard, openLive } from "./support/boards";
import { planWork } from "./support/projects";
import { submitSignInForm } from "./support/signIn";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    noValue: "No value",
    moved: "WEB-1 is now in M.",
    move: (key: string) => `Move ${key} to`,
    estimate: "Estimate",
    cycles: "Cycles",
    modules: "Modules",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    noValue: "Tanpa nilai",
    moved: "WEB-1 sekarang ada di M.",
    move: (key: string) => `Pindahkan ${key} ke`,
    estimate: "Estimasi",
    cycles: "Siklus",
    modules: "Modul",
  },
] as const;
const [ENGLISH] = LANGUAGES;

/** Two planned work items in the project Website, WEB-1 of size S and WEB-2 without an estimate. */
async function planWebsite(request: APIRequestContext) {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const plan = await planWork(request, workspace, owner, async (planner) => {
    const website = await planner.createProject("Website", "WEB", "T-shirt sizes");
    const copy = await planner.createItem(website, "Write the copy", { estimate: "S" });
    const shop = await planner.createItem(website, "Open the shop");
    const january = await planner.createCycle(
      website,
      "January",
      ["2027-01-04", "2027-01-15"],
      [copy],
    );
    const launch = await planner.createModule(website, { name: "Launch" }, [copy, shop]);
    return { website, copy, shop, january, launch };
  });
  return { owner, workspace, ...plan, path: `/${workspace.slug}/projects/WEB/work-items` };
}

function readEstimate(
  request: APIRequestContext,
  workspace: Awaited<ReturnType<typeof createWorkspace>>,
  owner: Account,
  key: string,
): Promise<string | undefined> {
  return planWork(request, workspace, owner, async (planner) => {
    const { estimateLabel } = await planner.readItem(key);
    return estimateLabel;
  });
}

/** How many work items are completed, in progress, not started, cancelled and without an estimate. */
function numbersOf(page: Page): Locator {
  return page.getByRole("region", { name: "Progress" }).getByRole("definition");
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("estimates on a Board, and moves nothing between cycles or modules there", async ({
      browser,
      request,
    }) => {
      const { owner, workspace, path } = await planWebsite(request);
      const { page } = await openLive(browser, owner, `${path}?view=board&group=estimate`, text);
      await expect(cardsIn(page, "S")).toHaveText(["Write the copy"]);
      await expect(cardsIn(page, text.noValue)).toHaveText(["Open the shop"]);
      await expect(columnOf(page, "XL")).toBeVisible();

      await dragCard(page, "Write the copy", "M");
      await expect(page.getByText(text.moved, { exact: true })).toBeAttached();
      await expect(cardsIn(page, "M")).toHaveText(["Write the copy"]);
      expect(await readEstimate(request, workspace, owner, "WEB-1")).toBe("M");

      for (const [field, column] of [
        ["cycles", "January"],
        ["modules", "Launch"],
      ]) {
        await page.goto(`${path}?view=board&group=${field}`);
        await expect(cardsIn(page, column ?? "")).toContainText(["Write the copy"]);
        await expect(page.getByRole("button", { name: text.move("WEB-1") })).toHaveCount(0);
        await expect(cardOf(page, "Write the copy").first().getByRole("button")).toHaveCount(0);
      }
    });

    test("shows estimates, cycles and modules in a Spreadsheet and edits the estimate there", async ({
      browser,
      request,
    }) => {
      const { owner, workspace, path } = await planWebsite(request);
      const view = "view=spreadsheet&sort=estimate&properties=estimate,cycles,modules";
      const { page } = await openLive(browser, owner, `${path}?${view}`, text);
      const grid = page.getByRole("grid");
      for (const name of [text.estimate, text.cycles, text.modules]) {
        await expect(grid.getByRole("columnheader", { name })).toBeVisible();
      }
      const row = grid.getByRole("row").filter({ hasText: "Write the copy" });
      await expect(row.getByRole("gridcell", { name: "January" })).toBeVisible();
      await expect(row.getByRole("gridcell", { name: "Launch" })).toBeVisible();
      await expect(row.getByRole("gridcell", { name: "January" }).getByRole("button")).toHaveCount(
        0,
      );

      await row.getByRole("button", { name: `${text.estimate}:` }).click();
      const editor = page.getByRole("dialog", { name: `${text.estimate}, WEB-1` });
      await editor.getByRole("combobox", { name: text.estimate }).selectOption({ label: "L" });
      await page.keyboard.press("Escape");
      await expect(row.getByRole("button", { name: `${text.estimate}: L` })).toBeVisible();
      expect(await readEstimate(request, workspace, owner, "WEB-1")).toBe("L");
    });
  });
}

test("estimates several work items at once", async ({ page, request }) => {
  const { owner, workspace, path } = await planWebsite(request);
  await page.goto(`${path}?properties=estimate`);
  await submitSignInForm(page, owner);
  for (const item of ["WEB-1: Write the copy", "WEB-2: Open the shop"]) {
    await page.getByRole("checkbox", { name: `Choose ${item}` }).check();
  }
  await page.getByRole("button", { name: "Edit", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog
    .getByRole("combobox", { name: "Property to change" })
    .selectOption({ label: "Estimate" });
  await dialog
    .getByRole("combobox", { name: "Estimate", exact: true })
    .selectOption({ label: "XL" });
  await dialog.getByRole("button", { name: "Change 2 work items" }).click();
  await expect(dialog).toHaveCount(0);
  for (const key of ["WEB-1", "WEB-2"]) {
    expect(await readEstimate(request, workspace, owner, key)).toBe("XL");
  }
});

test("follows what others plan in a list, a cycle and a module", async ({ browser, request }) => {
  const { owner, workspace, website, shop, january, launch, path } = await planWebsite(request);
  const project = `/${workspace.slug}/projects/WEB`;
  const [list, cycle, module] = await Promise.all(
    [
      `${path}?group=cycles`,
      `${project}/cycles/${january.id}`,
      `${project}/modules/${launch.id}`,
    ].map(async (address) => (await openLive(browser, owner, address, ENGLISH)).page),
  );
  if (!list || !cycle || !module) throw new Error("A page is missing.");
  const inCycle = cycle.getByRole("region", { name: "Work items" });
  const inModule = module.getByRole("region", { name: "Work items" });
  const group = (name: string) => list.getByRole("region", { name }).locator("[data-item-id]");
  await expect(group("January")).toHaveText(["Write the copy"]);
  await expect(group("No value")).toHaveText(["Open the shop"]);
  await expect(inCycle.locator("[data-item-id]")).toHaveText(["Write the copy"]);
  await expect(numbersOf(cycle)).toHaveText(["0", "0", "1", "0", "0"]);
  await expect(inModule.locator("[data-item-id]")).toHaveCount(2);
  await expect(numbersOf(module)).toHaveText(["0", "0", "2", "0", "1"]);

  await planWork(request, workspace, owner, async (planner) => {
    await planner.addToCycle(website, january, [shop]);
    await planner.trashItem(await planner.readItem("WEB-1"));
  });

  await expect(group("January")).toHaveText(["Open the shop"]);
  await expect(group("No value")).toHaveCount(0);
  await expect(inCycle.locator("[data-item-id]")).toHaveText(["Open the shop"]);
  await expect(numbersOf(cycle)).toHaveText(["0", "0", "1", "0", "1"]);
  await expect(inModule.locator("[data-item-id]")).toHaveText(["Open the shop"]);
  await expect(numbersOf(module)).toHaveText(["0", "0", "1", "0", "1"]);

  // The cycle ends for somebody who looks at it.
  await planWork(request, workspace, owner, async (planner) => {
    await planner.closeCycle(website, await planner.startCycle(website, january));
  });
  await expect(cycle.getByRole("region", { name: "Results" })).toContainText("Open the shop");
});

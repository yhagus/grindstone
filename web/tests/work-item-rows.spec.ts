import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { blockLiveLine } from "./support/liveUpdates";
import { submitSignInForm } from "./support/signIn";
import {
  allowTransition,
  changeWorkItem,
  createManyWorkItems,
  createWorkplace,
  scrollThrough,
} from "./support/workItems";
import { assignRoles, changeRole, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    status: "Status",
    priority: "Priority",
    dueDate: "Due date",
    assignees: "Assignees",
    headings: ["Choice", "Work item", "Priority", "Environment"],
    move: "Move",
    close: "Close",
    saved: "All changes are saved.",
    storedNow: "Saved now: Low",
    changedMeanwhile: /^Somebody changed this work item in the meantime/,
    permissionLost: /^You can no longer change this, so your input is not saved: Priority\./,
    yourInput: "Your input:",
    saveInput: "Save my input",
    discardInput: "Discard my input",
    total: "170 work items",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    status: "Status",
    priority: "Prioritas",
    dueDate: "Tenggat",
    assignees: "Penerima tugas",
    headings: ["Pilihan", "Item kerja", "Prioritas", "Environment"],
    move: "Pindahkan",
    close: "Tutup",
    saved: "Semua perubahan sudah disimpan.",
    storedNow: "Tersimpan sekarang: Low",
    changedMeanwhile: /^Seseorang sudah mengubah item kerja ini sementara itu/,
    permissionLost:
      /^Anda tidak lagi dapat mengubah ini, jadi isian Anda tidak disimpan: Prioritas\./,
    yourInput: "Isian Anda:",
    saveInput: "Simpan isian saya",
    discardInput: "Buang isian saya",
    total: "170 item kerja",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

const ENVIRONMENT = {
  key: "environment",
  name: "Environment",
  type: "select",
  config: {
    options: [
      { name: "Staging", color: "#0091ff" },
      { name: "Production", color: "#e5484d" },
    ],
  },
} as const;

/** `Import 001` to `Import 170`, for a count of 170. */
function numbered(name: string, count: number): string[] {
  return Array.from({ length: count }, (_, at) => `${name} ${String(at + 1).padStart(3, "0")}`);
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

function linkTo(page: Page, title: string): Locator {
  return page.getByRole("main").getByRole("link", { name: title, exact: true });
}

function rowOf(page: Page, title: string): Locator {
  return page.getByRole("main").getByRole("row").filter({ hasText: title });
}

/** The cell with the value of a property that the user may change. */
function cellOf(page: Page, title: string, property: string): Locator {
  return rowOf(page, title).getByRole("button", { name: new RegExp(`^${property}:`) });
}

/** The titles of the rows on the page, from top to bottom. */
function shownTitles(page: Page): Locator {
  return page.getByRole("main").getByRole("row").getByRole("link");
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("scrolls through a large list and shows each work item once", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
      const titles = numbered("Import", 170);
      const items = titles.map((title) => ({ listId, title }));
      await createManyWorkItems(request, workspace, owner, items);
      await blockLiveLine(page);
      let queries = 0;
      page.on("request", (sent) => {
        const isQuery = sent.method() === "POST" && sent.url().endsWith("/work-item-query");
        if (isQuery) queries += 1;
      });
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?sort=title`);

      await expect(linkTo(page, "Import 001")).toBeVisible();
      await expect(page.getByText(text.total, { exact: true })).toBeVisible();
      await expect(page.getByRole("table")).toHaveAttribute("aria-rowcount", "171");
      expect(await scrollThrough(page, shownTitles(page), "Import 170")).toEqual(titles);
      await expect(rowOf(page, "Import 170")).toHaveAttribute("aria-rowindex", "171");
      expect(queries).toBe(3);
    });

    test("moves with J and K over the pages and returns from the details to the same row", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => []);
      const items = numbered("Import", 60).map((title) => ({ listId, title }));
      await createManyWorkItems(request, workspace, owner, items);
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?sort=title`);
      await expect(linkTo(page, "Import 001")).toBeVisible();

      const { keyboard } = page;
      for (let press = 0; press < 53; press++) await keyboard.press("j");
      await expect(linkTo(page, "Import 053")).toBeFocused();
      await expect(linkTo(page, "Import 053")).toBeInViewport({ ratio: 1 });
      await keyboard.press("k");
      await expect(linkTo(page, "Import 052")).toBeFocused();
      const readScroll = () => page.evaluate(() => Math.round(window.scrollY));
      const before = await readScroll();
      expect(before).toBeGreaterThan(1000);

      await keyboard.press("Enter");
      await expect(page).toHaveURL(/item=ATL-\d+/);
      await expect(page.getByRole("heading", { name: /: Import 052$/ })).toBeAttached();
      await keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);
      await expect(linkTo(page, "Import 052")).toBeFocused();
      await expect.poll(readScroll).toBe(before);

      await keyboard.press("Enter");
      await expect(page.getByRole("heading", { name: /: Import 052$/ })).toBeAttached();
      await keyboard.press("j");
      await expect(page.getByRole("heading", { name: /: Import 053$/ })).toBeAttached();
      await page.goBack();
      await expect(page).not.toHaveURL(/item=/);
      await expect(linkTo(page, "Import 053")).toBeFocused();
      expect(Math.abs((await readScroll()) - before)).toBeLessThan(80);
    });

    test("shows groups with chosen columns over several pages, and closes one", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, statuses, priorities, options } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        () => [],
      );
      const toItem = (title: string, statusId: string | undefined) => ({
        listId,
        title,
        statusId,
        priorityId: priorities.Urgent,
        customFields: { environment: options.Staging },
      });
      const pending = numbered("Import", 125);
      const waiting = numbered("Review", 25);
      await createManyWorkItems(request, workspace, owner, [
        ...pending.map((title) => toItem(title, statuses.Pending)),
        ...waiting.map((title) => toItem(title, statuses.Waiting)),
      ]);
      const path = `/${workspace.slug}/lists/${listId}`;
      const view = "sort=title&group=status&properties=priority,environment";
      await signInAndOpen(page, owner, text, `${path}?${view}`);
      const main = page.getByRole("main");
      const first = main.getByRole("region", { name: "Pending" });
      const second = main.getByRole("region", { name: "Waiting" });

      await expect(first.getByRole("columnheader")).toHaveText([...text.headings]);
      await expect(first.getByRole("table")).toHaveAttribute("aria-rowcount", "126");
      await expect(rowOf(page, "Import 001").getByRole("cell").nth(2)).toHaveText(
        `${text.priority}: Urgent`,
      );
      await expect(rowOf(page, "Import 001").getByRole("cell").nth(3)).toHaveText(
        "Environment: Staging",
      );
      const seen = await scrollThrough(page, shownTitles(page), "Review 025");
      expect(seen.filter((title) => title.startsWith("Import"))).toEqual(pending);
      expect(seen.filter((title) => title.startsWith("Review"))).toEqual(waiting);

      const last = linkTo(page, "Import 125");
      await second.getByRole("heading").scrollIntoViewIfNeeded();
      await linkTo(page, "Review 003").focus();
      for (const _ of ["Review 002", "Review 001", "Import 125"]) await page.keyboard.press("k");
      await expect(last).toBeFocused();
      await expect(last).toBeInViewport({ ratio: 1 });
      await page.keyboard.press("j");
      await expect(linkTo(page, "Review 001")).toBeFocused();

      await first.getByRole("button", { name: "Pending" }).click();
      await expect(first.getByRole("row")).toHaveCount(0);
      await expect(first.getByRole("button", { name: "Pending" })).toHaveAttribute(
        "aria-expanded",
        "false",
      );
      await expect(linkTo(page, "Review 001")).toBeInViewport();
      await expect(second.getByRole("heading")).toContainText("25");
    });

    test("edits values in a row and keeps the focus and the row", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, statuses } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        ({ priorities, ...choices }) => [
          { title: "Pay by card", priorityId: priorities.Low, statusId: choices.statuses.Waiting },
          { title: "Pay by bank", priorityId: priorities.Urgent },
          { title: "Pay by phone", priorityId: priorities.Urgent },
        ],
      );
      await allowTransition(request, workspace, owner, listId, [statuses.Pending, statuses.Done]);
      await allowTransition(request, workspace, owner, listId, [statuses.Done, statuses.Pending]);
      const path = `/${workspace.slug}/lists/${listId}`;
      const view =
        "group=priority&properties=status,priority,due_date,environment,assignees,project";
      await signInAndOpen(page, owner, text, `${path}?${view}`);
      const { keyboard } = page;
      const editor = page.getByRole("dialog");
      const urgent = page.getByRole("main").getByRole("region", { name: "Urgent" });

      const environment = cellOf(page, "Pay by bank", "Environment");
      await environment.press("Enter");
      await expect(editor.getByRole("combobox", { name: "Environment" })).toBeFocused();
      await editor
        .getByRole("combobox", { name: "Environment" })
        .selectOption({ label: "Staging" });
      await expect(environment).toHaveText("Environment: Staging");
      await expect(editor.getByText(text.saved)).toBeVisible();
      await keyboard.press("Escape");
      await expect(editor).toHaveCount(0);
      await expect(environment).toBeFocused();

      const due = cellOf(page, "Pay by bank", text.dueDate);
      await due.press("Enter");
      await expect(editor.getByLabel(text.dueDate, { exact: true })).toBeFocused();
      await editor.getByLabel(text.dueDate, { exact: true }).fill("2026-01-05");
      await keyboard.press("Escape");
      await expect(due).toHaveText(`${text.dueDate}: 5 Jan 2026`);
      await expect(due).toBeFocused();

      const people = cellOf(page, "Pay by bank", text.assignees);
      await people.press("Enter");
      await editor.getByRole("checkbox", { name: new RegExp(owner.name) }).check();
      await keyboard.press("Escape");
      await expect(people).toHaveText(`${text.assignees}: ${owner.name}`);

      const status = cellOf(page, "Pay by bank", text.status);
      await status.press("Enter");
      await expect(editor.getByRole("combobox")).toBeFocused();
      await editor.getByRole("combobox").selectOption({ label: "Done" });
      await editor.getByRole("button", { name: text.move, exact: true }).click();
      await expect(status).toHaveText(`${text.status}: Done`);
      await keyboard.press("Escape");
      await expect(status).toBeFocused();

      // The project is no value of its own to change.
      await expect(rowOf(page, "Pay by bank").getByRole("cell").last()).toHaveText("Atlas");
      await expect(rowOf(page, "Pay by bank").getByRole("button")).toHaveCount(5);

      // Another priority is another group. The row goes there once the user leaves it.
      const priority = cellOf(page, "Pay by bank", text.priority);
      await priority.press("Enter");
      await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
      await keyboard.press("Escape");
      await expect(priority).toBeFocused();
      await expect(urgent.getByRole("link")).toHaveText(["Pay by phone", "Pay by bank"]);
      await keyboard.press("k");
      await expect(urgent.getByRole("link")).toHaveText(["Pay by phone"]);
      await expect(linkTo(page, "Pay by phone")).toBeFocused();
      const low = page.getByRole("main").getByRole("region", { name: "Low", exact: true });
      await expect(low.getByRole("link")).toHaveText(["Pay by bank", "Pay by card"]);

      await page.reload();
      await expect(status).toHaveText(`${text.status}: Done`);
      await expect(environment).toHaveText("Environment: Staging");
      await expect(due).toHaveText(`${text.dueDate}: 5 Jan 2026`);
      await expect(people).toHaveText(`${text.assignees}: ${owner.name}`);
      await expect(low.getByRole("link")).toHaveText(["Pay by bank", "Pay by card"]);
    });

    test("keeps a row that no longer matches until the user leaves it", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        (choices) => [
          { title: "Pay by card", priorityId: choices.priorities.Urgent },
          { title: "Pay by bank", priorityId: choices.priorities.Urgent },
          { title: "Pay by phone", priorityId: choices.priorities.Urgent },
        ],
      );
      const operands = [{ text: priorities.Urgent }];
      const condition = { field: "priority", operator: "is_any_of", operands };
      const filter = JSON.stringify({ all: [{ condition }] });
      const query = new URLSearchParams({ filter, properties: "priority" });
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?${query}`);

      const priority = cellOf(page, "Pay by bank", text.priority);
      await priority.press("Enter");
      const editor = page.getByRole("dialog");
      await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
      await expect(editor.getByText(text.saved)).toBeVisible();
      await page.keyboard.press("Escape");
      await expect(priority).toBeFocused();
      await expect(priority).toHaveText(`${text.priority}: Low`);
      await expect(shownTitles(page)).toHaveText(["Pay by phone", "Pay by bank", "Pay by card"]);

      await page.keyboard.press("j");
      await expect(linkTo(page, "Pay by card")).toBeFocused();
      await expect(shownTitles(page)).toHaveText(["Pay by phone", "Pay by card"]);
      await page.keyboard.press("k");
      await expect(linkTo(page, "Pay by phone")).toBeFocused();
    });

    test("goes through a work item in each of its groups", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const platforms = {
        key: "platforms",
        name: "Platforms",
        type: "multi_select",
        config: {
          options: [
            { name: "Android", color: "#0091ff" },
            { name: "iOS", color: "#e5484d" },
          ],
        },
      } as const;
      const { listId } = await createWorkplace(
        request,
        workspace,
        owner,
        [platforms],
        ({ options }) => [
          { title: "Pay by card", customFields: { platforms: [options.Android, options.iOS] } },
          { title: "Pay by phone", customFields: { platforms: [options.iOS] } },
        ],
      );
      const view = "group=platforms&properties=platforms";
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?${view}`);
      const main = page.getByRole("main");
      const android = main.getByRole("region", { name: "Android" }).getByRole("link");
      const ios = main.getByRole("region", { name: "iOS" }).getByRole("link");
      await expect(ios).toHaveText(["Pay by phone", "Pay by card"]);

      await page.keyboard.press("j");
      await expect(android).toBeFocused();
      await page.keyboard.press("j");
      await expect(ios.first()).toBeFocused();
      await page.keyboard.press("j");
      await expect(ios.last()).toBeFocused();
      await page.keyboard.press("Enter");
      await expect(page).toHaveURL(/item=ATL-1/);
      await page.keyboard.press("Escape");
      await expect(ios.last()).toBeFocused();
    });

    test("explains a stale and a forbidden edit at the row and keeps the input", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await createRole(request, workspace, owner, "Editor", [
        "work_item.view",
        "work_item.view_field",
        "work_item.edit_field",
      ]);
      await assignRoles(request, workspace, owner, member, [role]);
      const { listId, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        (choices) => [{ title: "Pay by card", priorityId: choices.priorities.Medium }],
      );
      const path = `/${workspace.slug}/lists/${listId}?properties=priority`;
      await signInAndOpen(page, member, text, path);
      const priority = cellOf(page, "Pay by card", text.priority);
      const editor = page.getByRole("dialog");
      const choice = editor.getByRole("combobox", { name: text.priority });
      await expect(priority).toHaveText(`${text.priority}: Medium`);

      await priority.click();
      await changeWorkItem(request, workspace, owner, "ATL-1", { priorityId: priorities.Low });
      await choice.selectOption({ label: "Urgent" });
      await expect(editor.getByText(text.changedMeanwhile)).toBeVisible();
      await expect(editor.getByText(text.storedNow)).toBeVisible();
      await expect(choice.locator("option:checked")).toHaveText("Urgent");
      await expect(priority).toHaveText(`${text.priority}: Low`);
      // Closing would lose the input.
      await page.keyboard.press("Escape");
      await expect(editor.getByText(text.storedNow)).toBeVisible();
      await editor.getByRole("button", { name: text.saveInput }).click();
      await expect(priority).toHaveText(`${text.priority}: Urgent`);
      await expect(editor.getByText(text.changedMeanwhile)).toHaveCount(0);

      const permissions = ["work_item.view", "work_item.view_field"] as const;
      await changeRole(request, workspace, owner, "Editor", { permissions: [...permissions] });
      await choice.selectOption({ label: "High" });
      await expect(editor.getByText(text.permissionLost)).toBeVisible();
      await expect(editor.getByText(text.yourInput)).toBeVisible();
      await expect(editor.getByText("High", { exact: true })).toBeVisible();
      await expect(rowOf(page, "Pay by card").getByRole("cell").last()).toHaveText("Urgent");
      await editor.getByRole("button", { name: text.discardInput }).first().click();
      await page.keyboard.press("Escape");
      await expect(editor).toHaveCount(0);
      await expect(linkTo(page, "Pay by card")).toBeFocused();
      await expect(priority).toHaveCount(0);
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, viewport: { width: 390, height: 844 } });

      test("shows readable rows, edits one and returns from the details", async ({
        page,
        request,
      }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const { listId, priorities } = await createWorkplace(
          request,
          workspace,
          owner,
          [],
          () => [],
        );
        const items = numbered("Import", 60).map((title) => ({
          listId,
          title,
          priorityId: priorities.Urgent,
          dueDate: "2026-01-05",
        }));
        await createManyWorkItems(request, workspace, owner, items);
        await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?sort=title`);
        const row = rowOf(page, "Import 002");
        await expect(row.getByText(`${text.priority}:`)).toBeVisible();
        await expect(row.getByText("5 Jan 2026")).toBeVisible();
        await expect(page.getByRole("columnheader")).toHaveCount(0);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        const sizes = await row
          .locator("a, button:not([role=checkbox])")
          .evaluateAll((all) => all.map((control) => control.getBoundingClientRect().height));
        expect(Math.min(...sizes)).toBeGreaterThanOrEqual(44);

        expect(await scrollThrough(page, shownTitles(page), "Import 060")).toEqual(
          numbered("Import", 60),
        );
        const link = linkTo(page, "Import 058");
        await link.tap();
        await expect(page).toHaveURL(/item=ATL-\d+/);
        await page.goBack();
        await expect(link).toBeFocused();
        await expect(link).toBeInViewport({ ratio: 1 });

        const priority = cellOf(page, "Import 058", text.priority);
        await priority.tap();
        const editor = page.getByRole("dialog");
        await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
        await expect(priority).toHaveText(`${text.priority}: Low`);
        const box = await editor.boundingBox();
        expect(box?.x).toBeGreaterThanOrEqual(0);
        expect((box?.x ?? 0) + (box?.width ?? 0)).toBeLessThanOrEqual(390);
        await editor.getByRole("button", { name: text.close }).tap();
        await expect(editor).toHaveCount(0);
        await expect(priority).toBeFocused();
      });
    });
  });
}

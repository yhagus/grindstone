import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { createView, readView } from "./support/savedViews";
import { submitSignInForm } from "./support/signIn";
import {
  changeWorkItem,
  createManyWorkItems,
  createWorkItem,
  createWorkplace,
  readWorkItem,
} from "./support/workItems";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    headings: ["Choice", "Work item", "Priority", "Due date", "Environment"],
    arranged: ["Choice", "Work item", "Environment", "Due date", "Priority"],
    priority: "Priority",
    title: "Title",
    moved: "Due date is now 2 of 3.",
    moveLeft: "Move left",
    hidePriority: "Hide Priority",
    editTitle: "Edit the title of ATL-1",
    changedMeanwhile: /^Somebody changed this work item in the meantime/,
    saveInput: "Save my input",
    saveView: "Save changes",
    save: "Close",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    headings: ["Pilihan", "Item kerja", "Prioritas", "Tenggat", "Environment"],
    arranged: ["Pilihan", "Item kerja", "Environment", "Tenggat", "Prioritas"],
    priority: "Prioritas",
    title: "Judul",
    moved: "Tenggat sekarang ke-2 dari 3.",
    moveLeft: "Pindahkan ke kiri",
    hidePriority: "Sembunyikan Prioritas",
    editTitle: "Ubah judul ATL-1",
    changedMeanwhile: /^Seseorang sudah mengubah item kerja ini sementara itu/,
    saveInput: "Simpan isian saya",
    saveView: "Simpan perubahan",
    save: "Tutup",
  },
] as const;
type Text = (typeof LANGUAGES)[number];

const ENVIRONMENT = {
  key: "environment",
  name: "Environment",
  type: "select",
  config: { options: [{ name: "Staging", color: "#0091ff" }] },
} as const;

/** `Import 001` to `Import 060`, for a count of 60. */
function numbered(count: number): string[] {
  return Array.from({ length: count }, (_, at) => `Import ${String(at + 1).padStart(3, "0")}`);
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

function rowOf(page: Page, title: string): Locator {
  return page.getByRole("grid").getByRole("row").filter({ hasText: title });
}

function linkTo(page: Page, title: string): Locator {
  return page.getByRole("grid").getByRole("link", { name: title, exact: true });
}

/** The cell with the value of a property that the user may change. */
function cellOf(page: Page, title: string, property: string): Locator {
  return rowOf(page, title).getByRole("button", { name: new RegExp(`^${property}:`) });
}

/** Drags the heading of a column to the left half of another one. */
async function dragBefore(page: Page, dragged: Locator, target: Locator): Promise<void> {
  const from = await dragged.boundingBox();
  const to = await target.boundingBox();
  if (!from || !to) throw new Error("A column is not on the page.");
  await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
  await page.mouse.down();
  await page.mouse.move(to.x + to.width / 4, to.y + to.height / 2, { steps: 5 });
  await page.mouse.up();
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("arranges the columns by dragging and by keyboard, and reopens the tab like that", async ({
      page,
      context,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        ({ options, priorities }) => [
          {
            title: "Pay by card",
            priorityId: priorities.Urgent,
            customFields: { environment: options.Staging },
          },
        ],
      );
      const view = await createView(request, workspace, owner, {
        listId,
        name: "Sheet",
        visibility: "personal",
        layout: "spreadsheet",
        definition: { properties: ["priority", "due_date", "environment"] },
      });
      const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}`;
      await signInAndOpen(page, owner, text, path);
      const headings = page.getByRole("columnheader");
      await expect(headings).toHaveText([...text.headings]);
      await expect(page.getByRole("grid")).toHaveAttribute("aria-colcount", "5");

      const [, , priority, due, environment] = text.headings;
      const heading = (name: string) => page.getByRole("columnheader", { name });
      await dragBefore(page, heading(environment), heading(priority));
      await expect(headings).toHaveText([
        text.headings[0],
        text.headings[1],
        environment,
        priority,
        due,
      ]);
      await heading(due).getByRole("button").focus();
      await page.keyboard.press("Shift+ArrowLeft");
      await expect(headings).toHaveText([...text.arranged]);
      await expect(page.getByText(text.moved)).toBeAttached();
      await expect(heading(due).getByRole("button")).toBeFocused();

      await expect(page).toHaveURL(/properties=environment,due_date,priority/);
      // Nothing is saved yet, but the address holds it.
      await page.reload();
      await expect(headings).toHaveText([...text.arranged]);
      await page.getByRole("button", { name: text.saveView }).click();
      await expect(page.getByRole("button", { name: text.saveView })).toHaveCount(0);
      await expect
        .poll(
          async () => (await readView(request, workspace, owner, view.id)).definition.properties,
        )
        .toEqual(["environment", "due_date", "priority"]);
      const reopened = await context.newPage();
      await reopened.goto(path);
      await expect(reopened.getByRole("columnheader")).toHaveText([...text.arranged]);
      await expect(rowOf(reopened, "Pay by card").getByRole("gridcell").nth(1)).toHaveText(
        "Environment: Staging",
      );
      await expect(rowOf(reopened, "Pay by card").getByRole("gridcell").nth(3)).toHaveText(
        `${text.priority}: Urgent`,
      );
    });

    test("moves and edits with the keyboard over the pages, and returns to the same cell", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId, priorities } = await createWorkplace(request, workspace, owner, [], () => []);
      for (const title of ["Import 001", "Import 052"]) {
        await createWorkItem(request, workspace, owner, { listId, title });
      }
      const others = numbered(60).filter((title) => !["Import 001", "Import 052"].includes(title));
      await createManyWorkItems(
        request,
        workspace,
        owner,
        others.map((title) => ({ listId, title })),
      );
      const view = await createView(request, workspace, owner, {
        listId,
        name: "Sheet",
        visibility: "personal",
        layout: "spreadsheet",
        definition: {
          sorts: [{ field: "title", descending: false }],
          properties: ["priority", "project", "due_date"],
        },
      });
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?tab=${view.id}`);
      const { keyboard } = page;
      const editor = page.getByRole("dialog");
      await expect(linkTo(page, "Import 001")).toBeVisible();
      await expect(page.getByRole("grid")).toHaveAttribute("aria-rowcount", "61");

      // Only one cell is a stop for Tab.
      await linkTo(page, "Import 001").focus();
      await keyboard.press("Tab");
      await expect(page.getByRole("grid").locator(":focus")).toHaveCount(0);
      await keyboard.press("Shift+Tab");
      await expect(linkTo(page, "Import 001")).toBeFocused();

      await keyboard.press("ArrowRight");
      await expect(cellOf(page, "Import 001", text.priority)).toBeFocused();
      await keyboard.press("Enter");
      await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
      await keyboard.press("Escape");
      await expect(cellOf(page, "Import 001", text.priority)).toBeFocused();
      await expect(cellOf(page, "Import 001", text.priority)).toHaveText(`${text.priority}: Low`);

      // The first request has 50 of them.
      for (let press = 0; press < 51; press++) await keyboard.press("ArrowDown");
      const priority = cellOf(page, "Import 052", text.priority);
      await expect(priority).toBeFocused();
      await expect(priority).toBeInViewport({ ratio: 1 });
      await expect(rowOf(page, "Import 052")).toHaveAttribute("aria-rowindex", "53");
      await keyboard.press("F2");
      await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Urgent" });
      await keyboard.press("Escape");
      await expect(priority).toHaveText(`${text.priority}: Urgent`);
      await expect(priority).toBeFocused();

      await keyboard.press("ArrowRight");
      const project = rowOf(page, "Import 052").getByRole("gridcell", { name: "Atlas" });
      await expect(project).toBeFocused();
      await keyboard.press("Enter");
      await expect(page).toHaveURL(/item=ATL-2/);
      await keyboard.press("Escape");
      await expect(page).not.toHaveURL(/item=/);
      await expect(project).toBeFocused();
      await expect(project).toBeInViewport({ ratio: 1 });

      await keyboard.press("Home");
      await expect(rowOf(page, "Import 052").getByRole("checkbox")).toBeFocused();
      await keyboard.press("Space");
      await expect(rowOf(page, "Import 052")).toHaveAttribute("aria-selected", "true");
      await keyboard.press("ArrowRight");
      await keyboard.press("F2");
      await editor.getByRole("textbox", { name: text.title }).fill("Import 052 again");
      await editor.getByRole("button", { name: text.save }).click();
      await expect(linkTo(page, "Import 052 again")).toBeFocused();
      await keyboard.press("k");
      await expect(linkTo(page, "Import 051")).toBeFocused();
      await keyboard.press("Control+Home");
      await expect(page.getByRole("columnheader").first()).toBeFocused();
      await keyboard.press("Control+End");
      await expect(rowOf(page, "Import 060").getByRole("button").last()).toBeFocused();
      // Thirteen rows of the grid are in sight at once.
      const focusedRow = page.getByRole("row").filter({ has: page.locator(":focus") });
      for (const [key, rowNumber] of [
        ["PageUp", "48"],
        ["PageUp", "35"],
        ["PageDown", "48"],
        ["PageDown", "61"],
      ] as const) {
        await keyboard.press(key);
        await expect(focusedRow).toHaveAttribute("aria-rowindex", rowNumber);
      }

      const first = await readWorkItem(request, workspace, owner, "ATL-1");
      const second = await readWorkItem(request, workspace, owner, "ATL-2");
      expect(first.priorityId).toBe(priorities.Low);
      expect(second.priorityId).toBe(priorities.Urgent);
      expect(second.title).toBe("Import 052 again");

      // The tab has the edits from both sides of the border between the pages.
      await page.reload();
      await expect(cellOf(page, "Import 001", text.priority)).toHaveText(`${text.priority}: Low`);
      await cellOf(page, "Import 001", text.priority).focus();
      for (let press = 0; press < 51; press++) await keyboard.press("ArrowDown");
      await expect(cellOf(page, "Import 052 again", text.priority)).toBeFocused();
      await expect(cellOf(page, "Import 052 again", text.priority)).toHaveText(
        `${text.priority}: Urgent`,
      );
    });

    test("goes through groups with the keyboard, closes one and keeps an edited row", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], ({ priorities }) => [
        { title: "Pay by card", priorityId: priorities.Low },
        { title: "Pay by bank", priorityId: priorities.Urgent },
        { title: "Pay by phone", priorityId: priorities.Urgent },
      ]);
      const view = "view=spreadsheet&group=priority&sort=title&properties=priority";
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?${view}`);
      const { keyboard } = page;
      const grid = page.getByRole("grid");
      const urgent = grid.getByRole("rowgroup", { name: "Urgent" });
      const low = grid.getByRole("rowgroup", { name: "Low", exact: true });
      await expect(grid).toHaveAttribute("aria-rowcount", "6");
      await expect(urgent.getByRole("link")).toHaveText(["Pay by bank", "Pay by phone"]);

      await cellOf(page, "Pay by phone", text.priority).focus();
      await keyboard.press("ArrowDown");
      const heading = low.getByRole("button", { name: /^Low/ });
      await expect(heading).toBeFocused();
      await keyboard.press("ArrowDown");
      await expect(cellOf(page, "Pay by card", text.priority)).toBeFocused();
      await keyboard.press("ArrowUp");
      await keyboard.press("Enter");
      await expect(heading).toHaveAttribute("aria-expanded", "false");
      await expect(low.getByRole("link")).toHaveCount(0);
      await expect(heading).toBeFocused();
      await expect(grid).toHaveAttribute("aria-rowcount", "5");
      await keyboard.press("Enter");
      await expect(low.getByRole("link")).toHaveText(["Pay by card"]);

      // Another priority is another group. The row goes there once the user leaves it.
      await keyboard.press("ArrowUp");
      const priority = cellOf(page, "Pay by phone", text.priority);
      await expect(priority).toBeFocused();
      await keyboard.press("Enter");
      const editor = page.getByRole("dialog");
      await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
      await keyboard.press("Escape");
      await expect(priority).toBeFocused();
      await expect(urgent.getByRole("link")).toHaveText(["Pay by bank", "Pay by phone"]);
      await keyboard.press("ArrowUp");
      await expect(cellOf(page, "Pay by bank", text.priority)).toBeFocused();
      await expect(urgent.getByRole("link")).toHaveText(["Pay by bank"]);
      await expect(low.getByRole("link")).toHaveText(["Pay by card", "Pay by phone"]);
    });

    test("edits a title with the mouse, and explains a stale edit of a cell", async ({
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
        (choices) => [{ title: "Pay by card", priorityId: choices.priorities.Medium }],
      );
      const view = "view=spreadsheet&properties=priority";
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?${view}`);
      const editor = page.getByRole("dialog");
      await linkTo(page, "Pay by card").hover();
      await page.getByRole("button", { name: text.editTitle }).click();
      await editor.getByRole("textbox", { name: text.title }).fill("Pay by phone");
      await editor.getByRole("button", { name: text.save }).click();
      await expect(linkTo(page, "Pay by phone")).toBeFocused();
      await expect(page).not.toHaveURL(/item=/);

      const priority = cellOf(page, "Pay by phone", text.priority);
      const choice = editor.getByRole("combobox", { name: text.priority });
      await priority.click();
      await expect(choice).toBeFocused();
      await changeWorkItem(request, workspace, owner, "ATL-1", { priorityId: priorities.Low });
      await choice.selectOption({ label: "Urgent" });
      await expect(editor.getByText(text.changedMeanwhile)).toBeVisible();
      await expect(choice.locator("option:checked")).toHaveText("Urgent");
      await expect(priority).toHaveText(`${text.priority}: Low`);
      const stale = await readWorkItem(request, workspace, owner, "ATL-1");
      expect([stale.title, stale.priorityId]).toEqual(["Pay by phone", priorities.Low]);
      await editor.getByRole("button", { name: text.saveInput }).click();
      await expect(priority).toHaveText(`${text.priority}: Urgent`);
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, viewport: { width: 390, height: 844 } });

      test("keeps the title in sight, moves a column and edits a cell", async ({
        page,
        request,
      }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const { listId, priorities } = await createWorkplace(
          request,
          workspace,
          owner,
          [ENVIRONMENT],
          (choices) => [{ title: "Pay by card", priorityId: choices.priorities.Urgent }],
        );
        const view = "view=spreadsheet&properties=due_date,environment,project,priority";
        await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?${view}`);
        const link = page.getByRole("grid").getByRole("link", { name: /^Pay by card/ });
        await expect(link).toBeVisible();
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);

        const editTitle = page.getByRole("button", { name: text.editTitle });
        const target = await editTitle.boundingBox();
        expect(Math.min(target?.width ?? 0, target?.height ?? 0)).toBeGreaterThanOrEqual(44);
        await editTitle.tap();
        const titleEditor = page.getByRole("dialog");
        await titleEditor.getByRole("textbox", { name: text.title }).fill("Pay by card now");
        await titleEditor.getByRole("button", { name: text.save }).tap();
        await expect(linkTo(page, "Pay by card now")).toBeFocused();

        await page.getByRole("grid").evaluate((grid) => {
          grid.scrollIntoView({ block: "center" });
          grid.scrollTo({ left: 1000 });
        });
        const priority = cellOf(page, "Pay by card", text.priority);
        await expect(priority).toBeInViewport({ ratio: 1 });
        await expect(link).toBeInViewport({ ratio: 1 });
        await expect(rowOf(page, "Pay by card").getByText("ATL-1", { exact: true })).toBeInViewport(
          { ratio: 1 },
        );
        expect((await priority.boundingBox())?.height).toBeGreaterThanOrEqual(44);
        await priority.tap();
        const editor = page.getByRole("dialog");
        await editor.getByRole("combobox", { name: text.priority }).selectOption({ label: "Low" });
        await editor.getByRole("button", { name: text.save }).tap();
        await expect(priority).toBeFocused();
        await expect(priority).toHaveText(`${text.priority}: Low`);

        const heading = page.getByRole("columnheader", { name: text.priority });
        await heading.getByRole("button").tap();
        await page.getByRole("menuitem", { name: text.moveLeft }).tap();
        await expect(page).toHaveURL(/properties=due_date,environment,priority,project/);
        await expect(heading.getByRole("button")).toBeFocused();
        await heading.getByRole("button").tap();
        await page.getByRole("menuitem", { name: text.hidePriority }).tap();
        await expect(page).toHaveURL(/properties=due_date,environment,project/);
        await expect(heading).toHaveCount(0);
        const stored = await readWorkItem(request, workspace, owner, "ATL-1");
        expect(stored.priorityId).toBe(priorities.Low);
      });
    });
  });
}

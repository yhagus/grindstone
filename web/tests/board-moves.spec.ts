import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { asUser, createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  TEST_STATUSES,
  cardOf,
  cardsIn,
  columnOf,
  dragByTouch,
  dragCard,
  dragOver,
  openLive,
} from "./support/boards";
import { apiUrl } from "./support/environment";
import { createView, viewTabs } from "./support/savedViews";
import {
  allowTransition,
  changeWorkItem,
  createList,
  createManyWorkItems,
  createWorkplace,
  createWorkItem,
  readWorkItem,
  requireField,
} from "./support/workItems";
import { addMemberWith } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    noValue: "No value",
    items: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    move: (key: string) => `Move ${key} to`,
    moved: "ATL-1 is now in Ready to Test.",
    denied: "ATL-1 stays in Pending. You may not move it to Done.",
    deniedBeside: "ATL-1 stays in Pending. You may not move it to In Progress.",
    notAllowed: "Not allowed",
    closeMessage: "Close this message",
    priority: "Priority",
    list: "List",
    title: "Title",
    create: "Create work item",
    changed:
      "Somebody changed this work item in the meantime, so your move did not happen. You see its present state.",
    newestFirst: "Each column shows the newest work items first.",
    createIn: (column: string) => `Add work item in ${column}`,
    created: "ATL-2 was created.",
    more: (column: string) => `Show more of ${column}`,
    duplicate: "Duplicate",
    actions: (view: string) => `Actions for the view ${view}`,
    copy: "Copy of By status",
    arrange: "Arrange views",
    moveUp: (view: string) => `Move ${view} up`,
    dueDate: "Due date",
    missing: "The work item stays in its status, because something is missing.",
    unfinished: "Some sub-items are not finished. Move the work item to Done anyway?",
    moveAnyway: "Move anyway",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    noValue: "Tanpa nilai",
    items: (count: number) => `${count} item kerja`,
    move: (key: string) => `Pindahkan ${key} ke`,
    moved: "ATL-1 sekarang ada di Ready to Test.",
    denied: "ATL-1 tetap di Pending. Anda tidak boleh memindahkannya ke Done.",
    deniedBeside: "ATL-1 tetap di Pending. Anda tidak boleh memindahkannya ke In Progress.",
    notAllowed: "Tidak diizinkan",
    closeMessage: "Tutup pesan ini",
    priority: "Prioritas",
    list: "Daftar",
    title: "Judul",
    create: "Buat item kerja",
    changed:
      "Seseorang sudah mengubah item kerja ini sementara itu, jadi pemindahan Anda tidak terjadi. Anda melihat keadaan terbarunya.",
    newestFirst: "Setiap kolom menampilkan item kerja terbaru lebih dulu.",
    createIn: (column: string) => `Tambah item kerja di ${column}`,
    created: "ATL-2 sudah dibuat.",
    more: (column: string) => `Tampilkan lebih banyak dari ${column}`,
    duplicate: "Duplikat",
    actions: (view: string) => `Tindakan untuk tampilan ${view}`,
    copy: "Salinan By status",
    arrange: "Atur tampilan",
    moveUp: (view: string) => `Naikkan ${view}`,
    dueDate: "Tenggat",
    missing: "Item kerja tetap dalam statusnya, karena masih ada yang kurang.",
    unfinished: "Ada subitem yang belum selesai. Tetap pindahkan item kerja ke Done?",
    moveAnyway: "Tetap pindahkan",
  },
] as const;
const [ENGLISH] = LANGUAGES;

type Workspace = Awaited<ReturnType<typeof createWorkspace>>;

interface Team {
  owner: Account;
  /** May move what is assigned to them from Pending to Ready to Test, and nothing else. */
  developer: Account;
  workspace: Workspace;
  projectId: string;
  listId: string;
  statuses: Record<string, string>;
  path: string;
}

/** A list with "Sign in fails", ATL-1, in Pending and assigned to the Developer. */
async function createTeam(request: APIRequestContext): Promise<Team> {
  const owner = await createUser(request, ["user"], "Olivia Owner");
  const developer = await createUser(request, ["user"], "Devi Developer");
  const workspace = await createWorkspace(request, owner);
  const role = await addMemberWith(request, workspace, owner, developer, [
    "work_item.view",
    "work_item.view_field",
  ]);
  const { projectId, listId, statuses } = await createWorkplace(
    request,
    workspace,
    owner,
    [],
    ({ members }) => [{ title: "Sign in fails", assignees: [members[developer.email] ?? ""] }],
    TEST_STATUSES,
  );
  await allowTransition(
    request,
    workspace,
    owner,
    listId,
    [statuses["Pending"], statuses["Ready to Test"]],
    { role: role.name, condition: "ASSIGNED_TO_ME" },
  );
  const path = `/${workspace.slug}/lists/${listId}?view=board`;
  return { owner, developer, workspace, projectId, listId, statuses, path };
}

for (const text of LANGUAGES) {
  test.describe(`in ${text.locale}`, () => {
    test("moves a card by drag, which a viewer of another Board sees", async ({
      browser,
      request,
    }) => {
      const { owner, developer, workspace, path } = await createTeam(request);
      const { page } = await openLive(browser, developer, path, text);
      const { page: viewer } = await openLive(browser, owner, `${path}&group=assignees`, text);
      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(viewer, "Devi Developer")).toHaveText(["Sign in fails"]);
      await expect(page.getByText(text.newestFirst)).toBeVisible();

      await dragOver(page, "Sign in fails", "Ready to Test");
      await expect(columnOf(page, "Done").getByText(text.notAllowed)).toBeVisible();
      await expect(columnOf(page, "Ready to Test").getByText(text.notAllowed)).toHaveCount(0);
      await page.mouse.up();

      await expect(cardsIn(page, "Ready to Test")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Ready to Test")).toBeFocused();
      await expect(cardsIn(page, "Pending")).toHaveCount(0);
      await expect(columnOf(page, "Pending").getByRole("heading")).toContainText(text.items(0));
      await expect(columnOf(page, "Ready to Test").getByRole("heading")).toContainText(
        text.items(1),
      );
      await expect(page.getByRole("status").filter({ hasText: text.moved })).toHaveCount(1);
      await expect(columnOf(viewer, "Devi Developer")).toContainText("Ready to Test");
      const { status } = await readWorkItem(request, workspace, owner, "ATL-1");
      expect(status.name).toBe("Ready to Test");
    });

    test("moves a card from its menu with the keyboard alone", async ({ browser, request }) => {
      const { owner, developer, path } = await createTeam(request);
      const { page } = await openLive(browser, developer, path, text);
      const { page: viewer } = await openLive(browser, owner, `${path}&group=assignees`, text);

      await cardsIn(page, "Pending").focus();
      await page.keyboard.press("Tab");
      await expect(page.getByRole("button", { name: text.move("ATL-1") })).toBeFocused();
      await page.keyboard.press("Enter");
      await expect(page.getByRole("menuitem")).toHaveText(["Ready to Test"]);
      await page.keyboard.press("Enter");

      await expect(cardsIn(page, "Ready to Test")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Ready to Test")).toBeFocused();
      await expect(columnOf(viewer, "Devi Developer")).toContainText("Ready to Test");
    });

    test("moves a card by touch on a phone", async ({ browser, request }) => {
      const { owner, developer, path } = await createTeam(request);
      const phone = { hasTouch: true, viewport: { width: 390, height: 844 } };
      const { page: viewer } = await openLive(browser, owner, `${path}&group=assignees`, text);
      const { page } = await openLive(browser, developer, `${path}&group=status`, text, phone);
      await dragByTouch(page, "Sign in fails", "Ready to Test");

      await expect(cardsIn(page, "Ready to Test")).toHaveText(["Sign in fails"]);
      await expect(columnOf(viewer, "Devi Developer")).toContainText("Ready to Test");
    });

    test("puts a denied card back and says why, by drag, keyboard and API", async ({
      browser,
      request,
    }) => {
      const { owner, developer, workspace, statuses, path } = await createTeam(request);
      const { page } = await openLive(browser, developer, path, text);

      await dragCard(page, "Sign in fails", "Done");
      await expect(cardOf(page, "Sign in fails").getByRole("alert")).toContainText(text.denied);
      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in fails"]);
      await expect(cardsIn(page, "Pending")).toBeFocused();
      await expect(cardsIn(page, "Done")).toHaveCount(0);

      await page.keyboard.press("Shift+ArrowRight");
      await expect(cardOf(page, "Sign in fails").getByRole("alert")).toContainText(
        text.deniedBeside,
      );
      await expect(cardsIn(page, "Pending")).toBeFocused();
      await page.getByRole("button", { name: text.closeMessage }).press("Enter");
      await expect(cardOf(page, "Sign in fails").getByRole("alert")).toHaveCount(0);
      await expect(cardsIn(page, "Pending")).toBeFocused();

      const item = await readWorkItem(request, workspace, developer, "ATL-1");
      const refusal = await asUser(request, developer, (headers) =>
        request.patch(`${apiUrl}/api/v1/workspaces/${workspace.id}/work-items/${item.id}`, {
          headers,
          data: {
            statusId: statuses["Done"],
            expectedStatusId: statuses["Pending"],
            updatedAt: item.updatedAt,
          },
        }),
      );
      expect(refusal.status()).toBe(403);
      expect((await readWorkItem(request, workspace, owner, "ATL-1")).status.name).toBe("Pending");
    });

    test("says what a move needs, and finishes it once the user accepts open sub-items", async ({
      browser,
      request,
    }) => {
      const { owner, workspace, listId, statuses, path } = await createTeam(request);
      const testing = [statuses["Pending"], statuses["Ready to Test"]] as [string, string];
      await allowTransition(request, workspace, owner, listId, testing);
      await requireField(request, workspace, owner, listId, testing, "due_date");
      const done = [statuses["Pending"], statuses["Done"]] as [string, string];
      await allowTransition(request, workspace, owner, listId, done);
      const { id: parentId } = await readWorkItem(request, workspace, owner, "ATL-1");
      await createWorkItem(request, workspace, owner, { listId, title: "Write a test", parentId });
      const { page } = await openLive(browser, owner, path, text);

      await dragCard(page, "Sign in fails", "Ready to Test");
      const dialog = page.getByRole("dialog", { name: "ATL-1" });
      await expect(dialog.getByRole("alert")).toContainText(text.missing);
      await expect(dialog.getByRole("alert")).toContainText(text.dueDate);
      await page.keyboard.press("Escape");
      await expect(dialog).toHaveCount(0);
      const card = cardsIn(page, "Pending").filter({ hasText: "Sign in fails" });
      await expect(card).toBeFocused();

      await dragCard(page, "Sign in fails", "Done");
      await expect(dialog.getByText(text.unfinished)).toBeVisible();
      await expect(card).toBeVisible();
      await dialog.getByRole("button", { name: text.moveAnyway }).click();
      await expect(cardsIn(page, "Done")).toHaveText(["Sign in fails"]);
      await expect(dialog).toHaveCount(0);
      await expect(cardsIn(page, "Done")).toBeFocused();
    });

    test("does not move a card that somebody changed meanwhile", async ({ browser, request }) => {
      const { owner, developer, workspace, path } = await createTeam(request);
      const { page } = await openLive(browser, developer, path, text);
      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in fails"]);
      // The change arrives at the API between the last state on the page and the move.
      await page.route(
        "**/work-items/*",
        async (route) => {
          await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
          await route.continue();
        },
        { times: 1 },
      );

      await dragCard(page, "Sign in fails", "Ready to Test");

      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in is slow"]);
      await expect(cardOf(page, "Sign in is slow").getByRole("alert")).toContainText(text.changed);
      await expect(cardsIn(page, "Pending")).toBeFocused();
      expect((await readWorkItem(request, workspace, owner, "ATL-1")).status.name).toBe("Pending");
    });

    test("creates a work item in a column with the defaults of the list", async ({
      browser,
      request,
    }) => {
      const { owner, developer, workspace, path } = await createTeam(request);
      const { page } = await openLive(browser, owner, path, text);
      const create = (column: string) =>
        page.getByRole("button", { name: text.createIn(column), exact: true });
      await create("Pending").click();
      await expect(create("In Progress")).toHaveCount(0);
      await expect(create("Done")).toHaveCount(0);

      await page.getByRole("textbox", { name: text.createIn("Pending") }).fill("Export is slow");
      await page.keyboard.press("Enter");
      await expect(cardsIn(page, "Pending")).toHaveText(["Export is slow", "Sign in fails"]);
      await expect(page.getByRole("status").filter({ hasText: text.created })).toBeVisible();
      await expect(page.getByRole("textbox", { name: text.createIn("Pending") })).toHaveValue("");
      await expect(page.getByRole("textbox", { name: text.createIn("Pending") })).toBeFocused();
      const created = await readWorkItem(request, workspace, owner, "ATL-2");
      expect(created.status.name).toBe("Pending");
      expect(created.assignees).toEqual([]);

      const { page: other } = await openLive(browser, developer, path, text);
      await expect(cardsIn(other, "Pending")).toHaveCount(2);
      await expect(other.getByRole("button", { name: text.createIn("Pending") })).toHaveCount(0);
    });

    test("creates in a column of another field, and asks for the list on a page with several", async ({
      browser,
      request,
    }) => {
      const { owner, workspace, projectId, listId, path } = await createTeam(request);
      const otherList = await createList(request, workspace, owner, projectId, "Later");
      const { page } = await openLive(browser, owner, `${path}&group=priority`, text);
      const create = page.getByRole("button", { name: text.createIn("Urgent"), exact: true });
      await create.click();
      await page.getByRole("textbox", { name: text.createIn("Urgent") }).fill("Export is slow");
      await page.keyboard.press("Enter");
      await expect(cardsIn(page, "Urgent")).toHaveText(["Export is slow"]);

      await page.goto(`/${workspace.slug}/projects/ATL/work-items?view=board&group=priority`);
      await expect(cardsIn(page, "Urgent")).toHaveText(["Export is slow"]);
      await create.click();
      const form = page.getByRole("dialog");
      await form.getByLabel(text.list, { exact: true }).selectOption(otherList);
      await expect(form.getByLabel(text.priority).locator("option:checked")).toHaveText("Urgent");
      await form.getByLabel(text.title, { exact: true }).fill("Print is slow");
      await form.getByRole("button", { name: text.create, exact: true }).click();
      await expect(cardsIn(page, "Urgent")).toHaveText(["Print is slow", "Export is slow"]);
      const inColumn = await readWorkItem(request, workspace, owner, "ATL-2");
      const inForm = await readWorkItem(request, workspace, owner, "ATL-3");
      expect([inColumn.listId, inForm.listId]).toEqual([listId, otherList]);
      expect(inForm.priorityId).toBe(inColumn.priorityId);
    });

    test("keeps two tabs over one list apart, with one work item in both", async ({
      browser,
      request,
    }) => {
      const { owner, workspace, listId } = await createTeam(request);
      const views: string[] = [];
      for (const [name, groupBy] of [
        ["By status", "status"],
        ["By assignee", "assignees"],
      ] as const) {
        const definition = { query: "", archived: false, sorts: [], groupBy };
        const view = { listId, name, layout: "board", definition } as const;
        views.push((await createView(request, workspace, owner, view)).id);
      }
      const list = `/${workspace.slug}/lists/${listId}`;
      const { page } = await openLive(browser, owner, `${list}?tab=${views[0]}`, text);
      const { page: other } = await openLive(browser, owner, `${list}?tab=${views[1]}`, text);
      await expect(page.locator("[data-column]").getByRole("heading")).toHaveText([
        `Pending1${text.items(1)}`,
        `In Progress0${text.items(0)}`,
        `Ready to Test0${text.items(0)}`,
        `Done0${text.items(0)}`,
      ]);
      await expect(cardsIn(other, "Devi Developer")).toHaveText(["Sign in fails"]);
      await expect(columnOf(other, text.noValue).getByRole("heading")).toContainText(text.items(0));

      await page.getByRole("button", { name: text.actions("By status") }).click();
      await page.getByRole("menuitem", { name: text.duplicate }).click();
      await page.getByRole("dialog").getByRole("button", { name: text.duplicate }).click();
      await expect(viewTabs(page)).toContainText(["By status", "By assignee", text.copy]);
      await page.getByRole("button", { name: text.arrange }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByRole("button", { name: text.moveUp(text.copy), exact: true }).click();
      await page.keyboard.press("Escape");
      await expect(viewTabs(page).nth(2)).toContainText(text.copy);
      await expect(viewTabs(page).nth(3)).toContainText("By assignee");

      // One change of the one work item, in both.
      await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in hangs" });
      await expect(cardsIn(page, "Pending")).toHaveText(["Sign in hangs"]);
      await expect(cardsIn(other, "Devi Developer")).toHaveText(["Sign in hangs"]);
      await expect(cardsIn(other, "Pending")).toHaveCount(0);
    });
  });
}

test("shows a long column in parts, with only the cards near the screen on the page", async ({
  browser,
  request,
}) => {
  const { owner, workspace, listId, path } = await createTeam(request);
  await createManyWorkItems(
    request,
    workspace,
    owner,
    Array.from({ length: 129 }, (_, index) => ({ listId, title: `Task ${index + 1}` })),
  );
  const { page } = await openLive(browser, owner, path, ENGLISH);
  const pending = columnOf(page, "Pending");
  await expect(pending.getByRole("heading")).toContainText("130 work items");
  await pending.getByRole("button", { name: "Show more of Pending" }).click();
  await expect(pending.getByRole("listitem").first()).toHaveAttribute("aria-setsize", "130");
  expect(await pending.getByRole("listitem").count()).toBeLessThan(40);

  await pending.getByRole("button", { name: "Show more of Pending" }).click();
  // The button is gone, and the first of the last cards has the focus.
  await expect(pending.locator("[aria-posinset='121'] [data-item-id]")).toBeFocused();
  const cards = pending.locator("[data-column-cards]");
  await expect(async () => {
    await cards.evaluate((element) => element.scrollTo(0, element.scrollHeight));
    await expect(cardsIn(page, "Pending").last()).toHaveText("Sign in fails", { timeout: 300 });
    await expect(cardsIn(page, "Pending").last()).toBeInViewport({ timeout: 300 });
  }).toPass();
  expect(await pending.getByRole("listitem").count()).toBeLessThan(40);
  await expect(pending.getByRole("listitem").last()).toHaveAttribute("aria-posinset", "130");
});

test("swaps one assignee for another, and leaves the others", async ({ browser, request }) => {
  const { owner, workspace, path } = await createTeam(request);
  const { items } = await asUser(request, owner, async (headers) =>
    (await request.get(`${apiUrl}/api/v1/workspaces/${workspace.id}/members`, { headers })).json(),
  );
  const ids = items.map(({ user }: { user: { id: string } }) => user.id);
  expect(ids).toHaveLength(2);
  await changeWorkItem(request, workspace, owner, "ATL-1", { assignees: ids });
  const { page } = await openLive(browser, owner, `${path}&group=assignees`, ENGLISH);
  await expect(cardsIn(page, "Olivia Owner")).toHaveText(["Sign in fails"]);
  await expect(cardsIn(page, "Devi Developer")).toHaveText(["Sign in fails"]);

  await cardsIn(page, "Devi Developer").focus();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await page.getByRole("menuitem", { name: "Olivia Owner" }).click();

  await expect(cardsIn(page, "Devi Developer")).toHaveCount(0);
  await expect(cardsIn(page, "Olivia Owner")).toHaveText(["Sign in fails"]);
  // The card is in its new column before the API has answered.
  await expect
    .poll(async () => {
      const { assignees } = await readWorkItem(request, workspace, owner, "ATL-1");
      return assignees?.map(({ name }) => name);
    })
    .toEqual(["Olivia Owner"]);
});

test("has only the columns near the screen on the page when there are many", async ({
  browser,
  request,
}) => {
  const { owner, workspace, listId, path } = await createTeam(request);
  await createManyWorkItems(
    request,
    workspace,
    owner,
    Array.from({ length: 30 }, (_, index) => ({
      listId,
      title: `Task ${index + 1}`,
      dueDate: `2026-04-${String(index + 1).padStart(2, "0")}`,
    })),
  );
  const { page } = await openLive(browser, owner, `${path}&group=due_date`, ENGLISH);
  await expect(cardsIn(page, "1 Apr 2026")).toHaveText(["Task 1"]);
  await expect(columnOf(page, "30 Apr 2026")).toHaveCount(0);
  expect(await page.locator("[data-column]").count()).toBeLessThan(12);

  // The keyboard goes on to columns that were not on the page.
  await cardsIn(page, "1 Apr 2026").focus();
  for (let step = 2; step <= 15; step++) {
    await page.keyboard.press("j");
    await expect(cardsIn(page, `${step} Apr 2026`)).toBeFocused();
  }
  await expect(cardsIn(page, "15 Apr 2026")).toBeInViewport();
  await expect(columnOf(page, "1 Apr 2026")).toHaveCount(0);
});

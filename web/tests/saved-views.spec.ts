import { expect, test } from "@playwright/test";
import type { Locator, Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  changeView,
  createFolder,
  createView,
  deleteView,
  moveNode,
  readView,
  readViewNames,
  viewTabs,
} from "./support/savedViews";
import { submitSignInForm } from "./support/signIn";
import {
  createList,
  createWorkItem,
  createWorkplace,
  deleteCustomField,
  scrollThrough,
} from "./support/workItems";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    all: "All",
    shared: "(shared)",
    changed: "(not saved)",
    layout: "Layout",
    list: "List",
    board: "Board",
    create: "Save as view",
    name: "Name",
    forEverybody: "Everybody here",
    submit: "Save view",
    actions: (name: string) => `Actions for the view ${name}`,
    rename: "Rename",
    duplicate: "Duplicate",
    publicAccess: "Public access",
    share: "Share",
    unshare: "Stop sharing",
    delete: "Delete",
    deleteView: "Delete view",
    copyOf: (name: string) => `Copy of ${name}`,
    arrange: "Arrange views",
    moveUp: (name: string) => `Move ${name} up`,
    close: "Close",
    save: "Save changes",
    saveAs: "Save as new view",
    discard: "Discard changes",
    notice: "You changed this view. The changes are not saved yet.",
    noticeShared: "You changed this view for yourself. Nobody else sees that until you save it.",
    noticeReader: "You changed this view for yourself. You can save that as a view of your own.",
    outdated: /^Somebody changed this view in the meantime, so your changes are not saved\./,
    renamedMeanwhile: /^Somebody changed this view in the meantime.* Its name is now Now\.$/,
    invalidName: "Enter a name of up to 100 characters.",
    gone: /^Urgent is no longer available to you\./,
    missing: "This view is not available",
    noFolder: "This folder is not available",
    broken: "Parts of this view no longer work for you",
    brokenParts: /: filter, order, groups, properties\./,
    copy: "Repair a copy",
    group: "Group",
    groupBy: "Group by",
    noGroups: "No groups",
    noValue: "No value",
    groupedBy: (field: string) => `Group: ${field}`,
    ungroupable: "The work items cannot be grouped by this field. Choose another one.",
    properties: "Properties",
    addProperty: "Add property",
    hide: (name: string) => `Hide ${name}`,
    goneProperty: "This field is no longer available to you. Hide it.",
    status: "Status",
    priority: "Priority",
    assignees: "Assignees",
    dueDate: "Due date",
    due: "Due date: 5 Jan 2026",
    urgent: "Priority: Urgent",
    sort: "Sort",
    addSort: "Add sort field",
    sortField: "Field",
    direction: "Direction",
    descending: "Descending",
    title: "Title",
    removeSort: (position: number) => `Remove sort field ${position}`,
    removeCondition: (position: number) => `Remove condition ${position}`,
    apply: "Apply filter",
    items: (count: number) => (count === 1 ? "1 work item" : `${count} work items`),
    more: (name: string) => `Show more of ${name}`,
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    all: "Semua",
    shared: "(dibagikan)",
    changed: "(belum disimpan)",
    layout: "Tata letak",
    list: "Daftar",
    board: "Papan",
    create: "Simpan sebagai tampilan",
    name: "Nama",
    forEverybody: "Semua orang di sini",
    submit: "Simpan tampilan",
    actions: (name: string) => `Tindakan untuk tampilan ${name}`,
    rename: "Ubah nama",
    duplicate: "Duplikat",
    publicAccess: "Akses publik",
    share: "Bagikan",
    unshare: "Berhenti membagikan",
    delete: "Hapus",
    deleteView: "Hapus tampilan",
    copyOf: (name: string) => `Salinan ${name}`,
    arrange: "Atur tampilan",
    moveUp: (name: string) => `Naikkan ${name}`,
    close: "Tutup",
    save: "Simpan perubahan",
    saveAs: "Simpan sebagai tampilan baru",
    discard: "Buang perubahan",
    notice: "Anda mengubah tampilan ini. Perubahannya belum disimpan.",
    noticeShared:
      "Anda mengubah tampilan ini untuk diri sendiri. Orang lain tidak melihatnya sebelum Anda menyimpannya.",
    noticeReader:
      "Anda mengubah tampilan ini untuk diri sendiri. Anda dapat menyimpannya sebagai tampilan milik Anda.",
    outdated:
      /^Seseorang mengubah tampilan ini sementara itu, jadi perubahan Anda belum disimpan\./,
    renamedMeanwhile: /^Seseorang mengubah tampilan ini sementara itu.* Namanya sekarang Now\.$/,
    invalidName: "Masukkan nama sepanjang paling banyak 100 karakter.",
    gone: /^Urgent tidak lagi tersedia untuk Anda\./,
    missing: "Tampilan ini tidak tersedia",
    noFolder: "Folder ini tidak tersedia",
    broken: "Sebagian dari tampilan ini tidak lagi berfungsi untuk Anda",
    brokenParts: /: filter, urutan, grup, properti\./,
    copy: "Perbaiki salinan",
    group: "Grup",
    groupBy: "Kelompokkan menurut",
    noGroups: "Tanpa grup",
    noValue: "Tanpa nilai",
    groupedBy: (field: string) => `Grup: ${field}`,
    ungroupable: "Item kerja tidak dapat dikelompokkan menurut bidang ini. Pilih bidang lain.",
    properties: "Properti",
    addProperty: "Tambah properti",
    hide: (name: string) => `Sembunyikan ${name}`,
    goneProperty: "Bidang ini tidak lagi tersedia untuk Anda. Sembunyikan bidang ini.",
    status: "Status",
    priority: "Prioritas",
    assignees: "Penerima tugas",
    dueDate: "Tenggat",
    due: "Tenggat: 5 Jan 2026",
    urgent: "Prioritas: Urgent",
    sort: "Urutkan",
    addSort: "Tambah bidang urutan",
    sortField: "Bidang",
    direction: "Arah",
    descending: "Turun",
    title: "Judul",
    removeSort: (position: number) => `Hapus bidang urutan ${position}`,
    removeCondition: (position: number) => `Hapus syarat ${position}`,
    apply: "Terapkan filter",
    items: (count: number) => `${count} item kerja`,
    more: (name: string) => `Tampilkan lebih banyak dari ${name}`,
  },
] as const;
type Condition = components["schemas"]["WorkItemExpressionCondition"];
type Text = (typeof LANGUAGES)[number];

const ENVIRONMENT = {
  key: "environment",
  name: "Environment",
  type: "select",
  config: { options: [{ name: "Staging", color: "#0091ff" }] },
} as const;

/** The keys of the work items in `within`, from top to bottom. */
function shownKeys(within: Page | Locator): Locator {
  return within.getByText(/^ATL-\d+$/);
}

/** The heading and the work items of a group. */
function groupOf(page: Page, name: string): Locator {
  return page.getByRole("main").getByRole("region", { name, exact: true });
}

function openTab(page: Page): Locator {
  return page.getByRole("navigation").locator("[aria-current='page'][href*='tab=']");
}

async function signInAndOpen(page: Page, user: Account, text: Text, path: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(path);
}

async function chooseAction(page: Page, text: Text, view: string, action: string): Promise<void> {
  await page.getByRole("button", { name: text.actions(view) }).click();
  await page.getByRole("menuitem", { name: action, exact: true }).click();
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("saves what is shown as a view, reopens it and changes a copy independently", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        ({ statuses, priorities }) => [
          { title: "Pay by card", priorityId: priorities.Urgent, dueDate: "2026-01-05" },
          { title: "Pay by bank", priorityId: priorities.Low, dueDate: "2026-01-05" },
          { title: "Pay by phone", statusId: statuses.Waiting, priorityId: priorities.Low },
          { title: "Sign in" },
        ],
      );
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}`);
      await expect(viewTabs(page)).toHaveText([text.all]);

      await page.getByRole("main").getByRole("searchbox").fill("Pay");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await page.getByRole("button", { name: text.group, exact: true }).click();
      await page.getByLabel(text.groupBy).selectOption({ label: text.priority });
      await expect(shownKeys(groupOf(page, "Urgent"))).toHaveText(["ATL-1"]);
      await page.getByRole("button", { name: text.properties, exact: true }).click();
      await page.getByRole("button", { name: text.hide(text.priority) }).click();
      await page.getByRole("button", { name: text.create }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByRole("button", { name: text.submit }).click();
      await expect(dialog.getByLabel(text.name, { exact: true })).toBeFocused();
      await expect(dialog.getByText(text.invalidName)).toBeVisible();
      await dialog.getByLabel(text.name, { exact: true }).fill("Payments");
      await dialog.getByRole("button", { name: text.submit }).click();

      const payments = page.getByRole("link", { name: "Payments", exact: true });
      await expect(payments).toBeFocused();
      await expect(payments).toHaveAttribute("aria-current", "page");
      await expect(page).toHaveURL(/\?tab=[0-9a-f-]{36}$/);
      const link = page.url();
      await page.reload();
      await expect(shownKeys(groupOf(page, "Low"))).toHaveText(["ATL-3", "ATL-2"]);
      await expect(page.getByRole("main").getByRole("searchbox")).toHaveValue("Pay");
      await expect(page.getByText(text.due)).toHaveCount(2);
      await expect(page.getByText(text.urgent)).toHaveCount(0);
      await expect(page.getByText(text.notice)).toHaveCount(0);

      await chooseAction(page, text, "Payments", text.duplicate);
      await expect(dialog.getByLabel(text.name, { exact: true })).toHaveValue(
        text.copyOf("Payments"),
      );
      await dialog.getByLabel(text.name, { exact: true }).fill("Payment board");
      await dialog.getByRole("button", { name: text.duplicate, exact: true }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Payments", "Payment board"]);
      await page.getByRole("button", { name: text.board, exact: true }).click();
      await page.getByRole("button", { name: text.groupedBy(text.priority) }).click();
      await page.getByLabel(text.groupBy).selectOption({ label: text.status });
      await expect(page.getByText(text.notice)).toBeVisible();
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.notice)).toHaveCount(0);
      await expect(viewTabs(page).last()).toBeFocused();
      await page.reload();
      await expect(shownKeys(groupOf(page, "Pending"))).toHaveText(["ATL-2", "ATL-1"]);
      await expect(shownKeys(groupOf(page, "Waiting"))).toHaveText(["ATL-3"]);
      await expect(groupOf(page, "Done").getByText(text.items(0))).toHaveCount(1);

      await viewTabs(page).filter({ hasText: "Payments" }).click();
      await expect(page).toHaveURL(link);
      await expect(shownKeys(groupOf(page, "Low"))).toHaveText(["ATL-3", "ATL-2"]);
      await page.goBack();
      await expect(shownKeys(groupOf(page, "Waiting"))).toHaveText(["ATL-3"]);

      await chooseAction(page, text, "Payment board", text.rename);
      await dialog.getByLabel(text.name, { exact: true }).fill("Statuses");
      await dialog.getByRole("button", { name: text.rename, exact: true }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Payments", "Statuses"]);
      await chooseAction(page, text, "Statuses", text.delete);
      await dialog.getByRole("button", { name: text.deleteView }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Payments"]);
      await expect(viewTabs(page).first()).toBeFocused();
      await expect(shownKeys(page.getByRole("main"))).toHaveText([
        "ATL-4",
        "ATL-3",
        "ATL-2",
        "ATL-1",
      ]);
    });

    test("keeps unsaved changes of each tab until they are saved, saved elsewhere or discarded", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { projectId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Pay by card" },
        { title: "Sign in" },
      ]);
      const view = await createView(request, workspace, owner, {
        projectId,
        name: "Payments",
        layout: "list",
        definition: { query: "Pay" },
      });
      const path = `/${workspace.slug}/projects/ATL/work-items`;
      await signInAndOpen(page, owner, text, `${path}?tab=${view.id}`);
      const main = page.getByRole("main");
      await expect(shownKeys(main)).toHaveText(["ATL-1"]);

      await page.getByRole("main").getByRole("searchbox").fill("Sign");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await expect(shownKeys(main)).toHaveText(["ATL-2"]);
      await viewTabs(page).first().click();
      await expect(shownKeys(main)).toHaveText(["ATL-2", "ATL-1"]);
      await expect(viewTabs(page).last()).toHaveAccessibleName(`Payments ${text.changed}`);
      await viewTabs(page).last().click();
      await expect(shownKeys(main)).toHaveText(["ATL-2"]);
      await page.reload();
      await expect(shownKeys(main)).toHaveText(["ATL-2"]);
      await expect(page.getByText(text.notice)).toBeVisible();

      await page.getByRole("button", { name: text.saveAs }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.name, { exact: true }).fill("Access");
      await dialog.getByRole("button", { name: text.submit }).click();
      await expect(openTab(page)).toHaveText("Access");
      await expect(viewTabs(page)).toHaveText([text.all, "Payments", "Access"]);
      await viewTabs(page).nth(1).click();
      await expect(shownKeys(main)).toHaveText(["ATL-1"]);

      await page.getByRole("main").getByRole("searchbox").fill("Sign");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await expect(shownKeys(main)).toHaveText(["ATL-2"]);
      await page.getByRole("button", { name: text.discard }).click();
      await expect(shownKeys(main)).toHaveText(["ATL-1"]);
      await expect(viewTabs(page).nth(1)).toBeFocused();
      expect((await readView(request, workspace, owner, view.id)).definition.query).toBe("Pay");
    });

    test("filters and sorts two tabs of one list independently", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Pay by bank" },
        { title: "Sign in" },
        { title: "Pay by card" },
      ]);
      const payments = await createView(request, workspace, owner, {
        listId,
        name: "Payments",
        layout: "list",
        definition: { query: "Pay" },
      });
      const everything = await createView(request, workspace, owner, {
        listId,
        name: "Everything",
        layout: "list",
        definition: {},
      });
      const main = page.getByRole("main");
      const tab = (name: string) => viewTabs(page).filter({ hasText: name });
      async function sortByTitle(direction?: string): Promise<void> {
        await page.getByRole("button", { name: text.sort, exact: true }).click();
        await page.getByRole("button", { name: text.addSort }).click();
        await page.getByLabel(text.sortField, { exact: true }).selectOption({ label: text.title });
        if (direction) await page.getByLabel(text.direction).selectOption({ label: direction });
      }

      const path = `/${workspace.slug}/lists/${listId}?tab=${payments.id}`;
      await signInAndOpen(page, owner, text, path);
      await expect(shownKeys(main)).toHaveText(["ATL-3", "ATL-1"]);
      await sortByTitle();
      await expect(shownKeys(main)).toHaveText(["ATL-1", "ATL-3"]);

      await tab("Everything").click();
      await expect(shownKeys(main)).toHaveText(["ATL-3", "ATL-2", "ATL-1"]);
      await sortByTitle(text.descending);
      await expect(shownKeys(main)).toHaveText(["ATL-2", "ATL-3", "ATL-1"]);

      await tab("Payments").click();
      await expect(shownKeys(main)).toHaveText(["ATL-1", "ATL-3"]);
      await page.getByRole("button", { name: text.save, exact: true }).click();
      const readDefinition = async (id: string) =>
        (await readView(request, workspace, owner, id)).definition;
      await expect
        .poll(async () => (await readDefinition(payments.id)).sorts)
        .toEqual([{ field: "title", descending: false }]);
      expect((await readDefinition(payments.id)).query).toBe("Pay");
      expect((await readDefinition(everything.id)).sorts).toEqual([]);
      await tab("Everything").click();
      await expect(shownKeys(main)).toHaveText(["ATL-2", "ATL-3", "ATL-1"]);
    });

    test("arranges the tabs with the keyboard and by dragging, for one member alone", async ({
      browser,
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      for (const name of ["Today", "Board", "Bugs"]) {
        const view = { name, layout: "list", visibility: "shared" } as const;
        await createView(request, workspace, owner, view);
      }
      const path = `/${workspace.slug}/work-items`;
      await signInAndOpen(page, owner, text, path);
      const names = (...all: string[]) => [text.all, ...all.map((name) => `${name}${text.shared}`)];
      await expect(viewTabs(page)).toHaveText(names("Today", "Board", "Bugs"));

      await page.getByRole("button", { name: text.arrange }).press("Enter");
      const dialog = page.getByRole("dialog");
      await dialog.getByRole("button", { name: text.moveUp("Bugs") }).focus();
      await page.keyboard.press("Enter");
      await page.keyboard.press("Enter");
      await expect(dialog.getByRole("button", { name: text.moveUp("Bugs") })).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(page.getByRole("button", { name: text.arrange })).toBeFocused();
      await expect(viewTabs(page)).toHaveText(names("Bugs", "Today", "Board"));
      await expect
        .poll(() => readViewNames(request, workspace, owner))
        .toEqual(["Bugs", "Today", "Board"]);
      await page.reload();
      await expect(viewTabs(page)).toHaveText(names("Bugs", "Today", "Board"));

      const board = await viewTabs(page).nth(3).boundingBox();
      const bugs = await viewTabs(page).nth(1).boundingBox();
      if (!board || !bugs) throw new Error("The tabs are not on the screen.");
      await page.mouse.move(board.x + 10, board.y + 10);
      await page.mouse.down();
      await page.mouse.move(bugs.x + 5, bugs.y + 10, { steps: 5 });
      const order = page.waitForResponse(/work-item-views\/order$/);
      await page.mouse.up();
      expect((await order).status()).toBe(200);
      await expect(viewTabs(page)).toHaveText(names("Board", "Bugs", "Today"));
      await expect(page).toHaveURL(/work-items$/);
      await page.reload();
      await expect(viewTabs(page)).toHaveText(names("Board", "Bugs", "Today"));

      const context = await browser.newContext({ locale: text.locale });
      const other = await context.newPage();
      await signInAndOpen(other, member, text, path);
      await expect(viewTabs(other)).toHaveText(names("Today", "Board", "Bugs"));
      await context.close();
    });

    test("shows a second member of a shared view only their own work items and counts", async ({
      browser,
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await createRole(request, workspace, owner, "Assignee", [
        { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
      ]);
      await assignRoles(request, workspace, owner, member, [role]);
      await createWorkplace(request, workspace, owner, [], ({ statuses, members }) => [
        { title: "Pay by card", assignees: [members[member.email] ?? ""] },
        { title: "Pay by bank" },
        { title: "Sign in", statusId: statuses.Waiting },
        { title: "Sign out", assignees: [members[member.email] ?? ""] },
      ]);
      const path = `/${workspace.slug}/work-items`;
      await signInAndOpen(page, owner, text, `${path}?view=board`);
      await expect(shownKeys(groupOf(page, "Pending"))).toHaveText(["ATL-4", "ATL-2", "ATL-1"]);
      await page.getByRole("button", { name: text.create }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.name, { exact: true }).fill("Statuses");
      await dialog.getByRole("radio", { name: text.forEverybody }).check();
      await dialog.getByRole("button", { name: text.submit }).click();
      await expect(openTab(page)).toHaveAccessibleName(`Statuses ${text.shared}`);
      const link = page.url();

      const context = await browser.newContext({ locale: text.locale });
      const other = await context.newPage();
      await signInAndOpen(other, member, text, link);
      await expect(shownKeys(other.getByRole("main"))).toHaveText(["ATL-4", "ATL-1"]);
      await expect(groupOf(other, "Pending").getByRole("heading")).toContainText(text.items(2));
      await expect(groupOf(other, "Waiting")).toHaveCount(0);
      await expect(other.getByText(text.items(2), { exact: true }).first()).toBeVisible();

      // They may not change the view, but what they see and a view of their own.
      await other.getByRole("button", { name: text.actions("Statuses") }).click();
      await expect(other.getByRole("menuitem")).toHaveText([text.duplicate, text.publicAccess]);
      await other.keyboard.press("Escape");
      await other.getByRole("button", { name: text.list, exact: true }).click();
      await expect(other.getByText(text.noticeReader)).toBeVisible();
      await expect(other.getByRole("button", { name: text.save, exact: true })).toHaveCount(0);
      await other.getByRole("button", { name: text.saveAs }).click();
      const otherDialog = other.getByRole("dialog");
      await otherDialog.getByLabel(text.name, { exact: true }).fill("Mine");
      await otherDialog.getByRole("button", { name: text.submit }).click();
      await expect(viewTabs(other)).toHaveText([text.all, `Statuses${text.shared}`, "Mine"]);
      await page.reload();
      await expect(viewTabs(page)).toHaveText([text.all, `Statuses${text.shared}`]);

      await chooseAction(page, text, "Statuses", text.unshare);
      await dialog.getByRole("button", { name: text.unshare }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Statuses"]);
      await other.goto(link);
      await expect(other.getByText(text.missing)).toBeVisible();
      await context.close();
    });

    test("repairs a view whose field is gone without losing the rest", async ({
      browser,
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const role = await createRole(request, workspace, owner, "Viewer", ["work_item.view"]);
      await assignRoles(request, workspace, owner, member, [role]);
      const { projectId, listId, options, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        (choices) => [
          { title: "Pay by card", priorityId: choices.priorities.Urgent, dueDate: "2026-01-05" },
          { title: "Pay by bank", priorityId: choices.priorities.Low },
          { title: "Sign in", priorityId: choices.priorities.Urgent, dueDate: "2026-01-06" },
        ],
      );
      const isUrgent = {
        field: "priority",
        operator: "is_any_of",
        operands: [{ text: priorities.Urgent }],
      } satisfies Condition;
      const isStaging = {
        field: "environment",
        operator: "is_any_of",
        operands: [{ text: options.Staging }],
      } satisfies Condition;
      const { id } = await createView(request, workspace, owner, {
        listId,
        name: "Urgent",
        visibility: "shared",
        layout: "list",
        definition: {
          filter: { all: [{ condition: isUrgent }, { condition: isStaging }] },
          sorts: [
            { field: "environment", descending: false },
            { field: "due_date", descending: true },
          ],
          groupBy: "environment",
          properties: ["due_date", "environment"],
        },
      });
      await deleteCustomField(request, workspace, owner, projectId, "environment");
      const path = `/${workspace.slug}/lists/${listId}?tab=${id}`;

      const context = await browser.newContext({ locale: text.locale });
      const other = await context.newPage();
      await signInAndOpen(other, member, text, path);
      await expect(other.getByText(text.broken)).toBeVisible();
      await other.getByRole("button", { name: text.copy }).click();
      const otherDialog = other.getByRole("dialog");
      await otherDialog.getByRole("button", { name: text.duplicate, exact: true }).click();
      await expect(openTab(other)).toHaveText(text.copyOf("Urgent"));
      await expect(other.getByText(text.broken)).toBeVisible();
      await expect(other.getByRole("button", { name: text.copy })).toHaveCount(0);
      await context.close();

      await signInAndOpen(page, owner, text, path);
      await expect(page.getByText(text.brokenParts)).toBeVisible();
      await page.getByRole("button", { name: text.removeCondition(2) }).click();
      await page.getByRole("button", { name: text.apply }).click();
      await page.getByRole("button", { name: /^(Sort|Urutan): 2/ }).click();
      await page.getByRole("button", { name: text.removeSort(1) }).click();
      await page.getByRole("button", { name: text.groupedBy("environment") }).click();
      await expect(page.getByLabel(text.groupBy)).toHaveAccessibleDescription(text.ungroupable);
      await page.getByLabel(text.groupBy).selectOption({ label: text.noGroups });
      const main = page.getByRole("main");
      await expect(shownKeys(main)).toHaveText(["ATL-3", "ATL-1"]);
      await page.getByRole("button", { name: /^(Properties|Properti): 2/ }).click();
      await expect(page.getByText(text.goneProperty)).toBeVisible();
      await page
        .getByRole("button", { name: /environment/ })
        .last()
        .click();
      await expect(page.getByText(text.broken)).toHaveCount(0);
      await expect(page.getByText(text.noticeShared)).toBeVisible();
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.noticeShared)).toHaveCount(0);

      const repaired = await readView(request, workspace, owner, id);
      expect(repaired.problems).toEqual([]);
      expect(repaired.definition).toMatchObject({
        filter: { all: [{ condition: isUrgent }] },
        sorts: [{ field: "due_date", descending: true }],
        properties: ["due_date"],
      });
      await page.reload();
      await expect(shownKeys(main)).toHaveText(["ATL-3", "ATL-1"]);
      await expect(main.getByText(text.due)).toBeVisible();
      await expect(main.getByText(text.urgent)).toHaveCount(0);
    });

    test("keeps a stale edit on top of what somebody else saved", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Pay by card" },
        { title: "Sign in" },
      ]);
      const view = { listId, name: "Urgent", layout: "list", definition: {} } as const;
      const { id } = await createView(request, workspace, owner, view);
      await signInAndOpen(page, owner, text, `/${workspace.slug}/lists/${listId}?tab=${id}`);
      const main = page.getByRole("main");
      await page.getByRole("main").getByRole("searchbox").fill("Pay");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await expect(page.getByText(text.notice)).toBeVisible();
      await changeView(request, workspace, owner, id, { definition: { groupBy: "status" } });

      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.outdated)).toBeVisible();
      await expect(shownKeys(groupOf(page, "Pending"))).toHaveText(["ATL-1"]);
      await page.getByRole("button", { name: text.save }).click();
      await expect(page.getByText(text.outdated)).toHaveCount(0);
      await expect(page).toHaveURL(new RegExp(`tab=${id}$`));
      const saved = await readView(request, workspace, owner, id);
      expect(saved.definition).toMatchObject({ query: "Pay", groupBy: "status" });

      await chooseAction(page, text, "Urgent", text.rename);
      await changeView(request, workspace, owner, id, { name: "Now" });
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.name, { exact: true }).fill("Payments");
      await dialog.getByRole("button", { name: text.rename, exact: true }).click();
      await expect(dialog.getByRole("alert")).toHaveText(text.renamedMeanwhile);
      await expect(dialog.getByLabel(text.name, { exact: true })).toHaveValue("Payments");
      await dialog.getByRole("button", { name: text.rename, exact: true }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Payments"]);

      await changeView(request, workspace, owner, id, { name: "Urgent" });
      await deleteView(request, workspace, owner, id);
      await page.getByRole("main").getByRole("searchbox").fill("Sign");
      await page.getByRole("main").getByRole("searchbox").press("Enter");
      await page.getByRole("button", { name: text.save }).click();
      await expect(viewTabs(page)).toHaveText([text.all]);
      await expect(shownKeys(groupOf(page, "Pending"))).toHaveText(["ATL-2"]);
      await page.getByRole("button", { name: text.saveAs }).click();
      await dialog.getByLabel(text.name, { exact: true }).fill("Access");
      await dialog.getByRole("button", { name: text.submit }).click();
      await expect(viewTabs(page)).toHaveText([text.all, "Access"]);
      await expect(shownKeys(main)).toHaveText(["ATL-2"]);
    });

    test("finds what is below a folder, and takes its views along when it moves", async ({
      browser,
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const { projectId } = await createWorkplace(request, workspace, owner, [], () => [
        { title: "Outside" },
      ]);
      const inProject = [request, workspace, owner, projectId] as const;
      const web = await createFolder(...inProject, { name: "Web" });
      const shop = await createFolder(...inProject, { name: "Shop", parentId: web });
      const clients = await createFolder(...inProject, { name: "Clients" });
      for (const [name, folder] of [
        ["Pages", web],
        ["Checkout", shop],
      ] as const) {
        const listId = await createList(...inProject, name);
        await moveNode(request, workspace, owner, "list", listId, folder);
        await createWorkItem(request, workspace, owner, { listId, title: `Plan ${name}` });
      }
      const path = `/${workspace.slug}/folders/${web}`;
      const role = await createRole(request, workspace, owner, "Client", [
        "folder.view",
        "work_item.view",
      ]);
      await assignRoles(request, workspace, owner, member, [role], clients);

      await signInAndOpen(page, owner, text, path);
      const main = page.getByRole("main");
      await expect(shownKeys(main)).toHaveText(["ATL-3", "ATL-2"]);
      await page.getByRole("button", { name: text.group, exact: true }).click();
      await page.getByLabel(text.groupBy).selectOption("list");
      await expect(shownKeys(groupOf(page, "Checkout"))).toHaveText(["ATL-3"]);
      await page.getByRole("button", { name: text.create }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel(text.name, { exact: true }).fill("Lists");
      await dialog.getByRole("radio", { name: text.forEverybody }).check();
      await dialog.getByRole("button", { name: text.submit }).click();
      await expect(openTab(page)).toHaveAccessibleName(`Lists ${text.shared}`);
      const link = page.url();

      const context = await browser.newContext({ locale: text.locale });
      const other = await context.newPage();
      await signInAndOpen(other, member, text, link);
      await expect(other.getByRole("main").getByText(text.noFolder)).toBeVisible();
      await expect(viewTabs(other)).toHaveCount(0);
      await expect(shownKeys(other.getByRole("main"))).toHaveCount(0);

      await moveNode(request, workspace, owner, "folder", web, clients);
      await page.reload();
      await expect(shownKeys(groupOf(page, "Pages"))).toHaveText(["ATL-2"]);
      await other.reload();
      await expect(openTab(other)).toHaveAccessibleName(`Lists ${text.shared}`);
      await expect(shownKeys(groupOf(other, "Checkout"))).toHaveText(["ATL-3"]);

      // Out of the folder with the role of the member, everything in it is out of their reach again.
      await moveNode(request, workspace, owner, "folder", web, "");
      await other.reload();
      await expect(other.getByRole("main").getByText(text.noFolder)).toBeVisible();
      await expect(viewTabs(other)).toHaveCount(0);
      await expect(shownKeys(other.getByRole("main"))).toHaveCount(0);
      await page.reload();
      await expect(openTab(page)).toHaveAccessibleName(`Lists ${text.shared}`);
      await expect(shownKeys(groupOf(page, "Checkout"))).toHaveText(["ATL-3"]);
      await context.close();
    });

    test("names the groups with people, days and no value, and loads a long one in parts", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { listId } = await createWorkplace(request, workspace, owner, [], ({ members }) => [
        { title: "Pay by card", assignees: [members[owner.email] ?? ""], dueDate: "2026-01-05" },
        ...Array.from({ length: 21 }, () => ({ title: "Sign in" })),
      ]);
      const path = `/${workspace.slug}/lists/${listId}`;
      await signInAndOpen(page, owner, text, `${path}?group=assignees`);
      await expect(shownKeys(groupOf(page, owner.name))).toHaveText(["ATL-1"]);
      const nobody = groupOf(page, text.noValue);
      await expect(nobody.getByRole("heading")).toContainText(text.items(21));
      const seen = await scrollThrough(page, shownKeys(page.getByRole("main")), "ATL-2");
      expect(seen).toEqual([
        "ATL-1",
        ..."22 21 20 19 18 17 16 15 14 13 12 11 10 9 8 7 6 5 4 3 2"
          .split(" ")
          .map((n) => `ATL-${n}`),
      ]);

      await page.goto(`${path}?group=assignees&view=board`);
      await expect(nobody.getByRole("heading")).toContainText(text.items(21));
      await expect(shownKeys(nobody)).toHaveCount(20);
      await nobody.getByRole("button", { name: text.more(text.noValue) }).click();
      await expect(shownKeys(nobody)).toHaveCount(21);
      await expect(nobody.locator("[data-item-id]").last()).toBeFocused();

      await page.goto(`${path}?group=due_date&view=board`);
      await expect(shownKeys(groupOf(page, "5 Jan 2026"))).toHaveText(["ATL-1"]);
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, viewport: { width: 390, height: 844 } });

      test("reaches and arranges many views", async ({ page, request }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        const ids: string[] = [];
        for (let number = 1; number <= 12; number++) {
          const view = { name: `View ${number}`, layout: "list" } as const;
          ids.push((await createView(request, workspace, owner, view)).id);
        }
        await signInAndOpen(page, owner, text, `/${workspace.slug}/work-items?tab=${ids[11]}`);
        const last = page.getByRole("link", { name: "View 12", exact: true });
        await expect(last).toBeInViewport({ ratio: 0.9 });
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        const main = page.getByRole("main");
        const heights = await main
          .getByRole("navigation", { name: /^(Views|Tampilan)$/ })
          .locator("..")
          .locator("a, button")
          .evaluateAll((all) => all.map((control) => control.getBoundingClientRect().height));
        expect(Math.min(...heights)).toBeGreaterThanOrEqual(44);

        // Holding a tab lets it move, so it opens no menu of the browser.
        const devtools = await page.context().newCDPSession(page);
        const box = await last.boundingBox();
        if (!box) throw new Error("The tab is not on the screen.");
        const finger = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
        await devtools.send("Input.dispatchTouchEvent", {
          type: "touchStart",
          touchPoints: [finger],
        });
        const opensMenu = await last.evaluate((tab) =>
          tab.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true })),
        );
        expect(opensMenu).toBe(false);
        await devtools.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });

        await page.getByRole("button", { name: text.arrange }).tap();
        const dialog = page.getByRole("dialog");
        await dialog.getByRole("button", { name: text.moveUp("View 2"), exact: true }).tap();
        await dialog.getByRole("link", { name: "View 1", exact: true }).tap();
        await expect(openTab(page)).toHaveText("View 1");
        await expect(dialog).toHaveCount(0);
        await expect(viewTabs(page).nth(1)).toHaveText("View 2");
        await expect(viewTabs(page).nth(2)).toHaveText("View 1");
      });
    });
  });
}

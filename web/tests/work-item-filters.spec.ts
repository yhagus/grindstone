import { expect, test } from "@playwright/test";
import type { APIRequestContext, Locator, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { blockLiveLine, expectSubscribed, watchLiveLine } from "./support/liveUpdates";
import { submitSignInForm } from "./support/signIn";
import {
  createList,
  createWorkItem,
  createWorkplace,
  deleteCustomField,
  scrollThrough,
} from "./support/workItems";
import { assignRoles, readRoles } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    filter: "Filter",
    conditions: (count: number) => `Filter: ${count} conditions`,
    oneCondition: "Filter: 1 condition",
    addCondition: "Add condition",
    addGroup: "Add group",
    addToGroup: "Add condition to group 2",
    group: "Group 2",
    match: "Which conditions have to hold",
    condition: (position: string) => `Condition ${position}`,
    remove: (position: string) => `Remove condition ${position}`,
    field: "Field",
    comparison: "Comparison",
    value: "Value",
    values: "Values",
    chooseValues: "Values: Choose values",
    amount: "Number",
    apply: "Apply filter",
    unsaved: "Your changes are not applied yet.",
    status: "Status",
    assignees: "Assignees",
    priority: "Priority",
    dueDate: "Due date",
    me: "Me",
    today: "Today",
    twoItems: "2 work items",
    refused:
      "The work items are not shown, because the filter or the order needs a change. What is marked above has to be fixed or removed.",
    gone: "This field is no longer available to you. Choose another one, or remove the condition.",
    missing: "Enter or choose a value that this field can have.",
    tooLarge: "The filter is too large. Remove some conditions.",
    noConditions: "The filter has no conditions. Add one, or clear the filter.",
    clear: "Clear filter",
    unsortable: "The work items cannot be sorted by this field. Choose another one.",
    searchItems: "Search by title or key",
    moment: "Date and time",
    unreadable:
      "The filter in this address cannot be read, so every work item is shown. The link may have been cut off.",
    sort: "Sort",
    addSort: "Add sort field",
    sortField: (position: number) => `Sort field ${position}`,
    direction: "Direction",
    descending: "Descending",
    chooseItem: "Choose ATL-43",
    oneChosen: "1 work item chosen",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    filter: "Filter",
    conditions: (count: number) => `Filter: ${count} syarat`,
    oneCondition: "Filter: 1 syarat",
    addCondition: "Tambah syarat",
    addGroup: "Tambah grup",
    addToGroup: "Tambah syarat ke grup 2",
    group: "Grup 2",
    match: "Syarat yang harus terpenuhi",
    condition: (position: string) => `Syarat ${position}`,
    remove: (position: string) => `Hapus syarat ${position}`,
    field: "Bidang",
    comparison: "Perbandingan",
    value: "Nilai",
    values: "Nilai",
    chooseValues: "Nilai: Pilih nilai",
    amount: "Jumlah",
    apply: "Terapkan filter",
    unsaved: "Perubahan Anda belum diterapkan.",
    status: "Status",
    assignees: "Penerima tugas",
    priority: "Prioritas",
    dueDate: "Tenggat",
    me: "Saya",
    today: "Hari ini",
    twoItems: "2 item kerja",
    refused:
      "Item kerja tidak ditampilkan, karena filter atau urutannya perlu diubah. Perbaiki atau hapus yang ditandai di atas.",
    gone: "Bidang ini tidak lagi tersedia untuk Anda. Pilih bidang lain, atau hapus syaratnya.",
    missing: "Masukkan atau pilih nilai yang dapat dimiliki bidang ini.",
    tooLarge: "Filter ini terlalu besar. Hapus beberapa syarat.",
    noConditions: "Filter ini tidak memiliki syarat. Tambahkan syarat, atau kosongkan filter.",
    clear: "Kosongkan filter",
    unsortable: "Item kerja tidak dapat diurutkan menurut bidang ini. Pilih bidang lain.",
    searchItems: "Cari menurut judul atau kunci",
    moment: "Tanggal dan waktu",
    unreadable:
      "Filter di alamat ini tidak dapat dibaca, jadi semua item kerja ditampilkan. Tautannya mungkin terpotong.",
    sort: "Urutkan",
    addSort: "Tambah bidang urutan",
    sortField: (position: number) => `Bidang urutan ${position}`,
    direction: "Arah",
    descending: "Turun",
    chooseItem: "Pilih ATL-43",
    oneChosen: "1 item kerja dipilih",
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

/** The keys of the work items on the page, from top to bottom. */
function shownKeys(page: Page): Locator {
  return page.getByRole("main").getByText(/^ATL-\d+$/);
}

async function openWorkItems(page: Page, user: Account, text: Text, slug: string): Promise<void> {
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  // The session is there once the dashboard is.
  await expect(page.getByRole("main").getByRole("link", { name: "Atlas" })).toBeVisible();
  await page.goto(`/${slug}/work-items`);
}

function conditionAt(page: Page, text: Text, position: string): Locator {
  return page.getByRole("group", { name: text.condition(position), exact: true });
}

/** Chooses a field that has several choices, and one of these. */
async function chooseValue(
  condition: Locator,
  text: Text,
  field: string,
  value: string,
): Promise<void> {
  await condition.getByLabel(text.field, { exact: true }).selectOption({ label: field });
  await condition.getByRole("checkbox", { name: value, exact: true }).check();
}

/** 65 work items that differ only in their effort, which is 8 for every other one and 3 for the rest. */
async function createEqualItems(request: APIRequestContext): Promise<{
  owner: Account;
  workspace: Awaited<ReturnType<typeof createWorkspace>>;
  listId: string;
}> {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const effort = { key: "effort", name: "Effort", type: "number" } as const;
  const { listId } = await createWorkplace(request, workspace, owner, [effort], () =>
    Array.from({ length: 65 }, (_, index) => ({
      title: "Import the contacts",
      customFields: { effort: index % 2 === 0 ? "8" : "3" },
    })),
  );
  return { owner, workspace, listId };
}

/** Their keys with the highest effort first. Those with 8 are the odd ones, and equal ones come the newest first. */
const EQUAL_KEYS = [
  "65 63 61 59 57 55 53 51 49 47 45 43 41 39 37 35 33 31 29 27 25 23 21 19 17 15 13 11 9 7 5 3 1",
  "64 62 60 58 56 54 52 50 48 46 44 42 40 38 36 34 32 30 28 26 24 22 20 18 16 14 12 10 8 6 4 2",
].flatMap((numbers) => numbers.split(" ").map((number) => `ATL-${number}`));

/** Presses Tab until `target` has the focus, as somebody without a mouse does. */
async function tabTo(page: Page, target: Locator): Promise<void> {
  await expect(async () => {
    await page.keyboard.press("Tab");
    await expect(target).toBeFocused({ timeout: 50 });
  }).toPass({ intervals: [0] });
}

/** The day that it is in a time zone, such as 2026-12-31. */
function todayIn(timeZone: string): string {
  return new Intl.DateTimeFormat("sv-SE", { timeZone }).format(new Date());
}

for (const text of LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("finds exactly what a mixed filter over standard and custom fields asks for", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        ({ statuses, priorities, options }) => [
          { title: "Pay by card", priorityId: priorities.Urgent },
          { title: "Sign in", customFields: { environment: options.Staging } },
          { title: "Sign out", customFields: { environment: options.Production } },
          {
            title: "Search",
            statusId: statuses.Waiting,
            priorityId: priorities.Urgent,
            customFields: { environment: options.Staging },
          },
        ],
      );
      await openWorkItems(page, owner, text, workspace.slug);
      await expect(shownKeys(page)).toHaveText(["ATL-4", "ATL-3", "ATL-2", "ATL-1"]);

      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition, exact: true }).click();
      await chooseValue(conditionAt(page, text, "1"), text, text.status, "Pending");
      await page.getByRole("button", { name: text.addGroup, exact: true }).click();
      await chooseValue(conditionAt(page, text, "2.1"), text, text.priority, "Urgent");
      await page.getByRole("button", { name: text.addToGroup, exact: true }).click();
      await chooseValue(conditionAt(page, text, "2.2"), text, "Environment", "Staging");
      await expect(page.getByText(text.unsaved)).toBeVisible();
      await expect(shownKeys(page)).toHaveText(["ATL-4", "ATL-3", "ATL-2", "ATL-1"]);
      await page.getByRole("button", { name: text.apply }).click();

      await expect(shownKeys(page)).toHaveText(["ATL-2", "ATL-1"]);
      await expect(page.getByText(text.twoItems, { exact: true })).toBeVisible();
      await expect(page.getByText(text.unsaved)).toHaveCount(0);

      await page.reload();
      await expect(shownKeys(page)).toHaveText(["ATL-2", "ATL-1"]);
      await page.getByRole("button", { name: text.conditions(3) }).click();
      await expect(
        conditionAt(page, text, "2.2").getByRole("button", { name: `${text.values}: Staging` }),
      ).toBeVisible();

      const group = page.getByRole("group", { name: text.group, exact: true });
      await group.getByLabel(text.match).selectOption("all");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveCount(0);
    });

    test("shows each of many work items with equal values once while more of them load", async ({
      page,
      request,
    }) => {
      // Without live updates, only the next pages can say what the list does with an addition.
      await blockLiveLine(page);
      const { owner, workspace, listId } = await createEqualItems(request);
      await openWorkItems(page, owner, text, workspace.slug);
      await page.getByRole("button", { name: text.sort, exact: true }).click();
      await page.getByRole("button", { name: text.addSort }).click();
      const first = page.getByRole("group", { name: text.sortField(1) });
      await expect(first.getByLabel(text.field, { exact: true })).toBeFocused();
      await first.getByLabel(text.field, { exact: true }).selectOption({ label: text.priority });
      await page.getByRole("button", { name: text.addSort }).click();
      const second = page.getByRole("group", { name: text.sortField(2) });
      await second.getByLabel(text.field, { exact: true }).selectOption({ label: "Effort" });
      await second.getByLabel(text.direction).selectOption({ label: text.descending });

      await expect(shownKeys(page).first()).toHaveText("ATL-65");
      const table = page.getByRole("table");
      await expect(table).toHaveAttribute("aria-rowcount", "66");
      await page.getByLabel(text.chooseItem).check();

      // Somebody adds one that belongs at the start, which must not push another into what loads later.
      const added = { listId, title: "Export the contacts", customFields: { effort: "8" } };
      await createWorkItem(request, workspace, owner, added);
      expect(await scrollThrough(page, shownKeys(page), "ATL-2")).toEqual(EQUAL_KEYS);
      await expect(page.getByLabel(text.chooseItem)).toBeChecked();
      await expect(page.getByText(text.oneChosen)).toBeVisible();

      const opened = page.locator("a[href*='item=ATL-12']");
      await opened.click();
      await expect(page).toHaveURL(/item=ATL-12/);
      await page.goBack();
      await expect(opened).toBeFocused();
      await expect(opened).toBeInViewport({ ratio: 1 });

      // A reload starts again, so that the new one has its place.
      await page.reload();
      await expect(table).toHaveAttribute("aria-rowcount", "67");
      const all = await scrollThrough(page, shownKeys(page), "ATL-2");
      expect(all).toEqual(["ATL-66", ...EQUAL_KEYS]);
    });

    test("shows a work item that somebody adds above what is loaded once, and every other one", async ({
      page,
      request,
    }) => {
      const { owner, workspace, listId } = await createEqualItems(request);
      const line = await watchLiveLine(page);
      await openWorkItems(page, owner, text, workspace.slug);
      await expectSubscribed(line);
      await page.goto(`/${workspace.slug}/work-items?sort=priority,-effort`);
      await expectSubscribed(line, 2);
      await expect(shownKeys(page).first()).toHaveText("ATL-65");
      const table = page.getByRole("table");
      await expect(table).toHaveAttribute("aria-rowcount", "66");

      const added = { listId, title: "Export the contacts", customFields: { effort: "8" } };
      await createWorkItem(request, workspace, owner, added);
      await expect(table).toHaveAttribute("aria-rowcount", "67");

      const all = await scrollThrough(page, shownKeys(page), "ATL-2");
      expect(all).toEqual(["ATL-66", ...EQUAL_KEYS]);
    });

    test("finds with one link what is due today for each of two people in their own time zone", async ({
      browser,
      request,
    }) => {
      // Clocks in these two are 25 hours apart, so today is never the same day there.
      const [early, late] = ["Pacific/Kiritimati", "Pacific/Niue"] as const;
      const owner = await createUser(request, ["user"]);
      const member = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await addMember(request, workspace, owner, member);
      const roles = await readRoles(request, workspace, owner);
      const memberRole = roles.filter(({ name }) => name === "Member");
      await assignRoles(request, workspace, owner, member, memberRole);
      await createWorkplace(request, workspace, owner, [], ({ members }) => {
        const own = { assignees: [members[owner.email] ?? ""] };
        const others = { assignees: [members[member.email] ?? ""] };
        return [
          { title: "Pay by card", ...own, dueDate: todayIn(early) },
          { title: "Sign in", ...others, dueDate: todayIn(late) },
          { title: "Sign out", ...others, dueDate: todayIn(early) },
          { title: "Search", ...own, dueDate: todayIn(late) },
        ];
      });

      const locale = text.locale;
      const ownerContext = await browser.newContext({ locale, timezoneId: early });
      const page = await ownerContext.newPage();
      await openWorkItems(page, owner, text, workspace.slug);
      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition }).click();
      await chooseValue(conditionAt(page, text, "1"), text, text.assignees, text.me);
      await page.getByRole("button", { name: text.addCondition }).click();
      const due = conditionAt(page, text, "2");
      await due.getByLabel(text.field, { exact: true }).selectOption({ label: text.dueDate });
      await due.getByRole("combobox", { name: text.value }).selectOption({ label: text.today });
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);
      const link = page.url();

      const memberContext = await browser.newContext({ locale, timezoneId: late });
      const other = await memberContext.newPage();
      await openWorkItems(other, member, text, workspace.slug);
      await other.goto(link);
      await expect(shownKeys(other)).toHaveText(["ATL-2"]);
      await ownerContext.close();
      await memberContext.close();
    });

    test("marks a condition about a deleted field and a missing value, and keeps the rest", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { projectId } = await createWorkplace(
        request,
        workspace,
        owner,
        [ENVIRONMENT],
        ({ statuses, priorities }) => [
          { title: "Pay by card", priorityId: priorities.Urgent },
          { title: "Sign in", priorityId: priorities.Low },
          { title: "Search", statusId: statuses.Waiting, priorityId: priorities.Urgent },
        ],
      );
      await openWorkItems(page, owner, text, workspace.slug);
      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition }).click();
      await chooseValue(conditionAt(page, text, "1"), text, text.status, "Pending");
      await page.getByRole("button", { name: text.addCondition }).click();
      const second = conditionAt(page, text, "2");
      await second.getByLabel(text.field, { exact: true }).selectOption({ label: "Environment" });
      await page.getByRole("button", { name: text.apply }).click();

      const values = second.getByRole("button", { name: text.chooseValues });
      await expect(values).toBeFocused();
      await expect(values).toHaveAccessibleDescription(text.missing);
      await expect(page.getByText(text.refused)).toBeVisible();
      await expect(conditionAt(page, text, "1").getByText(text.missing)).toHaveCount(0);
      await second.getByRole("checkbox", { name: "Staging" }).check();
      await expect(second.getByText(text.missing)).toHaveCount(0);
      await page.getByRole("button", { name: text.apply }).click();
      await expect(page.getByText(text.refused)).toHaveCount(0);
      await expect(shownKeys(page)).toHaveCount(0);

      await deleteCustomField(request, workspace, owner, projectId, "environment");
      await page.reload();
      const field = second.getByLabel(text.field, { exact: true });
      await expect(field).toHaveAccessibleDescription(text.gone);
      await expect(field.locator("option:checked")).toHaveText(/\(environment\)/);
      await expect(page.getByText(text.refused)).toBeVisible();
      await chooseValue(second, text, text.priority, "Urgent");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);

      await page.goto(`/${workspace.slug}/work-items?filter=%7B%22all%22`);
      await expect(page.getByText(text.unreadable)).toBeVisible();
      await expect(shownKeys(page)).toHaveText(["ATL-3", "ATL-2", "ATL-1"]);
    });

    test("marks and focuses a work item and a moment that are missing", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const kickoff = { key: "kickoff", name: "Kickoff", type: "date_time" } as const;
      await createWorkplace(request, workspace, owner, [kickoff], () => [{ title: "Sign in" }]);
      await openWorkItems(page, owner, text, workspace.slug);
      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition }).click();
      const condition = conditionAt(page, text, "1");
      const field = condition.getByLabel(text.field, { exact: true });
      const apply = page.getByRole("button", { name: text.apply });

      await field.selectOption("parent");
      await apply.click();
      const search = condition.getByRole("searchbox", { name: text.searchItems });
      await expect(search).toBeFocused();
      await expect(search).toHaveAttribute("aria-invalid", "true");
      await expect(search).toHaveAccessibleDescription(text.missing);
      await expect(condition.getByText(text.missing)).toHaveCount(1);

      await field.selectOption({ label: "Kickoff" });
      await condition.getByRole("combobox", { name: text.value }).selectOption("moment");
      await apply.click();
      const moment = condition.getByLabel(text.moment, { exact: true });
      await expect(moment).toBeFocused();
      await expect(moment).toHaveAttribute("aria-invalid", "true");
      await expect(moment).toHaveAccessibleDescription(new RegExp(text.missing));
      await expect(condition.getByText(text.missing)).toHaveCount(1);
      await moment.fill("2026-01-05T09:00");
      await apply.click();
      await expect(page.getByText(text.refused)).toHaveCount(0);
      await expect(shownKeys(page)).toHaveCount(0);
    });

    test("offers an input for a value that a link leaves out", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(request, workspace, owner, [], () => [
        { title: "Sign in" },
        { title: "Search" },
      ]);
      await openWorkItems(page, owner, text, workspace.slug);
      const condition = { field: "title", operator: "contains", operands: [] };
      const filter = JSON.stringify({ all: [{ condition }] });
      await page.goto(`/${workspace.slug}/work-items?${new URLSearchParams({ filter })}`);

      const value = conditionAt(page, text, "1").getByLabel(text.value, { exact: true });
      await expect(value).toHaveAttribute("aria-invalid", "true");
      await expect(value).toHaveAccessibleDescription(text.missing);
      await value.fill("Sign");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);
    });

    test("says what is wrong with a whole filter, and marks no condition for it", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(request, workspace, owner, [], () => [{ title: "Sign in" }]);
      await openWorkItems(page, owner, text, workspace.slug);
      const condition = { field: "due_date", operator: "is_empty" };
      const large = JSON.stringify({ all: Array.from({ length: 101 }, () => ({ condition })) });
      await page.goto(`/${workspace.slug}/work-items?${new URLSearchParams({ filter: large })}`);

      const panel = page.getByRole("group", { name: text.filter, exact: true });
      const marked = panel.locator("[aria-invalid='true']");
      await expect(marked).toHaveCount(1);
      await expect(marked).toHaveAccessibleName(text.match);
      await expect(marked).toHaveAccessibleDescription(text.tooLarge);
      await expect(page.getByText(text.refused)).toBeVisible();
      await page.getByRole("button", { name: text.remove("101") }).click();
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);

      await page.goto(`/${workspace.slug}/work-items?filter=%7B%22all%22%3A%5B%5D%7D`);
      await expect(marked).toHaveCount(1);
      await expect(marked).toHaveAccessibleDescription(text.noConditions);
      await expect(page.getByText(text.tooLarge)).toHaveCount(0);
      await page.getByRole("button", { name: text.clear }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);
      await expect(page).toHaveURL(/work-items$/);
    });

    test("marks a refused sort field in the address, and sorts by another one", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(request, workspace, owner, [], ({ priorities }) => [
        { title: "Pay by card", priorityId: priorities.Low, dueDate: "2026-01-06" },
        { title: "Sign in", priorityId: priorities.Low, dueDate: "2026-01-05" },
        { title: "Search", priorityId: priorities.Urgent, dueDate: "2026-01-07" },
      ]);
      await openWorkItems(page, owner, text, workspace.slug);
      await page.goto(`/${workspace.slug}/work-items?sort=priority,description`);

      await expect(page.getByText(text.refused)).toBeVisible();
      const first = page.getByRole("group", { name: text.sortField(1) });
      const second = page.getByRole("group", { name: text.sortField(2) });
      const refused = second.getByLabel(text.field, { exact: true });
      await expect(refused).toHaveAttribute("aria-invalid", "true");
      await expect(refused).toHaveAccessibleDescription(text.unsortable);
      await expect(first.getByText(text.unsortable)).toHaveCount(0);

      await refused.selectOption({ label: text.dueDate });
      await expect(shownKeys(page)).toHaveText(["ATL-3", "ATL-2", "ATL-1"]);
      await expect(page.getByText(text.unsortable)).toHaveCount(0);
      await expect(page).toHaveURL(/sort=priority,due_date$/);
    });

    test("filters the work items of one project and of one list", async ({ page, request }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      const { projectId, listId, priorities } = await createWorkplace(
        request,
        workspace,
        owner,
        [],
        (choices) => [
          { title: "Pay by card", priorityId: choices.priorities.Urgent },
          { title: "Sign in", priorityId: choices.priorities.Low },
        ],
      );
      const otherListId = await createList(request, workspace, owner, projectId, "Research");
      const other = { listId: otherListId, title: "Search", priorityId: priorities.Urgent };
      await createWorkItem(request, workspace, owner, other);
      await openWorkItems(page, owner, text, workspace.slug);

      await page.goto(`/${workspace.slug}/projects/ATL/work-items`);
      await expect(shownKeys(page)).toHaveText(["ATL-3", "ATL-2", "ATL-1"]);
      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition }).click();
      await chooseValue(conditionAt(page, text, "1"), text, text.priority, "Urgent");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-3", "ATL-1"]);

      await page.goto(`/${workspace.slug}/lists/${listId}`);
      await expect(shownKeys(page)).toHaveText(["ATL-2", "ATL-1"]);
      await page.getByRole("button", { name: text.filter, exact: true }).click();
      await page.getByRole("button", { name: text.addCondition }).click();
      await chooseValue(conditionAt(page, text, "1"), text, text.priority, "Urgent");
      await page.getByRole("button", { name: text.apply }).click();
      await expect(shownKeys(page)).toHaveText(["ATL-1"]);
    });

    test("builds, changes and removes conditions with the keyboard alone", async ({
      page,
      request,
    }) => {
      const owner = await createUser(request, ["user"]);
      const workspace = await createWorkspace(request, owner);
      await createWorkplace(request, workspace, owner, [], ({ priorities }) => [
        { title: "Pay by card", priorityId: priorities.Urgent },
        { title: "Sign in", priorityId: priorities.Low },
      ]);
      await openWorkItems(page, owner, text, workspace.slug);
      await expect(shownKeys(page)).toHaveText(["ATL-2", "ATL-1"]);

      const { keyboard } = page;
      await tabTo(page, page.getByRole("button", { name: text.filter, exact: true }));
      await keyboard.press("Enter");
      const add = page.getByRole("button", { name: text.addCondition, exact: true });
      await tabTo(page, add);
      await keyboard.press("Enter");
      const first = conditionAt(page, text, "1");
      await expect(first.getByLabel(text.field, { exact: true })).toBeFocused();
      await keyboard.type(text.priority);
      await tabTo(page, first.getByRole("checkbox", { name: "Low" }));
      await keyboard.press("Space");
      const apply = page.getByRole("button", { name: text.apply });
      await tabTo(page, apply);
      await keyboard.press("Enter");
      await expect(shownKeys(page)).toHaveText(["ATL-2"]);

      await keyboard.press("Shift+Tab");
      await expect(page.getByRole("button", { name: text.addGroup, exact: true })).toBeFocused();
      await keyboard.press("Enter");
      const nested = conditionAt(page, text, "2.1");
      await expect(nested.getByLabel(text.field, { exact: true })).toBeFocused();
      await tabTo(page, nested.getByRole("button", { name: text.remove("2.1") }));
      // The group goes with its last condition, and the focus to what is left.
      await keyboard.press("Enter");
      await expect(page.getByRole("group", { name: text.group, exact: true })).toHaveCount(0);
      await expect(first.getByLabel(text.field, { exact: true })).toBeFocused();
      await tabTo(page, first.getByRole("button", { name: text.remove("1") }));
      await keyboard.press("Enter");
      await expect(add).toBeFocused();
      await tabTo(page, apply);
      await keyboard.press("Enter");
      await expect(shownKeys(page)).toHaveText(["ATL-2", "ATL-1"]);
      await expect(page).toHaveURL(/work-items$/);
    });

    test.describe("by touch on a phone", () => {
      test.use({ hasTouch: true, viewport: { width: 390, height: 844 } });

      test("builds a filter with controls that are large enough for a finger", async ({
        page,
        request,
      }) => {
        const owner = await createUser(request, ["user"]);
        const workspace = await createWorkspace(request, owner);
        await createWorkplace(request, workspace, owner, [], ({ priorities }) => [
          { title: "Pay by card", priorityId: priorities.Urgent, dueDate: "2026-01-05" },
          { title: "Sign in", priorityId: priorities.Urgent },
        ]);
        await openWorkItems(page, owner, text, workspace.slug);
        await page.getByRole("button", { name: text.filter, exact: true }).tap();
        await page.getByRole("button", { name: text.addGroup, exact: true }).tap();
        const condition = conditionAt(page, text, "1.1");
        await condition
          .getByLabel(text.field, { exact: true })
          .selectOption({ label: text.dueDate });
        await condition.getByLabel(text.comparison).selectOption("before");
        const panel = page.getByRole("group", { name: text.filter, exact: true });
        const controls = panel.locator("button:visible, select:visible, input:visible");
        const heights = await controls.evaluateAll((all) =>
          all.map((control) => control.getBoundingClientRect().height),
        );
        expect(Math.min(...heights)).toBeGreaterThanOrEqual(44);
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(390);
        await page.getByRole("button", { name: text.apply }).tap();
        await expect(shownKeys(page)).toHaveText(["ATL-1"]);
        await expect(page.getByRole("button", { name: text.oneCondition })).toBeVisible();
      });
    });
  });
}

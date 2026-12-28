import { expect, test } from "@playwright/test";
import type { APIRequestContext, Browser, Locator, Page } from "@playwright/test";

import { createUser, replaceRoles, revokeSessions } from "./support/accounts";
import type { Account } from "./support/accounts";
import {
  ENGLISH,
  expectAdministratorDashboard,
  openUserMenu,
  selectIdentity,
} from "./support/dashboards";
import { blockLiveLine, expectSubscribed, watchLiveLine } from "./support/liveUpdates";
import type { LiveLine } from "./support/liveUpdates";
import { changeView, createView, viewTabs } from "./support/savedViews";
import { expectSignedOut, readCache } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import {
  changeWorkItem,
  createManyWorkItems,
  createWorkItem,
  createWorkplace,
  scrollThrough,
} from "./support/workItems";
import { addMemberWith, changeRole } from "./support/workspaceRoles";
import { addMember, createWorkspace, removeMember } from "./support/workspaces";

const LANGUAGES = [
  {
    locale: "en-US",
    password: "Password",
    signIn: "Sign in",
    total: (count: number) => `${count} work item${count === 1 ? "" : "s"}`,
    lost: "You might not see the latest changes by others. Reconnecting.",
    close: "Close",
    gone: "ATL-1 is no longer available to you.",
    empty: "No work items yet.",
    itemUnavailable: "This work item is not available",
    title: "Title",
    createIn: "Add work item in Pending",
  },
  {
    locale: "id-ID",
    password: "Kata sandi",
    signIn: "Masuk",
    total: (count: number) => `${count} item kerja`,
    lost: "Perubahan terbaru dari orang lain mungkin belum terlihat. Menghubungkan kembali.",
    close: "Tutup",
    gone: "ATL-1 tidak lagi tersedia untuk Anda.",
    empty: "Belum ada item kerja.",
    itemUnavailable: "Item kerja ini tidak tersedia",
    title: "Judul",
    createIn: "Tambah item kerja di Pending",
  },
] as const;
type Text = (typeof LANGUAGES)[number];
const [TEXT] = LANGUAGES;

type Workspace = Awaited<ReturnType<typeof createWorkspace>>;

/** The rows or cards of the page, by their titles from top to bottom. */
function shownTitles(page: Page): Locator {
  return page.getByRole("main").locator("[data-item-id]");
}

function rowOf(page: Page, title: string): Locator {
  return page.getByRole("main").getByRole("row").filter({ hasText: title });
}

/** Counts the queries of the page from now on. */
function countQueries(page: Page): () => number {
  let count = 0;
  page.on("request", (sent) => {
    if (sent.method() === "POST" && sent.url().endsWith("/work-item-query")) count += 1;
  });
  return () => count;
}

/** Signs the user in and opens the page, in a browser of their own, once changes arrive there. */
async function openAs(
  browser: Browser,
  user: Account,
  path: string,
  text: Text = TEXT,
): Promise<{ page: Page; line: LiveLine }> {
  const context = await browser.newContext({ locale: text.locale });
  const page = await context.newPage();
  const line = await watchLiveLine(page);
  await page.goto("/login");
  await submitSignInForm(page, user, text);
  await expect(page).toHaveURL("/");
  await page.goto(path);
  await expectSubscribed(line);
  return { page, line };
}

/** The workspace of an owner with these work items in one list, ATL-1 first, and a member who may see them. */
async function createSharedList(
  request: APIRequestContext,
  titles: readonly string[],
): Promise<{
  owner: Account;
  member: Account;
  workspace: Workspace;
  listId: string;
  role: string;
  statuses: Record<string, string>;
  memberId: string;
}> {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await addMemberWith(request, workspace, owner, member, [
    "work_item.view",
    "work_item.view_field",
    "work_item.edit_field",
  ]);
  const { listId, statuses, members } = await createWorkplace(request, workspace, owner, [], () =>
    titles.map((title) => ({ title })),
  );
  const memberId = members[member.email] ?? "no member";
  return { owner, member, workspace, listId, role: role.name, statuses, memberId };
}

/** The ID of the work item with that title, as the page has it. */
async function readItemId(page: Page, title: string): Promise<string> {
  const id = await shownTitles(page).filter({ hasText: title }).getAttribute("data-item-id");
  return id ?? "no work item";
}

test("shows changes of somebody else in the rows and the count without a reload", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, [
    "Sign in fails",
    "Export is slow",
  ]);
  const path = `/${workspace.slug}/lists/${listId}?search=fails`;
  const { page: first } = await openAs(browser, owner, path);
  const { page: second } = await openAs(browser, member, path);
  await expect(shownTitles(second)).toHaveText(["Sign in fails"]);

  await changeWorkItem(request, workspace, owner, "ATL-2", { title: "Export fails" });
  for (const page of [first, second]) {
    await expect(shownTitles(page)).toHaveText(["Export fails", "Sign in fails"]);
    await expect(page.getByText("2 work items", { exact: true })).toBeVisible();
  }

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in works" });
  for (const page of [first, second]) {
    await expect(shownTitles(page)).toHaveText(["Export fails"]);
    await expect(page.getByText("1 work item", { exact: true })).toBeVisible();
  }
});

test("shows a change of somebody else in the cells of the Spreadsheet", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Sign in fails"]);
  const path = `/${workspace.slug}/lists/${listId}?view=spreadsheet`;
  const { page } = await openAs(browser, member, path);
  await expect(shownTitles(page)).toHaveText(["Sign in fails"]);

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });

  await expect(shownTitles(page)).toHaveText(["Sign in is slow"]);
});

test("moves a card on the Board of a saved tab, and follows a change of that tab", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId, statuses } = await createSharedList(request, [
    "Sign in fails",
    "Export is slow",
  ]);
  const view = await createView(request, workspace, owner, {
    listId,
    name: "Delivery",
    visibility: "shared",
    layout: "board",
    definition: { query: "", archived: false, sorts: [], groupBy: "status" },
  });
  const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}`;
  const { page } = await openAs(browser, member, path);
  const column = (name: string) =>
    page.getByRole("main").getByRole("region", { name }).locator("[data-item-id]");
  await expect(column("Pending")).toHaveText(["Export is slow", "Sign in fails"]);

  await createWorkItem(request, workspace, owner, {
    listId,
    title: "Help is empty",
    statusId: statuses["Waiting"],
  });
  await expect(column("Waiting")).toHaveText(["Help is empty"]);
  await expect(column("Pending")).toHaveText(["Export is slow", "Sign in fails"]);

  await changeView(request, workspace, owner, view.id, { name: "Shipping" });
  await expect(viewTabs(page)).toContainText(["All", "Shipping"]);
});

for (const text of LANGUAGES) {
  test(`recovers every change after an interruption, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { owner, member, workspace, listId } = await createSharedList(request, [
      "Sign in fails",
      "Export is slow",
    ]);
    const path = `/${workspace.slug}/lists/${listId}`;
    const { page, line } = await openAs(browser, member, path, text);
    await expect(page.getByText(text.total(2), { exact: true })).toBeVisible();
    const notice = page.getByRole("status").filter({ hasText: text.lost });
    await expect(notice).toHaveCount(0);

    await page.context().setOffline(true);
    await expect(notice).toHaveCount(1);
    await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in hangs" });
    await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
    await createWorkItem(request, workspace, owner, { listId, title: "Help is empty" });
    await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in fails"]);
    await page.context().setOffline(false);

    await expectSubscribed(line, 2);
    await expect(shownTitles(page)).toHaveText([
      "Help is empty",
      "Export is slow",
      "Sign in is slow",
    ]);
    await expect(page.getByText(text.total(3), { exact: true })).toBeVisible();
    await expect(notice).toHaveCount(0);
  });

  test(`says what is gone when somebody takes it away, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { owner, member, workspace, role, memberId } = await createSharedList(request, [
      "Secret plan",
      "Export is slow",
    ]);
    const path = `/${workspace.slug}/work-items?item=ATL-1`;
    const { page, line } = await openAs(browser, member, path, text);
    const panel = page.getByRole("region", { name: /ATL-1/ });
    await expect(panel.getByRole("heading", { level: 1 }).first()).toContainText("Secret plan");
    const id = await readItemId(page, "Secret plan");

    // The grant goes for everything, so nothing may stay, neither in the list nor in the open panel.
    await changeRole(request, workspace, owner, role, { permissions: [] });
    await expect(page.getByRole("heading", { name: text.itemUnavailable })).toBeVisible();
    await expect(page.getByText("Secret plan")).toHaveCount(0);
    await expect(page.getByRole("status").filter({ hasText: text.empty })).toBeVisible();

    await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Secret date" });
    line.deliver({ type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] });
    // What arrives after it is for the member, so the page has dealt with it by then.
    await changeRole(request, workspace, owner, role, {
      permissions: [{ permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" }],
    });
    await changeWorkItem(request, workspace, owner, "ATL-2", { assignees: [memberId] });
    await expect(shownTitles(page)).toHaveText(["Export is slow"]);
    await expect(page.getByText(/Secret/)).toHaveCount(0);
    expect(await readCache(page)).not.toContain("Secret");
  });
}

test("takes away the row that the user is at when an assignment ends", async ({
  browser,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  await addMemberWith(request, workspace, owner, member, [
    { permission: "work_item.view", condition: "ASSIGNED_TO_ME", target: "" },
  ]);
  await createWorkplace(request, workspace, owner, [], ({ members }) => [
    { title: "Secret plan", assignees: [members[member.email] ?? ""] },
    { title: "Export is slow", assignees: [members[member.email] ?? ""] },
  ]);
  const { page, line } = await openAs(browser, member, `/${workspace.slug}/work-items`);
  await expect(shownTitles(page)).toHaveText(["Export is slow", "Secret plan"]);
  const id = await readItemId(page, "Secret plan");
  await shownTitles(page).filter({ hasText: "Secret plan" }).focus();

  await changeWorkItem(request, workspace, owner, "ATL-1", { assignees: [] });
  await expect(shownTitles(page)).toHaveText(["Export is slow"]);
  await expect(page.getByText("1 work item", { exact: true })).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: TEXT.gone })).toBeVisible();
  await expect(shownTitles(page)).toBeFocused();

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Secret date" });
  line.deliver({ type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] });
  await changeWorkItem(request, workspace, owner, "ATL-2", { title: "Export is fast" });
  await expect(shownTitles(page)).toHaveText(["Export is fast"]);
  await expect(page.getByText(/Secret/)).toHaveCount(0);
  expect(await readCache(page)).not.toContain("Secret");
});

test("takes away the values of a focused row when the grant for it ends", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, role } = await createSharedList(request, [
    "Secret plan",
    "Export is slow",
  ]);
  const { page } = await openAs(browser, member, `/${workspace.slug}/work-items`);
  await shownTitles(page).filter({ hasText: "Secret plan" }).focus();

  await changeRole(request, workspace, owner, role, { permissions: [] });

  await expect(page.getByRole("status").filter({ hasText: TEXT.gone })).toBeVisible();
  await expect(page.getByRole("status").filter({ hasText: TEXT.empty })).toBeVisible();
  await expect(page.getByText("Secret plan")).toHaveCount(0);
  expect(await readCache(page)).not.toContain("Secret");
});

test("shows one row with the present value however often and late messages arrive", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, [
    "Sign in fails",
    "Export is slow",
  ]);
  const path = `/${workspace.slug}/lists/${listId}`;
  const { page, line } = await openAs(browser, member, path);
  await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in fails"]);
  const id = await readItemId(page, "Sign in fails");
  const queries = countQueries(page);

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
  await expect(rowOf(page, "Sign in is slow")).toHaveCount(1);
  const message = { type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] };
  for (let time = 0; time < 20; time++) line.deliver(message);
  // It says what was true for a moment, before the work item came back.
  line.deliver({ ...message, changed: [], removed: [id] });

  await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in is slow"]);
  await expect(page.getByText("2 work items", { exact: true })).toBeVisible();
  await changeWorkItem(request, workspace, owner, "ATL-2", { title: "Export is fast" });
  await expect(shownTitles(page)).toHaveText(["Export is fast", "Sign in is slow"]);
  // One for each of the two changes, and up to two for all of the messages between them.
  expect(queries()).toBeLessThanOrEqual(4);
});

test("takes everything away when the membership ends, until the user is invited again", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Secret plan"]);
  const path = `/${workspace.slug}/lists/${listId}`;
  const { page, line } = await openAs(browser, member, `${path}?item=ATL-1`);
  await expect(shownTitles(page)).toHaveText(["Secret plan"]);
  const id = await readItemId(page, "Secret plan");

  await removeMember(request, workspace, owner, member);
  await expect(
    page.getByRole("heading", { name: "This workspace is not available" }),
  ).toBeVisible();
  await expect(page.getByText("Secret plan")).toHaveCount(0);

  // The page closes the connection some seconds after it stopped listening, so these arrive before that.
  line.deliver({ type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] });
  line.deliver({ type: "refresh", workspaceId: workspace.id });
  await expect.poll(line.countOpen).toBe(0);
  await expect(page.getByText(/Secret/)).toHaveCount(0);
  expect(await readCache(page)).not.toContain("Secret");

  await addMember(request, workspace, owner, member);
  await page.goto(`/${workspace.slug}/work-items`);
  await expect(page.getByText(TEXT.empty)).toBeVisible();
  await expect.poll(line.countOpen).toBe(1);
  await expect(page.getByRole("heading", { name: "This workspace is not available" })).toHaveCount(
    0,
  );
});

test("ends with the identity, and brings nothing of it into the other one", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Secret plan"]);
  await replaceRoles(request, member, ["user", "admin"]);
  const context = await browser.newContext();
  const page = await context.newPage();
  const line = await watchLiveLine(page);
  await page.goto(`/${workspace.slug}/lists/${listId}`);
  await submitSignInForm(page, member);
  await selectIdentity(page, "Staff");
  await expect(shownTitles(page)).toHaveText(["Secret plan"]);
  await expectSubscribed(line);
  const id = await readItemId(page, "Secret plan");
  const change = { type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] };
  // Before the switch, a message that comes this way makes the page read.
  const reading = page.waitForRequest("**/work-item-query");
  await line.deliverLate(change);
  await reading;

  await openUserMenu(page);
  await page.getByRole("button", { name: ENGLISH.switchToAdministrator }).click();
  await expectAdministratorDashboard(page);
  await expect.poll(line.countOpen).toBe(0);

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Secret date" });
  const asked: string[] = [];
  page.on("request", (sent) => {
    if (sent.url().includes(workspace.id)) asked.push(sent.url());
  });
  await line.deliverLate({ type: "subscribed", workspaceId: workspace.id });
  await line.deliverLate(change);
  await line.deliverLate({ type: "refresh", workspaceId: workspace.id });
  // Timers of the page end in their order, so one that waits to read, for 150 ms, has ended by then.
  await page.evaluate(() => new Promise((resolve) => setTimeout(resolve, 200)));
  await page.getByRole("link", { name: "Invitations" }).first().click();
  await expect(page.getByRole("heading", { name: "Invitations", level: 1 })).toBeVisible();
  await expect(page.getByText(/Secret/)).toHaveCount(0);
  expect(await readCache(page)).not.toContain("Secret");
  expect(asked).toEqual([]);
  expect(line.countOpen()).toBe(0);
});

test("signs out at once when the session is revoked elsewhere", async ({ browser, request }) => {
  const { member, workspace, listId } = await createSharedList(request, ["Secret plan"]);
  const { page, line } = await openAs(browser, member, `/${workspace.slug}/lists/${listId}`);
  await expect(shownTitles(page)).toHaveText(["Secret plan"]);

  await revokeSessions(request, member);

  await expectSignedOut(page);
  await expect(page.getByText("Secret plan")).toHaveCount(0);
  await expect.poll(line.countOpen).toBe(0);
});

test("keeps the access token out of every address and uses one connection for the tab", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Sign in fails"]);
  const { page, line } = await openAs(
    browser,
    member,
    `/${workspace.slug}/lists/${listId}?item=ATL-1`,
  );
  const addresses: string[] = [];
  const tokens = new Set<string>();
  page.on("request", (sent) => {
    addresses.push(sent.url());
    const { authorization } = sent.headers();
    if (authorization) tokens.add(authorization.replace("Bearer ", ""));
  });
  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
  await expect(shownTitles(page)).toHaveText(["Sign in is slow"]);
  await expect(
    page.getByRole("region", { name: /ATL-1/ }).getByRole("heading", { level: 1 }).first(),
  ).toContainText("Sign in is slow");

  expect(tokens.size).toBeGreaterThan(0);
  const everyAddress = [...addresses, ...line.addresses].join(" ");
  for (const token of tokens) expect(everyAddress).not.toContain(token);
  expect(line.addresses.map((address) => new URL(address).search)).toEqual([""]);
  expect(line.countOpen()).toBe(1);
  expect(line.sent.map((text) => JSON.parse(text).type)).toEqual(["authenticate", "subscribe"]);

  await page.getByRole("link", { name: "Web application" }).first().click();
  await expect(page.getByRole("heading", { name: "Staff dashboard" })).toBeVisible();
  await expect.poll(line.countOpen).toBe(0);
});

test("keeps what the user is typing, and where, while others change the work item", async ({
  browser,
  request,
}) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Sign in fails"]);
  const { page } = await openAs(browser, member, `/${workspace.slug}/lists/${listId}?item=ATL-1`);
  const panel = page.getByRole("region", { name: /ATL-1/ });
  const title = panel.getByRole("textbox", { name: "Title" });
  await title.fill("Sign in fails on phones");

  await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2027-03-05" });
  await expect(panel.locator("[name=dueDate]")).toHaveValue("2027-03-05");
  await expect(title).toHaveValue("Sign in fails on phones");
  await expect(title).toBeFocused();

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
  await expect(panel.getByText("Saved now: Sign in is slow")).toBeVisible();
  await expect(title).toHaveValue("Sign in fails on phones");
  await expect(title).toBeFocused();
});

/**
 * Searches and waits for the answer, after which the page has nothing left to read. Before that, on a slow server,
 * it reads its first answer once more, because that was asked for before its connection began.
 */
async function searchFor(page: Page, text: Text, words: string, total: number): Promise<void> {
  const search = page.getByRole("main").getByRole("searchbox");
  await search.fill(words);
  await search.press("Enter");
  await expect(page.getByText(text.total(total), { exact: true }).first()).toBeAttached();
}

for (const text of LANGUAGES) {
  test(`reads a change of the user's own once, in ${text.locale}`, async ({ browser, request }) => {
    const { owner, member, workspace, listId } = await createSharedList(request, [
      "Sign in is slow",
      "Export is slow",
      "Help is empty",
    ]);
    const { page } = await openAs(
      browser,
      member,
      `/${workspace.slug}/lists/${listId}?item=ATL-1`,
      text,
    );
    await searchFor(page, text, "slow", 2);
    const title = page
      .getByRole("region", { name: /ATL-1/ })
      .getByRole("textbox", { name: text.title });
    await title.fill("Sign in is too slow");
    const queries = countQueries(page);

    await title.blur();
    await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in is too slow"]);
    await expect.poll(queries).toBe(1);
    // A second request for it would come before the one for a later change.
    await changeWorkItem(request, workspace, owner, "ATL-2", { title: "Export is too slow" });
    await expect(shownTitles(page)).toHaveText(["Export is too slow", "Sign in is too slow"]);
    expect(queries()).toBe(2);
  });

  test(`reads a creation of the user's own once when its message comes late, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { owner, workspace, listId } = await createSharedList(request, [
      "Sign in is slow",
      "Help is empty",
    ]);
    const path = `/${workspace.slug}/lists/${listId}?view=board`;
    const { page, line } = await openAs(browser, owner, path, text);
    await searchFor(page, text, "slow", 1);
    line.delayBy(1000);
    const queries = countQueries(page);

    await page.getByRole("button", { name: text.createIn }).click();
    await page.getByRole("textbox", { name: text.createIn }).fill("Export is slow");
    await page.keyboard.press("Enter");

    await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in is slow"]);
    // A second request for it would come before the one for a later change.
    await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is too slow" });
    await expect(shownTitles(page)).toHaveText(["Export is slow", "Sign in is too slow"]);
    expect(queries()).toBe(2);
  });

  test(`follows changes in a long list with few requests, and leaves the scroll position, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { owner, member, workspace, listId } = await createSharedList(request, [
      "Import 000",
      "Sign in fails",
    ]);
    const titles = Array.from(
      { length: 250 },
      (_, at) => `Import ${String(at + 1).padStart(3, "0")}`,
    );
    await createManyWorkItems(
      request,
      workspace,
      owner,
      titles.map((title) => ({ listId, title })),
    );
    const { page } = await openAs(
      browser,
      member,
      `/${workspace.slug}/lists/${listId}?sort=title`,
      text,
    );
    await searchFor(page, text, "Import", 251);
    await scrollThrough(page, shownTitles(page), "Import 250");
    await page.evaluate(() => window.scrollTo(0, 5000));
    const watched = shownTitles(page).filter({ hasText: "Import 140" });
    await expect(watched).toBeVisible();
    const place = await watched.boundingBox();
    const queries = countQueries(page);

    // ATL-1 stays the first one.
    await changeWorkItem(request, workspace, owner, "ATL-1", { dueDate: "2027-03-05" });
    await expect.poll(queries).toBe(1);

    await createWorkItem(request, workspace, owner, { listId, title: "Import 000 again" });
    await expect(page.getByText(text.total(252), { exact: true })).toHaveCount(1);
    expect(queries()).toBe(3);
    await expect(page.getByRole("table")).toHaveAttribute("aria-rowcount", "253");

    await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Export 000" });
    await expect(page.getByText(text.total(251), { exact: true })).toHaveCount(1);
    expect(queries()).toBeLessThanOrEqual(5);
    await expect(page.getByRole("table")).toHaveAttribute("aria-rowcount", "252");
    expect(await watched.boundingBox()).toEqual(place);
  });
}

test("connects again after the API refuses the token or stops", async ({ browser, request }) => {
  const { owner, member, workspace, listId } = await createSharedList(request, ["Sign in fails"]);
  const { page, line } = await openAs(browser, member, `/${workspace.slug}/lists/${listId}`);
  let refreshes = 0;
  page.on("request", (sent) => {
    if (sent.url().endsWith("/auth/refresh")) refreshes += 1;
  });

  await line.close(4401);
  await expectSubscribed(line, 2);
  expect(refreshes).toBe(1);
  await line.close(4503);
  await expectSubscribed(line, 3);
  expect(refreshes).toBe(1);

  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "Sign in is slow" });
  await expect(shownTitles(page)).toHaveText(["Sign in is slow"]);
});

test("returns the focus to where the user was when they close the notice", async ({
  page,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const { listId } = await createWorkplace(request, workspace, owner, [], () => [
    { title: "Pay by card" },
  ]);
  await blockLiveLine(page);
  await page.goto(`/${workspace.slug}/lists/${listId}`);
  await submitSignInForm(page, owner, TEXT);
  const link = shownTitles(page).filter({ hasText: "Pay by card" });
  const notice = page.getByRole("status").filter({ hasText: TEXT.lost });
  await expect(link).toBeVisible();
  await expect(notice).toBeVisible();
  await link.focus();
  await notice.getByRole("button", { name: TEXT.close }).focus();
  await page.keyboard.press("Enter");
  await expect(notice).toHaveCount(0);
  await expect(link).toBeFocused();
});

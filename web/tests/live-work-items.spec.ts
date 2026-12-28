import { expect, test } from "@playwright/test";
import type { APIRequestContext, Browser, Locator, Page } from "@playwright/test";

import type { components } from "../app/generated/api";
import { asUser, createUser } from "./support/accounts";
import type { Account } from "./support/accounts";
import { cardsIn, dragCard, openLive } from "./support/boards";
import { apiUrl } from "./support/environment";
import { expectSubscribed, watchLiveLine } from "./support/liveUpdates";
import { linkWorkItems } from "./support/relationships";
import { createView } from "./support/savedViews";
import { leaveTab, returnToTab } from "./support/session";
import {
  allowTransition,
  changeWorkItem,
  createManyWorkItems,
  createWorkItem,
  createWorkplace,
  deleteCustomField,
  readWorkItem,
  requireField,
  scrollThrough,
} from "./support/workItems";
import { addMemberWith } from "./support/workspaceRoles";
import { createWorkspace } from "./support/workspaces";

// What stays on an open page, what goes and how often it asks when others change things. The first cases of
// live updates are in live-updates.spec.ts.

type Schemas = components["schemas"];
type Workspace = Schemas["v1WorkspaceView"];

const ENGLISH = { locale: "en-US", password: "Password", signIn: "Sign in" };
const QUERY = "**/work-item-query";
const EVERYTHING = ["work_item.view", "work_item.view_field", "work_item.edit_field"] as const;
const ONLY_OWN = EVERYTHING.map(
  (permission) => ({ permission, condition: "ASSIGNED_TO_ME", target: "" }) as const,
);
const THROTTLED = {
  status: 429,
  json: { errorCode: "RATE_LIMITED", message: "Too many requests", details: [] },
};

function shownTitles(page: Page): Locator {
  return page.getByRole("main").locator("[data-item-id]");
}

/** The bar of a work item in a Gantt or Timeline. */
function barOf(page: Page, title: string): Locator {
  return page.getByRole("main").getByRole("link", { name: new RegExp(`^ATL-\\d+: ${title}, `) });
}

/** Counts the requests to the API from now on, those to `path` alone or all. */
function countRequests(page: Page, path = ""): () => number {
  let count = 0;
  page.on("request", (sent) => {
    if (sent.url().startsWith(`${apiUrl}/`) && sent.url().endsWith(path)) count += 1;
  });
  return () => count;
}

interface Team {
  owner: Account;
  member: Account;
  workspace: Workspace;
  role: string;
  listId: string;
  projectId: string;
  statuses: Record<string, string>;
  priorities: Record<string, string>;
}

/** ATL-1, "Secret plan", and ATL-2, "Export is slow", which alone is assigned to the member. */
async function createTeam(
  request: APIRequestContext,
  dates: { startDate?: string; dueDate?: string } = {},
): Promise<Team> {
  const owner = await createUser(request, ["user"]);
  const member = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const role = await addMemberWith(request, workspace, owner, member, [...EVERYTHING]);
  const workplace = await createWorkplace(
    request,
    workspace,
    owner,
    [],
    ({ members, priorities }) => [
      { title: "Secret plan", priorityId: priorities["Medium"], ...dates },
      {
        title: "Export is slow",
        priorityId: priorities["Medium"],
        assignees: [members[member.email] ?? ""],
        ...dates,
      },
    ],
  );
  return { owner, member, workspace, role: role.name, ...workplace };
}

/** Leaves the member only what is assigned to them. */
async function narrowRole(
  request: APIRequestContext,
  { workspace, owner, member, role }: Team,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/roles`;
    const { items }: Schemas["v1ListWorkspaceRolesResponse"] = await (
      await request.get(`${url}?limit=100`, { headers })
    ).json();
    const held = items.find(({ name }) => name === role);
    const data = { updatedAt: held?.updatedAt, grants: ONLY_OWN };
    const change = await request.patch(`${url}/${held?.id}`, { headers, data });
    expect(change.status(), member.email).toBe(200);
  });
}

/** Gives the member only what is assigned to them, both work items for now. */
async function assignBoth(request: APIRequestContext, team: Team): Promise<void> {
  const { workspace, owner } = team;
  await narrowRole(request, team);
  const { assignees = [] } = await readWorkItem(request, workspace, owner, "ATL-2");
  const change = { assignees: assignees.map(({ id }) => id) };
  await changeWorkItem(request, workspace, owner, "ATL-1", change);
}

async function openTeam(
  browser: Browser,
  team: Team,
  search = "",
  options: Parameters<typeof openLive>[4] = {},
): Promise<Awaited<ReturnType<typeof openLive>>> {
  // Whoever may view only what is assigned to them does not reach the list.
  const path = `/${team.workspace.slug}/work-items${search}`;
  return openLive(browser, team.member, path, ENGLISH, options);
}

async function renamePriority(
  request: APIRequestContext,
  { workspace, owner }: Team,
  from: string,
  name: string,
): Promise<void> {
  await asUser(request, owner, async (headers) => {
    const url = `${apiUrl}/api/v1/workspaces/${workspace.id}/work-item-priorities`;
    const all: Schemas["v1WorkItemPriorityView"][] = await (
      await request.get(url, { headers })
    ).json();
    const priority = all.find((each) => each.name === from);
    const data = { name, updatedAt: priority?.updatedAt };
    const change = await request.patch(`${url}/${priority?.id}`, { headers, data });
    expect(change.status()).toBe(200);
  });
}

test("takes a chosen work item out of the bulk edit once the user may not view it any more", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { page } = await openTeam(browser, team);
  for (const item of ["ATL-1: Secret plan", "ATL-2: Export is slow"]) {
    await page.getByRole("checkbox", { name: `Choose ${item}` }).click();
  }
  // Both stay chosen although neither matches.
  await page.getByRole("main").getByRole("searchbox").fill("nothing");
  await page.getByRole("main").getByRole("searchbox").press("Enter");
  await expect(shownTitles(page)).toHaveCount(0);
  await page.getByRole("button", { name: "Edit", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("Secret plan");

  await narrowRole(request, team);

  await expect(dialog).not.toContainText("Secret plan");
  await expect(dialog).not.toContainText("ATL-1");
  await expect(dialog).toContainText("Export is slow");
  await expect(page.getByText("Secret plan")).toHaveCount(0);
});

test("catches up in the names of priorities that changed while nobody saw the tab", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { page, line } = await openTeam(browser, team, "?properties=priority");
  const row = page.getByRole("main").getByRole("row").filter({ hasText: "Export is slow" });
  await expect(row).toContainText("Medium");
  const { page: seen } = await openTeam(browser, team, "?properties=priority");
  await leaveTab(page);
  const before = line.received.length;
  await renamePriority(request, team, "Medium", "Soon");
  await expect.poll(() => line.received.length).toBeGreaterThan(before);
  // By then, the tab that nobody sees would have the name too.
  const seenRow = seen.getByRole("main").getByRole("row").filter({ hasText: "Export is slow" });
  await expect(seenRow).toContainText("Soon");
  await expect(row).toContainText("Medium");

  await returnToTab(page);

  await expect(row).toContainText("Soon");
});

test("catches up in the lines of the Gantt that changed while nobody saw the tab", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request, { startDate: "2026-03-10", dueDate: "2026-03-12" });
  const { page, line } = await openTeam(browser, team, "?view=gantt&date=2026-03-10");
  const chart = page.getByRole("region", { name: "Gantt" });
  await expect(chart.getByRole("link", { name: /^ATL-\d+: Secret plan, / })).toBeVisible();
  const { page: seen } = await openTeam(browser, team, "?view=gantt&date=2026-03-10");
  await leaveTab(page);
  const before = line.received.length;
  await linkWorkItems(request, team.workspace, team.owner, ["ATL-1", "Blocks", "ATL-2"]);
  await expect.poll(() => line.received.length).toBeGreaterThan(before);
  // By then, the tab that nobody sees would have the line too.
  const dependency = { name: /1 dependency of ATL-2/ };
  await expect(seen.getByRole("button", dependency)).toBeVisible();
  await expect(page.getByRole("button", dependency)).toHaveCount(0);

  await returnToTab(page);

  await expect(page.getByRole("button", dependency)).toBeVisible();
});

for (const part of ["filter", "group"] as const) {
  test(`shows no former work items once the field of the ${part} is gone, and asks no more`, async ({
    browser,
    request,
  }) => {
    const owner = await createUser(request, ["user"]);
    const workspace = await createWorkspace(request, owner);
    const options = [{ name: "Staging", color: "#0091ff" }];
    const field = {
      key: "environment",
      name: "Environment",
      type: "select",
      config: { options },
    } as const;
    const { listId, projectId } = await createWorkplace(request, workspace, owner, [field], () => [
      { title: "Sign in fails" },
    ]);
    const isEmpty = {
      condition: { field: "environment", operator: "is_empty" as const, operands: [] },
    };
    const view = await createView(request, workspace, owner, {
      listId,
      name: "Staging",
      visibility: "shared",
      layout: "list",
      definition: {
        query: "",
        archived: false,
        sorts: [],
        groupBy: part === "group" ? "environment" : "",
        filter: part === "filter" ? { all: [isEmpty] } : undefined,
      },
    });
    const path = `/${workspace.slug}/lists/${listId}?tab=${view.id}`;
    const { page } = await openLive(browser, owner, path, ENGLISH);
    await expect(shownTitles(page)).toHaveText(["Sign in fails"]);

    await deleteCustomField(request, workspace, owner, projectId, "environment");

    await expect(shownTitles(page)).toHaveCount(0);
    await expect(page.getByText("1 work item", { exact: true })).toHaveCount(0);
    await expect(
      page.getByRole("main").getByRole("alert").filter({ hasText: "The work items are not shown" }),
    ).toBeVisible();
    await page.waitForTimeout(1000);
    const queries = countRequests(page, "/work-item-query");
    // A check that failed for want of an answer is made again after 10 seconds.
    await page.waitForTimeout(11_000);
    expect(queries()).toBe(0);
  });
}

test("checks again after the user's own check got no answer", async ({ browser, request }) => {
  const team = await createTeam(request);
  const { page } = await openTeam(browser, team);
  await expect(shownTitles(page)).toHaveText(["Export is slow", "Secret plan"]);
  const failed = countRequests(page, "/work-item-query");
  await page.route(QUERY, (route) => route.abort());
  await changeWorkItem(request, team.workspace, team.owner, "ATL-2", { title: "Export works" });
  await expect.poll(failed).toBe(1);

  // Coming back asks at once, in place of what waited.
  await leaveTab(page);
  await returnToTab(page);
  await expect.poll(failed).toBe(2);
  await page.waitForTimeout(300);
  await page.unroute(QUERY);

  await expect(shownTitles(page)).toHaveText(["Export works", "Secret plan"], { timeout: 20_000 });
});

test("loads the values of a property that the user adds once the API answers again", async ({
  browser,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const field = {
    key: "environment",
    name: "Environment",
    type: "select",
    config: { options: [{ name: "Staging", color: "#0091ff" }] },
  } as const;
  const { listId } = await createWorkplace(request, workspace, owner, [field], ({ options }) => [
    { title: "Sign in fails", customFields: { environment: options["Staging"] } },
  ]);
  const path = `/${workspace.slug}/lists/${listId}?properties=priority`;
  const { page } = await openLive(browser, owner, path, ENGLISH);
  const row = page.getByRole("main").getByRole("row").filter({ hasText: "Sign in fails" });
  await expect(row).toBeVisible();
  await page.waitForTimeout(1000);
  const failed = countRequests(page, "/work-item-query");
  await page.route(QUERY, (route) => route.abort());

  await page.getByRole("button", { name: /^Properties: 1/ }).click();
  await page.getByLabel("Add property").selectOption("Environment");
  await expect.poll(failed).toBe(1);
  await page.unroute(QUERY);
  await expect(row).not.toContainText("Staging");

  await expect(row).toContainText("Staging", { timeout: 20_000 });
});

test("says when the present state for the bulk edit cannot be loaded, and loads it with one request", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { page } = await openTeam(browser, team, "?view=spreadsheet&properties=priority");
  for (const item of ["ATL-1: Secret plan", "ATL-2: Export is slow"]) {
    await page.getByRole("checkbox", { name: `Choose ${item}` }).click();
  }
  await page.getByRole("button", { name: "Edit", exact: true }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Property to change" }).selectOption("Priority");
  await dialog.getByRole("combobox", { name: "Priority", exact: true }).selectOption("Low");
  await page.route(
    "**/work-item-edits",
    async (route) => {
      const priorityId = team.priorities["High"];
      for (const key of ["ATL-1", "ATL-2"]) {
        await changeWorkItem(request, team.workspace, team.owner, key, { priorityId });
      }
      await route.continue();
    },
    { times: 1 },
  );
  await dialog.getByRole("button", { name: "Change 2 work items", exact: true }).click();
  await expect(dialog.getByText("ATL-2: Somebody changed it in the meantime.")).toBeVisible();

  // The list has its own requests, so only those that name the work items are refused.
  let asked = 0;
  let single = 0;
  let isThrottled = true;
  page.on("request", (sent) => {
    if (/\/work-items\/[^/]+$/.test(sent.url()) && sent.method() === "GET") single += 1;
  });
  await page.route(/\/work-items\/[^/]+$/, (route) =>
    isThrottled ? route.fulfill(THROTTLED) : route.fallback(),
  );
  await page.route(QUERY, (route) => {
    if (!route.request().postData()?.includes("itemIds")) return route.fallback();
    asked += 1;
    return isThrottled ? route.fulfill(THROTTLED) : route.fallback();
  });
  const load = dialog.getByRole("button", { name: "Load the present state" });
  await load.click();
  await expect(dialog.getByText("Too many attempts.")).toBeVisible();
  await expect(dialog.getByText("ATL-2: Somebody changed it in the meantime.")).toBeVisible();
  await expect(dialog.getByText("ATL-2, Priority: ")).toHaveCount(0);

  isThrottled = false;
  asked = 0;
  await load.click();
  await expect(dialog.getByText("ATL-1, Priority: High")).toBeVisible();
  await expect(dialog.getByText("ATL-2, Priority: High")).toBeVisible();
  expect(asked).toBe(1);
  expect(single).toBe(0);
});

test("reads by itself only as often as the API allows, over all tabs", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { page } = await openTeam(browser, team);
  await expect(shownTitles(page)).toHaveCount(2);
  const other = await page.context().newPage();
  await other.goto(page.url());
  await expect(shownTitles(other)).toHaveCount(2);
  await page.waitForTimeout(1000);
  const counts = [countRequests(page), countRequests(other)];

  for (let time = 0; time < 15; time++) {
    for (const tab of [page, other]) {
      await leaveTab(tab);
      await returnToTab(tab);
    }
    await page.waitForTimeout(300);
  }
  await page.waitForTimeout(3000);

  const sent = counts.reduce((sum, count) => sum + count(), 0);
  // Each return also checks the session once, which nothing delays.
  expect(sent).toBeLessThanOrEqual(30 + 50);
});

test("still follows others in every tab right after several changes of the user's own", async ({
  browser,
  request,
}) => {
  const owner = await createUser(request, ["user"]);
  const workspace = await createWorkspace(request, owner);
  const teams = Array.from({ length: 40 }, (_, index) => `Team ${index + 1}`);
  const field = {
    key: "team",
    name: "Team",
    type: "select",
    config: { options: teams.map((name) => ({ name, color: "#0091ff" })) },
  } as const;
  const { listId } = await createWorkplace(request, workspace, owner, [field], ({ options }) =>
    teams.map((name) => ({
      title: `Work of ${name}`,
      startDate: "2026-03-10",
      dueDate: "2026-03-12",
      customFields: { team: options[name] },
    })),
  );
  const path = `/${workspace.slug}/lists/${listId}?view=timeline&date=2026-03-10&group=team`;
  const { page } = await openLive(browser, owner, path, ENGLISH);
  const other = await page.context().newPage();
  const otherLine = await watchLiveLine(other);
  await other.goto(page.url());
  await expectSubscribed(otherLine);
  for (const tab of [page, other]) await expect(barOf(tab, "Work of Team 1")).toBeVisible();
  // What the tabs read at the start comes to an end.
  await page.waitForTimeout(1000);
  const counts = [countRequests(page), countRequests(other)];

  for (const team of ["Team 1", "Team 2", "Team 3", "Team 4"]) {
    const bar = barOf(page, `Work of ${team}`);
    await bar.press("Shift+ArrowRight");
    await expect(bar).toHaveAccessibleName(/11 Mar 2026 to 13 Mar 2026$/);
  }
  await expect(barOf(other, "Work of Team 4")).toHaveAccessibleName(/11 Mar 2026 to 13 Mar 2026$/);
  await changeWorkItem(request, workspace, owner, "ATL-5", { title: "Changed by others" });

  for (const tab of [page, other]) {
    await expect(barOf(tab, "Changed by others")).toBeVisible({ timeout: 5000 });
  }
  const sent = counts.reduce((sum, count) => sum + count(), 0);
  // Of the 100 that the API allows in a minute, 4 save the changes.
  expect(sent).toBeLessThanOrEqual(4 + 30);
});

for (const end of ["closed", "loaded again"] as const) {
  test(`does not wait for what a tab was about to read before it was ${end}`, async ({
    browser,
    request,
  }) => {
    const team = await createTeam(request);
    const { page, line } = await openTeam(browser, team);
    await expect(shownTitles(page)).toHaveText(["Export is slow", "Secret plan"]);
    const address = page.url();
    const all = countRequests(page);
    // Each of these asks for everything on the page again, until that has to wait.
    for (let time = 0; time < 10; time++) {
      line.deliver({ type: "refresh", workspaceId: team.workspace.id });
      await page.waitForTimeout(400);
    }
    const before = all();
    await page.waitForTimeout(500);
    // The budget regains less than one request in this time, and what was left can complete that one.
    expect(all() - before).toBeLessThanOrEqual(1);

    const next = end === "closed" ? await page.context().newPage() : page;
    const nextLine = end === "closed" ? await watchLiveLine(next) : line;
    const connections = nextLine.addresses.length;
    if (end === "closed") await page.close();
    await next.goto(address);
    await expectSubscribed(nextLine, connections + 1);
    await expect(shownTitles(next)).toHaveText(["Export is slow", "Secret plan"]);
    await changeWorkItem(request, team.workspace, team.owner, "ATL-2", { title: "Export works" });

    await expect(shownTitles(next)).toHaveText(["Export works", "Secret plan"], { timeout: 8000 });
  });
}

test("waits as long as the API says, while the user goes on", async ({ browser, request }) => {
  const team = await createTeam(request);
  const { page } = await openTeam(browser, team);
  await expect(shownTitles(page)).toHaveText(["Export is slow", "Secret plan"]);
  const askedAt: number[] = [];
  await page.route(QUERY, async (route) => {
    askedAt.push(Date.now());
    if (askedAt.length > 1) return route.fallback();
    return route.fulfill({
      ...THROTTLED,
      headers: {
        "Access-Control-Allow-Origin": new URL(page.url()).origin,
        "Access-Control-Allow-Credentials": "true",
        "Access-Control-Expose-Headers": "Retry-After",
        "Retry-After": "14",
      },
    });
  });
  await changeWorkItem(request, team.workspace, team.owner, "ATL-2", { title: "Export works" });
  await expect.poll(() => askedAt.length).toBe(1);

  await expect(shownTitles(page)).toHaveText(["Export works", "Secret plan"], { timeout: 25_000 });
  expect((askedAt[1] ?? 0) - (askedAt[0] ?? 0)).toBeGreaterThanOrEqual(13_900);

  const search = page.getByRole("main").getByRole("searchbox");
  await page.unroute(QUERY);
  await page.route(QUERY, (route) => route.fulfill(THROTTLED), { times: 1 });
  await changeWorkItem(request, team.workspace, team.owner, "ATL-2", { title: "Export fails" });
  await page.waitForTimeout(1500);
  await search.fill("fails");
  await search.press("Enter");
  await expect(shownTitles(page)).toHaveText(["Export fails"]);
});

test("closes the control that completes a move once the user may not view the card any more", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { statuses, workspace, owner, listId } = team;
  const step = [statuses["Pending"], statuses["Waiting"]] as [string, string];
  await assignBoth(request, team);
  await allowTransition(request, workspace, owner, listId, step, {
    role: team.role,
    condition: "ASSIGNED_TO_ME",
  });
  await requireField(request, workspace, owner, listId, step, "due_date");
  const { assignees = [] } = await readWorkItem(request, workspace, owner, "ATL-2");
  await createWorkItem(request, workspace, owner, {
    listId,
    title: "Help is empty",
    statusId: statuses["Waiting"],
    assignees: assignees.map(({ id }) => id),
  });
  const { page } = await openTeam(browser, team, "?view=board&group=status&item=ATL-2", {
    viewport: { width: 1800, height: 900 },
  });
  await dragCard(page, "Secret plan", "Waiting");
  const dialog = page.getByRole("dialog", { name: "ATL-1" });
  await expect(dialog).toBeVisible();

  await changeWorkItem(request, team.workspace, team.owner, "ATL-1", { assignees: [] });

  await expect(cardsIn(page, "Pending")).toHaveText(["Export is slow"]);
  await expect(dialog).toHaveCount(0);
  await expect(page.getByText("Secret plan")).toHaveCount(0);
});

test("takes away open dates and refused ones once the user may not view the work item any more", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request, { startDate: "2026-03-10", dueDate: "2026-03-12" });
  await assignBoth(request, team);
  const { page } = await openTeam(browser, team, "?view=calendar&date=2026-03-10&item=ATL-2");
  const list = page.getByRole("main").getByRole("region", { name: "Tuesday, 10 Mar 2026" });
  const open = list.getByRole("button", { name: "Change dates of ATL-1" });
  await open.click();
  const editor = page.getByRole("dialog");
  await editor.getByLabel("Due date").fill("2026-03-13");
  await page.route(
    "**/work-items/*",
    async (route) => {
      await changeWorkItem(request, team.workspace, team.owner, "ATL-1", { dueDate: "2026-03-14" });
      await route.continue();
    },
    { times: 1 },
  );
  await editor.getByRole("button", { name: "Save dates" }).click();
  const refusal = page
    .getByRole("alert")
    .filter({ hasText: "The dates of ATL-1 are not changed." });
  await expect(refusal).toBeVisible();
  await open.click();
  await expect(editor).toContainText("ATL-1: Secret plan");

  await changeWorkItem(request, team.workspace, team.owner, "ATL-1", { assignees: [] });

  await expect(editor).toHaveCount(0);
  await expect(refusal).toHaveCount(0);
  await expect(page.getByText(/ATL-1|Secret plan/).filter({ visible: true })).toHaveCount(0);
});

test("shows a work item that starts to match, also when more than 100 others changed later", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { workspace, owner, listId } = team;
  await changeWorkItem(request, workspace, owner, "ATL-1", { title: "A secret plan" });
  const { id } = await readWorkItem(request, workspace, owner, "ATL-1");
  const titles = Array.from({ length: 110 }, (_, at) => `Task ${String(at).padStart(3, "0")}`);
  await createManyWorkItems(
    request,
    workspace,
    owner,
    titles.map((title) => ({ listId, title })),
  );
  const { page, line } = await openTeam(browser, team, "?search=nothing");
  // It does not match yet.
  await page.route(
    QUERY,
    async (route) => {
      const response = await route.fetch();
      const answer: Schemas["v1QueryWorkItemsResponse"] = await response.json();
      const items = answer.items.filter((item) => item.id !== id);
      await route.fulfill({ response, json: { ...answer, total: answer.total - 1, items } });
    },
    { times: 1 },
  );
  await page.goto(`/${workspace.slug}/work-items?sort=title`);
  await expectSubscribed(line, 2);
  await expect(page.getByText("111 work items", { exact: true })).toBeVisible();
  await scrollThrough(page, shownTitles(page), "Task 109");
  await page.evaluate(() => window.scrollTo(0, 0));
  await expect(shownTitles(page).first()).toHaveText("Export is slow");

  line.deliver({ type: "work_items", workspaceId: workspace.id, changed: [id], removed: [] });

  await expect(page.getByText("112 work items", { exact: true })).toBeVisible();
  await expect(shownTitles(page).first()).toHaveText("A secret plan");
});

test("keeps a card where the user put it twice before the Board is read again", async ({
  browser,
  request,
}) => {
  const team = await createTeam(request);
  const { statuses, workspace, owner, listId, role } = team;
  const grant = { role, condition: "ALL" } as const;
  for (const [from, to] of [
    ["Pending", "Waiting"],
    ["Waiting", "Done"],
  ] as const) {
    await allowTransition(request, workspace, owner, listId, [statuses[from], statuses[to]], grant);
  }
  const { page } = await openTeam(browser, team, "?view=board&group=status");
  await expect(cardsIn(page, "Pending")).toHaveText(["Export is slow", "Secret plan"]);
  const { promise: isReleased, resolve: release } = Promise.withResolvers<void>();
  await page.route(QUERY, async (route) => {
    await isReleased;
    await route.fallback();
  });

  await dragCard(page, "Export is slow", "Waiting");
  await expect(cardsIn(page, "Waiting")).toHaveText(["Export is slow"]);
  await expect(page.getByText("ATL-2 is now in Waiting.")).toHaveCount(1);
  await dragCard(page, "Export is slow", "Done");
  await expect(page.getByText("ATL-2 is now in Done.")).toHaveCount(1);
  await expect(cardsIn(page, "Done")).toHaveText(["Export is slow"]);
  await expect(cardsIn(page, "Pending")).toHaveText(["Secret plan"]);
  await expect(cardsIn(page, "Waiting")).toHaveCount(0);

  release();
  await page.waitForTimeout(1500);
  await expect(cardsIn(page, "Done")).toHaveText(["Export is slow"]);
  await expect(cardsIn(page, "Pending")).toHaveText(["Secret plan"]);
});

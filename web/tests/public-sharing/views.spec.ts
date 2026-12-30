import { expect, test } from "@playwright/test";
import type { Page, Request } from "@playwright/test";

import { findFaintParts } from "../support/contrast";
import { apiUrl } from "../support/environment";
import { DESKTOP, PHONE, smallTargets } from "../support/navigation";
import { expectTheme, savePreferences, setDeviceTheme } from "../support/preferences";
import { expectSpaceBelowDescription, setPublicSharing } from "../support/publications";
import {
  createPublicViewPlace,
  openViewAccess,
  pathOfView,
  PUBLIC_VIEW_LANGUAGES,
  publicColumn,
  publishView,
  viewAccessOf,
} from "../support/publicViews";
import type { PublicViewPlace, PublicViewText } from "../support/publicViews";
import { changeView, createView } from "../support/savedViews";
import type { SavedView } from "../support/savedViews";
import { openAs } from "../support/signIn";
import { changeWorkItem, createManyWorkItems, deleteCustomField } from "../support/workItems";
import { assignRoles, createRole, readRole } from "../support/workspaceRoles";

const [ENGLISH] = PUBLIC_VIEW_LANGUAGES;

// The switch is one for the whole installation, so these run in turn, and playwright.config.ts gives all files of this
// directory a single worker.
test.describe.configure({ mode: "default" });
test.beforeEach(({ request }) => setPublicSharing(request, false));
test.afterEach(({ request }) => setPublicSharing(request, false));

/** Publishes the open view after a confirmation that names the columns, and returns the link. */
async function publishThroughMenu(
  page: Page,
  name: string,
  text: PublicViewText,
  columns: { shown: string; withheld: string },
): Promise<string> {
  const { dialog, publish, link } = await openViewAccess(page, name, text);
  await publish.click();
  await expect(dialog.getByText(columns.shown)).toBeVisible();
  await expect(dialog.getByText(columns.withheld)).toBeVisible();
  await dialog.getByRole("button", { name: text.submitPublish }).click();
  await expect(dialog.getByRole("status").filter({ hasText: text.published })).toBeFocused();
  await expect(dialog.getByText(text.everybody)).toBeVisible();
  const address = await link.inputValue();
  expect(new URL(address).pathname).toBe("/public/view");
  await page.keyboard.press("Escape");
  return address;
}

async function expectBoard(page: Page, text: PublicViewText): Promise<void> {
  await expect(page.getByRole("heading", { level: 1, name: "Roadmap" })).toBeVisible();
  await expect(page.getByText(text.total(4), { exact: true })).toBeVisible();
  const pending = publicColumn(page, "Pending", text);
  await expect(pending.getByRole("heading")).toContainText(text.total(2));
  await expect(pending.getByRole("listitem")).toHaveCount(2);
  const card = pending.getByRole("listitem").filter({ hasText: "Offline mode" });
  await expect(card.locator("p, dt, dd")).toHaveText([...text.cardOfOffline]);
  await expect(publicColumn(page, "Waiting", text).getByRole("listitem")).toHaveText([
    /Printing/,
    /Export/,
  ]);
}

async function expectList(page: Page, text: PublicViewText): Promise<void> {
  await expect(page.getByRole("heading", { level: 1, name: "Releases" })).toBeVisible();
  await expect(page.getByText(text.total(3), { exact: true })).toBeVisible();
  const table = page.getByRole("table", { name: text.table });
  await expect(table.getByRole("columnheader")).toHaveText([...text.headers]);
  const rows = table.getByRole("row").filter({ has: page.getByRole("rowheader") });
  await expect(rows).toHaveCount(3);
  for (const [index, cells] of text.rows.entries()) {
    await expect(rows.nth(index).locator("th, td")).toHaveText([...cells]);
  }
}

async function expectNothingPrivate(page: Page): Promise<void> {
  const shown = await page.locator("body").innerText();
  for (const secret of ["Salary", "Management", "Lovelace", "Joan", "Contact", "ATL", "Only for"]) {
    expect(shown).not.toContain(secret);
  }
  await expect(page.getByRole("main").getByRole("link")).toHaveCount(0);
}

for (const text of PUBLIC_VIEW_LANGUAGES) {
  test(`publishes a board and a list one by one in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    test.setTimeout(120_000);
    const place = await createPublicViewPlace(request);
    const boardPath = pathOfView(place, place.board);
    const owner = await openAs(browser, boardPath, text, place.owner);

    // Off by default.
    const access = await openViewAccess(owner, "Roadmap", text);
    await expect(access.dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(access.dialog.getByText(text.switchedOff)).toBeVisible();
    await expect(access.publish).toHaveCount(0);
    await owner.keyboard.press("Escape");

    // The switch alone publishes nothing.
    await setPublicSharing(request, true);
    await openViewAccess(owner, "Roadmap", text);
    await expect(access.dialog.getByText(text.membersOnly)).toBeVisible();
    await expect(access.publish).toBeVisible();
    await expect(access.link).toHaveCount(0);
    await owner.keyboard.press("Escape");

    // Somebody without the permission.
    const member = await openAs(browser, boardPath, text, place.member);
    const memberAccess = await openViewAccess(member, "Roadmap", text);
    await expect(memberAccess.dialog.getByText(text.noPermission)).toBeVisible();
    await expect(memberAccess.dialog.getByText(text.notEditable)).toBeVisible();
    await expect(memberAccess.publish).toHaveCount(0);
    await member.keyboard.press("Escape");

    const boardLink = await publishThroughMenu(owner, "Roadmap", text, {
      shown: text.boardColumns,
      withheld: text.boardWithheld,
    });
    await expect(owner.getByRole("button", { name: text.badge })).toBeVisible();
    // The other member learns it at once, and not the link.
    await member.getByRole("button", { name: text.badge }).click();
    await expect(memberAccess.dialog.getByText(text.everybody)).toBeVisible();
    await expect(memberAccess.link).toHaveCount(0);
    await expect(memberAccess.withdraw).toHaveCount(0);
    await owner.getByRole("link", { name: "Releases" }).click();
    await expect(owner.getByRole("button", { name: text.badge })).toHaveCount(0);
    const listLink = await publishThroughMenu(owner, "Releases", text, {
      shown: text.listColumns,
      withheld: text.listWithheld,
    });

    const boardReader = await openAs(browser, boardLink, text);
    await expectBoard(boardReader, text);
    await expectNothingPrivate(boardReader);
    const listReader = await openAs(browser, listLink, text);
    await expectList(listReader, text);
    await expectNothingPrivate(listReader);

    // One ends without the other.
    await owner.goto(boardPath);
    await owner.getByRole("button", { name: text.badge }).click();
    await access.withdraw.click();
    await access.dialog.getByRole("button", { name: text.submitWithdraw }).click();
    await expect(
      access.dialog.getByRole("status").filter({ hasText: text.withdrawn }),
    ).toBeFocused();
    await expect(access.history).toHaveCount(2);
    await expect(access.history).toContainText([...text.entries]);
    await owner.keyboard.press("Escape");
    await expect(owner.getByRole("button", { name: text.badge })).toHaveCount(0);
    await boardReader.reload();
    await expect(boardReader.getByRole("heading", { name: text.notFound })).toBeVisible();
    await listReader.reload();
    await expectList(listReader, text);

    await setPublicSharing(request, false);
    await listReader.reload();
    await expect(listReader.getByRole("heading", { name: text.notFound })).toBeVisible();
    await member.goto(pathOfView(place, place.list));
    await expect(member.getByRole("button", { name: text.badgeOff })).toBeVisible();
    await expect(member.getByRole("main").getByRole("link", { name: "Printing" })).toBeVisible();
  });
}

test("goes on in one group, and asks the API for nothing but the view", async ({
  browser,
  request,
}) => {
  const place = await createPublicViewPlace(request);
  const titles = Array.from({ length: 23 }, (_, index) => `Idea ${index + 1}`);
  await createManyWorkItems(
    request,
    place.workspace,
    place.owner,
    titles.map((title) => ({ listId: place.listId, title, statusId: place.statuses.Waiting })),
  );
  await setPublicSharing(request, true);
  const link = await publishView(request, place, place.board);
  const token = new URL(link).hash.slice("#token=".length);

  const reader = await openAs(browser, "/register");
  await expect(reader.getByRole("heading", { level: 1 })).toBeVisible();
  const requests: Request[] = [];
  reader.on("request", (sent) => requests.push(sent));
  await reader.goto(link);
  const waiting = publicColumn(reader, "Waiting");
  await expect(waiting.getByRole("heading")).toContainText("25 work items");
  await expect(waiting.getByRole("listitem")).toHaveCount(20);
  await waiting.getByRole("button", { name: "Show more of Waiting" }).press("Enter");
  await expect(waiting.getByRole("listitem")).toHaveCount(25);
  await expect(waiting.getByText("All of Waiting is shown.")).toBeFocused();
  const shown = await waiting.getByRole("listitem").getByRole("paragraph").allInnerTexts();
  expect(shown.toSorted()).toEqual([...titles, "Export", "Printing"].toSorted());
  await expect(publicColumn(reader, "Pending").getByRole("listitem")).toHaveCount(2);

  const paths = requests
    .filter((sent) => sent.url().startsWith(apiUrl) && sent.method() !== "OPTIONS")
    .map((sent) => new URL(sent.url()).pathname);
  expect(paths.filter((path) => !path.startsWith("/api/v1/public/"))).toEqual([]);
  expect(requests.map((sent) => sent.url()).join()).not.toContain(token);
  await expect(reader).toHaveTitle("Roadmap - Web application");
  await expect(reader.locator("meta[name=robots]")).toHaveAttribute("content", /noindex/);
});

test("reads a view again that was withdrawn while somebody goes on in it", async ({
  browser,
  request,
}) => {
  const place = await createPublicViewPlace(request);
  await createManyWorkItems(
    request,
    place.workspace,
    place.owner,
    Array.from({ length: 21 }, (_, index) => ({
      listId: place.listId,
      title: `Idea ${index + 1}`,
      statusId: place.statuses.Waiting,
    })),
  );
  await setPublicSharing(request, true);
  const reader = await openAs(browser, await publishView(request, place, place.board));
  const more = reader.getByRole("button", { name: "Show more of Waiting" });
  await expect(more).toBeVisible();

  const address = `${apiUrl}/api/v1/public/views/read`;
  await reader.route(address, (route) => route.abort());
  await more.click();
  await expect(reader.getByRole("alert")).toContainText("The server could not be reached");
  await reader.unroute(address);

  await setPublicSharing(request, false);
  await more.click();
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeFocused();
});

test("groups the rows of the other layouts in a table", async ({ browser, request }) => {
  const place = await createPublicViewPlace(request);
  const timeline = await createView(request, place.workspace, place.owner, {
    projectId: place.projectId,
    name: "Plan",
    visibility: "shared",
    layout: "timeline",
    definition: {
      groupBy: "status",
      properties: ["priority", "share"],
      sorts: [{ field: "title" }],
    },
  });
  await setPublicSharing(request, true);
  const reader = await openAs(browser, await publishView(request, place, timeline));
  const table = reader.getByRole("table", { name: "Work items" });
  await expect(table.getByRole("columnheader")).toHaveText([
    "Title",
    "Priority",
    "Share",
    "Start date",
    "Due date",
    "Status",
  ]);
  const pending = table.getByRole("rowgroup").filter({ hasText: "Offline mode" });
  await expect(pending.getByRole("rowheader")).toHaveText([
    /Pending.*2 work items/s,
    "Dark theme",
    "Offline mode",
  ]);
  await expect(pending.getByRole("cell", { name: "40%", exact: true })).toBeVisible();
  await expectNothingPrivate(reader);

  // Nobody can delete a field that still has a value.
  await changeWorkItem(request, place.workspace, place.owner, "ATL-1", {
    customFields: { share: null },
  });
  await deleteCustomField(request, place.workspace, place.owner, place.projectId, "share");
  await reader.reload();
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();
  const owner = await openAs(browser, pathOfView(place, timeline), ENGLISH, place.owner);
  await owner.getByRole("button", { name: "Public link closed. Show public access" }).click();
  await expect(viewAccessOf(owner, "Plan").dialog).toContainText(
    "a custom field that it shows was deleted",
  );
});

/** What a view that can be public becomes, and what the dialog then says to change. */
const OBSTACLES: { change: Parameters<typeof changeView>[4]; reason: string }[] = [
  {
    change: { definition: { sorts: [{ field: "priority" }], properties: ["status"] } },
    reason:
      "The order uses Priority, which readers would not see. Take it out of the order, or add Priority to the properties if it can be public, then save the view.",
  },
  {
    change: { definition: { groupBy: "assignees" } },
    reason:
      "The groups use Assignees, which is never public. Choose other groups, then save the view.",
  },
  {
    change: {
      definition: {
        filter: {
          all: [{ condition: { field: "contact", operator: "is_not_empty" } }],
        },
        properties: ["status", "contact"],
      },
    },
    reason:
      "The filter uses Contact, which is never public. Take it out of the filter, then save the view.",
  },
  {
    change: { definition: { archived: true } },
    reason:
      "This view shows archived work items, which cannot be public. Show the active ones, then save the view.",
  },
  {
    change: { visibility: "personal" },
    reason:
      "This view is personal. Choose Share in its menu first, so that the members here find it too.",
  },
];

test("says what keeps a view from being public, and what to change", async ({
  browser,
  request,
}) => {
  const place = await createPublicViewPlace(request);
  await setPublicSharing(request, true);
  const page = await openAs(browser, pathOfView(place, place.list), ENGLISH, place.owner);
  const { dialog, publish } = await openViewAccess(page, "Releases");
  await expect(publish).toBeVisible();
  for (const { change, reason } of OBSTACLES) {
    await changeView(request, place.workspace, place.owner, place.list.id, change);
    // The open dialog follows.
    await expect(dialog.getByText(reason)).toBeVisible();
    await expect(publish).toHaveCount(0);
  }
});

/** Lets the member change everything in the workspace, but publish no view. */
async function letMemberEdit(
  request: Parameters<typeof readRole>[0],
  { workspace, owner, member }: PublicViewPlace,
): Promise<void> {
  const { grants } = await readRole(request, workspace, owner, "Admin");
  const others = grants.filter(({ permission }) => permission !== "view.publish");
  const role = await createRole(request, workspace, owner, "Editor", others);
  await assignRoles(request, workspace, owner, member, [role]);
}

test("warns before an edit that closes the link", async ({ browser, request }) => {
  const place = await createPublicViewPlace(request);
  await letMemberEdit(request, place);
  await setPublicSharing(request, true);
  const link = await publishView(request, place, place.list);
  const editor = await openAs(browser, pathOfView(place, place.list), ENGLISH, place.member);
  const warning = editor.getByText("so its link closes when you save these changes");
  await expect(editor.getByRole("button", { name: ENGLISH.badge })).toBeVisible();
  await expect(warning).toHaveCount(0);

  await editor.getByRole("button", { name: "Board", exact: true }).click();
  await expect(warning).toBeVisible();
  await editor.getByRole("button", { name: "Save changes" }).click();
  await expect(
    editor.getByRole("alert").filter({ hasText: "its public link is closed now" }),
  ).toBeVisible();
  const reader = await openAs(browser, link);
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();

  await editor.getByRole("button", { name: "Public link closed. Show public access" }).click();
  await expect(viewAccessOf(editor, "Releases").dialog).toContainText(
    "somebody who may not publish it changed the view",
  );
  await editor.keyboard.press("Escape");

  // The link works again once the view is as it was.
  await editor.getByRole("button", { name: "List", exact: true }).click();
  await editor.getByRole("button", { name: "Save changes" }).click();
  await expect(editor.getByRole("button", { name: ENGLISH.badge })).toBeVisible();
  await reader.reload();
  await expectList(reader, ENGLISH);
});

test("says that the end of the sharing ends the link", async ({ browser, request }) => {
  const place = await createPublicViewPlace(request);
  await setPublicSharing(request, true);
  const link = await publishView(request, place, place.board);
  const page = await openAs(browser, pathOfView(place, place.board), ENGLISH, place.owner);
  await page.getByRole("button", { name: ENGLISH.more("Roadmap") }).click();
  await page.getByRole("menuitem", { name: "Stop sharing" }).click();
  const dialog = page.getByRole("dialog", { name: "Stop sharing Roadmap?" });
  await expect(dialog).toContainText("Its public link stops working for good.");
  await dialog.getByRole("button", { name: "Stop sharing" }).click();
  await expect(dialog).toHaveCount(0);
  await expect(page.getByRole("button", { name: ENGLISH.badge })).toHaveCount(0);
  const reader = await openAs(browser, link);
  await expect(reader.getByRole("heading", { name: "Nothing to read here" })).toBeVisible();
});

test("works by keyboard, from the badge too", async ({ browser, request }) => {
  const place = await createPublicViewPlace(request);
  await setPublicSharing(request, true);
  await publishView(request, place, place.board);
  const page = await openAs(browser, pathOfView(place, place.board), ENGLISH, place.owner);
  const badge = page.getByRole("button", { name: ENGLISH.badge });
  await badge.press("Enter");
  const { dialog, withdraw } = viewAccessOf(page, "Roadmap");
  await withdraw.press("Enter");
  await expect(dialog.getByRole("heading", { name: "Withdraw this view?" })).toBeFocused();
  await dialog.getByRole("button", { name: "Cancel" }).press("Enter");
  await expect(dialog.getByRole("heading", { name: "Who can read it now" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(badge).toBeFocused();
});

for (const theme of ["light", "dark"] as const) {
  test(`fits a phone and is readable in the ${theme} theme`, async ({ browser, request }) => {
    const place = await createPublicViewPlace(request);
    await setPublicSharing(request, true);
    await savePreferences(request, place.owner, { theme });
    const page = await openAs(browser, pathOfView(place, place.list), ENGLISH, place.owner);
    await page.setViewportSize(PHONE);
    const { dialog, publish } = await openViewAccess(page, "Releases");
    await expect(publish).toBeVisible();
    for (const size of [DESKTOP, PHONE]) {
      await page.setViewportSize(size);
      await expectSpaceBelowDescription(dialog);
    }
    await publish.click();
    await expect(dialog.getByText(ENGLISH.listWithheld)).toBeVisible();
    await expectSpaceBelowDescription(dialog);
    await expectTheme(page, theme);
    await page.keyboard.press("Tab");
    expect(await findFaintParts(page, "[role=dialog]")).toEqual([]);
    expect(await smallTargets(page, "[role=dialog]")).toEqual([]);

    const views: [SavedView, string][] = [
      [place.board, "Columns of the board"],
      [place.list, "Work items"],
    ];
    const reader = await openAs(browser, "/login");
    await setDeviceTheme(reader, theme);
    await reader.setViewportSize(PHONE);
    for (const [view, region] of views) {
      await reader.goto(await publishView(request, place, view));
      await expect(reader.getByRole("region", { name: region })).toBeVisible();
      await expectTheme(reader, theme);
      expect(await findFaintParts(reader, "main")).toEqual([]);
      expect(await isTooWide(reader)).toBe(false);
    }
  });
}

function isTooWide(page: Page): Promise<boolean> {
  return page.locator("html").evaluate((element) => element.scrollWidth > element.clientWidth);
}

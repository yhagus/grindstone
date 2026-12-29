import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import { runCommand } from "./support/commands";
import { findFaintParts } from "./support/contrast";
import {
  changeInbox,
  createTeam,
  ENGLISH,
  expectDelivered,
  expectUnread,
  INBOX_LANGUAGES,
  inboxOf,
  readInbox,
} from "./support/inbox";
import { expectSubscribed } from "./support/liveUpdates";
import { PHONE } from "./support/navigation";
import { savePreferences } from "./support/preferences";
import { expectTouchTargets } from "./support/targets";
import { changeWorkItem, createWorkItem } from "./support/workItems";

// Many entries at once, the pages of the list, snoozes, and what stays in place while news arrives.

/** How a phone shows it. Colors do not depend on the language, so one theme is enough for the second one. */
const PHONES = [
  { theme: "light", text: ENGLISH },
  { theme: "dark", text: ENGLISH },
  { theme: "light", text: INBOX_LANGUAGES[1] },
] as const;

/** Ben has an unread entry for each of the `titles`, which Ada assigned to him. */
async function createAssignedWork(request: APIRequestContext, titles: readonly string[]) {
  const accounts = {
    ada: await createUser(request, ["user"], "Ada Lovelace"),
    ben: await createUser(request, ["user"], "Ben Carter"),
    cem: await createUser(request, ["user"], "Cem Demir"),
  };
  const team = await createTeam(request, accounts, titles);
  await expectDelivered(request, team.workspace, team.ben, titles.length);
  return { ...team, path: `/${team.workspace.slug}/inbox` };
}

function numberTasks(count: number): string[] {
  return Array.from({ length: count }, (_, at) => `Task ${String(at + 1).padStart(2, "0")}`);
}

for (const text of INBOX_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("clears many entries over several pages with the keyboard", async ({
      browser,
      request,
    }) => {
      const { ben, path } = await createAssignedWork(request, numberTasks(25));
      const { page } = await openLive(browser, ben, path, text);
      const inbox = inboxOf(page, text);
      const count = (chosen: number) => inbox.selection.getByText(text.chosen(chosen));
      const bulk = (action: string) =>
        inbox.selection.getByRole("button", { name: action, exact: true });
      await expect(inbox.rows).toHaveCount(20);
      await inbox.more.press("Enter");
      await expect(inbox.rows).toHaveCount(25);
      await expect(inbox.more).toHaveCount(0);
      await expect(inbox.rows.nth(20).getByRole("link")).toBeFocused();
      await expectUnread(inbox.destination, 25, text);

      await inbox.main.getByRole("checkbox", { name: text.choosePage }).press("Space");
      await expect(count(25)).toBeVisible();
      await bulk(text.read).press("Enter");
      await expectUnread(inbox.destination, 0, text);
      await expect(count(25)).toBeVisible();
      await bulk(text.markUnread).press("Enter");
      await expectUnread(inbox.destination, 25, text);
      await inbox.main.getByRole("checkbox", { name: text.choosePage }).press("Space");
      await expect(inbox.selection.getByRole("button")).toHaveCount(0);

      for (const task of ["Task 03", "Task 07"]) {
        await inbox.row(task).getByRole("checkbox").press("Space");
      }
      await expect(count(2)).toBeVisible();
      await bulk(text.archive).press("Enter");
      await expect(inbox.rows).toHaveCount(23);
      await expect(inbox.row(/Task 0[37]/)).toHaveCount(0);
      await expect(inbox.list.locator(":focus")).toHaveCount(1);
      await expectUnread(inbox.destination, 23, text);

      await inbox.main.getByRole("button", { name: text.readAll }).press("Enter");
      await expectUnread(inbox.destination, 0, text);
      await inbox.openView(text.archived);
      await expect(inbox.rows).toHaveCount(2);
      await inbox.main.getByRole("checkbox", { name: text.choosePage }).press("Space");
      await bulk(text.unarchive).press("Enter");
      await expectUnread(inbox.destination, 2, text);
      await expect(inbox.main.getByText(Object.values(text.views)[8] ?? "")).toBeVisible();
    });

    test("snoozes until a morning or a time of one's own, in one's own time zone", async ({
      browser,
      request,
    }) => {
      const { workspace, ben, path } = await createAssignedWork(request, ["Ship it", "Write it"]);
      await savePreferences(request, ben, { timeZone: "Asia/Tokyo", timeFormat: "24h" });
      const { page } = await openLive(browser, ben, path, text);
      const inbox = inboxOf(page, text);
      const openMenu = (row: string) =>
        inbox.row(row).getByRole("button", { name: `${text.snooze}: `, exact: false });

      await openMenu("Ship it").press("Enter");
      await page.getByRole("menuitem", { name: text.tomorrow }).press("Enter");
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.row("Write it").getByRole("link")).toBeFocused();
      const [snoozed] = await readInbox(request, workspace, ben, "snoozed");
      // Nine in the morning in Tokyo.
      expect(snoozed?.notifications[0]?.snoozedUntil).toMatch(/T00:00:00Z$/);

      await openMenu("Write it").press("Enter");
      await page.getByRole("menuitem", { name: text.otherEnd }).press("Enter");
      const dialog = page.getByRole("dialog", { name: text.snoozeDialog });
      const moment = dialog.getByLabel(text.moment);
      await moment.fill("2020-01-05T08:30");
      await moment.press("Enter");
      await expect(moment).toHaveAccessibleDescription(text.invalidMoment);
      await expect(moment).toBeFocused();
      await moment.fill("2099-01-05T08:30");
      await dialog.getByRole("button", { name: text.snooze, exact: true }).press("Enter");
      await expect(dialog).toHaveCount(0);
      await expect(inbox.rows).toHaveCount(0);
      await expectUnread(inbox.destination, 0, text);

      await inbox.openView(text.snoozed);
      await expect(inbox.rows).toHaveCount(2);
      await expect(inbox.row("Write it")).toContainText(text.snoozedUntil);
      const entries = await readInbox(request, workspace, ben, "snoozed");
      expect(entries.flatMap(({ notifications }) => notifications[0]?.snoozedUntil)).toContain(
        "2099-01-04T23:30:00Z",
      );
      await inbox
        .row("Write it")
        .getByRole("button", { name: `${text.unsnooze}: ` })
        .click();
      await expect(inbox.rows).toHaveCount(1);
      await inbox.openView(text.all);
      await expect(inbox.rows).toContainText(["Write it"]);
      await expectUnread(inbox.destination, 1, text);
    });

    test("snoozes many entries at once, and says when none of them is left", async ({
      browser,
      request,
    }) => {
      const titles = ["Ship it", "Write it", "Read it"];
      const { workspace, ben, path } = await createAssignedWork(request, titles);
      const { page } = await openLive(browser, ben, path, text);
      const inbox = inboxOf(page, text);
      const snooze = inbox.selection.getByRole("button", {
        name: text.snooze,
        exact: true,
      });
      for (const title of ["Ship it", "Write it"]) {
        await inbox.row(title).getByRole("checkbox").press("Space");
      }
      await snooze.press("Enter");
      await page.getByRole("menuitem", { name: text.tomorrow }).press("Enter");
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.row("Read it")).toBeVisible();
      await expectUnread(inbox.destination, 1, text);
      const snoozed = await readInbox(request, workspace, ben, "snoozed");
      expect(snoozed.map(({ notifications }) => notifications[0]?.item?.title).toSorted()).toEqual([
        "Ship it",
        "Write it",
      ]);

      // Another device clears the last one while the form asks until when.
      await inbox.row("Read it").getByRole("checkbox").press("Space");
      await snooze.press("Enter");
      await page.getByRole("menuitem", { name: text.otherEnd }).press("Enter");
      const dialog = page.getByRole("dialog", { name: text.snoozeDialog });
      await dialog.getByLabel(text.moment).fill("2099-01-05T08:30");
      const [left] = await readInbox(request, workspace, ben);
      const groupKeys = [left?.groupKey ?? ""];
      await changeInbox(request, workspace, ben, {
        groupKeys,
        isArchived: true,
      });
      // The dialog hides the page from everything that looks for roles.
      await expect(page.locator("#main-content").getByText("Read it")).toHaveCount(0);
      await dialog.getByRole("button", { name: text.snooze, exact: true }).press("Enter");
      await expect(dialog).toHaveCount(0);
      await expect(inbox.main.getByText(text.noneLeft)).toBeVisible();
    });
  });
}

test("news and a new connection leave the choice, the focus and the place", async ({
  browser,
  request,
}) => {
  const { ada, ben, workspace, listId, members, path } = await createAssignedWork(
    request,
    numberTasks(25),
  );
  const { page, line } = await openLive(browser, ben, path, ENGLISH);
  const inbox = inboxOf(page);
  await inbox.more.click();
  await expect(inbox.rows).toHaveCount(25);
  const watched = inbox.rows.nth(15);
  const title = (await watched.getByRole("link").textContent())?.trim() ?? "";
  const row = inbox.row(title);
  await row.getByRole("checkbox").click();
  const archive = row.getByRole("button", { name: `Archive: ${title}` });
  await archive.focus();
  const place = (await row.boundingBox())?.y ?? 0;
  expect(await page.evaluate(() => window.scrollY)).toBeGreaterThan(0);

  const assignees = [members[ben.email] ?? ""];
  await createWorkItem(request, workspace, ada, { listId, title: "Urgent", assignees });
  await expect(inbox.rows).toHaveCount(26);
  await expect(inbox.main.getByRole("status").first()).toHaveText("The inbox has new entries.");
  await expect(archive).toBeFocused();
  await expect(row.getByRole("checkbox")).toBeChecked();
  expect(Math.abs(((await row.boundingBox())?.y ?? 0) - place)).toBeLessThan(2);

  // While nothing arrives, somebody goes on.
  await line.close(4503);
  await createWorkItem(request, workspace, ada, { listId, title: "Later", assignees });
  await expectSubscribed(line, 2);
  await expect(inbox.rows).toHaveCount(27);
  await expect(inbox.row("Urgent")).toHaveCount(1);
  await expect(inbox.row("Later")).toHaveCount(1);
  await expectUnread(inbox.destination, 27);
  await expect(archive).toBeFocused();
  await expect(inbox.selection.getByText("1 selected")).toBeVisible();

  // The entry itself moves to the top with its next notification.
  const key = title.split(":")[0] ?? "";
  await changeWorkItem(request, workspace, ada, key, { dueDate: "2027-03-05" });
  await expect(inbox.rows.first()).toContainText("Ada Lovelace changed: Due date");
  await expect(inbox.rows).toHaveCount(27);
  await expect(archive).toBeFocused();
  await expect(row.getByRole("checkbox")).toBeChecked();
});

test("an entry comes back by itself when its snooze ends", async ({ browser, request }) => {
  const { workspace, ben, path } = await createAssignedWork(request, ["Ship it"]);
  const { page } = await openLive(browser, ben, path, ENGLISH);
  const inbox = inboxOf(page);
  await expect(inbox.rows).toHaveCount(1);
  const [entry] = await readInbox(request, workspace, ben);
  await changeInbox(request, workspace, ben, {
    groupKeys: [entry?.groupKey ?? ""],
    snooze: { until: new Date(Date.now() + 8000).toISOString() },
  });
  await expect(inbox.main.getByText(ENGLISH.views.All)).toBeVisible();
  await expectUnread(inbox.destination, 0);
  await expect(inbox.row("Ship it")).toBeVisible({ timeout: 15_000 });
  await expectUnread(inbox.destination, 1);
});

test("a favorite and a command lead to the inbox, whose view is in the address", async ({
  browser,
  request,
}) => {
  const { ben, workspace, path } = await createAssignedWork(request, ["Ship it"]);
  const { page } = await openLive(browser, ben, `${path}?view=assigned_work_items`, ENGLISH);
  const inbox = inboxOf(page);
  await expect(inbox.tab("Assigned work items")).toHaveAttribute("aria-current", "page");
  await expect(inbox.rows).toHaveCount(1);
  await page.reload();
  await expect(inbox.tab("Assigned work items")).toHaveAttribute("aria-current", "page");
  await page.getByRole("button", { name: ENGLISH.addFavorite }).click();
  await page.goto(`/${workspace.slug}/members`);
  const favorite = page.getByRole("list", { name: ENGLISH.favorites }).getByRole("link");
  await expectUnread(favorite, 1);
  await runCommand(page, "Inbox");
  await expect(page).toHaveURL(path);
  await expect(inbox.rows).toHaveCount(1);
});

for (const { theme, text } of PHONES) {
  test(`the inbox works by touch on a phone in the ${theme} theme, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ben, workspace, path } = await createAssignedWork(request, [
      `A long word ${"x".repeat(80)}`,
      "Ship it",
    ]);
    await savePreferences(request, ben, { theme });
    const { page } = await openLive(browser, ben, path, text, {
      viewport: PHONE,
      hasTouch: true,
    });
    const inbox = inboxOf(page, text);
    const ofPhone = page
      .getByRole("navigation", { name: text.frequent })
      .getByRole("link", { name: new RegExp(`^${text.inbox}`) });
    await expectUnread(ofPhone, 2, text);
    await expect(inbox.rows).toHaveCount(2);
    await inbox.list.evaluate((list) => list.setAttribute("data-measured", ""));
    expect(await findFaintParts(page, "[data-measured]")).toEqual([]);
    await inbox.row("Ship it").getByText(text.choose("ATL-2: Ship it")).locator("..").tap();
    await expect(inbox.selection.getByText(text.chosen(1))).toBeVisible();
    await expectTouchTargets(inbox.main.getByRole("button"));
    const width = await page.evaluate(() => document.documentElement.scrollWidth);
    expect(width).toBe(PHONE.width);
    await page.screenshot({ path: test.info().outputPath("phone.png") });

    await inbox
      .row("Ship it")
      .getByRole("button", { name: `${text.archive}: ATL-2: Ship it` })
      .tap();
    await expectUnread(ofPhone, 1, text);
    await inbox.rows.getByRole("link").tap();
    await expect(page).toHaveURL(`/${workspace.slug}/work-items/ATL-1`);
    await expectUnread(ofPhone, 0, text);
  });
}

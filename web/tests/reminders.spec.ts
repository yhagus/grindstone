import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import { runCommand } from "./support/commands";
import { createComments, discussionOf, readThreads } from "./support/comments";
import { findFaintParts } from "./support/contrast";
import { createTeam, inboxOf, readInbox } from "./support/inbox";
import { PHONE } from "./support/navigation";
import { readHiddenWidth, savePreferences } from "./support/preferences";
import { planWork } from "./support/projects";
import {
  cancelReminder,
  createReminder,
  ENGLISH,
  findNextMinute,
  readReminders,
  REMINDER_LANGUAGES,
  remindersOf,
} from "./support/reminders";
import { readCache } from "./support/session";
import { expectTouchTargets } from "./support/targets";
import { changeWorkItem, readWorkItem } from "./support/workItems";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace } from "./support/workspaces";

// Private reminders: how somebody sets, changes and cancels them, and what they are like once they arrive.

/** How a phone shows it. Colors do not depend on the language, so one theme is enough for the second one. */
const PHONES = [
  { theme: "light", text: ENGLISH },
  { theme: "dark", text: ENGLISH },
  { theme: "light", text: REMINDER_LANGUAGES[1] },
] as const;

/** Ben, whose time zone is that of Tokyo, has the work item "ATL-1: Ship it", which is due in January 2099. */
async function createDueWork(request: APIRequestContext) {
  const team = await createTeam(
    request,
    {
      ada: await createUser(request, ["user"], "Ada Lovelace"),
      ben: await createUser(request, ["user"], "Ben Carter"),
      cem: await createUser(request, ["user"], "Cem Demir"),
    },
    ["Ship it"],
  );
  await changeWorkItem(request, team.workspace, team.ada, "ATL-1", { dueDate: "2099-01-07" });
  await savePreferences(request, team.ben, { timeZone: "Asia/Tokyo", timeFormat: "24h" });
  return {
    ...team,
    itemPath: `/${team.workspace.slug}/work-items/ATL-1`,
    remindersPath: `/${team.workspace.slug}/inbox?view=reminders`,
  };
}

/** Gina, whose browser and preferences know only UTC, can see "WEB-1: Secret plan" until `hide()`. */
async function createSecretPlan(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const gina = await createUser(request, ["user"], "Gina Guest");
  const workspace = await createWorkspace(request, ada, "Atlas");
  await addMember(request, workspace, ada, gina);
  const { folder, website, item } = await planWork(request, workspace, ada, async (work) => {
    const project = await work.createProject("Website", "WEB");
    const open = await work.createFolder(project, "Open", { isRestricted: true });
    return {
      website: project,
      folder: open,
      item: await work.createItem(open.project, "Secret plan"),
    };
  });
  const role = await createRole(request, workspace, ada, "Reader", [
    "folder.view",
    "work_item.view",
    "work_item.view_field",
  ]);
  await assignRoles(request, workspace, ada, gina, [], workspace.id);
  await assignRoles(request, workspace, ada, gina, [role], folder.id);
  await changeWorkItem(request, workspace, ada, "WEB-1", { dueDate: "2099-01-07" });
  await createComments(request, { workspace, item }, ada, ["Secret words"]);
  return {
    ada,
    gina,
    workspace,
    item,
    hide: () => planWork(request, workspace, ada, (work) => work.moveItem("WEB-1", website)),
  };
}

/** A reminder has no seconds, so the next one that can arrive is up to a minute and a half away. */
function allowForNextMinute(): void {
  test.setTimeout(180_000);
}

for (const text of REMINDER_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test("sets, changes and cancels a reminder about a work item at midnight in one's own time zone", async ({
      browser,
      request,
    }) => {
      const { ada, ben, workspace, itemPath, remindersPath } = await createDueWork(request);
      const { page } = await openLive(browser, ben, itemPath, text);
      const { page: adaPage } = await openLive(browser, ada, remindersPath, text);
      const reminders = remindersOf(page, text);

      const remindMe = page.getByRole("main").getByRole("button", { name: text.remindMe });
      await remindMe.press("Enter");
      await expect(reminders.form).toContainText(text.aboutItem("ATL-1: Ship it"));
      await expect(reminders.form.getByText(text.private)).toBeVisible();
      await expect(reminders.moment).toHaveAccessibleDescription(text.zone("Asia/Tokyo"));
      await reminders.moment.fill("2099-01-05T00:00");
      await reminders.submit.press("Enter");
      await expect(reminders.form).toHaveCount(0);
      await expect(remindMe).toBeFocused();
      await expect(page.getByText(text.set(text.midnight))).toBeVisible();
      const [set] = await readReminders(request, workspace, ben);
      expect(set).toMatchObject({
        note: "",
        localTime: "2099-01-05T00:00",
        timeZone: "Asia/Tokyo",
        remindAt: "2099-01-04T15:00:00Z",
      });

      await page.goto(remindersPath);
      await expect(reminders.rows).toHaveCount(1);
      const row = reminders.row("ATL-1: Ship it");
      await expect(row).toContainText(text.midnight);
      await row.getByRole("button", { name: `${text.change}: ATL-1: Ship it` }).press("Enter");
      await expect(reminders.moment).toHaveValue("2099-01-05T00:00");
      await reminders.moment.fill("2099-01-06T00:30");
      await reminders.note.fill("Ask Ada again");
      await reminders.save.press("Enter");
      await expect(reminders.form).toHaveCount(0);
      const changed = reminders.row("Ask Ada again");
      await expect(changed).toContainText(text.later);
      await expect(changed).toContainText(text.aboutItem("ATL-1: Ship it"));
      await expect(changed.getByRole("link")).toHaveAttribute("href", itemPath);

      // Nobody else learns of it, not even the owner of the workspace.
      await expect(remindersOf(adaPage, text).scheduled).toContainText(text.noneScheduled);
      expect(await readReminders(request, workspace, ada)).toEqual([]);

      await changed.getByRole("button", { name: `${text.cancel}: Ask Ada again` }).press("Enter");
      await reminders.scheduled.getByRole("button", { name: text.keep }).press("Enter");
      const cancel = changed.getByRole("button", { name: `${text.cancel}: Ask Ada again` });
      await expect(cancel).toBeFocused();
      await cancel.press("Enter");
      await reminders.scheduled
        .getByRole("button", { name: text.cancel, exact: true })
        .press("Enter");
      await expect(reminders.scheduled).toContainText(text.noneScheduled);
      expect(await readReminders(request, workspace, ben)).toEqual([]);
      expect(await readInbox(request, workspace, ben, "reminders")).toEqual([]);
      await expect(inboxOf(page, text).rows).toHaveCount(0);
      const item = await readWorkItem(request, workspace, ada, "ATL-1");
      expect(item.dueDate).toBe("2099-01-07");
    });

    test("fills in the usual times of one's own time zone", async ({ browser, request }) => {
      const { ben, workspace, remindersPath } = await createDueWork(request);
      const { page } = await openLive(browser, ben, remindersPath, text);
      const reminders = remindersOf(page, text);
      const open = reminders.scheduled.getByRole("button", { name: text.newReminder });
      await expect(open).toBeVisible();
      // In Tokyo it is half past one on 5 January, and in the time zone of the browser still the 4th.
      await page.clock.setFixedTime(new Date("2099-01-04T16:30:00Z"));
      await open.click();
      await reminders.preset(text.laterToday).click();
      await expect(reminders.moment).toHaveValue("2099-01-05T05:00");
      await reminders.preset(text.nextWeek).click();
      await expect(reminders.moment).toHaveValue("2099-01-12T09:00");
      const tomorrow = reminders.preset(text.tomorrow);
      await tomorrow.click();
      await expect(reminders.moment).toHaveValue("2099-01-06T09:00");
      await expect(tomorrow).toContainText(text.tomorrowMorning);
      await expect(tomorrow).toHaveAttribute("aria-pressed", "true");
      await reminders.note.fill("Water the plants");
      await reminders.submit.click();
      await expect(reminders.row("Water the plants")).toContainText(text.tomorrowMorning);
      const [set] = await readReminders(request, workspace, ben);
      expect(set?.remindAt).toBe("2099-01-06T00:00:00Z");
      expect(set?.source).toBeUndefined();

      // Late in the evening, nothing of the day is left.
      await page.clock.setFixedTime(new Date("2099-01-05T13:00:00Z"));
      await open.click();
      await expect(reminders.preset(text.tomorrow)).toBeVisible();
      await expect(reminders.preset(text.laterToday)).toHaveCount(0);
    });

    test("says what is wrong and keeps the input", async ({ browser, request }) => {
      const { ben, remindersPath } = await createDueWork(request);
      const { page } = await openLive(browser, ben, remindersPath, text);
      const reminders = remindersOf(page, text);
      await expect(reminders.scheduled).toBeVisible();
      await runCommand(page, text.command, text.commandTexts);
      await reminders.submit.press("Enter");
      await expect(reminders.moment).toHaveAccessibleDescription(text.invalidMoment);
      await expect(reminders.note).toHaveAccessibleDescription(text.noteMissing);
      await expect(reminders.moment).toBeFocused();

      await reminders.moment.fill("2020-01-05T09:00");
      await reminders.note.fill("Water the plants");
      await reminders.submit.press("Enter");
      await expect(reminders.moment).toHaveAccessibleDescription(text.invalidMoment);
      await expect(reminders.moment).toBeFocused();
      await expect(reminders.moment).toHaveValue("2020-01-05T09:00");
      await expect(reminders.note).toHaveValue("Water the plants");

      await page.keyboard.press("Escape");
      const question = page.getByRole("dialog", { name: text.leaveQuestion });
      await question.getByRole("button", { name: text.stay }).press("Enter");
      await expect(reminders.note).toHaveValue("Water the plants");
      await reminders.moment.fill("2099-01-05T00:00");
      await reminders.submit.press("Enter");
      await expect(reminders.row("Water the plants")).toContainText(text.midnight);
    });

    test("brings each reminder to the inbox once, and to nobody else", async ({
      browser,
      request,
    }) => {
      allowForNextMinute();
      const { ada, ben, workspace, remindersPath, itemPath } = await createDueWork(request);
      const item = await readWorkItem(request, workspace, ada, "ATL-1");
      const [comment] = await createComments(request, { workspace, item }, ada, [
        "Which **port**?",
      ]);
      const { page: adaPage } = await openLive(browser, ada, remindersPath, text);
      const { page } = await openLive(browser, ben, itemPath, text);
      const reminders = remindersOf(page, text);
      const inbox = inboxOf(page, text);

      await page
        .getByRole("article")
        .getByRole("button", { name: text.commentTexts.more("Ada Lovelace") })
        .click();
      await page.getByRole("menuitem", { name: text.remindMe }).click();
      await expect(reminders.form).toContainText(text.aboutComment("ATL-1: Ship it"));
      const minute = findNextMinute();
      const soon = { localTime: minute, timeZone: "UTC" };
      // Tokyo is nine hours ahead of UTC.
      const inTokyo = new Date(Date.parse(`${minute}:00Z`) + 9 * 3_600_000).toISOString();
      await reminders.moment.fill(inTokyo.slice(0, minute.length));
      await reminders.note.fill("Answer her");
      await reminders.submit.click();
      await expect(reminders.form).toHaveCount(0);
      await createReminder(request, workspace, ben, { ...soon, note: "Water the plants" });
      const late = await createReminder(request, workspace, ben, { ...soon, note: "Never mind" });
      await page.goto(remindersPath);
      await expect(reminders.rows).toHaveCount(3);
      await cancelReminder(request, workspace, ben, late.id);
      await expect(reminders.rows).toHaveCount(2);
      // The form of a reminder can be open when that arrives.
      await reminders
        .row("Water the plants")
        .getByRole("button", { name: `${text.change}: Water the plants` })
        .click();
      await reminders.note.fill("Water all plants");

      const readDelivered = () => readInbox(request, workspace, ben, "reminders");
      await expect
        .poll(async () => (await readDelivered()).length, { timeout: 90_000, intervals: [2000] })
        .toBe(2);
      await reminders.save.click();
      await expect(reminders.form.getByRole("alert")).toHaveText(text.delivered);
      await expect(reminders.note).toHaveValue("Water all plants");
      await page.keyboard.press("Escape");
      await page
        .getByRole("dialog", { name: text.leaveQuestion })
        .getByRole("button", { name: text.discard })
        .click();
      await expect(reminders.scheduled).toContainText(text.noneScheduled);
      await expect(inbox.rows).toHaveCount(2);
      await expect(inbox.row("Water the plants").getByRole("link")).toHaveCount(0);
      const linked = inbox.row("Answer her");
      await expect(linked).toContainText(text.aboutComment("ATL-1: Ship it"));
      await expect(linked).toContainText("Which port?");
      await linked.getByRole("link", { name: "Answer her" }).click();
      await expect(page).toHaveURL(`${itemPath}?comment=${comment?.id}`);

      const delivered = await readDelivered();
      // Opening the source is reading the reminder.
      const read = delivered.map(({ count, unreadCount }) => `${unreadCount} of ${count} unread`);
      expect(read.toSorted()).toEqual(["0 of 1 unread", "1 of 1 unread"]);
      expect(await readInbox(request, workspace, ada, "reminders")).toEqual([]);
      await expect(inboxOf(adaPage, text).rows).toHaveCount(0);
      const after = await readWorkItem(request, workspace, ada, "ATL-1");
      expect(after.dueDate).toBe("2099-01-07");
      expect(after.updatedAt).toBe(item.updatedAt);
      await expect(discussionOf(page, text.commentTexts).comments).toHaveCount(1);
    });

    test("shows nothing of a source that is out of reach when the reminder arrives", async ({
      browser,
      request,
    }) => {
      allowForNextMinute();
      const { ada, gina, workspace, item, hide } = await createSecretPlan(request);
      const minute = findNextMinute();
      const plan = { localTime: minute, timeZone: "UTC", source: { itemId: item.id } };
      await createReminder(request, workspace, gina, { ...plan, note: "My own words" });
      await createReminder(request, workspace, gina, plan);
      const path = `/${workspace.slug}/inbox?view=reminders`;
      const { page } = await openLive(browser, gina, path, text);
      const reminders = remindersOf(page, text);
      const inbox = inboxOf(page, text);
      await expect(reminders.rows.filter({ hasText: "Secret plan" })).toHaveCount(2);

      await hide();
      const hidden = await readWorkItem(request, workspace, ada, "WEB-1");
      await expect(reminders.rows.filter({ hasText: text.unavailableItem })).toHaveCount(2);
      await expect(page.getByText(/Secret/)).toHaveCount(0);
      await expect(inbox.rows).toHaveCount(2, { timeout: 90_000 });
      await expect(inbox.rows.filter({ hasText: text.unavailableItem })).toHaveCount(2);
      await expect(inbox.row("My own words")).toBeVisible();
      await expect(inbox.rows.getByRole("link")).toHaveCount(0);
      await expect(page.getByText(/Secret/)).toHaveCount(0);
      expect(await readCache(page)).not.toContain("Secret");

      // The work itself hears nothing of a reminder.
      const after = await readWorkItem(request, workspace, ada, "WEB-1");
      expect(after.dueDate).toBe("2099-01-07");
      expect(after.updatedAt).toBe(hidden.updatedAt);
      const threads = await readThreads(request, { workspace, item }, ada);
      expect(threads.map(({ comment, replyCount }) => [comment.body, replyCount])).toEqual([
        ["Secret words", 0],
      ]);
    });
  });
}

test("an open form and an entry that arrived forget a source that goes", async ({
  browser,
  request,
}) => {
  allowForNextMinute();
  const { gina, workspace, item, hide } = await createSecretPlan(request);
  await createReminder(request, workspace, gina, {
    localTime: findNextMinute(5000),
    timeZone: "UTC",
    note: "My own words",
    source: { itemId: item.id },
  });
  const { page } = await openLive(browser, gina, `/${workspace.slug}/work-items/WEB-1`, ENGLISH);
  const { page: inboxPage } = await openLive(browser, gina, `/${workspace.slug}/inbox`, ENGLISH);
  const entry = inboxOf(inboxPage).row("My own words");
  await expect(entry).toContainText("Reminder about WEB-1: Secret plan", { timeout: 90_000 });
  const reminders = remindersOf(page);
  await page.getByRole("button", { name: ENGLISH.remindMe }).click();
  await reminders.moment.fill("2099-01-05T00:00");
  await reminders.note.fill("Ask Ada");

  await hide();
  await expect(entry).toContainText(ENGLISH.unavailableItem);
  await expect(entry.getByRole("link")).toHaveCount(0);
  await expect(inboxPage.getByText(/Secret/)).toHaveCount(0);
  await expect(reminders.form).toContainText(ENGLISH.unavailableItem);
  await expect(page.getByText(/Secret/)).toHaveCount(0);
  await reminders.submit.click();
  await expect(reminders.form.getByRole("alert")).toContainText("no longer available to you");
  await expect(reminders.note).toHaveValue("Ask Ada");
});

for (const { theme, text } of PHONES) {
  test(`reminders work by touch on a phone in the ${theme} theme, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ben, workspace, remindersPath, itemPath } = await createDueWork(request);
    await savePreferences(request, ben, { theme });
    const note = `A long word ${"x".repeat(80)}`;
    await createReminder(request, workspace, ben, {
      note,
      localTime: "2099-01-05T00:00",
      timeZone: "Asia/Tokyo",
    });
    const phone = { viewport: PHONE, hasTouch: true };
    const { page } = await openLive(browser, ben, itemPath, text, phone);
    const reminders = remindersOf(page, text);
    await page.getByRole("button", { name: text.remindMe }).tap();
    await reminders.preset(text.tomorrow).tap();
    await expectTouchTargets(reminders.form.getByRole("button"));
    await reminders.moment.focus();
    await reminders.form.evaluate((form) => form.setAttribute("data-measured", ""));
    expect(await findFaintParts(page, "[data-measured]")).toEqual([]);
    expect(await readHiddenWidth(reminders.form)).toBe(0);
    await page.screenshot({ path: test.info().outputPath("form.png") });
    await reminders.submit.tap();
    await expect(reminders.form).toHaveCount(0);

    await page.goto(remindersPath);
    await expect(reminders.rows).toHaveCount(2);
    await reminders
      .row(note)
      .getByRole("button", { name: `${text.cancel}: ${note}` })
      .tap();
    await expectTouchTargets(reminders.scheduled.getByRole("button"));
    await reminders.scheduled.evaluate((section) => {
      section.setAttribute("data-measured", "");
      // A tap shows no focus.
      if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
    });
    expect(await findFaintParts(page, "[data-measured]")).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(PHONE.width);
    await page.screenshot({ path: test.info().outputPath("list.png") });
  });
}

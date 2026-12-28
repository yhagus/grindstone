import { expect, test } from "@playwright/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { createUser } from "./support/accounts";
import { findFaintParts } from "./support/contrast";
import { openUserMenu } from "./support/dashboards";
import { createTeam, expectDelivered, INBOX_LANGUAGES, inboxOf } from "./support/inbox";
import { PHONE, smallTargets } from "./support/navigation";
import {
  changeSettings,
  readSettings,
  replaceProjectSettings,
  SETTINGS_LANGUAGES,
  settingsOf,
} from "./support/notificationSettings";
import type { SettingsText } from "./support/notificationSettings";
import { leaveTab, returnToTab } from "./support/session";
import { submitSignInForm } from "./support/signIn";
import { createProject, createWorkItem, findProjectId } from "./support/workItems";

// How a member chooses what they hear of, and what then arrives in the inbox. The installation sends email
// here and has no browser push, which has its specs in push/. Without email, see local-mail/.

test.use({ timezoneId: "Asia/Jakarta" });

/** Ada owns "Atlas" and "Orbit", where Ben and Cem do work. */
async function createTwoProjects(request: APIRequestContext) {
  const team = await createTeam(request, {
    ada: await createUser(request, ["user"], "Ada Lovelace"),
    ben: await createUser(request, ["user"], "Ben Carter"),
    cem: await createUser(request, ["user"], "Cem Demir"),
  });
  const { workspace, ada } = team;
  const orbitListId = await createProject(request, workspace, ada, "Orbit", "ORB");
  const orbitId = await findProjectId(request, workspace, ada, "Orbit");
  return { ...team, orbitListId, orbitId };
}
type TwoProjects = Awaited<ReturnType<typeof createTwoProjects>>;

/** Opens the settings of Ben. */
async function openSettings(page: Page, { workspace, ben }: TwoProjects, text: SettingsText) {
  await page.goto(`/${workspace.slug}/notification-settings`);
  await submitSignInForm(page, ben, text);
  await expect(page.getByRole("heading", { name: text.title, level: 1 })).toBeVisible();
  const settings = settingsOf(page, text);
  await expect(settings.save).toBeVisible();
  return settings;
}

for (const [index, text] of SETTINGS_LANGUAGES.entries()) {
  test.describe(`with a browser in ${text.locale}`, () => {
    test.use({ locale: text.locale });

    test("mutes assignments except in one project", async ({ page, request }) => {
      const team = await createTwoProjects(request);
      const { workspace, ada, ben, cem, members, listId, orbitListId } = team;
      const settings = await openSettings(page, team, text);
      await expect(settings.main.getByText(text.noProjects)).toBeVisible();
      await settings.event(text.assignments).getByLabel(text.inbox).click();
      await expect(settings.event(text.assignments).getByLabel(text.email)).toBeDisabled();
      await settings.save.click();
      await expect(settings.main.getByText(text.saved)).toBeVisible();

      await settings.addProject("Orbit");
      const assignments = settings.projectEvent("Orbit", text.assignments);
      await expect(assignments).toContainText(text.inheritedMuted);
      await assignments.getByRole("button", { name: text.change }).click();
      await expect(assignments).toContainText(text.own);
      await assignments.getByLabel(text.inbox).click();
      await settings.project("Orbit").getByRole("button", { name: text.saveProject }).click();
      await expect(settings.main.getByText(text.projectSaved)).toBeVisible();

      const assignees = [members[ben.email] ?? "", members[cem.email] ?? ""];
      await createWorkItem(request, workspace, ada, { listId, title: "Quiet work", assignees });
      const loud = { listId: orbitListId, title: "Loud work", assignees };
      await createWorkItem(request, workspace, ada, loud);
      // Cem has the defaults. Both arriving there tells that the workers are through with them.
      await expectDelivered(request, workspace, cem, 2);
      await expectDelivered(request, workspace, ben, 1);

      await page.goto(`/${workspace.slug}/inbox`);
      const inbox = inboxOf(page, INBOX_LANGUAGES[index]);
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.rows).toContainText("ORB-1: Loud work");
      await inbox.main.getByRole("link", { name: text.title }).click();
      await expect(settings.projectEvent("Orbit", text.assignments)).toContainText(text.own);
      await expect(settings.projectEvent("Orbit", text.mentions)).not.toContainText(text.own);
    });

    test("ends the choices of a project", async ({ page, request }) => {
      const team = await createTwoProjects(request);
      const { workspace, ben } = team;
      await changeSettings(request, workspace, ben, {
        events: [{ event: "mentions", inbox: true, email: "daily", push: "off" }],
      });
      const settings = await openSettings(page, team, text);
      const orbit = settings.main.getByRole("option", { name: "Orbit" });
      const projectId = (await orbit.getAttribute("value")) ?? "";
      await settings.addProject("Orbit");
      const mentions = settings.projectEvent("Orbit", text.mentions);
      await expect(mentions).toContainText(text.inheritedDaily);
      await mentions.getByRole("button", { name: text.change }).click();
      await expect(mentions.getByRole("button", { name: text.inherit })).toBeFocused();
      await mentions.getByLabel(text.inbox).click();
      // The page has not heard of this one, and saving must not undo it.
      const muted = { inbox: false, email: "off", push: "off" } as const;
      await replaceProjectSettings(request, workspace, ben, projectId, [
        { event: "replies", ...muted },
      ]);
      await settings.project("Orbit").getByRole("button", { name: text.saveProject }).click();
      await expect(settings.main.getByText(text.projectSaved)).toBeVisible();
      await expect(settings.projectEvent("Orbit", text.replies)).toContainText(text.own);
      expect((await readSettings(request, workspace, ben)).projects).toEqual([
        {
          projectId,
          name: "Orbit",
          events: [
            { event: "mentions", inbox: false, email: "daily", push: "off" },
            { event: "replies", ...muted },
          ],
        },
      ]);

      await settings.main.getByRole("button", { name: text.remove }).click();
      await expect(settings.main.getByText(text.removed)).toBeVisible();
      await expect(settings.project("Orbit")).toHaveCount(0);
      expect((await readSettings(request, workspace, ben)).projects).toEqual([]);
    });

    test("sets the times in the time zone of the device", async ({ page, request }) => {
      const team = await createTwoProjects(request);
      const settings = await openSettings(page, team, text);
      const { main } = settings;
      await expect(main.getByText(text.noPush)).toBeVisible();
      await expect(main.getByLabel(text.push)).toHaveCount(0);
      await expect(settings.push).toHaveCount(0);
      await expect(main.getByText(text.zoneBefore)).toBeVisible();

      await settings.event(text.replies).getByLabel(text.email).selectOption(text.daily);
      await main.getByLabel(text.digestHour).selectOption(text.six);
      await main.getByLabel(text.quiet).click();
      await main.getByLabel(text.from).fill("21:30");
      await main.getByLabel(text.until).fill("21:30");
      await settings.save.click();
      await expect(main.getByText(text.quietInvalid)).toBeVisible();
      await expect(main.getByLabel(text.from)).toBeFocused();

      await main.getByLabel(text.until).fill("06:15");
      await settings.save.click();
      await expect(main.getByText(text.saved)).toBeVisible();
      await expect(main.getByText(text.zone, { exact: true })).toBeVisible();
      const stored = await readSettings(request, team.workspace, team.ben);
      expect(stored).toMatchObject({
        quietHours: { from: "21:30", until: "06:15" },
        digestHour: 6,
        timeZone: "Asia/Jakarta",
      });
      expect(stored.events).toContainEqual({
        event: "replies",
        inbox: true,
        email: "daily",
        push: "off",
      });

      await main.getByLabel(text.quiet).click();
      await settings.save.click();
      await expect(main.getByText(text.saved)).toBeVisible();
      expect((await readSettings(request, team.workspace, team.ben)).quietHours).toBeUndefined();
    });

    test("keeps edits over a failure, another device and an attempt to leave", async ({
      page,
      request,
    }) => {
      const team = await createTwoProjects(request);
      const { workspace, ben } = team;
      const settings = await openSettings(page, team, text);
      const mentions = settings.event(text.mentions);
      await mentions.getByLabel(text.email).selectOption(text.daily);

      await page.route("**/notification-settings", (route) => route.abort());
      await settings.save.click();
      await expect(settings.main.getByRole("alert")).toContainText(text.unreachable);
      await page.unroute("**/notification-settings");
      await expect(settings.main.getByText(text.unsaved)).toBeVisible();

      await changeSettings(request, workspace, ben, {
        events: [
          { event: "mentions", inbox: true, email: "immediate", push: "off" },
          { event: "replies", inbox: false, email: "off", push: "off" },
        ],
      });
      await leaveTab(page);
      await returnToTab(page);
      await expect(settings.event(text.replies).getByLabel(text.inbox)).not.toBeChecked();
      await expect(mentions.getByLabel(text.email)).toHaveValue("daily");
      await expect(settings.main.getByText(text.changedMeanwhile)).toBeVisible();

      await page
        .getByRole("navigation")
        .getByRole("link", { name: new RegExp(`^${text.inboxTitle}`) })
        .first()
        .click();
      const question = page.getByRole("dialog", { name: text.leave });
      await question.getByRole("button", { name: text.stay }).click();
      await settings.save.click();
      await expect(settings.main.getByText(text.saved)).toBeVisible();
      await expect(settings.main.getByText(text.changedMeanwhile)).toHaveCount(0);
      const { events } = await readSettings(request, workspace, ben);
      expect(events.slice(1, 3)).toEqual([
        { event: "mentions", inbox: true, email: "daily", push: "off" },
        { event: "replies", inbox: false, email: "off", push: "off" },
      ]);
    });

    test("keeps what another device chose for the other channels and times", async ({
      page,
      request,
    }) => {
      const team = await createTwoProjects(request);
      const { workspace, ben, orbitId } = team;
      const initial = { event: "mentions", inbox: true, email: "off", push: "off" } as const;
      const muted = { ...initial, inbox: false } as const;
      await changeSettings(request, workspace, ben, {
        quietHours: { hours: { from: "22:00", until: "07:00" } },
      });
      await replaceProjectSettings(request, workspace, ben, orbitId, [initial]);
      const settings = await openSettings(page, team, text);
      const mentions = settings.event(text.mentions);
      const orbitMentions = settings.projectEvent("Orbit", text.mentions);

      await mentions.getByLabel(text.email).selectOption(text.daily);
      await settings.main.getByLabel(text.from).fill("21:30");
      // The page has not heard of these, and saving must not undo them.
      await changeSettings(request, workspace, ben, {
        events: [muted],
        quietHours: { hours: { from: "22:00", until: "06:15" } },
      });
      await settings.save.click();
      await expect(settings.main.getByText(text.saved)).toBeVisible();
      await expect(mentions.getByLabel(text.inbox)).not.toBeChecked();
      await expect(settings.main.getByLabel(text.until)).toHaveValue("06:15");

      await orbitMentions.getByLabel(text.email).selectOption(text.daily);
      await replaceProjectSettings(request, workspace, ben, orbitId, [muted]);
      // Here the page hears of it before the user saves.
      await leaveTab(page);
      await returnToTab(page);
      await expect(orbitMentions.getByLabel(text.inbox)).not.toBeChecked();
      await expect(orbitMentions.getByLabel(text.email)).toHaveValue("daily");
      await settings.project("Orbit").getByRole("button", { name: text.saveProject }).click();
      await expect(settings.main.getByText(text.projectSaved)).toBeVisible();

      const stored = await readSettings(request, workspace, ben);
      const both = { event: "mentions", inbox: false, email: "daily", push: "off" };
      expect(stored.events).toContainEqual(both);
      expect(stored.quietHours).toEqual({ from: "21:30", until: "06:15" });
      expect(stored.projects).toEqual([{ projectId: orbitId, name: "Orbit", events: [both] }]);
    });

    test("keeps the edits of a project whose choices were removed elsewhere", async ({
      page,
      request,
    }) => {
      const team = await createTwoProjects(request);
      const { workspace, ben, orbitId } = team;
      const own = { event: "mentions", inbox: true, email: "off", push: "off" } as const;
      await replaceProjectSettings(request, workspace, ben, orbitId, [
        own,
        { ...own, event: "replies" },
      ]);
      const settings = await openSettings(page, team, text);
      const orbit = settings.project("Orbit");
      const mentions = settings.projectEvent("Orbit", text.mentions);
      await mentions.getByLabel(text.email).selectOption(text.daily);

      await replaceProjectSettings(request, workspace, ben, orbitId, []);
      await leaveTab(page);
      await returnToTab(page);
      await expect(orbit.getByText(text.removedElsewhere)).toBeVisible();
      await expect(mentions.getByLabel(text.email)).toHaveValue("daily");
      await expect(settings.projectEvent("Orbit", text.replies)).not.toContainText(text.own);
      await orbit.getByRole("button", { name: text.saveProject }).click();
      await expect(orbit.getByText(text.projectSaved)).toBeVisible();
      await expect(orbit.getByText(text.removedElsewhere)).toHaveCount(0);
      const { projects } = await readSettings(request, workspace, ben);
      const saved = [{ ...own, email: "daily" }];
      expect(projects).toEqual([{ projectId: orbitId, name: "Orbit", events: saved }]);

      await mentions.getByLabel(text.inbox).click();
      await replaceProjectSettings(request, workspace, ben, orbitId, []);
      await leaveTab(page);
      await returnToTab(page);
      await expect(orbit.getByText(text.removedElsewhere)).toBeVisible();
      await orbit.getByRole("button", { name: text.discard }).click();
      await expect(settings.main.getByText(text.removed)).toBeVisible();
      await expect(orbit).toHaveCount(0);
      expect((await readSettings(request, workspace, ben)).projects).toEqual([]);
    });

    test("fits a phone and stays readable in the dark", async ({ page, request }) => {
      await page.setViewportSize(PHONE);
      const team = await createTwoProjects(request);
      const settings = await openSettings(page, team, text);
      await settings.addProject("Orbit");
      const replies = settings.projectEvent("Orbit", text.replies);
      await replies.getByRole("button", { name: text.change }).click();
      await settings.main.getByLabel(text.quiet).click();
      // The focus ring shows for the keyboard only.
      await page.keyboard.press("Tab");
      expect(await smallTargets(page, "main")).toEqual([]);
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
      );
      expect(overflow).toBe(0);
      expect(await findFaintParts(page, "main")).toEqual([]);
      await page.evaluate(() => {
        document.documentElement.dataset.theme = "dark";
      });
      await expect(async () => expect(await findFaintParts(page, "main")).toEqual([])).toPass();

      await openUserMenu(page);
      await expect(page.getByRole("link", { name: text.title })).toBeVisible();
    });
  });
}

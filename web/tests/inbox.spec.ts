import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import { createComments } from "./support/comments";
import {
  createTeam,
  expectDelivered,
  expectUnread,
  INBOX_LANGUAGES,
  inboxOf,
  setFollowing,
} from "./support/inbox";
import type { Team } from "./support/inbox";
import { allowTransition, changeWorkItem, createWorkItem, readWorkItem } from "./support/workItems";

// Following a work item, and what arrives in the inbox of each recipient. Many entries at once are in
// inbox-actions.spec.ts, and what lost access takes away in inbox-access.spec.ts.

/** Ada works on "ATL-1: Ship it" with Ben and Cem, who have nothing in their inboxes yet. */
async function createSharedItem(request: APIRequestContext) {
  const team = await createTeam(request, {
    ada: await createUser(request, ["user"], "Ada Lovelace"),
    ben: await createUser(request, ["user"], "Ben Carter"),
    cem: await createUser(request, ["user"], "Cem Demir"),
  });
  const { listId, workspace, ada, statuses } = team;
  await allowTransition(request, workspace, ada, listId, [statuses.Pending, statuses.Done]);
  await createWorkItem(request, workspace, ada, { listId, title: "Ship it" });
  const item = await readWorkItem(request, workspace, ada, "ATL-1");
  return { ...team, item };
}

/** Ada asks whether it is ready and mentions Ben, answers herself, finishes the work and gives it to Ben. */
async function changeEverything(
  request: APIRequestContext,
  team: Team & { item: { id: string } },
): Promise<string> {
  const { ada, ben, workspace, members, statuses } = team;
  const benId = members[ben.email] ?? "";
  const body = `Is **this** ready, [@Ben Carter](mention:${benId})?`;
  const [question] = await createComments(request, team, ada, [body]);
  await createComments(request, team, ada, ["Take your time"], question?.id);
  // The workers deliver what happens at once in any order, and the entries stand in the order of delivery.
  await expectDelivered(request, workspace, ben, 2);
  await changeWorkItem(request, workspace, ada, "ATL-1", {
    expectedStatusId: statuses.Pending,
    statusId: statuses.Done,
  });
  await expectDelivered(request, workspace, ben, 3);
  await changeWorkItem(request, workspace, ada, "ATL-1", { assignees: [benId] });
  return question?.id ?? "";
}

for (const text of INBOX_LANGUAGES) {
  test.describe(`with a browser in ${text.locale}`, () => {
    // Several people take many steps here, and the workers deliver in between.
    test.slow();

    test("two recipients follow a work item and clear what arrives on their own", async ({
      browser,
      request,
    }) => {
      const team = await createSharedItem(request);
      const { ada, ben, cem, workspace, item } = team;
      const path = `/${workspace.slug}/work-items/ATL-1`;
      const { page } = await openLive(browser, ben, path, text);
      await page.getByRole("button", { name: text.follow, exact: true }).click();
      await expect(page.getByRole("button", { name: text.unfollow, exact: true })).toBeFocused();
      await setFollowing(request, workspace, cem, item.id, true);
      const inbox = inboxOf(page, text);
      await inbox.destination.click();
      await expect(page).toHaveURL(`/${workspace.slug}/inbox`);
      for (const [view, nothing] of Object.entries(text.views)) {
        await inbox.openView(view);
        await expect(inbox.main.getByText(nothing, { exact: true })).toBeVisible();
      }
      await inbox.openView(text.all);
      const { page: cemPage } = await openLive(browser, cem, `/${workspace.slug}/inbox`, text);
      const cemInbox = inboxOf(cemPage, text);

      const questionId = await changeEverything(request, team);

      // The thread is one entry, and everything else about the work item another one.
      await expectUnread(inbox.destination, 4, text);
      await expectUnread(cemInbox.destination, 4, text);
      await expect(inbox.rows).toHaveCount(2);
      const work = inbox.rows.nth(0);
      await expect(work).toContainText(text.assignedYou);
      await work.getByRole("button", { name: text.others(1) }).click();
      await expect(work).toContainText(text.statusChanged);
      const thread = inbox.rows.nth(1);
      await expect(thread).toContainText("Take your time");
      await thread.getByRole("button", { name: text.others(1) }).click();
      await expect(thread).toContainText(text.mentioned);
      await expect(thread).toContainText("Is this ready, @Ben Carter?");
      await expect(cemInbox.rows).toHaveCount(2);
      await expect(cemPage.getByText(text.mentioned)).toHaveCount(0);

      await inbox.openView(text.mentions);
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.rows).toContainText(text.mentioned);
      await inbox.openView(text.assigned);
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.rows).toContainText(text.assignedYou);
      await expect(inbox.rows).not.toContainText(text.statusChanged);

      // The mention leads to the comment, and only that is read then.
      await inbox.openView(text.mentions);
      await inbox.rows.getByRole("link", { name: /ATL-1: Ship it/ }).click();
      await expect(page).toHaveURL(`${path}?comment=${questionId}`);
      const linked = page.locator(`[data-comment-id="${questionId}"]`);
      await expect(linked).toBeFocused();
      await expectUnread(inbox.destination, 3, text);
      await page.goBack();
      await expect(inbox.rows).toHaveCount(1);
      await inbox.openView(text.unreadView);
      await expect(inbox.rows).toHaveCount(2);

      // Archiving the thread takes nothing from the work, and nothing from Cem.
      await inbox.openView(text.all);
      const archive = `${text.archive}: ATL-1: Ship it`;
      await inbox.row("Take your time").getByRole("button", { name: archive }).press("Enter");
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.rows.getByRole("link").first()).toBeFocused();
      await expectUnread(inbox.destination, 2, text);
      await expectUnread(cemInbox.destination, 4, text);
      await expect(cemInbox.rows).toHaveCount(2);
      await inbox.openView(text.archived);
      await expect(inbox.rows).toHaveCount(1);
      await expect(inbox.rows).toContainText("Take your time");
      await cemPage.goto(path);
      const discussion = cemPage.getByRole("region", { name: text.discussion });
      await expect(discussion.getByRole("article")).toHaveCount(2);
      expect((await readWorkItem(request, workspace, ada, "ATL-1")).archivedAt).toBeUndefined();
      await inbox.rows.getByRole("button", { name: `${text.unarchive}: ATL-1: Ship it` }).click();
      await expect(inbox.rows).toHaveCount(0);
      await expectUnread(inbox.destination, 3, text);
    });

    test("replies arrive, and nothing more once the recipient stops following", async ({
      browser,
      request,
    }) => {
      const team = await createSharedItem(request);
      const { ada, ben, cem, workspace, item } = team;
      // The work item is open beside the list.
      const panel = `/${workspace.slug}/work-items?item=ATL-1`;
      const { page } = await openLive(browser, ben, panel, text);
      const inbox = inboxOf(page, text);
      await setFollowing(request, workspace, cem, item.id, true);
      const follow = page.getByRole("button", { name: text.follow, exact: true });
      const unfollow = page.getByRole("button", { name: text.unfollow, exact: true });
      await expect(follow).toBeVisible();

      // Whoever writes there follows from then on.
      const [comment] = await createComments(request, team, ben, ["Looks good"]);
      await expect(unfollow).toBeVisible();
      const [reply] = await createComments(request, team, ada, ["Thank you"], comment?.id);
      await expectUnread(inbox.destination, 1, text);
      await inbox.destination.click();
      await inbox.openView(text.replies);
      await expect(inbox.rows).toContainText(text.replied);
      await inbox.rows.getByRole("link", { name: /ATL-1: Ship it/ }).click();
      await expect(page.locator(`[data-comment-id="${reply?.id}"]`)).toBeFocused();
      await expectUnread(inbox.destination, 0, text);

      await unfollow.press("Enter");
      await expect(follow).toBeFocused();
      await createComments(request, team, ada, ["One more thing"]);
      await expectDelivered(request, workspace, cem, 3);
      await expectDelivered(request, workspace, ben, 1);
      await expectUnread(inbox.destination, 0, text);
    });
  });
}

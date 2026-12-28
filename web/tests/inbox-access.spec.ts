import { expect, test } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { createUser } from "./support/accounts";
import { openLive } from "./support/boards";
import { createComments } from "./support/comments";
import {
  ENGLISH,
  expectDelivered,
  expectUnread,
  INBOX_LANGUAGES,
  inboxOf,
  readInbox,
  setFollowing,
} from "./support/inbox";
import { expectSubscribed } from "./support/liveUpdates";
import { planWork } from "./support/projects";
import { holdAnswer, readCache } from "./support/session";
import { assignRoles, createRole } from "./support/workspaceRoles";
import { addMember, createWorkspace, removeMember } from "./support/workspaces";

// What is left of the notifications of somebody who loses access to their source, also while the inbox is open.

/** Gina and Cem follow "WEB-1: Secret plan" in a folder. Gina may open nothing else. */
async function createFollowedSecret(request: APIRequestContext) {
  const ada = await createUser(request, ["user"], "Ada Lovelace");
  const gina = await createUser(request, ["user"], "Gina Guest");
  const cem = await createUser(request, ["user"], "Cem Demir");
  const workspace = await createWorkspace(request, ada, "Atlas");
  for (const member of [gina, cem]) await addMember(request, workspace, ada, member);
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
  for (const scope of [workspace, folder]) {
    await assignRoles(request, workspace, ada, cem, [role], scope.id);
  }
  for (const user of [gina, cem]) await setFollowing(request, workspace, user, item.id, true);

  return {
    ada,
    gina,
    cem,
    workspace,
    place: { workspace, item },
    path: `/${workspace.slug}/inbox`,
    /** Takes the work item to where Gina has no access. */
    hide: () => planWork(request, workspace, ada, (work) => work.moveItem("WEB-1", website)),
    /** Takes the role away on which Gina's access rests. */
    revoke: () => assignRoles(request, workspace, ada, gina, [], folder.id),
  };
}

for (const text of INBOX_LANGUAGES) {
  test(`lost access clears the open inbox, and the end of the membership too, in ${text.locale}`, async ({
    browser,
    request,
  }) => {
    const { ada, gina, cem, workspace, place, path, hide } = await createFollowedSecret(request);
    await createComments(request, place, ada, ["Secret words"]);
    const { page } = await openLive(browser, gina, path, text);
    const { page: cemPage } = await openLive(browser, cem, path, text);
    const inbox = inboxOf(page, text);
    await expect(inbox.rows).toContainText(["Secret words"]);
    await inbox.rows.getByRole("checkbox").click();
    await expectUnread(inbox.destination, 1, text);

    await hide();
    await expect(inbox.main.getByText(Object.values(text.views)[0] ?? "")).toBeVisible();
    await expect(inbox.main.getByText(text.lost)).toBeVisible();
    await expect(inbox.main.getByText(/Secret/)).toHaveCount(0);
    await expectUnread(inbox.destination, 0, text);
    expect(await readCache(page)).not.toContain("Secret");
    await page.goto(`/${workspace.slug}/work-items/WEB-1`);
    await expect(page.getByRole("heading", { name: text.unavailable })).toBeVisible();
    await createComments(request, place, ada, ["Secret news"]);
    // Whether Cem has everything tells that the workers are through with it.
    await expect(inboxOf(cemPage, text).row("Secret news")).toBeVisible({ timeout: 15_000 });
    expect(await readInbox(request, workspace, gina)).toEqual([]);

    await removeMember(request, workspace, ada, cem);
    await expect(cemPage.getByRole("heading", { name: text.workspaceUnavailable })).toBeVisible();
    await expect(cemPage.getByText(/Secret/)).toHaveCount(0);
    await expect(inboxOf(cemPage, text).destination).toHaveCount(0);
    expect(await readCache(cemPage)).not.toContain("Secret");
  });
}

test("a revocation wins over an update that is queued and a connection that returns", async ({
  browser,
  request,
}) => {
  const { ada, gina, workspace, place, path, revoke } = await createFollowedSecret(request);
  const { page, line } = await openLive(browser, gina, path, ENGLISH);
  const inbox = inboxOf(page);
  await createComments(request, place, ada, ["Secret words"]);
  await expect(inbox.row("Secret words")).toBeVisible({ timeout: 15_000 });

  await line.close(4503);
  await Promise.all([createComments(request, place, ada, ["Secret news"]), revoke()]);
  await expectSubscribed(line, 2);
  await expect(inbox.main.getByText(ENGLISH.views.All)).toBeVisible();
  await expect(inbox.main.getByText(/Secret/)).toHaveCount(0);
  await expectUnread(inbox.destination, 0);
  await expectDelivered(request, workspace, gina, 0);
});

test("an answer from before the loss does not bring the entry back", async ({
  browser,
  request,
}) => {
  const { ada, gina, place, path, hide } = await createFollowedSecret(request);
  await createComments(request, place, ada, ["Secret words"]);
  const { page, line } = await openLive(browser, gina, path, ENGLISH);
  const inbox = inboxOf(page);
  await expect(inbox.row("Secret words")).toBeVisible({ timeout: 15_000 });

  const former = await holdAnswer(page, "**/inbox?*");
  line.deliver({ type: "inbox", workspaceId: place.workspace.id });
  await former.answered;
  await hide();
  await expect(inbox.main.getByText(/Secret/)).toHaveCount(0);
  const answer = page.waitForResponse("**/inbox?*");
  former.release();
  await answer;
  await expect(inbox.main.getByText(ENGLISH.views.All)).toBeVisible();
  await expect(inbox.main.getByText(/Secret/)).toHaveCount(0);
});
